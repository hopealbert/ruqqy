## Chapter 23 — Capstone build I: schema, migrations, and transactional order placement

**Objectives.** Consolidate the course techniques into the mandatory GO201 capstone milestone; implement order placement as one protected database transaction.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### The milestone, stated exactly

The GO201 milestone of the Semester 2 capstone (e-commerce order system) is: **schema, migrations, transactional order placement, and Redis cache**. This chapter delivers the first three; Chapter 24 completes the cache integration and the review. Everything was rehearsed in pieces — the schema in Weeks 1–2, migrations in Chapter 13, transactions in Chapters 8, 9 and 12, stock safety in Chapter 17. Consolidation is not repetition: it is where the pieces' seams get tested (does the migration chain produce the schema the placement code expects? do the generated queries and the transactional path agree on types? do the indexes from Chapter 14 exist in the migration history, not just in your scratch database?).

#### Invariant review before code

Write the invariants down before touching the implementation; they are the acceptance tests in prose:

- An order exists only with all of its items, or not at all.
- Stock never goes negative; the total sold of a product never exceeds what was available.
- An order's total equals the sum of its lines at the prices charged, computed by the database.
- Every referenced customer and product exists (foreign keys), and every price is exact decimal.
- A failed placement — any failure, at any statement — leaves the database exactly as it was.

Tool selection per operation, from the course's decision rules: `sqlc` for stable CRUD and order inserts (compile-checked), native `pgx` where the placement transaction benefits from its transaction API and typed numerics, `database/sql` knowledge as the foundation both stand on. Status is modelled as a checked text value (no premature workflow machinery), identifiers and timestamps are database-generated, and nothing from later courses leaks in: no authentication (GO202), no message queue (GO204), no architecture ceremony (GO203).

The migration release sequence matters as much as the code: migrations run as an explicit step, from empty, in order, before the service is considered built. If a clean database cannot be produced by the chain alone, the milestone does not exist yet — however well the code demos against your long-lived development database.

### Worked example: the placement core you are consolidating

The transactional core is Chapter 12's verified `PlaceOrder` — one function, one transaction, `FOR UPDATE` on the product row, database-computed total, deferred rollback, sentinel for insufficient stock — with its executed evidence:

```text
first order id: 6 err: <nil>
second order insufficient: true err: insufficient stock
mouse stock after: 0
```

and its invariant test from Chapter 19:

```text
=== RUN   TestPlaceOrderInsufficientStockRollsBack
--- PASS: TestPlaceOrderInsufficientStockRollsBack (0.11s)
```

