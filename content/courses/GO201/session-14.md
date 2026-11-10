## Chapter 14 — Index design for a known workload

**Objectives.** Design indexes from query predicates and join paths; estimate both read benefit and write/storage costs.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### What a B-tree index is, operationally

PostgreSQL's default index is a B-tree: a balanced, sorted structure mapping key values to the physical locations of matching rows. A lookup walks a few pages down the tree instead of reading the whole table; a range scans a contiguous slice of the tree's leaves. That is the entire magic — **sortedness, maintained on every write**. The maintenance is the cost: each index is extra storage, extra work on every insert and update, and one more structure the planner must consider. An index earns its place by serving queries that matter, at a frequency and selectivity that justify its upkeep.

#### The design rules that cover most real workloads

- **Equality first, then range.** A composite index is ordered column by column, like a phone book by surname then first name. It serves predicates on a leftmost prefix: `(customer_id, created_at)` serves "this customer", and "this customer since Tuesday" (equality then range), and ordering by `created_at` within a customer — but not "everything since Tuesday" across customers. Put equality columns before range or sort columns; this is the leftmost-prefix rule, and Chapter 15's plans will prove it.
- **Selectivity disciplines enthusiasm.** An index on a column with three distinct values across a million rows (a status flag alone) rarely wins for reads — the planner will often prefer a sequential scan — though it can shine as part of a composite or as a **partial** index.
- **Partial indexes** index a subset: `WHERE status = 'pending'` on an orders index serves a processing queue that only ever reads pending rows, at a fraction of the size. They shine when the predicate is stable and the subset is small and hot.
- **Covering indexes** (`INCLUDE` extra columns) let some queries be answered from the index alone (an index-only scan), skipping the table visit — worth it for a few very hot, narrow queries.
- **Unique indexes** are integrity mechanisms (Chapter 3) that happen to be indexes; **foreign-key columns** usually deserve indexes because joins and parent deletes look children up by them.
- **Expression indexes** (on `lower(email)`, say) exist for when queries genuinely filter on an expression — awareness level in this course; reach for them after the plain options are measured, not before.

And the anti-pattern, stated plainly: indexing every column. Write amplification, planner confusion, and storage cost, in exchange for indexes the workload never uses. Index design starts from a written list of queries — their predicates, frequency and importance — never from the table definition alone.

### Worked example: twenty thousand rows, before and after

For this pack, a 20,000-row orders table was generated and the same question asked twice — "orders for customer 42":

Before any index (real plan, abridged):

```text
 Seq Scan on go201_big_orders  (cost=0.00..496.80 rows=122 width=36) (actual time=0.012..1.601 rows=200 loops=1)
   Filter: (customer_id = 42)
   Rows Removed by Filter: 19800
   Buffers: shared hit=192
 Execution Time: 1.625 ms
```

After `CREATE INDEX ... ON go201_big_orders(customer_id)` and `ANALYZE`:

```text
 Bitmap Heap Scan on go201_big_orders  (cost=5.84..207.99 rows=200 width=26) (actual time=0.124..0.240 rows=200 loops=1)
   Recheck Cond: (customer_id = 42)
   Heap Blocks: exact=147
   Buffers: shared hit=147 read=3
   ->  Bitmap Index Scan on idx_go201_big_customer  (cost=0.00..5.79 rows=200 width=0) (actual time=0.041..0.041 rows=200 loops=1)
         Index Cond: (customer_id = 42)
 Execution Time: 0.271 ms
```

Read the story the numbers tell: before, the server read all 192 pages and discarded 19,800 of 20,000 rows; after, it walked the index (3 pages) and fetched only relevant heap pages — six times faster at this small scale, and the gap grows with table size. Equally instructive is Chapter 15's counterpoint: on the tiny seeded orders table the planner **correctly ignores** an index, because reading three pages directly beats any tree walk. Selectivity and table size decide; the planner does arithmetic, not ideology.

### Guided lab

1. Generate a larger deterministic dataset (tens of thousands of orders and items) using `generate_series`, with a fixed seed pattern you document.
2. Write the workload table: the capstone's principal queries (product lookup by SKU; customer order history, newest first; pending-orders queue; items by order), each with predicate, expected frequency and importance.
3. Propose an index per query from the rules above; create them in a migration; record size (`pg_relation_size`) for each.
4. Measure one write path (bulk insert) with and without your index set, and record the cost side of the ledger.


