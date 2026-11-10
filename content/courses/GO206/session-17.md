## Chapter 17 — Load Testing II: Saturation and Honest Reading

### Objectives and time budget

By the end of this session you can:

- Step-load a system past its baseline to the saturation knee, and recognise the knee when it arrives.
- Attribute saturation to a specific resource using dashboards, traces and profiles captured at the knee.
- Define capacity as the rate at which the SLO still holds — never the peak rate before collapse.
- Refuse the flattering readings: averages, peak throughput, and the timeout that "didn't count".

Time budget: about 2 hours — 35 minutes theory, 85 minutes hands-on.

### Theory

#### The knee, and what lives beyond it

Every system has a rate beyond which additional offered load produces **less** completed work: queues grow, latency explodes, clients time out and retry, and the system spends its capacity on overhead and doomed work instead of completions. The graph of achieved throughput against offered rate rises, bends (the **knee**), and can turn downward. Latency tells the same story earlier and more sensitively: percentiles hold, then the tail detaches from the median, then the median itself goes. Your job in the lab is to find the knee with evidence and to name the first resource that saturated — CPU run-queue, a connection pool, database locks, a downstream — because "we hit the limit" without the resource named is a horoscope, not a result.

#### Saturation signatures

Each resource signs its saturation differently, which is why the capture at the knee includes all three pillars:


| **Resource** | **Signature at the knee** |
| --- | --- |
| CPU | Utilisation pinned; run-queue above core count; profiles show the same hot code, just more of it |
| Connection pool | In-use pinned at max; acquire wait climbing; database itself idle-ish, waiting for work it never receives |
| Database | Active sessions at max; lock waits in `pg_stat_activity`; the slow-query span dominating traces |
| Downstream service | Its RED degrades first; your traces show the time inside the client span; your pool of connections to it exhausted |
| Memory/GC | Heap sawtooth steepening; GC CPU share rising in profile; allocation rate from Chapter 11's numbers |


#### Capacity is an SLO statement

The deliverable sentence is never "the API does 4,000 requests a second" — it does, briefly, badly, at 39% success, as you are about to see. Capacity is: **the highest offered rate at which the SLO still holds** — success ratio and p99 inside their objectives, sustained over the test's steady state. Everything above that rate is not capacity; it is the failure envelope, which is still worth mapping (you want to know how the system degrades), but it is reported as such.

#### The flattering readings, refused

Three habits corrupt load-test reports. **Averages** hide the tail the SLO is written about. **Peak throughput** quotes the best second of a collapse. And the subtlest: **client timeout treated as non-event**. When a client times out at 10 s, the server frequently completes the work anyway — the order exists, the charge happened — so the system's own count of "successful orders" exceeds the client's count of successful responses, and both sides' dashboards tell a different story about the same minute. GO204's idempotency is what stands between that gap and double-charged customers.

### Worked example: a real collapse, measured

