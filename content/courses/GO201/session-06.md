## Chapter 6 — Aggregation, grouping, CTEs, and window-function awareness

**Objectives.** Produce grouped operational metrics; organise complex queries with common table expressions; use introductory window functions without confusing them with aggregation.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Aggregation changes the grain

`GROUP BY` collapses rows into groups and computes one result row per group: `count(*)`, `sum`, `avg`, `min`, `max`. After grouping, the `SELECT` list may only contain group keys and aggregates — anything else is ambiguous (which row's value would it be?). `WHERE` filters rows **before** grouping; `HAVING` filters groups **after** aggregation. Confusing the two is the most common grouping bug: "customers whose total spend exceeds 100" is a `HAVING` question; "spend during March" is a `WHERE` question. Both can appear in one query.

Two traps deserve permanent memory. Aggregates ignore NULL inputs (except `count(*)`, which counts rows) — so `avg(x)` divides by the count of non-null `x`, which may not be the denominator you meant. And aggregating after a fan-out join aggregates the multiplied rows (Chapter 5): check the grain before the arithmetic.

#### Subqueries and CTEs

A subquery answers a question inside a question: scalar (one value — "orders above the average total"), or correlated (re-evaluated per outer row — powerful, and worth reading twice before trusting). A **common table expression** (`WITH name AS (...)`) names a subquery so the main query reads top-down: stage the data, name the stages, then answer. CTEs in this course are a readability tool first; Chapter 15 shows the planner treats them as real query structure, not magic.

#### Window functions: detail and summary together

A window function computes across a **window** of rows related to the current row **without collapsing them**: every detail row survives, annotated. `row_number() OVER (PARTITION BY customer_id ORDER BY created_at DESC)` numbers each customer's orders newest-first — "most recent order per customer" becomes "the rows where the number is 1". `rank()` shares numbers across ties (with gaps); `dense_rank()` shares without gaps. `lag()` and `lead()` reach sideways to the previous or next row in the window (this order versus the previous one). The frame (which rows around the current one are included) matters for running totals; this course uses default frames deliberately and treats exotic frames as awareness only.

The deciding question: do you want one row per group (aggregate) or every row plus a group-aware value (window)?

### Worked example: the same data, both tools

Grouped metrics from the seeded orders:

```sql
SELECT c.full_name, sum(o.total) AS spent
FROM customers c JOIN orders o ON o.customer_id = c.id
GROUP BY c.full_name ORDER BY spent DESC;
```

```text
  full_name   | spent
--------------+--------
 Ada Lovelace | 358.49
 Grace Hopper |  29.50
(2 rows)
```

The window version keeps every order and annotates it:

```sql
SELECT customer_id, id, total,
       row_number() OVER (PARTITION BY customer_id ORDER BY created_at DESC) AS rn
FROM orders;
```

```text
 customer_id | id | total  | rn
-------------+----+--------+----
           1 |  1 | 109.49 |    1
           1 |  2 | 249.00 |    2
           2 |  3 |  29.50 |    1
(3 rows)
```

Same table, different grain: two rows from the aggregate (one per customer), three from the window (one per order). Note the seeded orders for customer 1 share a creation moment in this small dataset, so treat the `rn` ordering of those two as illustrative — a unique tiebreaker in the window's `ORDER BY` is the same discipline as Chapter 4's pagination rule.

Daily revenue, for the lab to extend:

```text
          day           | orders | revenue
------------------------+--------+--------
 2026-11-09 00:00:00+00 |      3 |  387.99
(1 row)
```

### Guided lab

1. Compute, and independently verify by hand from the seed: revenue by product, average order value, top customers by spend, repeat-customer count.
2. Rewrite one grouped query as a CTE pipeline with named stages; confirm identical output.
3. Produce each customer's most recent order twice: once with a window function, once with a correlated subquery or join against a grouped maximum. Compare readability and row counts.
4. Break an average on purpose: compute average item price including and excluding NULL-priced rows in a scratch table, and state which denominator each business question wants.


> ***Guided lab.***
>
> Expected checkpoint: every total in your analytics pack is matched by an independent calculation, and you can say for each query whether it is an aggregate grain or a window grain — and why.


### Practice exercises

1. **(Core)** Write the query: orders per status, with revenue, only for statuses with more than zero orders — then add a `HAVING` filter for revenue above a threshold.
2. **(Core)** Explain why `SELECT customer_id, total, max(total) FROM orders GROUP BY customer_id` is rejected or meaningless, and write the window-function version that answers "each order, with the customer's largest order alongside".
3. **(Core)** Use `lag()` to show each order's total next to the same customer's previous order total.
4. **(Stretch)** Compute a running total of revenue by day with a window function, and state exactly which frame the default gives you and when it would surprise you.

### Second worked example: ranking orders per customer

The window query from the worked example deserves a slow reading, because it is the template for a family of reports. The question: **for each customer, number their orders from first to latest, alongside each order's total.**

```sql
SELECT customer_id, id, total,
       row_number() OVER (PARTITION BY customer_id ORDER BY id) AS rn
FROM orders ORDER BY customer_id, id;
```

```text
 customer_id | id | total  | rn 
-------------+----+--------+----
           1 |  1 | 109.49 |  1
           1 |  2 | 249.00 |  2
           2 |  3 |  29.50 |  1
(3 rows)
```

Read the result against the mechanics. `PARTITION BY customer_id` restarts the numbering per customer — customer 2's single order is their number 1, not the sequence's number 3. `ORDER BY id` inside `OVER` defines "first" as lowest ID (insertion order — the honest proxy for time in this schema, with `created_at` the more literal choice). The outer `ORDER BY` merely presents rows tidily; removing it changes the display, never the numbering, because the window's own ordering is self-contained. Two traps complete the lesson: filtering on `rn` in the same query's `WHERE` fails (window functions evaluate after `WHERE` — wrap in a CTE or subquery, Chapter 7's machinery, and filter outside), and `row_number` versus `rank` differ exactly on ties — with equal totals, `rank` shares numbers and skips, `row_number` never shares. "Each customer's most recent order" is this template plus the CTE wrapper and `rn = 1`; you will write it in the exercises.

### Deep dive: denominators, distinct counts and honest metrics

Operational metrics fail in characteristic ways, and most of them are denominator failures. **Average order value** divides revenue by orders — but which orders? All orders, or only paid ones? The two numbers differ, both are "the average order value", and a dashboard that does not state its choice is an argument waiting to happen. The SQL discipline is to make the population explicit in the query (a status filter in `WHERE`, or a conditional aggregate such as `count(*) FILTER (WHERE status = 'paid')` (fragment)) and in the report's title.

**Count distinct** deserves its own caution: `count(DISTINCT customer_id)` answers "how many different customers", and it is the correct tool for repeat-rate questions — but it is also the tool people reach for to make a fan-out join's duplicated rows disappear from a count. If a distinct count changes when you remove a join, the join was multiplying and the metric was wrong in a way the distinct was hiding (Chapter 5's rule returns). Use distinct counts for genuinely distinct questions, never as join repair.

Finally, ratios of aggregates, not aggregates of ratios: a conversion rate is total successes divided by total attempts, computed from two sums — not the average of daily percentages, which weights a quiet Sunday equally with a launch day. Whenever a metric is a ratio, compute numerator and denominator at the same grain and divide last. These three habits — explicit populations, honest distincts, ratios last — will survive every reporting tool you ever meet, because they are not SQL habits at all; they are measurement habits that SQL happens to expose.

### Extended lab: the report pack

Assemble the Week 1 milestone's query pack as one reviewed artefact: daily revenue, top customers by spend, per-product units and revenue, repeat-customer rate, and average order value (with its population stated, per the deep dive). (1) Write each query to a file, runnable in order, each headed by a comment stating its grain and its population. (2) Cross-check the pack against itself: the product revenues must sum to the daily revenue total; the customer spends must sum to the same figure; any disagreement is a bug in a population definition, and finding which one is the exercise's core. (3) Add the window-function garnish the milestone allows: each day's revenue with its running total, and each product's revenue rank. (4) Peer-review format: exchange packs (or review your own after a day) against the checklist — grain stated, fan-out checked, ratio computed last.

**Checkpoint:** a pack whose internal totals reconcile exactly, because three constructions of the same money agreeing is the strongest correctness evidence SQL offers at this scale.

### Common errors and pitfalls

- *Filtering groups in `WHERE`.* Aggregate conditions belong in `HAVING`; putting them in `WHERE` either errors or filters the wrong thing.
- **Denominator drift with NULLs.** `avg` divides by non-null count. If the business means "per order, counting the missing ones as zero", say so with `COALESCE`.
- **Window envy.** Numbering rows to pick "the latest per group" is elegant — and if the ordering key ties, it picks arbitrarily. Unique tiebreakers everywhere.

### Session summary

You can produce grouped operational metrics with correct `WHERE`/`HAVING` discipline, structure a complex query as readable CTE stages, and choose between aggregation and window functions by the grain of the answer you need. Week 1's milestone — the normalised schema plus this verified query pack — is now within reach.


> ***Key points.***
>
> 
> - Aggregation: one row per group. Window: every row, annotated.
> - `WHERE` filters rows before grouping; `HAVING` filters groups after.
> - Aggregates ignore NULLs; know your denominator.
> 


### Recommended videos

- **DAY 18 — Normalisation — 30 Day SQL Challenge** — Stephen David Williams (sdw-online) — approx 2:40 — https://www.youtube.com/watch?v=dhdWwX8DAEg — The full-structure and reporting segments show grouped results being checked against the normalised schema they came from.
