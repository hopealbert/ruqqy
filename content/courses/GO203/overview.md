GO BACKEND ENGINEERING CURRICULUM
    GO203
    Software Architecture in Go
    Semester 2 — Production Engineering · Block 5 (Programme Weeks 18–21)
    24 sessions · 48 contact hours · 4 weeks
    Toolchain: Go 1.27.3 · PostgreSQL 17 · Redis 8 · Gin · pgx · log/slog
    One new dependency in the whole course: gopkg.in/yaml.v3
    Course pack — self-contained. Every program in this pack was compiled and run against Go 1.27.3 before inclusion; every output block is real captured output.


## Contents


## How to use this pack

This pack is the complete GO203 course: 24 sessions of roughly two hours each, run at two sessions per study day alongside GO204. Each chapter is one session and follows the same rhythm — theory with the **why** first, worked examples you can run, a guided lab on your own codebase, practice exercises (solutions in Appendix A), the pitfalls that actually bite, and a short list of verified videos for reinforcement.

### What you are working on

There is no toy project in this course. The working material is your own capstone — the **e-commerce order system** as GO201 and GO202 left it: PostgreSQL schema, migrations, transactional order placement and a Redis cache from GO201; JWT/session auth, rate limiting and an OpenAPI contract from GO202. Every chapter restructures that real service a little further, keeping its public API contract and its test suites green at every step. Early practice also uses the Semester 1 **task manager with a link-shortener module**, which is small enough to restructure safely before touching the capstone.

Because every learner's capstone differs in detail, this pack works with a reference "before" and "after" version of the order service. The before version is a compact, faithful representative of the GO201/GO202 end state: one package, a package-level database pool, business rules inside Gin handlers, inline SQL via pgx, prices in `float64`, and a static bearer-token check standing in for the GO202 auth. The after version is the same service restructured by this course, chapter by chapter. Both were built and run for real during the production of this pack; the outputs printed in the chapters are theirs. Your capstone will not match them line for line — it is not meant to. Match the **decisions**, then check your own code against the same evidence: import graphs, test runs, boot logs.

### What you need

- Go 1.27.3, with `go 1.27` in every `go.mod`. (This supersedes the plan-time 1.25 pin recorded in the Master Plan: the programme rule is "latest stable at generation time".)
- Docker and Docker Compose running the capstone stack: PostgreSQL 17 and Redis 8.
- The capstone repository, with its GO201/GO202 test suites passing, and its git history intact — the history is course evidence (Chapter 1 reads it).
- golangci-lint as configured in GO104. One new module dependency arrives in Chapter 14: `gopkg.in/yaml.v3`, introduced only after Chapter 13 builds configuration loading with the standard library alone.

### The course stance — read this first

Judgement, not dogma. Every pattern in this course is taught with its cost, its break-even conditions, and an explicit statement of when **not** to use it. Chapter 2 argues that a flat layout is sometimes the correct answer; Chapter 9 prices a premature port; Chapter 23 is an audit of over-engineering, applied to this course's own restructure. A learner who finishes able to defend a flat structure for a small service has passed this course's real test just as much as one who builds the hexagonal capstone well.

### Assessment in this course

Fixed programme weights, pass mark 70%: session exercises 20%, four weekly checkpoint quizzes 15% (at the end of Sessions 6, 12, 18 and 23 — the quizzes are in this pack), the course project 35% (the capstone restructure itself, specified in the Project chapter), and the final exam 30% (theory and practical papers in this pack, with marking schemes). Graduation additionally requires at least 75% on the capstone at the Week 26 defence, where your architecture decision records are examined directly.


## Course syllabus (condensed)

### Identity and outcomes

GO203 runs in Block 5 (Weeks 18–21), slot A, in parallel with GO204. Prerequisites: GO104 and GO106, with the GO201 + GO202 capstone milestones complete in practice. Primary exit outcome: **EO6** — structure services using clean/hexagonal architecture principles appropriate to Go. Supporting: EO10 (the course project is the GO203 capstone milestone), with EO1, EO3 and EO4 applied.

On completing this course you can:

+ Analyse an existing Go service's package structure and import graph, and evaluate its coupling hotspots against concrete change scenarios. **(EO6)**
+ Design a Go project layout — `cmd/`, `internal/`, and `pkg/` only where justified — and defend each placement decision in writing. **(EO6, EO1)**
+ Model a business domain in Go using entities, value objects and right-sized aggregates that enforce their own invariants, free of database, transport and framework types. **(EO6)**
+ Implement ports-and-adapters architecture in idiomatic Go: small consumer-defined interfaces as ports, HTTP handlers and PostgreSQL repositories as translation-only adapters. **(EO6)**
+ Wire a complete service by hand using constructor injection and a composition root in `main`, and evaluate when a DI framework is and is not warranted. **(EO6)**
+ Implement layered configuration (environment, file, defaults) with aggregated startup validation, and assign configuration ownership correctly per component. **(EO6)**
+ Design error and logging boundaries that translate infrastructure errors into domain vocabulary at adapter edges, without leaking storage or transport detail into API responses. **(EO6, EO3)**
+ Construct a per-layer testing strategy — domain unit tests, adapter contract tests, integration tests — and enforce the dependency rules automatically in the repository. **(EO6, EO1)**
+ Restructure a working layered service (the capstone) into clean/hexagonal layout incrementally, keeping its API contract and test suites green throughout, and record the decisions as ADRs. **(EO10, EO6)**
+ Evaluate architectural alternatives against a service's size, lifespan and rate of change, and justify — with evidence — when hexagonal architecture is over-engineering and a flatter structure is correct. **(EO6)**

