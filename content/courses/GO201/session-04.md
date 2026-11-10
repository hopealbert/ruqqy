## Chapter 4 — SQL retrieval: selection, expressions, and NULL

**Objectives.** Retrieve precisely specified data from one table; predict the effect of predicates and expressions; handle `NULL` as unknown rather than as a value.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### The shape of a query

A single-table query has a small grammar, and the order of clauses is not the order of evaluation:

```sql
SELECT <columns or expressions>
FROM <table>
WHERE <row filter>
ORDER BY <sort keys>
LIMIT <n> OFFSET <m>;
```

Logically, PostgreSQL filters rows (`WHERE`), then computes the selected expressions, then sorts, then windows the result with `LIMIT`/`OFFSET`. Two consequences matter daily. First, a column alias defined in `SELECT` cannot be used in `WHERE` — the filter conceptually runs before the alias exists. Second, `ORDER BY` without a unique tiebreaker is not a stable order: two runs may order equal keys differently, which makes offset pagination skip or repeat rows. Chapter 15 and GO202 both return to this; for now, always order by something unique (add `id` as the final key) when the order matters.

`DISTINCT` removes duplicate result rows after selection — useful for "which values occur", dangerous as a patch over a bad join (Chapter 5), because it hides duplication instead of explaining it.

#### Predicates and expressions

Comparisons (`=`, `<>`, `<`, `>=`), ranges (`BETWEEN`, inclusive at both ends), membership (`IN (...)`), pattern matching (`LIKE` with percent and underscore wildcards — case-sensitive; `ILIKE` for case-insensitive), and boolean combinations (`AND`, `OR`, `NOT` — parenthesise mixed logic; precedence surprises are self-inflicted). Scalar expressions (arithmetic, string functions, `COALESCE`, `CASE WHEN`) can appear in both `SELECT` and `WHERE`, but an expression wrapped around a filtered column usually defeats index use on that column — Chapter 14 quantifies that.

Casts (`price::text`, `CAST(x AS int)`) convert types explicitly. Prefer writing values in the right type over casting columns in filters.

#### NULL and three-valued logic

`NULL` means **unknown or absent** — it is not zero, not false, not an empty string. Every comparison with `NULL` produces `NULL` (unknown), and `WHERE` keeps only rows whose predicate is **true**. So `email = NULL` matches nothing, ever, and `email <> 'a@x.com'` also silently drops the rows whose email is unknown — a classic silent-data-loss bug in reports. The only correct tests are `IS NULL` and `IS NOT NULL`. Aggregates mostly ignore NULLs (Chapter 6), and `COALESCE(value, fallback)` and `NULLIF(a, b)` are the standard tools for presenting or comparing nullable data deliberately.

Sorting with NULLs: PostgreSQL treats NULL as larger than every value, so ascending order puts NULLs last, descending puts them first; `NULLS FIRST` / `NULLS LAST` makes the intent explicit.

#### Offset pagination, honestly

`LIMIT 20 OFFSET 40` is simple and fine for small, stable, administrative lists. It has two known costs — the database must produce and discard the offset rows, and inserts or deletes between page fetches shift the window. This chapter uses it as the introductory approach; keyset (cursor) pagination is the production answer and appears in GO202 with the plan evidence in Chapter 15 of this course.

### Worked example: NULL behaving exactly as specified

Run against the seeded data — remember customer 3 has no email:

```sql
SELECT id, full_name, email FROM customers WHERE email IS NULL;
SELECT count(*) AS eq_null FROM customers WHERE email = NULL;
```

Real output:

```text
 id | full_name | email
----+-----------+-------
  3 | No Email  |
(1 row)

 eq_null
---------
       0
(1 row)
```

The first query finds the row precisely because `IS NULL` asks the right question. The second returns 0 — not because every customer has an email, but because `email = NULL` is never true for any row, including the row whose email is unknown. If a report ever "proves" something with an equality test against NULL, the report is wrong.

More seeded-edge-case queries to predict before running: active products in catalogue order (`WHERE active ORDER BY sku`); products out of stock (`stock = 0` — note the cable is also inactive: two different facts); orders at or above 100 (`total >= 100`).

### Guided lab

1. Write the three queries above from their English descriptions before running them; record your predicted row counts, then run and reconcile differences.
2. Boundary set: products priced exactly at a threshold, orders created exactly at a day boundary, a customer whose email is an empty string (insert one) — show that empty string and NULL behave differently under `=`, `IS NULL` and `count`.
3. Write a query whose result silently drops NULL-email customers, then fix it and show both counts.
4. Produce a two-page "catalogue" with `LIMIT`/`OFFSET` ordered only by price; insert a cheaper product between page fetches and demonstrate a repeated or skipped row. Repeat with `ORDER BY price, id`.


