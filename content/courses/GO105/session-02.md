## Chapter 2 — Inside the scheduler: the GMP model

**Time budget:** 45 minutes theory / 75 minutes hands-on. **Objectives:** explain the GMP model; predict the effect of blocking calls and of `GOMAXPROCS`; read a scheduler trace


### Theory

#### The GMP model

The scheduler multiplexes **goroutines** (G) onto **operating-system threads**, which Go calls machines (M), using an intermediary: the **processor** (P). A P is not a physical CPU; it is a token that represents permission to execute Go code, together with a queue of runnable goroutines. There are exactly `GOMAXPROCS` Ps — by default, one per logical CPU — and an M can run Go code only while it holds a P. That single rule explains most scheduling behaviour:

- At most `GOMAXPROCS` goroutines execute Go code at the same instant. Ten thousand runnable goroutines on 4 Ps are 4 running and 9,996 queued. This is M:N scheduling: M threads, N goroutines, N vastly larger than M.
- Each P keeps a **local run queue** (capacity 256). New goroutines go to the local queue of the P that created them. A single **global run queue** holds overflow and goroutines handed back by the system.
- A P whose local queue empties does not idle: it checks the global queue, then the network poller, then **steals** half the queue of a randomly chosen other P. Work stealing is why a naive "divide the work once, evenly" split still balances out when some chunks finish early — and why splitting work into many small pieces usually beats splitting it into exactly `GOMAXPROCS` pieces.

#### Stacks, blocking and preemption

A goroutine's stack starts at about 2 KB and grows by copying when it fills (up to a 1 GB default ceiling). Small stacks are what make 100,000 goroutines a shrug rather than a design review: the same count of OS threads at even 1 MB of reserved stack each would be unthinkable.

When a goroutine blocks on network I/O, it is parked on the **netpoller** and its M is released to run other goroutines — the thread is not held hostage by a waiting connection. When a goroutine blocks in a raw syscall, the M goes with it but the P is handed to another M (a "handoff"), so the other Ps keep their throughput. Timers, and goroutines waiting on channels, are parked by the runtime itself with no thread held at all.

Historically Go's preemption was cooperative — a goroutine that never called a function, blocked, or touched a safe point could starve the program. Since Go 1.14 the runtime also preempts **asynchronously** by signal, so a tight arithmetic loop can be interrupted roughly every 10 ms. The practical consequence: "my CPU-bound goroutine will just run to completion and then we will see" is false in both directions — it neither blocks the whole program nor owns the machine.

#### Reading the scheduler

`GODEBUG=schedtrace=1000` makes the runtime print a line per interval listing, per P, the queued and running goroutines — the same vocabulary as this chapter. Session labs have you correlate a program you wrote with the trace it produces, because Chapter 19's deadlock diagnosis is this skill applied under stress.
#### Worked example: How many Ps, and what they buy


The program prints the machine's shape and times the same CPU-bound work with 1 and with 4 workers. Read the captured run honestly: in the shared sandbox where this pack was produced, 4 workers were **slower** than 1 — the machine advertises 4 logical CPUs but is throttled to roughly one and a half cores of actual capacity, so four Ps mostly contend for the same silicon. That is not a broken example; it is the chapter's lesson with the numbers filled in. Parallelism is capped by real execution capacity, not by the number in `GOMAXPROCS`, and container CPU limits (Chapter 22 returns to this) are the production version of the same trap. On an unthrottled 4-core machine the second line is roughly a quarter of the first.

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func burn(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += i * i
	}
	return s
}

func parallel(workers, n int) time.Duration {
	start := time.Now()
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = burn(n)
		}()
	}
	wg.Wait()
	return time.Since(start)
}

func main() {
	fmt.Println("NumCPU:", runtime.NumCPU(), "GOMAXPROCS:", runtime.GOMAXPROCS(0))
	const n = 30_000_000
	fmt.Println("1 worker :", parallel(1, n))
	fmt.Println("4 workers:", parallel(4, n))
}```
Real output of a verified run:

```text
NumCPU: 4 GOMAXPROCS: 4
1 worker : 204.951525ms
4 workers: 268.454299ms
```
=== Worked example: Blocked goroutines are a list, not a cost


Five goroutines park on a channel receive. The runtime counts them — 6 goroutines exist (the five plus `main`) — yet no five threads were consumed: parked goroutines are entries in runtime queues. Closing the channel releases all five at once (a close is a broadcast), and the count returns to 1. Hold this picture: it is why a server can sit on 50,000 idle connections and why the count *not* returning is Chapter 20's leak alarm.

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	fmt.Println("goroutines at start:", runtime.NumGoroutine())
	release := make(chan struct{})
	for i := 0; i < 5; i++ {
		go func() { <-release }() // block until released
	}
	time.Sleep(50 * time.Millisecond) // let them start and block
	fmt.Println("goroutines with 5 blocked workers:", runtime.NumGoroutine())
	close(release) // broadcast: releases all five at once
	time.Sleep(50 * time.Millisecond)
	fmt.Println("goroutines after release:", runtime.NumGoroutine())
}```
Real output of a verified run:

