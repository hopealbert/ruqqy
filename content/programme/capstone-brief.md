# 03 — Capstone Brief
## Semester 2 Capstone: the E-Commerce Order System

**Status of this document.** This brief consolidates the capstone specification from the Master Plan (`00-Master-Plan`, Sections 4 and 6) and Section 8 of each Semester 2 course outline (`outlines/GO201`–`GO206`). Where a course outline states requirements or acceptance criteria in more detail than the Master Plan, the outline's version governs for that milestone; nothing here adds requirements the outlines do not contain.

---

## 1. The system

The Capstone is **one production-grade, multi-component backend — an e-commerce order system** — built incrementally across all of Semester 2 in a single repository. It is not six separate projects: each Semester 2 course's graded course project *is* its mandatory capstone milestone, delivered into the same codebase in the state the previous courses left it.

The choice is deliberate (Master Plan, Section 7): an order system naturally exercises every Semester 2 outcome — money-shaped data, transactions, auth, asynchronous jobs, idempotency, deployment and observability.

**The finished system (capstone v1.0, end of Block 6) comprises:**

- A PostgreSQL data layer — normalised schema, full migration history, transactional order placement, Redis cache-aside — from **GO201**.
- A secured public API — authentication and authorisation, rate limiting, and an OpenAPI 3.1 contract — from **GO202**.
- A clean/hexagonal architecture — domain core, ports and adapters, fitness tests, recorded ADRs — from **GO203**.
- An asynchronous order pipeline — transactional outbox, NATS JetStream, idempotent consumers, dead-letter handling — plus a gRPC inventory service, from **GO204**.
- Production-style delivery — multi-stage container images, one-command Compose stack, GitHub Actions CI/CD, VPS deployment with health-gated releases and rollback — from **GO205**.
- Full observability and hardening — structured logging, Prometheus metrics and dashboards, OpenTelemetry tracing, profiles, a load test, and reliability patterns demonstrated under injected failure — from **GO206**.

**On-ramp (Semester 1).** The Semester 1 running project — a task manager with a link-shortener module, grown CLI → tested library → REST service across Blocks 1–3 and demoed in Week 13 — is the rehearsal for this working method: one codebase, rebuilt and extended block by block. The Capstone itself starts fresh in GO201.

---

## 2. Milestone map

| # | Course | Programme weeks | Milestone | One-line deliverable |
|---|---|---|---|---|
| M1 | GO201 — Databases and Data Access | 14–17 | **Capstone Data Layer** | Schema, migrations, transactional order placement, Redis cache |
| M2 | GO202 — API Design, Authentication and Security | 14–17 | **Secure the store** | JWT/session auth, authorisation, rate limiting, OpenAPI contract |
| M3 | GO203 — Software Architecture in Go | 18–21 | **Restructure the Capstone** | Clean/hexagonal layout; ADRs recorded |
| M4 | GO204 — Distributed Systems and Messaging | 18–21 | **Orders that cannot be lost or doubled** | Async order pipeline (queue + idempotent background jobs), gRPC inventory service |
| M5 | GO205 — DevOps for Go Backends | 22–25 | **Ship the Capstone** | Containers, CI/CD pipeline, VPS deployment, secrets management |
| M6 | GO206 — Observability, Performance and Reliability | 22–25 | **Capstone v1.0** | Structured logging, metrics, tracing, load test, hardening pass |
| — | Defense | Week 26 | **Capstone defense** | Live demo, code walkthrough, design document, ADRs — scored ≥75% against the production-readiness checklist (Section 6) |

Each milestone is demonstrated at its block checkpoint (end of Weeks 17, 21 and 25) and falls due as that course's project at the course's Week 4 checkpoint.

---

## 3. Milestone specifications

### M1 — GO201: Capstone Data Layer for the E-Commerce Order System

**Required functionality** (GO201 outline, Section 8):

1. A normalised PostgreSQL schema for customers, products, orders and order items, with enforceable integrity rules.
2. A complete `golang-migrate` migration history that builds the schema from an empty database, supporting the documented development reset/seed workflow.
3. Deterministic seed data sufficient to test normal, boundary and failure cases.
4. Go data-access code following the course's tool progression: `database/sql` demonstrated, native `pgx` where its PostgreSQL-specific behaviour is justified, `sqlc` for stable generated CRUD and queries.
5. Transactional order placement that validates referenced customers and products, calculates totals from database prices using exact numeric values, inserts the order and all items, decrements stock without allowing negative stock, and commits all changes or rolls back all changes.
6. Concurrency protection demonstrated by simultaneous attempts to purchase the final unit of a product.
7. Index support for the principal catalogue, customer-history, order-status and line-item access paths, justified by query plans.
8. Redis cache-aside for product detail and a bounded catalogue list, with documented keys, payload version, TTLs, and invalidation after committed product changes.
9. Correct fallback to PostgreSQL when Redis is unavailable.
10. Integration tests that run from a clean environment against real PostgreSQL and Redis services.
11. A concise data-design note explaining invariants, transaction boundaries, isolation choices, index choices, cache rules and known limitations.

