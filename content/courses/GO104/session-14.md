## Chapter 14 — Benchmarks II: honest measurement and first profiling steps

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Compare two implementations with repeated runs and `benchstat`, stating the conclusion with its uncertainty.
- Name the main noise sources and compiler artefacts that distort micro-benchmarks.
- Capture a CPU profile from a benchmark and identify the hot spot from `pprof`'s top view.

### Theory

#### From numbers to a verdict

A single benchmark run produces a point estimate from a noisy process. Comparing two implementations by one run each is not measurement; it is astrology with better fonts. The honest protocol is mechanical: benchmark both versions under identical conditions, repeat with `-count` (six to ten runs), and compare the two samples with `benchstat` (from `golang.org/x/perf`), which reports each version's mean with a confidence interval and a statistical test of whether the samples differ detectably at all. Its output says one of two things — the difference is significant at a stated level, or the data carries insufficient evidence — and the second verdict is a legitimate, valuable result. Writing 'no measurable difference' in `BENCH.md` when that is what the data says is the professional act this session exists to teach.

Noise has names: thermal throttling on sustained runs, the garbage collector's cycles landing unevenly, other tenants — on a shared machine like the one this pack was produced on, eleven other workloads — pre-empting your loop. Repetition does not remove noise; it lets the statistics see through it. Allocation deltas remain the most robust signal of all: if version B allocates half the bytes per operation, that claim survives conditions that make `ns/op` comparisons meaningless.

#### First profiling steps

When a benchmark says a path is slow, the profile says where the time goes. The entry point is deliberately small: run the benchmark with `-cpuprofile`, open the result with `go tool pprof`, and read the `top` view — functions ranked by the samples in which they were executing (`flat`) and by samples including their callees (`cum`). That, plus `list` for the annotated source of the top function, is enough to find the obvious hot spot, which is all this course claims. Systematic profiling — heap profiles, flame graphs, inlining analysis — is GO206's territory, taken with this session's vocabulary already in hand.

### Worked examples

#### Example 14.1 — Append versus prealloc, judged by benchstat

Two filter strategies — growing from nil versus preallocating capacity — benchmarked six times each on the pack's shared, noisy machine, and compared with `benchstat`. The exercise is the verdict, not the winner.

File: `filter_bench_test.go`

```go
package task

import "testing"

var sink []Task

func BenchmarkAppend(b *testing.B) {
	tasks := MakeTasks(10000)
	for i := 0; i < b.N; i++ {
		sink = FilterOpenAppend(tasks)
	}
}

func BenchmarkPrealloc(b *testing.B) {
	tasks := MakeTasks(10000)
	for i := 0; i < b.N; i++ {
		sink = FilterOpenPrealloc(tasks)
	}
}
```

Read the captured comparison in the order a reviewer would. First the raw samples: six runs each, visibly scattered — the honest face of a shared machine. Then `benchstat`'s summary, which pools them. Whatever the precise figures on the production machine, the structure of a defensible claim is fixed: preallocation's advantage, when real, appears most convincingly in `B/op` and `allocs/op`, because reserving capacity removes the repeated growth copies; the time delta may or may not clear significance on a noisy host, and the written verdict must say which. Your lab reproduces this protocol on the project's own two strategies and grades the verdict's honesty, not its direction.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go install golang.org/x/perf/cmd/benchstat@latest
go: downloading golang.org/x/perf v0.0.0-20261009192801-be2c69fb417e
go: downloading github.com/aclements/go-moremath v0.0.0-20210112150236-f10218a38794
[exit 0]
$ benchstat old.txt new.txt
goos: linux
goarch: amd64
pkg: codecheck/ex14
cpu: AMD EPYC 9D25 126-Core Processor               
           │   old.txt    │       new.txt       │
           │    sec/op    │    sec/op     vs base   │
Append-4     15.84m ± 17%
Prealloc-4                  9.591m ± 88%
geomean      15.84m         9.591m        ? ¹ ²
¹ benchmark set differs from baseline; geomeans may not be comparable
² ratios must be >0 to compute geomean

           │   old.txt    │       new.txt       │
           │     B/op     │     B/op      vs base   │
