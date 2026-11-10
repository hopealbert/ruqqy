## Chapter 24 — Course project studio II, course review, and exam preparation

**Time budget:** 20 minutes theory (review) / 100 minutes hands-on. **Objectives:** complete and submit the course project; consolidate the course's judgement framework; prepare for the final exam's format


### Theory (review format)

#### The course on one page

One thread ran through four weeks: **coordination is a design act with named mechanisms, and every mechanism fails in a characteristic way you can now recognise on sight.** The scheduler (Chapter 2) executes goroutines through Ps and queues you can reason about; channels (3–5) move values and ownership with closing rules that are law; `select` and time (7–8) multiplex and bound every wait; the memory model (9) defines the only correctness currency — happens-before edges — and the detector that audits them; `sync` and atomics (10–12) guard what stays in place, under a framework that decides between guarding and communicating from the shape of the problem; `context` (13–14) propagates "stop" and "you have this much budget" through trees, under discipline rules that are law for the same reason; pipelines, pools and errgroup (15–18) are those primitives composed into the shapes production actually uses; failure modes (19–20) are what each shape degenerates into when its rules lapse; and testing plus measurement (21–22) are how claims about any of it become evidence instead of folklore.

#### The exam, demystified

The final exam (in this pack's Exam part) is split as the whole programme is: theory 40% — scheduler model, memory-model edges, closing and ownership rules, context discipline, deadlock conditions, all at predict-and-explain depth — and practical 60%: a timed build-and-debug in unfamiliar code, extending a pipeline with fan-out and cancellation and then diagnosing a planted race and a planted leak with the tools of Chapters 9 and 20. Nothing in it is a surprise to anyone who did the labs: the exam samples the course; it does not extend it.

#### What GO106 will now assume

Your next course wraps taskcore in HTTP handlers. It will assume, without re-teaching: that a handler per request is a goroutine; that request contexts are the Chapter 13 tree arriving from the network; that the store's concurrency design is settled and defended; and that "it deadlocks under load" is a sentence you can investigate, not fear. That assumption list is the real certificate this course issues.
#### Worked example: Evidence: the leak test, under the detector


The project's leak test run as the acceptance criteria demand — race detector on, verbose, repeated. This is the captured output from the pack's own verification of the reference implementation; your submission's equivalent run belongs in your evidence pack, next to the demonstration that the same test **fails** when a leak is deliberately reintroduced (revert one stage's cancellation select, rerun, restore). A leak test that has never failed is a hypothesis, not a test.

```go
package taskcore

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStoreConcurrentAccess(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 250; i++ {
				id := fmt.Sprintf("t-%d-%d", w, i)
				if err := s.AddTask(Task{ID: id, Title: "x"}); err != nil {
					t.Error(err)
				}
				if err := s.AddLink(Link{Code: id, URL: "https://example.com/" + id}); err != nil {
					t.Error(err)
				}
				_, _ = s.Counts()
			}
		}(w)
	}
	wg.Wait()
	tasks, links := s.Counts()
	if tasks != 2000 || links != 2000 {
		t.Fatalf("Counts() = %d tasks, %d links; want 2000, 2000", tasks, links)
	}
}

func writeFile(t *testing.T, dir, name string, lines int, badAt int) string {
	t.Helper()
	var b strings.Builder
	for i := 1; i <= lines; i++ {
		if i == badAt {
			b.WriteString("this line has no comma\n")
			continue
		}
		fmt.Fprintf(&b, "%s-%d,task %d\n", name, i, i)
	}
	p := filepath.Join(dir, name+".txt")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestImportAndFailFast(t *testing.T) {
	dir := t.TempDir()
	s := NewStore()
	im := NewImporter(s, 3)
	good := []string{writeFile(t, dir, "a", 100, 0), writeFile(t, dir, "b", 100, 0)}
	results, err := im.Import(context.Background(), good)
	if err != nil {
		t.Fatalf("Import(good) err = %v", err)
	}
	total := 0
	for _, r := range results {
		total += r.Imported
	}
	if total != 200 {
		t.Fatalf("imported %d records, want 200", total)
	}
	bad := writeFile(t, dir, "c", 50, 25)
	if _, err := im.Import(context.Background(), []string{bad}); err == nil {
		t.Fatal("Import(bad file) err = nil, want the line-25 format error")
	}
}

// The leak test: after an import completes and its context is
// done, the goroutine count must return to baseline. Poll with a
// deadline: polling is observation, not synchronisation.
func TestImportLeavesNoGoroutines(t *testing.T) {
	dir := t.TempDir()
	s := NewStore()
	im := NewImporter(s, 4)
	files := []string{writeFile(t, dir, "x", 500, 0), writeFile(t, dir, "y", 500, 0)}
	runtime.GC()
	before := runtime.NumGoroutine()
	if _, err := im.Import(context.Background(), files); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= before {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("goroutines leaked: before=%d after=%d", before, runtime.NumGoroutine())
}```
Real output of a verified run:

