## Chapter 13 — Benchmarking Rigorously

### Objectives and time budget

By the end of this session you can:

- Write benchmarks whose measured work cannot be optimised away or polluted by setup.
- Compare two runs statistically with benchstat, and state what "no significant difference" obliges you to conclude.
- Establish and archive baselines for the capstone's hot paths — the "before" evidence for Chapters 14–15.
- Explain, precisely, what a benchmark does not measure.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### The three ways a benchmark lies

GO104 introduced `testing.B`; this chapter is about trusting it. A benchmark lies in three classic ways.

**The compiler removes the work.** If a benchmark's result is never used, the compiler may eliminate the computation entirely, and you measure an empty loop's honesty. The defences: assign results to a package-level sink variable, and prefer `b.Loop()` (Go 1.24+), which keeps the measured body from being optimised away and handles the timer more carefully than the hand-rolled `for i := 0; i < b.N; i++` of older code (the examples in this pack keep the classic form where the sink pattern is the lesson, and say so).

**Setup leaks into the measurement.** Building fixtures, opening files, or seeding data inside the timed region charges rent to the wrong tenant. Prepare before the loop; use `b.ResetTimer()` where setup must happen inside the benchmark function; with `b.Loop()`, setup placed before the loop is excluded by construction.

**One run, believed.** A single `ns/op` figure on a shared, throttled, thermally variable machine is a sample from a wide distribution. The discipline: repeat (`-count=6` or more), keep the environment still, and compare distributions statistically — which is benchstat's whole job.

#### benchstat and the meaning of "~"

`benchstat old.txt new.txt` reports, per benchmark, the geometric picture: median, spread (±%), the percentage delta, and a p-value from a Mann–Whitney U test. Its most important output is the one beginners skip: `~`, meaning **no statistically significant difference at p > 0.05**. The `~` verdict obliges a specific conclusion — **you have not shown a change** — and therefore, under this course's evidence rule, the change is not adopted for performance reasons. A ±40% spread (which you will see in this chapter's own verified numbers, taken on a busy shared sandbox) tells you the environment, not the code, is the loudest signal; allocations (`B/op`, `allocs/op`) are by contrast exact integers, immune to machine weather, and on noisy machines they are often the only trustworthy column.

#### Benchmarks measure code, not systems

A benchmark runs one function, hot, in a loop, with everything cached and no neighbours. Production runs many functions, cold and warm, against contended resources. The benchmark's question is narrow — **did this change make this code faster, using less memory?** — and Chapters 16–17 exist because systems answer differently. Confusing the two produces the classic blunder: a micro-optimised serialiser inside a service whose bottleneck is a database pool. Evidence order matters: profiles and load tests say **where**; benchmarks say **whether a local change helped**.

### Worked example: three serialisers, one baseline

The capstone's order representation can be produced three ways (`ch13-ex1`): naive `fmt.Sprintf` field-by-field building (how the code grew), `encoding/json` on the struct (the obvious rewrite), and a hand-rolled `strconv` append into a pre-sized buffer. All three print byte-identical output (the program verifies this before the benchmarks run — a benchmark of code that computes different things compares nothing). The baseline run, `-count=6`, summarised by benchstat:

```text
                   │    sec/op    │
SerialiseNaive-4     6.704µ ± 51%
SerialiseMarshal-4   10.03µ ± 69%
SerialiseManual-4    2.601µ ± 41%
                   │     B/op     │
SerialiseNaive-4       160.0 ± 0%
SerialiseMarshal-4     256.0 ± 0%
SerialiseManual-4      96.00 ± 0%
                   │  allocs/op   │
SerialiseNaive-4       6.000 ± 0%
SerialiseMarshal-4     3.000 ± 0%
SerialiseManual-4      1.000 ± 0%
```

Two lessons live in this table. First, the counterintuitive one: `json.Marshal` is the **slowest in time** and the **heaviest in bytes** of the three here, yet the middle in allocations — a reminder that "use the standard library" is a correctness and maintenance argument, not automatically a performance one, and that only measurement arbitrates. Second, the meta-lesson: the time column's spreads (±41–69%) are enormous because this run shared a throttled machine with other work, while the allocation columns are exact to the byte. In Chapter 14 you will accept or reject changes on precisely this basis: allocations always, time only when benchstat's p-value says the signal survived the noise.

The full per-run output and the test file are in `ch13-ex1` (`baseline.txt` is the archive the lab pattern copies).

### Guided lab: capstone baselines

1. Choose the capstone's two hot paths (the order serialisation, and one repository query path's in-process portion — query construction and row scanning, not the round trip).
2. Write or repair their benchmarks to this chapter's standard: results sunk, setup outside the loop, `-benchmem` reported, identical-output assertion where two implementations are compared.
3. Run `-count=10` baselines on the quietest machine available to you; archive the raw files in the capstone repo under `bench-results/` with the date and machine noted.


> ***Guided lab.***
>
> 
> The repo holds archived baseline files, and you can state, for each benchmark, its median, its spread, and its exact allocation figures — the "before" that Chapters 14–15 will be judged against.
> 


### Practice exercises

1. **(core)** Write a benchmark that deliberately suffers dead-code elimination (result unused, no sink), show its absurd `ns/op`, then fix it and show the honest figure. Explain the difference in one paragraph.
2. **(core)** Using the chapter's baseline numbers, argue in three sentences whether "Manual is faster than Marshal" is established, and whether "Naive is faster than Marshal" is — citing the spreads.
3. **(core)** A benchmark reports 100 ns/op ± 2% on a laptop and 4 µs/op ± 50% in CI. List the environmental suspects in the order you would check them.
4. **(stretch)** Convert one benchmark to `b.Loop()` form, run both forms with `-count=10`, and benchstat them against each other. Report whether the harness change itself moved the numbers.

### Common errors and pitfalls

- **Comparing runs from different days/machines as if paired.** Baselines are re-taken in the same session as the change, on the same machine, interleaved where possible.
- **Cherry-picking the best run.** The distribution is the result. Reporting a minimum as "the" number is fabrication with extra steps.
- **Benchmarking the wrong unit.** A 200 ns saving in a function called once per request, inside a 40 ms request, is not an optimisation; it is a hobby. Profiles decide where benchmarks matter.
- *Forgetting `-benchmem`.* Time-only benchmarks approve changes that trade CPU for allocation pressure — and Chapter 11 taught us where that bill arrives.

### Session summary

Rigorous benchmarking is a statistical practice: sinks against elimination, setup outside the loop, repetitions into benchstat, `~` respected as a verdict, allocations trusted when time is weather. The capstone now has archived baselines. Next: spend them.


> ***Key points.***
>
> 
> - Sink results, isolate setup, repeat runs — or the number is fiction.
> - benchstat's `~` means "not shown": the change does not ship on performance grounds.
> - On noisy machines, `B/op` and `allocs/op` are the columns that cannot lie.
> 


### Recommended videos

- **Why Your Go Benchmarks Are Lying** — Kemal Akkoyun (GopherCon UK). Dead-code elimination, noisy neighbours, `b.Loop`, benchstat and perflock, from a Prometheus maintainer who benchmarks for a living. (Course video index.)