> ***Guided lab.***
>
> Expected checkpoint: every index you created names the query it serves in your rationale table, and at least one plausible index was rejected with a written reason.


### Practice exercises

1. **(Core)** Choose composite column order for: orders by customer, newest first; products by category then price; items by product then order. Justify each with the leftmost-prefix rule.
2. **(Core)** Design a partial index for the pending-orders processing queue and state the condition under which it stops helping (Chapter 24 revisits this for the capstone).
3. **(Core)** A colleague indexes `orders(status)` alone on a table where 92 percent of rows are 'paid'. Predict the planner's behaviour for `WHERE status='paid'` and for `WHERE status='pending'`, and explain the asymmetry.
4. **(Stretch)** For the customer-history query, design a covering index with `INCLUDE` and state what makes the query eligible for an index-only scan — and what daily maintenance (vacuum visibility) that depends on.

### Deep dive: index maintenance over a table's lifetime

An index is a commitment renewed on every write, and its health changes over the table's life. Updates and deletes leave dead space inside index pages just as they do in the heap; ordinary vacuum keeps this in check, but a table with heavy churn on indexed columns can accumulate **bloat** — pages that are mostly empty yet still walked. The observable symptoms are an index that grows while the table does not, and plans whose buffer counts creep upward over months for identical queries. The remedies are operational (routine `REINDEX`, in its concurrent form on live systems) and belong to operations awareness at this course's level: know the symptom, know the counter (`pg_stat_user_indexes` and relation sizes), know that a sudden size change is a question to ask.

Selectivity also drifts. A status column that begins life evenly split can end, two years on, with 97 percent of rows in the terminal state — silently converting yesterday's good partial index into dead weight and yesterday's ignored index into the right answer for the surviving hot subset. Nothing about the DDL changed; the data's shape did. This is the final reason index design in this course starts and ends with the workload and its measurements: indexes are fitted to a distribution, and distributions are perishable. The Week 3 milestone's rationale table is written so that a future engineer — usually you — can re-derive whether each index still earns its rent, rather than inheriting a pile of unexplained structures nobody dares to drop.

### Extended lab: the rationale table under cross-examination

Take the capstone's index list and defend each entry against a hostile questioner. For every index, produce: the query it serves (written out), the volume and frequency claim, the measured plan **with** it (buffers and time from the 20,000-row dataset), the measured plan **without** it (drop it in the scratch schema, re-run, restore), and the write cost it imposes (an insert benchmark over a few thousand rows, with and without). Two entries get special treatment. The foreign key indexes: demonstrate the parent-delete cost without one. The partial index on non-terminal orders: show the fraction of rows it contains and what that does to its size versus the full index. Any index whose **without** plan is no worse loses its seat — drop it and record the execution in the table; a rationale table with one honourable removal in it is more credible, to an examiner and to a future team, than a perfect defence of everything.

**Checkpoint:** every row of the table carries two measured plans and a verdict, and at least one index across the cohort's designs will not survive this lab — if yours all survive, question your **without** measurements first.

### Common errors and pitfalls

- **Indexing the column, not the query.** Column order in a composite is the design; a single-column habit throws most of it away.
- **Measuring reads only.** Every index is paid for on every write, forever. Record both sides.
- **Assuming the planner is wrong when it ignores your index.** On small or low-selectivity data it is usually right (Chapter 15's evidence). Bring measurements, not vibes.

### Session summary

You can design B-tree, composite, partial and covering indexes from a written workload, order composite columns by equality-then-range, and weigh read gains against write and storage costs with measurements on both sides.


> ***Key points.***
>
> 
> - An index is maintained sortedness: priceless for the right query, rent charged on every write.
> - Composite order: equality columns first, then range or sort — leftmost prefix rules everything.
> - Start from the workload list; an index without a named query is a cost without a customer.
> 


### Recommended videos

- **Composite Indexes and Column Order: Leftmost Prefix, Equality Before Range, ORDER BY (PostgreSQL)** — GrowAsEngineers — approx 8:10 — https://www.youtube.com/watch?v=OWdxY5CH6uo — Every rule in this chapter demonstrated with real plans, including the 6-pages-versus-142-pages column-order comparison.
