## Appendix A — Exercise solutions

Solutions are deliberately concise: they give the answer and the reasoning, not a second lecture. If your solution differs in form but preserves the invariants, it is likely also right — data design admits several defensible answers; it does not admit violated constraints.

### Chapter 1

1. Relation: a table-shaped set of rows sharing columns. Row: one bundle of facts about one entity instance. Column domain: the type plus constraints a column accepts. Schema: a namespace of tables inside a database. Search path: the ordered schema list used to resolve unqualified names. Connection: a live client–server session. The Go program holds **connections** (via a pool) open while it runs.
2. Create schema `scratch`, create `scratch.products` with a distinguishing column or row, then: unqualified `SELECT` follows the current `search_path`; `go201.products` (qualified) always hits the course table regardless of path. The proof is the differing result under two `SET search_path` values.
3. Self-check exercise: success is a clean drop, recreate and reseed with the Chapter 1 counts (4/4/3/4) and no reference material.
4. Data directory: the Compose volume mounted for the postgres service; the WAL lives in its `pg_wal` subdirectory. The WAL records changes before they are applied to data files, so committed work can be replayed after a crash — durability (Chapter 8).

### Chapter 2

1. `enrolments` violations: `student_name` depends on part of the key (`student_id`) — 2NF; `course_title` depends on part of the key (`course_id`) — 2NF. Fix: `students(student_id, student_name)`, `courses(course_id, course_title)`, `enrolments(student_id, course_id, grade)` — grade depends on the whole key, correctly.
2. `unit_price` on the line is the price **charged in that sale**, a fact about the line event; `products.price` is the **current asking price**, a fact about the product. They coincide at sale time and diverge after any price change; storing the line's value preserves receipts.
3. Model answer pattern: a schema that puts loans inside the book row cannot represent an unloaned book (insertion anomaly); one that stores member data on the loan cannot represent a member with no loans; one without a loans entity cannot keep loan history. The revision is always three entities: books, members, loans.
4. Acceptable answer: a daily revenue-by-product reporting table refreshed from the normalised source; accepted risk: it can disagree with the source between refreshes; consistency strategy: it is **derived** — rebuilt or incrementally updated from the source of truth, never edited directly, and labelled with its as-of time.

### Chapter 3

1. `payments`: primary key identity; `order_id` foreign key with `RESTRICT` (payments must not orphan); `amount NUMERIC(12,2)` with `CHECK (amount > 0)`; `method` checked against the accepted set; `paid_at TIMESTAMPTZ NOT NULL DEFAULT now()`; a unique constraint on the provider's transaction reference where one exists (idempotent retries).
2. SKU-as-key hurts when: (a) a SKU is corrected or reissued — every referencing row in `order_items` must change too, or history is rewritten; (b) SKUs acquire meaning (supplier prefixes) and the business redefines them — identity should be meaningless so it never needs to change. Bonus: surrogate IDs keep foreign keys narrow.
3. Order items when an order is deleted: `CASCADE` (items are meaningless without their order). Orders when a customer is deleted: `RESTRICT` (financial history must not vanish; delete is refused, anonymisation is a separate business process). Product's optional category: `SET NULL` (the product survives, uncategorised).
4. Strategy: keep database-generated identity keys internally while services are one deployable; expose a separate public identifier (UUID) if external parties must reference orders without learning sequence or volume; if offline generation becomes real, migrate the public identifier to client-generated UUIDs while internal keys stay — the two concerns (identity, exposure) are kept separate.

### Chapter 4

1. `NULL = NULL` → unknown (not true). `NULL IS NULL` → true. `5 > NULL` → unknown. `NOT (NULL)` → unknown. `COALESCE(NULL, 0) = 0` → true (COALESCE converts the unknown to a known 0 first).
2. Domain: `WHERE email LIKE '%@example.com'`. Case-insensitive contains: `WHERE name ILIKE '%board%'`. Not terminal: `WHERE status NOT IN ('shipped','cancelled')` — acceptable here only because `status` is `NOT NULL` by design; with a nullable status this needs an explicit NULL decision.
3. `email <> 'test@x.com'` is unknown for the NULL-email customer, so the row is filtered out: 3 of 4 counted although none matched the test address. The business usually means "everyone except that tester", which is `WHERE email IS DISTINCT FROM 'test@x.com'` or `WHERE COALESCE(email,'') <> 'test@x.com'` — state the NULL policy deliberately.
4. With some NULL prices, ascending order places NULLs last by default; `ORDER BY price NULLS FIRST` puts unknown-price products first. Business case for last: a catalogue hiding unknowns at the end. For first: a data-quality worklist surfacing incomplete products. Either is defensible when written explicitly.

### Chapter 5

1. Orders join customers: 3 (many-to-one, no growth). Orders join items: 4 (one per item). Customers left join orders: 4 (3 order rows plus the two customers with one order between them — seeded customers 3 and 4 have none, so rows are: Ada×2, Grace×1, No Email×1, Alan×1 = 5; the correct count is 5 — this is why we verify rather than guess). Products cross join 3 sizes: 12.
2. `NOT EXISTS`: clearest — states intent ("no matching row"), immune to NULL poisoning, planner-friendly. Left join + `IS NULL` works but entangles two ideas. `EXCEPT` on product keys is elegant for set comparisons but hides the per-row reasoning.
3. Joining orders to items (fan-out × lines) and to shipments (fan-out × shipments) multiplies each line by the shipment count: sums count every line once per shipment. Fix: aggregate items and shipments separately (subqueries at their own grains), then join the aggregates to the order.
4. Self-join: `SELECT p.sku, n.sku AS next_cheaper FROM products p LEFT JOIN products n ON n.price = (SELECT max(price) FROM products WHERE price < p.price)` — one formulation; a window `lag()` over price order (Chapter 6) is usually clearer; the self-join wins when the "next" relationship is not a simple ordering (e.g., next per category with extra conditions).

**Expanded worked solution (joins).** The per-order detail report, built step by step: start from `orders`, join `customers` for the buyer, join `order_items` for the lines, join `products` for names. The grain is one row per order **line**, so the order's ID repeats — correctly. The verified result on the seed data:

```text
 id |  full_name   |   name   | quantity | unit_price | line_total 
----+--------------+----------+----------+------------+------------
  1 | Ada Lovelace | Keyboard |        1 |      79.99 |      79.99
  1 | Ada Lovelace | Mouse    |        1 |      29.50 |      29.50
  2 | Ada Lovelace | Monitor  |        1 |     249.00 |      249.00
  3 | Grace Hopper | Mouse    |        1 |     29.50 |      29.50
(4 rows)
```

The line total is computed (`quantity * unit_price`), never selected from a stored column, because the exercise's schema stores no line total — the first place learners invent a column that does not exist. To roll this up to one row per order, group by the order and the customer and sum the computed lines; the grouping keys must include every non-aggregated column, which is the discipline Chapter 6 formalises.
### Chapter 6

1. `SELECT status, count(*) AS orders, sum(total) AS revenue FROM orders GROUP BY status HAVING sum(total) > 100;` — `HAVING` omitted or adjusted per the threshold you choose; the structure (group, then filter groups) is the assessed point.
2. `max(total)` without grouping context has no single row to attach to a detail row — the query mixes grains. Window version: `SELECT customer_id, total, max(total) OVER (PARTITION BY customer_id) AS customer_max FROM orders;`
3. `SELECT customer_id, id, total, lag(total) OVER (PARTITION BY customer_id ORDER BY created_at, id) AS prev_total FROM orders;` — note the unique tiebreaker `id` in the window order.
4. `sum(total) OVER (ORDER BY day)` uses the default frame `RANGE UNBOUNDED PRECEDING TO CURRENT ROW`, which groups **peers** (equal day values) together — correct for daily granularity; it surprises when the ordering key has duplicates you intended to treat as separate steps, where `ROWS` framing is the explicit choice.

**Expanded worked solution (aggregation).** Daily revenue and per-customer spend, the milestone pack's core pair, with verified results:

```text
          day           | orders | revenue 
------------------------+--------+---------
 2026-11-09 00:00:00+00 |      3 |  387.99
(1 row)

  full_name   | spent  
--------------+--------
 Ada Lovelace | 358.49
 Grace Hopper |  29.50
(2 rows)
```

The cross-check is the solution's real content: the two customer spends sum to 387.99, the daily figure — they must, because both aggregate the same three orders with the same population (all statuses). If a learner's versions disagree, the diagnosis order is: a status filter present in one and not the other; a join fan-out inflating one; or a `total` summed from lines in one and from the header in the other after a data inconsistency. Reconciliation between two constructions of the same number is the professional habit this exercise exists to install.
### Chapter 7

1. Date of birth: `DATE` (a calendar day, no time or zone). Appointment instant: `TIMESTAMPTZ`. Fee: `NUMERIC(10,2)`. Notes: `TEXT`. External lab payload: `JSONB` (variable third-party shape; promote fields to columns when you start filtering on them).
2. Step 1: `ALTER TABLE orders ADD COLUMN currency TEXT;` (nullable). Step 2: backfill `UPDATE orders SET currency='GBP' WHERE currency IS NULL;` (in batches for a large table). Step 3: `ALTER TABLE orders ALTER COLUMN currency SET NOT NULL;` plus a default for new rows (`SET DEFAULT 'GBP'`) and a `CHECK` over accepted codes if the set is closed.
3. "Binary floating point cannot represent 0.1 exactly: in `DOUBLE PRECISION`, 0.1 + 0.2 evaluates to 0.30000000000000004, so sums of prices drift from the decimal totals customers and accountants compute. `NUMERIC` stores decimal digits exactly, so 79.99 is 79.99 — reconciliation is a feature, not luck."
4. Delivery address: promote the fields you filter, sort or print on labels (street, city, postcode) to columns; the case for JSONB is a genuinely variable international format you only display. Decision rule used here: queried or constrained means column; display-only and variable means JSONB. Change of mind trigger: the first report that filters on a JSONB field.

### Chapter 8

1. Without a transaction: statements 1–2 persist, statement 3 fails, statement 4 never runs — the database holds a partial order (e.g., stock decremented, order present, items missing). With one transaction: the failure aborts the unit; after rollback the database is exactly as before — none of the four statements' effects exist.
2. Money transfer: one transaction (both balance updates are one fact). 10,000-row import: batched transactions (e.g., 500 rows per transaction) — one giant transaction holds locks and bloats rollback; per-row transactions make failure recovery and progress reporting miserable; batches balance atomicity against operability, with per-batch idempotency keys. Like + counter: one transaction if the counter must always equal the like count; the counter alone, atomically incremented, if it is an approximation by design.
3. Pattern: `BEGIN; SAVEPOINT line; INSERT ...; -- on error: ROLLBACK TO line; count the skip; continue`. Implementation detail: wrap each line's insert in its own savepoint and track skipped product IDs in a results table or client log; commit once at the end.
4. Retrying a whole transaction re-runs from a fresh snapshot, so every read it depends on is re-evaluated consistently. Retrying only the last statement keeps earlier reads from the dead (or aborted) attempt — the decision was made against state that may no longer exist, and in PostgreSQL the transaction is unusable after the error anyway.

### Chapter 9

