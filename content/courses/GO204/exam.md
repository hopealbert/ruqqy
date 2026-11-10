## Final Exam — GO204

Time allowed: 3 hours (theory 75 minutes, practical 105 minutes). Total 100 marks, weighted theory 40 / practical 60 in the course grade. Pass mark for the course is 70% overall (see the front matter for the full assessment shape). Closed book for theory; the practical is open-repository — your own capstone code and this pack's appendices may be consulted, because the exam tests operation and judgement, not memorisation of syntax.

### Part A — Theory (40 marks)

**A1. The ambiguity (6 marks).** A client calls `ChargeCard` with a 500 ms budget and receives `DeadlineExceeded`. The handler takes 700 ms and does not check its context. (a) Enumerate the possible states of the customer's account. (b) State what the client may and may not conclude. (c) Name the two independent mechanisms — one from Week 1, one from Week 3 — that together make a retry safe, and what each contributes.

**A2. Schema evolution (6 marks).** A schema change set is proposed: (i) add field 9 `warehouse_id`; (ii) rename field 2; (iii) change field 4 from `int32` to `string`; (iv) delete field 7 without reserving; (v) reserve field 5's number and name after removing it. Classify each as safe or breaking, with one line of mechanism per verdict.

**A3. Guarantee drafting (8 marks).** Write the guarantee paragraph (Session 24 template) for this system: a webhook dispatcher that reads events from a JetStream stream, POSTs them to customer endpoints with a 3-attempt retry policy (backoff + jitter, 30 s budget), records deliveries in PostgreSQL, and parks endpoints' persistent 5xx failures after the policy exhausts. Your paragraph must name: delivery guarantee, ordering scope, the duplicate exposure at the customer, the mechanism (if any) that closes it, the poison destination, and the reconciliation equation.

**A4. Kill points (6 marks).** For each of Session 11's three kill points, state the broker's behaviour and the application property that makes the outcome safe. Then explain why "ack first, then process" converts the system to at-most-once regardless of broker storage.

**A5. Broker judgement (7 marks).** Two designs to critique in ~150 words each: (a) A 3-person team puts its task queue (email sending, report generation; ~200 jobs/day; per-job acks and poison handling needed) on a self-hosted Kafka cluster "for scale". (b) An events platform (2M events/day, 14 consumer groups, 90-day replay, per-account ordering) is proposed on a single JetStream server because "NATS is simpler". For each: the fit, the misfit, and your recommendation.

**A6. Availability arithmetic (7 marks).** A checkout path synchronously chains 4 services at 99.9% availability each, then adds a fifth at 99.5%. (a) Compute the path's ceiling availability before and after. (b) The fifth service is inventory; using a mechanism from this course, redesign so its availability leaves the product, and state the new cost the design pays (name the state and the process that closes it).

### Part B — Practical (60 marks)

Run against the lab rig (inventory service with delay hook, JetStream, PostgreSQL, your capstone repository). Each station is observed; outputs are collected as evidence.

**B1. Wire-level test (15 marks).** The rig's inventory service has a defect planted in `ReserveStock`'s replay path. Write (or repair) a bufconn test that exposes it, run it under `-race`, and state the invariant it asserts in one sentence. Marks: test exists and targets the wire (5); fails before / passes after your fix or correctly identifies the defect (5); invariant sentence precise (5).

**B2. Retry policy under fire (15 marks).** The rig's dependency fails under load (the Session 15 overload rig). Configure the provided client: choose the retryable classes, policy parameters and budget so that ≥ 90% of 50 requests succeed with ≤ 4 attempts per request on average. Marks: success rate (6); attempt discipline (5); one-paragraph defence citing the failure regime (4).

**B3. Poison operation (15 marks).** Three messages in the stream are poisoned (one malformed, one semantically invalid, one valid-but-rejected-by-a-buggy-consumer-build). Operate the DLQ: park all three with context, triage each with the correct verdict, fix and replay what should be replayed. Marks: parking with full context (5); verdicts correct per class (5); replay drains with zero duplicate effects, proven from the effects table (5).

**B4. Reconciliation defence (15 marks).** The examiner runs the chaos protocol against your assembled milestone (200 orders, the Session 22 injections, plus one undisclosed fault). Produce the reconciliation from the database and stream state, and defend it orally for five minutes. Marks: buckets exact with unexplained = 0 (8); the undisclosed fault correctly identified and located (4); evidence drawn from tables/stream, not logs (3).

### Marking scheme (summary)

- Part A: A1 — states complete (2), conclusions correct (2), mechanisms paired correctly: budgets bound waiting, idempotency keys make retry safe (2). A2 — 1 mark per correct classification with mechanism, plus 1 for the reserve verdict's reasoning. A3 — 1–2 marks per required element named with a mechanism; claiming exactly-once delivery caps A3 at 3. A4 — 2 per kill point (broker behaviour 1, application property 1) within the 6. A5 — per design: fit (2), misfit (2), recommendation defended (3, shared). A6 — arithmetic (3+2): 0.999⁴ ≈ 99.6%, ×0.995 ≈ 99.1%; redesign (2): accept-and-reconcile with `accepted_pending_stock` + reconciler, or equivalent asynchrony.
- Part B: as itemised per station. Across all stations, the course rule applies: behaviour correct only in the absence of failure earns at most half the station's marks.
- Grade boundaries for this paper follow the course scheme: the exam contributes 30% of the GO204 grade (theory 40% / practical 60% within it); the course passes at 70% overall.
