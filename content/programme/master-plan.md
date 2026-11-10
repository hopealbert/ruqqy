# 00 — Master Plan
## 6-Month Go Backend Engineering Curriculum

**Mission.** Take one learner — experienced in another programming language, new to Go — to a production-ready, intermediate-level Go backend developer in 6 months, through academic rigour and heavy hands-on practice. Go exclusively (plus SQL, shell, YAML, Dockerfile, Protobuf and Makefile where backend work requires them).

**Learner budget (fixed).** 4 hours per day · 2 courses per day, one ~2-hour session each (~35% theory / ~65% hands-on) · 6 study days per week · 26 weeks total.

**Structure.** 2 semesters of 13 weeks (12 teaching weeks + 1 assessment week). Each semester = 3 blocks of 4 weeks. Two courses run in parallel per block: Course A is session 1 of the day, Course B is session 2. Each course = 24 sessions ≈ 48 contact hours. 12 courses, ~576 contact hours total.

---

## 1. Final course list

The recommended baseline map from the specification is adopted unchanged: it already satisfies the 2-courses-per-day pattern, the hour budget, and forward-only prerequisites, so the flexibility rule (5–7 courses per semester) is not exercised.

### Semester 1 — Foundations and Core Backend

| Block | Slot | Code | Title | Prerequisites | Hours |
|---|---|---|---|---|---|
| 1 | A | GO101 | Go Language Fundamentals | Prior programming experience (any language) | 48 |
| 1 | B | GO102 | Backend Engineering Foundations | None | 48 |
| 2 | A | GO103 | Idiomatic Go | GO101 | 48 |
| 2 | B | GO104 | Testing, Debugging and Code Quality | GO101 | 48 |
| 3 | A | GO105 | Concurrency in Go | GO103 | 48 |
| 3 | B | GO106 | HTTP Services with Go | GO102, GO103 | 48 |

GO101: toolchain, modules, types, control flow, functions, slices, maps, structs, pointers, memory-model basics.
GO102: Linux CLI, Git/GitHub, networking (TCP/IP, DNS, TLS), HTTP deep dive, JSON and data formats, how the web works.
GO103: interfaces, composition, embedding, error handling, generics, packages, standard-library tour (`io`, `bufio`, `os`, `time`, `strings`, `encoding/json`).
GO104: `testing`, table tests, mocks/fakes, benchmarks, fuzzing, race detector, delve, golangci-lint, code-review habits.
GO105: goroutines, channels, `select`, `sync`, `context`, worker pools, pipelines, fan-in/fan-out, leaks and races.
GO106: `net/http`, Go 1.22+ ServeMux routing, middleware, JSON APIs, Gin, error handling, file-based persistence.

### Semester 2 — Production Engineering

| Block | Slot | Code | Title | Prerequisites | Hours |
|---|---|---|---|---|---|
| 4 | A | GO201 | Databases and Data Access | GO106 | 48 |
| 4 | B | GO202 | API Design, Authentication and Security | GO106 | 48 |
| 5 | A | GO203 | Software Architecture in Go | GO104, GO106 | 48 |
| 5 | B | GO204 | Distributed Systems and Messaging | GO105, GO201 | 48 |
| 6 | A | GO205 | DevOps for Go Backends | GO102, GO106 | 48 |
| 6 | B | GO206 | Observability, Performance and Reliability | GO104, GO204 | 48 |

GO201: relational modelling, SQL, PostgreSQL, `database/sql`, `pgx`, `sqlc`, migrations, transactions, indexing, Redis caching.
GO202: REST best practice, OpenAPI, pagination, versioning, JWT, sessions, OAuth2 basics, OWASP Top 10, rate limiting, validation.
GO203: project layout, clean/hexagonal architecture, dependency injection, configuration, domain modelling, repository/service patterns.
GO204: gRPC, Protobuf, queues (NATS/RabbitMQ; Kafka conceptual), background jobs, idempotency, retries, monolith vs microservices.
GO205: Docker, Compose, GitHub Actions CI/CD, cloud/VPS deployment, Kubernetes fundamentals, secrets and configuration management.
GO206: `log/slog`, Prometheus, OpenTelemetry, pprof, load testing, graceful shutdown, circuit breakers, capstone hardening.