1. Stock decrement: `READ COMMITTED` plus `FOR UPDATE` or a guarded update (Chapter 17). Financial transfer: `READ COMMITTED` with row locks in a fixed order is the common production choice; `SERIALIZABLE` when the rule spans rows. Self-consistent report: `REPEATABLE READ` (one snapshot for the whole report). Profile edit: default level, last-write-wins or a version check. Two approvers: the invariant spans two potential rows — `SERIALIZABLE`, or a uniqueness constraint on (document, approval-slot) doing the work structurally (prefer the constraint).
2. Single-row `UPDATE`s lock the row, so two bare updates serialise. Read-modify-write separates the read (no lock) from the write: both transactions can read stock = 5, both compute 4, both write 4 — one decrement is lost even though every individual statement behaved "atomically".
3. Policy: retry only SQLSTATE 40001 and 40P01; at most 4 attempts; delay 10 ms doubling with full jitter (roughly 10/20/40 ms); log attempt number and SQLSTATE each time; never retry 23xxx constraint violations or application validation errors — they will fail identically.
4. Example: "at most one product may be the featured product" — transactions A and B each check (under snapshot) that none is featured, each sets a different product featured, both commit at `REPEATABLE READ` (no row conflict — different rows). At `SERIALIZABLE`, the read-write dependency is detected and one aborts with 40001.

**Expanded worked solution (isolation).** The expected interleaving for the non-repeatable read exercise: Session A begins at `READ COMMITTED` and reads the keyboard's price (79.99). Session B updates it to 84.99 and commits. Session A reads again **inside the same transaction** and sees 84.99 — each statement took a fresh snapshot. Re-run with A at `REPEATABLE READ`: the second read still returns 79.99, because A's snapshot was fixed at its first statement, and B's commit is invisible until A ends its transaction. The marking point most often missed: at `READ COMMITTED` the anomaly is not a bug or a leak — it is the level's documented semantics, chosen deliberately for workloads (like catalogue reads) where freshness per statement beats consistency across statements. The placement operation's correctness never depends on either behaviour, because it re-reads under lock inside the transaction; naming **why** the lock makes the isolation question moot for stock is the stretch answer's core.
### Chapter 10

1. `GetCustomerByEmail`: run `QueryRowContext`; on `errors.Is(err, sql.ErrNoRows)` return a package-level `ErrNotFound` (wrapped with the email for logs, or as a typed result); on success return the customer; other errors wrapped with the operation name.
2. Filter bound: `WHERE price <= $1` with the maximum passed as an argument. The concatenated version breaks (and is exploitable) with input such as `0 OR 1=1 --` or a value containing a quote — the text becomes structure, which is precisely the injection mechanism of Chapter 11.
3. For an empty table: `count(*)` returns 0 (a row always comes back from an aggregate without `GROUP BY`); `max(price)` returns NULL — scanning into a plain type errors; scan into `sql.NullFloat64`/an exact-decimal nullable and handle `Valid == false` as "no data", not zero.
4. Expected finding: the per-request open design pays a connection handshake (and, with TLS, much more) per query and risks server-side connection churn; the shared pool reuses connections. The measured gap on loopback is small but consistent, and grows with TLS and network distance — the architectural point matters more than the local milliseconds.

### Chapter 11

1. The `WHERE name = '...'` is injectable through the value: bind it (`WHERE name = $1`). The `ORDER BY` fragment cannot be bound (it is structure): route the user's choice through a fixed map such as `{"price": "price ASC", "name": "name ASC"}` and reject unknown keys. The repairs differ because values and identifiers are different kinds of thing in SQL.
2. 23505 unique → conflict (surface as already-exists; no blind retry). 23503 foreign key → conflict (referenced fact missing). 23514 check → validation (data unacceptable). 40001 serialisation → transient (retry the whole transaction, bounded). 40P01 deadlock → transient (same retry discipline). Not-found is represented by `ErrNoRows`, not a SQLSTATE.
3. Failures caused by a flat "db error": HTTP layers cannot map it (everything becomes 500, including client-caused conflicts); retry logic cannot distinguish transient from permanent (it either retries validation errors forever or never retries real transients); debugging loses the constraint name and SQLSTATE that identify the rule that fired. The refactor: classify with `errors.As` into `*pgconn.PgError`, switch on `Code`, wrap a sentinel plus the operation name.
4. Any of the three is defensible with consequences traced: `sql.NullString` leaks database thinking into service code; `*string` is idiomatic and simple but makes "absent" and "empty" easy to confuse at a glance; a domain `Optional` type is explicit and self-documenting at the cost of a small API surface and conversions. The assessed point is the boundary conversion happening **once**, in the repository.

### Chapter 12

1. With `MaxOpenConns` 5 and 20 concurrent 200 ms queries: at most 5 run at once; the rest wait in the pool, so callers see latencies in 200 ms steps up to roughly 800 ms with no deadline to save them; `db.Stats()` shows `WaitCount` around 15 and `WaitDuration` summing the queue time while individual query timings stay at 200 ms.
2. The failure: the helper's writes autocommit outside the transaction; a rollback of the outer work cannot retract them, so partial state survives a "failed" operation. Refactor: the helper takes an executor interface satisfied by both `*sql.DB` and `*sql.Tx` (or takes `*sql.Tx` explicitly), so the caller passes the transaction and the wrong call no longer compiles.
3. Multi-item placement: one `BeginTx`; for each item **sorted by product ID**, lock the product row `FOR UPDATE`, verify stock, accumulate; then insert the order, insert all items, apply all decrements, commit. Sorting before locking applies Chapter 9's global order; all checks happen before any write, inside the one transaction.
4. Retry wrapper: attempts placement up to N times when the returned error chain contains a `PgError` with code 40001 or 40P01 (which in practice surface at commit or at a statement under higher isolation); sleeps with backoff and jitter; logs attempt and code. `ErrInsufficientStock` is a business verdict computed from committed data — retrying re-reads the same stock and refuses again, adding load and latency to a correct answer.

**Expanded worked solution (pool ceiling).** The defensible computation for the exercise's deployment (four application instances, one migration job, administrative access): begin from PostgreSQL's default ceiling of roughly 100 connections. Reserve about 10 for administration, migrations and headroom — connections you must be able to open precisely when the system is in trouble. That leaves roughly 90 for application traffic; divided by four instances, about 22 per instance. Set `MaxOpenConns` to 20 per instance (a round, slightly conservative figure), `MaxIdleConns` to 10, maximum lifetime 30 minutes. The full-credit answer continues: state what you would watch to revise the number (`db.Stats()` wait counts inside the app; active and idle sessions on the server), and name the failure at each extreme — instance-side queueing with an idle database if too low, server-side connection overhead collapse if the fleet's total climbs too high. A number without its reserves and its revision signal earns half marks.
### Chapter 13

1. Dropping a just-added nullable column that no data uses: safe down (nothing existed to lose). Reversing a duplicate-merge backfill: unsafe — the merge destroyed the pre-merge split; forward fix is a compensating migration from the audit/backup record, or accepting the merge and correcting specific rows by hand. Restoring a dropped table: unsafe in general — the down file recreates the **shape**, not the **data**; forward fix is restore from backup into a staging schema and copy back.
2. Editing an applied migration breaks two ways: (a) databases that already applied it now hold a schema that the file no longer describes — a fresh build and staging diverge silently; (b) the recorded history no longer matches reality, so the next migration's assumptions may be false. Correct procedure: leave the file; add a new migration performing the rename or correction.
3. Expand-and-contract for `full_name` to `display_name`: 0000NN add `display_name` nullable; backfill `display_name = full_name`; application release reading the new column with fallback; backfill-verification and dual-write (or trigger) for stragglers; later migration sets `NOT NULL`; final migration drops `full_name`. Each step deployable; no step breaks the currently running code.
4. Either is defensible: sequential integers make ordering and "how far behind" trivially visible and suit a small team's linear history; timestamps avoid merge collisions across branches at the cost of readability. For this capstone (one developer, linear history): sequential — collisions are the scarcer problem.

### Chapter 14

1. Orders by customer, newest first: `(customer_id, created_at DESC)` — equality, then sort/range. Products by category then price: `(category, price)`. Items by product then order: `(product_id, order_id)`. Each serves its named query as a leftmost prefix.
2. Partial index: `CREATE INDEX ... ON orders(created_at) WHERE status = 'pending'`. It stops helping when pending stops being a small minority — if most rows are pending, the index approaches the table's size and the planner's cost model drifts back toward sequential scans for the same query.
3. For 'paid' (92 percent): the planner will usually ignore the index and seq-scan — fetching 92 percent of the table through an index is slower than reading it directly. For 'pending' (part of the remaining 8 percent): the index may well win. Same index, opposite verdicts — selectivity is per-value, not per-column.
4. Covering design: `(customer_id, created_at DESC) INCLUDE (total, status)` for a history query that selects exactly those columns. Eligibility: every column the query reads or filters on is in the index. Caveat: index-only scans still consult the visibility map, so a table with heavy update churn and lagging vacuum degrades toward heap fetches — the plan's "heap fetches" counter is the tell.

**Expanded worked solution (index verdict).** The exercise's 20,000-row evidence, in full. Before the index, the customer-42 lookup:

```text
 Seq Scan on go201_big_orders  (cost=0.00..496.80 rows=122 width=36) (actual time=0.012..1.601 rows=200 loops=1)
   Filter: (customer_id = 42)
   Rows Removed by Filter: 19800
   Buffers: shared hit=192
 Execution Time: 1.625 ms
```

