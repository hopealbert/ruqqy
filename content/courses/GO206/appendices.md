## Appendices

### Appendix A — Exercise solutions

Solutions are written to be checked against, not copied from: attempt every exercise first. All code below was compiled and run in the course verification environment; outputs quoted are captured outputs. Solution programs live in the pack's `codecheck/solutions/` tree, one module per chapter, and can be run as-is.

#### Session 1

1. **Model answer shape.** Five operator questions, typically: Which requests are failing, for whom, since when, after which change, and is it us or a dependency? Mark honestly — a pre-course service usually answers at most one (a grep-able error string), and the gap list is the course's syllabus in miniature.
2. Symptoms: p99 above 800 ms; checkout error rate 4%; worker 2,000 jobs behind (a user-visible backlog). Causes: PostgreSQL CPU 95% (eventual symptom: rising latency, then errors); pool wait queue non-empty (eventual symptom: latency, then timeouts). Rule: a cause is something you would **fix in another component**; a symptom is what the user feels.
3. Logs: sound — per-event records are built for high-cardinality slicing, and `customer_id` makes support queries answerable. Metrics: dangerous — each distinct customer creates a time series; a growing customer base is an unbounded memory bill, and the monitoring system falls over during the incident it exists to explain. (Session 5 computes the series arithmetic.)
4. Minimum set: a shared correlation ID in every component's logs; per-component duration records; the queue message carrying the ID. Chapter 8's verdict on most sketches: the ID and durations survive; what is usually missing is the queue link and any error-path signal.

#### Session 2 (`solutions/ch02`)

1. Verified in the module: one event through both handlers —
```text
time=2026-11-09T22:28:03.710Z level=INFO msg="order placed" order_id=7 customer=amina
{"time":"2026-11-09T22:28:03.710302317Z","level":"INFO","msg":"order placed","order_id":7,"customer":"amina"}
```
Text for humans at a terminal (local development), JSON for machines (anywhere a pipeline reads it). The programme default is JSON.
2. The `LogValuer` masks all but the first letter and the domain: `"customer":"a***@example.com"` — enough for support to confirm the destination, nothing worth stealing from a log archive.
3. Via a slice (vet refuses the literal call — itself part of the lesson): the handler emits `"!BADKEY":"dangling-key"`. `!BADKEY` is the handler's marker for an attribute it could not pair with a value. The standard forbids untyped pairs because the failure is silent in exactly the records you will need most.
4. Model result: typed constructors win because the compiler builds the `slog.Attr` directly; the variadic form pays for interface boxing and reflection-free but still dynamic pair handling. Your numbers will vary; the sign of the result should not. Rigorous technique is Session 13's.
5. `slog.LevelVar` holds the level in a value the handler reads per record: at INFO the DEBUG record is absent; after `lvl.Set(slog.LevelDebug)` the identical call emits. No restart, no redeploy — the incident-time verbosity switch.

#### Session 3 (`solutions/ch03`)

1. The validator: length 1–64, letters/digits/`-`/`_` only. Verified: `req-upstream-77` and generated IDs pass; `"evil\ninjected"`, `"has space"`, a 65-character value and the empty string all fail — failing values are replaced by a minted ID, never sanitised-and-kept.
2. The status recorder wraps `ResponseWriter`, records the first `WriteHeader` code, and synthesises 200 on a bare `Write`. Verified against both shapes: explicit 201 captured as 201, implicit write captured as 200. (Flusher/Hijacker preservation is the production caveat from the pitfalls section.)
3. The handler asks the repository stand-in for stock; on the low-stock branch it logs `WARN` via `loggerFrom(ctx)` — the call site contains no ID logic because the middleware put the child logger in the context. The point of the exercise is that nothing in the handler mentions correlation at all.
4. **Stretch — model approach.** The wrapper's `Enabled`/`Handle` read the correlation ID from the record's context (`r.Context()`), then call `h.Handler.Handle` with a record cloned and enriched. Comparison on the same traffic: identical output lines; the difference is architectural — call sites use `slog.Default()` with `…Context` methods, and forgetfulness (a non-Context call) silently drops the ID, where the context-carried logger cannot be forgotten. Both are defensible; the wrapper centralises, the carrier makes it explicit.

#### Session 4 (`solutions/ch04`)

