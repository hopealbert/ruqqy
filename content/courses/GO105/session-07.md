## Chapter 7 — select: multiplexing channels

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** multiplex several channels in one goroutine; explain case readiness and choice semantics precisely


### Theory

#### Waiting on more than one thing at once

`select` is a switch whose cases are channel operations. It blocks until at least one case **can proceed** — a receive with a value available (or a closed channel), a send whose buffer has room or whose receiver is waiting — then it executes exactly one of them. If several cases are ready at the same instant, the runtime chooses one **pseudo-randomly**. Both halves of that sentence carry design weight:

- **Blocking until ready** makes `select` the universal "wait for whichever happens first" tool: multiplexing inputs, awaiting a result **or** a timeout (Chapter 8), awaiting work **or** a stop signal (Chapter 13).
- **Pseudo-random choice among ready cases** means `select` has no priority and no fairness guarantee you can design against beyond this: a permanently-ready case cannot permanently starve the others, because ready cases are chosen by lottery, not by source order. If you need strict priority, you need two nested selects (a non-blocking check of the high-priority case first) — and you need to be honest about why.

#### The three traps

*The `default` case.* A `select` with `default` never blocks: if no case is ready it takes `default` immediately. Used once, as a probe or a non-blocking send, that is a feature. Used in a `for` loop, it is a busy-spin that burns a full core doing nothing at 100% CPU — the single most common `select` bug in reviewed code. If your loop has a `default`, it must be because the iteration does real other work; if it exists "to keep checking", delete it and let `select` block, which is free (Chapter 2: the goroutine is parked, not spinning).

**The closed channel that never stops being ready.** A receive from a closed channel proceeds instantly, forever, yielding zero values. Inside a `select`, that case wins the lottery constantly and the loop spins while doing phantom work. Chapter 4's drain ends; a `select` case does not drain — you must **disable** it.

**The nil-channel switch.** Assigning a channel variable to `nil` inside a loop makes its case block forever, which inside `select` means "this case is off". Worked example 1 is built on this: as each input is exhausted it is switched off, until no cases remain and the merger can close its output. It is the standard shape for fan-in over inputs that finish at different times (Chapter 16 industrialises it).

#### Sending in select

A send case `case out <- v:` evaluates `v` **before** the select blocks, whether or not the send is chosen. If computing `v` is expensive or has side effects, compute it before the `select` and be aware it is computed even when another case wins.
#### Worked example: Fan-in with nil-channel disabling


Two producers, one merger. Each `ok == false` retires an input by nil-ing it; the loop condition keeps the merger alive while any input remains. The merged values are sorted only for display — the chapter makes no promise about interleaving, and neither should your code: which producer's value arrives next is a scheduling fact, not a contract. What **is** guaranteed: every value arrives exactly once, and the output closes exactly when both inputs are done.

```go
package main

import (
	"fmt"
	"sort"
	"sync"
)

func produce(vals []int) <-chan int {
	out := make(chan int)
	go func() {
		for _, v := range vals {
			out <- v
		}
		close(out)
	}()
	return out
}

// merge fans two inputs into one output. When an input is exhausted
// it is set to nil: a nil channel blocks forever in select, so the
// finished case simply stops competing. This is how you "switch off"
// a select case at runtime.
func merge(a, b <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				out <- v
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- v
			}
		}
	}()
	return out
}

func main() {
	var got []int
	for v := range merge(produce([]int{1, 3, 5}), produce([]int{2, 4, 6})) {
		got = append(got, v)
	}
	sort.Ints(got)
	fmt.Println("merged (order varies run to run):", got)
	_ = sync.WaitGroup{}
}```
Real output of a verified run:

```text
merged (order varies run to run): [1 2 3 4 5 6]
```
=== Worked example: First answer or timeout


The select races a result against `time.After`. The result channel is buffered with capacity 1 — Chapter 4's latch — precisely so that the slow worker, finishing at 300 ms into a program that stopped listening at 100 ms, can still send and exit instead of blocking forever on a channel nobody reads. Delete that buffer in the lab and you have manufactured Chapter 20's canonical leak.

```go
package main

import (
	"fmt"
	"time"
)

// slowAnswer stands in for a call whose latency you do not control.
func slowAnswer(result chan<- string) {
	time.Sleep(300 * time.Millisecond) // simulated work, not synchronisation
	result <- "the answer"
}

func main() {
	result := make(chan string, 1) // buffered: the late sender never blocks
	go slowAnswer(result)
	select {
	case r := <-result:
		fmt.Println("got:", r)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("timed out after 100ms: caller stopped waiting")
	}
}```
Real output of a verified run:

