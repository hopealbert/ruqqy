## Chapter 21 — Circuit Breakers and Bulkheads

### Objectives and time budget

By the end of this session you can:

- Implement a circuit breaker around a downstream dependency and explain its state machine precisely.
- Set thresholds on failure **ratios** over a minimum volume, not on raw counts.
- Apply bulkheads: per-dependency resource partitions that keep one failure from consuming everything.
- Design the degraded response a user gets while the breaker is open — as a product decision, not an error leak.
- Demonstrate the full cycle under load: open, degrade, half-open probe, recover.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### The breaker's state machine

Chapter 20's timeouts bound each call; the breaker bounds the **campaign**. When a dependency is down, continuing to call it costs the per-call timeout every time, occupies workers, and delays the inevitable error. A circuit breaker wraps the call and tracks outcomes:

- **Closed** — calls pass through; outcomes are counted over a rolling window.
- **Open** — when failures reach the threshold, the breaker opens and calls **fail immediately** without touching the dependency, for a configured interval. Failing fast is the feature: users get the degraded path in microseconds, workers stay free, and the dependency gets silence in which to recover.
- **Half-open** — after the interval, a limited number of probe calls are allowed through. Probes succeed → the breaker closes. A probe fails → it opens again for another interval.

Threshold design is where breakers are made or ruined. Trip on a **ratio** (failures ÷ requests over the window) with a **minimum volume** beneath which the breaker cannot trip — 50% of 4 requests is a coin flip; 50% of 200 is an outage. Count what the user would count as failure: timeouts and 5xx yes; a downstream's honest 404 no.

#### Library or hand-rolled

Per the programme's approach rule: understand the machine first (the stretch exercise has you hand-roll it), then use the maintained library — `sony/gobreaker` in this course — whose settings map one-to-one onto the theory: `ReadyToTrip` (the ratio and volume rule), `Timeout` (the open interval), `MaxRequests` (probes allowed half-open), and `OnStateChange`, which is where the breaker becomes observable — log it, count it, alert on it (Chapter 10). A breaker that opens silently is a mystery generator; its transitions belong on the dashboard next to the dependency's RED.

#### Bulkheads: partitions, not just limits

Named for a ship's watertight compartments: partition shared resources per dependency or per class of work, so one failure floods only its own compartment. You have already built the pieces — Chapter 15's pool is a bulkhead for the database. The pattern completes here: a separate connection pool (or semaphore, or worker pool) per downstream, and separate capacity for the order path's critical reads versus its deferrable writes. The sizing conversation is Chapter 15's again: a partition is a concurrency limit chosen per dependency from measurements, reviewed when the dependency's behaviour changes.

#### The degraded response is a product decision

When the breaker is open, **something** is returned. The options are product decisions with engineering shapes: a cached or slightly stale read (state the staleness), a queued write ("order accepted, confirmation delayed" — the capstone's pipeline makes this natural), a reduced feature set, or an honest error with a retry hint. What is not an option is surfacing the breaker's own error text to the user. The demonstration below is graded on the degradation behaving as designed, which means the design was written down before the failure was injected.

### Worked example: the full cycle, logged

`ch21-ex1` wraps the inventory call in `gobreaker` (trip at ≥50% failures over ≥4 requests, 2 s open interval, one half-open probe), with transitions printed as they fire. The downstream is healthy, then dies, then recovers. Verified output, abridged to the story:

```text
--- healthy downstream ---
call                         -> res="stock=1000" err=<nil>
--- downstream dies ---
call while down              -> res="" err=inventory: connection refused
call while down              -> res="" err=inventory: connection refused
>>> breaker inventory: closed -> open
call while down              -> res="" err=circuit breaker is open
--- breaker open: calls fail fast, downstream untouched ---
call while open              -> res="" err=circuit breaker is open
--- downstream recovers; waiting out the open interval ---
>>> breaker inventory: open -> half-open
>>> breaker inventory: half-open -> closed
probe call                   -> res="stock=1000" err=<nil>
call after recovery          -> res="stock=1000" err=<nil>
```

Three things to see. The trip happens after a handful of real failures — the breaker paid full price for those calls, which is the minimum-volume rule doing its job. In the open state, calls complete in ~0 µs with the breaker's own error: the downstream is not touched, and the caller's cost of the outage has fallen from Chapter 20's 400 ms timeout per call to nothing. And recovery is **automatic and probed**: no human closes the breaker; one careful call tests the water, and success restores the path. In the capstone, those `>>>` lines are structured logs plus a `circuit_breaker_state` gauge, and the transition to open is an alertable event in Chapter 10's sense — a symptom that a dependency is down, filed against the runbook.

### Guided lab: breaker and bulkheads on the order path

1. Wrap the capstone API's inventory gRPC client in a breaker with thresholds you justify from the inventory service's traffic volume; wire `OnStateChange` to a structured log, a Prometheus gauge, and the Chapter 10 alert set.
2. Implement the designed degradation for an open breaker on the order path (write the design down first: what the user sees, what state the order is in, what happens on recovery).
3. Set per-dependency bulkheads: separate client limits for inventory versus the pipeline publish path, sized from Chapter 15's work.
4. Demonstrate under load: kill the inventory service mid-traffic; capture the breaker opening, the degradation serving, the half-open recovery after restart. File the transcript — metrics, state transitions, user-visible behaviour — in the evidence pack.


> ***Guided lab.***
>
> 
> The demonstration transcript shows the three transitions with timestamps, the degraded responses users actually received, and zero collateral failure in the paths that do not depend on inventory.
> 


### Practice exercises

1. **(core)** A breaker trips at "3 consecutive failures" on an endpoint serving 2 requests/minute, and at "50% over 20 requests" on one serving 2,000/minute. Analyse both configurations' failure behaviour during a partial outage (30% of calls failing).
2. **(core)** Half-open with `MaxRequests` 1 versus 10: describe the recovery dynamics of each against a dependency that is **flapping** (up for seconds, down again).
3. **(core)** Design the degraded response for: product-page stock display; order placement; payment authorisation. For each, state what is served, its staleness or risk bound, and the words the user sees.
4. **(stretch)** Hand-roll a breaker (no library) behind the same interface as the `gobreaker` version, run the chapter's failure script against both, and compare behaviour line by line. Where do they differ, and which behaviour is right?

### Common errors and pitfalls

- **Counting every non-2xx as failure.** A downstream correctly reporting "not found" or "invalid" is healthy; tripping on its correctness opens the breaker during normal operation.
- **One breaker for the whole service.** Breakers are per-dependency (often per dependency-and-operation): one dead downstream must not sever the healthy ones.
- **Open interval shorter than the dependency's restart time.** The probe arrives during the outage, fails, and the cycle repeats — with a fresh round of full-price failures each time volume leaks through.
- **Breaker without telemetry.** If the state is not on the dashboard, the first symptom of an open breaker is users reporting the degraded mode, and the investigation starts a pillar short.

### Session summary

The breaker converts a downstream outage from a per-call tax into an immediate, designed degradation, and recovers by itself, probed and observable. Bulkheads keep the blast radius at one compartment. The capstone now fails **well** — which is most of what surviving failure means.


> ***Key points.***
>
> 
> - Closed counts, open refuses fast, half-open probes. Ratios over minimum volumes trip it — never raw counts.
> - State transitions are telemetry: log, gauge, alert.
> - The degraded response is designed in advance, in product language.
> 


### Recommended videos

See the course video index for this session's verified recordings on resilience patterns in production. This chapter stands alone without them.
