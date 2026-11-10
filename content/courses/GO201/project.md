## Course Project — Capstone Data Layer for the E-Commerce Order System

This project is the mandatory GO201 milestone of the Semester 2 capstone. It is worth 35 percent of the course grade. GO202 will add authentication and an OpenAPI contract on top of this exact codebase; GO203 will restructure it; GO204 will add asynchronous processing; GO205 will deploy it; GO206 will instrument it. Build it like something you intend to keep — because you will.

### Requirements

1. **Schema.** A normalised PostgreSQL schema for customers, products, orders and order items, with integrity enforced by named constraints: primary keys, foreign keys with deliberate referential actions, uniqueness for email and SKU, non-negative price and stock, positive quantities, a checked set of order statuses, exact decimal money, zoned timestamps.
2. **Migrations.** A complete `golang-migrate` history that builds the schema from an empty database, applies the course's index set (each index justified by a named query), and supports the documented development reset and seed workflow. Applied migrations are never edited.
3. **Seed data.** Deterministic fixtures covering normal, boundary and failure cases, including at minimum: a customer with no email, a product with zero stock, an inactive product, and a product with exactly one unit of stock.
4. **Data access.** Go code using the course's deliberate progression, with the choice recorded per operation: `database/sql` foundations demonstrated in the prototype or retained components; native `pgx` where PostgreSQL-specific behaviour is justified; `sqlc` for stable generated CRUD and query operations. All values bound; identifiers allow-listed; the Chapter 11 error taxonomy implemented.
5. **Transactional order placement.** One transaction that validates the customer and all products, locks stock rows in a consistent global order, computes totals from database prices in exact decimal, inserts the order and all items, decrements stock without permitting negative values, and commits or rolls back as a single unit.
6. **Concurrency proof.** A repeatable demonstration (automated test) that simultaneous attempts to buy the final unit of a product result in exactly one success.
7. **Performance evidence.** `EXPLAIN (ANALYZE, BUFFERS)` output for the critical queries (product by SKU; customer order history; pending-orders queue; order detail; revenue report) at a documented generated volume, with a written diagnosis for any plan that is not the expected shape.
8. **Redis cache.** Cache-aside reads for product detail and a bounded catalogue list, using the course key convention (`system:entity:version:id`), JSON payloads, per-class TTLs recorded in a decision table, invalidation only after committed writes, and correct fallback to PostgreSQL when Redis is unavailable.
9. **Integration tests.** A suite that runs from an empty database using the submitted migrations, covering CRUD, each critical constraint, order rollback (including failure on a later item of a multi-item order), the concurrency proof, cache hit/miss/invalidation behaviour, and Redis-outage behaviour.
10. **Data-design note.** A concise document covering: invariants and where each is enforced; transaction boundaries and isolation choices; index choices with evidence; cache keys, TTLs and invalidation rules; known limitations and deferred concerns.


### Build schedule (four course weeks)

- **Week 1:** schema and migrations for customers and products; the query pack (Appendix I's questions) green on the seed; design note opened with the dependency-test table.
- **Week 2:** `database/sql` store with classified errors; placement as a single transaction; the failure-injection table (Chapter 12's extended lab) passing.
- **Week 3:** full migration chain from empty in CI; index rationale table with measured plans; the `pgx` guarded-decrement race green at 64 racers; `sqlc` package regenerated and diffed clean.
- **Week 4:** data package assembled behind the defined surface; cache-aside with the TTL policy table; the failure drill scored; acceptance rehearsal from a clean checkout; design note completed with the four-part self-review of Chapter 23's deep dive.

### Acceptance criteria

The project passes only if all of the following hold. A critical-invariant failure (marked with a star) fails the project regardless of aggregate marks.

- A reviewer can build the database from empty using only the submitted migrations and instructions.
- A successful multi-item order placement persists the order, its items and the stock decrements together. (marked with a star)
- An injected failure at any statement of placement leaves orders, items and stock exactly as they were. (marked with a star)
- Stock can never become negative, under sequential or concurrent load. (marked with a star)
- Two concurrent placements competing for the final unit produce exactly one order. (marked with a star)
- Critical queries show inspected plans with no unexplained pathological shape at the supplied volume.
- A committed product price change is reflected in cached reads immediately after invalidation, and stale reads never exceed the documented TTL bound.
- With Redis stopped, catalogue reads and order placement remain correct. (marked with a star)
- The test suite passes from a clean environment, twice in a row, via one documented command.
- The design note exists, is specific to this implementation, and names its known limitations honestly.


### Data dictionary (reference schema)


| **Table** | **Column** | **Type** | **Meaning and rules** |
| --- | --- | --- | --- |
| customers | id | bigint identity | Surrogate key. |
| customers | full_name | text, not null | Display name; a person may trade under one name only in this model. |
| customers | email | text, unique, nullable | Contact and login identifier in later courses; nullable because a customer record can predate an email — NULLs never duplicate under the unique constraint. |
| customers | created_at | timestamptz, default now | Record creation, server-stamped. |
| products | id | bigint identity | Surrogate key. |
| products | sku | text, unique, not null | Natural business key; the catalogue's public identifier. |
| products | name | text, not null | Display name. |
| products | price | numeric(12,2), check >= 0 | Current catalogue price; exact decimal. |
| products | stock | integer, check >= 0 | Units available; decremented only by placement, under its transaction discipline. |
| products | active | boolean, default true | Delisted products remain for order history. |
| orders | id | bigint identity | Surrogate key. |
| orders | customer_id | bigint FK | The buyer; must exist (foreign key). |
| orders | status | text, checked set | Lifecycle state: pending, paid, shipped, cancelled. |
| orders | total | numeric(12,2), check >= 0 | Sum of the order's lines at placement prices; maintained inside the placement transaction. |
| orders | created_at | timestamptz, default now | Placement time, server-stamped. |
| order_items | order_id + product_id | composite PK | The line's identity is the pair — a product appears once per order. |
| order_items | quantity | integer, check > 0 | Units bought. |
| order_items | unit_price | numeric(12,2), check >= 0 | Price at the moment of sale; copied from the product inside the placement transaction, never from the client. |


### Rubric (project, 35 percent of course grade)

- **Correctness (35 percent of project mark):** invariants hold under success, failure and concurrency; query results match independently derived expectations.
- **Code quality (15 percent):** explicit readable SQL; idiomatic Go; contexts threaded; rows closed and errors checked; generated code unedited.
- **Tests (20 percent):** real-database integration coverage of constraints, rollback, concurrency and cache failure; repeatable from empty.
- **Error handling (10 percent):** classified taxonomy; no raw database errors crossing the repository boundary; bounded retry only for transient transaction failures.
- **Documentation (10 percent):** design note covers invariants, boundaries, indexes, TTLs, limits.
- **Design (10 percent):** constraints carry the rules; access-layer choices fit each query; indexes and cache rules follow the measured workload.

### Reference solution outline

A passing solution is assembled from the course's own verified components: the Chapter 1/3 schema hardened by Chapter 7's evolution rules; the Chapter 13 migration chain extended with Chapter 14's workload-named indexes; Chapter 12's transactional placement grown to multi-item with ascending-ID lock order; Chapter 18's generated package for stable CRUD and order inserts, called inside the placement transaction through its `DBTX`; Chapter 17's guarded decrement or locked reservation for stock, defended by the `stock >= 0` check; Chapter 21's cache-aside product reads with Chapter 22's delete-after-commit invalidation; and Chapter 19's integration harness (migrate from empty, seed fixtures, invariant assertions) as the acceptance runner. The design note follows Chapter 24's structure. No component requires material from outside this pack.
