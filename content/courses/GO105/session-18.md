## Chapter 18 — errgroup: coordinated groups with error propagation

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** run a group of tasks that fail together; derive a cancelling context from the first error; bound group concurrency


### Theory

#### The gap in the standard library

Chapter 6's WaitGroup coordinates completion but carries no error and cancels nothing; Chapter 13's context cancels but collects no result. The recurring real shape — **run N tasks; if any fails, stop the rest and tell me the first error** — needs both at once, hand-rolled as a results channel, a cancel, and careful plumbing to keep `Wait` reachable on every path. It is the most-rewritten fifteen lines in Go, and its hand-rolled versions share a failure mode: an early return that forgets to wait, leaking the group it meant to cancel.

`golang.org/x/sync/errgroup` — the course's one external package, arriving only now, after you have built its semantics by hand, per the programme's stdlib-first approach rule — is that pattern as a library:

- `errgroup.WithContext(ctx)` returns a group and a **derived context** that is cancelled the moment the first task returns an error. Fail-fast is not a loop you write; it is the wiring.
- `g.Go(f)` launches `f` as a group member. `g.Wait()` blocks until all members return and yields the **first** error — later errors are discarded by design; if the caller needs all of them, collecting inside the tasks is the honest variant, and exercise 18.3 says so plainly.
- `g.SetLimit(n)` bounds concurrency: at most **n** task bodies run at once, and `Go` **blocks** when the limit is reached — which is backpressure (Chapter 17) surfacing in the caller's goroutine, where it belongs. (`TryGo` is the non-blocking admission: it reports refusal instead of blocking, for callers who would rather shed than wait.)
- A group is single-use and must not be copied; `Wait` must be called for the derived context's cancellation to be guaranteed released — the library keeps the same `defer`-era discipline as everything else in this course.

#### When the dependency is earned

Hand-rolled remains right for shapes errgroup does not express: partial success with per-item results, errors that must all be collected, dynamic task graphs. Reach for errgroup when the shape is exactly "a set of tasks that succeed together or fail together" — batch validation, parallel loads, multi-part uploads, and this course's project importer (Chapter 23), where the first invalid file must abort ten thousand records' worth of in-flight work.
#### Worked example: Fail-fast batch validation


`errgroup` version first this time, because you built the hand-rolled one in the lab of Chapter 6 patterns and in this chapter's lab below. Watch the bad batch: the "pears,many" record fails, the derived context cancels, and `Wait` returns that first error — not a list, not the last error, the first. Siblings check `gctx.Err()` so they stop spending work on a batch already doomed; without that check they would run to completion anyway (cancellation is cooperative — Chapter 13's rule does not retire just because a library arrived).

```go
package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"
)

// Fail-fast batch validation: the first invalid record cancels
// the derived context, so sibling validations stop early instead
// of finishing work whose result will be thrown away. Wait
// returns the FIRST error, not a list.
func validateAll(ctx context.Context, records []string) error {
	g, gctx := errgroup.WithContext(ctx)
	for _, r := range records {
		g.Go(func() error {
			if err := gctx.Err(); err != nil {
				return err // a sibling already failed: stop
			}
			parts := strings.Split(r, ",")
			if len(parts) != 2 {
				return fmt.Errorf("record %q: want name,amount", r)
			}
			if _, err := strconv.Atoi(parts[1]); err != nil {
				return fmt.Errorf("record %q: amount not a number", r)
			}
			return nil
		})
	}
	return g.Wait()
}

func main() {
	good := []string{"apples,10", "pears,4", "figs,7"}
	bad := []string{"apples,10", "pears,many", "figs,7"}
	fmt.Println("good batch:", validateAll(context.Background(), good))
	fmt.Println("bad batch :", validateAll(context.Background(), bad))
}```
Real output of a verified run:

```text
good batch: <nil>
bad batch : record "pears,many": amount not a number
```
=== Worked example: SetLimit, measured


Twelve tasks, limit three, and a peak-concurrency counter built from atomics and a CAS loop (Chapter 12, earning its keep) to *prove* the bound rather than assert it: the captured peak is at most 3 — the run shows the exact peak observed. `Go` blocked the launching loop whenever three were already running: no queue, no extra goroutines, just the caller waiting its turn to admit more work.

