## Chapter 11 — Profiling with pprof I: CPU and Heap

### Objectives and time budget

By the end of this session you can:

- Enable `net/http/pprof` on a separate admin listener and state why it must never ride the public port.
- Capture CPU and heap profiles from a running service under load.
- Read `go tool pprof -top` output — flat versus cumulative — and name a service's top CPU consumer and top allocator from evidence.
- Explain what a sampling profiler can and cannot see.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### Sampling, and what it distorts

Go's CPU profiler works by interruption: roughly every 10 ms of CPU time, the runtime records the stacks of running goroutines. A function that occupies the CPU appears in proportion to its occupancy — statistically, not exhaustively. Three consequences shape honest reading. Work that **waits** (on locks, channels, the network) is nearly invisible in a CPU profile, however much wall-clock it costs — that is what block and mutex profiles (Chapter 12) and traces (Chapter 8) are for. Short profiles over-represent whatever happened to run at capture time; 30 seconds under representative load is the working minimum. And inlined functions vanish as separate entries: their cost lands in their callers and callees, which is why you read **cumulative** percentages and follow the call graph, not just the flat list.

The heap profile is a different instrument: it samples allocations and records, per allocation site, both **in-use** memory (what is still held — retention, leak-shaped) and **allocated** memory (the total ever allocated there, including what the GC has since reclaimed — pressure-shaped). Confusing the two views is the classic beginner misread: the function with the most `alloc_space` is your GC-pressure suspect; the one with growing `inuse_space` under steady load is your retention suspect. They are often different functions, fixed differently.

#### The profile types, at a glance


| **Profile** | **What it shows** |
| --- | --- |
| cpu | Where CPU time goes, sampled |
| heap | Allocation sites: in-use and allocated views |
| goroutine | Every goroutine's current stack — states and pile-ups |
| mutex | Where goroutines waited on locks (must be switched on) |
| block | Where goroutines blocked on channels/sync (must be switched on) |
| threadcreate, allocs | Thread creation stacks; all allocations including freed |


#### The exposure problem

`/debug/pprof` hands anyone who can reach it your source paths, your goroutine stacks and a way to make the process spend CPU profiling itself. It is a debugging interface, not a feature. The standard mitigations, all applied in this course's capstone: serve it on a **separate listener** bound to localhost or an admin network only (the example binds `127.0.0.1:6060` while the API serves elsewhere); never through the public mux or the ingress; in container estates, reach it via port-forwarding for the duration of an investigation, not via a route. Chapter 23's checklist includes "pprof not publicly reachable" as a line item.

### Worked example: profile report #1, in miniature

The target (`ch11-ex1`) is an order API variant with two planted habits: `POST /orders` re-marshals a large order document forty times per call to build an audit string (CPU waste), and `GET /report` builds a 4000-row report by string concatenation (allocation waste). pprof serves on the admin listener. Driving it with vegeta while capturing a 10-second CPU profile and a heap profile gives, verbatim:

Heap, allocated view — as unambiguous as profiles ever get:

```text
Showing nodes accounting for 1.29GB, 99.72% of 1.29GB total
      flat  flat%   sum%        cum   cum%
    1.29GB 99.72% 99.72%     1.29GB 99.76%  main.main.func3
```

`main.main.func3` is the `/report` handler (handlers defined as closures name this way in profiles — another reason named handler functions read better in evidence). One function allocated 99.7% of everything the process allocated during the window: the concatenation loop, whose every `+=` copies the entire accumulated string. The fix is mechanical (`strings.Builder`), and Chapter 14's discipline applies: benchmark it before and after rather than believing the profile alone.

CPU profile under the same load — flatter, and instructive about inlining:

```text
Duration: 10.02s, Total samples = 700ms ( 6.99%)
      flat  flat%   sum%        cum   cum%
     80ms 11.43% 11.43%      100ms 14.29%  encoding/json/internal/jsonwire.AppendQuote
     50ms  7.14% 18.57%      190ms 27.14%  encoding/json/v2.makeStringArshaler.func1
     20ms  2.86% 34.29%      240ms 34.29%  encoding/json/v2.makeSliceArshaler.func2
```

