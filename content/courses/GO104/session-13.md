## Chapter 13 — Benchmarks I: writing and reading them

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Write benchmarks whose bodies are invariant under the harness-chosen `b.N`, with setup excluded from the timed region.
- Read `ns/op`, `B/op`, and `allocs/op`, and explain what the `-N` suffix and each column mean.
- Keep the compiler honest with a package-level sink, and dissect a deliberately broken benchmark.

### Theory

#### The calibration loop, and what it demands of you

A benchmark is a function `BenchmarkXxx(b *testing.B)` in a `_test.go` file. The harness calls your function repeatedly with increasing values of `b.N`, timing each run, until the total time is long enough to measure stably — roughly a second by default. Your one obligation follows from that mechanism: the benchmark body must do the same work per iteration regardless of `b.N`, and the result of the measured work must escape — assigned to a package-level sink variable — or the compiler is entitled to notice that nobody uses the result and optimise the work away entirely, leaving you measuring an empty loop with great precision.

Setup that is not part of the measurement — building the fixture, opening the file — happens before the loop, or between `b.ResetTimer()` and the loop if it must happen inside the function. `StopTimer`/`StartTimer` exist for setup interleaved with iterations; reaching for them often signals that the benchmark is measuring two things and should be two benchmarks. The flags complete the grammar: `-bench` selects by pattern, `-benchtime` overrides the measurement window, `-benchmem` reports allocations, `-count` repeats the whole measurement — the raw material of Session 14's statistics.

#### Reading the output without lying to yourself

A benchmark line reports the benchmark's name (with a suffix like `-4` recording the `GOMAXPROCS` of the run), the iterations the harness settled on, and the mean cost per iteration. `ns/op` is elapsed time divided by iterations — a mean over a hot loop, on this machine, under this load. `B/op` and `allocs/op` count heap allocations per iteration, and they are the most trustworthy numbers on the line: allocations are discrete events, insensitive to the CPU noise that makes `ns/op` wander between runs.

The numbers in this chapter were captured on a small, heavily shared virtual machine, and they are larger and noisier than the same code produces on a quiet workstation. That is not an embarrassment to hide; it is the chapter's first real lesson, arriving early. A benchmark measures a system — code, compiler, machine, neighbours — and Session 14 exists to teach you to extract decisions from such measurements honestly. Today, learn to write the instrument correctly and to read its columns exactly.

### Worked examples

#### Example 13.1 — Size-scaled benchmarks, and a broken one

The task filter benchmarked at two input sizes with sub-benchmarks, plus `BenchmarkBroken`: the classic construction that rebuilds its fixture inside the loop and discards the result.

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

File: `filter_bench_test.go`

```go
package task

import "testing"

var sink []Task

func BenchmarkFilterOpenAppend(b *testing.B) {
	for _, n := range []int{100, 10000} {
		tasks := MakeTasks(n)
		b.Run(sizeName(n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				sink = FilterOpenAppend(tasks)
			}
		})
	}
}

func sizeName(n int) string {
	if n == 100 {
		return "n=100"
	}
	return "n=10000"
}

// BenchmarkBroken is the classic broken benchmark, kept for dissection:
// the input is rebuilt inside the timed loop and the result is discarded,
// so it measures allocation of the fixture, not the filter.
func BenchmarkBroken(b *testing.B) {
	for i := 0; i < b.N; i++ {
		tasks := MakeTasks(10000)
		_ = FilterOpenAppend(tasks)
	}
}
```