1. The worker republishes with `PublishWithID` on a context carrying the **original** ID and adds `slog.Int("attempt", n)` at the log call: one filtered transcript shows attempt 1 and attempt 2 under the same `request_id`, distinguished only by the attribute. Regenerating the ID would split the story exactly where it gets interesting.
2. The test pair (bufconn transport, real metadata): an ID in the client context arrives in the server's context unchanged; with none sent, the server sees none. Policy implemented and asserted: **the server does not mint one** — minting belongs to the edge (Session 3); a mid-chain invention would attach a new story to an old request. The server's logs simply proceed without `request_id` (the `Logger` helper's fallback), and the edge's absence is itself the finding.
3. (a) The publisher's context carries the publisher's lifecycle — cancellation when the request ends, plus deadlines that are meaningless to work that starts later; reusing it couples the worker's survival to a finished request. A fresh context, seeded with the ID and the message's own deadline, is the correct carrier. (b) `context.WithoutCancel` is right for the narrow job it names — detaching cancellation while keeping values (the ID) — e.g. completing an audit write during shutdown; it is wrong as a general consumer pattern because it also discards the platform's stop signals, which Session 22 needs.
4. **Stretch.** The worker, before publishing onward or completing, dials inventory with `InjectGRPC(ctx)` exactly as the API did; the five-line journey (API received → inventory check → API confirmed → worker started → inventory reserve) shares one ID. No new mechanism appears — that is the point of the pattern.

#### Session 5 (`solutions/ch05`)

1. The gauge is incremented on handler entry and decremented in a `defer`. With ten requests parked mid-flight, the scrape reads `orders_inflight 10`; after release, `orders_inflight 0`. A gauge is a census, not a counter — the two scrapes are the whole demonstration.
2. **Model paragraph.** A Summary computes quantiles on the client, per instance, and quantiles of quantiles do not aggregate: the fleet-wide p99 is mathematically unavailable. A Histogram ships raw bucket counts, which **do** aggregate across instances and windows, so the fleet p99 is computable in the query. Exactness per-instance is worth less than correctness per-fleet.
3. With buckets ending at 250 ms, `histogram_quantile` interpolation can only report which side of 250 ms the quantile estimate falls; a 300 ms SLO needs a bucket boundary at (or bracketing) 300 ms. Fix per Session 5: add 0.3 (and keep the ladder geometric above it) and accept the extra series per route.
4. Series = 12 × 4 × 5 × 180 = 43,200 series for one metric — before any other label or metric exists. Verdict: reject `country` (180 values is a log field, or a top-N aggregation made deliberately); the remaining 240-series metric is unremarkable.

#### Session 6

1. Checkout error ratio — RED (errors), checkout service. Pool acquire wait — USE (saturation), the pool. Order API p95 — RED (duration), order API. Worker queue depth — USE (saturation), the worker/queue. Inventory request rate — RED (rate), inventory service. Host disk — USE (utilisation), the host.
2. Step 1 (metrics): split the p99 by route and status to find the affected slice — flat p50 with doubled p99 is a tail phenomenon, so look where the tail lives. Step 2 (traces): pull exemplar/slow traces for that slice and read the waterfall's shape. Step 3 (logs): the correlated records for those traces name the error or the wait. Each step narrows by an order of magnitude.
3. `histogram_quantile(0.50/0.95/0.99, …)` over the duration histogram replaces the average. PR sentence: "The mean hid the tail — a small population of very slow requests averaged away against the fast majority; percentiles show the experience users actually have."
4. **Stretch.** The consumer emits a gauge of messages received-but-not-yet-processed (JetStream consumer info, polled on the metrics interval, or a pending-count maintained at claim/complete). Panel plots depth against worker throughput from Session 5's counters; the pair — backlog and drain rate — yields time-to-drain, the operationally meaningful number.

#### Session 7 (`solutions/ch07`)

1. Verified: the span started from `context.Background()` carries a **different trace ID** from its request — it is a new root, exported as a one-span trace. Fix: always start spans from the request's context (`r.Context()` inbound, the context you were handed everywhere else). The context **is** the trace; there is no other plumbing.
2. Verified census at ratio 0.25 over 200 fresh traces: 51 exported. The count is binomial — expectation 50, σ ≈ 6.1; results in the 38–62 band are unremarkable. For the one-in-a-thousand slow request: each occurrence has a 25% chance of being sampled, so expect to wait ~4 occurrences for one capture — the reason Session 7 keeps errors and tail behaviour on separate levers (and the examiner's favourite follow-up).
3. `db.system=postgresql`, `db.statement=SELECT stock FROM go206_products` (template form). Parameter values are forbidden because they are unbounded (cardinality), potentially personal (data protection), and useless for aggregation — three independent reasons, any one sufficient.
4. **Stretch — model result.** With `ParentBased(TraceIDRatioBased(0.1))` at both services, a trace sampled at the edge arrives downstream with a sampled parent and is kept whole; an unsampled edge stays unsampled everywhere. Without parent-based, the downstream coin re-flips and traces arrive beheaded — the Session 7 argument in operational form.

#### Session 8 (`solutions/ch08`)

1. Without the link, the consumer's trace begins at the message's arrival: the investigator can see **that** processing was slow but cannot answer "which order placement, which user action, produced this message?" — the causal half of the story is gone, and with it any connection between the publish-side SLO and the processing-side behaviour.
2. Model verdict (implemented in the module): one span per statement. Verified output — three statement spans sharing one parent, individually timed:
```text
SELECT stock                 parent=61c5e8… dur=14.604ms
UPDATE stock                 parent=61c5e8… dur=768µs
INSERT order                 parent=61c5e8… dur=1.02ms
place order (transaction)    parent=000000… dur=16.422ms
```
One transaction span would report 16.4 ms and hide which statement owns it. Per-statement costs a span per query — the sampling policy already budgeted for that.
3. Grading is on the find: any span named with an ID or number (e.g. `GET /orders/1042`, `select order 88123`) renamed to its template (`GET /orders/{id}`). Aggregation improvement: Jaeger's service graph and span-name statistics collapse from one series per request to one per operation — the difference between noise and a ranked list.
4. **Stretch — model approach.** Wrap the cache call in a manual span with `db.system=redis` and an attribute `cache.result=hit|miss`; the same trace shows the hit path ending at the cache span and the miss path continuing to the database span. The attribute is low-cardinality by construction (two values) — the Session 7 rule applied to a new pillar member.

#### Session 9

1. **Model report.** "Trace 04b7d250…: POST /orders completed in 4.2 ms end-to-end. The inventory check and the stock query account for the full duration within measurement noise; no span carries error status, no ERROR log shares the trace's request_id, and latency sits inside the route's normal band (Session 5 baseline). No fault found; the alert that referenced this trace is a false positive against the current threshold — see the threshold's review note." Two sentences, each claim evidenced — the shape matters more than the content.
2. Both are true because the ratios have different denominators and different failure definitions: inventory counts every failed **check** (including the API's retries and its own honest 4xx to other callers), the API counts failed **orders** — and the breaker plus cache absorb most inventory failures before they become order failures. Traces resolve it first: one order's waterfall shows which inventory errors are user-visible and which are absorbed.
3. **Model paragraph.** An exemplar requires the metrics pipeline to carry trace IDs on the histogram's exemplars (the client library's exemplar support enabled, the backend storing them, Grafana's exemplar overlay on). Absent any link in that chain, the fallback is the manual join: take the latency window from the panel, query logs by time and route, follow `request_id` — slower, and the reason the exemplar paragraph is a configuration checklist rather than a hope.
4. **Stretch — grading note.** Most first attempts are dominated by step 2 (localising in the dashboard) or step 3 (first trace read). Tooling gaps are missing panels/exemplars; habit gaps are reading logs first. The fix differs, which is why the timing log separates them.

#### Session 10 (`solutions/ch10`)

1. Budget = 2,400,000 × (1 − 0.9995) = 1,200 failures allowed. Recorded 1,500 → consumed 125%, verdict: budget exhausted with the window not yet closed — the SLO is breached; burn-rate alerting should have paged well before the count did.
2. Page on the symptom: the order API's error-ratio burn rate against its SLO (Session 10's rules), with the runbook's first checks including instance CPU. The CPU signal belongs on the dashboard and in the runbook — cause-hunting evidence, not a paging condition: high CPU with happy users is not an incident, and unhappy users with low CPU still are.
3. Low traffic (3/minute): a 5-minute window holds ~15 requests; one failure is 6.7% — `for` must be long (or the alert must use a longer evaluation window) so single events cannot page; think tens of minutes. At 300/minute the same statistical confidence arrives ~100× faster, so a 2–5 minute `for` is both safe and prompt. One number cannot serve both because the **sample size per minute** differs by two orders of magnitude.
4. **Stretch.** The verified rules file (`solutions/ch10/rules.yaml`, parsed clean; thresholds fast 14.4× over 1h, slow 6× over 6h, on a 99.9% target): recording rules compute both ratios once; the alert requires **both** — the fast window catches the fire, the slow window confirms it is not a blip, which is what the second window buys: pages that survive scrutiny at 3 a.m.

#### Session 11 (`solutions/ch11`)

1. `inuse_space` counts bytes currently held by live objects; `alloc_space` counts every byte ever allocated in the window, freed or not. They differ whenever churn and retention diverge — a function can dominate allocation while holding nothing. Leak-hunting uses `inuse_space`: a leak is retention, and only the in-use view shows what the heap is **keeping**.
2. **Model correction.** "A 2-second profile of an idle service samples mostly the runtime's own housekeeping — there is almost no application work to attribute. CPU profiles describe where time went **under the load you applied**; profile the service doing its job (the chapter's vegeta-driven profile), for long enough to gather samples, before naming any bottleneck."
3. A CPU profile samples goroutines that are **running**; a handler parked on a database response is not running — it is invisible by construction. The trace sees it (the DB span's duration inside the waterfall) and the block profile sees it (goroutines waiting, with stacks).
4. **Stretch.** Verified with `testing.AllocsPerRun` on the report builder (100-line report): concatenation 100 allocs/run; `strings.Builder` with `Grow` — 1 alloc/run, byte-identical output (1,390 bytes). From profiles alone the same story appears as the concatenation function's `alloc_space` dominance collapsing in the after profile.

#### Session 12

1. A downstream symptom until proven otherwise: 3,000 goroutines parked in one driver call is the shape of a slow database being waited on, not of work being leaked. Next: the goroutine profile's full stack census (are they **all** in that call?) plus the database's own saturation signals (Session 6 USE panel; Session 15's acquire waits).
2. Mutex wait time is summed across waiters: hundreds of goroutines each waiting seconds accumulate minutes-to-hours of **aggregate** contention in a one-minute test. That is why it compares builds well — it measures the total tax the lock levied, independent of how the wall clock happened to slice it.
3. Rival explanations: (a) a true leak — goroutines created per event and never exiting, spread across your own frames; (b) growing legitimate blockage — goroutines accumulating on a slowing downstream. The census separates them: leak stacks terminate in your code's waits that nothing will release; blockage stacks converge on the dependency's call. (Session 12's broken build was the second shape wearing the first's numbers until the stacks were read.)
4. **Stretch — grading note.** A passing answer shows the block profile excerpt with channel-wait totals orders of magnitude below the removed 529.91 s mutex figure, and states the sampling settings used (both profilers were off by default; `SetBlockProfileRate(1)` in the chapter build). Any answer claiming channel costs "zero" without the excerpt fails its own evidence rule.

#### Session 13 (`solutions/ch13`)

1. Verified pair in the module: `BenchmarkWorkWrong` (result discarded) and `BenchmarkWorkRight` (result to a package-level sink). On this sandbox's short run the wrong form read 581 ns/op against the right form's 706 ns/op — the elimination was partial here (the loop itself still cost time), which is the honest version of the trap: the wrong benchmark is not always absurdly fast; it is **unpredictably** optimistic, and in other shapes the compiler removes the work whole. One paragraph version: a benchmark whose result is unused licenses the compiler to delete the measured code; the sink is not ceremony, it is what makes the number a measurement.
2. "Manual faster than Marshal": established — the medians differ by ~4× while the spreads (±41%, ±69%) do not bridge the gap, and B/op and allocs/op move the same way. "Naive faster than Marshal": not established — 6.70 µs ±51% versus 10.03 µs ±69% overlap generously; the honest statement is "indistinguishable on this evidence; re-measure with more samples if the decision matters."
3. Suspects in order: co-tenancy/CPU throttling on the CI runner (check the spread first — it indicts the environment); CPU frequency/governor differences; Go version and build flags; cache warmth and memory pressure; then, last, the code. A ±50% spread is an environment report before it is a code report.
4. **Stretch.** `BenchmarkClassic` 82.9 ns/op versus `BenchmarkLoop` 72.2 ns/op in the module's short run — inside the noise band of a 100-iteration run; the graded answer reports the harness comparison with `-count=10` and benchstat and accepts "indistinguishable" if that is what the statistics say. The harness change is not assumed free; it is measured like any other.

#### Session 14 (`solutions/ch14`)

1. Run `go build -gcflags '-m'` on both and read the compiler's lines: in `Manual`, the returned slice escapes to the heap (it must — it outlives the call), while the working buffer can stay stack-resident; in `MarshalPooled`, the buffer escapes through the `any`-typed pool `Get`/`Put` interface — the pool's own mechanics impose the escape the chapter's numbers showed. Quote the lines; they differ per build, which is why the exercise is a run, not a recall.
2. Verified in the module — with a deliberately large payload (64 padded lines): direct 8,742 ns/op versus pooled 10,770 ns/op at serial execution. The pool **loses** single-threaded: `Get`/`Put` and the interface escape cost more than one buffer's allocation. The crossover appears under concurrency, where fresh allocation becomes GC pressure shared by all goroutines — rerun with `-cpu=8` and parallel sub-benchmarks to find it on your machine, and report the conditions, not a slogan.
3. Ruling: reject as a **performance** change — halved allocations with `~` on time is Session 14's pooled case exactly. The exception that could keep it: a non-performance justification argued on its own evidence (e.g. measured GC pause reduction at fleet scale, or memory ceiling pressure), recorded in the change log as such — not smuggled in as speed.
4. **Stretch.** Verified shape in the module: append-from-nil 15,050 ns/op versus preallocated 2,504 ns/op for 1,000 elements — growth copies dominate. Rule the numbers support: when the final size is known (or cheaply bounded), preallocate; when it is not, append's amortised growth is the right default and not a defect.

#### Session 15 (`solutions/ch15`)

1. Concurrency presented = 300 × 0.025 = 7.5, so 8 connections is the floor before headroom. At half that (4), every request queues: service time is unchanged but wait time adds a multiple of it to the tail — p99 becomes a queueing statistic, roughly (arrival concurrency ÷ pool) × service time at the tail.
2. p50 measures the **typical request's** total time, which falls as more requests run concurrently instead of serialising on the pool's edge. Throughput here was bounded by the sandbox's shared CPU, not by the pool — different runs crowned different settings because the binding constraint (CPU) is noisy and external. Each metric is honest; they are answers about different constraints.
3. Costs of MaxConns=200: 200 real connections against the database's own limits and memory per connection; 200-way contention when the database is the bottleneck (its CPU spent on coordination); failure blast radius (a stampede the database cannot absorb); masked saturation signals. The measurement that settles it: the sweep, at the workload's real service time — if throughput and p99 do not improve past a modest size, the extra connections are pure cost.
4. **Stretch.** Verified run (20 ms server-side sleep, calibrated single-query p50 23 ms): MaxConns=2 → 52/s, p50 505 ms; 8 → 194/s, p50 120 ms; 32 → 492/s, p50 25 ms. Prediction to grade against: with service time now large and stable, throughput tracks MaxConns ÷ service time and p50 collapses onto the service time once the pool stops binding — the monotonic, predictable picture Chapter 15's fast-query sweep could not show. (Achieved throughput sits below the naive ceiling on this throttled sandbox; the **shape** is the result.)

#### Session 16

1. "50 users with 1 s think time" asks how the system behaves at the load those users generate **when the system is healthy**. The question it cannot answer: what happens at a stated arrival rate when the system degrades? During a 10-second downstream stall, closed-model users stall too — offered load collapses, queues never form, and the test reports a mild latency bump for an event that, at real arrival rates, is an outage.
2. Candidates, each with its discriminator: (a) a genuinely slow minority path — traces of the slowest 1% (Session 9's loop); (b) GC pauses under allocation churn — runtime metrics (`go_gc_duration_seconds`) correlated with the latency spikes; (c) an external dependency's tail — the waterfall's span breakdown. Accept any three well-paired cause/instrument combinations in this family.
3. **Model paragraph shape.** "Generator and system shared one throttled host: absolute latencies include contention the production deployment will not have, and the generator itself may have been the ceiling — treat all absolute figures as sandbox-scale. What survives: the **shape** (which component saturates first), relative comparisons run back-to-back, and the methodology. What is void: any capacity number quoted without the environment sentence attached."
4. **Stretch.** Vegeta targets are per-target files; the merged report's percentiles average two populations with different shapes (fast reads, slower writes at 4:1), so a merged p99 mostly describes whichever population owns the tail. Report per target — the chapter's discipline: percentiles are quoted per operation or not at all.

#### Session 17

1. The median is computed over **completed responses**, and at collapse most completions are fast rejections — the median describes refusals, not service. Percentiles must travel with the success rate and the achieved rate, or they describe a different system than the one that failed.
2. Achieved ÷ offered: 150-step ≈ 1.00; 400 ≈ 1.00; 800 ≈ 1.00; 2,000-step ≈ 1,425/2,000 ≈ 0.71; 4,000-step ≈ 1,114/4,000 ≈ 0.28. The envelope's edge is between 800 and 2,000 — where achieved rate first falls materially below offered **and** success breaks. Defensible boundary statements name both criteria (success collapse and achieved-rate divergence), not one.
3. Mechanism: the client's timeout fires while the server's transaction is still in flight; the server commits; the client records failure and (naively) retries or reports loss. The pair that makes it safe: idempotency keys (the retry deduplicates — GO204) and this course's timeout discipline — budgets set so the client learns the outcome (a read-back or a longer server-side margin) instead of guessing (Session 20).
4. **Stretch — grading note.** A passing answer reruns the same step sequence with the aid disabled and reports the knee's movement in the same table format; "the cache helps" without the moved knee is Session 13's sin in a new costume. Expect the knee to move modestly (the database held this course's system) — honest small numbers outscore dramatic ones.

#### Session 18

1. **Model shape.** "POST /orders p99 ≤ 300 ms at the dashboard's trailing 30 days (Session 17 report, §3: knee at 800/s with p99 27 ms under test conditions; budget set from production SLO, Session 10)." Every line: a number, a window, a cited source.
2. **Model comment.** "+35% with ±40% spread and p = 0.30 is not a regression signal — it is noise with a sign. No action on this run; if the next runs repeat the direction, the trend archive (not this gate) is where we will see it. Please do not tune code against this number." Action: none beyond watching the series; optionally raise sample counts on that job.
3. The smoke test's degradation is a **dashboard and review** event: the run is flagged in the archive, the trend graph gets its third point, and the weekly review picks it up; three consecutive degradations promote it to a ticket with the archived reports attached. It pages nobody because a smoke signal is a trend instrument, not a symptom — Session 10's rule about what may page.
4. **Stretch.** Nightly job: compose up, run the fixed smoke load, store the report with the date in the artifact name (the chapter's Makefile convention). Graph of the month: achieved rate at the knee step and p99 at the sustainable step, per night — drift in either is the early-warning the per-PR gate cannot provide.

#### Session 19

1. The count's cost lands exactly when the system can least afford it (a full aggregation competing with incident traffic); its failure modes are symmetric and both bad — a slow count marks healthy instances unready during a database incident (removing capacity at the worst moment), and a cached or cheap count can bless an instance whose real query path is broken. The check should be a bounded ping (`SELECT 1`, 250 ms in the chapter's build) against the connection path the service actually uses.
2. Without readiness configured, the platform keeps routing to instances whose database is gone: 30 seconds of user-visible errors, then recovery. With readiness, all instances leave rotation: the platform serves its own error (or holds traffic) and **also** shows users an error — but the instances stop accepting work they cannot complete, queues do not fill with doomed requests, and recovery is instant when the database returns. The careful point the exercise wants: when **all** instances are unready, readiness converts application errors into platform errors without changing the user's outcome — its value in total-outage is protecting the **system** (and the recovery), not the user experience of those 30 seconds.
3. Explanations: (a) the worker is wedged — process alive, loop stuck (the health endpoint's "not wedged" clause is exactly this); (b) the worker is fine and there is genuinely no work, but the heartbeat writer itself is starved or the clock/queue read is stale. Separator: the queue-depth metric plus one canary job — inject a job and watch whether it is claimed; a live worker with an empty queue claims it in milliseconds.
4. **Stretch — model design.** Readiness returns 503 from boot until first successful dependency checks pass (migrations done, caches warming within a stated bound), with the body naming the pending step; the load balancer's ramp does the rest. No new endpoint: readiness was always a **state**, and "starting" is the state before ready — the design work is naming the exit conditions, not adding surface.

#### Session 20 (`solutions/ch20`)

1. **Model budget (any coherent split earning the marks).** Caller promise 800 ms; reserve headroom 100 ms; API own work 50 ms; hop budgets: DB read 150 ms, gRPC 300 ms, DB write 200 ms — each hop's internal timeout strictly less than the budget its caller grants it. Parallelise first whichever of the two DB calls is independent of the gRPC result (typically the read) — it removes its full budget from the critical path instead of shaving percentages off all three.
2. Retries per layer multiply: (1 + 5)³ = 216 downstream requests per user request in the worst case — three layers of the same "reliability" library convert an outage into a self-inflicted denial of service, synchronised (no backoff) into lock-step waves.
3. A POST that times out client-side may have committed server-side (Session 17's database held the proof). A retry without an idempotency key is then a second, valid, **duplicate** order — not an error case but a correctness violation that "usually works" only because the timing usually doesn't collide. The key converts the retry into a safe replay of one operation.
4. **Stretch.** Verified (`solutions/ch20`): the token bucket earns one retry per ten first attempts; against a dead downstream, 100 user calls produced exactly 110 downstream invocations (1.1× amplification, against 4.0× unbudgeted), then failed fast on the budget. A blip still retries: isolated failures spend from a bucket that ordinary traffic keeps full.

#### Session 21 (`solutions/ch21`)

1. "3 consecutive failures" at 2 requests/minute: during a 30%-failure partial outage it trips within minutes on ordinary bad luck and stays flapping — the endpoint is down more than the dependency is. "50% over 20" at 2,000/minute: trips in well under a second of true outage and is statistically deaf to noise. Threshold quality is a function of volume; the same rule is reckless at one rate and right at another.
2. `MaxRequests` 1: recovery is one careful probe — slow to re-admit full traffic but nearly flap-proof; a flapping dependency re-opens the breaker on the single failed probe. 10: faster re-admission, but a flap can pass several probes, close the breaker, and dump full traffic onto a dependency that dies again seconds later — oscillation with user-visible failures each cycle.
3. Stock display: serve the last known value labelled with its age ("stock as of 14:02") — bounded staleness, zero risk beyond a disappointed click. Order placement: accept and queue ("order received — confirmation may be delayed"), leveraging the pipeline; the risk bound is that inventory is reconciled on recovery, stated in the design. Payment authorisation: **no** degraded path — fail honestly and immediately with a retry hint; money movement does not degrade, it defers.
4. **Stretch.** The hand-rolled breaker in `solutions/ch21` reproduces the cycle (trip at 4/4, fail-fast while open, probe closes). Differences that matter: it counts since-last-close rather than over a rolling window (a slow drip of failures can trip it hours later); it exposes no state or callbacks (Session 21's telemetry rule fails); its single implicit probe is a special case of `MaxRequests`. The library is the same machine with the guarantees finished.

#### Session 22

1. The platform's kill at 10 s truncates the 25 s budget mid-drain: in-flight requests are severed at 10 s regardless of the code's intentions, and jobs in hand may be left claimed — the worst of both worlds, since the code **believed** it had 25 s and did not hurry. Fix: drain budget inside the kill window with margin (e.g. 7 s against 10 s), and the change must land in three places: the shutdown code's context, the deployment's termination grace setting, and the runbook's statement of the window.
2. Handlers finishing after the provider closes have nowhere to send their spans; the deploy's and the incident's last traces — the ones that show the shutdown itself — are precisely the spans lost. The drain exists partly so those spans exist.
3. Visibility timeout (the claim expires; another worker may take the job) and idempotency (the repeated side effect is deduplicated) — GO204's pair. The queue layer owns the timeout; the job's handler owns idempotency, because only it knows what "the same job twice" means.
4. **Stretch — grading note.** Passing evidence shows the redeploy's order/error counts across the whole window with no gap at either replacement, plus the readiness behaviour that made it possible. A redeploy performed against stopped traffic is Session 22's pitfall wearing a costume.

#### Session 23

1. **Grading shape, not content.** The entry earns marks for the format executed completely: the alert's own summary as the symptom; the named dashboard and first two queries; checks ordered by discrimination (dependency? pool? deploy?); actions reversible-first; an escalation line. Content is the learner's own capstone.
2. **Model accept-with-risk paragraph shape.** "Accepted: no restore test has been run against the backup schedule. Risk: backups may be silently unusable; the business (the author, at Week 26) bears it until the assessment week's scheduled restore drill. Reopen trigger: the drill, or any data-loss incident, whichever first." Risk named, bearer named, trigger named.
3. "Backups exist" becomes: "the nightly backup job's success is itself monitored (alert on absence)"; "a restore into a scratch database completed within the last 30 days, timed"; "the restore drill's record is filed in the evidence pack". At least one line must involve a restore — backups are a claim, restores are evidence.
4. **Stretch — grading note.** Findings to expect: environment variables set only in the author's shell, a dashboard existing only in a local Grafana, a seed step known by heart and written nowhere. Each is a reproducibility gap: the system works, the **handoff** does not.

#### Session 24

1. This answer is the learner's own weakest gap, written to the Session 23 standard. It is graded hardest of the four exercises, on purpose.
2. **Model selection method.** Pull the questions from your two lowest-scoring checklist areas and your rejected optimisation; examiners probe exactly there. Each answer: claim, exhibit, limit — in that order, inside two minutes.
3. The failure movement is: kill, three transitions visible (breaker opens, degradation serving, alert), restore, probe, recovered. Everything else — commentary, extra dashboards — is cut or moved to the numbers movement. Four minutes is generous for five beats rehearsed.
4. **Stretch — grading note.** Sentences to hunt in the recording: claims without numbers ("it's fast"), numbers without sources ("about 800 a second"), and the word "just". The script is fixed; the recording is not re-shot — that asymmetry is the exercise's whole argument for rehearsing.

### Appendix B — Glossary

- **Burn rate** — the speed at which an error budget is being consumed relative to the SLO window: failure ratio ÷ allowed ratio. 1× is exactly on pace; 7× exhausts a 30-day budget in about four days.
- **Cardinality** — the number of distinct values a field can take. Cheap in logs, expensive-to-fatal in metric labels and span names.
- **Circuit breaker** — a wrapper that stops calling a failing dependency for an interval after a failure-ratio threshold trips, then probes for recovery.
- **Closed / open load model** — a load test that fixes the number of virtual users (closed; self-throttling) or the arrival rate (open; load is offered regardless of completions).
- **Correlation ID** — the identifier minted at the edge and carried on every log line, span, gRPC metadata entry and queue message of one request's story.
- **Dead-code elimination** — the compiler removing computation whose result is unused; the benchmark author's nemesis.
- **Error budget** — the failures an SLO permits in its window: (1 − target) × total events.
- **Exemplar** — a trace ID attached to a histogram observation, letting a dashboard point jump to an example trace.
- **Knee** — the offered load at which a system's behaviour changes regime: latency stops being flat, queues begin to grow without bound.
- **Link (span)** — a trace relationship asserting causality without parentage; the correct edge across a queue.
- **RED / USE** — the two dashboard grammars: Rate, Errors, Duration per service; Utilisation, Saturation, Errors per resource.
- **SLI / SLO** — the indicator (measured ratio) and the objective (its target over a window).
- **Sink** — a package-level variable that benchmark results are published to, defeating elimination.
- **Span** — one named, timed operation inside a trace; carries attributes, events and status.
- **Visibility timeout** — the interval a claimed queue job stays invisible to other workers before becoming claimable again.

### Appendix C — Cheat sheet

**The four pillars, one line each.** Logs: what happened, per event, high-cardinality welcome. Metrics: how much/how often, aggregated, low-cardinality only. Traces: where the time went, per request, sampled. Profiles: what the code is doing, sampled, from the running process.

**Formulas.**
- Error budget (events) = (1 − SLO target) × total events in window.
- Burn rate = observed failure ratio ÷ (1 − SLO target).
- Presented concurrency (Little's law) = arrival rate × time in system.
- Pool ceiling (queries/s) ≈ connections ÷ service time per query.
- Retry amplification, L layers of (1 + r) retries = (1 + r)^L.
- Histogram series count = the product of its labels' value counts.

**Percentile discipline.** Quote a percentile with its success rate, its achieved rate and its population (per operation, never merged unlike things) — or do not quote it.

**The evidence rule.** Profile first; change one thing; benchstat the difference; record kept and rejected changes alike.

### Appendix D — Command reference

```sh
# Profiles from a running service (admin listener)
go tool pprof http://localhost:6060/debug/pprof/heap
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
go tool pprof http://localhost:6060/debug/pprof/goroutine
curl -s 'localhost:6060/debug/pprof/goroutine?debug=1' | head

# Benchmarks and comparisons
go test -bench=. -benchmem -count=10 ./... | tee before.txt
benchstat before.txt after.txt

# Escape analysis
go build -gcflags '-m' ./... 2>&1 | grep -E 'escapes|moved'

# Load generation (vegeta)
echo "POST http://127.0.0.1:8080/orders" | \
  vegeta attack -rate=800 -duration=15s | vegeta report

# Prometheus / rules
promtool check rules rules.yaml

# Full-text hunt by correlation ID
grep '"request_id":"req-…' app.log
```

### Appendix E — Troubleshooting guide

- **My spans do not appear.** Check, in order: is the exporter configured and the provider installed before the first span; is the sampler dropping them (ratio? parent-based with an unsampled parent?); is `Shutdown` flushing on exit; is the tracer the one you think it is after replacing the provider (re-obtain it).
- **My trace is two traces.** A span was started from `context.Background()` or from a context that crossed a goroutine boundary without its values. Find the span whose ID differs; the bug is at its `Start` call.
- **Prometheus has no data / too much data.** No data: scrape target, endpoint path, registration (a metric never registered is never exported). Too much: count series per metric (`count by (__name__)`); a label is unbounded — find it before it finds the disk.
- *benchstat says `~` for everything.* Raise `-count`, quiet the machine, check the ± spread first — a noise problem, not a statistics problem.
- **The load generator is the bottleneck.** Generator CPU at 100%, achieved rate flat while the system idles: move the generator, lower per-request cost, or say so in the report. Never publish the number as the system's.
- **The breaker never opens.** Count what it counts: are 4xx responses (correctly) excluded but the downstream fails with 200-and-error-body? Is the traffic volume under the minimum? Read the ratio's inputs before touching thresholds.
- **Shutdown hangs.** A handler outlives the drain budget (look for the request without an end in the logs), the worker's job in hand runs long, or cleanup used the cancelled context and is retrying against it. The sequence's log lines localise the stuck step.

### Appendix F — What to review if you are stuck

Route by the learning outcome that is not landing (remediation per the course's assessment plan), then re-attempt the session's lab before re-reading the theory.

- **LO1 — structured logging with slog (Sessions 1–2).** Stuck on handlers, groups or redaction → re-run the Session 2 lab, then Session 3's middleware. Misconception to re-check: "formatting is logging".
- **LO2 — correlation and propagation (Sessions 3–4, 8).** If IDs break at a boundary, redo the Session 4 worked example and diff your transcript; if traces split, Appendix E's "two traces" entry is the checklist.
- **LO3 — metrics, dashboards, alerts (Sessions 5–6, 10).** Cardinality or bucket problems → Session 5's exercises 3–4. Alert-design problems → Session 10's answer key, quiz 2.
- **LO4 — tracing and diagnosis (Sessions 7–9).** If the fault loop is slow, Session 9 exercise 4's timing log tells you which step to drill; tooling gaps go to Sessions 7–8, habit gaps to Session 9.
- **LO5 — profiling (Sessions 11–12).** Choosing the wrong profile → Session 11 exercise 3 and quiz 2, questions 7–10. Reading a census → Session 12 exercise 1.
- **LO6 — benchmarks and optimisation (Sessions 13–14).** If benchstat keeps saying `~`, Session 13 exercise 3's suspect list, worked in order.
- **LO7 — load and capacity (Sessions 15–17).** Pool confusion → Session 15's slowed-query stretch, whose picture is the clean one. Percentile confusion → Session 17 exercise 1.
- **LO8 — reliability patterns (Sessions 19–22).** Budget arithmetic → Session 20 exercise 1. Shutdown proofs → Session 22's referee identity: if it does not hold, the sequence's order is wrong somewhere; the log lines say where.
- **LO9 — hardening and defense (Sessions 23–24).** If the checklist feels like theatre, Session 23 exercise 3 is the recalibration; if the defense feels like a tour, Session 24's demo discipline section, then the rehearsal exercise.
- **Cross-cutting.** Any session's exercises can be re-attempted against the `codecheck/` trees: every worked example runs, and the `solutions/` modules show one verified way through each chapter's hardest exercise.
