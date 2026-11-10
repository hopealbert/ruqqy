## Chapter 15 — Optimisation Case Study II: Contention, Pools and I/O

### Objectives and time budget

By the end of this session you can:

- Diagnose a bottleneck that is not CPU: lock contention, a connection pool limit, or downstream latency.
- Explain a connection pool as a deliberate concurrency limit, and predict what raising and lowering it does.
- Tune one variable at a time under a fixed load, recording the effect on throughput and p99.
- Recognise when the honest measurement says "the pool is not your problem".

Time budget: about 2 hours — 35 minutes theory, 85 minutes hands-on.

### Theory

#### The bottleneck moves

Week 3's first two case studies attacked CPU and allocation. Systems rarely stop there: remove the CPU cost and the queue forms at the next shared resource — a lock, a pool, a downstream's own limits. The diagnostic order is Chapter 12's profiles first (mutex profile for contention), then the resource's own saturation signals (Chapter 6's USE row): pool wait counts, acquire durations, in-use connections pinned at the maximum.

#### A pool is a concurrency limit wearing a cache's clothes

A `pgxpool` of size N permits at most N queries in flight. Requests beyond N **queue** — inside your process, where queueing is at least visible and bounded — instead of queueing inside the database, where it is neither. The sizing intuition is queueing arithmetic, not folklore: a pool must cover the concurrency the workload actually presents (arrival rate × query duration, Little's law) plus headroom; beyond that, extra connections buy nothing and cost the database memory and scheduling per connection. The folk numbers ("100 connections per core", "twice the cores plus disks") are starting hypotheses for a measurement, not answers — Session 15 exists to replace them with your system's own.

The same shape recurs everywhere: the `http.Transport`'s `MaxIdleConnsPerHost` on the client side, a worker pool's width, a semaphore in front of a fragile downstream. All are bulkheads in embryo (Chapter 21 makes the pattern explicit): a limit whose purpose is to make overload **queue in a chosen place at a chosen cost**.

#### Batching and its price

One way to raise throughput against a chatty boundary is to batch: one query for fifty rows instead of fifty queries. The trade is latency and complexity — a batch waits to fill, fails as a unit, and complicates the code path — so batching is justified by a measured round-trip cost, never by tidiness. If the profile says the time is inside the database executing, batching the trips changes nothing.

### Worked example: a pool sweep that refuses to flatter

The experiment (`ch15-ex1`) fixes the workload — 24 concurrent workers running stock lookups for 5 seconds — and varies only `pgxpool` MaxConns: 2, 8, 32. It was run three times in the verification sandbox; all three rounds, verbatim:

```text
MaxConns= 2  ops= 40589  rate=  8118 ops/s  p50= 1.17 ms  p99= 51.67 ms
MaxConns= 8  ops= 19205  rate=  3841 ops/s  p50= 0.90 ms  p99= 67.63 ms
MaxConns=32  ops= 28647  rate=  5729 ops/s  p50= 0.45 ms  p99= 78.55 ms
MaxConns= 2  ops= 40164  rate=  8033 ops/s  p50= 1.09 ms  p99= 72.62 ms
MaxConns= 8  ops= 46832  rate=  9366 ops/s  p50= 0.85 ms  p99= 51.29 ms
MaxConns=32  ops= 37453  rate=  7491 ops/s  p50= 0.37 ms  p99= 63.51 ms
MaxConns= 2  ops= 19453  rate=  3891 ops/s  p50= 1.23 ms  p99= 66.93 ms
MaxConns= 8  ops= 30019  rate=  6004 ops/s  p50= 1.08 ms  p99= 65.73 ms
MaxConns=32  ops= 41128  rate=  8226 ops/s  p50= 0.33 ms  p99= 63.99 ms
```

Read it the way Chapter 13 taught you. The throughput "winner" rotates — 2, then 8, then 32 each take a round — which is the signature of a difference smaller than the environment's noise: on this shared, throttled sandbox (the queries are sub-millisecond; the machine's CPU is the contended resource), **the pool is not the bottleneck**, and any single-round conclusion ("8 is optimal!") would be folklore manufactured from weather. One signal **is** stable across all three rounds: p50 falls monotonically as the pool grows (about 1.1–1.2 ms at 2, 0.85–1.1 ms at 8, 0.33–0.45 ms at 32) — with only 2 connections for 24 workers, queueing for a connection is a real, repeatable component of the median wait, and it shrinks as the limit relaxes. p99, dominated by scheduler and GC weather on this box, refuses to conclude anything.

The deliverable of a tuning session is allowed to be exactly this: **pool size is not the throughput lever here; the median queueing cost at MaxConns=2 is real and costs nothing to remove at 8; p99 evidence is insufficient on this machine.** On a dedicated database host with slower queries, the same experiment produces a sharper knee — the method, not the numbers, is what transfers.

### Guided lab: find the capstone's non-CPU bottleneck

1. Put the capstone under a fixed vegeta load (Session 16's method, kept mechanical: fixed rate, fixed duration, same data) at a level that stresses but does not saturate.
2. From the dashboard and profiles, nominate the current non-CPU bottleneck: pool, lock or downstream. Write the evidence for the nomination.
3. Change exactly one limit (pool size, transport limit, or the contended structure), re-run the identical load, and record throughput and p99 from the dashboard — three rounds if the first two disagree.
4. Write change log #2: the bottleneck, the changes, the measured effects (including "no reproducible effect" where true), and the final settings with their justification.


> ***Guided lab.***
>
> 
> Change log #2 names one bottleneck with profile or saturation evidence, and every setting it leaves behind carries a measured justification — including the settings it decided not to change.
> 


### Practice exercises

1. **(core)** Using Little's law: an endpoint receives 300 requests/s and each holds a database connection for 25 ms on average. What pool size covers the presented concurrency, and what happens to p99 when the pool is half that?
2. **(core)** In the sweep data, explain why p50 can fall monotonically while throughput shows no stable ordering. What does each metric actually measure here?
3. **(core)** A teammate proposes raising MaxConns to 200 "so we never wait". List the costs that arrive before the benefit does, and the measurement that would settle it.
4. **(stretch)** Repeat the sweep with a deliberately slowed query (a 20 ms server-side cost). Predict — before running — how the picture changes, then run and grade your prediction.

### Common errors and pitfalls

- **One run per setting.** On any real machine, a single round per configuration is a coin flip dressed as an experiment. Rounds, medians, and the humility to report a rotating winner.
- **Tuning the pool when the lock is the queue.** Contention and pooling feel identical from the client's chair (waiting). The mutex profile separates them in one capture; guesswork does not.
- **Unbounded everything.** Removing the limit does not remove the queue; it moves it into the database, the kernel, or the downstream — places with worse visibility and no mercy.
- **Changing two limits because "they're related".** Chapter 14's rule has no exceptions in this chapter either.

### Session summary

Non-CPU bottlenecks yield to the same evidence discipline: nominate from profiles and saturation signals, vary one limit, repeat until the signal separates from the weather — and accept "not the lever" as a finding. The pool that emerges is a chosen, justified concurrency limit, ready to be read as a bulkhead in Chapter 21.


> ***Key points.***
>
> 
> - A pool is a concurrency limit: it decides where overload queues.
> - Little's law sizes the hypothesis; measurement decides.
> - A rotating winner across rounds means the difference is smaller than the noise — report that.
> 


### Recommended videos

See the course video index for this session's verified recordings on profiling and contention. This chapter stands alone without them.
