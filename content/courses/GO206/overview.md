GO206
    Observability, Performance and Reliability
    Go Backend Engineering Curriculum — Semester 2
    Course pack: 24 sessions, labs, quizzes, project and final exam
    Built and verified against **Go 1.27.3** (`go 1.27` in every module).
  Companion stack: PostgreSQL 17, Redis 8, NATS (via Docker Compose).


## Contents


## How to use this pack

This pack is the complete self-study text for GO206. It assumes the Semester 2 capstone — the e-commerce order system — exists and runs (GO201–GO205 built it). GO206 does not add features; it makes that system **observable, measured, failure-resistant and defensible**, and it assembles the evidence that Week 26's defense will examine.

- Work the chapters in order. Each is one ~2-hour session: objectives and a time budget, theory, a worked example whose output was genuinely captured from the code (kept in `codecheck/` — run it), a guided lab on your capstone, practice exercises, pitfalls, and a summary. Exercises are tagged **core** or **stretch**; solutions are in Appendix A — attempt first, check after.
- The grading weights are the programme's fixed ones: exercises 20%, quizzes 15% (end of each week, in this pack), project 35% (the hardened capstone v1.0 and its evidence pack), final exam 30% (theory 40 / practical 60). Course pass is 70%; Week 26's graduation bar for the capstone is ≥75% against the production-readiness checklist.
- Two rules run through everything. **The evidence rule**: a claim about the system is only as good as its artifact — a trace, a profile, a benchstat table, a referee count. **The honesty rule**: a documented gap outscores an unexamined claim, in the labs, in the project rubric and in the defense.
- Videos: a small number of sessions cite recordings verified for this pack (title, creator, link and duration checked against the video page); they are enrichment — the pack stands alone without them. The full verified list is kept with the course materials.
- Environment honesty: measurements in the worked examples were captured in a sandboxed environment on shared, throttled CPUs. They are labelled sandbox-scale where absolute values appear. The shapes, mechanisms and methods are the content; your numbers on your machine will differ and should.

### Syllabus (condensed)

**Week 1 — Structured logging and metrics.** 1 Observability from first principles: auditing the capstone · 2 Structured logging with `log/slog` · 3 Request-scoped logging and correlation IDs · 4 Correlation across service boundaries · 5 Metrics and Prometheus · 6 RED and USE: dashboards that answer questions. **Milestone 1 (Session 6): the capstone observable in logs and metrics.**

**Week 2 — Tracing, alerting and profiling.** 7 Distributed tracing with OpenTelemetry · 8 Tracing the whole path: gRPC, database, queue · 9 One investigation, three pillars: the seeded-fault hunt · 10 SLIs, SLOs and alerts that page for symptoms · 11 Profiling with pprof I: CPU and heap · 12 Profiling II: goroutines, blocking and leaks. **Milestone 2 (Session 12): the three-pillar investigation, timed.**

**Week 3 — Benchmarks, optimisation and load testing.** 13 Benchmarking rigorously · 14 Optimisation case study I: allocations and GC pressure · 15 Optimisation case study II: contention, pools and I/O · 16 Load testing I: method and baseline · 17 Load testing II: saturation and honest reading · 18 Keeping performance: budgets and regression discipline. **Milestone 3 (Session 18): the load test report and capacity statement.**

**Week 4 — Reliability patterns, hardening and defense preparation.** 19 Health and readiness · 20 Timeouts, deadlines and retries: one budget end to end · 21 Circuit breakers and bulkheads · 22 Graceful shutdown and service lifecycle · 23 The hardening pass: production-readiness sweep · 24 Defense preparation: design document, demo, walkthrough. **Milestone 4 (Session 24): capstone v1.0 tagged, defense pack complete.**

**Learning outcomes.** On completing the course you can: (LO1) implement structured logging with `log/slog`, including redaction, across a multi-service system (EO9); (LO2) propagate correlation IDs and trace context across HTTP, gRPC and queue boundaries (EO9); (LO3) design Prometheus metrics by the RED method and build dashboards and symptom-based alerts from them (EO9); (LO4) implement OpenTelemetry tracing and diagnose faults by correlating traces with logs (EO9); (LO5) analyse CPU, heap and goroutine profiles to locate bottlenecks and leaks with evidence (EO9, EO2); (LO6) evaluate optimisations with benchmarks and benchstat, rejecting speculative tuning (EO9, EO1); (LO7) design and run load tests and state sustainable capacity honestly (EO9, EO10); (LO8) implement timeout budgets, bounded retries, circuit breakers, bulkheads, health/readiness and graceful shutdown — demonstrated under injected failure (EO10, EO2); (LO9) evaluate a service against a production-readiness checklist, harden it, and defend the design in a structured walkthrough (EO10, EO1). Primary exit outcomes EO9 and EO10; supporting EO1, EO2.