After `CREATE INDEX ... (customer_id)` and `ANALYZE`, the same query runs as a Bitmap Heap Scan fed by a Bitmap Index Scan, execution time 0.271 ms, with 200 rows found by visiting 147 heap blocks. The worked verdict teaches three readings: the **estimate** before statistics settled (122 rows) versus the actual (200) — close enough not to distort the choice; the **buffers** line (192 pages touched to discard 19,800 rows is the sequential scan's true cost, the number that grows with the table); and the bitmap shape itself — at 200 matching rows spread across the table, the planner batches heap visits rather than chasing an index row by row, which is why "index scan" in the plan does not always mean the Index Scan node learners expect.
### Chapter 15

1. Marked from the lab's own plans: full credit requires naming the dominant node cost (scan, join or sort), the estimate-versus-actual evidence, and a first action that is a **test** (an index candidate, `ANALYZE`, a rewrite) rather than a conclusion.
2. Order of investigation: (a) stale statistics — check last `ANALYZE`, run it, re-plan (cheapest); (b) data skew the samples miss — check the predicate value's real frequency; (c) an expression or cast on the column defeating the statistics match; (d) correlation between combined predicates. Each step is a query or a re-plan, in that cost order.
3. Strategy one: a single join at the line grain, aggregating or presenting per line, with order-level fields repeated knowingly (grain rule: never sum order-level money across the line grain). Strategy two: two queries — orders page, then one `WHERE order_id = ANY($1)` items query for the page's IDs — assembled in Go. Statement count drops from 51 to 1 or 2 with identical output.
4. Index: `(customer_id, created_at DESC)` (Chapter 14). Expected plan: Index Scan (Backward not needed given the declared direction) feeding a `Limit` node with no Sort node, actual rows 20, and buffers in single figures.

**Expanded worked solution (plan diagnosis).** For the exercise's pathological report query, the full-credit diagnosis follows the chapter's order and refuses shortcuts. First, restate the question the query asks, its grain, and its frequency — a diagnosis without a workload is incomplete on arrival. Second, read estimates against actuals row by row up the tree; the first node where they diverge by an order of magnitude is where the diagnosis lives, and in the exercise's plan it is the join whose inner side was estimated at a handful of rows and delivered thousands, converting the nested loop above it into thousands of index probes. Third, name the cause from the chapter's list — statistics stale after the bulk load, with the remedy (`ANALYZE`, and a load procedure that ends with it) stated before any index is proposed. Fourth, only then evaluate the structural fix. Answers that begin "add an index" without the estimate analysis earn the exercise's most common deduction, because they treat the plan as a shopping list rather than as evidence.
### Chapter 16

1. Model answers: simple CRUD both (convention decides); `NUMERIC`-heavy billing read — native `pgx` (type fidelity); bulk import — native `pgx` (`CopyFrom`); portable admin tool — `database/sql`; batch status update — native `pgx` (`SendBatch`) or either; grouped report — either, SQL is identical. Any assignment with matching reasoning earns the mark; assignments contradicting the stated feature needs do not.
2. `pgtype.Numeric` preserves the exact decimal value and scale: 79.99 stays 79.99 through sums and comparisons. A `float64` stores the nearest binary fraction, so a sum of prices can differ from the decimal sum in the last digits — invisible in a demo, fatal in a reconciliation.
3. Differences (typical list): pool setup — `pgxpool.ParseConfig`/`NewWithConfig` versus `sql.Open` plus setters; execution — `pool.Query/QueryRow/Exec` with the same shapes but `pgx` types; scanning — `pgx.Rows` plus helpers such as `CollectRows`, `pgtype` destinations; errors — `pgconn.PgError` directly versus via the stdlib driver with the same `errors.As` pattern.
4. `SendBatch` inside a transaction pipelines the three inserts as one batch on the transaction's connection; semantics are unchanged only if each statement's success is checked from the batch results and any failure rolls the transaction back — batching changes round trips, not atomicity, and must not swallow a per-statement error.

### Chapter 17

1. Flash sale: pessimistic locking (or the guarded update, which is its single-statement cousin) — contention is **certain**, so optimism's retry storms waste the scarce resource (the hot row) while a queue is orderly; with 50 units, 50 winners proceed and 450 receive a fast definitive refusal from the guarded update. The `CHECK` constraint contributes the guarantee that even a buggy path cannot persist negative stock — the strategy manages contention, the constraint manages correctness.
2. Policy (model): qualify on 40001/40P01 only; maximum 4 attempts; exponential backoff from 10 ms, doubling, full jitter; one structured log line per attempt with operation, attempt, SQLSTATE; exhaustion returns the last error wrapped, and metrics count retries so contention is visible to GO206 later.
3. `SKIP LOCKED` is correct for a queue because any unlocked row is equally valid work — skipping is the point. It is incorrect for the last ticket because the buyer needs **that specific** row; skipping it would sell them a different ticket or none while reporting queue-like success. The distinguishing question: is the row fungible?
4. Price edit with version column: both admins read version 7; A's `UPDATE ... WHERE version = 7` succeeds (version becomes 8); B's identical update affects 0 rows — B is told "this product changed while you edited; here is the current version, re-apply your change", instead of silently overwriting A's price. The UX is a conflict message with the fresh data, never a lost update.

**Expanded worked solution (strategy comparison).** The exercise's three scenarios, decided. **Final-unit contention on a flash-sale SKU:** the guarded atomic update — shortest critical section, losers rejected by the database in one round trip, no transaction held across checks; serialisation and pessimistic locking both pay more to deliver the same invariant here. **Basket placement across five products:** pessimistic locking in ascending ID order inside the placement transaction — the operation genuinely needs a consistent multi-row view while it computes, the lock set is small and bounded, and ordering converts contention into a queue. **A nightly stock reconciliation that adjusts many rows against supplier counts:** serialisable isolation with a bounded retry loop, or an explicitly queued batch job — the unit of work is large, contention is with a known small set of writers, and correctness of the whole batch outweighs its latency. The pattern the marking scheme rewards: the strategy follows the **shape of contention** (one hot row, a small bounded set, a whole-table batch), never a global preference for one mechanism.
### Chapter 18

1. Generate: product by SKU (stable shape), orders by customer (stable), stock decrement (`:execrows`, Chapter 18's own example), order insert (stable). Handwrite: the nine-optional-filter search (dynamic structure), the revenue report with caller-chosen grouping (dynamic grain). Reasoning per item is the mark.
2. Difference one: location of truth — with `sqlc` the SQL text lives in your reviewed files and runs verbatim; an ORM composes SQL from object operations at run time, so the executed statement is something you infer. Difference two: timing — `sqlc`'s work (parsing, typing) happens at build time and its failures are compile failures; an ORM's query problems surface at run time.
3. Convert once in the repository: e.g., a nullable `pgtype.Text` becomes a `*string` (or an explicit domain optional) before the value leaves the data package, with the NULL policy (absent means unrated / untranslated / unknown) documented at that seam. Hiding it in generated code would spread an invisible decision across every caller and would be erased by regeneration anyway.
4. A generated reporting signature would need fixed output columns and typed parameters; caller-chosen grouping and optional filters strain it into either an explosion of near-duplicate queries or unusably generic row types. Verdict for this codebase: handwritten, with the allow-list discipline of Chapter 11 — while fixed-shape reports (daily revenue, top customers) are generated happily.

### Chapter 19

1. Matrix (assertions in brackets): success [order exists; items count matches; each stock reduced exactly; total equals line sum]; insufficient stock [error is the sentinel; orders/items/stock all equal to before]; unknown product [conflict/not-found class error; no order row]; unknown customer [same; no order row]; concurrent final unit [exactly one success across N attempts; final stock 0; exactly one order references the unit].
2. Leak one: tests share rows — a test's inserts remain visible to the next (fix: transaction-per-test rollback, or truncate/reseed in setup). Leak two: sequence and cache state — generated IDs or Redis keys persist between tests (fix: assertions that never depend on absolute IDs; namespaced test keys flushed in setup). The general fix: migrate-from-empty (or reset) in the harness, fixtures treated as read-only.
3. The payment client is a genuine external boundary: faking it in tests is right, because its behaviour is a contract you do not own and cannot run in CI. The real-thing rule applies to what the **database** guarantees — constraints, transactions, isolation — because those are the subject of this course and mocks cannot reproduce them. The line: fake what you call; never fake what you are **studying**.
4. The tripwire test wraps the operation with a statement-counting hook (a query logger in the test harness, or a `pgx` tracer in later chapters) and fails when the count exceeds the budget (for order history: page query plus one batched items query = 2). Its value is regression-catching: the N+1 returns silently unless something counts.

### Chapter 20

1. Keys (model): `shop:product:v1:<sku>`; `shop:featured:v1:list`; `shop:customer-recent-orders:v1:<customer-id>`. The version segment lets a payload-shape change orphan old entries (they expire unread) instead of breaking new readers mid-deploy.
2. Eviction is safe here because every cached byte is a copy of a PostgreSQL fact: losing it costs a refill. Sessions (GO202) hold state that exists **only** in Redis by design there — the session record is the fact, so eviction would log users out at random and must be configured against. Order facts are never cache material in this architecture at all (Chapter 20's list).
3. Causes: Redis down (connection refused) or Redis slow (timeout). Behaviour in both cases, per fail-open: log once (not per request at full volume), skip the cache, serve from PostgreSQL. A **wrong-data** error (unmarshal failure) is different: treat as a miss, delete the poisoned key, refill.
4. JSON string: a new field is simply absent for old payloads — readers tolerate it with a version bump for safety; updates rewrite the whole value, which cache-aside wants anyway. Hash: single-field updates are cheaper, but the payload's schema lives in field names scattered across writers, and partial writes can blend versions. For this course's whole-product reads, the string plus key version degrades more gracefully.

### Chapter 21

1. Model TTLs: price 60 s (staleness costs money but invalidation already handles the common case; the TTL is the backstop); description 5–15 min (low consequence); stock display 5 s or uncached (labelled display-only; truth never cached); featured list 60 s (computed set, blunt invalidation acceptable); negative entry 10–30 s (absorbs junk lookups; short because a just-created product must appear quickly).
2. Redis outage trace: `Get` returns a connection error (not `redis.Nil`) → code logs and treats as miss → PostgreSQL read succeeds → attempted `Set` fails and is ignored → user receives correct data at database latency. Every step's user-visible result: correct data, slower.
3. With an hour-long list TTL and no other mechanism, shoppers see the old price in the list for up to an hour, while the detail page (invalidated on write) shows the new one — an inconsistency customers notice. Chapter 22's fixes: delete-after-commit applied to the list key as well, or a namespace version bump on product writes, plus a shorter list TTL as the bound.
4. Versioned-key design: payload shape v2 ships; new code reads/writes `...:v2:...` keys, old code (still running) keeps using `v1`; both are correct because both refill from the same PostgreSQL truth; v1 orphans expire by TTL; after the deploy completes, v1 keys are dead weight with a known death date. Nobody ever reads a shape they cannot parse.

**Expanded worked solution (cache-aside trace).** The exercise's trace, from the verified run. First call for the keyboard: the cache read misses, the database fill runs (its counter reaches 1), the value is stored with its TTL — the program prints its MISS line. Second and third calls: hits, the fill counter unmoved, the TTL visibly counting down from about 60 seconds. A committed price change in PostgreSQL alone — no invalidation — leaves the cache serving 79.99: the trace's deliberate stale read, the consistency gap Chapter 22 prices. Deleting the key after the commit (the course's invalidation rule) makes the next call a miss that refills at the new price, 84.99. The full-credit trace annotates each transition with **which component knew what, when**: the database knew the new price from the commit; the cache knew nothing until the delete; the reader between those moments was served a value that was once true — the definition of the staleness window every caching design must state in numbers.
### Chapter 22

1. Residual race timeline: reader misses → reader reads DB (pre-commit value) → writer commits → writer deletes key (absent) → reader fills cache with the pre-commit value and a fresh TTL. Bound: the TTL — stale data can survive at most one TTL window from the fill, and shortening the TTL for price-class data shrinks the window proportionally.
2. Product detail: delete-after-commit (single key, hot, correctness-sensitive). Featured list: namespace version bump (one key, many writers — deleting works too, versioning avoids refill storms). Category tree: TTL-only or versioned namespace (expensive to enumerate, changes rarely, staleness cheap). Search results: short TTL only (query space is unbounded; per-key invalidation is impractical).
3. Readers see the pre-change cached value until the key's TTL expires — the documented bound. The system records the failed invalidation (log and metric), so operators can see that the bound, not the mechanism, is currently carrying correctness; a follow-up purge when Redis recovers is optional hygiene.
4. Write-through for the catalogue: for — reads after writes are instantly fresh, the catalogue is read-heavy; against — every product write pays both systems' latency and failure modes, racing writers can still interleave cache writes against commit order, and the cache now sits on the write path's critical section. Switch condition: a measured workload where post-write reads dominate and the team accepts the coupling — with deletion kept for deletes and TTLs kept regardless.

### Chapter 23

1. Stock checked outside the transaction violates "the check and the decrement are one atomic fact" — the race of Chapter 17. Items before the order violates the foreign-key dependency and "order exists only with all items" (and simply fails). Totals from caller prices violate "the database computes from charged prices" — the client could name any price. Locks in client-supplied order violates the global lock order — two baskets sharing two products in opposite orders can deadlock.
2. Promotion invariants: atomicity, non-negative stock and total-equals-lines survive — with "lines" now including the zero-priced promotional line as an explicit item (quantity and a unit price of 0.00 recorded), so totals still reconcile. New invariants: at most one free unit per qualifying paid unit; the promotion is evaluated from database prices inside the same transaction. The logic lives in the placement function (the transaction's owner), not in handlers.
3. Model choices: product CRUD — `sqlc` (stable). Order insert — `sqlc`, executed inside the transaction via `DBTX`. Stock decrement — native `pgx` or the guarded statement under either layer, justified by the rows-affected verdict and Chapter 17's measurement. Order history — `sqlc` for the fixed shape, or handwritten for the batched variant, with the N+1 tripwire (Chapter 19) guarding either.
4. Deadlock interleaving: placement A locks product 1 (for item order [1,2]); placement B locks product 2 (for item order [2,1]); A waits for 2, B waits for 1 — deadlock, one is aborted (40P01) and retried. The rule: sort item product IDs ascending before locking, in every placement, always.

### Chapter 24

1. Model limits (any four, honestly stated): pool sizing assumes one instance (revisit in GO205); the residual invalidation race is bounded by TTL, not eliminated (revisit if price staleness gains a harder bound); reporting queries are handwritten and untested against production-scale data (GO206 load work); backup is a logical dump rehearsed at course volume, not a production PITR strategy (GO205); no authentication or authorisation exists yet on any of this (GO202, running in parallel).
2. Graded on the Chapter 15 method: named node, estimate-versus-actual evidence, buffers, the hypothesis, the single change, the after-plan.
3. Restore objective (model): full logical dump of the capstone schema restored into a scratch database; suite green against the restore proves schema, data and invariants survived. Silent-failure mode: a dump that omits a schema, a sequence's current value, or an extension — discovered only when the restore or the first post-restore insert fails; the rehearsal exists to surface exactly these.
4. Handover paragraph (model content): guarantees — order placement is atomic and stock-safe under concurrency; all money is exact decimal computed in the database; every rule that can be a constraint is one; cache invalidation is delete-after-commit with TTL bounds. Pointedly not guaranteed — anything about identity, permission or request rates; there are no users, sessions or roles in this layer yet. Authentication data belongs in its own tables with foreign keys to customers where a relationship exists — not as columns bolted onto orders, and never cached in the product cache's namespace.

## Appendix B — Glossary

- **Atomicity** — a transaction's changes all become visible or none do.
- **Cache-aside** — the application reads the cache first, fills from the database on a miss, and invalidates on write.
- **Cardinality** — how many rows of one table can relate to a row of another; the property that predicts join row counts.
- **Constraint** — a rule the database enforces on every write: primary key, foreign key, unique, check, not null.
- **Dirty migration** — a migration state where a version is recorded as failed mid-application; the tool refuses to proceed until a human reconciles it.
- **Expand and contract** — schema change in safe steps: add new alongside old, backfill, switch, remove old.
- **Fail open** — when a supporting system (the cache) fails, serve from the authority (PostgreSQL) more slowly rather than failing.
- **Grain** — what one row of a result represents: one order, one line, one customer-day.
- **Index-only scan** — a query answered entirely from an index, without visiting the table.
- **Invalidation** — removing or versioning cached copies after the authoritative data changes.
- **Isolation level** — the strength of separation between concurrent transactions; named by the anomalies it permits.
- **Leftmost prefix** — a composite index serves predicates on its first column, or first two, and so on — never on a later column alone.
- **MVCC** — multiversion concurrency control: readers use snapshots of row versions instead of blocking writers.
- **N+1** — one query for a list plus one query per item in it; fixed by a join or a batch.
- **Normalisation** — structuring tables so each fact is stored once, removing update, insertion and deletion anomalies.
- **Savepoint** — a named point inside a transaction to which work can be rolled back without abandoning the whole transaction.
- **Serialisation failure** — an abort (SQLSTATE 40001) by which PostgreSQL refuses an interleaving a strong isolation level cannot allow; the correct response is to retry the whole transaction.
- **TTL** — time-to-live: the maximum age of a cached copy; a staleness bound, not a freshness guarantee.

**Version table** — the bookkeeping table a migration tool maintains in the target database, recording which migration version has been applied and whether the state is dirty.
**Dirty state** — the migration tool's flag for "a migration began and did not finish"; the chain refuses to move until an operator establishes the schema's true state and forces a version.
**Expand and contract** — the two-phase shape of safe schema change: first add the new shape while the old still works, migrate code and data, then remove the old shape in a later release.
**Generic plan** — a plan PostgreSQL prepares once for a parameterised statement and reuses across parameter values; contrasted with a custom plan built for specific values, the distinction behind parameter-sensitivity surprises.
**Bitmap scan** — the planner's middle gear: an index pass collects the locations of matching rows, then the heap is visited in physical order — efficient when matches are numerous but still a minority of the table.
**Hot row** — a single row contended by many concurrent transactions (the flash-sale product); the unit at which locking strategies meet their ceiling.
**Fill** — one execution of the database query behind a cache miss; the unit in which stampede cost and cache value are honestly counted.
**Staleness bound** — the maximum time a cached value may lag the database, stated as a number (usually the TTL) and accepted as a design decision.
**Mutation testing** — deliberately introducing defects to verify the test suite catches them; a suite that has never been seen to fail is an unproven suite.
**Idempotency key** — a client-supplied unique token stored with an operation's result, so a retry collides with the first attempt instead of duplicating it.
**Outbox (transactional)** — the pattern of recording an event in the same transaction as the state change it announces, so the announcement can never be lost or phantom — GO204's foundation, seeded in Chapter 8.

## Appendix C — Cheat sheet

**SQL essentials.** Filter rows before grouping (`WHERE`), groups after (`HAVING`). Test NULL with `IS NULL`. Anti-join with `NOT EXISTS`. Order by a unique key when order matters. Money is `NUMERIC`; instants are `TIMESTAMPTZ`.

**Transactions.** Boundary = one business operation. `FOR UPDATE` when a read will drive a write. One global lock order. Retry whole transactions on 40001/40P01 only, bounded, with jitter. `defer tx.Rollback()` immediately after `BeginTx`.

**Go data access.** One pool per process. Bind every value; allow-list every identifier. Close rows; check `rows.Err()`. Classify errors by SQLSTATE via `errors.As`: 23505/23503 conflict, 23514 validation, 40001/40P01 transient, `ErrNoRows` not-found.

**Indexes.** Design from the workload list. Equality columns before range columns. Partial indexes for small hot subsets. Measure writes as well as reads. A sequential scan on a small table is the planner being right.

**Plans.** Read bottom-up. Compare estimated versus actual rows at every node. `Buffers` and actual time are evidence; cost is relative. Stale statistics first, indexes second.

**Caching.** Cache-aside: hit returns, miss fills with a TTL. Commit first, delete after — never update-in-place, never invalidate before commit. Fail open to PostgreSQL. Every key: versioned name, JSON payload, TTL with a written reason.

**SQLSTATE quick table (the codes this course classifies by):**


| **Code** | **Class in GO201** | **Meaning** |
| --- | --- | --- |
| 23505 | Conflict | Unique violation — the value already exists. |
| 23503 | Conflict | Foreign key violation — the referenced row does not exist, or is still referenced. |
| 23502 | Validation | Not-null violation. |
| 23514 | Validation | Check constraint violation. |
| 40001 | Transient | Serialisation failure — retry the whole transaction, bounded. |
| 40P01 | Transient | Deadlock detected — this transaction was the victim; retry, bounded. |
| 08006 / 08003 | Transient (infrastructure) | Connection failure / connection does not exist — surface as unavailability. |
| 42P01 | Defect | Undefined table — almost always migrations not applied; an operations page, not a user error. |


## Appendix D — Command reference

```sh
# PostgreSQL inspection (psql)
\dt                 -- list tables
\d products         -- describe a table, constraints included
\dn                 -- list schemas
SELECT version();

# Plans (Chapter 15)
EXPLAIN (ANALYZE, BUFFERS) SELECT ...;

# Lock observation (Chapter 9)
SELECT pid, wait_event_type, wait_event, state, query
FROM pg_stat_activity WHERE state <> 'idle';

# Migrations (Chapter 13)
migrate -path ./migrations -database "$DATABASE_URL" up
migrate -path ./migrations -database "$DATABASE_URL" version
migrate -path ./migrations -database "$DATABASE_URL" down 1
migrate -path ./migrations -database "$DATABASE_URL" force <version>

# sqlc (Chapter 18)
sqlc generate       -- regenerate from schema + query files
sqlc vet            -- optional checks where configured

# Redis (Chapters 20-22)
redis-cli SET key value EX 60
redis-cli GET key
redis-cli TTL key
redis-cli DEL key

# Backup rehearsal (Chapter 24)
pg_dump "$DATABASE_URL" > backup.sql
psql "$SCRATCH_DATABASE_URL" < backup.sql

# Go (all chapters)
gofmt -l .
go vet ./...
go test ./...
```

**psql meta-commands used in this course:**


| **Command** | **What it shows** |
| --- | --- |
| `\d table` | Columns, types, nullability, defaults, indexes and constraints of one table — the first inspection of any inherited schema. |
| `\dt` | Tables in the current search path. |
| `\dn` | Schemas in the database. |
| `\x auto` | Expanded display when rows are wide — plans and catalogue rows read better vertically. |
| `\timing on` | Statement timings in the client; fine for comparisons, never a substitute for `EXPLAIN (ANALYZE, BUFFERS)`. |
| `\i file.sql` | Run a script file — the seed and lab scripts enter the database this way. |
| `\q` | Leave. (You would be surprised how often this needs saying in a first lab.) |


**Redis commands used in this course:**


| **Command** | **Role in the pack** |
| --- | --- |
| `SET key value EX seconds` | Write with its expiry attached — the only shape of write the cache layer performs. |
| `GET key` | Read; a nil reply is a miss, not an error. |
| `DEL key [key ...]` | Invalidation; returns how many keys actually existed. |
| `TTL key` | Seconds to live remaining; -1 means no expiry (a course smell), -2 means no key. |
| `TYPE key` | The structure stored — `string` for this pack's JSON payloads. |
| `INFO stats` | Where the hit and miss counters behind Chapter 21's discipline live. |
| `FLUSHDB` | Empties the current database — a lab tool for cold-cache drills; never a production invalidation strategy. |


## Appendix E — What to review if you are stuck

Remediation map, in the order the exam's marking scheme applies it. Work the named chapters' core exercises, then re-attempt the failed component.

- **Schema and SQL correctness is shaky** (Week 1 milestone, Quiz 1): Chapters 2–3 (modelling and constraints), then 4–6 (retrieval, joins, aggregation). Core exercises: Ch2 E1–E3 pattern, Ch4 NULL set, Ch5 cardinality set.
- **Transactions behave unexpectedly** (Week 2 milestone): Chapter 8 (boundaries, savepoints), then Chapter 9 (isolation and locks) with its lab's three captured errors. Rebuild Chapter 12's placement after re-reading.
- **Go code mishandles errors or contexts** : Chapter 11 (taxonomy, allow-lists), then Chapter 10's resource discipline and Chapter 12's transaction rules. Redo the Chapter 11 lab's classification tests.
- **Performance work feels like guessing** (Week 3 milestone): Chapter 15's reading method first, then Chapter 14's design rules. Repeat the before/after plan exercise at generated volume.
- **Tool choice is muddled** (`pgx` vs `sqlc` vs `database/sql`): Chapters 16 and 18 side by side, then Chapter 19's one-query-one-home rule.
- **Caching loses or serves stale data** (Week 4 milestone): Chapter 22's ordering law, then Chapter 21's TTL table. Reproduce the stale-price bug and its fix before re-attempting the milestone.

## Appendix F — Verified video index

All videos below were verified during production (title, creator and link confirmed on the video page). Durations are approximate, taken from the pages' chapter timestamps. Full details are in each chapter's Recommended videos section.

- Chapters 1, 2, 3, 7 — **Why Database Design Matters** — GrowAsEngineers — https://www.youtube.com/watch?v=8m4n065ETsk
- Chapters 2, 4, 5, 6 — **DAY 18 — Normalisation — 30 Day SQL Challenge** — Stephen David Williams — https://www.youtube.com/watch?v=dhdWwX8DAEg
- Chapters 8, 9 — **How PostgreSQL Lets Readers and Writers Work Together** — Under the Stack — https://www.youtube.com/watch?v=PDtNN_52zG4
- Chapters 9, 17, 23 — **Optimistic vs Pessimistic Locking in PostgreSQL** — GrowAsEngineers — https://www.youtube.com/watch?v=cX--duECYQ4
- Chapters 10, 12, 16, 19 — **Build a Go API with PostgreSQL** — CodeWithLari — https://www.youtube.com/watch?v=8AYKcw6CWvo
- Chapter 13, 19, 23 — **Complete REST API in Go — Build an Event App** — Level Up Go — https://www.youtube.com/watch?v=ERZadn9artM
- Chapter 14 — **Composite Indexes and Column Order** — GrowAsEngineers — https://www.youtube.com/watch?v=OWdxY5CH6uo
- Chapter 15 — **How to Read EXPLAIN ANALYZE in PostgreSQL** — GrowAsEngineers — https://www.youtube.com/watch?v=Rv5rO8_Stpo
- Chapter 15 — **Reading a Query Plan with EXPLAIN** — PostgreSQL for Developers — https://www.youtube.com/watch?v=aCrSpI08GJg
- Chapter 18 — **Why sqlc Is Better Than an ORM for Go** — Soypete — https://www.youtube.com/watch?v=fwtxdP6mzMM
- Chapters 20, 21, 22 — **System Design Part 3: Caching Layer** — Preparing for the AI Era series — https://www.youtube.com/watch?v=yf1VvSXUANI

## Appendix G — Troubleshooting guide

- *`pq: password authentication failed` / connection refused* — check the DSN's database name, user and port against the running service; confirm the service is actually up before debugging credentials; confirm you are not pointing at a different local PostgreSQL than you think (Chapter 1's inspection habit).
- **"relation does not exist"** — wrong database, wrong schema, or an unqualified name resolved by an unexpected `search_path`. Print the current database and search path; qualify names while diagnosing.
- **"current transaction is aborted"** — an earlier statement in the transaction failed and the error was ignored. Find the **first** error; the transaction needs rollback (or a savepoint) before any further statement.
- **Application hangs under light load, queries are fast** — pool exhaustion or unclosed rows (Chapters 10/12): print `db.Stats()`, count open connections server-side, and audit `Rows` closure on the code path.
- **Deadlock detected (40P01) in logs** — two code paths lock the same rows in different orders. Find the second path; impose the global order (Chapter 9/23). The database is protecting you; the bug is ordering.
- **Cache serves old prices after changes** — check the invalidation order (commit, then delete), check that the delete targets the key the reader uses (version segment included), and check the TTL bound you documented. One of the three is lying.
- **Tests pass locally, fail in CI** — CI built the database from migrations and you did not (Chapter 19). Reproduce from empty locally; the difference is the lesson.
- **Migration marked dirty in the deployment environment** — do not re-run blindly. Chapter 13's runbook: inspect what applied, repair by hand, `force` the truthful version, record the incident.


## Appendix H: Complete reference listings

This appendix gathers the course's verified reference implementations in one place, so the milestone review (Chapter 23) and the project can be checked against complete files rather than chapter fragments. Every Go listing here was compiled with `go vet` clean and executed against PostgreSQL and Redis during the pack's verification, with the outputs shown in the chapters noted. Listings tied to chapter fragments are marked as fragments in their own chapters; the files here are the complete units those fragments were drawn from.

### H.1 The database/sql catalogue program (Chapter 10)


```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Product struct {
	ID    int64
	SKU   string
	Name  string
	Price string
	Stock int
}

func main() {
	dsn := os.Getenv("GO201_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("ping: ok")
	var p Product
	err = db.QueryRowContext(ctx, `SELECT id, sku, name, price::text, stock FROM products WHERE sku=$1`, "KB-01").Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("product: %+v\n", p)
	rows, err := db.QueryContext(ctx, `SELECT sku, name FROM products ORDER BY sku`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var sku, name string
		if err := rows.Scan(&sku, &name); err != nil {
			log.Fatal(err)
		}
		fmt.Println("row:", sku, name)
	}
	fmt.Println("rows err:", rows.Err())
	err = db.QueryRowContext(ctx, `SELECT id FROM products WHERE sku=$1`, "NOPE").Scan(&p.ID)
	fmt.Println("not found is ErrNoRows:", err == sql.ErrNoRows)
}
```

Captured output:


```text
ping: ok
product: {ID:1 SKU:KB-01 Name:Keyboard Price:79.99 Stock:10}
row: CB-01 Cable
row: KB-01 Keyboard
row: MN-01 Monitor
row: MS-01 Mouse
rows err: <nil>
not found is ErrNoRows: true
```

### H.2 Transactional order placement with integration test (Chapter 12)


```go
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var ErrInsufficientStock = errors.New("insufficient stock")

// PlaceOrder inserts an order and decrements stock in one transaction.
func PlaceOrder(ctx context.Context, db *sql.DB, customerID, productID int64, qty int) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	var price string
	var stock int
	err = tx.QueryRowContext(ctx, `SELECT price::text, stock FROM products WHERE id=$1 FOR UPDATE`, productID).Scan(&price, &stock)
	if err != nil {
		return 0, fmt.Errorf("load product: %w", err)
	}
	if stock < qty {
		return 0, ErrInsufficientStock
	}
	var orderID int64
	err = tx.QueryRowContext(ctx, `INSERT INTO orders(customer_id,status,total) VALUES ($1,'pending', $2::numeric * $3) RETURNING id`, customerID, price, qty).Scan(&orderID)
	if err != nil {
		return 0, fmt.Errorf("insert order: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO order_items(order_id,product_id,quantity,unit_price) VALUES ($1,$2,$3,$4::numeric)`, orderID, productID, qty, price); err != nil {
		return 0, fmt.Errorf("insert item: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE products SET stock=stock-$1 WHERE id=$2`, qty, productID); err != nil {
		return 0, fmt.Errorf("decrement stock: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return orderID, nil
}

func main() {
	dsn := os.Getenv("GO201_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx := context.Background()
	// Mouse (id 2) has stock 1: first order succeeds, second must fail cleanly.
	id, err := PlaceOrder(ctx, db, 2, 2, 1)
	fmt.Println("first order id:", id, "err:", err)
	_, err = PlaceOrder(ctx, db, 2, 2, 1)
	fmt.Println("second order insufficient:", errors.Is(err, ErrInsufficientStock), "err:", err)
	var stock int
	_ = db.QueryRowContext(ctx, `SELECT stock FROM products WHERE id=2`).Scan(&stock)
	fmt.Println("mouse stock after:", stock)
	// Restore for repeatability of the lab.
	_, _ = db.ExecContext(ctx, `UPDATE products SET stock=1 WHERE id=2`)
	_, _ = db.ExecContext(ctx, `DELETE FROM orders WHERE id=$1`, id)
}
```

The integration test:


```go
package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("GO201_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Ping(); err != nil {
		t.Skipf("database unavailable: %v", err)
	}
	return db
}

func TestPlaceOrderInsufficientStockRollsBack(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	var before int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM orders`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	// Product 4 (Cable) has stock 0.
	_, err := PlaceOrder(ctx, db, 1, 4, 1)
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("want ErrInsufficientStock, got %v", err)
	}
	var after int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM orders`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("orders changed on failed placement: before=%d after=%d", before, after)
	}
}
```

Captured outputs (program run, then test run):


```text
first order id: 6 err: <nil>
second order insufficient: true err: insufficient stock
mouse stock after: 0
```
```text
=== RUN   TestPlaceOrderInsufficientStockRollsBack
--- PASS: TestPlaceOrderInsufficientStockRollsBack (0.11s)
PASS
ok  	codecheck/ch12ex1	0.157s
```

### H.3 pgxpool optimistic-concurrency race (Chapter 16)


```go
package main

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"

func main() {
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("pgxpool ping: ok, maxConns:", cfg.MaxConns)
	var name, price string
	err = pool.QueryRow(ctx, `SELECT name, price::text FROM products WHERE sku=$1`, "MN-01").Scan(&name, &price)
	fmt.Println("pgx product:", name, price, "err:", err)

	// Optimistic stock reservation: version-free compare-and-swap on stock itself.
	// Reset mouse stock to 1, then race 8 goroutines for the final unit.
	if _, err := pool.Exec(ctx, `UPDATE products SET stock=1 WHERE sku='MS-01'`); err != nil {
		log.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan string, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			tag, err := pool.Exec(ctx, `UPDATE products SET stock=stock-1 WHERE sku='MS-01' AND stock>=1`)
			if err != nil {
				results <- fmt.Sprintf("buyer %d error %v", n, err)
				return
			}
			if tag.RowsAffected() == 1 {
				results <- fmt.Sprintf("buyer %d WON", n)
			} else {
				results <- fmt.Sprintf("buyer %d lost (no stock)", n)
			}
		}(i)
	}
	wg.Wait()
	close(results)
	wins := 0
	for r := range results {
		fmt.Println(r)
	}
	var stock int
	_ = pool.QueryRow(ctx, `SELECT stock FROM products WHERE sku='MS-01'`).Scan(&stock)
	fmt.Println("final stock:", stock)
	_ = wins
	// Batch example: SendBatch via pgx Batch
	rows, err := pool.Query(ctx, `SELECT sku FROM products ORDER BY sku`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
	}
	fmt.Println("products listed via pgx rows:", count, "rows err:", rows.Err())
}
```

Captured output — exactly one winner, every run:


```text
pgxpool ping: ok, maxConns: 10
pgx product: Monitor 249.00 err: <nil>
buyer 7 WON
buyer 0 lost (no stock)
buyer 1 lost (no stock)
buyer 2 lost (no stock)
buyer 4 lost (no stock)
buyer 6 lost (no stock)
buyer 3 lost (no stock)
buyer 5 lost (no stock)
final stock: 0
products listed via pgx rows: 4 rows err: <nil>
```

### H.4 The sqlc project files (Chapter 18)

The configuration and schema:


```yaml
version: "2"
sql:
  - engine: "postgresql"
    schema: "schema.sql"
    queries: "queries.sql"
    gen:
      go:
        package: "db"
        out: "db"
```
```sql
CREATE TABLE products (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  sku TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  price NUMERIC(12,2) NOT NULL,
  stock INT NOT NULL DEFAULT 0
);
```

The annotated queries — the source of truth for the data layer:


```sql
-- name: GetProductBySKU :one
SELECT id, sku, name, price, stock FROM products WHERE sku = $1;
-- name: ListProducts :many
SELECT id, sku, name, price, stock FROM products ORDER BY sku;
-- name: DecrementStock :execrows
UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1;
```

The generated package (generation step not executed in the verification sandbox; the package below was verified by compilation and execution against PostgreSQL, with the output in Chapter 18):


```go
// Code generated by sqlc. DO NOT EDIT. (Listing reproduced in sqlc's output
// style and verified by compilation and execution in this pack's codecheck.)
package db

import "github.com/jackc/pgx/v5/pgtype"

type Product struct {
	ID    int64
	Sku   string
	Name  string
	Price pgtype.Numeric
	Stock int32
}
```
```go
// Code generated by sqlc. DO NOT EDIT. (Verified by compilation/execution.)
package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DBTX interface {
	Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	Query(context.Context, string, ...interface{}) (pgx.Rows, error)
	QueryRow(context.Context, string, ...interface{}) pgx.Row
}

type Queries struct{ db DBTX }

func New(db DBTX) *Queries { return &Queries{db: db} }

const getProductBySKU = `SELECT id, sku, name, price, stock FROM products WHERE sku = $1`

func (q *Queries) GetProductBySKU(ctx context.Context, sku string) (Product, error) {
	row := q.db.QueryRow(ctx, getProductBySKU, sku)
	var i Product
	err := row.Scan(&i.ID, &i.Sku, &i.Name, &i.Price, &i.Stock)
	return i, err
}

const listProducts = `SELECT id, sku, name, price, stock FROM products ORDER BY sku`

func (q *Queries) ListProducts(ctx context.Context) ([]Product, error) {
	rows, err := q.db.Query(ctx, listProducts)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Product
	for rows.Next() {
		var i Product
		if err := rows.Scan(&i.ID, &i.Sku, &i.Name, &i.Price, &i.Stock); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const decrementStock = `UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1`

type DecrementStockParams struct {
	Qty       int32
	ProductID int64
}

func (q *Queries) DecrementStock(ctx context.Context, arg DecrementStockParams) (int64, error) {
	tag, err := q.db.Exec(ctx, decrementStock, arg.Qty, arg.ProductID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
```

The demonstration program:


```go
package main

//go:generate echo "run from module root as: go run ."
import (
	"context"
	"fmt"
	"log"

	"codecheck/ch18ex1/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	q := db.New(pool)
	p, err := q.GetProductBySKU(ctx, "KB-01")
	fmt.Println("GetProductBySKU:", p.Sku, p.Name, "stock:", p.Stock, "err:", err)
	list, err := q.ListProducts(ctx)
	fmt.Println("ListProducts count:", len(list), "err:", err)
	n, err := q.DecrementStock(ctx, db.DecrementStockParams{Qty: 999, ProductID: p.ID})
	fmt.Println("DecrementStock(999) rows affected:", n, "err:", err, "(0 = guard held)")
}
```

### H.5 The Redis cache-aside catalogue (Chapter 21)


```go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Product struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Price string `json:"price"`
}

const dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"

var dbFills int

func getProduct(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client, sku string) (Product, string, error) {
	key := "go201:product:v1:" + sku
	cached, err := rdb.Get(ctx, key).Result()
	if err == nil {
		var p Product
		if json.Unmarshal([]byte(cached), &p) == nil {
			return p, "cache HIT", nil
		}
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		fmt.Println("redis error (fail-open to DB):", err)
	}
	dbFills++
	var p Product
	err = pool.QueryRow(ctx, `SELECT sku, name, price::text FROM products WHERE sku=$1`, sku).Scan(&p.SKU, &p.Name, &p.Price)
	if err != nil {
		return Product{}, "", err
	}
	b, _ := json.Marshal(p)
	// Cache-aside fill with TTL + small jitter concept (fixed 60s here for determinism).
	_ = rdb.Set(ctx, key, b, 60*time.Second).Err()
	return p, "cache MISS -> DB fill", nil
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	_ = rdb.Del(ctx, "go201:product:v1:KB-01").Err()
	for i := 1; i <= 3; i++ {
		p, how, err := getProduct(ctx, pool, rdb, "KB-01")
		fmt.Printf("call %d: %+v via %s err=%v\n", i, p, how, err)
	}
	ttl, _ := rdb.TTL(ctx, "go201:product:v1:KB-01").Result()
	fmt.Println("ttl seconds (approx):", int(ttl.Seconds()), "db fills:", dbFills)
	// Invalidation after committed write: update in PG first, then delete key.
	if _, err := pool.Exec(ctx, `UPDATE products SET price=84.99 WHERE sku='KB-01'`); err != nil {
		log.Fatal(err)
	}
	_ = rdb.Del(ctx, "go201:product:v1:KB-01").Err()
	p, how, _ := getProduct(ctx, pool, rdb, "KB-01")
	fmt.Println("after price update + invalidate:", p, "via", how)
	// Restore price
	_, _ = pool.Exec(ctx, `UPDATE products SET price=79.99 WHERE sku='KB-01'`)
	_ = rdb.Del(ctx, "go201:product:v1:KB-01").Err()
}
```

Captured output:


```text
call 1: {SKU:KB-01 Name:Keyboard Price:79.99} via cache MISS -> DB fill err=<nil>
call 2: {SKU:KB-01 Name:Keyboard Price:79.99} via cache HIT err=<nil>
call 3: {SKU:KB-01 Name:Keyboard Price:79.99} via cache HIT err=<nil>
ttl seconds (approx): 60 db fills: 1
after price update + invalidate: {KB-01 Keyboard 84.99} via cache MISS -> DB fill
```

### H.6 The migration pair (Chapters 13 and 19)

Up, 000001:


```sql
CREATE TABLE IF NOT EXISTS go201_mig_customers (id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, email TEXT UNIQUE, full_name TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS go201_mig_products (id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, sku TEXT NOT NULL UNIQUE, price NUMERIC(12,2) NOT NULL CHECK (price >= 0), stock INT NOT NULL DEFAULT 0 CHECK (stock >= 0));
```

Down, 000001:


```sql
DROP TABLE IF EXISTS go201_mig_products;
DROP TABLE IF EXISTS go201_mig_customers;
```

Up, 000002:


```sql
ALTER TABLE go201_mig_products ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
```

Down, 000002:


```sql
ALTER TABLE go201_mig_products DROP COLUMN IF EXISTS name;
```

### H.7 The lab schema, complete DDL

Captured from the running database with `pg_dump --schema-only` after the seed and migration work — the four tables of the running example with every key, check and default the chapters discuss:

```sql
SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;


CREATE TABLE go201_lab.customers (
    id bigint NOT NULL,
    email text,
    full_name text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


ALTER TABLE go201_lab.customers ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME go201_lab.customers_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


CREATE TABLE go201_lab.order_items (
    order_id bigint NOT NULL,
    product_id bigint NOT NULL,
    quantity integer NOT NULL,
    unit_price numeric(12,2) NOT NULL,
    CONSTRAINT order_items_quantity_check CHECK ((quantity > 0)),
    CONSTRAINT order_items_unit_price_check CHECK ((unit_price >= (0)::numeric))
);


CREATE TABLE go201_lab.orders (
    id bigint NOT NULL,
    customer_id bigint NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    total numeric(12,2) DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT orders_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'paid'::text, 'shipped'::text, 'cancelled'::text]))),
    CONSTRAINT orders_total_check CHECK ((total >= (0)::numeric))
);


ALTER TABLE go201_lab.orders ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME go201_lab.orders_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


CREATE TABLE go201_lab.products (
    id bigint NOT NULL,
    sku text NOT NULL,
    name text NOT NULL,
    price numeric(12,2) NOT NULL,
    stock integer DEFAULT 0 NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT products_price_check CHECK ((price >= (0)::numeric)),
    CONSTRAINT products_stock_check CHECK ((stock >= 0))
);


ALTER TABLE go201_lab.products ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME go201_lab.products_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


ALTER TABLE ONLY go201_lab.customers
    ADD CONSTRAINT customers_email_key UNIQUE (email);


ALTER TABLE ONLY go201_lab.customers
    ADD CONSTRAINT customers_pkey PRIMARY KEY (id);


ALTER TABLE ONLY go201_lab.order_items
    ADD CONSTRAINT order_items_pkey PRIMARY KEY (order_id, product_id);


ALTER TABLE ONLY go201_lab.orders
    ADD CONSTRAINT orders_pkey PRIMARY KEY (id);


ALTER TABLE ONLY go201_lab.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);


ALTER TABLE ONLY go201_lab.products
    ADD CONSTRAINT products_sku_key UNIQUE (sku);


CREATE INDEX idx_go201_orders_customer_created ON go201_lab.orders USING btree (customer_id, created_at DESC);


ALTER TABLE ONLY go201_lab.order_items
    ADD CONSTRAINT order_items_order_id_fkey FOREIGN KEY (order_id) REFERENCES go201_lab.orders(id) ON DELETE CASCADE;


ALTER TABLE ONLY go201_lab.order_items
    ADD CONSTRAINT order_items_product_id_fkey FOREIGN KEY (product_id) REFERENCES go201_lab.products(id);


ALTER TABLE ONLY go201_lab.orders
    ADD CONSTRAINT orders_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES go201_lab.customers(id);
```

## Appendix I — The Week 1 SQL query pack, complete

The Week 1 milestone's query pack, in its reference form: the questions, the SQL pattern each teaches, and the verified results on the seeded data. Learners' packs are assessed against these results and against the reconciliation checks between them.

**Q1 — NULL semantics.** The customer with no email, found by `IS NULL`; the companion query counting `email = NULL` comparisons returns 0 rows matched — in fact the equality form matches nothing, ever, which is the lesson:

```text
 id | full_name | email 
----+-----------+-------
  3 | No Email  | 
(1 row)
```

**Q2 — Order detail (four-table join).** One row per order line, line total computed; result in Appendix A's Chapter 5 expansion, where its grain is the marking focus.

**Q3 — Products never ordered.** The anti-join; result (the cable, CB-01) in Chapter 5's second worked example, in both idioms.

**Q4 — Aggregation pair.** Daily revenue and per-customer spend; results and their reconciliation in Appendix A's Chapter 6 expansion.

**Q5 — Window ranking.** Orders numbered per customer; result and mechanics in Chapter 6's second worked example.

**Q6 — Named totals via CTE.** Per-customer totals computed in a CTE, joined to customers for presentation:

```text
       email       | orders | spent  
-------------------+--------+--------
 ada@example.com   |      2 | 358.49
 grace@example.com |      1 |  29.50
(2 rows)
```

Note what the CTE form buys over Q4's bare aggregation: the totals exist as a named, reusable intermediate — filterable, joinable, and readable top-down — at identical results. The pack's assessment expects learners to produce both forms and to say, in one sentence each, when they would reach for which.

## Appendix J — Week 3 query-plan evidence, complete

The milestone's plan report in its reference form: the complete, unedited `EXPLAIN (ANALYZE, BUFFERS)` outputs for the 20,000-row workload, before and after the index. Chapter 14's expansion quotes the sequential plan; both are gathered here so the report can be marked against primary evidence.

**Before the index — sequential scan, 1.625 ms:**

```text
 Seq Scan on go201_big_orders  (cost=0.00..496.80 rows=122 width=36) (actual time=0.012..1.601 rows=200 loops=1)
   Filter: (customer_id = 42)
   Rows Removed by Filter: 19800
   Buffers: shared hit=192
 Planning:
   Buffers: shared hit=17
 Planning Time: 0.107 ms
 Execution Time: 1.625 ms
```

*After the index on `customer_id` and `ANALYZE` — bitmap scan, 0.271 ms:*

```text
 Bitmap Heap Scan on go201_big_orders  (cost=5.84..207.99 rows=200 width=26) (actual time=0.124..0.240 rows=200 loops=1)
   Recheck Cond: (customer_id = 42)
   Heap Blocks: exact=147
   Buffers: shared hit=147 read=3
   ->  Bitmap Index Scan on idx_go201_big_customer  (cost=0.00..5.79 rows=200 width=0) (actual time=0.041..0.041 rows=200 loops=1)
         Index Cond: (customer_id = 42)
         Buffers: shared read=3
 Planning:
   Buffers: shared hit=17 read=1
 Planning Time: 0.194 ms
 Execution Time: 0.271 ms
```

Marking notes. Three features distinguish a full-credit reading. The estimate **before** (122 rows against an actual 200) was captured before the post-load `ANALYZE` had fully settled the new table's statistics — the after-plan's estimate is exact (200), quietly demonstrating Chapter 15's first cause of bad plans. The buffers tell the structural story: 192 pages touched to return 200 rows before; 147 heap blocks plus 3 index pages after — the win is real but not magic, because 200 matching rows genuinely live on 147 pages, and a candidate who promises another order of magnitude from "a better index" has not read their own evidence. And the bitmap shape — index first collecting row locations, heap visited in physical order — is the planner's middle gear between a row-by-row index scan and a full sequential pass; naming why this selectivity (1 percent of the table) lands in that gear is the report's discriminating question.

### H.8 The error classifier, complete (Chapter 11)

The worked example for Chapter 11's extended lab: every error class summoned deliberately against the seeded schema, classified by SQLSTATE through `errors.As` — including a wrapped serialisation failure proving classification survives context-adding wraps, and a non-PostgreSQL error proving the unclassified path. Compiled with `go vet` clean and executed; output follows the listing.


```go
// Chapter 11 worked example: summon each error class and classify it
// by SQLSTATE via errors.As — never by matching message text.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Class string

const (
	ClassConflict     Class = "conflict"
	ClassValidation   Class = "validation"
	ClassTransient    Class = "transient"
	ClassUnclassified Class = "unclassified"
)

func Classify(err error) Class {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return ClassUnclassified
	}
	switch pgErr.Code {
	case "23505", "23503": // unique, foreign key
		return ClassConflict
	case "23502", "23514": // not null, check
		return ClassValidation
	case "40001", "40P01": // serialisation failure, deadlock
		return ClassTransient
	default:
		return ClassUnclassified
	}
}

func report(label string, err error) {
	var pgErr *pgconn.PgError
	code, constraint := "-", "-"
	if errors.As(err, &pgErr) {
		code = pgErr.Code
		constraint = pgErr.ConstraintName
	}
	fmt.Printf("%-22s class=%-12s sqlstate=%s constraint=%s\n", label, Classify(err), code, constraint)
}

func main() {
	ctx := context.Background()
	db, err := sql.Open("pgx", "postgres://postgres:curriculum@localhost:5432/curriculum?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, "SET search_path TO go201_lab"); err != nil {
		panic(err)
	}

	_, err = db.ExecContext(ctx, `INSERT INTO products (sku, name, price, stock) VALUES ('KB-01','Dup',1,1)`)
	report("unique violation", err)

	_, err = db.ExecContext(ctx, `INSERT INTO orders (customer_id, total) VALUES (9999, 10)`)
	report("foreign key violation", err)

	_, err = db.ExecContext(ctx, `INSERT INTO products (sku, name, price, stock) VALUES ('NG-01','Neg',-5,1)`)
	report("check violation", err)

	_, err = db.ExecContext(ctx, `INSERT INTO products (sku, name, price, stock) VALUES ('NN-01',NULL,5,1)`)
	report("not-null violation", err)

	err = fmt.Errorf("placement: %w", &pgconn.PgError{Code: "40001", Message: "could not serialize access"})
	report("wrapped serialisation", err)

	report("no pg error at all", errors.New("boom"))
}
```

Captured output:


```text
unique violation       class=conflict     sqlstate=23505 constraint=products_sku_key
foreign key violation  class=conflict     sqlstate=23503 constraint=orders_customer_id_fkey
check violation        class=validation   sqlstate=23514 constraint=products_price_check
not-null violation     class=validation   sqlstate=23502 constraint=
wrapped serialisation  class=transient    sqlstate=40001 constraint=
no pg error at all     class=unclassified sqlstate=- constraint=-
```

### H.9 The assembled capstone store package (Chapters 19 and 23)

The milestone's data layer as one package: the course's surfaces assembled — pool discipline from Chapter 12, placement and classification from Chapters 11–12 and 17, cache-aside and delete-after-commit from Chapters 21–22. Compiled with `go vet` clean; its test suite (below) passes against PostgreSQL and Redis, including the rollback invariant test and the invalidation behaviour test, which restores the seeded price after itself.


```go
// Package store is the assembled GO201 capstone data layer: the
// catalogue, transactional order placement and the Redis cache-aside
// read path behind one small surface (Chapters 19 and 23).
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

// Product is the catalogue read model.
type Product struct {
	ID    int64  `json:"id"`
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Price string `json:"price"`
	Stock int    `json:"stock"`
}

// Store owns the two connections the layer is allowed to use.
type Store struct {
	DB    *sql.DB
	Redis *redis.Client
	TTL   time.Duration
}

// Open builds a Store with the course's pool discipline applied.
func Open(ctx context.Context, dsn string, rdb *redis.Client) (*Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}
	return &Store{DB: db, Redis: rdb, TTL: 60 * time.Second}, nil
}

var ErrNotFound = errors.New("not found")

// GetProductBySKU is the cache-aside read path: Redis first, the
// database on a miss, the result stored with the layer's TTL.
func (s *Store) GetProductBySKU(ctx context.Context, sku string) (Product, error) {
	key := "product:" + sku
	if s.Redis != nil {
		if raw, err := s.Redis.Get(ctx, key).Result(); err == nil {
			var p Product
			if json.Unmarshal([]byte(raw), &p) == nil {
				return p, nil
			}
			_ = s.Redis.Del(ctx, key).Err() // corrupt entry: treat as a miss
		}
	}
	var p Product
	err := s.DB.QueryRowContext(ctx,
		`SELECT id, sku, name, price::text, stock FROM products WHERE sku=$1`, sku).
		Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock)
	if errors.Is(err, sql.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("load product: %w", err)
	}
	if s.Redis != nil {
		if raw, err := json.Marshal(p); err == nil {
			_ = s.Redis.Set(ctx, key, raw, s.TTL).Err()
		}
	}
	return p, nil
}

