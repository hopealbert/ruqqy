## Chapter 15 — Pipelines I: stages and generators

**Time budget:** 35 minutes theory / 85 minutes hands-on. **Objectives:** compose programs as stages connected by channels; write a generator stage that closes its output and respects a done channel


### Theory

#### Stages, and the contract that connects them

A **pipeline** is a program factored into **stages**: each stage is one goroutine (or a few) that receives values from an input channel, transforms them, sends results to an output channel, and — the clause that makes pipelines compose — **closes its output when its input closes**. If every stage honours that clause, termination propagates through the whole line for free: close the source, and each stage drains, finishes, and closes the next channel in turn, like a row of falling dominoes that was designed to fall.

The **generator** is the canonical source stage: it owns no input, manufactures values (from a slice, a file, a computation), and closes its output when it is done. Generators look trivial and are where pipelines go to die, because a generator is a **sender**, and a sender with no receiver blocks — which brings us to the clause's missing half.

#### Why input closure is not enough

Closure propagates **downstream**: it tells stages "no more is coming". It says nothing **upstream** when the consumer leaves early. If the final stage decides it has seen enough and stops reading, its predecessor blocks on send; that blockage backs up stage by stage until the generator is wedged forever, holding its goroutine and everything it references — Chapter 20's abandoned-stage leak, previewed now because pipelines are where it lives. The cure is the same one Chapter 13 standardised: every stage also selects on a shared `Done` (or a `context`) when it sends, so "the consumer has gone away" is a signal every stage can hear. Rule of the house: *a stage's send is always `select { case out <- v: case <-done: return }` whenever early exit is possible* — and in production code, early exit is always possible.
#### Worked example: Three stages, closure doing the work


Generate lines, count their words, aggregate. No stage counts anything in advance; the program ends because the generator closes, the counter's `range` ends and it closes, and main's `range` ends. Total 9 words, and — worth more than the number — a goroutine census taken after `main`'s loop would find nobody left: dominoes, all fallen.

```go
package main

import (
	"fmt"
	"strings"
)

// A three-stage pipeline. Each stage owns and closes its output
// when its input closes, so termination propagates downstream
// on its own: close the source and the whole line drains.
func gen(lines []string) <-chan string {
	out := make(chan string)
	go func() {
		for _, l := range lines {
			out <- l
		}
		close(out)
	}()
	return out
}

func countWords(in <-chan string) <-chan int {
	out := make(chan int)
	go func() {
		for l := range in {
			out <- len(strings.Fields(l))
		}
		close(out)
	}()
	return out
}

func main() {
	lines := []string{"go is fun", "share memory by communicating", "pipelines compose"}
	total := 0
	for n := range countWords(gen(lines)) { // aggregate is main itself
		total += n
	}
	fmt.Println("total words across 3 lines:", total)
}```
Real output of a verified run:

```text
total words across 3 lines: 9
```
=== Worked example: Early termination without the leak


The consumer takes 3 values from an infinite generator and cancels. Because the generator's send selects on `ctx.Done()`, cancellation unwedges it; it closes its output, the consumer's loop ends, and the goroutine count returns to its baseline — the captured output shows before and after equal. Delete the select (leave a bare send) and rerun it in the lab: the count will be one higher, forever. That one-line difference is the most consequential line in this chapter.

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// Early termination: the consumer stops after 3 values. Because
// the generator selects on ctx.Done while sending, cancelling
// unwedges it; a generator that only sends would block forever
// on a channel nobody reads: the classic abandoned-stage leak.
func gen(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; ; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	got := 0
	for v := range gen(ctx) {
		got++
		if got == 3 {
			fmt.Println("consumer has 3 values (last:", v, "): cancelling")
			cancel()
		}
	}
	time.Sleep(20 * time.Millisecond) // settle: exit paths complete
	fmt.Println("goroutines before:", before, "after:", runtime.NumGoroutine())
}```
Real output of a verified run:

```text
consumer has 3 values (last: 3 ): cancelling
goroutines before: 1 after: 1
```

### Guided lab


Work in a fresh module (`go mod init lab15`).

+ Build the outline's file pipeline: read lines from a small corpus of text files you create, normalise case and count word frequencies through three stages. Verify totals against `wc`-style expectations you compute by hand for a tiny input.
+ Add early termination ("stop after the first 1,000 lines") with context, and assert with `runtime.NumGoroutine` deltas that no stage survives it.
+ Remove the select-on-send from one middle stage and repeat the assertion; capture the leak and name its shape.


> ***Guided lab.***
>
> Step 2's delta is zero. Step 3's delta is the number of stages at and above the de-selected one — blockage backs up exactly as the theory says.


### Practice exercises

**Core — Closure propagation (Solution 15.1).** A two-stage pipeline (source, even-filter) summing evens 1..10 to 30, terminating purely by closure. Solutions are in Appendix A.

**Core — Every send selects (Solution 15.2).** Write one stage whose sends select on ctx.Done, run it past a cancellation, and show its output closed. Solutions are in Appendix A.

**Stretch — The contract in one breath (Solution 15.3).** State the pipeline closing contract — who closes, how it propagates, what receivers never do — as the comment block you would paste atop a real stage. Solutions are in Appendix A.

### Common errors and pitfalls


- **A stage that returns without closing its output.** Downstream ranges forever. The `defer close(out)` at the top of every stage goroutine is the idiom that survives early returns and panics alike.
- **A generator with no done case.** Infinite or slow sources are leak kits until their sends select on cancellation.
- **Two goroutines sending on one output with one closer missing.** Output closure needs a WaitGroup-closer when a stage fans out (Chapter 16) — a single stage's own close is only valid when it is the only sender.

### Session summary


Pipelines are stages honouring two clauses: close your output when your input closes, and select on cancellation whenever you send. The first makes completion propagate downstream for free; the second prevents the upstream wedge that becomes the abandoned-stage leak. Generators are source stages, and their sends are where both clauses are most often forgotten.


> ***Key points.***
>
> 
> 
> - Close propagates termination downstream; cancellation propagates abandonment upstream. You need both.
> - `defer close(out)` in every stage goroutine, written before the loop.
> - An un-cancellable generator is a leak with a start date.
> 
> 


### Recommended videos

- **Google I/O 2012 — Go Concurrency Patterns** — Rob Pike (51:27). The generator sections of the original patterns talk: compare its done channel with your context version. https://www.youtube.com/watch?v=f6kdp27TYZs
