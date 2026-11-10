# 01 — Course Outlines
## 6-Month Go Backend Engineering Curriculum

Phase 2 deliverable. One outline per course, written to the specification's Section 6 template — all 12 parts, in order: identification · description and rationale · prerequisites · learning outcomes (each mapped to exit outcomes EO1–EO10) · 24-session outline (title, objectives, theory topics, hands-on lab, deliverable, ~35/65 theory/hands-on split per session) · 4 graded weekly milestones · labs and exercises (core/stretch tagged) · course project · assessment plan (exercises 20% · quizzes 15% · project 35% · final exam 30%, theory 40 / practical 60, 70% pass, six rubric dimensions) · tools and environment · common misconceptions · video plan (topics only — no links; verified videos are sourced in Phase 3 and indexed in `04-Video-Index`).

Individual outlines live in `outlines/`. Baseline throughout: Go 1.25, standard library first, Semester 1 running project = task manager + link-shortener module, Semester 2 capstone = e-commerce order system.

| Code | Course | Sem / Block / Slot | Prerequisites | Outcomes | Sessions | Course project |
|---|---|---|---|---|---|---|
| GO101 | Go Language Fundamentals | S1 · B1 · A | Prior programming experience | 10 | 24 | Task manager CLI + link shortener (Block 1 milestone) |
| GO102 | Backend Engineering Foundations | S1 · B1 · B | None | 10 | 24 | Running-project repo, Git workflow, HTTP field kit |
| GO103 | Idiomatic Go | S1 · B2 · A | GO101 | 8 | 24 | Idiomatic refactor of the task manager (Block 2 milestone) |
| GO104 | Testing, Debugging and Code Quality | S1 · B2 · B | GO101 | 10 | 24 | Full test suite, race detector + lint in CI (Block 2 milestone) |
| GO105 | Concurrency in Go | S1 · B3 · A | GO103 | 9 | 24 | `taskcore` concurrency core for the task manager |
| GO106 | HTTP Services with Go | S1 · B3 · B | GO102, GO103 | 9 | 24 | Task manager REST service — the Week 13 graded demo |
| GO201 | Databases and Data Access | S2 · B4 · A | GO106 | 10 | 24 | Capstone: schema, migrations, transactional orders, Redis cache |
| GO202 | API Design, Authentication and Security | S2 · B4 · B | GO106 | 9 | 24 | Capstone: auth, authorisation, rate limiting, OpenAPI contract |
| GO203 | Software Architecture in Go | S2 · B5 · A | GO104, GO106 | 10 | 24 | Capstone: clean/hexagonal restructure + ADRs |
| GO204 | Distributed Systems and Messaging | S2 · B5 · B | GO105, GO201 | 10 | 24 | Capstone: async order pipeline + gRPC inventory service |
| GO205 | DevOps for Go Backends | S2 · B6 · A | GO102, GO106 | 9 | 24 | Capstone: containers, CI/CD, VPS deployment, secrets |
| GO206 | Observability, Performance and Reliability | S2 · B6 · B | GO104, GO204 | 9 | 24 | Capstone hardened v1.0 + defense pack for Week 26 |

**Totals:** 12 courses · 288 sessions · 576 contact hours · 113 learning outcomes, every one mapped to at least one exit outcome.

## QA record (Phase 2, run 2026-11-09)

- **Template completeness:** all 12 files verified on disk — every Section 6 part present in every outline; sessions numbered 1–24 complete in every course; file sizes 36–55 KB.
- **No invented links:** zero URLs in any outline; video plans are topic lists only, per the specification's verification rule.
- **Assessment consistency:** the fixed weights (20/15/35/30, exam 40/60) and the 70% pass mark appear in all 12 assessment plans.
- **Prerequisite flow:** matches the Master Plan exactly; no forward references — e.g. GO103 teaches no concurrency (GO105), GO106 persists to files only (databases are GO201), GO106 defers auth/OpenAPI to GO202, GO205 keeps Kubernetes at fundamentals, GO204 keeps Kafka conceptual.
- **Parallel-course seams:** each A/B pair in a block is explicitly interlocked — GO103's interfaces/errors land earlier each day for GO104's test-design weeks; GO105's `taskcore` is wrapped by GO106's service; GO201 and GO202 build the same capstone in parallel; GO203 refactors what GO201/GO202 built; GO205 reuses GO104's race/lint gates in CI.
- **Scope decisions held:** Kafka conceptual only, Kubernetes fundamentals only, OAuth2 basics only, stdlib before libraries everywhere (Gin after `net/http`, `golang-jwt` after JWT by hand, load testing with vegeta to honour the Go-only rule).

Next: Phase 3 — one self-contained PDF course pack per course (`GOxxx-<title>.pdf`), built from these outlines.