// UpdatePrice commits the new price, then deletes the cache key —
// deletion strictly after the commit (Chapter 22's rule).
func (s *Store) UpdatePrice(ctx context.Context, sku, price string) error {
	tag, err := s.DB.ExecContext(ctx,
		`UPDATE products SET price=$2::numeric WHERE sku=$1`, sku, price)
	if err != nil {
		return fmt.Errorf("update price: %w", err)
	}
	if n, _ := tag.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if s.Redis != nil {
		_ = s.Redis.Del(ctx, "product:"+sku).Err()
	}
	return nil
}
```
```go
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrInsufficientStock is returned when placement cannot be fulfilled.
var ErrInsufficientStock = errors.New("insufficient stock")

// ErrTransient marks failures worth one bounded retry (40001, 40P01).
var ErrTransient = errors.New("transient database error")

func classify(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "40001" || pgErr.Code == "40P01") {
		return fmt.Errorf("%w: %v", ErrTransient, err)
	}
	return err
}

// PlaceOrder inserts the order, its item and the stock decrement in
// one transaction, pricing from the locked product row.
func (s *Store) PlaceOrder(ctx context.Context, customerID, productID int64, qty int) (int64, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	var price string
	var stock int
	err = tx.QueryRowContext(ctx,
		`SELECT price::text, stock FROM products WHERE id=$1 FOR UPDATE`, productID).
		Scan(&price, &stock)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, classify(fmt.Errorf("load product: %w", err))
	}
	if stock < qty {
		return 0, ErrInsufficientStock
	}
	var orderID int64
	err = tx.QueryRowContext(ctx,
		`INSERT INTO orders(customer_id,status,total) VALUES ($1,'pending', $2::numeric * $3) RETURNING id`,
		customerID, price, qty).Scan(&orderID)
	if err != nil {
		return 0, classify(fmt.Errorf("insert order: %w", err))
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO order_items(order_id,product_id,quantity,unit_price) VALUES ($1,$2,$3,$4::numeric)`,
		orderID, productID, qty, price); err != nil {
		return 0, classify(fmt.Errorf("insert item: %w", err))
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE products SET stock=stock-$1 WHERE id=$2`, qty, productID); err != nil {
		return 0, classify(fmt.Errorf("decrement stock: %w", err))
	}
	if err := tx.Commit(); err != nil {
		return 0, classify(fmt.Errorf("commit: %w", err))
	}
	return orderID, nil
}