`auditCopy` itself never appears — it is inlined into its caller. Its **callees** tell the story: the JSON marshalling machinery (Go 1.27's `encoding/json` is built on the v2 engine, as these paths show) accounts for the top of the profile, with the string-slice marshaller — the document's 60 lines — at 34% cumulative. Conclusion stated the way profile reports must state it: the CPU consumer is the repeated marshalling in the order path; the allocator is the report builder; each cites its profile and view.


> ***Watch out.***
>
> 
> The sandbox these numbers came from is a shared, throttled machine — 700 ms of samples in a 10-second capture means the process was mostly starved, not busy. Profiles taken on contended machines understate and smear. The **method** transfers; on your own machine the same commands yield fuller samples. Never quote a profile's percentages without its capture conditions.
> 


### Guided lab: profiles of the capstone

1. Add the admin listener with pprof to the capstone's API and inventory service (localhost bind). Confirm it is **not** reachable on the public port.
2. Drive representative order traffic for at least a minute (reuse the load assets taking shape for Chapter 16, at modest rate).
3. Capture a 30-second CPU profile and a heap profile of the API. Produce profile report #1 for the evidence pack: top CPU consumer and top allocator, each with the `pprof -top` excerpt quoted, the capture conditions (duration, load, machine), and one sentence on what you would change first for each.
4. Open the CPU profile in the web UI (`go tool pprof -http=:`) and find the same hot function in the flame graph; note one thing the graph shows that `-top` hides (a caller split is the usual answer).


> ***Guided lab.***
>
> 
> Profile report #1 is filed: two findings, two quoted profile excerpts, capture conditions stated. A report that names a culprit without quoting its profile is returned unmarked.
> 


### Practice exercises

1. **(core)** From the heap profile, produce the `inuse_space` top list and explain why it differs from the `alloc_space` list — and which of the two you would use to hunt a memory **leak**, and why.
2. **(core)** A colleague captures a 2-second CPU profile of an idle service and concludes "the runtime is our bottleneck" from the runtime-heavy top list. Write the correction.
3. **(core)** Explain, with the mechanism, why a handler that spends 900 ms waiting on a database can be invisible in a CPU profile — and name the two instruments that **would** see it.
4. **(stretch)** Capture profiles before and after replacing the concatenation with `strings.Builder`, and quantify the allocator's change from the profiles alone.

### Common errors and pitfalls

- **Profiling without load.** An idle process's profile is a picture of the profiler. Profiles are taken under representative traffic or not at all.
- **Reading flat% only.** Flat ranks leaf work; cumulative ranks responsibility. Optimising a leaf nobody calls is a rounding error with good PR.
- **Fixing from one view.** The allocator and the CPU consumer are different questions with different profiles; a change aimed at the wrong one is Chapter 14's definition of speculative tuning.
- **Leaving pprof on the public listener "temporarily".** Temporary network exposure is the kind that gets scanned. Admin listener, localhost, from day one.

### Session summary

pprof turns "the service feels slow" into named functions with percentages: CPU by sampling, heap by allocation site, in two views that answer different questions. Served safely on an admin listener, captured under load, quoted with its conditions — a profile is the first piece of evidence every later optimisation in this course must cite.


> ***Key points.***
>
> 
> - CPU profile = where time goes (waiting is invisible); heap = where memory is born (alloc) and held (inuse).
> - Read cumulative to assign responsibility; expect inlining to hide the middlemen.
> - Profiles ship with capture conditions or they are anecdotes.
> - pprof lives on a separate localhost admin listener. Always.
> 


### Recommended videos

- **Go Profiling and Observability from Scratch** — Felix Geisendörfer (GopherCon 2021). Watch the segment on what the runtime exposes and how profilers consume it, before or after the lab. (Course video index.)
