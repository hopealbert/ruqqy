## Chapter 8 — Time in concurrent programs: timeouts, timers, tickers

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** bound any channel operation with a timeout; use `time.Timer` and `time.Ticker` without leaking them; avoid the `time.After`-in-a-loop trap


### Theory

#### Time is another channel

Everything in this chapter follows from one observation: `time.After(d)` returns a channel that receives one value when the duration elapses. Time, in other words, arrives through the same machinery as everything else, so a timeout is just a `select` case (Chapter 7) competing with your work channels. The loser of that race tells you which happened.

That simplicity hides an allocation fact: every `time.After` call creates a timer that lives until it fires. Calling it per iteration in a hot loop — the natural way to write "each attempt gets 100 ms" — accumulates live timers for the loop's entire duration; at a million iterations you hold a million pending timers. The fix is a reusable `time.Timer`: create it once, `Reset(d)` it per round.

#### Timers, honestly (Go 1.23 semantics)

A `time.Timer` fires once, delivering on its channel `C`. The old discipline — `Stop` returning a bool, then a defensive drain of `C` if it returned false — was a notorious source of subtle bugs (the tick could arrive between the check and the drain). Since Go 1.23 the runtime guarantees that `Stop` and `Reset` leave the channel clean: after `Stop` returns, no stale tick can be received, and a `Reset` timer will deliver exactly its new tick. This pack pins Go 1.27.3, so teach and use the modern semantics — but recognise the old drain pattern in code you read; on new Go it is harmless dead ceremony, not a bug.

`Reset` has one rule of its own: only reset a timer that has stopped or fired. Resetting a live timer races its own expiry, and the programme of this course is to have no races — Chapter 8's watchdog resets only after receiving a heartbeat inside the same `select` that owns the timer, which is the safe shape.

#### Tickers and drift

`time.Ticker` fires repeatedly at an interval, for periodic work: sampling, heartbeats, cache refresh. A ticker is a resource with an owner: whoever creates it must `Stop` it, and an unstopped ticker keeps its runtime entry (and its channel) alive for the process lifetime — a slow leak of exactly Chapter 20's family. Tickers adjust for slow receivers by dropping ticks rather than queuing them: if your consumer takes 250 ms per item, a 100 ms ticker does not build a backlog of missed work; the channel holds at most one pending tick. Finally, a ticker and a `Sleep` loop are not interchangeable: a sleep loop's period is interval **plus work time**, so it drifts; a ticker's schedule is anchored to its start, so it does not.
#### Worked example: The watchdog


A worker heartbeats three times, then goes silent — the failure this pattern exists to catch. The monitor's timer is **reset after each heartbeat**, which is the whole design: the deadline is not "120 ms from start" but "120 ms of silence". Watch the captured output: three "alive" lines, then the declaration. Every production health-check, liveness probe and lease in the systems you will build in Semester 2 is this shape with better tailoring.

```go
package main

import (
	"fmt"
	"time"
)

// The watchdog pattern: a worker must prove liveness by sending
// heartbeats; the monitor gives it a fresh deadline after each one.
func worker(beats chan<- int) {
	for i := 1; i <= 3; i++ {
		time.Sleep(40 * time.Millisecond) // simulated work
		beats <- i
	}
	// then the worker goes silent: the failure the watchdog exists for
}

func main() {
	beats := make(chan int)
	go worker(beats)
	deadline := time.NewTimer(120 * time.Millisecond)
	defer deadline.Stop()
	for {
		select {
		case b := <-beats:
			fmt.Println("heartbeat", b, "- worker alive")
			deadline.Reset(120 * time.Millisecond) // fed: push the deadline out
		case <-deadline.C:
			fmt.Println("no heartbeat for 120ms: worker declared stuck")
			return
		}
	}
}```
Real output of a verified run:

```text
heartbeat 1 - worker alive
heartbeat 2 - worker alive
heartbeat 3 - worker alive
no heartbeat for 120ms: worker declared stuck
```
=== Worked example: A ticker, owned and stopped


Five samples at 30 ms, then an explicit `Stop`. The program's point is the last line: it can *prove* it stopped. In the lab you will delete the `Stop` and prove the opposite with a goroutine/runtime audit — the ticker's runtime entry outlives its welcome in any long-lived process that creates tickers per request, per session or per retry.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(30 * time.Millisecond)
	samples := 0
	for samples < 5 {
		<-ticker.C // receive blocks until the next tick
		samples++
		fmt.Println("sample", samples, "taken")
	}
	ticker.Stop() // a ticker never stopped keeps its runtime resources alive
	fmt.Println("sampler stopped cleanly after", samples, "samples")
}```
Real output of a verified run:

```text
sample 1 taken
sample 2 taken
sample 3 taken
sample 4 taken
sample 5 taken
sampler stopped cleanly after 5 samples
```

### Guided lab


Work in a fresh module (`go mod init lab08`).

+ Build the watchdog with a misbehaving worker that heartbeats at **randomised** simulated intervals averaging 60 ms against a 120 ms deadline: it should survive several minutes of runs without a false "stuck" verdict, and be caught within one deadline when it truly stops.
+ Timer accumulation, measured: loop 100,000 times creating `time.After(time.Hour)` in a select-with-default (never blocking), and observe memory growth via `runtime.MemStats`; repeat with one reused `Timer` and compare. (Both loops are artificial; the difference between them is the lesson.)
+ Convert the sampler to a sleep loop with the same nominal period and a timestamp printed per sample; show the drift accumulating against the ticker version.


> ***Guided lab.***
>
> Step 2's first loop grows memory monotonically; the second is flat. Step 3's sleep-loop timestamps drift by roughly the work time per round; the ticker's do not.


### Practice exercises

**Core — Reusable-timer call (Solution 8.1).** Bound a call with a caller-supplied `time.Timer`, stopping it correctly on the success path so it can be reused. Solutions are in Appendix A.

**Core — Count the pile-up (Solution 8.2).** Demonstrate the time.After-in-a-loop shape in a bounded experiment and state the fix in one sentence. Solutions are in Appendix A.

**Stretch — Defer-stop sampler (Solution 8.3).** Sample three ticks from a ticker whose Stop is deferred, and state the audit rule for tickers in a codebase. Solutions are in Appendix A.

### Common errors and pitfalls


- *`time.After` in a hot loop.* A live timer per iteration until each fires. At scale this is a memory bug disguised as a timeout.
- **The pre-1.23 drain dance on modern Go.** `if !t.Stop() { <-t.C }` in old code is not wrong on Go 1.27.3, but copying it into new code signals you are cargo-culting; the current guarantee is that Stop/Reset leave the channel clean.
- **Resetting a live timer.** Reset only timers that are stopped or known-fired, from the goroutine that owns them.
- **A ticker per request.** Each unstopped ticker is a permanent runtime resident. If the count of tickers grows with traffic, so does the leak.

### Session summary


Timeouts are `select` against a time channel. `time.After` allocates a timer per call — fine for one-shot bounds, a pile-up in loops — while a reusable `Timer`, with Go 1.23's clean Stop/Reset semantics, is the professional tool. Tickers serve periodic work without drift, drop ticks rather than backlog them, and must be stopped by their owner.


> ***Key points.***
>
> 
> 
> - Time arrives on a channel; a timeout is a race you arrange on purpose.
> - `time.After` per iteration = a timer landfill. One Timer, Reset per round.
> - Go 1.23+: Stop/Reset leave no stale ticks. Retire the drain dance.
> - Every Ticker has an owner and a Stop, or it has a leak.
> 
> 


### Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.
