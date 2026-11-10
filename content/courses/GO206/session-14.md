## Chapter 14 — Optimisation Case Study I: Allocations and GC Pressure

### Objectives and time budget

By the end of this session you can:

- Cut allocations on a hot path using profile and benchmark evidence only, one change at a time.
- Read escape analysis output at working depth and name the usual allocation sources.
- State the narrow conditions under which `sync.Pool` genuinely helps — and produce a measured rejection when they do not hold.
- Keep an optimisation change log in which every kept change cites its benchstat delta and every rejected change cites its numbers too.

Time budget: about 2 hours — 35 minutes theory, 85 minutes hands-on.

### Theory

#### Why allocations are the first target

Chapter 12 established the mechanism: the garbage collector's workload is proportional to how much you allocate and retain. On a request path, allocations are also the cost most directly under the programmer's control — more than scheduler behaviour, more than syscall counts. Session 11's profile report named the capstone's top allocator; Chapter 13 measured the hot path's allocations exactly. This chapter spends that evidence.

#### Where allocations come from

The usual suspects, in the order they are usually found:

- **Interface conversions.** Assigning a concrete value to an `interface{}` parameter (including `any` arguments to formatting and logging calls) can force a heap allocation. It is the hidden tax on `fmt.Sprintf`-built strings — Chapter 13's naive serialiser paid it six times per call.
- **String building.** Concatenation copies; `[]byte`↔`string` conversions copy; formatting allocates intermediate results.
- **Closures and captures.** A closure that captures a variable by reference may move it to the heap.
- **Per-request buffers and slices** created at default capacity and grown by append, paying for every doubling.

The diagnostic instrument is escape analysis: `go build -gcflags '-m'` reports, per allocation site, whether a value escapes to the heap and why ("moved to heap", "escapes to heap"). Read it at working depth — enough to find **why** your buffer escapes (returned? stored in an interface? captured?) — because the fix differs per cause, and a buffer that escapes cannot be stack-rescued by optimism.

#### sync.Pool: the honest advertisement

`sync.Pool` is a concurrent cache of reusable objects, designed to relieve GC pressure from **short-lived, frequently allocated** objects — typically buffers in hot library code. Its contract is deliberately weak: pooled items may vanish at any GC, retrieval is per-processor and approximate, and it is not a cache, a pool of connections, or a place for state. It genuinely helps when the object is expensive to allocate, used briefly, and needed at high rate on many goroutines — and it **costs** when objects are small or rates are low, because `Get`/`Put` and the retention bookkeeping are themselves work. Which is to say: it is a benchmark question, never a style choice. The worked example puts the fashionable candidate on trial.

#### The change-log discipline

One change at a time; benchmark before and after in the same session; keep only what benchstat confirms; write down rejections with their numbers. A rejection recorded is not a failure — it is the evidence that the process works, and it stops the next engineer (or you, in six months) re-proposing the same idea from fashion. The log is a graded artifact: Chapter 24's defense will sample it.

### Worked example: one kept change, one rejected change

The bench (`ch14-ex1`) holds three implementations of the order serialiser: `Marshal` (the before), `Manual` (strconv appends into a pre-sized buffer — candidate A), and `MarshalPooled` (encoding/json through a `sync.Pool` of buffers, returning a copy — candidate B, the fashionable one). Ten runs each, benchstat verdicts:

Candidate A, against the baseline:

```text
          │  before.txt  │              manual.txt              │
          │    sec/op    │    sec/op     vs base                │
Marshal-4   4.208µ ± 29%   1.090µ ± 37%  -74.11% (p=0.000 n=10)
          │    B/op      │    B/op     vs base                  │
Marshal-4   256.00 ± 0%    96.00 ± 0%   -62.50% (p=0.000 n=10)
          │  allocs/op   │  allocs/op   vs base                 │
Marshal-4   3.000 ± 0%     1.000 ± 0%   -66.67% (p=0.000 n=10)
```

Every column agrees, every p-value is 0.000: **kept**. The single remaining allocation is the result slice itself — the floor for a function that returns fresh bytes.

