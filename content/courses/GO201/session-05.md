## Chapter 5 — Joins, cardinality, and set operations

**Objectives.** Combine related tables without duplicating or losing rows unintentionally; explain join cardinality; use set operations to compare and combine compatible result sets.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### What a join actually does

A join pairs rows from two tables according to a condition, usually a foreign-key equality. The mental model that prevents bugs is **cardinality**: before running a join, ask how many rows of the other table can match each row of this one. Joining orders to their customer is many-to-one: each order matches exactly one customer, so the row count cannot grow. Joining orders to their items is one-to-many: the result has one row per item. Joining through two one-to-many paths at once multiplies both ways — that is how a revenue report quietly doubles.

Rule of practice: after every join, compare the row count with what you expected, and whenever you aggregate after joining, ask which table's rows the join may have repeated.

#### The join family

- **INNER JOIN** keeps only pairs that match on both sides.
- **LEFT JOIN** keeps every left row, with NULLs for missing right-side data — the tool for "customers and, if they exist, their orders". A filter on a right-side column placed in `WHERE` silently converts a left join back into an inner join (the NULL rows fail the filter); put such conditions in the `ON` clause when you mean "join only matching", or accept the conversion knowingly.
- **RIGHT** and **FULL OUTER** are the symmetric variants; full outer is the reconciliation tool (rows present on either side).
- **CROSS JOIN** is the cartesian product — occasionally wanted (every product in every size), usually a missing join condition.
- **Self-join** joins a table to itself under two aliases (employees and their managers).
- **Anti-join** — "rows with no match" — is clearest as `WHERE NOT EXISTS (SELECT 1 ...)`; prefer it over `NOT IN` with a nullable column, because a single NULL in the subquery makes `NOT IN` return no rows at all (Chapter 4's logic, striking again).

#### Set operations

`UNION` (distinct) and `UNION ALL` (keep duplicates — cheaper and usually what you want when combining disjoint sources), `INTERSECT` (rows in both), `EXCEPT` (rows in the first but not the second). Both sides need the same number of columns with compatible types. `EXCEPT` is a beautifully direct tool for "which products are in the catalogue file but not in the database".

### Worked example: order detail, verified row by row

```sql
SELECT o.id, c.full_name, p.name, oi.quantity, oi.unit_price,
       oi.quantity * oi.unit_price AS line_total
FROM orders o
JOIN customers c ON c.id = o.customer_id
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON p.id = oi.product_id
ORDER BY o.id, p.name;
```

Real output:

```text
 id |  full_name   |   name   | quantity | unit_price | line_total
----+--------------+----------+----------+------------+-----------
  1 | Ada Lovelace | Keyboard |        1 |      79.99 |      79.99
  1 | Ada Lovelace | Mouse    |        1 |      29.50 |      29.50
  2 | Ada Lovelace | Monitor  |        1 |     249.00 |      249.00
  3 | Grace Hopper | Mouse    |        1 |      29.50 |      29.50
(4 rows)
```

Four rows because there are four order items — the join's grain is the line, not the order. Summing `orders.total` over this result would count order 1 twice. That is the duplicated-revenue bug in its smallest possible form, and the lab makes you create it at scale.

The anti-join from the same data:

```sql
SELECT p.sku, p.name FROM products p
WHERE NOT EXISTS (SELECT 1 FROM order_items oi WHERE oi.product_id = p.id);
```

```text
  sku  | name
-------+-------
 CB-01 | Cable
(1 row)
```

### Guided lab

1. Build four reports: order detail (above); customer order history including customers with no orders; products never ordered; customers with no orders. Verify each row count against a hand count from the seed data.
2. Create the duplicated-revenue bug: total revenue computed by summing order totals after joining to items. Show the wrong number, explain it in one sentence, and fix it (aggregate items, or do not join orders to items for this question).
3. Demonstrate the left-join filter trap: customers with their **paid** orders — once with the status filter in `WHERE` (customers vanish), once in `ON` (customers remain with NULLs). Explain the difference.
4. Use `EXCEPT` to list seeded SKUs missing from a hand-written list, and `UNION ALL` to combine pending and paid orders with a source label.


> ***Guided lab.***
>
> Expected checkpoint: every report's row count is explained by cardinality before you run it, and you have produced, explained and repaired one duplicated-revenue query.


### Practice exercises

1. **(Core)** Predict each result's row count before running: orders join customers; orders join items; customers left join orders; products cross join a 3-row sizes table.
2. **(Core)** Rewrite "products never ordered" three ways: `NOT EXISTS`, left join with an `IS NULL` test, and `EXCEPT` on keys. Which is clearest, and why?
3. **(Core)** Find the bug: a query joins `orders` to `order_items` and to a `shipments` table (one row per shipment, orders may ship twice) and sums quantities. State the multiplication and the fix.
4. **(Stretch)** Write a self-join that lists each product with the next-cheaper product, and explain when a self-join beats a window function here (Chapter 6 revisits this).

### Second worked example: the anti-join — products nobody ordered

"Which products have never been ordered?" is the mirror image of the join questions so far: you want rows from one table with **no partner** in another. Two idioms answer it. The left join with a null test:

```sql
SELECT p.sku, p.name
FROM products p
LEFT JOIN order_items oi ON oi.product_id = p.id
WHERE oi.product_id IS NULL;
```

```text
  sku  | name  
-------+-------
 CB-01 | Cable
(1 row)
```

And the `NOT EXISTS` form, which states the question in the question's own words:

```sql
SELECT p.sku, p.name FROM products p
WHERE NOT EXISTS (SELECT 1 FROM order_items oi WHERE oi.product_id = p.id);
```

Both return the same single row on the seed data — the cable, the catalogue's one unsold product. Prefer `NOT EXISTS` in production code for two reasons. It cannot be broken by a nullable join column or an accidental extra condition in the `WHERE` clause demoting the outer join (the classic bug: any filter on the right table's columns silently converts your left join into an inner one). And it expresses intent — a reviewer reads "products with no order items" directly, instead of reconstructing the meaning from a null test three lines later. The null-test version remains worth knowing because you will meet it in other people's code for the rest of your career.