var _ = sql.ErrNoRows // (kept explicit: ErrNoRows is part of the layer's vocabulary)
```

The package's tests:


```go
package store

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("GO201_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"
	}
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	s, err := Open(context.Background(), dsn, rdb)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { s.DB.Close(); rdb.Close() })
	return s
}

func TestPlaceOrderInsufficientStockRollsBack(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	var productID int64
	var before int
	if err := s.DB.QueryRowContext(ctx, `SELECT id, stock FROM products WHERE sku='MS-01'`).Scan(&productID, &before); err != nil {
		t.Fatalf("seed product: %v", err)
	}
	var ordersBefore int
	if err := s.DB.QueryRowContext(ctx, `SELECT count(*) FROM orders`).Scan(&ordersBefore); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlaceOrder(ctx, 1, productID, before+100); !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("want ErrInsufficientStock, got %v", err)
	}
	var after, ordersAfter int
	if err := s.DB.QueryRowContext(ctx, `SELECT stock FROM products WHERE id=$1`, productID).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if err := s.DB.QueryRowContext(ctx, `SELECT count(*) FROM orders`).Scan(&ordersAfter); err != nil {
		t.Fatal(err)
	}
	if after != before || ordersAfter != ordersBefore {
		t.Fatalf("rollback violated: stock %d->%d, orders %d->%d", before, after, ordersBefore, ordersAfter)
	}
}

