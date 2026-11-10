## Course Project — Capstone v1.0: Hardened, Evidenced, Defensible

### Brief

GO206's project is not a new build. It is the Semester 2 capstone — the **e-commerce order system** — carried from "working" to **production-grade and provable**: fully instrumented, measured, load-tested, failure-tested, hardened, and packaged with the evidence for every claim, ready for the Week 26 defense. The project is assembled continuously across the course (each week's lab work lands in it) and submitted as capstone **v1.0** at Session 23, with the defense pack completed at Session 24.

The submission has three parts:

1. **The system** — the capstone repository, tagged `v1.0`, running from a clean Docker Compose stack.
2. **The evidence pack** — nineteen artifacts (the Session 24 checker's list), each produced by the session that teaches it: design document, dashboards JSON, alert rules, runbook, profile reports, change logs, benchmark archives, the load test report, the failure and shutdown demonstration records, the SLO document.
3. **The defense pack** — design document, ADR set, demo script with one live failure demonstration, and the self-assessment against the production-readiness checklist.

### Requirements

1. **Observability complete.** Structured JSON logs with end-to-end correlation across API, inventory service and pipeline worker (Sessions 2–4); RED metrics per service plus USE saturation panels and Go runtime series (Sessions 5–6); distributed traces across HTTP, gRPC, database and queue with links at the queue boundary, on a documented sampling policy (Sessions 7–8).
2. **Defined and defended SLOs.** At least the order API's availability SLO, computed from the service's own metrics, with error-budget arithmetic shown and a symptom-based alert set (multi-window burn rate included) whose every alert links a runbook anchor (Session 10).
3. **Performance, evidenced.** A benchmark suite for the hot paths with archived benchstat comparisons; every optimisation in the codebase traceable to a change log entry with before/after numbers — including at least one **rejected** change, kept on record with its numbers (Sessions 13–14, 18).
4. **Capacity, stated.** A load test report from an open-model generator: baseline, step load to the breaking step, the failure envelope characterised, the pool-retest (or equivalent constraint test), and a closing capacity statement in the Session 17 form (Sessions 16–17).
5. **Reliability, demonstrated.** Health and readiness endpoints with dependency checks; timeout budgets documented per hop; a circuit breaker with a designed degradation on at least one dependency; graceful shutdown for every component, proven under load with the database as referee (Sessions 19–22).
6. **Hardened.** Startup configuration validation that fails fast with all problems reported; secrets hygiene verified (redaction in logs, nothing sensitive in span attributes or metric labels); pprof and debug surfaces not publicly exposed; the production-readiness checklist worked line by line (Session 23).
7. **Operable by a stranger.** A runbook of at least five incident entries in the course format, each anchored from an alert and each describing a mitigation actually executed in this environment.

### Acceptance criteria

- From a clean checkout, `docker compose up` brings up the whole stack; the demo script (below) runs against it without manual steps.
- Every quantitative claim in the design document cites an evidence-pack artifact that a marker can open.
- The live demonstrations succeed on the day: a seeded fault found via traces within the Session 9 loop; the breaker opening and recovering under load; SIGTERM under load with the zero-lost-work identity shown from the job table.
- The self-assessment's arithmetic checks out against the checklist; gaps are either fixed or carry accept-with-risk paragraphs.
- The repository's change log contains at least one rejected optimisation with its benchstat output.

### Demo script (the Week 26 shape)

1. Happy path: place an order; show its journey in the trace waterfall — one trace, every component.
2. Numbers: the SLO dashboard, the capacity statement, one profile report.
3. Failure, live: kill the inventory service under traffic; the breaker opens, the degradation serves, the alert fires; restore; recovery via the half-open probe.
4. Shutdown: SIGTERM under load; the referee counts from the job table.

### Rubric

Aligned to the programme's fixed project weight (35% of the course grade) and the outline's rubric dimensions:

- **Correctness (of instrumentation and claims)** — signals measure what they claim; arithmetic (SLO, budget, capacity) verifies.
- **Code quality** — the observability code is itself production-shaped: no untyped log pairs, no value-bearing span names, no unbounded label sets.
- **Tests** — propagation tests, breaker and shutdown behaviour tests, the smoke suite green in CI.
- **Error handling** — failure paths degrade as designed; nothing fails silently; every alert has an operator's next step.
- **Documentation** — design document navigable in twenty minutes; runbook executable by a stranger; ADRs state alternatives and evidence.
- **Design** — decisions justified against alternatives with measurements; limits named before they are found.

Honesty rule, stated once and applied throughout: an accepted, documented gap scores higher than an unexamined claim of completeness. The graduation bar for the capstone at Week 26 is ≥75% against the production-readiness checklist.

### Reference solution outline

There is no single reference implementation — the capstone is the learner's own Semester 2 system. A passing v1.0 characteristically has: the observability package shared by all components (context-carried logger, propagation helpers, span-per-statement DB helper); metrics registered once, in one place, with the bucket set bracketing the SLOs; sampling parent-based at a stated ratio with error traces retained; alerts as code in the repository with runbook anchors resolving; a `docs/evidence/` tree mirroring the nineteen artifacts; a change log in which rejected work is visibly kept; and a demo script that has been rehearsed against the tagged compose stack at least twice. Markers compare submissions against the acceptance criteria and the evidence, not against a golden codebase.
