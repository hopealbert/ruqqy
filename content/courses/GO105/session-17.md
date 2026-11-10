## Chapter 17 — Worker pools and backpressure

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** build a fixed-size worker pool with job and result channels; size a pool from measurement; explain backpressure as a property, not a bug


### Theory

#### The pool: a pattern, not a package

A **worker pool** is fan-out with the exits labelled: a jobs channel in, W worker goroutines, a results channel out, and a closer protocol — close jobs when submission ends; workers drain and exit; a WaitGroup-closer shuts results. There is no `Pool` type in the standard library because the pattern is fifteen lines and every real pool differs in its result and error shape. Chapter 18's `errgroup` with `SetLimit` will cover the "tasks with errors" variant; the plain pool remains the tool for streams.

#### Sizing from the work, then from measurement

Two starting points, then measurement decides. **CPU-bound** work starts at `GOMAXPROCS`: more workers than Ps only shuffle queues. **I/O-bound** work — syscalls, disk, network — parks its workers, so the profitable count is higher, sometimes much higher, and only a sweep finds it: the lab hashes files at 1/2/4/8/16 workers and keeps the winner **for that machine and that storage**, which Chapter 2's throttled-sandbox table taught you not to transfer blindly to other hardware. What you are looking for in the sweep is the knee: throughput climbs, flattens, then degrades as contention and scheduling eat the gains. The deliverable is the sweep and the defended final number, not the number alone.

#### Backpressure is the system telling the truth

Give the jobs channel a bounded buffer and a fast producer will eventually block on send. That block is **backpressure**: the system's honest statement that arrival exceeds service capacity, propagated to exactly the party who can do something about it (slow down, shed, sample, pay for more capacity). The alternatives are not "no backpressure"; they are backpressure expressed as memory growth (an unbounded queue or goroutine-per-job), which converts an overload signal into an eventual OOM — the same failure, later, larger, and silent until it is fatal. Choose the bounded queue and you have also chosen your overload **policy** deliberately: block the producer, or shed with a select-default and a dropped counter — both are defensible; the unbounded default is not.

A last lifecycle choice, made on purpose: on cancellation, does the pool **drain** (finish accepted jobs) or **abandon** (drop queued jobs and stop)? Drain for work that must not be lost, abandon for work whose value expires — and write the choice in the type's documentation, because the next engineer's incident depends on it.
#### Worked example: A file hasher with a sweep


Forty files through pools of 1, 4 and 8, results counted exactly at every width — the pool's correctness does not vary with its size, only its timing does. The captured timings come from the pack's throttled sandbox (Chapter 2's caveat applies with full force: on this machine the kernel, not the pool, is the bottleneck, and small files finish before width matters). Your lab's job is the same sweep on inputs large enough for the knee to show itself, and a defended final number from **your** measurements.

```go
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// A bounded worker pool hashes files. The jobs channel is
// buffered at 2*workers: enough to keep workers fed, small
// enough that a burst of files pushes back on the producer
// instead of piling up in memory. That pushback is backpressure,
// and it is the system telling the truth about capacity.
func hashPool(files []string, workers int) int {
	jobs := make(chan string, 2*workers)
	results := make(chan string)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range jobs {
				data, err := os.ReadFile(f)
				if err != nil {
					results <- f + ": ERROR"
					continue
				}
				results <- fmt.Sprintf("%s: %x", filepath.Base(f), sha256.Sum256(data))[:24]
			}
		}()
	}
	go func() {
		for _, f := range files {
			jobs <- f
		}
		close(jobs)
	}()
	go func() {
		wg.Wait()
		close(results)
	}()
	n := 0
	for range results {
		n++
	}
	return n
}

func main() {
	dir, _ := os.MkdirTemp("", "hashpool")
	defer os.RemoveAll(dir)
	var files []string
	for i := 0; i < 40; i++ {
		p := filepath.Join(dir, fmt.Sprintf("f%02d.txt", i))
		_ = os.WriteFile(p, []byte(fmt.Sprintf("content %d", i)), 0o644)
		files = append(files, p)
	}
	for _, w := range []int{1, 4, 8} {
		start := time.Now()
		n := hashPool(files, w)
		fmt.Printf("workers=%d hashed=%d elapsed=%s\n", w, n, time.Since(start).Round(time.Microsecond))
	}
}```
Real output of a verified run:

```text
workers=1 hashed=40 elapsed=516µs
workers=4 hashed=40 elapsed=9.158ms
workers=8 hashed=40 elapsed=490µs
```

== Guided lab


Work in a fresh module (`go mod init lab17`).

+ Generate a corpus that makes hashing measurable (hundreds of files of a few hundred KB each, generated programmatically) and sweep pool sizes 1/2/4/8/16, plotting throughput against width. Mark the knee; defend a final size in three sentences.
+ Burst drill: submit 10,000 tiny jobs to a pool with a jobs buffer of 16 and slow workers. Watch the producer block (that is backpressure, working). Repeat with goroutine-per-job and compare peak goroutine counts and memory.
+ Implement the abandon variant: cancellation drops queued jobs but lets in-flight jobs finish; count completed versus dropped and state the policy in the doc comment.


> **Guided lab.**
>
> Your sweep has a visible knee and a defended size. The burst drill's goroutine count stays bounded by the pool; the unbounded variant's does not. The abandon variant's completed + dropped = submitted.


== Practice exercises

*Core — Drain policy pool (Solution 17.1).* Build a small pool whose Stop closes intake and waits for accepted jobs to finish; prove all five submitted jobs ran. Solutions are in Appendix A.

*Core — Sizing as a stated rule (Solution 17.2).* Write the pool-sizing rule this chapter teaches and where the final authority lies (the sweep), as you would in a design doc. Solutions are in Appendix A.

*Stretch — The unbounded failure, made visible (Solution 17.3).* Admit a 10,000-job burst as goroutine-per-job and articulate precisely which resource the pool would have bounded instead. Solutions are in Appendix A.

== Common errors and pitfalls


- *Closing results before workers finish.* The closer protocol has an order — close jobs, wait for workers, close results — and reversing the last two panics or truncates, intermittently, under load.
- *A pool per request.* Pools are infrastructure; constructing one per call pays its setup exactly where you wanted amortisation, and usually leaks its lifecycle into the bargain.
- *Reading the sweep once, on the wrong machine.* A pool size is a measurement result with a hardware dependency, like every number in Chapter 22: record the machine with the number.

== Session summary


A worker pool is bounded fan-out with labelled exits: jobs in, workers, results out, closers in the right order. Size starts from the work's nature (CPU-bound at GOMAXPROCS, I/O-bound higher) and is settled by a sweep that finds the knee. Bounded queues turn overload into backpressure — information — while unbounded admission turns it into memory growth and a later, larger failure. Drain-versus-abandon is a policy you choose and document.


> **Key points.**
>
> 
> 
> - Pool = jobs channel + W workers + results + an ordered closing protocol. Fifteen lines, no package needed.
> - Size by sweep; the knee is the answer; the machine is part of the answer.
> - Backpressure is the truth arriving early. Unbounded queues are the same truth arriving as an OOM.
> 
> 


== Recommended videos

- *GopherCon 2021: Unbound Concurrency in Go* — Johnny Boursiquot & Aaron Schlesinger (57:52). Unbounded concurrency in production: what the burst drill feels like at company scale, and bounding it on purpose. https://www.youtube.com/watch?v=PAUjYyBfELk