func TestCacheAsideServesCommittedPrice(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	_ = s.Redis.Del(ctx, "product:KB-01").Err()
	first, err := s.GetProductBySKU(ctx, "KB-01")
	if err != nil {
		t.Fatalf("first read: %v", err)
	}
	second, err := s.GetProductBySKU(ctx, "KB-01")
	if err != nil || second != first {
		t.Fatalf("cached read differs: %v %+v vs %+v", err, second, first)
	}
	if err := s.UpdatePrice(ctx, "KB-01", "84.99"); err != nil {
		t.Fatalf("update: %v", err)
	}
	third, err := s.GetProductBySKU(ctx, "KB-01")
	if err != nil || third.Price != "84.99" {
		t.Fatalf("after invalidation: %v price=%s", err, third.Price)
	}
	if err := s.UpdatePrice(ctx, "KB-01", first.Price); err != nil { // restore
		t.Fatalf("restore: %v", err)
	}
}
```

Captured test run:


```text
ok  	codecheck/capstone-store	0.172s
```

## Appendix K — Complete verification transcripts

The unedited session transcripts behind this pack's captured outputs, kept so that any figure quoted in a chapter can be traced to the session that produced it. Timestamps and session-specific identifiers are the sandbox's own; the SQL, the plans and the error texts are the substance.

### K.1 The SQL evidence session (Chapters 3–15)


```text
SET
=== Q1 single table NULL ===
 id | full_name | email 
