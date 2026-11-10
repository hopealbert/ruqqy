## Weekly Checkpoint Quizzes

Four quizzes, one per course week. Each is worth one quarter of the 15 percent quiz component. Answers and explanations follow each quiz — attempt every question before reading them.

### Quiz 1 — Week 1: Modelling, constraints, joins, aggregation, NULL

1. A row stores a customer's name, email and all their orders as a comma-separated list. Which normal form fails first, and what is the structural fix?
2. `SELECT count(*) FROM customers WHERE email = NULL` returns what, and why?
3. Joining orders (3 rows) to order items (4 rows) and summing `orders.total` over the result overstates revenue. Name the mechanism and the fix.
4. Which clause filters groups after aggregation: `WHERE` or `HAVING`? Give a one-line example of a condition that belongs in each.
5. A foreign key on `orders.customer_id` guarantees two things and does not guarantee one common assumption. Name all three.
6. Why does `order_items` store `unit_price` even though `products` has a price — and why is that not redundancy?
7. In a left join of customers to orders, a `WHERE o.status = 'paid'` condition makes customers with no paid orders vanish. Why, and where should the condition go to keep them?
8. `avg(price)` over a column containing NULLs divides by what?

**Answers.** 1) 1NF — values must be atomic; orders become rows in their own table related by keys. 2) Zero — comparisons with NULL yield unknown, and `WHERE` keeps only TRUE; use `IS NULL`. 3) Row multiplication (fan-out): the join's grain is the line, so order totals repeat per line; aggregate at the line grain or avoid the join for order-level sums. 4) `HAVING`. Example: `WHERE created_at >= '...'` (row filter) versus `HAVING sum(total) > 100` (group filter). 5) Guarantees referential integrity (no orphan orders) and constraint enforcement on write; it does not guarantee an index or lookup performance. 6) The line's price is the historical price charged — a fact about the sale, not about the product today; receipts must not change when prices change. 7) Rows with no match get NULL order columns, and the `WHERE` filter rejects NULL comparisons; put the condition in the `ON` clause to mean "join only paid orders". 8) The count of non-NULL prices — aggregates ignore NULL inputs; state a different denominator explicitly with `COALESCE` if the business means otherwise.

### Quiz 2 — Week 2: Types, transactions, isolation, `database/sql`, errors, pooling

1. Why is `NUMERIC` required for money and `DOUBLE PRECISION` disqualified? One sentence with the mechanism.
2. A transaction's third statement fails. What state is the transaction in, and what are the only two ways forward?
3. `READ COMMITTED` in PostgreSQL: one guarantee it gives, one anomaly it permits.
4. `*sql.DB` is not a connection. What is it, and what breaks if you open one per request?
5. Which PostgreSQL SQLSTATEs correspond to unique violation and serialisation failure, and what different caller behaviour does each demand?
6. A helper called inside a transaction runs its queries on the pool `db` instead of the `Tx`. What happens to atomicity, and why does it compile happily?
7. `db.Stats()` shows fast queries but rising `WaitCount` and `WaitDuration`. Diagnosis in one sentence.
8. Why must values be bound as parameters while a sort column must be allow-listed — what is the structural difference?

**Answers.** 1) `NUMERIC` is exact decimal arithmetic; binary floating point cannot represent many decimal fractions exactly, so money accumulates representation error. 2) Aborted — statements fail until you `ROLLBACK` entirely or `ROLLBACK TO` a savepoint set earlier. 3) Gives: no dirty reads (never sees uncommitted data). Permits: non-repeatable reads (a row can change between reads in one transaction). 4) A thread-safe handle to a connection pool. Per-request opens pay connection setup per request and defeat pooling, exhausting server connections under load. 5) 23505 unique violation — a conflict; classify and surface, never retry blindly. 40001 serialisation failure — transient; retry the whole transaction with bounds. 6) The helper's statements run in their own autocommit units outside the transaction: a later rollback cannot undo them, so partial state persists. It compiles because both are valid executors — the type system was not asked to distinguish them. 7) The pool is exhausted: callers wait for connections, so latency is queueing, not query execution. 8) Values travel separately from statement structure when bound — they can never be parsed as SQL. Identifiers are structure, so they cannot be bound; the only safe route is choosing from a fixed set of known fragments.

### Quiz 3 — Week 3: Migrations, indexing, plans, `pgx`, concurrency, `sqlc`

1. A migration fails halfway and the database is marked dirty. State the recovery sequence.
2. Why is "the down migration will save us" an unsafe production rollback plan for a change that merged duplicate customer rows?
3. Composite index `(customer_id, created_at)`: which of these can it serve — orders for a customer; orders for a customer newest-first; all orders since Tuesday? Why?
4. An `EXPLAIN (ANALYZE, BUFFERS)` plan estimates 1 row at a node and returns 40,000. What do you check first?
5. On a three-row table the planner chooses a sequential scan despite a fitting index. Is this a bug? Defend your answer.
6. Name two things native `pgx` provides that `database/sql` does not, and one thing `database/sql` provides that `pgx` does not.
7. Eight concurrent guarded updates race for one unit of stock; each checks `RowsAffected`. Exactly how many succeed, and what makes the check-and-decrement atomic?
8. A teammate calls `sqlc` an ORM. Give the two observable differences that settle it.