---

## 2. Exit-outcome coverage matrix

Exit outcomes (EO1–EO10) are the ten "production ready" capabilities in Section 3 of the specification. ● = primary teaching course, ○ = applied/reinforced.

| Outcome | 101 | 102 | 103 | 104 | 105 | 106 | 201 | 202 | 203 | 204 | 205 | 206 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| EO1 Idiomatic, tested, structured Go | ● | | ● | ● | | ○ | | | ○ | | | ○ |
| EO2 Concurrency without races/leaks | | | | ○ | ● | | | | | ○ | | ○ |
| EO3 REST APIs (net/http + Gin) | | ○ | | | | ● | | ● | ○ | | | |
| EO4 PostgreSQL + Redis data access | | | | | | | ● | | ○ | ○ | | |
| EO5 AuthN/AuthZ + OWASP security | | ○ | | | | | | ● | | | ○ | |
| EO6 Clean/hexagonal architecture | | | ○ | | | ○ | | | ● | ○ | | |
| EO7 gRPC, queues, background jobs | | | | | ○ | | | | | ● | | |
| EO8 Docker, CI, deployment, K8s basics | | ○ | | | | | | | | | ● | |
| EO9 Logging, metrics, tracing, profiling | | | | ○ | | | | | | | | ● |
| EO10 Production-grade capstone delivery | | | | | | ○ | ○ | ○ | ○ | ○ | ○ | ● |

Every outcome has at least one primary course; EO10 is delivered through the Semester 2 capstone milestones and defended in Week 26.

---

## 3. Study calendar (26 weeks)

**Daily pattern (Mon–Sat, 6 days/week; day 7 rest):**
- Session 1 (~2h): current block's Course A.
- Session 2 (~2h): current block's Course B.
- Each course therefore meets 6 times per week for 4 weeks = 24 sessions per block.

| Weeks | Block | Session 1 (Course A) | Session 2 (Course B) |
|---|---|---|---|
| 1–4 | 1 | GO101 | GO102 |
| 5–8 | 2 | GO103 | GO104 |
| 9–12 | 3 | GO105 | GO106 |
| 13 | — | **Semester 1 assessment week:** review, exams, running-project demo | |
| 14–17 | 4 | GO201 | GO202 |
| 18–21 | 5 | GO203 | GO204 |
| 22–25 | 6 | GO205 | GO206 |
| 26 | — | **Semester 2 assessment week:** Capstone defense — live demo, code walkthrough, design document, ADRs | |

The full day-by-day calendar (156 study days, session titles per day) is deliverable `02-Study-Calendar`, generated from the approved course outlines in Phase 2.

---

## 4. Assessment and grading

Per course (weights fixed by the specification):

| Component | Weight |
|---|---|
| Session exercises (completion and correctness) | 20% |
| Weekly checkpoint quizzes (4 per course) | 15% |
| Course project | 35% |
| Final exam (theory 40% / practical 60%) | 30% |

- **Pass mark per course: 70%.** Below 70%: remediation path in each course pack ("what to review if you are stuck" map + targeted re-assessment).
- **Rubric dimensions (all graded work):** correctness, code quality, tests, error handling, documentation, design.
- **Semester exams:** Week 13 — Semester 1 running-project demo. Week 26 — Capstone defense.
- **Graduation:** pass all 12 courses **and** score ≥ 75% on the Capstone against the production-readiness checklist (the ten exit outcomes).

---

## 5. Technical baseline (pinned)