**Acceptance criteria — the milestone passes only if:**

- A reviewer can build the database from empty using the submitted migrations.
- The principal invariants survive success, failure, rollback and concurrent-access tests.
- No order can be partially persisted after an injected failure.
- Stock cannot become negative.
- Critical queries have been inspected with `EXPLAIN` and avoid unexplained pathological plans at the supplied data volume.
- Cached product data is invalidated only after the corresponding database transaction commits.
- The service remains functionally correct when Redis is stopped.
- Tests, migrations and the data-design note are included and reproducible.

### M2 — GO202: Secure the store

**Requirements** (GO202 outline, Section 8):

- OpenAPI 3.1 contract covering all public endpoints; the service runs generated types with request validation enabled; no undocumented routes.
- Registration and login with argon2id password storage; the learner's chosen primary auth model (per their ADR) fully implemented — sessions with Redis storage **or** JWT access + rotating refresh — with the other model demonstrated to working state during the Week 2 checkpoints.
- Authorisation enforced in the service layer: roles (customer/staff/admin) plus ownership checks on every object access; a role × resource × action test matrix in the suite.
- Rate limiting on authentication and list endpoints, with thresholds justified by a load measurement; `429` responses carry `Retry-After`.
- Baseline hardening: validation on all inputs, security headers, CORS allow-list, secrets from environment, auth audit logging.
- A threat model (one diagram, top-five risks, mitigations) and a security test report.

**Acceptance criteria:** all Week 1–4 milestone checks pass; the exploit-test suite (BOLA, tampering, mass assignment, brute force) fails against the pre-course build and passes against the submitted build; contract and route inventory match exactly.

**Link forward:** GO203 restructures this secured service without changing its contract; GO204 adds gRPC and messaging behind the same authorisation model; the Week 26 defense re-runs this milestone's security checklist.

### M3 — GO203: Restructure the Capstone to clean/hexagonal layout, ADRs recorded

**Requirements** (GO203 outline, Section 8):

1. A domain core for order placement and at least one further area (catalogue/products), modelled with entities, value objects and aggregates, importing only the standard library and the module's own domain packages.
2. Ports declared by their consumers for persistence, cache and inventory/pricing concerns; HTTP (Gin) and PostgreSQL (`pgx`/`sqlc`) adapters that contain translation only.
3. The whole service wired by hand in a composition-root `main.go`; no package-level mutable service state.
4. The layered configuration system of GO203 Sessions 13–14: typed, environment-first, YAML for local development, validated at startup.
5. Error and logging boundaries per Sessions 15–16: domain errors in domain vocabulary, infrastructure detail never reaching API clients, each error logged exactly once.
6. One uniform transaction-ownership pattern, proven by a rollback test.
7. A per-layer test suite: domain unit tests, adapter contract suites (at least one port proven against two implementations), integration tests on the real stack, fitness tests enforcing the dependency rules.
8. An ADR set of at least four records covering layout, dependency injection, transaction ownership and configuration.
9. A before/after evidence pack: import graphs, change scatter, test counts and timings, and the Session 23 over-engineering audit.

**Acceptance criteria (all must hold, verified from a clean checkout):**

- The GO202 OpenAPI contract is unchanged and its contract tests pass; all surviving GO201/GO202 tests pass, or replacements carry a written justification of equivalent coverage.
- The fitness test fails if the domain imports an adapter package (demonstrated by the deliberate-violation experiment log).
- The service boots against Docker Compose PostgreSQL 17 + Redis 8 with migrations applied, and the order-placement flow works end to end.
- At least one port is implemented by two adapters passing the same contract suite.
- The milestone counts as met at the course pass mark (70%).

### M4 — GO204: Orders that cannot be lost or doubled

**Specification** (GO204 outline, Section 8) — extend the capstone as it stands after M1–M3 with:

1. **A gRPC inventory service** — Protobuf schema under version control with `buf` tooling; unary reservation/check RPCs plus one streaming endpoint; a complete documented error model; per-call deadlines budgeted from the API layer; the standard interceptor chain; a health endpoint; a test suite passing under `-race`.
2. **An asynchronous order pipeline** — order placement writes state and events through the transactional outbox; a relay publishes to NATS JetStream; consumers apply order events idempotently (dedup store); fulfilment runs in a worker service with graceful shutdown; dead-letter handling with a working replay tool; retry and redelivery policies configured at exactly one layer each, with the reasoning written down.