> ***Guided lab.***
>
> Expected checkpoint: you can predict, before running, what each predicate does to the NULL-email customer and the inactive, out-of-stock cable — and your pagination demo shows why the unique tiebreaker matters.


### Practice exercises

1. **(Core)** Explain the result of each in one sentence: `NULL = NULL`; `NULL IS NULL`; `5 > NULL`; `NOT (NULL)`; `COALESCE(NULL, 0) = 0`.
2. **(Core)** Write queries: customers with an email on a given domain; products whose name contains "board" regardless of case; orders not in a terminal status.
3. **(Core)** A report counts customers with `WHERE email <> 'test@x.com'` and gets 3 from a 4-customer table where one email is NULL and none is the test address. Explain the discrepancy.
4. **(Stretch)** Show how `NULLS FIRST` changes a price-ordered catalogue when some prices are NULL, and state a business case for each ordering.

### Deep dive: expressions, casts and the quiet costs of convenience

Predicates reward precision. Filtering on `lower(email) = lower($1)` (fragment) makes the comparison case-insensitive — and makes a plain index on `email` unusable, because the index is sorted by the stored value, not by its lowercase form. The database can still answer, by scanning; the cost moved from the writer of the query to every reader forever. The disciplined options are to store the canonical form (with a check or a generated column), or to index the expression itself (Chapter 14's awareness topic) — both make the cost a deliberate, visible decision.

Casts carry the same warning in the other direction. Casting the **parameter** to the column's type is free and often necessary; casting the **column** in a filter usually defeats indexes and can change semantics (a timestamp cast to a date discards time in a way that surprises at boundaries). The seeded data's day-boundary orders exist to make this concrete: "orders on the 9th" written as a range over the timestamp (`created_at >= day_start AND created_at < next_day`) is exact, index-friendly and zone-honest; written as a cast to date, it is none of the three. Prefer ranges over casts wherever a boundary is involved — the pattern recurs in reporting, in pagination cursors, and in GO202's API filters.

Finally, `LIKE` patterns: a leading wildcard (`'%board%'`) cannot use a B-tree prefix, which is fine at catalogue scale and a design question at marketplace scale (trigram indexes exist for exactly this; they are awareness here, not tooling). A trailing wildcard (`'KB%'`) is a range in disguise and indexes well. Knowing which of your predicates are ranges in disguise is most of practical query writing.

### Extended lab: boundary hunting

The seeded data contains orders placed close to midnight for a reason. (1) Write "orders on a given day" three ways: a cast of `created_at` to `date`, a range over the timestamp, and a filter on the extracted day — run all three, confirm they agree on the seed, then write two sentences on which you would deploy and why (the deep dive has the argument; make it in your own words). (2) Construct the row that separates them: insert an order timestamped exactly at the next midnight and show which formulations count it for which day. (3) Repeat the hunt for money: find a price whose binary floating representation would misbehave, state why `numeric` is immune, and verify the schema's choice from its DDL. (4) Finally, break a query with `NULL`: write a filter that silently excludes the no-email customer, then fix it with the explicit null handling the chapter teaches.

**Checkpoint:** every claim above is backed by a query you ran, and the boundary order is removed again, leaving the seed exactly as the count query expects.

### Common errors and pitfalls

- **Testing NULL with equals.** The single most common SQL correctness bug in this course's domain. `IS NULL`, always.
- *Trusting `ORDER BY` without a tiebreaker.* Equal keys have no promised order; pagination and "top N" reports both break quietly.
- *Using `DISTINCT` to make a wrong query look right.* Duplicates are information: find out why they exist (usually Chapter 5's row multiplication).

### Session summary

You can write precise single-table retrievals, predict three-valued-logic outcomes before running them, present nullable data deliberately with `COALESCE`, and explain both the use and the limits of offset pagination.


> ***Key points.***
>
> 
> - `WHERE` keeps only rows whose predicate is TRUE — unknown is not true.
> - NULL is tested with `IS NULL` / `IS NOT NULL`, never with equals.
> - Order is only a contract when the sort key is unique.
> 


### Recommended videos

- **DAY 18 — Normalisation — 30 Day SQL Challenge** — Stephen David Williams (sdw-online) — approx 2:40 — https://www.youtube.com/watch?v=dhdWwX8DAEg — Watch the Task 2 segment (from 2:26:49) for disciplined query-and-verify work against a real schema.
