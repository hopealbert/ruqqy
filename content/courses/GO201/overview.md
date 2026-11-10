## GO201 — Databases and Data Access

**Go Backend Engineering Curriculum · Semester 2 · Block 4 · Course A**

Go version pinned for this pack: **Go 1.27.3** (every `go.mod` states `go 1.27`). Stack: PostgreSQL 17, Redis 8, `database/sql`, `pgx` v5, `sqlc`, `golang-migrate`, `go-redis` v9. British English is used throughout.

This pack is self-contained. Everything you need — theory, worked examples with real captured output, labs, exercises, solutions, quizzes, the course project and the final exam — is in this document. The only external material is the short list of verified videos at the end of some chapters; the pack stands alone without them.

### How to use this pack

- Study pattern: two courses run each day. GO201 is Session A (the first session of the day), alongside GO202. Each GO201 session is planned at about two hours: roughly 42 minutes of theory and worked examples, then 78 minutes of guided lab and practice.
- Work in order. Every chapter builds on the running example — the **e-commerce order system** that is the Semester 2 capstone. By the end of this course you will have delivered its first mandatory milestone: schema, migrations, transactional order placement, and a Redis cache.
- Run every worked example yourself. All Go listings are complete programs that were compiled with Go 1.27.3, passed `gofmt` and `go vet`, and executed against real PostgreSQL and Redis instances before publication; the output printed in the chapter is the output the program actually produced. All SQL was executed against PostgreSQL and the results shown are real.
- Services: the labs assume PostgreSQL 17 and Redis 8 running locally through the Compose recipe given in Chapter 1. Docker itself is taught properly in GO205; here the recipe is a tool, not a topic.
- Exercises are tagged **core** (required, assessable) and **stretch** (optional depth). Full solutions are in Appendix A — attempt the exercise before reading the solution.
- Assessment: session exercises 20 percent, weekly checkpoint quizzes 15 percent, course project 35 percent, final exam 30 percent (theory 40 / practical 60). Pass mark 70 percent, and the project must not fail a critical data-invariant criterion (see the project specification).

### Course syllabus (condensed from the approved outline)

**Learning outcomes.** On completion you can: (1) design normalised schemas with keys and constraints that enforce business invariants; (2) write SQL with joins, aggregation, CTEs and introductory window functions; (3) implement PostgreSQL access in Go with `database/sql`; (4) evaluate and apply native `pgx` and `sqlc`; (5) create and reason about versioned migrations with `golang-migrate`; (6) implement multi-statement transactions with suitable isolation and locking; (7) read `EXPLAIN` plans and design indexes for a measured workload; (8) configure and diagnose connection pools; (9) implement a Redis cache-aside layer with TTLs and invalidation after committed writes; (10) integrate and demonstrate the tested capstone data layer. Primary exit outcome: EO4. Supporting: EO10.

**Week 1 — Relational modelling and SQL foundations.** 1 The relational model and a reproducible PostgreSQL environment · 2 Relational modelling and normalisation · 3 Keys, constraints, and PostgreSQL DDL · 4 SQL retrieval: selection, expressions, and NULL · 5 Joins, cardinality, and set operations · 6 Aggregation, grouping, CTEs, and window-function awareness.

*Week 2 — PostgreSQL behaviour and Go with `database/sql`.* 7 PostgreSQL types, DDL evolution, and safe schema change · 8 Transactions in SQL: atomic units of work · 9 Isolation, MVCC, locks, and deadlocks · 10 Go and `database/sql`: connections, execution, and scanning · 11 Safe queries, mapping, contexts, and database errors in Go · 12 Pooling and transactions with `database/sql`.

*Week 3 — Migrations, performance, `pgx`, and `sqlc`.* 13 Versioned migrations with `golang-migrate` · 14 Index design for a known workload · 15 Reading query plans and eliminating pathological queries · 16 Native `pgx` and `pgxpool` · 17 Concurrency-safe stock operations with `pgx` · 18 Type-safe SQL with `sqlc`.

**Week 4 — Integration, Redis caching, and the capstone data milestone.** 19 Integrating access layers and testing the data layer · 20 Redis fundamentals and the role of a cache · 21 Cache-aside reads, TTLs, and stampede awareness · 22 Cache invalidation, consistency, and Redis failure behaviour · 23 Capstone build I: schema, migrations, and transactional order placement · 24 Capstone build II: Redis cache, performance pass, and data-layer review.

**Weekly milestones.** Week 1: normalised schema and verified SQL query pack. Week 2: transactional `database/sql` prototype. Week 3: migration chain, index and query-plan report, `pgx` slice, concurrency-safe stock prototype, `sqlc` package. Week 4: the GO201 capstone data milestone, demonstrated.

**Tools.** Go 1.27.3; PostgreSQL 17 (system of record); Redis 8 (cache only); `psql` and `redis-cli`; `github.com/jackc/pgx/v5`; `sqlc`; `golang-migrate`; `github.com/redis/go-redis/v9`; `github.com/stretchr/testify` where it clarifies tests.


### Conventions used in this pack

