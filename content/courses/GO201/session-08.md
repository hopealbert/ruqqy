## Chapter 8 — Transactions in SQL: atomic units of work

**Objectives.** Explain atomicity, consistency, isolation and durability in terms of observable behaviour; write transactions that leave no partial order behind after failure.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### ACID as observable behaviour

- **Atomicity:** the transaction's changes all become visible or none do. There is no observable state "order inserted, stock not decremented".
- **Consistency:** the transaction moves the database from one constraint-satisfying state to another. Constraints (Chapter 3) define what "consistent" means; the transaction mechanism preserves it.
- **Isolation:** concurrent transactions do not see each other's half-finished work, at a strength you choose (Chapter 9 is devoted to the dial).
- **Durability:** once `COMMIT` returns success, the change survives a crash — that is what the write-ahead log buys.

A transaction in PostgreSQL wraps any sequence of statements between `BEGIN` and `COMMIT`; `ROLLBACK` abandons it. A statement error inside a transaction puts it in an aborted state: further statements fail with a "current transaction is aborted" error until you roll back — in full, or to a **savepoint** set earlier with `SAVEPOINT name`, which lets you recover from an expected failure (an optional item rejected by a constraint) without losing the whole unit of work.

#### Where the boundary goes

The transaction boundary belongs around the **business operation**, not around each query. Order placement is: check and decrement stock, insert the order, insert its lines — one operation, one transaction. A boundary per statement gives you four chances to stop halfway. A boundary around a whole user session gives you locks held across human think time (Chapter 9's warning). "One service operation" is the rule you will apply in Go in Chapter 12.

Two habits make transaction scripts safe to run and re-run: check invariants before and after (counts and stock levels as queries, not impressions), and design scripts to be **idempotent at the SQL level** where they are seed or repair scripts — guarded inserts (`ON CONFLICT DO NOTHING`) and existence checks, so a second run converges instead of duplicating.

### Worked example: rollback, observed

Executed as shown against the seeded data — the mouse has stock 1:

```sql
BEGIN;
UPDATE products SET stock = stock - 1 WHERE sku = 'MS-01';
INSERT INTO orders(customer_id, status, total) VALUES (2, 'pending', 29.50);
ROLLBACK;
SELECT stock FROM products WHERE sku = 'MS-01';
```

Real output:

```text
BEGIN
UPDATE 1
INSERT 0 1
ROLLBACK
 stock
-------
     1
(1 row)
```

Both statements succeeded individually; after `ROLLBACK`, the stock is back at 1 and no order exists. Replace `ROLLBACK` with `COMMIT` in the lab and the same statements produce stock 0 and a persisted order — the statements did not change, the unit-of-work boundary decided the outcome. That is atomicity you can see.

### Guided lab

1. Place an order as one transaction: decrement stock, insert order, insert items, commit. Verify all three changes and the invariant "stock plus sold quantity is constant".
2. Inject failures: repeat with a bad product ID in the items insert; repeat with a quantity that violates the stock check. After each, verify that orders, items and stock are **all** unchanged.
3. Use a savepoint: inside one transaction, attempt an optional gift item that violates a constraint; roll back to the savepoint; commit the rest. Verify the order exists without the gift.
4. Run the same script twice; then make it idempotent and run it twice again, showing identical end state.


> ***Guided lab.***
>
> Expected checkpoint: for success, failure and savepoint-recovery runs, you have before-and-after invariant queries proving the database never held a partial order.


### Practice exercises

1. **(Core)** Trace a scripted order that fails on its third of four statements, without a transaction and with one. State the exact database contents in each case.
2. **(Core)** Decide the transaction boundary for: transferring money between two accounts; importing a 10,000-row product file (one transaction? batches? defend); liking a post and incrementing a counter.
3. **(Core)** Write a savepoint-based script that imports order lines, skipping (not aborting on) lines whose product does not exist, and reports how many were skipped.
4. **(Stretch)** Explain why retrying a whole failed transaction can be safe while retrying only its last statement often is not. (Chapter 9 develops this.)

### Deep dive: transactions at boundaries you do not control

Real systems keep offering you transactions of the wrong size. An ORM or repository helper that begins and commits per method call makes multi-step operations impossible to compose — the placement function cannot join a transaction somebody else already closed. The Go answer you will build in Chapter 12 is to make the transaction an explicit value passed into the work (`*sql.Tx`, or an executor interface), never a hidden ambient. The SQL version of the same insight: scripts that must compose should be written as statements a caller can wrap, not as files that begin and commit internally.

Idempotency is the other boundary problem. Networks retry, users double-click, deployment pipelines re-run. A placement operation that can be safely repeated needs a deduplication key the **client** supplies (an idempotency key stored with a unique constraint), so a retry collides with the first attempt's unique key and returns its result instead of creating a second order. The full pattern belongs to GO204's messaging work, but its seed is here: uniqueness constraints are how a database says "this already happened", and a transaction is how the check and the insert become one atomic claim. When you design the capstone's placement API surface in later courses, this paragraph is the reason the request will carry a client-generated key.

Finally, a note on `BEGIN` discipline in interactive sessions: an idle-in-transaction session holds locks and pins snapshots (Chapter 9's costs) while its human thinks. `psql` work follows the same rule as code — short transactions, committed deliberately, never left open over a coffee.

### Extended lab: the savepoint, earned the hard way

(1) In `psql`, begin a transaction, decrement the keyboard's stock by 1, set a savepoint, then attempt to decrement by 50 more. The check constraint rejects the second update — and the transaction enters its aborted state, in which ordinary statements are refused. (2) Recover with `ROLLBACK TO SAVEPOINT` and inspect the stock: the first decrement survives (stock 9 inside the transaction), the rejected one is gone. (3) Commit, and verify from a second session that the keyboard now reads 9. (4) Restore the seed by setting the stock back to 10, and verify. (5) Write the two-paragraph explanation an examiner wants: why the savepoint must be created **before** the risky statement, and why "the error aborted my transaction" and "the savepoint saved my transaction" are the same event viewed from two sides.

**Checkpoint:** you have personally driven a transaction into the aborted state and out of it, and the seed data is byte-identical to its starting state (counts 4/4/3/4, keyboard stock 10).

### Common errors and pitfalls

- **Statement-per-transaction thinking.** Autocommit makes every statement its own transaction; multi-statement invariants need an explicit `BEGIN`.
- **Catching the error and carrying on in an aborted transaction.** After an error, the transaction is unusable until rollback (full or to savepoint). Code that ignores this fails with a confusing secondary error.
- **Long transactions.** Holding a transaction open across user input or external calls holds locks and blocks vacuum. Boundaries are measured in milliseconds-to-seconds, not minutes.

### Session summary

You can define ACID by what an observer sees, place transaction boundaries around business operations, recover from expected failures with savepoints, and prove atomicity with before-and-after invariant checks rather than assertions.


> ***Key points.***
>
> 
> - All-or-nothing is a property of the boundary you draw, not of the statements inside it.
> - After a statement error, roll back — fully, or to a savepoint you set on purpose.
> - Prove invariants with queries before and after, every time.
> 


### Recommended videos

- **How PostgreSQL Lets Readers and Writers Work Together** — Under the Stack — approx 10:30 — https://www.youtube.com/watch?v=PDtNN_52zG4 — The version-and-snapshot model underneath this chapter's commits and rollbacks; watch the isolation segment (3:40) before Chapter 9.