**Answers.** 1) Inspect what actually applied, finish or undo it manually, then `force` the version to the truthful state, and record the incident — never blindly re-run. 2) The merge destroyed information (which row held which facts is unrecoverable from the merged result alone); a down file cannot unmerge. Rollback for destructive changes is a forward fix, usually from backups or compensating logic. 3) The first two (equality on the leftmost column, then range/order on the second). Not the third: `created_at` alone is not a leftmost prefix. 4) Statistics freshness — run `ANALYZE` / check when statistics were gathered; estimate errors at the lowest divergent node mislead every node above. 5) No. Reading one page directly is cheaper than walking an index plus fetching rows; sequential scans are correct for small tables and low selectivity. Judge plans at production-like volume. 6) `pgx`: faithful PostgreSQL types via `pgtype` and protocol features such as batches/COPY (either accepted); direct `PgError`. `database/sql`: driver portability across databases with one API. 7) Exactly one. The single statement's predicate and update execute under the row's write lock as one atomic operation — the check cannot be separated from the decrement by another transaction. 8) With `sqlc` the SQL lives in your files verbatim and generation produces Go callers for it; an ORM invents SQL from its own object abstractions at run time. And: `sqlc` does its work at build time; an ORM's query construction happens per request.

### Quiz 4 — Week 4: Integration testing, Redis, cache-aside, invalidation, invariants

1. Why can a fully mocked data-layer test suite be green while the schema rejects every real insert?
2. State the fail-open rule for cache reads during a Redis outage, and the one hazard it creates that must be managed.
3. Give the invalidation ordering law and the race that breaking it creates.
4. A product's price may be stale for 60 seconds; its description for 5 minutes; stock truth for 0 seconds. Express each as a caching decision.
5. Why delete a cache key on write instead of updating it with the new value?
6. A test asserts "buyer 3 wins the final unit". What is wrong with the assertion, and what should it assert instead?
7. Your cache hit ratio is 99 percent and prices are wrong for up to an hour after every change. Name the two design elements that bound this and the one that was probably skipped.
8. An integration suite only passes when run against a database that has been used before. Diagnosis in one sentence.

**Answers.** 1) Mocks return what the test author believed the database would do; constraints, types and transaction behaviour exist only in the real server. Only tests against real PostgreSQL with real migrations can catch a misremembered rule. 2) On cache error, log and serve from PostgreSQL (correct, slower). Hazard: the database suddenly carries full read load — mitigate with tight cache timeouts, capacity honesty and hit-ratio alarms. 3) Commit the database write first; only then delete the cache key. Breaking it lets a racing reader refill the key with pre-commit data after your delete, giving stale data a fresh TTL. 4) Price: cache-aside with TTL at most 60 s plus delete-after-commit. Description: cache-aside with TTL at most 5 min plus invalidation. Stock truth: never served from cache — always read from PostgreSQL inside the protecting transaction (a cached stock **display** with a tiny TTL is a separate, labelled decision). 5) Two racing writers can update the cache in the opposite order to their database commits, leaving the older value on top indefinitely (until TTL). Deletion has no ordering: the next read refills from whichever write won in the database. 6) Winners are nondeterministic interleaving outcomes. Assert invariants: exactly one success, final stock zero, no negative state. 7) The bounds are the TTL and delete-after-commit invalidation; a one-hour staleness means one of them — most likely the invalidation step — is missing or mis-ordered. 8) The suite depends on leaked state from earlier runs — it is not isolated; rebuild from migrations and reseed or roll back per test until it passes from empty, twice.

## Consolidation test — whole course (24 questions)

A full-course rehearsal in checkpoint format: 24 questions, six per week, answers with explanations. Sit it closed-book before the final exam; any question missed names its chapter for revision (Appendix E maps weaknesses to material).