**Acceptance criteria (all demonstrated, none asserted):**

- The 200-order chaos workload reconciles exactly: submitted = fulfilled + in-flight + dead-lettered; zero unexplained, zero double-applied effects.
- Killing the relay between commit and publish loses no event.
- Inventory service unavailable: the order flow follows the documented failure policy; stock reconciles after recovery.
- Every mutating operation on both paths is safe to repeat: replays, redeliveries and client retries produce no additional effects.

**Deliverables:** the capstone repo at the milestone tag; reconciliation reports from both chaos runs; the guarantees matrix for the assembled system; the Session 21 ADR.

### M5 — GO205: Ship the Capstone

**Requirements** (GO205 outline, Section 8):

- **Containers:** every component (order API, inventory gRPC service, background worker) ships as a multi-stage, non-root, minimal image built to the course image standard.
- **Local stack:** the full system runs from one Compose command with health-gated startup, migrations and seed data.
- **CI/CD:** GitHub Actions enforces format/vet/lint/test/race gates and publishes versioned images to GHCR on merge; the pipeline is the only source of production artefacts.
- **Deployment:** the system runs on a cloud VPS — services under systemd, Caddy terminating TLS, scripted health-gated releases, and a rehearsed rollback.
- **Secrets:** all credentials delivered as files/environment outside git and images, with a documented rotation procedure actually performed once.
- **Operations evidence:** a runbook (deploy, rollback, backup/restore, secret rotation), a platform ADR, and release records for at least two releases (one of them a rollback).

**Acceptance criteria:** a grader with the repository URL and the runbook can (1) bring the stack up locally with one command, (2) follow the CI history to a published image digest, (3) open the live HTTPS endpoint and place an order, and (4) execute the documented rollback and watch the previous release return — all without asking the author anything.

### M6 — GO206: Capstone v1.0 — instrumented, measured, hardened, ready to defend

**Requirements** (GO206 outline, Section 8):

1. Structured `slog` logging to one documented standard on every service, with correlation IDs propagated across HTTP, gRPC and the queue.
2. Prometheus metrics on every service with a committed RED/USE dashboard, defined SLOs, and symptom-based alerting rules wired to a runbook.
3. OpenTelemetry traces covering the full order journey, including database and asynchronous hops.
4. An evidence pack containing: two profile reports, two optimisation change logs with benchstat before/after (including rejected changes), and a load test report stating sustainable capacity and the first saturation bottleneck.
5. Reliability patterns implemented and demonstrated under injected failure: health/readiness endpoints, a documented end-to-end timeout budget, bounded retries, a circuit breaker with bulkheads, and graceful shutdown proven with zero lost or duplicated orders.
6. A runbook for the five most likely production incidents.
7. The defense pack: design document, ADR set, demo script (with one live failure demonstration), and self-assessment against the production-readiness checklist (Section 6 of this brief).

**Acceptance criteria:** all demonstrations run live from the tagged v1.0 commit in a clean Compose environment; every performance or reliability claim in the documents is backed by an artifact in the evidence pack; the self-assessment identifies remaining gaps honestly — an accepted, documented gap scores higher than an unexamined claim of completeness.

---

## 4. Assessment and rubric

**How milestones are graded.** Each milestone is its course's project, worth **35%** of that course's mark (course weights, fixed programme-wide: session exercises 20% · weekly checkpoint quizzes 15% · course project 35% · final exam 30%). A course passes at **70%**; a milestone counts as met at the course pass mark.

**Rubric dimensions** (Master Plan, Section 4 — applied to all graded work, including every milestone): **correctness · code quality · tests · error handling · documentation · design.** The milestone acceptance criteria above are the pass/fail evidence for those dimensions on the Capstone: a milestone whose acceptance criteria fail has not met the standard, whatever its other merits.

**The Capstone as a whole is graded at the Week 26 defense**, where it must score:

- **≥ 75% against the production-readiness checklist** (Section 6) — the ten exit outcomes, evidenced on the assembled system.

**Graduation rule** (Master Plan, Section 4): **pass all 12 courses (≥70% each) AND score ≥75% on the Capstone.** The defense format is fixed: live demo, code walkthrough, design document, ADRs. GO202's security checklist is re-run during the defense, and every claim made in the defense documents must trace to an artifact in the milestone evidence packs (the GO206 standard).

---

## 5. Production-readiness checklist

Score capstone v1.0 against every item at the Week 26 defense. Each item names the milestone whose acceptance criteria evidence it. The checklist operationalises the ten exit outcomes (EO1–EO10, Master Plan Section 2) for this system.

