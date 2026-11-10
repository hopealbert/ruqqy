## Chapter 22 — Stdlib vs frameworks: the honest evaluation

**Objectives.** By the end of this session you can benchmark two implementations of the same endpoint honestly; weigh dependency cost, binary size, ecosystem, explicitness and failure behaviour with numbers attached; and write an architecture decision record a reviewer can challenge.

**Time budget.** About 2 hours: 45 minutes analysis, 75 minutes hands-on.

### Theory

#### What counts as evidence

Chapter 21 produced behavioural evidence: a divergence table probed from running servers. This chapter adds the other three kinds, and teaches their limits:

- **Performance.** A benchmark of the list endpoint through both implementations (the project's own benchmark file, run during this pack's verification): stdlib **523,883 ns/op**, Gin **442,428 ns/op**, both ~6.8 KB/op and 23 allocations/op, at `-benchtime 200x` on a shared, loaded machine. Read those numbers like an engineer: the gap is within the noise this machine produces between runs, the allocations are identical, and the endpoint's real cost is store + JSON work, not routing. The honest conclusion is **performance does not decide this choice at this scale** — and knowing how to reach that conclusion (measure both, on the same handler logic, and report the conditions) is worth more than either number. Frameworks are rarely chosen on routing nanoseconds; they are chosen on what they do to the other 95% of the work.
- **Weight.** Measured on this project: the stdlib binary is **10,183,405 bytes** with **205** transitive dependency packages; the Gin binary is **31,669,236 bytes** with **323** packages, in a module graph of 56 modules. Three times the binary, ~120 more packages to audit, patch, and trust. For a container image and a supply-chain surface, that is a real, recurring cost — priced against real, recurring benefits below.
- **Ecosystem and team.** Gin brings a large middleware ecosystem, extensive documentation, countless tutorials, and hiring familiarity. The stdlib brings zero dependency risk, the fastest possible security response (it is Go itself), and — since the 1.22 mux — routing that covers most APIs' needs. For a team, "what does the next hire already know" is a legitimate engineering input, not a soft one.

#### Decide like it's a record, because it is

The deliverable is an Architecture Decision Record (ADR): context, options, the evidence for each criterion, the decision, and the consequences accepted. Its audience is the future maintainer who wants to relitigate — the ADR's job is to let them see the trade-off as it stood, so relitigation starts from evidence rather than folklore. The course's sample ADR (project appendix) decides **stdlib for this service**: one resource family, strict contract requirements that Gin's defaults oppose, a small team learning Go itself, zero-dependency operations. A different context — twenty resources, websockets, a team fluent in Gin — can honestly decide the other way with the same evidence table. The record grades the reasoning, not the winner.

Criteria checklist for your own ADR: behavioural fit (Chapter 21's table), performance (measured, with conditions), dependency and binary weight (counted), ecosystem needs actually present in the project (not hypothetical), team fluency, operational constraints, exit cost (how hard is switching later — note the Chapter 16 seam and Chapter 18 layout kept the HTTP surface replaceable, which is itself a decision worth recording).

### Worked example 1: the benchmark, run properly

```go
func BenchmarkStdlibListTasks(b *testing.B) { /* recorder + stdlib mux */ }
func BenchmarkGinListTasks(b *testing.B)    { /* recorder + Gin engine */ }
```

Both benchmarks drive the **same** store contents through each stack's handler chain with `httptest.ResponseRecorder` — same work, two surfaces. Run with `go test -bench . -benchmem`, repeated (`-count=3`) to see variance; report the conditions with the numbers (machine, load, benchtime). The verification run's figures are quoted above with their conditions attached; your lab re-runs them on your machine and your numbers supersede these in your ADR.


#### Worked example 1 — the benchmark file, in full

```go
package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"taskmanager/internal/tasks"
)

// Chapter 22 benchmarks: both implementations answer GET /tasks with
// the same store contents and the same JSON body. The point is the
// method — measure your own two implementations on your machine —
// not a universal verdict about frameworks.

func benchStore(b *testing.B) tasks.TaskStore {
	b.Helper()
	s, err := tasks.OpenFileStore(filepath.Join(b.TempDir(), "tasks.json"))
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		if _, err := s.Create("benchmark task"); err != nil {
			b.Fatal(err)
		}
	}
	return s
}

func BenchmarkStdlibListTasks(b *testing.B) {
	h := &tasks.Handlers{Store: benchStore(b)}
	mux := http.NewServeMux()
	h.Routes(mux)
	req := httptest.NewRequest("GET", "/tasks", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != 200 {
			b.Fatalf("status %d", rec.Code)
		}
	}
}

func BenchmarkGinListTasks(b *testing.B) {
	s := &server{store: benchStore(b)}
	engine := s.routes()
	req := httptest.NewRequest("GET", "/tasks", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != 200 {
			b.Fatalf("status %d", rec.Code)
		}
	}
}
```

### Guided lab: write the decision

1. Re-run the benchmarks (`-count=3`), build both binaries, and count dependencies (`go list -deps ./cmd/taskd | wc -l` and the Gin counterpart; `go list -m all | wc -l`). Record all figures with conditions.
2. Complete your findings list from Chapters 20–21 into the evidence table.
3. Write the project's ADR (one to two pages): context, options, evidence per criterion, decision, consequences. A sample structure and a completed example are in the appendices — write yours before reading the sample.


> ***Guided lab.***
>
> Checkpoint: ADR written with at least four criteria backed by numbers or probe rows gathered in this course — not assertions.


### Practice exercises

1. **(core)** Write benchmark pairs for create-task through both stacks (including strict decoding on both sides after Chapter 21's restoration) and report with conditions.
2. **(core)** In a short essay (300–400 words), argue the **opposite** of your ADR's decision as persuasively as the evidence allows. If you cannot, your evidence table has a gap — find it.
3. **(core)** Measure the supply-chain surface directly: binary sizes of both builds and `go list -m all` output for the module. Record the three figures in your ADR's evidence table (the pack's measured values are in the theory — verify yours match in kind).
4. **(stretch)** Repeat the benchmark under simulated contention (run a CPU load alongside) and report how the comparison moves. Write the sentence this teaches about benchmark conditions.

### Common errors and pitfalls

- **Benchmark theatre.** One run, tiny benchtime, on a loaded machine, reported to six significant figures. Conditions and repetition, or the number is marketing.
- **Choosing by ecosystem size alone.** A middleware you never install is not a benefit. Criteria must be needs the project actually has.
- **Ignoring exit cost.** "We'll never switch" is how surfaces get welded to domains. The seam and layout kept this port a two-day exercise; price that property.
- **An ADR with no consequences section.** Every decision accepts downsides; a record that lists none is advocacy, not engineering.

### Session summary

Measured honestly, performance is a wash at this scale; the deciding evidence is behavioural fit, dependency weight (10.2 MB/205 packages versus 31.7 MB/323), ecosystem needs, team fluency, and exit cost. The ADR turns Chapters 20–21's probing into a defensible, challengeable decision — the course's sample chooses the standard library for this service, on this evidence.


> ***Key points.***
>
> 
> - Measure both implementations on the same work, with conditions stated, or do not quote numbers.
> - At API scale, behaviour and weight usually outrank routing speed.
> - The ADR is the deliverable: context, options, evidence, decision, consequences.
>
