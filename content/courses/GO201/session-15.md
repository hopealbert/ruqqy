## Chapter 15 — Reading query plans and eliminating pathological queries

**Objectives.** Read PostgreSQL plans as evidence; distinguish planner estimates from measured execution; diagnose sequential scans, bad join choices, sorting costs, and the N+1 query pattern.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### `EXPLAIN` is a hypothesis; `EXPLAIN ANALYZE` is an experiment

`EXPLAIN <query>` prints the plan the planner **would** use: a tree of nodes, each annotated with estimated cost (in arbitrary units — only comparisons between plans mean anything), estimated rows, and average row width. `EXPLAIN (ANALYZE, BUFFERS)` actually **executes** the statement and annotates each node with actual time, actual rows and loop counts, plus buffer (page) traffic. Two safety facts: `EXPLAIN ANALYZE` really runs the statement — wrap writes in a transaction and roll back — and a single fast run proves little; timings on a quiet laptop are orientation, not benchmarks.

Reading a plan: start at the leaves (scans produce rows) and read upward (joins, aggregates, sorts and limits consume them). At every node compare **estimated rows** with **actual rows**: a big divergence at some node is where the planner's statistics misled it, and everything above that node inherits the bad decision. `Rows Removed by Filter` shows work done and discarded. `Buffers: shared hit` counts pages found in cache, `read` counts pages fetched from disk.

#### The scan and join vocabulary

Scans: **Seq Scan** (read the whole table — correct and cheapest when the table is small or most rows qualify; a bug when a large table is filtered to a handful of rows), **Index Scan** (tree walk plus row fetches), **Index Only Scan** (answered from the index alone), **Bitmap Heap Scan** (collect matching row locations from the index, then fetch them in physical order — Chapter 14's plan). Joins: **Nested Loop** (for each outer row, probe the inner — superb with an index and few outer rows, catastrophic without), **Hash Join** (build a hash of the smaller side, probe with the larger — the workhorse for big unindexed joins), **Merge Join** (both sides sorted). Sorts and aggregates sit on top; an unexpected Sort node on a large result often means a missing index order (Chapter 14) or a query asking for more than it needs.

Statistics drive all of it: the planner works from sampled column statistics refreshed by `ANALYZE` (and autovacuum). A plan that degrades after a bulk load is often just stale statistics — the cheapest fix in this chapter is sometimes `ANALYZE`, not an index.

#### The N+1 pattern, the application-side pathology

Plans diagnose one statement; N+1 is a **workload** pathology: one query lists 100 orders, then the application issues 100 more queries, one per order, for their items. Each query is fast; the total is 101 round trips where one join (or one batched `IN` query) would do. Detection is by counting statements per operation (Chapter 19's tests and Chapter 21's fill counters both practise this), and the fix is a join at the right grain (Chapter 5) or a single batched fetch keyed by the collected IDs.

### Worked example: the planner being right about a sequential scan

On the small seeded orders table, even with an index on `(customer_id, created_at DESC)` present, the verified plan for "customer 1's orders, newest first" is:

```text
 Sort  (cost=1.05..1.05 rows=1 width=72) (actual time=0.010..0.011 rows=2 loops=1)
   Sort Key: created_at DESC
   Sort Method: quicksort  Memory: 25kB
   ->  Seq Scan on orders  (cost=0.00..1.04 rows=1 width=72) (actual time=0.005..0.006 rows=2 loops=1)
         Filter: (customer_id = 1)
         Rows Removed by Filter: 1
 Execution Time: 0.022 ms
```

Three rows live in one page; walking an index to fetch two of them costs more page touches than reading the page. Contrast Chapter 14's 20,000-row table, where the same shape of question went from 1.625 ms sequential to 0.271 ms indexed. **The plan is not good or bad in the abstract — it is good or bad at a data volume, for a selectivity.** Your deliverable in this chapter is a before-and-after report where every change carries this kind of evidence: plan excerpt, timing, buffer counts, and a sentence of diagnosis.

### Guided lab

1. Capture plans for the capstone's order-history and reporting queries at seeded scale and at generated scale (Chapter 14's dataset). Explain, in writing, every place the plan shape changes with volume.
2. Take one slow query; form a hypothesis (missing index, stale statistics, wrong join); apply exactly one change; re-capture and compare estimates-versus-actuals node by node.
3. Build an N+1 in the lab application on purpose (list orders, fetch items per order), count statements, then rewrite as one join and as one batched query; verify identical results and compare statement counts and timings.
4. Deliberately stale the statistics (bulk insert without `ANALYZE`) to produce a bad estimate, find the node where estimate and actual diverge, and repair.


> ***Guided lab.***
>
> Expected checkpoint: your plan report shows at least one change where the evidence (rows, buffers, time) — not the plan's shape alone — justifies the fix, and one case where you concluded the original plan was already correct.


### Practice exercises

1. **(Core)** Read three supplied plans (from the lab) and for each name the dominant cost and the first corrective action you would test.
2. **(Core)** A plan estimates 1 row and returns 40,000 at a filter node. List the likely causes in the order you would check them, and the cheapest test for each.
3. **(Core)** Your API issues 51 queries to render a 50-order page. Write the two replacement strategies and the grain rule that keeps the join version correct (Chapter 5).
4. **(Stretch)** A sort node appears over 200,000 rows for "customer's orders, newest first, limit 20". Which index removes it, and what plan shape do you expect afterwards? Verify in the lab.