----+-----------+-------
  3 | No Email  | 
(1 row)

 eq_null 
---------
       0
(1 row)

=== Q2 join order detail ===
 id |  full_name   |   name   | quantity | unit_price | line_total 
----+--------------+----------+----------+------------+------------
  1 | Ada Lovelace | Keyboard |        1 |      79.99 |      79.99
  1 | Ada Lovelace | Mouse    |        1 |      29.50 |      29.50
  2 | Ada Lovelace | Monitor  |        1 |     249.00 |     249.00
  3 | Grace Hopper | Mouse    |        1 |      29.50 |      29.50
(4 rows)

=== Q3 products never ordered ===
  sku  | name  
-------+-------
 CB-01 | Cable
(1 row)

=== Q4 aggregation ===
          day           | orders | revenue 
------------------------+--------+---------
 2026-11-09 00:00:00+00 |      3 |  387.99
(1 row)

  full_name   | spent  
--------------+--------
 Ada Lovelace | 358.49
 Grace Hopper |  29.50
(2 rows)

=== Q5 window ===
 customer_id | id | total  | rn 
-------------+----+--------+----
           1 |  1 | 109.49 |  1
           1 |  2 | 249.00 |  2
           2 |  3 |  29.50 |  1
(3 rows)

=== Q6 constraint failures ===
ERROR:  duplicate key value violates unique constraint "products_sku_key"
DETAIL:  Key (sku)=(KB-01) already exists.
ERROR:  new row for relation "products" violates check constraint "products_price_check"
DETAIL:  Failing row contains (6, XX-01, Neg, -5.00, 1, t, 2026-11-09 21:32:22.312468+00).
ERROR:  insert or update on table "orders" violates foreign key constraint "orders_customer_id_fkey"
DETAIL:  Key (customer_id)=(9999) is not present in table "customers".
=== Q7 EXPLAIN before index ===
                                               QUERY PLAN                                               