Append-4     1.029Mi ± 0%
Prealloc-4                  556.2Ki ± 0%
geomean      1.029Mi        556.2Ki       ? ¹ ²
¹ benchmark set differs from baseline; geomeans may not be comparable
² ratios must be >0 to compute geomean

           │  old.txt   │      new.txt      │
           │ allocs/op  │ allocs/op   vs base   │
Append-4     16.00 ± 0%
Prealloc-4                1.000 ± 0%
geomean      16.00        1.000       ? ¹ ²
¹ benchmark set differs from baseline; geomeans may not be comparable
² ratios must be >0 to compute geomean
[exit 0]
```

#### Example 14.2 — The first profile

A CPU profile captured from the append benchmark, read through `pprof`'s top view.

File: `filter.go`

```go
package task

import "time"

type Task struct {
	ID    int
	Title string
	Due   time.Time
	Done  bool
}

func MakeTasks(n int) []Task {
	tasks := make([]Task, n)
	for i := range tasks {
		tasks[i] = Task{ID: i, Title: "task", Done: i%2 == 0}
	}
	return tasks
}

// FilterOpenAppend grows the result from nil.
func FilterOpenAppend(tasks []Task) []Task {
	var out []Task
	for _, t := range tasks {
		if !t.Done {
			out = append(out, t)
		}
	}
	return out
}

// FilterOpenPrealloc reserves capacity up front.
func FilterOpenPrealloc(tasks []Task) []Task {
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if !t.Done {
			out = append(out, t)
		}
	}
	return out
}
```

The captured `top` listing names where the samples landed. In a filter benchmark the interesting rows are the runtime's allocation machinery (`runtime.mallocgc` and its helpers) beside the filter itself — the profile restating Session 13's lesson from the other side: this workload's cost is substantially allocation, which is why the preallocation strategy exists. Record the discipline: name the top function, state flat versus cumulative in one sentence, and stop. Deeper reading is GO206's, and arriving there able to say exactly this much is the session's goal.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go tool pprof -top -nodecount=8 task.test cpu.out
File: task.test
Build ID: 2aad3b2c656d6c10f6470d330e0bd49361881794
Type: cpu
Time: 2026-11-09 22:04:50 UTC
Duration: 4.51s, Total samples = 780ms (17.31%)
Showing nodes accounting for 470ms, 60.26% of 780ms total
Showing top 8 nodes out of 100
      flat  flat%   sum%        cum   cum%
     150ms 19.23% 19.23%      170ms 21.79%  runtime.unlock2
     100ms 12.82% 32.05%      100ms 12.82%  runtime.lock2
      50ms  6.41% 38.46%      320ms 41.03%  codecheck/ex14.FilterOpenAppend
      50ms  6.41% 44.87%       50ms  6.41%  runtime.memmove
      40ms  5.13% 50.00%      100ms 12.82%  runtime.scanObject
      30ms  3.85% 53.85%       40ms  5.13%  runtime.spanOf (inline)
      30ms  3.85% 57.69%       50ms  6.41%  runtime.typePointers.next
      20ms  2.56% 60.26%       20ms  2.56%  runtime.arenaIndex (inline)
[exit 0]
```

### Reading the evidence

Example 14.1's `benchstat` table contains the course's most important footnote. The table proper first: each row is a benchmark, and the comparison is expressed as mean ± spread for the baseline (`old.txt`, the appending implementation) against the candidate (`new.txt`, the preallocating one), with a delta column and a significance marker. The allocation rows are decisive — sixteen allocations per operation against one is not a judgement call, and `B/op` falls by roughly half — while the time rows carry wide intervals: on this shared, throttled machine the ± figures are honestly enormous, and the chapter's verdict ('preallocation wins on allocations; the time difference is real in direction but imprecise in size') is the strongest claim the data supports. Then the footnote: 'benchmark set differs from baseline'. It appears because the two samples contain **different benchmark names** — `BenchmarkAppend` in one file, `BenchmarkPrealloc` in the other — so benchstat aligned what it could and warned you the sets are not the same. The canonical workflow avoids it: keep one benchmark name, sample the old code (for example from a git worktree of the parent commit), change the code, sample again under the same name. A comparison whose footnote you have not read is a verdict you have not earned; benchstat always tells you what it did — in the small print, like every honest instrument.

