## Chapter 7 — PostgreSQL types, DDL evolution, and safe schema change

**Objectives.** Select PostgreSQL types deliberately; evolve an existing schema while preserving data; distinguish a disposable development change from a production-safe migration.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Types are decisions, not defaults

- **Integers and identity.** `SMALLINT`, `INT`, `BIGINT` differ in range and width; identity columns generate values in sequence. Use `BIGINT` for entity keys — running out of `INT` on a busy table is a real outage story.
- **NUMERIC(precision, scale).** Exact decimal: `NUMERIC(12,2)` holds up to ten integer digits and exactly two fractional. Money, rates and measurements that must reconcile belong here. The cost is slower arithmetic than floats — irrelevant at backend scale, decisive at reconciliation time.
- **Text.** `TEXT` and `VARCHAR(n)` perform identically; the length in `VARCHAR` is a constraint, so use it only when the limit is a rule.
- **Boolean.** A real boolean, not a 0/1 integer or a 'Y'/'N' string — predicates and partial indexes (Chapter 14) read naturally with it.
- **TIMESTAMPTZ versus TIMESTAMP.** `TIMESTAMPTZ` stores an absolute instant (normalised to UTC) and renders it in the session time zone; `TIMESTAMP` stores wall-clock fields with no zone and silently changes meaning between servers. Rule for this programme: store `TIMESTAMPTZ`, set the application to UTC, convert at display time.
- **JSONB.** A complement, not a replacement: right for genuinely variable payloads (a payment provider's raw response), wrong for facts you filter, join or constrain — those belong in columns where the database can see them. A JSONB column with a comment listing "fields we rely on" is a relational table trying to escape.
- **Arrays and enum types** exist and occasionally fit (tags; a closed status set). Treat both as awareness: arrays defeat normalisation discipline, and native enums are awkward to extend — a `TEXT` column with a `CHECK` is the evolvable default here.

#### Evolving a schema without losing data

`ALTER TABLE` changes structure in place: add a column, add a constraint, change a default, rename. The production-safe pattern for significant change is **expand and contract**: add the new shape alongside the old, backfill it, switch readers and writers, then remove the old shape in a later step. Each step is deployable and reversible-ish; a single destructive rewrite is neither.

Three specific dangers:

- **Adding a column with a volatile default or a NOT NULL with no default** can rewrite or lock the table. Modern PostgreSQL handles a constant default without a rewrite, but a backfill over millions of rows is still a job to schedule, not a side effect to trigger casually.
- **Adding a constraint to existing data** validates every row. Validate first with a query (`WHERE NOT (rule)`) and fix the data, or add the constraint `NOT VALID` and validate separately where PostgreSQL allows.
- **Renaming in place** breaks every client that still uses the old name the moment it deploys. Expand-and-contract exists precisely to sequence these changes.

A schema-change risk log — what changed, what could not be reversed, what data was rewritten — is a deliverable of this chapter, and it becomes an input to Chapter 13's migration discipline.

### Worked example: a data-preserving evolution, executed

This is the exact pattern later formalised as migrations. The up-change adds a `name` column to a products table that already holds rows; the change preserves data and describes cleanly afterwards:

```sql
ALTER TABLE go201_mig_products ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
```

Real output, including the table description after the change:

```text
ALTER TABLE
                      Table "public.go201_mig_products"
 Column |     Type      | Collation | Nullable |           Default
--------+---------------+-----------+----------+------------------------------
 id     | bigint        |           | not null | generated always as identity
 sku    | text          |           | not null |
 price  | numeric(12,2) |           | not null |
 stock  | integer       |           | not null | 0
 name   | text          |           | not null | ''::text
Indexes:
    "go201_mig_products_pkey" PRIMARY KEY, btree (id)
    "go201_mig_products_sku_key" UNIQUE CONSTRAINT, btree (sku)
Check constraints:
    "go201_mig_products_price_check" CHECK (price >= 0::numeric)
    "go201_mig_products_stock_check" CHECK (stock >= 0)
```

Note the design compromise visible in the output: the new column is `NOT NULL` only because it carries a constant default that existing rows can adopt instantly. If `name` had needed a real per-row value, the honest sequence would be: add nullable, backfill, then set `NOT NULL` — three steps the lab makes you perform on the capstone schema (adding `status` to products and orders, stock and audit timestamps).

### Guided lab

1. Evolve the Week 1 schema into `schema_v2.sql`: products gain `status` and `stock` (already present in the pack's seed — reconcile the difference and note it), orders gain `status` if missing, both gain audit timestamps (`created_at`, `updated_at`).
2. For every addition, choose the safe sequence (direct with constant default, or add–backfill–constrain) and say why.
3. Add one constraint that existing seeded data would violate (invent the data first), find the violating rows with a query, repair them, then add the constraint.
4. Write the schema-change risk log: each change, reversibility, data rewritten, rollback idea or forward-fix idea.


> ***Guided lab.***
>
> Expected checkpoint: the evolved schema holds all original data, every new constraint is satisfied by construction or by a documented repair, and your risk log names at least one change that cannot be safely reversed.


### Practice exercises

1. **(Core)** Choose types for a new domain — a clinic: patient date of birth, appointment instant, consultation fee, clinician notes, external lab payload. Justify each in one line.
2. **(Core)** Write the three-step sequence to add a mandatory `currency` column to a populated `orders` table where existing rows are all GBP but future rows may differ.
3. **(Core)** A teammate stores prices as `DOUBLE PRECISION` "because it is faster". Write the two-sentence correction, with a concrete arithmetic example.
4. **(Stretch)** Take a fact currently in a JSONB payload (delivery address on an order) and argue both sides: promote to columns, or keep in JSONB. Decide, and state what would change your mind.

### Deep dive: JSONB with its eyes open

JSONB is neither a sin nor a shortcut; it is a type with a specific competence — storing tree-shaped data whose shape varies or is owned by somebody else (a payment provider's webhook payload, a shipping carrier's response). Used there, it beats the alternatives honestly: modelling a third party's evolving payload as forty nullable columns is worse in every direction. The failure mode is not JSONB itself but **drift**: fields the provider sends become fields your code depends on, then fields you filter on, then fields a report groups by — each step reasonable, the sum a shadow schema with no constraints, no types anyone enforces, and no migration history.

The discipline that prevents drift is a promotion rule, stated in the design note and applied without exceptions: the moment a JSONB field is filtered, joined, grouped or constrained by business logic, it is promoted to a column in the next migration, and the JSONB copy is demoted to what it should have remained — the raw record. Promotion is cheap precisely because it is routine; it becomes expensive only when postponed until five services read the field.

Two smaller tools complete the picture. A generated column can surface one JSONB field as a real, indexable column while the payload remains the stored form — a middle step worth knowing exists. And a `CHECK` constraint can require the **presence** of keys a payload must have, giving raw storage a minimum contract. Both are judgment calls for specific cases; the promotion rule is the default they are exceptions to.

### Extended lab: one report, three constructions

Take the per-customer totals question — each customer's order count and spend, biggest spender first — and build it three ways. (1) A plain `GROUP BY` join. (2) A CTE that computes the totals first, then joins for the customer's details:

```text
       email       | orders | spent  
-------------------+--------+--------
 ada@example.com   |      2 | 358.49
 grace@example.com |      1 |  29.50
(2 rows)
```

(3) A scalar subquery in the select list per customer. Run all three; confirm identical results on the seed; then write the review paragraph: which construction would you ship, which would you reject in review and on what grounds (readability, the per-row execution the scalar form invites, where a filter on totals would naturally live). Add a fourth construction of your choosing — a window function computing each order's share of its customer's spend — and check its figures against the CTE's totals.

**Checkpoint:** three identical result sets, one differing construction, and a written preference you can defend — this is the Week 1 milestone's query-pack review, rehearsed.

### Common errors and pitfalls

- *`TIMESTAMP` without zone for instants.* Everything works in development on one machine in one zone; it fails across servers and daylight-saving boundaries.
- **One-shot destructive migrations.** Dropping and recreating is a development habit. In production the sequence is expand, backfill, switch, contract.
- **JSONB as a schema-avoidance strategy.** If you filter or join on it every day, it is a column that has not been promoted yet.

### Session summary

You can pick PostgreSQL types as deliberate decisions (exact decimals for money, zoned timestamps for instants, JSONB only for genuinely variable payloads) and evolve a live schema with expand-and-contract discipline, a validation-first approach to new constraints, and an honest risk log.


> ***Key points.***
>
> 
> - Types carry rules: `NUMERIC` for money, `TIMESTAMPTZ` for instants, columns for facts you query.
> - Expand and contract beats rewrite-and-pray for every significant change.
> - Validate existing data before adding the constraint that would reject it.
> 


### Recommended videos

- **Why Database Design Matters: Redundancy and Update, Insert, Delete Anomalies (SQL)** — GrowAsEngineers — approx 7:30 — https://www.youtube.com/watch?v=8m4n065ETsk — Its constraints references frame why evolved schemas keep enforcement in the database.
