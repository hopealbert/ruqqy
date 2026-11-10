## Chapter 12 — Profiling II: Goroutines, Blocking and Leaks

### Objectives and time budget

By the end of this session you can:

- Read a goroutine profile as a diagnostic: states, pile-ups, and the arithmetic of growth.
- Enable block and mutex profiling, state their costs, and read a mutex profile's contention totals.
- Prove a goroutine leak and a lock hotspot with profiles — before and after the fix.
- Distinguish GC-pressure symptoms that point at allocation from "a bad GC".

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on. This session ends with Weekly Milestone 2.

### Theory

#### The goroutine profile: a census, not a sample

Unlike the CPU profile, the goroutine profile is exact: every goroutine, with its current stack and state. Read in `debug=1` text form it opens with a total — `goroutine profile: total N` — and groups identical stacks with counts. The diagnostic skill is pattern recognition:

- *Many goroutines, one stack, a state like `chan send` or `select`, count growing with traffic* — something spawns work that never finishes: the leak signature.
- **Many goroutines piled at one lock acquisition** — contention, corroborated by the mutex profile.
- *Many in `IO wait` on one downstream* — a slow dependency holding connections; a symptom, located here, explained in logs.

A single snapshot shows shape; the **leak proof** is arithmetic over time: same load, two snapshots, count up by roughly the number of requests served. That is the shape of this chapter's worked example, and it is the only form of leak claim the course accepts — "the count looked big" is not evidence.

#### Block and mutex profiles: off by default, on purpose

The block profile records where goroutines spent time blocked on channels and synchronisation; the mutex profile records contention — who waited, how long in total, on which lock. Both need switching on: `runtime.SetBlockProfileRate` and `runtime.SetMutexProfileFraction`. The mutex fraction is a sampling knob (1 = record every contention event; higher values sample). Costs are real but modest at sane settings — mutex fraction 1 is common in production services that value the data — and there is a subtler cost: a team that enables them only during incidents has no baseline for comparison. Enable them with the service, from the start, at documented settings (the capstone does, as of this chapter).

#### "The GC is slow" is a symptom report, not a diagnosis

When a service stutters, the collector gets blamed because it is visible in the runtime metrics (Chapter 6). The mechanism runs the other way: GC work is proportional to **allocation rate and live heap**. A service that allocates gigabytes a minute (Chapter 11's report handler) makes the collector run constantly, and its pauses are the messenger. The fix is upstream — allocate less, retain less — which is why this course reaches the collector last, through allocation profiles, in Chapter 14. Tuning `GOGC` before measuring allocation is the canonical speculative change.

### Worked example: two planted defects, two proofs

The example (`ch12-ex1`) serves in two modes. Broken mode plants exactly the outline's pair: every order spawns a "metrics shipper" goroutine that blocks forever sending on a channel nobody receives, and every request serialises on one mutex whose critical section includes a 5 ms sleep. Mutex and block profiling are enabled in both modes. Drive roughly 600 orders at each (vegeta, 100/s for 6 s) and take the census.

The leak, proved arithmetically:

```text
(broken, before load)  goroutine profile: total 4
(broken, after ~600 orders)  goroutine profile: total 604
#  0x682304  main.brokenOrder.func1+0x24  .../main.go:40     <- chan send, one per order
(fixed, after ~600 orders)   goroutine profile: total 5
```

Six hundred orders, six hundred new goroutines, every one parked at the same `chan send` in the spawned closure (`main.go:40`) — growth exactly tracking traffic, which is the leak signature and the whole proof. In fixed mode the shipper is a single worker draining a buffered queue (producers drop rather than block when it is full), and the same load leaves the census at 5.

The contention, proved by its own profile (broken mode):

```text
Showing top 5 nodes out of 7
      flat  flat%   sum%        cum   cum%
   529.91s   100%   100%    529.91s   100%  sync.(*Mutex).Unlock (inline)
         0     0%   100%    529.91s   100%  main.brokenOrder
```

The mutex profile accumulates **waiting time across all goroutines**: 529.91 seconds of aggregate delay charged to the one lock in `brokenOrder`. (Aggregate delay routinely exceeds wall-clock — hundreds of goroutines each waiting adds up; that is the point of the unit.) The fix holds the lock only for the map operation and moves the flush outside it; with an `RWMutex` where reads dominate it would go further, but the measurement discipline is to fix the measured thing — critical-section length — first.

File both halves as profile report #2: defect, profile excerpt, fix, after-profile. "We found a leak" without the before/after counts is a claim; with them, it is a finding.

### Guided lab: the broken-variant hunt

1. Take the provided broken variant of the capstone worker (planted leak and contention of the same species as the example, different code).
2. Establish the baseline census and runtime dashboard state at a fixed load.
3. Hunt: goroutine profile for the growth pattern and its stack; mutex profile for the contention total and its lock.
4. Fix both defects. Re-run the identical load. File profile report #2 with before/after evidence for each.


> ***Guided lab.***
>
> 
> Report #2 shows, per defect: the symptom metric, the profile that proves the mechanism, the fix, and the after-measurement under the same load. Milestone 2 evidence is now complete: journey trace (S8), incident write-up (S9), SLOs and alerts (S10), profile reports #1–2 (S11–12).
> 


### Practice exercises

1. **(core)** A goroutine profile shows 3,000 goroutines in `IO wait` with stacks ending in one database driver call. Leak, contention, or downstream symptom? State what you check next and with which instrument.
2. **(core)** Explain why the mutex profile's 529.91 s can exceed the duration of the load test, and why that makes it **more** useful, not less, for comparing two builds.
3. **(core)** Your service's goroutine count grows by day and resets at deploy. Give two rival explanations the census alone cannot separate, and the extra evidence that separates them.
4. **(stretch)** Enable the block profile on the fixed variant under load and report whether channel blocking is anywhere near the mutex numbers you removed — with the excerpt to prove it.

### Common errors and pitfalls

- **Snapshotting once and declaring a leak.** One big number is a shape, not a trend. Two censuses, same load, count delta tied to requests: that is the proof.
- **Mutex profile with the fraction never set.** An empty mutex profile usually means `SetMutexProfileFraction` was never called — the absence of data masquerading as the absence of contention.
- **Fixing the lock by removing it.** The map still needs synchronisation; the fix is a shorter critical section or a better structure, not a data race (GO104's detector will have words).
- **Treating goroutine count as a vanity metric.** Absolute counts mean little across services; **growth per request** is the number with meaning.

### Session summary

The goroutine census proves leaks by arithmetic; block and mutex profiles price waiting and contention in aggregate seconds; allocation, not the collector, is where GC pressure is born. With both profile reports filed, Week 2 closes: you can trace it, alert on it, and profile it. Week 3 turns evidence into improvement — carefully, with statistics.


> ***Key points.***
>
> 
> - Leak = growth per request, proved by two censuses and one repeated stack.
> - Mutex/block profiles are off until enabled — set the knobs at startup, keep a baseline.
> - Contention is measured in aggregate waited seconds; it can and should exceed wall-clock.
> 


### Recommended videos

See the course video index for this session's verified recordings on Go runtime behaviour and garbage-collection talks. This chapter stands alone without them.
