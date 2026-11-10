## Chapter 9 — Data races and the Go memory model

**Time budget:** 45 minutes theory / 75 minutes hands-on. **Objectives:** define a data race formally; state the happens-before relationships this course relies on; read a race-detector report line by line


### Theory

#### The definition, precisely

A **data race** exists when two goroutines access the same memory location concurrently, at least one access is a write, and there is no **happens-before** edge ordering the two accesses. Every clause matters. Two reads cannot race. Accesses ordered by synchronisation cannot race. And "concurrently" is a statement about the memory model's partial order, not about wall-clock simultaneity: two accesses an hour apart race if nothing orders them, and two accesses in the same nanosecond do not race if a lock orders them.

The stakes are higher than a wrong number. The Go memory model makes **no guarantees at all** about a program containing a data race: not "the value might be stale", but the compiler and CPU may reorder, cache, tear or invent observations in ways that void ordinary reasoning. This is why the course treats "it is only a counter" and "it is only a flag" as disqualifying sentences (exercise 9.3's flag-publication drill exists because a spun-on racy bool can, in principle, never observe the write).

#### Happens-before: the edges you can build

Within one goroutine, statements happen in program order. Between goroutines, only synchronisation creates edges:

- A send on a channel happens before the matching receive completes (Chapter 3).
- `Mutex.Unlock` happens before a subsequent `Lock` of the same mutex returns.
- `WaitGroup.Done` happens before the `Wait` it unblocks returns; `Once.Do`'s function happens before every `Do` return.
- Atomic operations behave as if sequentially consistent and create edges consistent with that order (Chapter 12).
- Closing a channel happens before a receive that returns zero **because** the channel is closed.

Designing concurrent code **is** choosing these edges deliberately. Fixing a race is not "add a lock somewhere"; it is deciding which edge should order these two accesses, then building exactly that edge.

#### The race detector: what it proves and what it cannot

The detector (ThreadSanitizer's algorithm in Go clothing) instruments memory accesses and lock/channel operations, tracks the happens-before graph of the execution **that actually ran**, and reports when it observes two unordered accesses to one location, printing both stack traces: the write, the earlier access it raced with, and the `main` frames that launched both goroutines. Read a report top to bottom in that spirit: two accesses, the missing edge, the fix.

Its honesty cuts both ways. A report is **proof** of a race (the detector does not cry wolf about the executions it observes). Silence is **not** proof of absence: a race whose interleaving never executed under the detector leaves no trace. That asymmetry drives the testing discipline of Chapter 21 — `-race` plus `-count`, varied load, varied `GOMAXPROCS` — and the design discipline of the whole course: races are prevented by construction wherever possible, because detection is inherently partial. Cost note: the detector multiplies CPU and memory use severalfold; it belongs in tests and staging, not production binaries.
#### Worked example: Race autopsy 1: the counter


Ten goroutines each increment one shared `int` 1,000 times: `counter++` is load, add, store, and two goroutines loading the same value both store it back, losing an update. In plain runs the total usually lands short of 10,000; the captured race-detector run below happened to print exactly 10,000 — and the detector still reported the race, because the race is the **absence of a guarantee**, not a guarantee of a wrong answer. A racy program that prints the right number today is not fixed; it is unlucky at being caught. Below is the captured detector report from this pack's verification run (goroutine numbers and addresses vary between runs; the two stack traces and the missing edge do not). The report's anatomy: goroutine 11's write at `main.go:20`, goroutine 10's earlier write at the same line, both launched from `main.go:16`.

```go
package main

import (
	"fmt"
	"sync"
)

// DELIBERATELY RACY: counter++ is three operations (load, add,
// store). Two goroutines interleave them with no synchronisation,
// which is a data race: accesses to the same location, at least
// one a write, with no happens-before edge between them.
func main() {
	var counter int
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				counter++
			}
		}()
	}
	wg.Wait()
	fmt.Println("counter (expect lost updates):", counter, "of 10000")
}```
Real output of a verified run:

```text
counter (expect lost updates): 10000 of 10000
==================
WARNING: DATA RACE
Read at 0x00c0000a6028 by goroutine 8:
  main.main.func1()
      deliverables/packs-work/GO105/codecheck/ch09-ex1-bad/main.go:20 +0x99

Previous write at 0x00c0000a6028 by goroutine 17:
  main.main.func1()
      deliverables/packs-work/GO105/codecheck/ch09-ex1-bad/main.go:20 +0xab

Goroutine 8 (running) created at:
  main.main()
      deliverables/packs-work/GO105/codecheck/ch09-ex1-bad/main.go:17 +0x84

Goroutine 17 (finished) created at:
  main.main()
      deliverables/packs-work/GO105/codecheck/ch09-ex1-bad/main.go:17 +0x84
==================
Found 1 data race(s)
exit status 66
```
=== Worked example: The same program, race removed by design


Every increment now happens inside one mutex's critical section, so each pair of accesses is ordered by a Lock/Unlock edge. Run under `-race` (as this pack did — the capture below is a race-detector run, not a plain one): no report, and the total is exactly 10,000 on every run. The detector's silence here is meaningful *combined with* the design: the critical section makes the interleavings that could lose an update unrepresentable.

```go
package main

import (
	"fmt"
	"sync"
)

// The same program with the race removed by design: every access
// to counter happens inside the same mutex's critical section,
// which creates the happens-before edges the racy version lacked.
func main() {
	var mu sync.Mutex
	var counter int
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Println("counter (mutex):", counter, "of 10000")
}```
Real output of a verified run:

```text
counter (mutex): 10000 of 10000
```
#### Worked example: Race autopsy 2: concurrent map writes


Go maps are not safe for concurrent use, deliberately: the runtime's internal invariants assume single-goroutine access, so beside detector reports this shape can also end in `fatal error: concurrent map writes` — a crash, not a wrong answer. Four goroutines write disjoint key ranges, which changes nothing: the race is on the map's internal structure, not on "the same key". Disjointness of **keys** is not synchronisation. (The fix shapes: one mutex around the map, or a map owned by one goroutine, Chapter 10; `sync.Map` for its two specific workloads, Chapter 11.)

```go
package main

import (
	"fmt"
	"sync"
)

// DELIBERATELY RACY: concurrent map writes. Go maps are not safe
// for concurrent use; beside the race report this can also crash
// with "fatal error: concurrent map writes".
func main() {
	m := make(map[int]int)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for j := 0; j < 250; j++ {
				m[base+j] = j
			}
		}(i * 250)
	}
	wg.Wait()
	fmt.Println("entries written:", len(m))
}```
Real output of a verified run:

```text
entries written: 1000
==================
WARNING: DATA RACE
Write at 0x00c0000a80f0 by goroutine 8:
  runtime.mapassign_fast64()
      src/internal/runtime/maps/runtime_fast64.go:182 +0x0
  main.main.func1()
      deliverables/packs-work/GO105/codecheck/ch09-ex3-bad/main.go:19 +0xb3
  main.main.gowrap1()
      deliverables/packs-work/GO105/codecheck/ch09-ex3-bad/main.go:21 +0x38

Previous write at 0x00c0000a80f0 by goroutine 10:
  runtime.mapassign_fast64()
      src/internal/runtime/maps/runtime_fast64.go:182 +0x0
  main.main.func1()
      deliverables/packs-work/GO105/codecheck/ch09-ex3-bad/main.go:19 +0xb3
  main.main.gowrap1()
      deliverables/packs-work/GO105/codecheck/ch09-ex3-bad/main.go:21 +0x38

Goroutine 8 (running) created at:
  main.main()
      deliverables/packs-work/GO105/codecheck/ch09-ex3-bad/main.go:16 +0x88

Goroutine 10 (finished) created at:
  main.main()
... [trimmed]
```

=== Worked example: Worked example 9.4 — Autopsy IV: the slice append that 'only adds different elements'


The final autopsy is the most optimistic bug of the four: appending *different elements* to a shared slice, defended in code review as "they never touch the same slot". But append is not a slot operation — it is a transaction on the header: read pointer/length/capacity, maybe grow, write the element, store the header back. Two goroutines running that transaction concurrently race on the header itself before any slot is involved, which is why the report below fires on the append line, read against write, even though the elements differ.

```go
package main

import (
	"fmt"
	"sync"
)

// DELIBERATELY RACY: two goroutines append to one slice. Append
// reads the header (pointer, len, cap), may write a new backing
// array, then stores the header back: three shared accesses with
// no synchronisation, so elements are lost AND the header itself
// races. "We append different elements" is not synchronisation.
func main() {
	items := []int{}
	var wg sync.WaitGroup
	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				items = append(items, base+i)
			}
		}(g * 1000)
	}
	wg.Wait()
	fmt.Println("appended (want 200):", len(items))
}```
Real output of a verified run:

```text
appended (want 200): 200
==================
WARNING: DATA RACE
Read at 0x00c0000ac030 by goroutine 8:
  main.main.func1()
      deliverables/packs-work/GO105/codecheck/ch09-ex4-bad/main.go:21 +0xe5
  main.main.gowrap1()
      deliverables/packs-work/GO105/codecheck/ch09-ex4-bad/main.go:23 +0x38

Previous write at 0x00c0000ac030 by goroutine 9:
  main.main.func1()
      deliverables/packs-work/GO105/codecheck/ch09-ex4-bad/main.go:21 +0x17c
  main.main.gowrap1()
      deliverables/packs-work/GO105/codecheck/ch09-ex4-bad/main.go:23 +0x38

Goroutine 8 (running) created at:
... [trimmed]
```


Note this capture's first line before the report: `appended (want 200): 200` — the count came out **right** in the very run the detector condemned. Chapter 9's law, one final time: the race is the missing edge, not the wrong total. The fix is one of the now-familiar three — a mutex around the append, confinement of the slice to an owner goroutine, or per-goroutine slices merged after a `Wait` — and the exercise set asks you to build and defend the third.

### Guided lab


Work in a fresh module (`go mod init lab09`).

+ Race autopsy drill: for each broken program in this chapter, before running anything, write down (a) the shared location, (b) the two accesses, (c) the missing edge, (d) your fix. Then run under `-race` and mark your prediction against the report.
+ Add the remaining two autopsies yourself: (i) a racy slice append — two goroutines appending to one slice header, losing elements **and** racing; fix it by collecting through a channel. (ii) a check-then-act — `if !ready { initialise() }` from two goroutines; fix it so initialisation provably happens once (you will meet the industrial tool for this in Chapter 11).
+ For one fixed program, write the sentence that names its happens-before edge. If you cannot, the fix is luck, not design.


> ***Guided lab.***
>
> Each report you annotate should name the same line for both stack traces' user frames in the counter and map cases — same line does not mean same access; it means same **location**, reached concurrently. Your check-then-act fix must never initialise twice across `-count=20` race runs.


### Practice exercises

**Core — Capped list, one lock (Solution 9.1).** Ten goroutines each append their value only if the shared list has room for it, check and act inside one critical section. The final length must be exactly the cap. Solutions are in Appendix A.

**Core — An edge you can point at (Solution 9.2).** A goroutine writes 42 to a plain variable, then closes a channel; main receives from the channel and prints the variable. Explain which edge makes 42 guaranteed. Solutions are in Appendix A.

**Stretch — Publish by closing, not by flag (Solution 9.3).** Replace a racy boolean publication flag with a channel close. State why the flag version is not 'basically fine'. Solutions are in Appendix A.

### Common errors and pitfalls


- **Reading only the top of a race report.** The second stack trace ("Previous write at...") is half the diagnosis: the bug lives **between** the two traces, in the edge that does not exist.
- **"The detector found nothing."** It found nothing **in that run**. Absence of report plus high `-count` stress plus an edge you can name is confidence; a single quiet run is weather.
- **Fixing races by sprinkling locks.** A mutex added at the wrong granularity creates Chapter 19's deadlocks while leaving some accesses unguarded. Fix the design (ownership, confinement, or one named guard), then lock precisely that.
- **Benign-race folklore.** There are no benign data races in Go: the memory model's promises are void in a racy program, all of them, not just the ones about the raced variable.

### Session summary


A data race is two accesses to one location, at least one a write, with no happens-before edge between them. The memory model rewards programs that build their edges deliberately — channel hand-offs, lock pairs, Done/Wait, Once, atomics — and promises nothing to programs that do not. The race detector proves races it observes and can never prove their absence, which is why this course prevents by construction and detects as a backstop.


> ***Key points.***
>
> 
> 
> - Race = same location + a write + no ordering edge. Wall-clock timing is irrelevant to the definition.
> - Every fix is an edge: name it, then build exactly it.
> - A detector report is proof. Detector silence is a run that got lucky or was designed well — know which.
> - Concurrent map writes can crash the process, not just corrupt the answer.
> 
> 


### Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.