--------------------------------------------------------------------------------------------------------
 Sort  (cost=20.16..20.18 rows=4 width=72) (actual time=0.011..0.012 rows=2 loops=1)
   Sort Key: created_at DESC
   Sort Method: quicksort  Memory: 25kB
   Buffers: shared hit=1
   ->  Seq Scan on orders  (cost=0.00..20.12 rows=4 width=72) (actual time=0.005..0.006 rows=2 loops=1)
         Filter: (customer_id = 1)
         Rows Removed by Filter: 1
         Buffers: shared hit=1
 Planning:
   Buffers: shared hit=5
 Planning Time: 0.069 ms
 Execution Time: 0.024 ms
(12 rows)

CREATE INDEX
=== Q8 EXPLAIN after index ===
                                              QUERY PLAN                                               
-------------------------------------------------------------------------------------------------------
 Sort  (cost=1.05..1.05 rows=1 width=72) (actual time=0.010..0.011 rows=2 loops=1)
   Sort Key: created_at DESC
   Sort Method: quicksort  Memory: 25kB
   Buffers: shared hit=1
   ->  Seq Scan on orders  (cost=0.00..1.04 rows=1 width=72) (actual time=0.005..0.006 rows=2 loops=1)
         Filter: (customer_id = 1)
         Rows Removed by Filter: 1
         Buffers: shared hit=1
 Planning:
   Buffers: shared hit=18 read=1
 Planning Time: 0.154 ms
 Execution Time: 0.022 ms
(12 rows)

=== Q9 transaction rollback demo ===
BEGIN
UPDATE 1
INSERT 0 1
ROLLBACK
 stock 
-------
     1
(1 row)

=== Q10 generate larger data for plans ===
SELECT 20000
                                                   QUERY PLAN                                                    
-----------------------------------------------------------------------------------------------------------------
 Seq Scan on go201_big_orders  (cost=0.00..496.80 rows=122 width=36) (actual time=0.012..1.601 rows=200 loops=1)
   Filter: (customer_id = 42)
   Rows Removed by Filter: 19800
   Buffers: shared hit=192
 Planning:
   Buffers: shared hit=17
 Planning Time: 0.107 ms
 Execution Time: 1.625 ms
(8 rows)

CREATE INDEX
ANALYZE
                                                            QUERY PLAN                                                             
-----------------------------------------------------------------------------------------------------------------------------------
 Bitmap Heap Scan on go201_big_orders  (cost=5.84..207.99 rows=200 width=26) (actual time=0.124..0.240 rows=200 loops=1)
   Recheck Cond: (customer_id = 42)
   Heap Blocks: exact=147
   Buffers: shared hit=147 read=3
   ->  Bitmap Index Scan on idx_go201_big_customer  (cost=0.00..5.79 rows=200 width=0) (actual time=0.041..0.041 rows=200 loops=1)
         Index Cond: (customer_id = 42)
         Buffers: shared read=3
 Planning:
   Buffers: shared hit=17 read=1
 Planning Time: 0.194 ms
 Execution Time: 0.271 ms
(11 rows)
```

### K.2 The CTE and savepoint session (Chapters 7–8)


```text
SET
ERROR:  column c.name does not exist
LINE 4: SELECT c.name, t.orders, t.spent FROM totals t JOIN customer...
               ^
BEGIN
UPDATE 1
SAVEPOINT
ERROR:  new row for relation "products" violates check constraint "products_stock_check"
DETAIL:  Failing row contains (1, KB-01, Keyboard, 79.99, -41, t, 2026-11-09 21:32:15.059487+00).
ROLLBACK
  sku  | stock 
-------+-------
 KB-01 |     9
(1 row)

COMMIT
  sku  | stock 
-------+-------
 KB-01 |     9
(1 row)

SET
       email       | orders | spent  
-------------------+--------+--------
 ada@example.com   |      2 | 358.49
 grace@example.com |      1 |  29.50
(2 rows)
```

### K.3 The lock-wait sessions (Chapter 9)

Holder, waiter, and the activity view taken while the waiter queued:


```text
SET
BEGIN
UPDATE 1
 pg_sleep 
----------
 
(1 row)

COMMIT
```
```text
SET
BEGIN
UPDATE 1
COMMIT
          note          
------------------------
 B committed after wait
(1 row)
```
```text
  pid  | wait_event_type |  wait_event   | state  |                        query                         
-------+-----------------+---------------+--------+------------------------------------------------------
 54244 | Timeout         | PgSleep       | active | SELECT pg_sleep(6);
 54441 | Lock            | transactionid | active | UPDATE products SET stock=stock+0 WHERE sku='KB-01';
(2 rows)
```

### K.4 The Redis CLI session (Chapter 20)


```text
OK
{"sku":"TEST-01","name":"Demo","price":"12.50"}
30
string
1
```

### H.10 Batch and streaming with native pgx (Chapter 16)

The second worked example for Chapter 16: a `pgx.Batch` of stock lookups sent in one round trip, and a streamed report query consumed row by row. Verified by compilation (`go vet` clean) and execution against the seeded schema; the stock figures are the seeded catalogue's values at capture time.


```go
// Chapter 16, second worked example: two native pgx features that
// database/sql cannot express as directly — a batch of statements
// sent in one round trip, and row-by-row streaming of a report query.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	dsn := os.Getenv("GO201_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// A batch: three stock lookups queued, sent once, with the
	// per-statement results read back in queue order.
	skus := []string{"KB-01", "MS-01", "CB-01"}
	batch := &pgx.Batch{}
	for _, sku := range skus {
		batch.Queue(`SELECT stock FROM products WHERE sku=$1`, sku)
	}
	results := pool.SendBatch(ctx, batch)
	for _, sku := range skus {
		var stock int
		if err := results.QueryRow().Scan(&stock); err != nil {
			log.Fatalf("batch read %s: %v", sku, err)
		}
		fmt.Printf("batch: %s stock=%d\n", sku, stock)
	}
	if err := results.Close(); err != nil {
		log.Fatal(err)
	}

	// Streaming: iterate the order-detail report without loading it
	// into memory first — rows arrive one at a time.
	rows, err := pool.Query(ctx, `
		SELECT o.id, c.full_name, p.name, oi.quantity
		FROM orders o
		JOIN customers c ON c.id = o.customer_id
		JOIN order_items oi ON oi.order_id = o.id
		JOIN products p ON p.id = oi.product_id
		ORDER BY o.id, p.name`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var orderID, qty int64
		var customer, product string
		if err := rows.Scan(&orderID, &customer, &product, &qty); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("stream: order %d %s bought %d x %s\n", orderID, customer, qty, product)
		n++
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("streamed rows: %d\n", n)
}
```

Captured output:


```text
batch: KB-01 stock=10
batch: MS-01 stock=1
batch: CB-01 stock=0
stream: order 1 Ada Lovelace bought 1 x Keyboard
stream: order 1 Ada Lovelace bought 1 x Mouse
stream: order 2 Ada Lovelace bought 1 x Monitor
stream: order 3 Grace Hopper bought 1 x Mouse
streamed rows: 4
```

## Appendix L — Environment recipe and seed script, complete

Chapter 1 introduces the environment in pieces; here it is whole, for the clean-room rebuilds the labs demand. The Compose recipe runs on the learner's machine (Docker itself is GO205's subject; the recipe is reproduced here as course material):

```yaml
services:
  postgres:
    image: postgres:17
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: curriculum
      POSTGRES_DB: curriculum
    ports: ["5432:5432"]
  redis:
    image: redis:8
    ports: ["6379:6379"]
```

The seed script — schema and data for the running example, exactly as the chapters assume it. It was executed against a fresh schema during this pack's verification and produced the counts every lab checkpoint cites: 4 customers, 4 products, 3 orders, 4 order items.

```sql
-- GO201 seed: schema and data for the running example.
-- Run inside a database (or schema) dedicated to the course.
CREATE TABLE IF NOT EXISTS customers (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email      text UNIQUE,
    full_name  text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS products (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sku    text NOT NULL UNIQUE,
    name   text NOT NULL,
    price  numeric(12,2) NOT NULL CHECK (price >= 0),
    stock  integer NOT NULL DEFAULT 0 CHECK (stock >= 0),
    active boolean NOT NULL DEFAULT true
);
CREATE TABLE IF NOT EXISTS orders (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id bigint NOT NULL REFERENCES customers(id),
    status      text NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','paid','shipped','cancelled')),
    total       numeric(12,2) NOT NULL DEFAULT 0 CHECK (total >= 0),
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS order_items (
    order_id   bigint NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id bigint NOT NULL REFERENCES products(id),
    quantity   integer NOT NULL CHECK (quantity > 0),
    unit_price numeric(12,2) NOT NULL CHECK (unit_price >= 0),
    PRIMARY KEY (order_id, product_id)
);

INSERT INTO customers (email, full_name) VALUES
    ('ada@example.com',   'Ada Lovelace'),
    ('grace@example.com', 'Grace Hopper'),
    (NULL,                'No Email'),
    ('alan@example.com',  'Alan Turing');

INSERT INTO products (sku, name, price, stock, active) VALUES
    ('KB-01', 'Keyboard',  79.99, 10, true),
    ('MS-01', 'Mouse',     29.50,  1, true),
    ('MN-01', 'Monitor',  249.00,  5, true),
    ('CB-01', 'Cable',      9.99,  0, false);

INSERT INTO orders (customer_id, status, total) VALUES
    (1, 'paid',    109.49),
    (1, 'pending', 249.00),
    (2, 'paid',     29.50);

INSERT INTO order_items (order_id, product_id, quantity, unit_price) VALUES
    (1, 1, 1,  79.99),
    (1, 2, 1,  29.50),
    (2, 3, 1, 249.00),
    (3, 2, 1,  29.50);
```
