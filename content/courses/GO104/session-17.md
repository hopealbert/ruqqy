## Chapter 17 — The race detector

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Define a data race precisely, in happens-before terms.
- Run the race detector and read its report: both accesses, both goroutines, the missing synchronisation.
- State exactly what the detector cannot establish — unexecuted interleavings, deadlocks, logic-level races.

### Theory

#### What a data race is

A data race occurs when two goroutines access the same memory location concurrently, at least one access is a write, and the accesses are not ordered by a happens-before relationship. Each clause does work. Same location: two variables are never a race. Concurrently: accesses ordered by synchronisation — a mutex unlock happening before the next lock, a channel send before its receive, a `WaitGroup` done before its wait returns — are safe even if the wall clock overlaps. At least one write: concurrent reads are fine. The Go memory model's practical content for this course is that list of ordering edges; GO105 will build concurrent designs on it, but the diagnostic skill belongs here, because you cannot debug what you cannot define.

#### What the detector does

Compiling with `-race` instruments every memory access in the program: the runtime tracks, for each location, which goroutines have read and written it and under what synchronisation, and reports when it observes an unordered conflicting pair. Two consequences follow from the mechanism. The cost is real — substantial slowdown and multiplied memory use — which is why the detector belongs in test runs and CI gates rather than in production binaries. And the guarantee is bounded in a way you must be able to state precisely: the detector observes the interleavings that actually execute. A passing `-race` run means **these executions** were race-free. It does not prove the program has no races — a path not taken, a timing not hit, is a race not seen. Race-free also does not mean correct: two goroutines can be perfectly synchronised and still deadlock, and a synchronised program can still implement the wrong logic (a **logic race**, such as check-then-act across two separately locked operations, which no memory-level detector can see).

#### Reading the report

A race report is two stack traces and a preamble. The preamble names the kind of access (write/read) and the address. The first trace shows one access: the goroutine, the function chain, the source line. The second shows the conflicting access. Below, the report shows when each goroutine was created. Read it as a sentence: **this line wrote, this line read (or wrote), and nothing ordered them.** The fix is always one of three shapes — confine the data to one goroutine, share it through a channel, or guard it with synchronisation — and Session 18's concern, testing such code, starts from being able to produce and read this report on demand. You have already met a miniature in Example 3.2; Example 17.1 is the canonical full-size version.

### Worked examples

#### Example 17.1 — The two-goroutine counter, indicted

The canonical race: two goroutines each incrementing one shared counter a thousand times, with a `WaitGroup` correctly awaiting completion — and no synchronisation on the counter itself. The captured run is the detector's full report plus the program's wrong answer.

File: `main.go`

```go
package main

import (
	"fmt"
	"sync"
)

// BROKEN ON PURPOSE: two goroutines update one int with no synchronisation.
func main() {
	counter := 0
	var wg sync.WaitGroup
	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				counter++
			}
		}()
	}
	wg.Wait()
	fmt.Println("counter =", counter)
}
```

Three observations. First, the `WaitGroup` is innocent: it orders the **end** of the goroutines against `main`'s print, and orders nothing between the goroutines themselves. Second, the final count in a racy run is essentially never 2000 — increments are read-modify-write sequences, and interleaved sequences lose updates. Third, the exit status: a program under `-race` that reports a race exits non-zero (66), which is what makes the detector a CI gate rather than a suggestion. In the fixed companion (in the same codecheck area, `ex17fixed`), a mutex guards the increment and the identical run prints `counter = 2000` with no report — confinement, channel, or mutex; here mutex is the honest minimal fix, and GO105 will teach you to choose among the three by design rather than by habit.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go run -race .
counter = 2000
==================
WARNING: DATA RACE
Read at 0x00c0000180c8 by goroutine 9:
  main.main.func1()
      deliverables/packs-work/GO104/codecheck/ex17/main.go:17 +0x99

Previous write at 0x00c0000180c8 by goroutine 8:
  main.main.func1()
      deliverables/packs-work/GO104/codecheck/ex17/main.go:17 +0xab

Goroutine 9 (running) created at:
  main.main()
      deliverables/packs-work/GO104/codecheck/ex17/main.go:14 +0x78

Goroutine 8 (finished) created at:
  main.main()
      deliverables/packs-work/GO104/codecheck/ex17/main.go:14 +0x78
