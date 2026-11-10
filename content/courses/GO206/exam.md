## Final Exam

The final exam carries 30% of the course grade, split per the programme's fixed rule: **theory 40%** of the exam mark, **practical 60%**. Pass mark for the exam is 70%, in line with the course pass. Duration: theory 60 minutes (closed book), practical 120 minutes (open book, your own environment). Both parts are marked against the scheme below; the examiners' instructions and the broken-service seed are held by the tutor — what follows is the complete paper structure, question bank and rubric, so nothing about the format is a surprise.

### Part A — Theory (40%)

Answer all questions. Each is worth 5 marks; 8 questions, 40 marks.

1. A service logs richly but has no metrics and no traces. During a latency incident, name the two questions it cannot answer at any price, and which pillar answers each. **(Sessions 1, 6)**
2. Explain why `customer_id` is a good log field and a catastrophic metric label. Name the property that decides the difference. **(Sessions 1, 5)**
3. A trace shows a 1,500 ms request whose largest child span is 1,504 ms — impossible on its face. Give the two most likely explanations. **(Sessions 7–9; clock skew and span/context misuse are the expected family.)**
4. State the error budget for a 99.95% SLO over 30 days at 2.4M requests, and the verdict when 1,500 failures are recorded. Show the arithmetic. **(Session 10)**
5. A CPU profile of a struggling service shows the runtime at the top. State the two readings of that evidence and the measurement that discriminates them. **(Session 11)**
6. benchstat prints `~` (p = 0.97) for a change whose author reports "feels faster", with identical B/op. Rule on the change under course discipline, and justify in two sentences. **(Sessions 13–14)**
7. Explain the median-of-rejections paradox and state the reporting rule it implies for every load test result. **(Session 17)**
8. A downstream is down. Compare, in cost to the caller fleet per user request, (a) no timeout, library default; (b) Chapter 20's budget alone; (c) budget plus breaker. **(Sessions 20–21)**

### Part B — Practical (60%)

**The broken service.** You are given an unfamiliar Go service (an order API with one downstream and a queue worker; PostgreSQL and Redis available) with seeded defects drawn from this course's fault catalogue. The service runs; it is not production-grade. In 120 minutes:

1. **Instrument minimally** (25 marks): add structured logging with correlation, RED metrics, and tracing sufficient to investigate — no more. State your sampling choice and why.
2. **Find the faults** (20 marks): using the pillars in course order, identify the seeded bottleneck and the seeded failure behaviour. The expected findings family: a missing index / slow statement visible as one span; a goroutine or contention fault visible in profiles; a timeout/retry defect visible under a sick downstream; a lifecycle defect visible at shutdown. Evidence, not intuition: every finding cites a trace, profile or measurement.
3. **Fix or mitigate** (10 marks): apply the smallest production-shaped remedy for each finding (index, pool or concurrency fix, budget, breaker, shutdown ordering). Re-measure where the remedy is a performance claim.
4. **Report** (5 marks): a one-page incident-style report — symptoms, evidence, root causes, remedies, and the residual risks you did not address and why.

Candidates may consult the course pack, their capstone repository and official documentation. They may not consult another candidate's work.

### Marking scheme

- **Theory**: 5 marks per question — 3 for the mechanism correctly stated, 2 for the operational consequence or the discriminating evidence. Arithmetic questions require shown working; a correct verdict without arithmetic earns at most 2.
- **Practical instrumentation**: full marks require all three pillars present, correlation continuous across the downstream and the queue, cardinality discipline respected (value-bearing labels or span names deduct), and a sampling statement.
- **Practical findings**: marks per fault found **with evidence**; a correct guess without the artifact earns half. A fault "found" that is not in the seed earns nothing and, if acted on destructively, can lose marks under error handling.
- **Remedies**: smallest change that addresses the mechanism; performance remedies require the before/after measurement.
- **Report**: the residual-risk section is compulsory — a report claiming completeness against a seeded exercise fails this criterion on the course's standing rule.

### Rubric (exam-level)

- **Correctness** — mechanisms and arithmetic right; findings real.
- **Code quality** — instrumentation code production-shaped under time pressure.
- **Tests** — where a fix changes behaviour, a test or a scripted demonstration proves it.
- **Error handling** — nothing fixed by silencing; degraded paths deliberate.
- **Documentation** — the report stands alone for a reader who never saw the service.
- **Design** — remedies chosen against alternatives, with the trade-off named in one line each.