### Deep dive: join order, aliases and reading other people's queries

PostgreSQL's planner reorders inner joins freely — the order you write them in is for the reader, not the optimiser — but outer joins are not freely reorderable, because they change which rows survive. That asymmetry explains a class of confusing bugs: a query that "only moved a filter" or "only swapped the join order" changes results precisely when a left join is involved. When reviewing a join query, read it in this order: first the surviving-row rule (which table drives, which joins can eliminate rows), then the grain (one result row per what), then the columns. Most join bugs are visible in the first two steps before any column is examined.

Aliases earn their keep in that reading: short, consistent aliases (`o` for orders, `oi` for items, `c` for customers) plus fully qualified columns make the grain auditable at a glance. The course style — always qualify columns in multi-table queries, always alias — feels bureaucratic for two tables and is indispensable at five, which is where real reporting queries live. Self-joins make the point sharply: the same table appears twice in two different roles, and only the aliases (`emp`, `mgr`) keep the roles distinct. If a query cannot be aliased clearly, its structure is usually trying to say something the author has not finished thinking.

One more practical pattern belongs here: the **existence join versus the data join**. When you need orders that **have** a paid shipment, `EXISTS` asks the question you mean and cannot multiply rows; an inner join to shipments also answers it but changes the grain to per-shipment and invites the Chapter 5 aggregation bug. Reach for `EXISTS` whenever the joined table contributes no columns to the result.

### Extended lab: grain discipline drills

Four queries, each with a stated grain you must write **before** the SQL. (1) One row per order with its item count and total quantity — then the same question answered wrongly on purpose (join to customers as well and aggregate naively), with the multiplication identified in the result. (2) One row per customer including customers with no orders, showing zero counts — the `count(oi.id)` versus `count(*)` distinction made visible in your own output. (3) One row per product with units sold, including the never-sold cable at zero — and a sentence on which join direction made that possible. (4) The set-operation variant: SKUs that are either cheap or ordered at least once, via `UNION`, and the duplicate-elimination difference versus `UNION ALL` demonstrated with a query whose branches overlap.

**Checkpoint:** four result sets whose row counts you predicted in writing before running, with any miss diagnosed as a grain error, a join-type error, or a counting error — named, not vibes.

### Common errors and pitfalls

- **Aggregating across a fan-out join.** The classic. Sum first (in a subquery per grain), join second — or aggregate at the grain the join produces.
- *Filtering a left join in `WHERE`.* It silently becomes an inner join. Decide which you mean; write that.
- *`NOT IN` over a nullable column.* One NULL poisons the whole result. `NOT EXISTS` does not have this failure mode.

### Session summary

You can state the cardinality of a join before running it, choose the correct join type for "must exist" versus "may exist" relationships, use set operations for comparison work, and recognise — and repair — row multiplication in aggregated reports.


> ***Key points.***
>
> 
> - Know the grain of your result: one row per what?
> - Left join plus a `WHERE` filter on the right table equals inner join.
> - Prefer `NOT EXISTS` for anti-joins; `NOT IN` and NULL do not mix.
> 


### Recommended videos

- **DAY 18 — Normalisation — 30 Day SQL Challenge** — Stephen David Williams (sdw-online) — approx 2:40 — https://www.youtube.com/watch?v=dhdWwX8DAEg — Task 2 (from 2:26:49) queries a normalised structure with joins and checks the shape of what comes back.