==================
Found 1 data race(s)
exit status 66
[exit 1]
```

### Reading the evidence

Example 17.1's race report is the full-scale version of Chapter 3's miniature, and it rewards the same grammar at production size. Two goroutines — one spawned by the HTTP-adjacent worker path, one by the test's own driver — access the same counter with no happens-before edge between them. Read the report in the order the chapter prescribes: first the two **access lines** (write versus read, addresses identical), then each stack from the bottom frame upward until you reach code you own, then the goroutine **creation** lines at the end of each block — the most-skipped and most valuable part, because they tell you which subsystem started each racer, and therefore where a synchronisation edge could honestly be introduced. Three reading traps deserve naming. The addresses will differ on every run; never search code or issues by address. The interleaving shown is the one that **happened**, not the only one that can; fixing by rearranging the observed order is superstition. And the report's existence proves the detector observed an actual racing execution — it is not a static suspicion — while its absence, per the chapter's limit, proves only that these executions were clean. The fixed version's output is the report's mirror image: no warning, exit status zero, and a counter whose final value is **also** asserted — because a race fixed by luck and a race fixed by design produce identical silence, and only the assertion separates them.

### Guided lab

1. Run the provided two-goroutine counter under `-race`. Save the full report.
2. Annotate the report in your project notes, line by line: the address, each access (which goroutine, which source line, read or write), each goroutine's creation point, and the sentence that summarises the missing synchronisation.
3. Fix the counter by each of the three shapes in turn (confinement with per-goroutine totals, a channel, a mutex), running `-race` after each. Record which the codecheck fixed version uses and why it is the minimal change here.
4. Run your full project suite under `-race` and capture the clean log. Any report is a finding to triage today, not to file away.
5. Run your project's full suite under `-race` and file the verdict with the chapter's precision: what was established, over which executions, and which paths the suite never drove concurrently.
6. Deliberately reintroduce a race in a scratch copy (an unsynchronised counter suffices) and capture the report; annotate its two stacks with the chapter's reading order before deleting the copy.


> ***Guided lab.***
>
> Checkpoint: your notes contain a race report you can read cold — both accesses, both goroutines, the missing ordering edge named — and your project's `-race` run is clean and captured.


### Practice exercises

- **(core)** Construct a race that the detector misses on a short run because the conflicting path rarely executes (a conditional branch taken on rare input). Demonstrate the miss, then make the execution deterministic enough for the detector to catch it, and explain the general lesson for CI run counts.
- **(core)** Write the logic-race counterpart: two correctly mutex-guarded operations whose **combination** (check balance, then debit) is unsafe across goroutines. Show `-race` staying silent while the invariant breaks, in a test or a comment-documented demonstration.
- **(stretch)** Measure the detector's cost on your project's suite: wall time and a benchmark line with and without `-race`. Write the CI implication in two sentences — where in the gate order (Session 24) the race run belongs, given its cost.
- **(stretch)** A data race is reported in code protected by a mutex — the report shows both accesses **inside** critical sections of what looks like the same lock. Give two distinct mechanisms by which this is possible, and the inspection you would perform for each before touching the code.

### Common errors and pitfalls

The detector's blind spots are the session's examination material, so they bear repetition in practical form. Unexecuted code is unexamined code: a `-race` run over tests that never drive the concurrent path proves nothing about it. Deadlocks are silent: the detector is not a deadlock finder (a wedged program under test is usually caught by a test timeout, which is a different instrument). And a data race on a **copy** is not a race on the original — value semantics save you more often than newcomers expect, and pointer sharing undoes the saving just as often.

A practical trap: building the test binary without `-race` out of habit (`go test` after `go test -race`) and quoting the uninstrumented run as evidence. Evidence commands in this course are written out in full, every time, for exactly this reason.

### Session summary

A data race is unordered concurrent access to one location with a write involved. The race detector instruments accesses and reports observed violations with both stack traces; it is exact about what it saw and silent about what never executed, about deadlocks, and about logic-level races. Read the report as a sentence, fix by confinement, channel, or mutex, and run the detector where CI cannot skip it.


> ***Key points.***
>
> - Race = same location + concurrent + a write + no happens-before edge.
> - The report is two accesses and a missing ordering. Learn to read it cold.
> - `-race` green means these executions were clean — nothing more.
> - Race-free is not correct: deadlocks and logic races live elsewhere.


### Recommended videos

- **Go Concurrency: Goroutines, Channels, and a Live Race Condition** — Code Tech (≈16 min). The live corruption at 7:25 and the detector segment at 8:42 are this session's counter example performed on stage — watch the report you have just learned to read appear in real time. https://www.youtube.com/watch?v=QM0F-LRnnGk
