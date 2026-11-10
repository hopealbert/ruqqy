## Weekly Quizzes

Four quizzes, one per week, ten questions each. Answer from the week's material before checking the key — every answer carries its explanation and the session to revisit. Passing a quiz is 7 of 10; the gradebook weight is the programme's 15% quizzes component.

### Quiz 1 — Logging and metrics (Sessions 1–6)

1. A log line reads `payment failed: card declined` with no level, format or fields. Name two distinct incident questions it cannot answer.
2. Which `slog` call shape does the course standard require in service code, and what does the alternative produce on a malformed pair?
3. An inbound `X-Request-Id` contains an embedded newline. What must the middleware do, and why?
4. Why is a label `customer_id` on a Prometheus metric a production incident waiting to happen, while the same field in a log line is good practice?
5. Your duration histogram's finest bucket near the SLO is 250 ms; the SLO is 300 ms. What can `histogram_quantile(0.99, …)` tell you about compliance?
6. Classify as RED or USE, and name the subject: worker queue depth; checkout error ratio; `pgxpool` acquire wait; host disk utilisation.
7. p50 is flat for a week; p99 doubled on Tuesday. Give the first investigation step and the pillar it uses.
8. Which Go runtime series tells you the process's goroutine population is climbing, and where is it scraped from?
9. A gauge `orders_inflight` reads 10 during a scrape taken mid-burst. What exactly does the number mean — and what does it not mean?
10. Why must errors carry a field named `err` rather than being formatted into the message string?

#### Answer key 1

1. **When/where** (no timestamp discipline or service field: which component, which deploy) and **for whom/in which request** (no correlation fields: which order, which customer). Also acceptable: how often (no aggregation is possible over free text). — Session 1.
2. Typed constructors (`slog.String`, `slog.Int`, …). The variadic untyped pair form renders a dangling key as `!BADKEY` and defeats compile-time checking. — Session 2.
3. Reject it and mint a fresh ID. An unvalidated ID is a log-injection vector (forged lines, broken parsing) and can poison downstream correlation. Length cap + character allow-list. — Session 3.
4. Cardinality: every distinct customer value creates a new time series — memory and storage grow without bound. Logs are per-event records, where high-cardinality fields are the point. — Sessions 1 and 5.
5. Only which side of 250 ms the quantile falls; bucket interpolation cannot resolve 300 ms compliance. Add buckets bracketing the SLO (e.g. 0.25, 0.3, 0.5). — Session 5.
6. Queue depth: USE (saturation, worker). Error ratio: RED (errors, checkout service). Pool acquire wait: USE (saturation, pool). Disk: USE (utilisation, host). — Session 6.
7. Compare the same window's error ratio and a single request's trace/log trail (metrics to localise, then traces/logs to explain) — the pillars in course order: metrics first, then the per-request evidence. — Session 6.
8. `go_goroutines`, from the instrumented process's `/metrics` endpoint (Go collector). — Session 6.
9. Ten order placements were executing at the scrape instant. It says nothing about rate, duration, or whether ten is abnormal for that instant's traffic. — Session 5.
10. Aggregation and alerting key on fields; a formatted message makes every distinct error text a distinct string that tooling cannot group, count or redact reliably. — Session 2.

### Quiz 2 — Tracing, alerting and profile selection (Sessions 7–12)

1. A handler starts its DB span from `context.Background()`. Describe exactly what appears in the trace backend.
2. With `TraceIDRatioBased(0.25)`, roughly how many of 40 requests produce exported traces, and why is the exact count not a bug report?
3. Why must SQL parameter values never appear in span attributes?
4. In the HTTP→queue path, why does the consumer span use a **link** rather than a parent?
5. An SLO is 99.9% over 30 days; by day 12 the service has consumed 280% of the pro-rata budget. State the burn rate and the operational verdict.
6. A proposed alert pages on one instance's CPU > 90% for 1 minute. Rewrite its **intent** as symptom-based alerting, and say where the CPU signal belongs instead.
7. A 900 ms downstream wait is invisible in the CPU profile. Name the two instruments that see it and what each shows.
8. A mutex profile reports 529.91 s of contention during a 60 s load test. Explain why the number can exceed the test's duration.
9. `alloc_space` and `inuse_space` heap tops name different functions. Which hunts a leak, and why?
10. Under load, a service's goroutine count climbs from 4 to 604 and stays. Before calling it a leak, what alternative do you rule out, and with what evidence?