In this chapter the function grows to the milestone shape: multiple items per order, locked in ascending product-ID order (Chapter 9's deadlock rule), all items validated inside the one transaction, and the repository's generated queries (Chapter 18) used for the stable inserts — the transaction boundary and the invariant list do not change at all. That stability is the point of the design: features accrete, invariants hold.

### Guided lab

1. Finalise the capstone schema from your Chapter 13 chain; rebuild from empty via migrations only; diff the result against your development schema and reconcile every difference into the chain.
2. Implement multi-item order placement: validate all referenced products inside the transaction, lock product rows in ascending ID order, insert order and items, decrement stocks, commit or roll back as one unit.
3. Run the invariant test suite: success; insufficient stock on the **second** item (the first item's decrement must roll back too — the case that separates real transactions from hopeful ones); invalid product; duplicate constraint violation; concurrent purchase of the final unit by two placements.
4. Record the demonstration: migration from empty, one success, one rollback, one race — commands and outputs saved as milestone evidence.


> ***Guided lab.***
>
> Expected checkpoint: the full invariant suite passes against a database built solely by your migrations, and the second-item failure case demonstrably leaves the first item's stock untouched.


### Practice exercises

1. **(Core)** State the invariant violated by each defect: placement that checks stock outside the transaction; items inserted before the order; totals computed in Go from caller-supplied prices; locks taken in item order as supplied by the client.
2. **(Core)** Extend the invariant list for a "buy one get one free" promotion. Which invariants survive unchanged, which need restating, and where does the promotion logic live so the transaction still protects it?
3. **(Core)** Choose the access layer for each capstone operation (product CRUD, order insert, stock decrement, order history read) using Chapters 16–18's rules, and record the choices in the design note.
4. **(Stretch)** Two placements race for overlapping multi-item baskets. Show the interleaving that deadlocks under client-supplied lock order, and the one-line ordering rule that prevents it.

### Deep dive: reviewing the milestone like an examiner

The milestone's examiners — in this programme, your future self and the rubric — will attack the placement implementation in a predictable order, and a final self-review in that order is the cheapest marks in the course. First, the boundary: is there exactly one place a transaction begins for placement, and does every statement of the operation flow through it (grep for the pool handle inside helpers — Chapter 12's named trap). Second, the order of operations inside the transaction: locks before checks before writes, products locked in ascending ID order, totals computed from freshly locked rows' prices. Third, the failure table: for each statement in the function, one sentence on what has and has not happened if it fails, and the mechanism (deferred rollback) that makes the sentence true. Fourth, the seams with the rest of the system: migrations produce exactly the schema the code expects (proved from empty), generated code is unedited (proved by regenerating and diffing), and no later-course concern has been smuggled in.

Writing that review as a section of the design note converts private diligence into assessable evidence — and it is also, not coincidentally, the code-walkthrough script for the Week 26 capstone defence, where this milestone will be re-examined by people looking for exactly these four things.

### Extended lab: the acceptance rehearsal

Before the milestone is assessed, rehearse it exactly as it will be assessed. (1) From a clean checkout of the capstone repository and an empty Docker state, follow only the project's README: build, migrate, seed, run the demonstration, run the suite. Time it; note every step where you used knowledge the README does not contain, and fix the README on the spot. (2) Work the project's acceptance criteria as a checklist, marking each with its evidence (a command, a test name, a file) rather than a tick from memory — the two critical-invariant criteria first. (3) Swap roles mentally: write the three most damaging questions an examiner could ask about this submission, then answer each from the repository alone; any answer that lives only in your head becomes a design-note paragraph before the rehearsal ends. (4) Record the rehearsal in the design note with date and outcome.

**Checkpoint:** a clean-room run that a stranger could repeat, an evidence-backed checklist, and three examiner questions answered in writing inside the repository.

### Common errors and pitfalls

- **Demoing against a hand-evolved database.** If it did not come from the migration chain, it is not the milestone. Rebuild from empty and re-prove.
- **Testing only the single-item happy path plus one failure.** The second-item rollback case is where partial-order bugs actually live.
- **Smuggling later-course scope into the data layer.** Auth fields, queue tables and workflow states belong to GO202 and GO204; adding them now adds unowned complexity to a graded milestone.

### Session summary

You have consolidated schema, migrations and transactional placement into the capstone's data core, with an invariant list that reads as prose and passes as tests — including the multi-item rollback and concurrent-final-unit cases that define correctness for an order system.


> ***Key points.***
>
> 
> - Consolidation tests the seams: migrations, generated code, transactions and indexes must agree.
> - The invariant list is written before the code and graded after it.
> - Features accrete; invariants hold — that is what "milestone" means.
> 


### Recommended videos

- **Optimistic vs Pessimistic Locking in PostgreSQL** — GrowAsEngineers — approx 7:20 — https://www.youtube.com/watch?v=cX--duECYQ4 — Revisit the measured comparison while finalising your placement's locking strategy.
- **Complete REST API in Go — Build an Event App** — Level Up Go — approx 2:04 — https://www.youtube.com/watch?v=ERZadn9artM — The order-placement-adjacent segments (from 1:33:20 in its companion project material) show the same milestone shape in an API context.
