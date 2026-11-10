## Chapter 20 — Goroutine leaks: the slow bleed

**Time budget:** 35 minutes theory / 85 minutes hands-on. **Objectives:** enumerate the leak patterns; prove a component leak-free (or find its leak) with goroutine counts and profiles


### Theory

#### The leak: a goroutine that outlives its purpose

A goroutine **leaks** when it stays blocked forever on work that will never arrive: a send nobody receives, a receive nobody sends to (or closes), a nil channel, a WaitGroup that never reaches zero, an `errgroup` whose `Wait` is never called. It is not freed — goroutines are not garbage-collected — and it pins everything its stack and closures reference. One leak is invisible. A leak **per request** is a countdown: memory and goroutine count climbing in a straight line until the process is restarted or dies. Leaks, not dramatic crashes, are how long-lived Go services usually end.

The canonical shapes, all of which you have already met as near-misses in earlier chapters: the **abandoned pipeline stage** (Chapter 15: consumer left early, producer wedged on send); the **result nobody collected** (Chapter 7's unbuffered timeout channel: the late sender blocks forever); the **forgotten ticker/timer resources** (Chapter 8); the **owner goroutine with no exit** (Chapter 5); the **group never waited** (Chapters 6 and 18).

#### Detection without new dependencies

Two instruments, both already yours. **Counts:** `runtime.NumGoroutine()` before and after exercising a component — the delta must return to zero (after a brief settle and a `runtime.GC()` to clear stragglers), and the assertion belongs in the test suite as a **leak-regression test**, so the leak that was fixed once cannot silently return. **Profiles:** when the count disagrees, the goroutine profile (`runtime/pprof`'s `Lookup("goroutine")`, or a full stack dump) answers "which goroutines, blocked on what" — the leaked ones will be sitting in the states Chapter 19 taught you to read, at stack frames inside the suspect component.

The ecosystem's common packaging of the count check is `go.uber.org/goleak`, named here per the programme's approach rule: it is a good library and you may adopt it at work — after this chapter, because the manual method is the assessed skill and because `goleak` adds nothing you cannot now explain line by line. What no tool can do is decide **where** the exit should have been: that is design, and it is the same question this course has asked since Chapter 5 — name every goroutine's exit, in the same sitting as its birth.
#### Worked example: The abandoned generator


The Chapter 15 generator without its cancellation select. The consumer takes three values and leaves; the generator stays on its next send for the remaining life of the process — and the program **proves** it with a count delta of exactly 1 before exiting. Scale the shape in your mind: one of these per HTTP request is a memory graph with a slope.

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

// DELIBERATELY LEAKY: this generator has no way to be told to
// stop. The consumer reads 3 values and walks away; the
// generator stays blocked on send forever. Nothing collects it:
// it and everything it references live for the process lifetime.
func naturals() <-chan int {
	out := make(chan int)
	go func() {
		for i := 1; ; i++ {
			out <- i // after the consumer leaves, this blocks forever
		}
	}()
	return out
}

func main() {
	before := runtime.NumGoroutine()
	ch := naturals()
	for i := 0; i < 3; i++ {
		<-ch
	}
	time.Sleep(20 * time.Millisecond)
	fmt.Println("goroutines before:", before, "after consumer walked away:", runtime.NumGoroutine())
	fmt.Println("delta = 1: the generator leaked")
}```
Real output of a verified run:

```text
goroutines before: 1 after consumer walked away: 2
delta = 1: the generator leaked
```
=== Worked example: The same generator, with its exit restored


Add the `done` select and the closing handshake and the delta returns to zero. Note the closing subtlety: after `close(done)`, the main goroutine *drains* `ch` until the generator closes it — the close of `out` is the generator's signed confession that it has exited, which is what makes the assertion exact rather than hopeful.

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

// The fixed generator: it selects on done while sending, so the
// consumer can always unwedge it. The leak test asserts the
// goroutine count returns to its baseline.
func naturals(done <-chan struct{}) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; ; i++ {
			select {
			case out <- i:
			case <-done:
				return
			}
		}
	}()
	return out
}

func main() {
	before := runtime.NumGoroutine()
	done := make(chan struct{})
	ch := naturals(done)
	for i := 0; i < 3; i++ {
		<-ch
	}
	close(done)
	for range ch { // wait until the generator closes out: it exited
	}
	time.Sleep(20 * time.Millisecond)
	fmt.Println("goroutines before:", before, "after clean stop:", runtime.NumGoroutine())
}```
Real output of a verified run:

```text
goroutines before: 1 after clean stop: 1
```

#### Worked example: Worked example 20.3 — The profile: which goroutines, blocked where


One more instrument completes the leak hunt. The count tells you **how many** extra goroutines exist; the goroutine profile tells you **which ones and why they cannot move**. This program leaks the chapter's generator deliberately, then writes the profile in `debug=2` format — the same textual form as a SIGQUIT dump. Two goroutines exist: the main goroutine, caught in the act of printing the profile, and goroutine 19, parked in `chan send` inside the generator at the exact send line, with its `created by` frame naming its birthplace. That is the whole diagnosis in eight lines: shape (blocked send), site (the generator), and provenance (created by `naturals`), from one capture.

```go
package main

import (
	"fmt"
	"os"
	"runtime/pprof"
	"time"
)

// The goroutine profile answers the question the count cannot:
// not "how many extra?" but "which goroutines, blocked where?"
// This program leaks one generator, then dumps every goroutine.
func naturals() <-chan int {
	out := make(chan int)
	go func() {
		for i := 1; ; i++ {
			out <- i // no exit: leaks the moment the consumer leaves
		}
	}()
	return out
}

func main() {
	ch := naturals()
	for i := 0; i < 3; i++ {
		<-ch
	}
	time.Sleep(20 * time.Millisecond)
	fmt.Println("=== goroutine profile (debug=2) ===")
	_ = pprof.Lookup("goroutine").WriteTo(os.Stdout, 2)
}```
Real output of a verified run:

```text
#### goroutine profile (debug=2) ===
goroutine 1 [running]:
runtime/pprof.writeGoroutineStacks({0x5e2c00, 0x4994d602010})
	src/runtime/pprof/pprof.go:816 +0x69
runtime/pprof.writeGoroutine({0x5e2c00?, 0x4994d602010?}, 0x407d75?)
	src/runtime/pprof/pprof.go:779 +0x25
runtime/pprof.(*Profile).WriteTo(0x4df856?, {0x5e2c00?, 0x4994d602010?}, 0x1?)
	src/runtime/pprof/pprof.go:405 +0x149
main.main()
	deliverables/packs-work/GO105/codecheck/ch20-ex3/main.go:30 +0xb0

goroutine 19 [chan send]:
main.naturals.func1()
	deliverables/packs-work/GO105/codecheck/ch20-ex3/main.go:17 +0x30
created by main.naturals in goroutine 1
	deliverables/packs-work/GO105/codecheck/ch20-ex3/main.go:15 +0x67
```

== Guided lab


Work in a fresh module (`go mod init lab20`).

+ The leak hunt: assemble a supplied-shape program (rebuild it from the chapter's descriptions) combining a pipeline, a ticker sampler and an owner goroutine, with three planted leaks, one of each canonical family. Find each from count deltas first (isolate by disabling suspects), confirm with a goroutine profile dump, fix, and record the profile excerpt that convicted each.
+ Promote your best fix into a permanent leak-regression test in the suite: baseline, exercise, settle-poll, assert — written so it fails when you deliberately reintroduce the leak. Demonstrate both directions.
+ Audit your own code from Chapters 13–18: for every goroutine you launched in this course, write its exit in one clause. Any you cannot name gets fixed now.


> **Guided lab.**
>
> The hunt ends with three profile excerpts and three fixes, and a regression test that passes on the fixed program and fails on the leaky one — both directions demonstrated, or it does not count.


== Practice exercises

*Core — The count-delta check (Solution 20.1).* Wrap a cancellable generator exercise in the baseline–exercise–settle–assert shape and show a zero delta. Solutions are in Appendix A.

*Core — Census of shapes (Solution 20.2).* List the three canonical blocked-forever shapes and the single design move that prevents all three families. Solutions are in Appendix A.

*Stretch — Ticker audit (Solution 20.3).* State the audit rule for NewTicker in a codebase and why an unstopped ticker is a leak of resources even though no goroutine is stranded. Solutions are in Appendix A.

== Common errors and pitfalls


- *"Goroutines are cheap, a few leaks don't matter."* Leaks are per-event; events are per-request; the product is a slope, and slopes meet ceilings.
- *Asserting goroutine counts without settling.* A just-finished component's goroutines need a moment (and often a GC) to fully unwind; poll to a deadline instead of comparing instantly — polling is observation, not synchronisation.
- *Fixing the leak you can see, in the demo.* The regression test is the fix's enforcement; a hunt without one is archaeology.
- *Blaming the garbage collector.* The GC collects memory, never goroutines; a blocked goroutine is a root that keeps its world alive.

== Session summary


A leaked goroutine is blocked forever and never collected, pinning its references; leaked per request, it is a countdown printed as a climbing count. Detection is counts for the alarm and profiles for the identity, and the durable fix is a leak-regression test in the suite plus the course-long discipline: every goroutine is born with a named exit.


> **Key points.**
>
> 
> 
> - Blocked forever = leaked forever. Goroutines are not garbage.
> - Count delta for detection, goroutine profile for identification, regression test for permanence.
> - goleak packages the count check; the manual method is the understanding underneath it.
> 
> 


== Recommended videos

- *GopherCon 2021: Unbound Concurrency in Go* — Johnny Boursiquot & Aaron Schlesinger (57:52). Second visit: the unbounded-growth stories are leak shapes at organisational scale. https://www.youtube.com/watch?v=PAUjYyBfELk
