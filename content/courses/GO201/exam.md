## Final Exam — GO201 Databases and Data Access

The exam is worth 30 percent of the course grade: theory 40 percent of the exam (12 percent of the course), practical 60 percent (18 percent of the course). Time allowed: theory 60 minutes; practical 2 hours, with access to a PostgreSQL and Redis instance seeded as described in the practical paper. Pass mark for the course overall is 70 percent; the exam assumes the project milestone has been attempted.

### Part A — Theory (40 marks)

1. (4) A table `order_lines(order_id, product_name, product_price, qty)` repeats the product's name and current price on every line. Identify the normal-form problems and redesign. State one thing the redesign must **keep** on the line, and why.
2. (4) Explain three-valued logic using `email <> 'a@x.com'` over a table where some emails are NULL. What does the query return for those rows, and how do you write the query the business usually means?
3. (4) Two services both read stock = 1 and both decrement. Compare the pessimistic and optimistic defences: mechanism, behaviour under low contention, behaviour under a flash sale, and the role of the `CHECK (stock >= 0)` constraint in each.
4. (4) A migration that drops a column and a migration that adds a nullable column are both "one-line changes". Compare their risk, reversibility and correct deployment sequencing.
5. (4) Read this plan excerpt: `Seq Scan on orders (rows=200000) -> Filter: customer_id = 42, Rows Removed by Filter: 199800, Execution Time: 84 ms`. The table has 20 million rows in production. Diagnosis and first two corrective actions, in order.
6. (4) `sqlc`, native `pgx`, and `database/sql` walk into a codebase. Assign each to: (a) stable CRUD for twelve tables; (b) a COPY-based bulk import; (c) an internal tool that must also run against a second database engine. Justify each in one line.
7. (4) State the cache invalidation ordering law, the race it prevents, the residual race it does not prevent, and what bounds the residual.
8. (4) A colleague proposes raising isolation to SERIALIZABLE for every transaction "to be safe". Give two concrete costs and one scenario in this domain where it is the correct choice.
9. (4) Pool arithmetic: PostgreSQL allows 100 connections; two application instances, one migration job and admin access must coexist. Propose per-instance `MaxOpenConns` with reasoning, and name the statistic that tells you the pool is the bottleneck.
10. (4) Why must a down migration never be the production rollback plan for a data-merging change? What is the alternative discipline, and what artefact makes it possible?

**Marking scheme (Part A).** Each question: 2 marks for the mechanism correctly stated, 1 for correct application to the scenario, 1 for the caveat or limit. Model answers are the corresponding chapter material: Q1 Chapter 2/3 (keep `unit_price`, the historical fact); Q2 Chapter 4; Q3 Chapter 17 (plus Chapter 9); Q4 Chapters 7/13; Q5 Chapter 15 (index on the predicate per Chapter 14; check statistics first); Q6 Chapters 16/18 (sqlc; pgx COPY; database/sql); Q7 Chapter 22; Q8 Chapter 9; Q9 Chapter 12 (a defensible split such as 35 per instance leaves headroom for migrations and admin; `WaitCount`/`WaitDuration`); Q10 Chapter 13 (forward fix; tested backups and the migration history).

### Part B — Practical (60 marks)

You are given a Go module containing a partially working data layer for the capstone schema, a database built by migrations with one migration missing, and a bug report. Tasks:

1. (10) **Repair the migration chain.** One index migration referenced by the design note is absent and the chain fails from empty. Write the missing migration (up and down) so a clean database builds and the customer-history query uses it. Evidence: migration output and the query's plan.
2. (15) **Fix the transaction.** The supplied placement function checks stock with the pool handle inside a transaction and inserts items before the order. Rewrite it so placement is atomic, locks in ascending product order, and classifies insufficient stock as the course sentinel. Evidence: the function, plus a failing-then-passing rollback test.
3. (10) **Kill the N+1.** The order-history handler issues one query per order for items. Rewrite as a single join or batched fetch at the correct grain; prove identical output and a statement count of at most 2.
4. (15) **Cache correctly.** The supplied cache deletes the product key **before** the price update commits and treats `redis.Nil` as a logged error. Fix both; add the TTL decision for price and description with one-line justifications. Evidence: code diff in behaviour — a test or scripted run showing the new price served after commit and a silent, correct miss path.
5. (10) **Diagnose the plan.** A supplied reporting query has a plan whose estimate diverges from actual rows by three orders of magnitude at one node. Identify the node, state the two most likely causes in order, apply the cheaper fix, and show the before/after plan excerpts.