### Data and transactions (M1 · EO4)
- [ ] Database builds from empty from the submitted migrations; reset/seed workflow documented and reproducible.
- [ ] Order placement is fully transactional: no partially persisted order after an injected failure; stock can never go negative, including under concurrent purchase of the last unit.
- [ ] Principal queries inspected with `EXPLAIN`; no unexplained pathological plans at the supplied data volume.
- [ ] Cache-aside in place with documented keys, TTLs and payload version; invalidation happens only after the database transaction commits; the service stays correct with Redis stopped.

### API and security (M2 · EO3, EO5)
- [ ] OpenAPI 3.1 contract covers every public endpoint; route inventory and contract match exactly; no undocumented routes.
- [ ] Passwords stored with argon2id; the chosen auth model fully implemented; authorisation (roles + ownership) enforced in the service layer with a role × resource × action test matrix.
- [ ] Exploit suite (BOLA, tampering, mass assignment, brute force) passes against the submitted build — and is on record failing against the pre-course build.
- [ ] Rate limiting on auth and list endpoints with load-justified thresholds; `429` carries `Retry-After`; input validation, security headers, CORS allow-list, secrets from environment, auth audit logging all in place.
- [ ] Threat model (diagram, top-five risks, mitigations) and security test report delivered.

### Architecture (M3 · EO1, EO6)
- [ ] Domain core imports only the standard library and its own domain packages — enforced by a fitness test proven to fail on a deliberate violation.
- [ ] Ports declared by consumers; at least one port implemented by two adapters passing the same contract suite; adapters contain translation only.
- [ ] Hand-wired composition root; no package-level mutable service state; one transaction-ownership pattern with a rollback test.
- [ ] The M2 contract and surviving M1/M2 tests still pass (or replacements carry written justification of equivalent coverage).
- [ ] ADR set (≥4: layout, dependency injection, transaction ownership, configuration) and before/after evidence pack delivered.

### Messaging and distribution (M4 · EO2, EO7)
- [ ] Transactional outbox in place; killing the relay between commit and publish loses no event.
- [ ] Consumers idempotent with a dedup store; replays, redeliveries and client retries produce no additional effects on any path.
- [ ] 200-order chaos run reconciles exactly (submitted = fulfilled + in-flight + dead-lettered; zero double-applied).
- [ ] Dead-letter queue with a working replay tool; retry/redelivery policy configured at exactly one layer each, reasoning written down.
- [ ] gRPC inventory service: versioned Protobuf schema, documented error model, per-call deadlines, health endpoint, tests green under `-race`; documented failure policy followed when it is unavailable, with stock reconciled after recovery.
- [ ] Guarantees matrix for the assembled system delivered.

### Delivery and operations (M5 · EO8)
- [ ] Every component ships as a multi-stage, non-root, minimal image; the pipeline is the only source of production artefacts.
- [ ] One Compose command brings the full stack up locally with health-gated startup, migrations and seed data.
- [ ] CI enforces format/vet/lint/test/race gates and publishes versioned images on merge; a published image digest is traceable from CI history.
- [ ] Live deployment on a VPS behind TLS; scripted health-gated releases; a rollback has been rehearsed and evidenced in the release records (≥2 releases, one a rollback).
- [ ] No secrets in git or images; rotation procedure documented and performed once.
- [ ] Runbook covers deploy, rollback, backup/restore and secret rotation; a grader can execute all four acceptance tests unaided.

### Observability, performance and reliability (M6 · EO9)
- [ ] Structured `slog` logging to one documented standard on every service; correlation IDs propagate across HTTP, gRPC and the queue.
- [ ] Prometheus metrics on every service; committed RED/USE dashboard; SLOs defined; symptom-based alerts wired to a runbook.
- [ ] OpenTelemetry traces cover the full order journey, including database and asynchronous hops.
- [ ] Load test report states sustainable capacity and the first saturation bottleneck; two profile reports and two benchstat-backed optimisation logs (including rejected changes) are in the evidence pack.
- [ ] Health/readiness endpoints, documented end-to-end timeout budget, bounded retries, circuit breaker with bulkheads — each demonstrated under injected failure.
- [ ] Graceful shutdown proven with zero lost or duplicated orders.
- [ ] Incident runbook covers the five most likely production incidents.
- [ ] Defense pack complete: design document, ADR set, demo script with one live failure demonstration, and an honest self-assessment against this checklist.

### Graduation gate
- [ ] All 12 courses passed at ≥70%.
- [ ] This checklist scored at the Week 26 defense: **Capstone ≥ 75%** (EO10 — production-grade capstone delivery).