1. (W1) A column's value is determined by the key of a **different** entity. What does the dependency test tell you to do? — **Move the column to the table of the entity that determines it.** Stored anywhere else, it updates anomalously and deletes dangerously; determination is the definition of belonging.
2. (W1) Why can an order legitimately have no items yet in the schema, and whose job is preventing it in practice? — **Nothing in the DDL forbids a header without lines; the placement transaction prevents it** by inserting header and lines atomically — the invariant's owner is the transaction, per Chapter 3's audit discipline.
3. (W1) `count(*)` after a left join counts what, and what counts the joined rows instead? — *Rows of the result, including the null-extended ones; `count(right.id)` counts actual matches* — the difference between "customers" and "customers with orders" in one expression.
4. (W1) State the two questions to ask of any aggregation before writing it. — **One row per what (the grain), and over which population (the denominator)?** Most reporting defects are one of these two, unasked.
5. (W1) When is `EXISTS` preferred over an inner join to the same table? — **When the joined table contributes no columns** — existence is the question, the join would multiply the grain and invite fan-out.
6. (W1) A JSONB field starts being filtered on by reports. The course's rule? — **Promote it to a column in the next migration.** Filtering is business logic; business logic does not live in unconstrained payloads.
7. (W2) A unit of work must update stock and insert an order. What makes it atomic in SQL, in one line? — **Both statements inside one transaction; either both commit or neither persists** — atomicity is a property of the boundary, not of the statements.
8. (W2) Session A holds a row lock and its application crashes without committing. What happens to the lock, and what does session B observe? — **The connection's death rolls the transaction back; the lock releases; B proceeds** — locks live and die with their transaction and its connection.
9. (W2) Why does this course keep `READ COMMITTED` as the default and strengthen per operation? — **A global stronger default taxes every operation for the strongest one's guarantee;** per-operation declaration keeps guarantees auditable where they are needed.
10. (W2) `db.QueryRow` returns no row for a missing SKU. How does the caller distinguish "missing" from "database down"? — *`errors.Is(err, sql.ErrNoRows)` for missing; any other error is infrastructure or defect* — conflating them is Chapter 11's founding bug.
11. (W2) Where in the call chain must the context **not** be replaced with `context.Background()`, and why? — **At the repository boundary:** replacing it severs cancellation — handler timeouts stop reaching the query, the server keeps working, and the pool keeps the connection.
12. (W2) A team sets `MaxOpenConns` to 500 per instance "to be safe" across ten instances. Predict the failure. — **The fleet demands 5,000 connections against a server ceiling near 100 (and a sane operating budget below it): connection storms, server overhead collapse** — pool ceilings are fleet arithmetic, not per-instance comfort.
13. (W3) A migration adds a column the new code requires. What order do migration and deployment run in, and what design rule makes that order survivable? — **Migration (expand) first, then code; expand-and-contract** — old code tolerates the expanded schema, new code arrives after the shape exists, contraction waits for a later release.
14. (W3) Name the three evidences an index proposal must carry in this course. — **The query it serves (with its workload claim), the measured plan without it, and the measured plan with it** — buffers and times, on data of realistic volume.
15. (W3) In a plan, the estimate says 3 rows and the actual says 30,000 at a join's inner side. First remedy? — *`ANALYZE` (and fix the load procedure that skipped it)* — statistics before structures; a nested loop chosen for 3 rows is a statistics bug wearing a plan's clothes.
16. (W3) One argument for `pgx` native over `database/sql`, and one for staying. — *For: batch, COPY, notifications, unfiltered errors and pool control. Staying: portability, team familiarity, and `database/sql`'s perfectly adequate fit for ordinary CRUD* — the course's answer is per-need, per-package, never tribal.
17. (W3) The guarded update returns 0 rows affected for a buyer. Two possible meanings, and how the code tells them apart? — **Sold out, or the row changed under it (version guard): re-read the row** — current stock distinguishes exhaustion from a lost race.
18. (W3) In an `sqlc` workflow, a column is renamed. Where is the rename's cost paid, and why is that the point? — **At compile time, at every call site, listed by the compiler** — generation moves schema-change failures from production runtime to the pull request.
19. (W4) A data-layer test passes alone and fails in the suite. Diagnosis order? — **Shared state first: fixtures, ordering assumptions, a predecessor's data** — the harness owns the environment; a test that assumes one is testing history, not code.
20. (W4) Why is "the cache returns the old price for up to a minute" sometimes the **correct** specification? — **Because the TTL is a stated staleness bound the business accepted for that path** — correctness in caching is the bound being honest and chosen, not zero.
21. (W4) State the delete-after-commit rule and the race it kills. — **Write to PostgreSQL, commit, then delete the key;** deleting before the commit lets a concurrent reader refill the key with pre-commit data that then outlives the change.
22. (W4) Redis is stopped. What must remain true of the capstone system? — **Everything except speed:** reads fall back to PostgreSQL, placement is untouched, and no code path errors because the cache is absent — the cache is an optimisation with a contract, not a dependency.
23. (W4) In the milestone review, which single grep most quickly finds a broken transaction boundary? — **The pool handle used inside helper functions** — a `*sql.DB` (or second begin) inside placement's helpers means statements can escape the transaction (Chapter 12's named trap).
24. (W4) The project forbids presenting a number on a dashboard that the data layer cannot support. Which course habit is this, generalised? — **Evidence discipline:** every claim — plan, metric, invariant — carries the artefact that proves it, captured, dated and reproducible.