**Marking scheme (Part B).** Each task is marked on: working behaviour against the real database (half the task's marks), invariant preservation (quarter), and code/error-handling quality per the course rubric (quarter). A solution that works but can persist a partial order scores zero on Task 2's invariant portion and triggers the project's critical-invariant rule for the exam practical. Partial credit is given for correct diagnosis with incomplete implementation on Tasks 3 and 5.

### Remediation

Below 70 percent overall: review in the order given by Appendix E (schema and SQL correctness first, then transactions, then Go error and context handling, then performance and caching), complete the targeted core exercises named there, and re-sit only the failed component. A critical-invariant failure in the project or in Practical Task 2 must be corrected and re-demonstrated regardless of the aggregate score.

## Final exam — Paper B (variant paper)

Paper B is the parallel form of the Paper A examination above: identical structure, weighting and pass standard, different surface details. It is used for resits, for cohort B sittings, and by learners who want a second full rehearsal under timed conditions. Time allowed: 2 hours 30 minutes. Theory 40 marks, practical 60 marks; pass standard and remediation rules are those stated for Paper A.

### Theory (40 marks — 10 questions × 4)

1. A colleague stores each order's customer email on the order row "to save a join". Name the anomaly family this invites, give the concrete failure (an email change), and state where the email belongs and why. (4)
2. Explain why `WHERE email = NULL` can never match, what to write instead, and how the unique constraint treats two NULL emails in this schema. (4)
3. A report sums order totals after joining orders to items and the figure doubles for multi-item orders. Name the phenomenon, explain it in one sentence, and give two distinct repairs. (4)
4. Define MVCC's snapshot in one sentence, then state which read anomaly `READ COMMITTED` permits that `REPEATABLE READ` prevents, with a two-line scenario. (4)
5. A transaction must decrement stock for three products. State the lock-acquisition rule that prevents deadlock between two such transactions, and what PostgreSQL does when a deadlock nevertheless forms (include the SQLSTATE). (4)
6. Distinguish a migration's **version**, **dirty** state and **force** repair: what each means, and the one circumstance in which forcing is legitimate. (4)
7. An index exists on `orders(customer_id)` but the plan for a three-row table still shows a sequential scan. Explain why this can be correct behaviour, citing the quantity that decides it. (4)
8. In Go, a repository method receives a request context but runs its query with `context.Background()`. Trace two concrete consequences through the pool and the server. (4)
9. State the cache-aside write rule (what happens, in what order, relative to the database commit) and the failure it prevents, in at most four sentences. (4)
10. A hot key expires and 200 concurrent readers all miss. Name the phenomenon, give the cheap mitigation this course teaches first, and the condition under which stronger machinery is justified. (4)

**Marking scheme (summary).** Q1 update anomaly + the dependency argument. Q2 three-valued logic; `IS NULL`; NULLs distinct under unique. Q3 fan-out (join multiplication); repairs: aggregate before joining / `DISTINCT`-free restructuring via pre-aggregation or `EXISTS`-style separation — credit any two sound repairs. Q4 snapshot definition; non-repeatable read with a coherent scenario. Q5 consistent ordering (ascending key); deadlock detector aborts one transaction, 40P01. Q6 version = applied position; dirty = failed mid-migration state; force = operator's manual assertion after repair, legitimate only once the schema's true state is established by inspection. Q7 page-count economics: reading the table's single page beats index traversal; cost is per page touched. Q8 cancellation never reaches the query (server keeps working, connection held), and pool exhaustion follows under load. Q9 delete the key after the commit succeeds; prevents the fill-racing-commit resurrection of stale values. Q10 cache stampede; TTL jitter first; stronger coalescing only when the fill is demonstrably expensive.

### Practical (60 marks)

P1 (12) — **Schema repair.** Given a supplied flat `orders_flat` extract (customer and product facts copied per line), write the migration that normalises it into the course schema, preserving every order and line, and prove preservation with reconciliation counts and sums before and after.

P2 (14) — **The totals report.** Write the query pack: revenue by day, spend by customer, units by product — populations stated in comments — plus the cross-check query that proves the three constructions agree, and a short note on any disagreement's diagnosis.

P3 (14) — **Placement, hardened.** Implement order placement as a Go function against the course schema: guarded decrements, prices from locked rows, ascending lock order, classified errors (insufficient stock as a sentinel; SQLSTATE-based classification for the rest), bounded retry on 40001 only. Integration tests must include a mid-transaction failure and a two-buyer race for the final unit.

P4 (10) — **Plan evidence.** On a generated 20,000-row dataset, capture before/after plans for the customer-orders lookup across an index addition; write the diagnosis in the course format (question, volume, estimates versus actuals, buffers, verdict), including one sentence on what would change the verdict at ten times the data.

P5 (10) — **Cache behaviour.** Implement the product read path with cache-aside, per-class TTL with jitter, and delete-after-commit invalidation; demonstrate — with counters or logs — the cold, warm, invalidated and Redis-down behaviours, each labelled with the staleness bound it proves.

**Marking scheme — Paper B practical.** P1: reconciliation counts and sums before and after are the spine (6 of 12); the normalisation must land every copied fact in its determined home, with duplicates resolved explicitly, not by an unexplained `DISTINCT`. P2: populations stated per query (4 of 14); the cross-check query present and its result interpreted — a disagreement correctly diagnosed earns the marks a lucky agreement does not. P3: transaction boundary single and explicit (4); prices from locked rows (3); ascending order (2); classification by SQLSTATE with the transient class bounded-retried (3); both required tests present and meaningful (2). P4: format complete (4); estimates-versus-actuals analysis identifies the first divergent node (4); the ten-times-data sentence reasons from selectivity and buffers, not from adjectives (2). P5: four behaviours demonstrated with evidence (2 each); staleness bounds stated per behaviour (2). As in Paper A, a critical-invariant failure in P3 (negative stock reachable, or a partial placement committable) caps the practical component regardless of other marks.