Candidate B, against the same baseline:

```text
          │    sec/op    │    sec/op     vs base          │
Marshal-4   4.208µ ± 29%   4.178µ ± 30%  ~ (p=0.971 n=10)
          │    B/op      │    B/op     vs base            │
Marshal-4   256.0 ± 0%     256.0 ± 0%   ~ (p=1.000 n=10)
          │  allocs/op   │  allocs/op   vs base           │
Marshal-4   3.000 ± 0%     3.000 ± 0%   ~ (p=1.000 n=10)
```

**Rejected, with the numbers as the reason.** The pool saved nothing — because `json.Marshal`'s allocations happen **inside** the library (the value graph and the output slice), not in the buffer the pool recycles; the pooled buffer was never the cost. This is the chapter in one exhibit: the plausible, blog-endorsed optimisation, measured, found empty, and written down so it stays rejected.


> ***Watch out.***
>
> 
> Candidate B also carries a correctness tax the benchmark cannot see: an `Encoder` appends a trailing newline (visible in the example program's output), and returning the pooled buffer without copying would hand callers memory the pool can reuse under them. A change that is neutral in performance and negative in correctness is the easiest rejection you will ever write.
> 


### Guided lab: optimise the identified allocator

1. Take the top allocator from profile report #1 (Session 11) — or the serialisation path if yours matched the example's. State the hypothesis in one sentence: "X allocates because Y; change Z should reduce allocs/op from A to B."
2. Make exactly one change. Re-run the Chapter 13 benchmark pair and benchstat them in the same session.
3. Re-capture the heap profile under the Chapter 11 load and confirm the allocator's `alloc_space` moved as predicted.
4. Write change log #1: hypothesis, change, benchstat verdict, profile confirmation — and any candidate you rejected, with its numbers.


> ***Guided lab.***
>
> 
> Change log #1 contains at least one kept change with p < 0.05 evidence and at least one honestly recorded rejection or a statement of which candidates were considered and why they were not tried.
> 


### Practice exercises

1. **(core)** Run escape analysis (`-gcflags '-m'`) on the `Manual` serialiser and on `MarshalPooled`. Identify where the remaining allocations escape and why, quoting the compiler's lines.
2. **(core)** Construct a case where `sync.Pool` **does** win: a large, short-lived buffer at high concurrency. Benchmark pooled versus fresh allocation and report the crossover conditions you observe.
3. **(core)** Your change halves `allocs/op` but benchstat says time is `~`. Under the course rule, do you keep it? Argue both the ruling and the exception you would need.
4. **(stretch)** Apply the preallocation question to slice growth: benchmark building a 1,000-element slice by append from `nil`, from capacity 16, and from exact capacity, with `-benchmem`, and state the rule your numbers support.

### Common errors and pitfalls

- **Two changes, one benchmark.** Attribution dies; the worse change rides in on the better one's numbers. One change per measurement, no exceptions for "obvious" pairings.
- **Faster benchmark, worse system.** A change that wins locally by retaining memory (a bigger cache, a longer-lived buffer) can lose globally in `inuse_space`. Check the heap profile after, not just the benchstat.
- **Pooling as a default.** `sync.Pool` in code that runs ten times a second is ceremony around nothing. Rate and object cost first, pool second — measured either way.
- **Deleting the rejected code and the record with it.** The record is the asset; the code was the experiment.

### Session summary

Allocations are measured exactly, attacked at their diagnosed source, and every change — kept or rejected — is a benchstat citation in a written log. The `sync.Pool` rejection is worth as much as the 74% win: it is proof the process, not fashion, is driving.


> ***Key points.***
>
> 
> - Escape analysis says why; profiles say where; benchstat says whether.
> - Kept changes cite deltas with p-values. Rejected changes cite theirs.
> - A faster benchmark with a worse heap profile is not a win.
> 


### Recommended videos

See the course video index for this session's verified recordings on Go garbage collection and allocation behaviour. This chapter stands alone without them.