The same mapping, collected by exit outcome (from the course outline and the Master Plan coverage matrix):


| **Exit outcome** | **Learning outcomes** |
| --- | --- |
| EO6 — clean/hexagonal architecture (primary) | LO1, LO2, LO3, LO4, LO5, LO6, LO7, LO8, LO9, LO10 |
| EO1 | LO2, LO8 |
| EO3 | LO7 |
| EO10 — the capstone milestone (supporting) | LO9 |
| EO4 | Applied across the capstone restructure, rather than owned by a single outcome (Master Plan coverage matrix) |


### The 24 sessions

Each session is roughly two hours (≈35% theory, 65% hands-on) and ends with a deliverable — an artefact, not an impression. The chapter of the same number teaches the session.


| **Session** | **Title** | **You will produce** |
| --- | --- | --- |
| 1 | Why architecture is the management of change | A capstone audit backed by tool output: import graph, change scatter, coupling hotspots |
| 2 | Project layout with judgement: `cmd/`, `internal/`, `pkg/` | The task manager restructured into `cmd/` + `internal/`; the forbidden-import compiler refusal captured; a ten-row placement decision table |
| 3 | Package design: cohesion, naming, and import cycles | The tangled snapshot's import cycle repaired, with the split/merge rationale written down |
| 4 | Dependency direction and boundaries | A boundary-violation census of the capstone, every item naming the session that will fix it |
| 5 | The layered starting shape — and where it leaks | A full trace of one request, listing where every business rule currently lives |
| 6 | Clean and hexagonal architecture, translated to Go | The target architecture on paper first: package map plus an allowed-imports table checked against the Session 4 backlog |
| 7 | Domain modelling I: entities and value objects | `Money`, `SKU` and `Quantity` value objects with invariant tests, including the float-trap proof |
| 8 | Domain modelling II: aggregates at Go scale | The `Order` aggregate enforcing its lifecycle, with table-driven tests for every illegal transition |
| 9 | Ports: interfaces where they belong | Consumer-declared ports for order placement, each one priced against the premature-port test |
| 10 | Adapters I: HTTP in, PostgreSQL out | Translation-only HTTP and PostgreSQL adapters; the GO202 API contract green and unchanged |
| 11 | Dependency injection by hand: the composition root | A hand-wired `main.go`; every package-level singleton from the Session 1 audit deleted; a clean boot against the Compose stack |
| 12 | Adapters II: cache, fakes, and the contract suite | The cache behind a port: in-memory fake and Redis adapter passing one shared contract suite |
| 13 | Configuration I: sources and shape | A configuration inventory of the capstone; typed per-consumer structs; a stdlib-only environment loader |
| 14 | Configuration II: files, precedence, validation, secrets | The YAML layer with documented precedence, aggregated whole-config validation, and five sabotaged configurations each refused at boot |
| 15 | Error boundaries between layers | An error taxonomy and mapping table; API responses provably unchanged; a leak scan clean of storage vocabulary |
| 16 | Logging boundaries | Boundary logging in place — domain silent, each error logged once — with a field glossary and one coherent request trail |
| 17 | Repository and service patterns, without ceremony | One transaction-ownership pattern applied uniformly, and a rollback test proving no partial writes |
| 18 | Application services and read paths | The orders read path split from the write path, with benchmark findings recorded honestly, whatever they show |
| 19 | Testing strategy per layer | A per-layer suite inventory with timings, and the redundant same-rule-at-three-layers tests removed |
| 20 | Keeping the architecture honest: fitness functions | An executable dependency-rule test, green — plus a deliberate-violation experiment, recorded and reverted |
| 21 | Restructuring the rest: strangler-style migration | A second capstone area migrated behind the new ports, stage by stage, suite green throughout |
| 22 | Architecture decision records | ADR-001 to ADR-005, written from the course's real decisions and checked against the ADR checklist |
| 23 | When NOT to: the over-engineering audit | An itemised audit of your own restructure — and one real simplification, or an evidence-backed no-change note |
| 24 | Course project verification and architecture review | Clean-checkout verification, the before/after evidence pack, and a rubric self-review scored against the Project chapter |


### Weekly checkpoints

**Week 1 — See the structure** (after Session 6): capstone architecture audit backed by tool output, task manager restructured, boundary-violation backlog, target architecture, quiz 1. **Week 2 — A hexagonal core that runs** (after Session 12): order placement end to end in the new structure, domain packages importing nothing outside the standard library and the module's own domain packages, GO202 contract tests unchanged and green, quiz 2. **Week 3 — Boundaries that hold** (after Session 18): configuration complete and sabotage-proof, error taxonomy applied with API responses provably unchanged, rollback test demonstrating no partial writes, read-path findings recorded, quiz 3. **Week 4 — The restructured capstone** (after Session 24): project submitted with second area migrated, fitness functions green, at least four ADRs, over-engineering audit, before/after evidence pack, quiz 4.

### Deliberately not used

No DI container or framework, no architecture-test library, no code generation for mapping. Each omission is itself a taught decision (Chapters 11, 20 and 10 respectively). `google/wire` appears in exactly one stretch exercise, for evaluation only.