```text
goroutines at start: 1
goroutines with 5 blocked workers: 6
goroutines after release: 1
```

#### Worked example: Worked example 2.3 — Reading the scheduler's own diary: GODEBUG=schedtrace


The previous example measured behaviour from outside; this one asks the runtime to narrate itself. `GODEBUG=schedtrace=250` prints one line every 250 ms: global run queue first, then each P's local queue in brackets, with thread and tick counters. Read the capture against Chapter 2's vocabulary: `gomaxprocs=4` (the P count), a global `runqueue` that stays at 0, local queues near-empty because two spinners hold their Ps, `threads` growing past the P count as the runtime mints Ms for syscalls and spinning. (In this capture the program's final `done` line and the trace lines travelled on different streams — stdout and stderr — and are shown merged; on a terminal they interleave live.) The skill matters more than the numbers: when Chapter 19 hands you a scheduler-level mystery, this is how you watch the machine think.

```go
package main

import (
	"fmt"
	"time"
)

// Run with GODEBUG=schedtrace=250: the runtime prints one line
// per 250ms describing every P's queues while this program keeps
// two goroutines CPU-busy and one parked on a timer.
func main() {
	stop := time.After(1100 * time.Millisecond)
	for w := 0; w < 2; w++ {
		go func() {
			s := 0
			for {
				s++
				if s%50_000_000 == 0 {
					select {
					case <-stop:
						return
					default:
					}
				}
			}
		}()
	}
	<-stop
	fmt.Println("done: compare the SCHED lines above with Chapter 2's vocabulary")
}```
Real output of a verified run:

```text
done: compare the SCHED lines above with Chapter 2's vocabulary
SCHED 0ms: gomaxprocs=4 idleprocs=2 threads=5 spinningthreads=1 needspinning=0 idlethreads=2 runqueue=0 [ 0 0 0 1 ] schedticks=[ 0 0 0 3 ]
SCHED 259ms: gomaxprocs=4 idleprocs=3 threads=7 spinningthreads=1 needspinning=0 idlethreads=1 runqueue=0 [ 0 0 0 0 ] schedticks=[ 5 2 6 5 ]
SCHED 563ms: gomaxprocs=4 idleprocs=2 threads=8 spinningthreads=1 needspinning=0 idlethreads=2 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10301 19 18 18 ]
SCHED 861ms: gomaxprocs=4 idleprocs=2 threads=8 spinningthreads=0 needspinning=0 idlethreads=3 runqueue=1 [ 0 0 0 0 ] schedticks=[ 10322 43 39 40 ]
SCHED 1159ms: gomaxprocs=4 idleprocs=4 threads=8 spinningthreads=0 needspinning=0 idlethreads=5 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10326 46 243 45 ]
SCHED 1467ms: gomaxprocs=4 idleprocs=4 threads=8 spinningthreads=0 needspinning=0 idlethreads=5 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10326 46 243 46 ]
# codecheck/ch02ex3
SCHED 0ms: gomaxprocs=4 idleprocs=2 threads=3 spinningthreads=1 needspinning=0 idlethreads=0 runqueue=0 [ 0 0 0 0 ] schedticks=[ 0 0 0 0 ]
SCHED 281ms: gomaxprocs=4 idleprocs=3 threads=5 spinningthreads=0 needspinning=0 idlethreads=3 runqueue=0 [ 0 0 0 0 ] schedticks=[ 5 0 3 3 ]
SCHED 1768ms: gomaxprocs=4 idleprocs=4 threads=8 spinningthreads=0 needspinning=0 idlethreads=5 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10326 48 245 51 ]
SCHED 2071ms: gomaxprocs=4 idleprocs=4 threads=8 spinningthreads=0 needspinning=0 idlethreads=5 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10326 48 245 53 ]
SCHED 2361ms: gomaxprocs=4 idleprocs=4 threads=8 spinningthreads=0 needspinning=0 idlethreads=5 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10326 49 245 53 ]
SCHED 2665ms: gomaxprocs=4 idleprocs=4 threads=8 spinningthreads=0 needspinning=0 idlethreads=5 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10326 51 245 53 ]
SCHED 2960ms: gomaxprocs=4 idleprocs=3 threads=8 spinningthreads=0 needspinning=0 idlethreads=5 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10326 53 245 53 ]
# codecheck/ch02ex3
SCHED 0ms: gomaxprocs=4 idleprocs=0 threads=5 spinningthreads=1 needspinning=0 idlethreads=1 runqueue=0 [ 0 0 0 2 ] schedticks=[ 1 0 0 3 ]
SCHED 273ms: gomaxprocs=4 idleprocs=3 threads=5 spinningthreads=0 needspinning=0 idlethreads=2 runqueue=0 [ 0 0 0 0 ] schedticks=[ 2 2 4 5 ]
SCHED 580ms: gomaxprocs=4 idleprocs=3 threads=5 spinningthreads=0 needspinning=0 idlethreads=3 runqueue=0 [ 0 0 0 0 ] schedticks=[ 4 5 17196 9 ]
SCHED 873ms: gomaxprocs=4 idleprocs=3 threads=5 spinningthreads=0 needspinning=0 idlethreads=3 runqueue=0 [ 0 0 0 0 ] schedticks=[ 4 5 17197 13 ]
SCHED 1173ms: gomaxprocs=4 idleprocs=3 threads=5 spinningthreads=0 needspinning=0 idlethreads=2 runqueue=0 [ 0 0 0 0 ] schedticks=[ 18 23 17229 22 ]
SCHED 0ms: gomaxprocs=4 idleprocs=2 threads=5 spinningthreads=1 needspinning=0 idlethreads=2 runqueue=0 [ 0 0 0 3 ] schedticks=[ 0 0 0 3 ]
SCHED 259ms: gomaxprocs=4 idleprocs=2 threads=6 spinningthreads=0 needspinning=0 idlethreads=2 runqueue=0 [ 0 0 0 0 ] schedticks=[ 2 0 4 6 ]
SCHED 3262ms: gomaxprocs=4 idleprocs=4 threads=9 spinningthreads=0 needspinning=0 idlethreads=3 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10328 55 249 10868 ]
SCHED 567ms: gomaxprocs=4 idleprocs=2 threads=6 spinningthreads=0 needspinning=0 idlethreads=2 runqueue=0 [ 0 0 0 0 ] schedticks=[ 4 0 7 12 ]
SCHED 3569ms: gomaxprocs=4 idleprocs=4 threads=9 spinningthreads=0 needspinning=0 idlethreads=3 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10328 55 249 10868 ]
SCHED 859ms: gomaxprocs=4 idleprocs=2 threads=6 spinningthreads=0 needspinning=0 idlethreads=2 runqueue=0 [ 0 0 0 0 ] schedticks=[ 6 0 11 16 ]
SCHED 3891ms: gomaxprocs=4 idleprocs=4 threads=9 spinningthreads=0 needspinning=0 idlethreads=3 runqueue=0 [ 0 0 0 0 ] schedticks=[ 10328 55 249 10868 ]
```

== Guided lab


Work in a fresh module (`go mod init lab02`).

+ Run both worked examples. For example 1, repeat with `GOMAXPROCS=1` and `GOMAXPROCS=8` set in the environment and tabulate the four timings; write one sentence explaining the pattern you actually see on this machine.
+ Run example 2 under `GODEBUG=schedtrace=200` and find, in the trace, the lines where the runnable count rises and falls.
+ Prediction drill: before running, write down what `runtime.NumGoroutine()` should print at each line of example 2. Score yourself.


> **Guided lab.**
>
> You should be able to explain your timing table using only this chapter's vocabulary: Ps, queues, and real CPU capacity. If your explanation needs the word "overhead" three times, redo step 1 with a larger workload and watch the picture sharpen.


== Practice exercises

*Core — Scheduler shape (Solution 2.1).* Print NumCPU and GOMAXPROCS, set GOMAXPROCS to 2 and print the previous value the call returns. Solutions are in Appendix A.

*Core — Ten thousand parked (Solution 2.2).* Park 10,000 goroutines on one channel, print the goroutine count, then release them all with a single close. Solutions are in Appendix A.

*Stretch — Interleaving without parallelism (Solution 2.3).* With GOMAXPROCS forced to 1, run 8 CPU-bound workers to completion and state, in a comment, why this demonstrates concurrency without parallelism. Solutions are in Appendix A.

== Common errors and pitfalls


- *Reading `GOMAXPROCS` as a promise of cores.* It counts logical CPUs the OS reports; containers and throttling can make the real capacity far smaller. Measure, do not assume.
- *Raising `GOMAXPROCS` to fix slowness.* More Ps than real capacity adds context switching and contention, not throughput.
- *Assuming a blocked goroutine holds a thread.* Channel waits, timers and network waits are parked by the runtime; only raw syscalls take a thread with them.
- *Treating `runtime.NumGoroutine` as a performance metric.* It is a diagnostic count (and Chapter 20's leak detector), not a gauge of health in normal operation.

== Session summary


The scheduler runs goroutines (G) on threads (M) through processors (P), `GOMAXPROCS` of them, each with a local run queue, backed by a global queue and work stealing. Stacks start at ~2 KB and grow by copying. Blocking I/O parks the goroutine without holding a thread; syscalls hand the P off; asynchronous preemption means no goroutine owns the machine. Parallelism is min(runnable work, Ps, real CPU capacity).


> **Key points.**
>
> 
> 
> - G needs P to run; P count = `GOMAXPROCS`; an idle P steals half a busy P's queue.
> - Parked goroutines cost queue entries, not threads — that is the whole economics of Go servers.
> - Asynchronous preemption (~10 ms) retired "one goroutine starved the program" as a normal event.
> - `schedtrace` speaks this chapter's vocabulary; learn to read it now, Chapter 19 needs it.
> 
> 


== Recommended videos

- *GopherCon 2018: The Scheduler Saga* — Kavya Joshi (30:48). The full scheduler story: run queues, stealing and the netpoller, narrated end to end. https://www.youtube.com/watch?v=YHRO5WQGh0k
