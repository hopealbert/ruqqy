## Course project — "Secure the store"

**Weight: 35% of the course grade.** The project extends the capstone e-commerce order system you share with GO201. One naming point before you start: **the store** in this project means the whole shop application — the running system whose endpoints, contract and abuse surface you are securing — not GO201's **capstone store package**, which is only that system's data layer. GO201 delivered the data layer (schema, migrations, transactions, Redis caching); this project delivers its **security layer**: contract, authentication, authorisation, abuse controls and audit, to production standard. Work in the capstone repository; the milestone is assessed as a running system plus its security review document.

### Requirements

**R1 — Contract first.** The OpenAPI 3.1 document covers every route and validates with a parser (Chapter 5). The route↔contract inventory check runs in CI (Chapter 20). Error responses are RFC 9457 problem details from the Chapter 2 catalogue, with request IDs on every response.

**R2 — Input boundary.** All write endpoints decode through the Chapter 7 boundary (strict decoder, size caps, DTOs with validation). No handler binds into a persistence struct; no handler returns one (Chapter 19).

**R3 — Authentication.** Password login with argon2id (Chapter 8 parameters, calibrated and recorded). Either session-based or JWT-based primary auth (Chapters 9/11 patterns), with the choice justified in an ADR (Chapter 12). If JWT: access ≤15 minutes, refresh rotation with family reuse detection, logout revocation. If sessions: rotation on privilege change, idle + absolute expiry, server-side logout.

**R4 — Authorisation.** Ownership enforced in the service layer for every object-ID route (Chapter 13); role permissions bound in one route table with a generated permission matrix and the unbound-route test in CI (Chapter 14). Owner-scoped misses answer 404.

**R5 — Abuse controls.** Rate limits by cost class (Chapter 21): per-IP on the auth surface, per-account on expensive endpoints, 429 + problem body + `Retry-After`. Progressive login delays (Chapter 22); the lockout/step-up policy written before it is coded.

**R6 — Browser and edge.** CORS configured only if a cross-origin browser client exists, allow-listed exactly (Chapter 17). Security headers per response type, including `no-store` on authenticated responses (Chapter 18). All configuration fail-fast from the environment; zero secrets in the repository (history included).

**R7 — Audit.** Structured audit events for the Chapter 22 schema: authentication outcomes, refresh reuse, authorisation denials, rate-limit refusals, administrative actions. The redaction grep passes against the attack-suite run.

**R8 — Security review.** One document containing: the full OWASP API Top 10 sweep with per-category evidence (Chapters 19–20), the permission matrix, the rate-limit table, the audit schema, and a STRIDE-lite threat model whose rows cite test/transcript evidence (Chapter 24).

### Acceptance criteria

1. The exploit suite — BOLA reads/writes as a second customer, mass-assignment payload, tampered and alg-confused tokens, replayed refresh token (or planted session ID), rate-limit burst — **fails against the pre-course build and passes against the submitted build**, demonstrated live by the assessor running it.
2. Contract and route inventory match exactly; the permission-matrix test and inventory check are green in CI output.
3. `govulncheck` reports zero **called** vulnerabilities on the submitted tree; fuzz targets for token verification and one parser run clean for the agreed duration.
4. A cold boot from a clean environment using only the documented variables starts and serves; startup logs contain no secret values.
5. The security review's claims are spot-checkable: any three rows chosen at random produce their cited evidence within one minute each.

### Rubric (100 points)


| **Criterion** | **Pts** | **What earns full marks** |
| --- | --- | --- |
| Contract & boundary (R1, R2) | 15 | Contract validates; inventory check in CI; strict decoding everywhere; zero entity binding/return |
| Authentication (R3) | 20 | Calibrated hashing; correct lifecycle (rotation/revocation) with transcripts; ADR that argues the alternative honestly |
| Authorisation (R4) | 20 | Service-layer ownership on every object route; generated matrix; unbound-route test; exploit suite's BOLA section green |
| Abuse controls (R5) | 15 | Per-class limits with refusal transcripts; measured backoff; policy written before code |
| Edge & audit (R6, R7) | 15 | Exact CORS (or justified absence); per-type headers; fail-fast boot; queryable, redaction-clean audit trail |
| Review & threat model (R8) | 15 | All ten OWASP categories evidenced; STRIDE rows trace to artefacts; accepted risks written with owners |


Pass mark for the project component: 70/100, consistent with the course grading scheme (project = 35% of the course grade).

### Reference solution outline

The pack's production code is the reference implementation's skeleton: the assembled milestone server in `codecheck/capstone/` (problem envelope, argon2id login against PostgreSQL, pinned-keyfunc JWT auth, service-layer ownership, per-IP limiting, security headers) with its 5/5 exploit suite passing and its live transcripts (login, BOLA 404, rate-limit 429s) in the chapter outputs. Chapters 13, 14, 19, 21 and 22 contain the remaining subsystems in worked-example form; the project is their integration under one route table, plus the review document assembled in Chapter 24's lab. Assessors: the reference is a **floor** for correctness of mechanism, not a ceiling for design — submissions that differ (session-based auth, Redis distributed limits, introspection on refunds) earn full marks when their ADRs and evidence carry the choices.