Stepping the Chapter 16 target up (15 s per step, same sandbox caveats — generator, API and database co-located on a throttled shared machine, so absolute rates are this sandbox's, and the **shape** is the lesson):

```text
rate 150/s :  success 100.00%   p50 0.95 ms   p95 4.9 ms    p99 16.5 ms
rate 400/s :  success 100.00%   p50 0.83 ms   p95 6.3 ms    p99 22.1 ms
rate 800/s :  success 100.00%   p50 0.74 ms   p95 8.8 ms    p99 27.1 ms
rate 2000/s:  success  79.59%   p50 2.15 s    p95 3.84 s    p99 3.97 s   throughput achieved 1425/s
rate 4000/s:  success  39.35%   p50 57 µs*    p95 3.18 s    p99 3.78 s   throughput achieved 1114/s
```

(The 4000/s median is the flattering-reading exhibit: over 60% of requests failed fast — refused or errored immediately — so the "median latency" mostly measures **rejections**, which are quick. A median can improve while the system collapses. Percentiles are only meaningful alongside the success ratio.)

Read the shape. To 800/s the system is unbothered: success perfect, p99 in tens of milliseconds. Between 800 and 2000 the knee: p50 jumps three orders of magnitude (the queue is now the latency), one request in five fails, and achieved throughput (1,425/s) falls **below** the offered rate — work is being spent on requests that will time out. At 4000, achieved throughput falls further, to 1,114/s: past the knee, offering more produces less. And the database's own ledger closes the argument of the theory section: by the end of the runs, 67,737 load-test orders existed — thousands more than the clients ever saw confirmed. The server kept completing work its clients had abandoned.

Attribution and the one cheap fix: the first suspect at the knee was the default connection pool (MaxConns 4 for this target's configuration path). Re-running the 2000/s step with MaxConns raised to 16:

```text
rate 2000/s, MaxConns=16:  success 93.12%   p99 2.51 s   throughput achieved 1398/s
```

Success up from 79.59% to 93.12%, p99 down from 3.97 s to 2.51 s — the pool was **a** real constraint — but the system is still past its knee: the remaining saturation is CPU on this shared box (API, database and generator on 1.5 throttled cores). The honest capacity statement for this target in this environment: **sustainable at 800/s with the SLO intact (100% success, p99 27 ms); knee between 800 and 2000/s; first bottleneck the connection pool, relieved but not eliminated by MaxConns 16; residual bottleneck CPU.** Every clause cites a measurement. That is load test report v1.

### Guided lab: the capstone's knee

1. Step-load the capstone order API from its Chapter 16 baseline upward in roughly doubling steps, 2–5 minutes per step, until the latency SLO breaks.
2. At the breaking step, capture before stopping: the dashboard state, a set of traces, and a 30 s CPU profile, plus the relevant resource's saturation signal.
3. Attribute the first saturated resource, using the signature table; if a cheap fix exists inside the capstone (a limit, a pool), apply it and re-run the breaking step once.
4. Write load test report v1 in the evidence pack: method, per-step table, the knee, attribution with evidence, the stated sustainable capacity.


> ***Guided lab.***
>
> 
> The report's capacity sentence is an SLO sentence — rate plus success ratio plus p99 — and its bottleneck names a resource with a captured signal, not a component with a vibe.
> 


### Practice exercises

1. **(core)** Explain the 4000/s median paradox to a colleague in four sentences: why did p50 **improve** as success collapsed, and which two numbers must accompany any percentile you ever quote?
2. **(core)** From the step table, compute the achieved/offered ratio at each step and mark where the system enters the failure envelope. Defend your boundary.
3. **(core)** The database shows thousands of orders clients never saw confirmed. Trace the mechanism and name the two capstone features (one from GO204, one from this course) that together make this safe rather than corrupting.
4. **(stretch)** Repeat the breaking step with the Redis cache disabled (or the equivalent hot-path aid in your capstone) and quantify its true contribution to the knee.

### Common errors and pitfalls

- **Declaring victory at the first 100%-success step.** The knee is found by going past it. A report that never broke anything found nothing.
- **Stopping the test at the interesting moment.** The captures at the knee — dashboard, traces, profile — must be taken while the system is in the state, not after recovery.
- **Quoting the generator's numbers alone.** vegeta reports the client's experience; the database count and the server's RED are the system's. Reports reconcile both.
- **Fixing forward during the measurement.** Change one thing after the step completes and the captures are filed; mid-step fixes void the step.

### Session summary

Saturation is a shape — percentiles detaching, success falling, achieved throughput bending below offered — and capacity is the rate at which the SLO survives, attributed to a named resource. The capstone now has its number and its first bottleneck, each with evidence. Next chapter makes sure next quarter's change cannot quietly take them away.


> ***Key points.***
>
> 
> - Find the knee by stepping past it; capture everything while the system is in the state.
> - Capacity = highest rate with the SLO intact. Beyond the knee is the failure envelope.
> - Percentiles without the success ratio can lie — 57 µs median during a collapse is the proof.
> 


### Recommended videos

- **"How NOT to Measure Latency"** — Gil Tene (Strange Loop), if not yet watched: this chapter's collapse is coordinated omission's natural habitat, and vegeta's open model is the antidote he prescribes. (Course video index.)
