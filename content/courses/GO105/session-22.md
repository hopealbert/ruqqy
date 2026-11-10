## Chapter 22 — Measuring concurrency: contention, scaling, and honest benchmarks

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** benchmark concurrent designs without lying; describe contention from measurements; apply Amdahl's law to a speedup claim


### Theory

#### Benchmarks that do not lie

Chapter 10 benchmarked two registry designs and Chapter 12 a third; this chapter is the methodology underneath, plus the reading of results. The hygiene rules: use `b.RunParallel` for concurrent shapes (hand-rolled goroutine launches inside a benchmark measure your harness, not your code); reset or re-seed state **outside** the timed region; always collect `-benchmem`, because an optimisation that trades allocations for nanoseconds is often a GC debt in disguise; compare with `benchstat` across several runs before claiming anything, since a single run's margin inside the noise band is a coin you flipped. And benchmark on a quiet, described machine, recording the machine next to the numbers (Chapter 2's throttled sandbox wrote this rule in timings).

#### Where speedup goes to die

**Amdahl's law** prices the serial fraction: with 5% of the work inherently serial, no worker count beats 20×, and 8 workers cap at ~7.25× (exercise 22.1 computes the curve). Past that law, the practical assassins are the ones this course has been cataloguing all along: lock contention (one hot mutex turns W workers into a queue with extra steps), channel handoff costs at very fine task granularity (a channel operation per nanosecond-scale task is overhead wearing the costume of parallelism), cache effects (workers trampling shared lines — Chapter 12's false sharing), and GC pressure from allocation-heavy stages. The worked benchmark below is deliberately legible: a chunky problem, per-worker local accumulation, one synchronisation per worker at the end. Its scaling is honest precisely because the design starves every assassin on the list — split the accumulation into per-element lock acquisitions and rerun, in the lab, to watch the same problem collapse.

The **block and mutex profiles** exist for the contention cases (`runtime/pprof` can report where goroutines waited on channels and locks); this course asks only for awareness — what they measure, when the symptom "slow benchmark, idle CPU" points at them — because full profiling is GO206's course, and it will assume you can already benchmark honestly when you arrive.
#### Worked example: Serial, mutex, atomic — the aggregation benchmark


One problem (sum 1..200,000), three designs, one synchronisation per worker in the parallel versions. On the pack's throttled sandbox the two parallel designs land close together and both beat serial by under 2× — Chapter 2's capacity lesson again — while on an idle multicore machine the same file shows a wider gap. The mutex and atomic lines being neighbours is itself the finding: when synchronisation happens once per worker, its mechanism barely matters; granularity, not primitive choice, was the performance decision. The lab's per-element variant proves the contrapositive on your own numbers.

```go
package agg

import "testing"

func BenchmarkSerial(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Serial()
	}
}

func BenchmarkMutex4(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = MutexShared(4)
	}
}

func BenchmarkAtomic4(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = AtomicShared(4)
	}
}```
Real output of a verified run:

```text
goos: linux
goarch: amd64
pkg: codecheck/ch22ex1
cpu: AMD EPYC 9D25 126-Core Processor               
BenchmarkSerial-4    	      20	    211867 ns/op	       0 B/op	       0 allocs/op
BenchmarkMutex4-4    	      20	    117898 ns/op	     410 B/op	       6 allocs/op
BenchmarkAtomic4-4   	      20	    119359 ns/op	     216 B/op	       6 allocs/op
PASS
ok  	codecheck/ch22ex1	0.306s
```

== Guided lab


Work in a fresh module (`go mod init lab22`).

+ Reproduce the four-way study from the outline: serial, channel pipeline, mutex-guarded per-element, atomic per-element, across 1/2/4/8 workers, on the aggregation problem. Plot or tabulate; estimate the serial fraction from your own data with Amdahl's law and check the estimate against a 16-worker run.
+ Take the per-element mutex version and batch its critical section (local accumulation, one lock per worker) — quantify what granularity alone bought.
+ Write the one-page measurement report: question, method, machine, table, the serial-fraction estimate, and the design conclusion. Claims without the machine named are returned unmarked; that rule is the chapter.


> **Guided lab.**
>
> The per-element designs flatten or degrade as workers rise; the batched designs scale to the machine's real capacity and stop there. Your report's Amdahl estimate predicts the 16-worker result within a sensible margin.


== Practice exercises

*Core — Amdahl arithmetic (Solution 22.1).* For a 5% serial fraction, compute the speedup ceiling and the caps at 2, 4, 8 and 64 workers; state the ceiling's plain-English meaning. Solutions are in Appendix A.

*Core — Hygiene checklist (Solution 22.2).* List the benchmark hygiene rules of this chapter and the specific lie each one prevents. Solutions are in Appendix A.

*Stretch — Idle CPU, slow code (Solution 22.3).* Name the two profiles that diagnose contention and the symptom pattern that sends you to them; note where their full treatment lives. Solutions are in Appendix A.

== Common errors and pitfalls


- *Benchmarking the harness.* Goroutine launch loops and unbuffered channels inside the timed region measure scaffolding. Build the shape once; time the work.
- *Single-run claims.* Margins inside run-to-run noise are not results. benchstat or silence.
- *Optimising the primitive instead of the granularity.* Swapping mutex for atomic at per-element granularity polishes the bottleneck; batching removes it.
- *Quoting numbers without the machine.* A benchmark result is a sentence about one machine on one day; detach the numbers from it and they become folklore.

== Session summary


Honest concurrency measurement rests on RunParallel, state outside the timed region, `-benchmem`, statistical comparison, and a named machine. Amdahl's law caps every scaling story at its serial fraction; contention, handoff granularity, cache effects and GC pressure decide how close to the cap you get — and granularity, far more than primitive choice, is the lever that moves the result.


> **Key points.**
>
> 
> 
> - Speedup ≤ 1/serial fraction. Compute your ceiling before celebrating your slope.
> - Batch synchronisation; the primitive is rarely the bottleneck, the frequency is.
> - benchstat, -benchmem, named machine — or the numbers are anecdotes.
> 
> 


== Recommended videos

- *GopherCon 2025: Go's Trace Tooling and Concurrency* — Bill Kennedy (49:42). Trace tooling shows the scheduler's-eye view of exactly the contention this chapter prices. https://www.youtube.com/watch?v=Gqo0oCfZSjg

- *GopherCon 2023: Building a Highly Concurrent Cache in Go* — Konrad Reiche (40:23). Second visit: the cache talk's measurements are this chapter's method in production dress. https://www.youtube.com/watch?v=vT5zI6-sKe8