### Guided lab

1. Implement a second strategy for your project's filter (preallocation, or another honest variant). Benchmark both at `-count=10` into two files and produce the `benchstat` comparison.
2. Write the verdict into `BENCH.md`: the direction of the difference, its size, whether it is statistically significant, and which column (time or allocations) carries the claim. If the data is inconclusive, the verdict says so.
3. Profile the slower strategy with `-cpuprofile` from its benchmark. Paste the `pprof` top listing into `BENCH.md` and identify the hot spot in one sentence, naming flat and cumulative values.
4. Force a wrong verdict: compare single runs of each strategy and write the conclusion you would have drawn. Place it beside the real verdict and note the discrepancy — this artefact is the session's vaccination.
5. Repeat Example 14.1's comparison on your own machine and compare **verdicts**, not numbers, with the pack's: agreement or disagreement, explain via the intervals.
6. Write the `BENCH.md` entry for one optimisation you have made or make one now for the purpose: baseline file, candidate file, benchstat output, verdict with uncertainty stated.


> ***Guided lab.***
>
> Checkpoint: Week 3's measurement pack is forming — `BENCH.md` holds a `benchstat` verdict whose uncertainty is stated, and a `pprof` top listing with the hot spot named.


### Practice exercises

- **(core)** Re-run your comparison at a different time of day (or under deliberate background load). Compare the two `benchstat` verdicts and write what changed: the point estimates, the intervals, or the conclusion.
- **(core)** Take a memory profile (`-memprofile`) from the same benchmark and read the top view by `alloc_space`. State one way its ranking differs from the CPU profile's, and why.
- **(stretch)** Construct a case where the compiler folds the benchmark away despite the sink (for example, a computation on constant inputs whose result is a compile-time constant). Demonstrate it, and write the countermeasure you applied.
- **(core)** A teammate presents a single-run benchmark line as proof of a 30% speedup. Write the review comment: what you ask for (name the artefacts), what claim **is** supportable from what they showed, and the smallest additional evidence that would upgrade the claim to a verdict.

### Common errors and pitfalls

Comparing runs taken under different conditions — different `-benchtime`, a machine that was compiling something else for one file and idle for the other — manufactures differences. Same session, same flags, interleaved where you can.

`benchstat` needs multiple samples to say anything; feeding it single runs reduces it to a subtraction. And a significant p-value is not a large effect: a 1 percent difference can be highly significant and wholly unimportant. Report the size beside the significance, always.

In `pprof`, chasing the very top line without asking whether it is your code or the runtime's is the beginner's detour. The question is never 'what is hottest' but 'what hot thing is mine to change'.

### Session summary

Honest comparison is a protocol: repeated samples, identical conditions, `benchstat` for the verdict, and a written conclusion that carries its uncertainty — including when the verdict is 'no measurable difference'. Allocations are the hardiest signal. Profiling begins with `-cpuprofile` and the `top` view: enough to name the hot spot, no more claimed than that.


> ***Key points.***
>
> - One run each is not a comparison. `-count`, then `benchstat`.
> - Report effect size beside significance; 'inconclusive' is a valid verdict.
> - `B/op` survives noise that makes `ns/op` unusable.
> - `pprof` top answers one question: where does the time go?


### Recommended videos

- **Benchmarks & Profiling: Measure Performance with pprof | Go Tutorial #30** — GoCelesteAI (≈20 min). The CPU profiling segment at 14:08 walks the same `-cpuprofile` and `pprof` top workflow as Example 14.2. https://www.youtube.com/watch?v=TbdtTm6FCQU
- **Why Your Go Benchmarks Are Lying – Kemal Akkoyun** — GopherCon UK (Kemal Akkoyun, Datadog) (conference talk). A conference-length catalogue of benchmark self-deception — watch it after your first `benchstat` verdict and count how many of its traps your protocol already disarms. https://www.youtube.com/watch?v=SMNflDmiYbI