- **Go:** 1.27.3 (pinned exactly in every `go.mod`; all pack code was compiled and executed against it). Version-specific features used deliberately: generics, Go 1.22+ ServeMux routing, `log/slog`. *(Supersession note, 2026-11-09: this plan originally recorded Go 1.25, the latest stable line at plan time. Per specification §8 — "latest stable at generation time" — the course packs were generated and verified against Go 1.27.3, and the packs' pin governs. Recorded as fix-list item PD-R1.)*
- **Platform/tooling:** Linux/macOS-style shell (Windows via WSL2, setup guide in GO101). VS Code + Go extension (GoLand noted as alternative).
- **Core stack:** PostgreSQL 17 · Redis 8 · Docker + Compose · Git/GitHub + GitHub Actions · NATS (labs) / RabbitMQ (overview) / Kafka (conceptual only).
- **Libraries (current, maintained):** Gin (primary framework; Echo, Chi, Fiber compared in GO106) · `pgx` · `sqlc` · `golang-migrate` · `testify` · `golangci-lint` · `go-redis` · `golang-jwt` · `protoc`/`buf` + gRPC · Prometheus client · OpenTelemetry SDK.
- **Approach rule:** standard library first for every topic; explain its limits; then the common library/framework and when to choose it.
- **Code rule (all packs):** every listing compiled and executed against the pinned Go version, `gofmt` + `go vet` clean, with real output shown.

---

## 6. Running projects and capstone milestones

**Semester 1 running project** — one CLI tool + REST service (task manager with a link-shortener module) grown block by block; graded demo in Week 13.
- After Block 1: CLI skeleton — modules, types, file I/O, Git workflow (GO101/GO102).
- After Block 2: idiomatic refactor — interfaces, error handling, full test suite with race detector and lint in CI (GO103/GO104).
- After Block 3: REST service with concurrent request handling, middleware, JSON API, file persistence (GO105/GO106).

**Semester 2 Capstone** — one production-grade multi-component backend (e-commerce order system): PostgreSQL, Redis, authentication, message queue, gRPC/internal service calls, Docker, CI/CD, observability. Each Semester 2 course adds a mandatory milestone:
- GO201 → schema, migrations, transactional order placement, Redis cache.
- GO202 → JWT/session auth, authorisation, rate limiting, OpenAPI contract.
- GO203 → restructure to clean/hexagonal layout; ADRs recorded.
- GO204 → async order pipeline (queue + idempotent background jobs), gRPC inventory service.
- GO205 → containers, CI/CD pipeline, VPS deployment, secrets management.
- GO206 → structured logging, metrics, tracing, load test, hardening pass.
- Week 26 → final demo and defense against the production-readiness checklist.

Full specification: deliverable `03-Capstone-Brief`.

---

## 7. Documented assumptions and scope decisions

1. **Course count unchanged (6 + 6).** The baseline map fits the time budget and prerequisite flow; no justification exists for 5 or 7.
2. **Depth over breadth (time-realism rule).** Kafka is conceptual only (labs run on NATS); Kubernetes is fundamentals only; OAuth2 is basics only. Hours saved go to deeper labs in testing, concurrency and data access — the highest-value topics for a first backend role.
3. **Semester 1 project choice:** task manager + link-shortener module — small enough to rebuild three times (CLI → tested library → service), which is the pedagogical point.
4. **Capstone choice:** e-commerce order system — it naturally exercises every Semester 2 outcome (money-shaped data, transactions, auth, async jobs, idempotency).
5. **Self-containment:** each course PDF carries everything for its course; the only external material is 2–4 verified videos per session, indexed in `04-Video-Index`. No link is included unverified.
6. **Start date:** the calendar is relative (Week 1 Day 1 = the learner's chosen start day); the Space tracks progress against actual completion, not fixed dates.

---

## 8. Production pipeline (per the specification)

- **Phase 1 — Master Plan:** this document. ✔
- **Phase 2 — Course outlines:** one per course, to the Section 6 template (24 sessions each, outcomes mapped to EO1–EO10, weekly milestones, assessment plan, video plan).
- **Phase 3 — Course packs:** one sub-agent per course produces a self-contained PDF (`GOxxx-<title>.pdf`, ~150–300 pages): 24 session chapters with theory, worked examples (verified code), guided labs, exercises with solutions, pitfalls, checkpoint quizzes, course project, final exam, appendices, curated verified videos.
- **Phase 4 — QA and consolidation:** the Section 10 checklist run on every pack; deliverables `00`–`04` + README assembled.

The Space is the programme's home: this plan, the course map, the calendar, per-course outlines and packs, and the learner's tracked progress (sessions completed, scores, capstone milestones) all live there.