**SQL style.** Keywords in capitals in reference listings (`SELECT`, `WHERE`), identifiers in `snake_case`, every column qualified in multi-table queries, every table aliased. Money is always `numeric`, never floating point; timestamps are always `timestamptz`; a day is always a range, never a cast. Statements in labs end with semicolons so they can be lifted into files unchanged.

**Go style.** All listings are `gofmt`-clean and `go vet`-clean on Go 1.27.3, use contexts from the caller (never `context.Background()` below the composition root), wrap errors with `%w` and classify them by SQLSTATE through `errors.As`, and keep one query in one named home. Acronyms follow Go convention (`SKU`, `ID`, `TTL`).

**Numbers in this pack.** Every captured output is real: SQL results, plans, timings and program outputs were produced by executing the listings against PostgreSQL and Redis during the pack's preparation, and are reproduced unedited except where a listing is explicitly marked **(fragment)**. Timings are one machine's evidence for a shape of behaviour, never a promise about yours.

### How this pack maps to the exit outcomes

GO201 primarily serves exit outcome **EO4** (design and implement data persistence for a Go service: schemas, transactions, migrations, indexing and caching) and supports **EO10** (test and demonstrate a working system with evidence). The mapping below is the assessment trail: every outcome element names the chapters that teach it and the artefact that proves it.


| **Outcome element** | **Taught in** | **Proved by** |
| --- | --- | --- |
| Normalised schema with enforced invariants | Chapters 2, 3, 7 | Week 1 milestone: schema + audit table |
| SQL: joins, aggregation, windows, CTEs | Chapters 4–7 | Week 1 query pack (Appendix I) |
| Transactions, isolation, locking | Chapters 8, 9, 12, 17 | Placement function + failure-injection table |
| Go access layers evaluated and used | Chapters 10, 11, 16, 18 | Store package (Appendix H.9) |
| Versioned migrations | Chapters 13, 19 | From-empty migration chain in CI |
| Measured performance work | Chapters 14, 15, 24 | Index rationale table; plan report (Appendix J) |
| Redis cache with a stated consistency story | Chapters 20–22 | TTL policy table; failure drill scores |
| Integrated, tested milestone | Chapters 19, 23 | Course project acceptance rehearsal |


### Session map


| **Session** | **Chapter** | **Focus** | **Type** |
| --- | --- | --- | --- |
| 1 | Relational Thinking and PostgreSQL Setup | Foundations | Mixed |
| 2 | Schema Design and Normalisation | Design | Theory-led |
| 3 | Types, Keys and Constraints | Design | Mixed |
| 4 | Core SQL — Filtering and Shaping | SQL | Practice-led |
| 5 | Joins | SQL | Practice-led |
| 6 | Aggregation and Grouping | SQL | Practice-led |
| 7 | Subqueries, CTEs and JSONB | SQL | Mixed |
| 8 | Transactions and ACID | Correctness | Mixed |
| 9 | MVCC, Isolation and Locking | Correctness | Mixed |
| 10 | Go Data Access with database/sql | Go access | Practice-led |
| 11 | SQL Errors as Go Errors | Go access | Mixed |
| 12 | Transactions and Pools in Go | Go access | Practice-led |
| 13 | Migrations with golang-migrate | Data ops | Practice-led |
| 14 | Indexing for Real Workloads | Performance | Mixed |
| 15 | Reading Query Plans | Performance | Practice-led |
| 16 | pgx and pgxpool | Go access | Practice-led |
| 17 | Locking Strategies and Races | Correctness | Practice-led |
| 18 | sqlc — Generated Data Access | Go access | Mixed |
| 19 | Testing the Data Layer | Data ops | Practice-led |
| 20 | Redis Fundamentals | Caching | Mixed |
| 21 | Cache-Aside with go-redis | Caching | Practice-led |
| 22 | Cache Invalidation and TTLs | Caching | Theory-led |
| 23 | Capstone Milestone — Data Layer Assembly | Milestone | Project |
| 24 | Performance and Operations Clinic | Performance | Mixed |


### Week-by-week study planner

Each week is six study days: GO201 in the morning session, GO202 in the second session, with the week's milestone as the week's final deliverable. The planner below is the pacing contract the checkpoints assume.


| **Week** | **GO201 sessions** | **Milestone due** |
| --- | --- | --- |
| 1 | Chapters 1–6: model, design, constraints, core SQL, joins, aggregation | Normalised schema + verified query pack (Appendix I) |
| 2 | Chapters 7–12: types and change, transactions, isolation, database/sql, errors, pools | Transactional database/sql prototype + error taxonomy working |
| 3 | Chapters 13–18: migrations, indexes, plans, pgx, races, sqlc | Migration chain from empty; index rationale + plan report (Appendix J); sqlc package |
| 4 | Chapters 19–24: testing, Redis, cache-aside, invalidation, milestone, clinic | Capstone data-layer milestone, demonstrated (Appendix H.9) |


**Pacing notes.** Sessions run about two hours: roughly one third theory and worked examples, two thirds lab and exercises — the ratio is printed on each chapter's first page and the checkpoints are calibrated to it. If a session overruns, the stretch exercises move first, never the guided lab: the labs carry the milestones. The weekly checkpoint quiz closes each week (Chapter sets in the quizzes section), and the consolidation test belongs to the final weekend before the exam.