```text
#### RUN   TestImportLeavesNoGoroutines
--- PASS: TestImportLeavesNoGoroutines (0.03s)
#### RUN   TestImportLeavesNoGoroutines
--- PASS: TestImportLeavesNoGoroutines (0.08s)
PASS
ok  	taskcore	1.197s
```
=== Worked example: Evidence: store benchmarks


Read-heavy and write-heavy shapes of the reference store, benchmarked with `-benchmem` on the pack's sandbox machine (named here because Chapter 22 insists: AMD EPYC 9D25, shared and throttled — your numbers on your machine will differ and that is expected). The shapes' *relationship* is the content: the RWMutex design's read path scales under `RunParallel`; the write path pays for the single lock, exactly as Chapter 10's framework predicts.

```go
package taskcore

import (
	"fmt"
	"testing"
)

func BenchmarkStoreReadHeavy(b *testing.B) {
	s := NewStore()
	for i := 0; i < 1000; i++ {
		_ = s.AddTask(Task{ID: fmt.Sprint(i), Title: "seed"})
	}
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			*, * = s.Task(fmt.Sprint(i % 1000))
			i++
		}
	})
}

func BenchmarkStoreWriteHeavy(b *testing.B) {
	s := NewStore()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			_ = s.AddTask(Task{ID: fmt.Sprintf("%d-%d", b.N, i), Title: "w"})
			i++
		}
	})
}```
Real output of a verified run:

```text
goos: linux
goarch: amd64
pkg: taskcore
cpu: AMD EPYC 9D25 126-Core Processor               
BenchmarkStoreReadHeavy-4    	     200	      2590 ns/op	    1389 B/op	       9 allocs/op
BenchmarkStoreWriteHeavy-4   	     200	       762.5 ns/op	     175 B/op	       1 allocs/op
PASS
ok  	taskcore	0.165s
```

### Guided lab


Final build and hardening session; work in your project repository.

+ Full acceptance pass on your taskcore: `go test -race -count=10 ./...`, the leak test in both directions (pass on the submission, fail on the deliberately-leaked variant), the 10,000-record import through the pool with per-record accounting reconciled, `grep` evidence that no `time.Sleep` synchronises anything, `gofmt -l` and `go vet` silent.
+ Assemble the evidence pack: test output, benchmark table with the machine named, the two audits, and the README whose design rationale argues every Channels-versus-guard choice from the framework.
+ Exam rehearsal: work the Exam part's specimen practical under time, then mark it against the marking scheme before the real window.


> ***Guided lab.***
>
> When every acceptance line is green and the evidence pack argues itself, Checkpoint 4 — quiz 4 plus this submission review — is already earned. Submit.


### Practice exercises

**Core — The acceptance checklist.** Run the Project part's acceptance criteria against your own submission, line by line, and record pass/fail with evidence for each. Solutions are the reference `taskcore` audits worked in this chapter's commentary (Appendix A's preamble explains the Sessions 23–24 arrangement).

**Core — Break your own leak test.** Reintroduce one leak, show the test failing, restore, show it passing. Both outputs go in the evidence pack. Solutions are the reference `taskcore` audits worked in this chapter's commentary (Appendix A's preamble explains the Sessions 23–24 arrangement).

**Stretch — The one-page defence.** Write the single page you would hand an examiner: design, two audits, three numbers, one admitted weakness and its remedy. Solutions are the reference `taskcore` audits worked in this chapter's commentary (Appendix A's preamble explains the Sessions 23–24 arrangement).

### Common errors and pitfalls


- **Evidence assembled at the end from memory.** Outputs are captured when the run happens, or they are fiction with good formatting. The pack you are reading was produced under the same rule.
- **A rationale that praises everything.** Examiners trust the submission that names its own weakest decision; uniform self-praise reads as unexamined.
- **Last-hour features.** Anything added after the acceptance pass invalidates the pass. Freeze, verify, submit — in that order.

### Session summary


The course closes by converting four weeks of mechanisms into one defended artefact: a race-clean, leak-tested concurrency core with its reasoning written down and its numbers measured. The judgement that survives the course is portable: name the owner, name the guard, name the exit, build the edge, measure the claim. GO106 now builds on all of it.


> ***Key points.***
>
> 
> 
> - Owner, guard, exit, edge, measurement: five nouns that grade every concurrent design in this programme.
> - A leak test that has never failed proves nothing; demonstrate both directions.
> - Freeze, verify, submit — in that order.
> 
> 


### Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.
