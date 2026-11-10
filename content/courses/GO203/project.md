## Course project — Capstone Milestone GO203

**Restructure the Capstone (e-commerce order system) to clean/hexagonal layout, with ADRs recorded.** This is the mandatory GO203 milestone from the Master Plan, verbatim: "GO203 → restructure to clean/hexagonal layout; ADRs recorded." There is no separate toy project: the project is graded on your real service, in the state GO201 and GO202 left it. It carries 35% of the course grade; the milestone counts as met at the course pass mark (70%), and the capstone overall requires ≥75% at the Week 26 defence.

### Requirements

+ A domain core for order placement and at least one further area (catalogue/products), modelled with entities, value objects and aggregates, importing only the standard library and the module's own domain packages.
+ Ports declared by their consumers for persistence, cache and inventory/pricing concerns; HTTP (Gin) and PostgreSQL (pgx/sqlc) adapters that contain translation only.
+ The whole service wired by hand in a composition-root `main.go`; no package-level mutable service state.
+ The layered configuration system of Sessions 13–14: typed, environment-first, YAML for local development, validated at startup with aggregated errors; secrets never defaulted and never logged.
+ Error and logging boundaries per Sessions 15–16: domain errors in domain vocabulary, infrastructure detail never reaching API clients, each error logged exactly once, the domain silent.
+ One uniform transaction-ownership pattern, proven by a rollback test against the real database.
+ A per-layer test suite: domain unit tests, adapter contract suites (at least one port proven against two implementations), integration tests on the real stack, fitness functions enforcing the dependency rules.
+ An ADR set of at least four records covering layout, dependency injection, transaction ownership and configuration (the read/write split record, adopted or rejected on evidence, is the expected fifth).
+ A before/after evidence pack: import graphs, change scatter, test counts and timings, and the Session 23 over-engineering audit.

### Acceptance criteria

All must hold, verified from a clean checkout:

- The GO202 OpenAPI contract is unchanged and its contract tests pass; all surviving GO201/GO202 tests pass, or replacements carry a written justification of equivalent coverage.
- The fitness function fails if the domain imports an adapter package or a database/web framework package — demonstrated by the deliberate-violation experiment log.
- The service boots against Docker Compose PostgreSQL 17 + Redis 8 with migrations applied, and the order-placement flow works end to end.
- At least one port is implemented by two adapters passing the same contract suite.
- Configuration: five sabotaged configurations each fail fast at boot with a complete, aggregated message.
- The rollback test demonstrates no partial writes survive a forced mid-transaction failure.

### Rubric

Applied with this course's emphases (weights as emphasised in the outline's assessment plan; the pass mark is 70%):


| **Dimension** | **What earns the marks in GO203** |
| --- | --- |
| Design (heaviest) | Dependency direction respected everywhere the fitness function looks and everywhere it does not; rules in the domain, translation in adapters; pattern choices proportionate — over-engineering loses design marks exactly as under-structuring does. |
| Correctness | Behaviour and API contract unchanged; transactions atomic (rollback proof); invariants enforced by construction, not by convention. |
| Tests | Per-layer coverage with contract suites; fast domain suite; tests that would catch a boundary violation; deletions justified in the inventory. |
| Error handling | Taxonomy applied consistently; no infrastructure detail in API responses (leak scan); errors wrapped with context and classified once. |
| Code quality | Idiomatic Go; `gofmt`/`go vet`/golangci-lint clean; package naming and cohesion per Sessions 2–3. |
| Documentation | ADRs recording forces and negative consequences; target-architecture, audit and evidence documents an unfamiliar reader can follow. |


### Reference solution outline

Provided so you can compare **decisions**, not copy structure blindly. Your capstone's boundaries are yours; the reference is the worked build this pack's chapters quote.

**Package map.** `cmd/orders` (composition root) and `cmd/configdemo` (boot-refusal demonstrator); `internal/domain/order` (Money, SKU, Quantity, Line, Order aggregate) and `internal/domain/product` (Product aggregate, stock reservation); `internal/app` (five use cases; ports OrderStore, ProductStore, InventoryChecker, Pricer, Cache, UnitOfWork, IDGen, OrderReader); `internal/adapters/postgres` (Store with Orders/Products faces, unit of work, read-path summaries), `internal/adapters/httpapi` (Gin adapter, DTOs, error envelope mapping), `internal/adapters/rediscache` (Cache adapter + ProductCache decorator), `internal/adapters/memory` (stateful fakes), `internal/adapters/storecontract` and `internal/adapters/cachecontract` (shared suites); `internal/config`; `internal/archtest`.

**Reference ADR summaries.** 001 — one module, `cmd/`+`internal/`, dependency rule enforced by fitness function; `pkg/` rejected as an unneeded public promise. 002 — DI by hand in a composition root; containers rejected at this graph size, `google/wire` evaluated and not adopted. 003 — transactions owned by use cases via a UnitOfWork port, transaction carried in context (full text in Chapter 22). 004 — configuration: environment > YAML file (development) > defaults; aggregated boot validation; secrets env-only, redacted, never defaulted. 005 — read/write split adopted for the order list on a measured ≈19× local benchmark (50 orders), rejected for single-order reads; agreement test pins the duplicated total computation.

**Key diffs, annotated.**

- **Composition root.** Before: `main` connects a global pool, reads `PORT` inline, registers handler functions that reach the global. After: `run()` loads validated config, builds pool and Redis client, constructs the two adapter faces over one store, wires use cases into the HTTP adapter (catalogue reads via the cache decorator; order placement deliberately not), and owns graceful shutdown.
- **Port declarations.** Before: none — handlers call storage functions directly. After: eight small ports in `app`, declared by consumers; satisfaction asserted at compile time in each adapter package (`var _ app.OrderStore = Orders{}` and kin). One store, two faces (`Orders`/`Products`) because Go has no method overloading across the two `Save` signatures.
- **One adapter.** The PostgreSQL `Orders.ByID` translates `pgx.ErrNoRows` into the domain's `ErrNotFound` and rebuilds lines through the validating constructors — the pattern for every driven adapter: SQL and driver types inside, domain types and domain errors at the boundary, no rules anywhere in between.