### Second worked example: the estimate that was right, and why the plan still scanned

Before the 20,000-row table existed, the same customer-orders query ran against the three-row seed table. Its plan:

```text
 Sort  (cost=20.16..20.18 rows=4 width=72) (actual time=0.011..0.012 rows=2 loops=1)
   Sort Key: created_at DESC
   ->  Seq Scan on orders  (cost=0.00..20.12 rows=4 width=72) (actual time=0.005..0.006 rows=2 loops=1)
         Filter: (customer_id = 1)
         Rows Removed by Filter: 1
 Execution Time: 0.024 ms
```

Every Chapter 15 reading skill applies, and the verdict is: **nothing is wrong**. The estimate (4 rows) is close to the actual (2); the sequential scan reads a one-page table in 0.024 ms; no index could beat "read the only page there is". Creating the index and re-running changes the plan's text — and not its scan: the follow-up plan still shows `Seq Scan`, execution 0.022 ms, because the planner correctly refuses to pay index overhead to read a single page. Set this beside the 20,000-row result (1.625 ms sequential, 0.271 ms via the bitmap index) and the chapter's thesis becomes concrete: **the same query deserves different plans at different scales, and the planner's job is to know which scale it is at.** A plan is only pathological relative to a workload and a data volume. Diagnosis without both numbers — how big, how often — is astrology, and the report format's demand for rows, volume and frequency before any recommendation is what keeps it astronomy.

### Deep dive: join choices, and the plan you did not ask for

Join strategy is where estimate errors become visible money. A nested loop chosen for an estimated three outer rows that actually number thirty thousand performs thirty thousand index probes — each individually fast, collectively a timeout. The same query with accurate statistics gets a hash join and finishes unremarkably. When you read a plan and find a nested loop high in the tree over a large input, that is the shape to interrogate first: what did the planner believe about the outer side's row count, and why? The causes recite this chapter's liturgy — stale statistics, skewed values the samples under-represent, predicates whose combined selectivity the planner must guess multiplicatively.

Parameter sensitivity is the subtler trap. The same prepared statement can deserve different plans for different values — "orders for the test customer" (three rows, index) versus "orders for the marketplace's largest seller" (two million rows, hash and sequence). PostgreSQL's generic-versus-custom plan machinery wrestles with exactly this, and the application-level lesson generalises: when you capture a plan as evidence, capture it **with the parameters that hurt**, because the plan for the average parameter is a lullaby. Your Chapter 15 report format — statement, parameters, plan, diagnosis — exists to keep that discipline honest, and GO206's observability work will automate the hunt for the statements whose plans deserve this treatment.

### Extended lab: plan regression watch

Plans change under your feet as data grows; build the habit that notices. (1) Save the current plans for the capstone's five core queries (by customer, by product, catalogue list, stock check, order detail) into a plans file with the row counts they were captured at. (2) Grow the orders data by another generated batch (the generator pattern from Chapter 14), re-run `ANALYZE`, and re-capture: at least one plan should change shape or cost materially — identify which, and explain the change from the statistics, not from superstition. (3) Shrink back (delete the generated batch, re-analyse) and confirm the plans return. (4) Write the standing rule for the project: plans are re-captured whenever data volume changes by an order of magnitude, whenever an index is added or dropped, and whenever a query in the watch file changes — because each of those invalidates yesterday's diagnosis in a different way.

**Checkpoint:** a plans file with two dated captures per query and a diff you can narrate — the seed of GO206's continuous plan monitoring, done by hand once so the automation later means something.

### Common errors and pitfalls

- **Treating cost numbers as milliseconds.** Cost is a relative unit inside one planner configuration. Actual time and buffers are the measurements.
- *`EXPLAIN ANALYZE` on a production write without a transaction wrapper.* It executes. Wrap and roll back, or rehearse in a copy.
- **Fixing the plan you imagined.** Capture the real statement with its real parameters — parameter values change plans, especially around skew.

### Session summary

You can read a plan tree bottom-up, separate estimates from measurements, localise the node where a plan went wrong, recognise when a sequential scan is the correct answer, and detect and repair the N+1 pattern with statement counts as evidence.


> ***Key points.***
>
> 
> - Estimates are hypotheses; actual rows, buffers and time are evidence — compare them node by node.
> - A sequential scan is a diagnosis only in context: table size and selectivity decide.
> - N+1 is counted in statements per operation, and fixed at the grain of the question.
> 


### Recommended videos

- **How to Read EXPLAIN ANALYZE in PostgreSQL: Estimated vs Actual Rows, Loops and Timing** — GrowAsEngineers — approx 8:30 — https://www.youtube.com/watch?v=Rv5rO8_Stpo — The complete reading method, including loops and the safety rule for writes.
- **Reading a Query Plan with EXPLAIN — PostgreSQL for Developers** — PostgreSQL for Developers — approx 1:50 — https://www.youtube.com/watch?v=aCrSpI08GJg — A two-minute bottom-up refresher to watch before the lab.