#### Answer key 2

1. A second, separate trace: the span becomes a root with a new trace ID — an orphan, disconnected from the request's trace. — Session 7.
2. ≈10, binomially distributed (σ ≈ 2.7); sampling is a coin per trace ID, so 6 or 14 is ordinary variance. — Session 7.
3. Values are unbounded-cardinality and may be personal data; span names/attributes must be templates. Values also leak into a system with different access controls than the database. — Sessions 7–8.
4. The consumer runs later, in a different process lifecycle; parentage would falsify duration and causality. The link preserves "this message came from that publish" without claiming the publish was still running. — Session 8.
5. Burn rate ≈ 280% ÷ (12/30) ≈ 7×. Verdict: page — the budget exhausts in about four days at this rate, long before the window closes. — Session 10.
6. Page on the user symptom the CPU might cause (error ratio or latency SLO burn); CPU stays on the dashboard as a cause-hunting signal. — Session 10.
7. The trace (the DB span's duration inside the request waterfall) and the block profile (goroutines parked waiting). CPU profiles sample **running** code; waiting is not running. — Sessions 9 and 11.
8. Contention time is summed across every goroutine that waited; hundreds of waiters × seconds each accumulates far beyond wall-clock. — Session 12.
9. `inuse_space` — a leak is memory retained now; `alloc_space` counts everything ever allocated, including long-freed garbage. — Session 11.
10. That the goroutines are legitimately blocked on a slow downstream (a symptom, not a leak): the goroutine profile's stack census — 600 waiters on one channel/driver call vs 600 copies of your own blocked code tell the two stories apart. — Session 12.

### Quiz 3 — Measurement rigour and load (Sessions 13–18)

1. A benchmark's result variable is a local that is never read. What does the compiler do, and what is the fix?
2. benchstat reports `~` with p = 0.971 for your optimisation, and B/op unchanged. State the course ruling and the reason.
3. Why does a closed-model load test (fixed virtual users) hide a 10-second downstream stall that an open model exposes?
4. At 4,000 requests/s offered, success is 39% and p50 **improves** to 57 µs. Explain the paradox in one sentence.
5. From the step-load table, what two numbers must accompany any percentile you quote from a failing step?
6. Little's law: 300 requests/s, each holding a connection 25 ms on average. Minimum pool size to cover the presented concurrency?
7. A client times out at 2 s while the server commits at 2.3 s. What does the database contain, and which two mechanisms make that safe?
8. Your CI benchmark job shows +35% time, ±40% spread, p = 0.30. Keep, reject, or re-run — and what single change most improves the signal?
9. Why does Chapter 18 archive a benchmark **time series** rather than gating every pull request on benchmarks?
10. What is a performance budget line's required citation, and what is a line without one called?

#### Answer key 3

1. It may eliminate the measured work entirely (dead-code elimination) — the benchmark measures an empty loop. Publish the result to a package-level sink (or use `b.Loop()` conventions). — Session 13.
2. Reject (or keep only with non-performance justification). `~` means indistinguishable from noise; an optimisation that cannot be distinguished has not been shown to exist. — Session 14.
3. Closed models self-throttle: when the system stalls, virtual users stall with it, so offered load collapses and queues never form. Open models keep offering load, so the stall appears as latency and failure, as it would from real users. — Session 16.
4. The median is taken over mostly **rejections**, which are fast; the successful minority's true latency is buried in the tail. — Session 17.
5. The success rate and the achieved (not merely offered) rate. — Session 17.
6. 300 × 0.025 = 7.5 — so at least 8 connections before headroom; below that, queueing, not service time, sets p99. — Session 15.
7. A committed order the client believes failed. Idempotency keys (the retry is safe) and the reconciliation the order store provides — GO204's machinery, operated per this course's timeout discipline. — Session 17.
8. Neither keep nor reject on that evidence — the comparison is noise. Re-run with more samples / on the quieter runner; gating on ±40% noise trains everyone to ignore the gate. — Session 18.
9. Sandbox and CI noise swamps small regressions per-run; the trend over archived runs is the detectable signal, reviewed at the chapter-18 cadence. — Session 18.
10. Its evidence source (a report section, a dashboard figure, a measured capacity). Without one: a wish. — Session 18.

### Quiz 4 — Reliability patterns and failure reasoning (Sessions 19–24)

1. Distinguish `/healthz` and `/readyz` in one sentence each, including what a load balancer does with each.
2. Readiness runs `SELECT count(*)` over orders "to be thorough". Give two distinct failure modes this creates.
3. Lay out a 1-second end-to-end budget across an API hop, a gRPC call and a database write, and state the rule each hop's own timeout obeys.
4. A library retries any error 5 times, no backoff, at three layers. Compute the worst-case request amplification against a timing-out downstream.
5. State the breaker's three states and the threshold rule the course requires.
6. During a SIGTERM drain, the worker holds a claimed job whose side effect already fired. Name the two mechanisms that make releasing it safe.
7. The shutdown proof's referee is what, and what identity must hold?
8. Configuration is validated at startup and reports five problems at once, exit 1. Why is "report all" a requirement rather than a nicety?
9. In the defense, an examiner finds a real gap you documented as accepted-with-risk. Per the course's grading rule, how does that score against an undocumented claim that everything is complete?
10. Write the capacity statement for the capstone in the course's required form: rate, conditions, SLO verdict.

#### Answer key 4

1. `/healthz`: the process is alive and not wedged — failure means restart it. `/readyz`: it can take traffic now (dependencies reachable) — failure means remove it from rotation, do not restart. — Session 19.
2. Cost under load (a full scan competing with real queries, worst exactly when the system is stressed) and false negatives/positives (a slow count makes a healthy instance unready during the incidents when capacity is scarcest; a cached count can also bless a broken one). The check should be a bounded `SELECT 1` ping with a short timeout. — Session 19.
3. Example: 100 ms API work, 400 ms gRPC, 300 ms DB, 200 ms headroom. Each hop's timeout must be strictly smaller than the remaining budget its caller holds, so the innermost failure surfaces first with time to act. — Session 20.
4. (1 + 5)³ = 216 requests per user request at the innermost layer — before backoff-free synchronisation makes them arrive in lock-step. — Session 20.
5. Closed, open, half-open. Trip on a failure **ratio** over a minimum request volume — never on a raw count. — Session 21.
6. Visibility timeout (the job becomes claimable again) and idempotency (the repeated side effect is deduplicated) — GO204's pair, operated in this course's shutdown order. — Session 22.
7. The database (job table). `done + pending = accepted`, nothing left `claimed`, nothing `done` twice. — Session 22.
8. Fix-one-per-deploy turns configuration review into a five-incident sequence; reporting all problems in one pass makes a single fix cycle sufficient — an operational property, not cosmetics. — Session 23.
9. Higher. A documented, risk-assessed gap is professional evidence; an unexamined completeness claim is a finding waiting for an incident. — Sessions 23–24.
10. Form: "sustains N completed orders/s with the SLO intact (error ratio and p99 within target), measured [conditions]; at M/s the first failure mode is [named]." Numbers from your own Chapter 17 report. — Session 17.