```text
timed out after 100ms: caller stopped waiting
```

#### Worked example: Worked example 7.3 — The closed-channel spin, counted


Chapter 4 warned that a closed channel is always ready to receive; here is what "always ready" costs inside a `select` loop, measured rather than asserted. The producer closes instantly, the loop forgets to disable the case, and a 300 ms window counts how many synthetic zero values the loop consumes while accomplishing nothing at all. (The run is the same program with the counting window built in — the spin is real.)

```go
package main

import (
	"fmt"
	"time"
)

// DELIBERATELY WRONG: the receive case is not disabled when the
// channel closes, so select keeps choosing it - it is always
// "ready" - and the loop burns a core receiving synthetic zeros.
// Counted for 300ms to make the burn visible, then stopped.
func main() {
	data := make(chan int)
	close(data) // producer finished instantly
	stop := time.After(300 * time.Millisecond)
	spins := 0
loop:
	for {
		select {
		case v := <-data: // always ready after close: v is always 0
			_ = v
			spins++
		case <-stop:
			break loop
		}
	}
	fmt.Println("spurious zero-value receives in 300ms:", spins)
}```
Real output of a verified run:

```text
spurious zero-value receives in 300ms: 334542
```


Over three hundred thousand iterations in this capture — the exact count varies with the machine; the order of magnitude does not. On a server this is a core at 100% forever, invisible to request metrics. The fix is Worked example 7.1's: the two-value receive, and on `!ok` the channel variable set to `nil`. You will meet this count again in the troubleshooting appendix, where "CPU at 100%, no work done" lists this shape as a prime suspect.

== Guided lab


Work in a fresh module (`go mod init lab07`).

+ Rebuild the merger for *three* inputs arriving at visibly different rates (stagger them with simulated work) and log the interleaving over five runs. Explain each log using readiness, not luck.
+ Reproduce the spin-on-closed bug: remove the nil-assignment from the merger, run it against a closed input, and measure the CPU behaviour (or the output flood). Then fix it.
+ Remove the buffer from example 2's result channel, add a goroutine-count print at the end (sleep once, in main only, to let the late sender's state settle — a settling poll, not synchronisation), and identify the leak's shape.


> **Guided lab.**
>
> Step 2's buggy version spins or floods; the fix restores quiet termination. Step 3 ends with one goroutine more than it started with: the abandoned sender, blocked forever.


== Practice exercises

*Core — First response wins (Solution 7.1).* Race a pre-filled cache channel against an empty network channel in one select and print the winner; explain why the result is deterministic here despite pseudo-random choice. Solutions are in Appendix A.

*Core — The honest probe (Solution 7.2).* Use select-with-default once to probe a status channel without blocking. State where this is legitimate and where it becomes the busy-spin bug. Solutions are in Appendix A.

*Stretch — Spin, then stop (Solution 7.3).* Write the closed-channel spin in its smallest form, then fix it with nil-disabling and prove the loop ran exactly once. Solutions are in Appendix A.

== Common errors and pitfalls


- *Busy-spin loops.* `for { select { case ...: default: } }` with no work in `default` is a core burned for nothing. If a profiler shows a goroutine at 100% in a select loop, look here first.
- *Assuming source order is priority.* Cases are not tried top to bottom; ready cases are chosen pseudo-randomly. Priority by layout is a mirage.
- *Forgetting that send values are evaluated eagerly.* A `case out <- expensive()` runs `expensive()` even when a receive case wins.
- *Deadlock by select.* A select with no ready case and no default blocks like any other wait — including forever, if every case waits on a partner that is waiting on you (Chapter 19).

== Session summary


`select` waits on several channel operations at once and executes one ready case, chosen pseudo-randomly among the ready ones. `default` makes it non-blocking (and, in a loop, a busy-spin bug). Closed channels are permanently ready and must be disabled by nil-assignment; nil channels are permanently unready, which is exactly the switch the fan-in pattern needs.


> **Key points.**
>
> 
> 
> - Ready cases are a lottery, not a queue: no priority, no order, no starvation by layout.
> - `default` in a loop = busy-spin, unless the iteration does real work.
> - Closed case spins; nil case sleeps. Fan-in lives on the difference.
> - Send expressions are evaluated before the select blocks.
> 
> 


== Recommended videos

- *Google I/O 2013 — Advanced Go Concurrency Patterns* — Sameer Ajmani (32:50). The subscription and shutdown patterns here are this chapter's merger grown up. https://www.youtube.com/watch?v=QDDwwePbDtw