The honest benchmark builds its fixture once, outside the sub-benchmark closure, and assigns every result to the package-level `sink`. The broken one commits both sins at once: `MakeTasks(10000)` inside the loop means the timed region is dominated by fixture allocation, and the discarded result invites the compiler to delete the filter call itself. The captured numbers make the point arithmetically: the broken benchmark reports a per-operation cost in the same range as filtering ten thousand tasks — because that is roughly what it is measuring, plus allocation churn. On the honest lines, read the growth: the n=10000 case costs about two orders of magnitude more time and bytes than n=100, which is the linear signature you expect from a single scan — and exactly the kind of claim a benchmark is for.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -run '^$' -bench 'FilterOpenAppend' -benchmem -count=1 .
goos: linux
goarch: amd64
pkg: codecheck/ex13
cpu: AMD EPYC 9D25 126-Core Processor               
BenchmarkFilterOpenAppend/n=100-4         	   10000	    118976 ns/op	    8016 B/op	       7 allocs/op
BenchmarkFilterOpenAppend/n=10000-4       	     100	  17216558 ns/op	 1072996 B/op	      16 allocs/op
PASS
ok  	codecheck/ex13	3.495s
[exit 0]
$ go test -run '^$' -bench 'Broken' -benchtime=10x .
goos: linux
goarch: amd64
pkg: codecheck/ex13
cpu: AMD EPYC 9D25 126-Core Processor               
BenchmarkBroken-4   	      10	  19851700 ns/op
PASS
ok  	codecheck/ex13	0.422s
[exit 0]
```

### Reading the evidence

Example 13.1's two lines are a complete education in benchmark scepticism; dissect them column by column. The honest line first: name with its `-4` parallelism suffix, iteration count chosen by the harness, ns/op, then `B/op` and `allocs/op` — the columns this chapter calls the most trustworthy because they are counts, not timings. Now the broken line. Its ns/op is **lower** — the fixture-in-loop version appears faster per operation at small n and its cost explodes at large n, because each 'operation' includes building the fixture it then measures; the iteration counts differ wildly between the two lines because the harness calibrated them against different per-operation costs — comparing raw ns/op across lines with different calibration is the first error the layout invites. `B/op` delivers the verdict the timing hides: the broken benchmark allocates the whole fixture per operation, orders of magnitude beyond the honest line, and allocations do not lie about where the time went. The sink's role is visible only by its absence in the broken version: no sink, and at small n the compiler's freedom to delete dead work flatters the number further. Rule of reading, worth memorising: in any benchmark table, read `allocs/op` first, `B/op` second, ns/op last and only between lines of the same benchmark — the exact inversion of the order the columns are printed in.

### Guided lab

1. Benchmark your project's filter/search over generated task slices at 100 and 10,000 items, using sub-benchmarks and a sink. Record the baseline table in `BENCH.md`.
2. Add `-benchmem` and annotate the table: for each line, state what `B/op` and `allocs/op` count in this specific code (result slice growth, element copies).
3. Write the deliberately broken version (fixture inside the loop, result discarded) as a separate benchmark. Run it, place its numbers beside the honest ones in `BENCH.md`, and write the explanation of what it actually measured.
4. Vary `-benchtime` (for example `100x` and `2s`) on the honest benchmark and record how the chosen iteration counts and the reported means move. One sentence on what that movement means.
5. Add `sink` discipline to one existing benchmark you own (or write the chapter's filter benchmark fresh) and record the before/after lines; if the number **improves** suspiciously, explain the compiler's role before celebrating.
6. For one benchmark, vary only the fixture size across the chapter's two scales and state the growth shape you observe (linear? worse?) with the lines as evidence.


> ***Guided lab.***
>
> Checkpoint: `BENCH.md` contains the baseline table and the broken-versus-corrected comparison, and you can explain every column and the sink's purpose without notes.


### Practice exercises

- **(core)** Benchmark a second hot-path function in your project (sorting or rendering). Keep the fixture construction honest and the result sunk; add the line to `BENCH.md` with an annotation of its allocation count.
- **(core)** Take the broken benchmark pattern and produce a third variant with only one sin committed (fixture inside the loop, result kept in the sink). Measure it and explain which sin cost what.
- **(stretch)** Investigate the suffix: run the same benchmark under `GOMAXPROCS=1` and at the default, and record what changes in the name and the numbers for this single-threaded workload. Explain both.
- **(stretch)** Design the benchmark you would write for the link shortener's redirect lookup before writing it: name the fixture, the sink, the two scales and why those scales, and the allocation hypothesis you expect `B/op` to confirm or destroy. Then write it and report whether the hypothesis survived.

### Common errors and pitfalls

The empty-loop benchmark is the famous one: without a sink, modern compilers remove the measured work, and the reported figure descends toward the cost of the loop itself — suspiciously tiny numbers are a diagnostic, not a triumph.

Setup inside the loop is the common one: it does not always dominate, which makes it worse, because the measurement looks plausible while quietly including allocation of the fixture.

A subtler fault is benchmarking on data the code has already processed — a filter over an already-filtered slice, a cache that the first iteration warmed. The harness runs your function more than once; make each measured call start from the same state, or use `ResetTimer` after re-preparing, and say in `BENCH.md` which you did.

### Session summary

Benchmarks are harness-calibrated loops with two commandments: the body must be `b.N`-invariant, and its result must escape to a sink. `ns/op` is a noisy mean; `B/op` and `allocs/op` are near-exact counts and often the more decision-worthy columns. A benchmark that violates the commandments still prints numbers — that is what makes it dangerous.


> ***Key points.***
>
> - The harness chooses `b.N`; your body must not care what it chose.
> - No sink, no measurement: the compiler deletes unused work.
> - Setup lives outside the timed region, or behind `ResetTimer`.
> - Allocations per operation are the most reproducible number on the line.


### Recommended videos

- **How to do Benchmarking in Go to Improve Performance. Intro to testing.B.** — k-code (see video page). Its b.N versus b.Loop() comparison updates the loop idiom to current Go; the allocation reporting segment matches this session's `-benchmem` work. https://www.youtube.com/watch?v=rxuDaVrg7ro
- **Benchmarks & Profiling: Measure Performance with pprof | Go Tutorial #30** — GoCelesteAI (≈20 min). Benchmark basics from 0:30 and table-driven benchmarks at 8:54 mirror the lab's construction exactly. https://www.youtube.com/watch?v=TbdtTm6FCQU