```go
package main

import (
	"context"
	"fmt"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

// SetLimit bounds the group: at most N functions run at once and
// Go blocks when the limit is reached. Bounded concurrency with
// first-error cancellation is the shape of most real batch jobs.
// The busy loop is the unit of work: long enough that tasks
// genuinely overlap, so the peak counter can prove the bound.
func main() {
	var running, peak atomic.Int64
	g, _ := errgroup.WithContext(context.Background())
	g.SetLimit(3)
	for i := 0; i < 12; i++ {
		g.Go(func() error {
			cur := running.Add(1)
			for {
				p := peak.Load()
				if cur <= p || peak.CompareAndSwap(p, cur) {
					break
				}
			}
			sink := 0
			for k := 0; k < 3_000_000; k++ {
				sink += k
			}
			_ = sink
			running.Add(-1)
			return nil
		})
	}
	fmt.Println("err:", g.Wait(), "| tasks: 12 | peak concurrent (limit 3):", peak.Load())
}```
Real output of a verified run:

```text
err: <nil> | tasks: 12 | peak concurrent (limit 3): 3
```

### Guided lab


Work in a fresh module (`go mod init lab18`, then `go get golang.org/x/sync`).

+ Build the batch validator twice: hand-rolled (results channel + manual cancel + WaitGroup) and with errgroup. Compare line counts honestly, and diff their failure paths: inject a failing record in position 1, middle and last of 100, and record how much work each version wastes in each position.
+ Add `SetLimit(3)` to the errgroup version and re-run the waste measurement; the peak counter from example 2 is your instrument.
+ Sabotage drill: delete the `Wait` call from a copy and describe — then demonstrate with a goroutine count — what leaks and why the library cannot save a caller who never waits.


> ***Guided lab.***
>
> The errgroup version is markedly shorter and wastes no more work than the hand-rolled one in any failure position. Checkpoint 3's lab check is exactly this comparison, submitted.


### Practice exercises

**Core — TryGo admission (Solution 18.1).** Use TryGo under a SetLimit of 1 and state what its boolean means and what a caller who is refused should do instead of spinning. Solutions are in Appendix A.

**Core — The honest comparison (Solution 18.2).** Run a trivial group to completion and summarise, in the terms of this chapter, what errgroup removes versus what it cannot do. Solutions are in Appendix A.

**Stretch — First error, by design (Solution 18.3).** Show Wait returning the first error from a two-task group, and state the pattern for callers who genuinely need every error. Solutions are in Appendix A.

### Common errors and pitfalls


- *Forgetting `Wait`.* No Wait, no error, no guarantee the group finished — and a goroutine census that indicts you. It is `wg.Wait`'s discipline in a new uniform.
- **Ignoring the derived context.** Tasks that never consult `gctx` run to completion after the first failure; errgroup cancels the **context**, and Chapter 13's cooperativeness rule does the rest — or doesn't.
- **Reusing a group after Wait, or copying one.** Single-use, by pointer, like a WaitGroup — because it contains one.
- **Expecting all errors.** Wait returns the first. Design for it or collect inside.

### Session summary


`errgroup` packages the course's recurring pattern — a task set that fails together — with first-error propagation, a derived context cancelled on that first error, and bounded admission through `SetLimit`/`TryGo`. It earns its place as the course's single external dependency because you have already built its semantics by hand and can therefore see precisely what it removes: the plumbing where hand-rolled groups leak and forget to cancel.


> ***Key points.***
>
> 
> 
> - WithContext + Go + Wait: the first error cancels the tree and is the one returned.
> - SetLimit blocks the caller — backpressure at the right address.
> - errgroup cancels contexts, not goroutines: tasks must still cooperate.
> - Checkpoint 3 closes this week: hand-rolled versus errgroup, measured, is the graded artefact.
> 
> 


### Recommended videos

- **Google I/O 2013 — Advanced Go Concurrency Patterns** — Sameer Ajmani (32:50). The advanced patterns talk's shutdown material is errgroup's semantics told before the package existed. https://www.youtube.com/watch?v=QDDwwePbDtw

- **Go Sync or Go Home: Advanced Concurrency Techniques for Better Go Programs** — Yarden Laifenfeld (27:29). The x/sync section tours errgroup alongside the sync primitives from Chapters 11 and 12. https://www.youtube.com/watch?v=4RLXvqJtFio
