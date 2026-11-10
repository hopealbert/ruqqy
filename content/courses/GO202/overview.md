// GO202 front matter: cover, contents, how to use, syllabus.

    Go Backend Engineering Curriculum
    GO202
    API Design, Authentication and Security
    Semester 2 · Block 4 · 24 sessions · 48 contact hours
    Design the API as a product. Defend it as a perimeter.
    
    Toolchain: Go 1.27.3 · Gin · PostgreSQL 17 · Redis 8 \
    Every code listing in this pack was compiled and executed against Go 1.27.3, \
    and every printed output is the real output of that run.
  


## Contents

## How to use this pack

This pack is the complete course. You need nothing else open: no documentation site, no search engine. The only external material is the short list of verified videos at the end of some chapters, and the course stands on its own if every one of them disappears tomorrow.

### The shape of a session

You study two courses a day; this is your second session of the day, running in parallel with GO201 (Databases and Data Access). Each of the 24 chapters in this pack is one session of about two hours, split roughly 35% theory and 65% hands-on work:

1. **Theory** — read it properly. Security mechanisms fail in the gap between "I have seen this used" and "I know why it works"; this course lives in that gap.
2. **Worked examples** — complete, runnable programs. Type them in or copy them from the course repository layout described below, run them, and compare your output with the printed output. The printed output is real: it was captured when this pack was produced, on the pinned toolchain.
3. **Guided lab** — the session's assessed build, step by step, with checkpoints. Do not skip the checkpoints; they are where mistakes surface cheaply.
4. **Practice exercises** — 3–6 per chapter, tagged **core** (everyone, assessed) or **stretch** (ahead-of-pace). Attempt them before reading the solutions in Appendix A.
5. **Common errors and pitfalls** — real messages and real failure modes. Skim these before the lab, not after.

### What you are building

Everything lands on the Semester 2 capstone: the **e-commerce order system**. GO201 (your parallel morning course) builds its data layer — schema, migrations, transactional order placement, Redis catalogue cache. This course builds the boundary around it: the OpenAPI contract, authentication, authorisation, rate limiting and hardening. The course project, **Secure the store** (page "Course project"), is the graded GO202 capstone milestone: JWT/session authentication, authorisation, rate limiting, and the OpenAPI contract, integrated into the running system.

You will meet two demo accounts throughout the pack: `ada@example.com` and `bob@example.com`, both customers, plus staff and admin principals where roles matter. Demo passwords and demo signing keys are labelled as such every time they appear. **Never** carry a demo key into anything real.

### Environment

- Go 1.27.3 (pinned; every `go.mod` in this pack says `go 1.27`).
- PostgreSQL 17 and Redis 8 via the programme Docker Compose file (from GO201). This course uses tables prefixed `go202_` and Redis keys prefixed `go202:` so the two Block 4 courses never collide.
- curl is the primary client. A web browser is needed in Chapter 17 (CORS) and Chapter 16 (provider login trace) only.
- Libraries, introduced only after the standard-library mechanics are understood: `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto` (bcrypt, argon2), `golang.org/x/oauth2`, `golang.org/x/time/rate`, `github.com/go-playground/validator/v10`, `github.com/oapi-codegen/oapi-codegen/v2`, `github.com/redis/go-redis/v9`, `github.com/gin-contrib/cors` (comparison only).

### Assessment at a glance

Session exercises 20% · weekly checkpoint quizzes 15% · course project 35% · final exam 30% (theory 40%, practical 60%). Pass mark 70%. The four quizzes are in this pack after Chapter 24, with answers and explanations; the project specification and the final exam (with marking scheme) follow them. In this course, correctness explicitly includes **security correctness**: an endpoint that works but fails its authorisation tests is incorrect, not merely inelegant.

### A note on the security material

Several chapters ask you to attack systems — your own. Tampered tokens, BOLA attempts, mass-assignment probes and rate-limit floods are run against servers on your own machine, built for this course. That is the only scope in which any of this is legitimate, and it is also the only way the defences stop being theoretical. Keep it that way.

## Course syllabus

**GO202 — API Design, Authentication and Security.** Semester 2, Block 4, session slot B. 48 contact hours. Prerequisite: GO106 — HTTP Services with Go. Parallel course: GO201 — Databases and Data Access.

**Description.** This course treats the API as a product and a perimeter at the same time. The first half is design discipline: resource modelling, status-code and error-format conventions, pagination and filtering that survive real data volumes, versioning strategies, and an OpenAPI contract that becomes the single source of truth for the capstone's API. The second half is security engineering: input validation as a boundary control, password storage, session-based and token-based authentication (with the JWT format built by hand before any library is touched), authorisation through roles and ownership checks, OAuth2 delegation at a foundational level, and the OWASP API Security Top 10 applied line by line to a Go service, finished with rate limiting and abuse resistance.

**Learning outcomes.** On completing this course you can: (1) design RESTful APIs using resource modelling, correct method and status-code semantics, and a consistent machine-readable error format; (2) specify an API in OpenAPI 3.1 and generate and validate server stubs, client types and documentation from the contract; (3) implement pagination, filtering and sorting that remain correct under concurrent writes and large result sets; (4) validate and constrain all client input as a security boundary; (5) store passwords securely with bcrypt and argon2id and evaluate hashing choices against an explicit threat model; (6) implement session-based and JWT-based authentication, including issuance, refresh, rotation and revocation, and select between them; (7) enforce authorisation with role-based and ownership checks; (8) integrate an OAuth2 authorization-code-with-PKCE flow with an external identity provider and justify when authentication should be delegated; (9) harden a Go API with rate limiting, CORS policy, security headers and OWASP API Security Top 10 countermeasures, verified by tests. (Outcomes 1–3 serve exit outcome EO3; 4–9 serve EO5, with 9 also serving EO10.)

**Sessions.** Week 1 — design discipline and the contract: 1 REST design: resources, methods, status codes · 2 Error design: one envelope for every failure · 3 Representations, filtering and query design · 4 Pagination and sorting that survive real data · 5 OpenAPI 3.1: the contract as source of truth · 6 OpenAPI tooling: generation, validation, documentation. Week 2 — input boundaries and authentication: 7 Input validation as a security boundary · 8 Password storage: bcrypt, argon2id, and the threat model · 9 Session authentication · 10 JWTs by hand: format, signing, verification · 11 JWT authentication with golang-jwt: refresh, rotation, revocation · 12 Sessions vs JWT: choosing, and versioning the API. Week 3 — authorisation, delegation, the browser boundary: 13 Authorisation: roles, ownership, and BOLA · 14 Authorisation middleware and policy in Gin · 15 OAuth2 fundamentals (basics) · 16 Delegating login to an identity provider · 17 CORS: what it is, what it is not · 18 Security headers, TLS posture, and secrets handling. Week 4 — hardening and the milestone: 19 OWASP API Security Top 10 (2023), part 1: authorisation and exposure · 20 OWASP API Top 10, part 2: resources, injection, consumption · 21 Rate limiting: algorithms and implementation · 22 Abuse resistance and auth-event auditing · 23 Security testing and verification · 24 Threat-model the capstone; milestone integration and exam briefing.

**Graded milestones.** End of Week 1: design & contract checkpoint. End of Week 2: authentication checkpoint. End of Week 3: authorisation & boundary checkpoint. End of Week 4: hardening & capstone milestone ("Secure the store").
