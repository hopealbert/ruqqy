## Chapter 3 — Keys, constraints, and PostgreSQL DDL

**Objectives.** Translate a logical model into PostgreSQL DDL; choose key strategies; enforce domain rules in the database rather than relying only on application code.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Constraints are the last line of defence

Application validation is for user experience: fast feedback, friendly messages. Database constraints are for correctness: they hold when the writer is a buggy deploy, a hand-run script, a second service, or a future you who forgot the rule. Every business invariant that **can** be a constraint **should** be a constraint. Chapter 11 will show how Go code classifies the errors these constraints produce; this chapter creates them deliberately.

The working set:

- **PRIMARY KEY** — the row's identity; implies unique and not null. One per table.
- **FOREIGN KEY** — a column whose value must exist as a key in another table (or be NULL, if the column allows it — decide consciously). The referential action answers "what happens when the referenced row goes away": `RESTRICT` (refuse — the default and usually right for orders), `CASCADE` (delete children too — right for order items when an order is deleted), `SET NULL` (orphan the child — only when the relationship is genuinely optional).
- **UNIQUE** — no two rows share this value (customer email, product SKU).
- **NOT NULL** — the fact is mandatory. A column that allows NULL is a design statement that the fact may be unknown; Chapter 4 shows the query cost of that statement.
- **CHECK** — an arbitrary boolean rule per row: price not negative, quantity positive, status within a known set.
- **DEFAULT** — a value filled in when the writer does not supply one (`now()` for timestamps, `'pending'` for a new order's status). Defaults are conveniences, not constraints; they do not stop an explicit bad value.

#### Choosing keys

Surrogate keys (generated, meaningless — identity columns or UUIDs) decouple identity from business data: an email can change without every foreign key changing with it. Natural keys (SKU, email) are excellent **unique constraints** but risky **primary keys** precisely because business values change and leak meaning. This course uses `BIGINT GENERATED ALWAYS AS IDENTITY` for entity keys: compact, monotonic (which keeps index inserts localised — Chapter 14), and opaque. UUIDs earn their place when IDs must be generated outside the database or must not reveal sequence; know that random UUIDs scatter index inserts. Either way: never let application code invent integer IDs by counting.

#### Types that carry rules

- Money: `NUMERIC(precision, scale)` — exact decimal arithmetic. `79.99` is exactly 79.99. A binary floating-point column cannot promise that.
- Timestamps: `TIMESTAMPTZ` — stored in UTC, displayed in the session's time zone. Plain `TIMESTAMP` silently assumes somebody's zone; Chapter 7 returns to this.
- Text: `TEXT` unless a length limit is itself a business rule worth enforcing (`VARCHAR(n)`).
- Status fields: a `TEXT` column with a `CHECK` over the known set is simple, visible and migratable; native enum types are harder to evolve (Chapter 7).

#### Foreign keys and indexes

A foreign key does **not** automatically index the referencing column in PostgreSQL. "Show me this customer's orders" will scan without an index on `orders(customer_id)`. Creating that index is a design decision you make explicitly — Chapter 14 is built on it.

### Worked example: constraints firing, with real errors

The Chapter 1 schema was live when these three statements were run. Each was rejected, and the error names the constraint that did it:

```sql
INSERT INTO products(sku, name, price, stock) VALUES ('KB-01','Dupe',1,1);
INSERT INTO products(sku, name, price, stock) VALUES ('XX-01','Neg',-5,1);
INSERT INTO orders(customer_id) VALUES (9999);
```

```text
ERROR:  duplicate key value violates unique constraint "products_sku_key"
DETAIL:  Key (sku)=(KB-01) already exists.
ERROR:  new row for relation "products" violates check constraint "products_price_check"
DETAIL:  Failing row contains (6, XX-01, Neg, -5.00, 1, t, ...).
ERROR:  insert or update on table "orders" violates foreign key constraint "orders_customer_id_fkey"
DETAIL:  Key (customer_id)=(9999) is not present in table "customers".
```

Read the shape: the constraint **name** is in the message. Name your important constraints explicitly in DDL (`CONSTRAINT products_price_nonnegative CHECK (...)`) and Chapter 11's error mapping becomes a lookup, not a guessing game. The middle error also shows the whole rejected row — useful in development, and a reminder never to echo raw database errors to API clients (GO202's topic).

### Guided lab

1. Write `schema_v1.sql`: the DDL for the four capstone tables, with explicitly named constraints, from the Chapter 2 model — without copying Chapter 1.
2. Build a constraint-to-business-rule table: each constraint, the rule in plain English, the failure it prevents.
3. For each constraint, write one insert that violates it and record the actual error.
4. In a scratch schema, test each referential action: delete a customer who has orders under `RESTRICT`; delete an order and watch its items under `CASCADE`; make a relationship optional and observe `SET NULL`.
5. Revise any constraint whose behaviour does not match the stated business rule, and note the change.


> ***Guided lab.***
>
> Expected checkpoint: every named constraint has been violated on purpose at least once, and you can state the business rule each violation broke.


### Practice exercises

1. **(Core)** For a `payments` table (order, amount, method, paid_at), list the constraints you would declare and the rule behind each.
2. **(Core)** A colleague proposes making `products.sku` the primary key and dropping the surrogate `id`. Give two concrete scenarios where that hurts.
3. **(Core)** Which referential action is right for: order items when an order is deleted; orders when a customer is deleted; a product's optional category? Defend each.
4. **(Stretch)** Design the key strategy for an `orders` table in a system that will later split into services, and state what changes when IDs must be generated offline.

### Deep dive: what each referential action really commits you to

`RESTRICT` and `CASCADE` look like symmetric options; operationally they are different philosophies. `RESTRICT` says the parent is a fact other facts depend on — deleting a customer with orders is not a data operation, it is a business decision (refund? anonymise? archive?) that should arrive as its own process, not as a side effect of a delete statement. `CASCADE` says the child is a component: an order's items have no meaning, audience or lifecycle outside the order, so they share its fate. `SET NULL` says the relationship is genuinely optional and the child's life continues unlinked — appropriate for a category, dangerous for anything financial.

There is also a performance footnote that becomes a headline at scale: deleting a parent row requires finding its children. With `CASCADE` or `RESTRICT` alike, the database must locate referencing rows — and if the referencing column is unindexed (the default, as this chapter warned), every parent delete is a sequential scan of the child table. Teams discover this the day a cleanup job deletes ten thousand parents against an unindexed foreign key. The Chapter 14 index list for the capstone therefore includes the referencing columns of every foreign key in the schema, not as an optimisation but as a correctness-of-operations decision: the constraint defines the relationship, and the index makes the relationship affordable to enforce and to use.

### Extended lab: constraint audit of the seeded schema

Treat the running schema as an inherited codebase and audit it. (1) List every constraint on the four tables from the catalogue or describe output, classified: key, uniqueness, check, referential. (2) For each constraint, write the business sentence it enforces, in words a product manager would accept ("an order always belongs to a real customer"). (3) Find the gaps: name two business rules the schema does **not** enforce (candidates: an order with no items is representable; a negative quantity is prevented — verify; an order total can disagree with its lines). (4) For one gap, write the enforcement as DDL or explain, in the design-note style, why it belongs to the transaction layer instead of a constraint.

**Checkpoint:** your audit table has a business sentence for every constraint and a named owner (constraint, transaction, or report) for every gap. Chapter 23's milestone review repeats this audit against the final schema.

### Common errors and pitfalls

- **Validating only in the application.** The first hand-run fix-up script bypasses it. Constraints are not bureaucracy; they are the rule, enforced at the only place all writers share.
- *Reaching for `CASCADE` everywhere.* Cascading deletes are irreversible and invisible in code review of the deleting statement. Default to `RESTRICT`; cascade only where the child's existence is meaningless without the parent.
- **Unnamed constraints.** Auto-generated names like `products_price_check` are workable; deliberately named constraints make error mapping and migrations far easier to reason about.

### Session summary

You can express a logical model as DDL whose keys, uniqueness rules, checks, defaults and referential actions enforce the business rules for every writer — and you have watched each kind of constraint refuse bad data with a real PostgreSQL error.


> ***Key points.***
>
> 
> - Application validation is for feedback; database constraints are for correctness.
> - Surrogate identity keys for identity; natural values as unique constraints.
> - A foreign key guarantees integrity, not lookup speed — index referencing columns deliberately.
> 


### Recommended videos

- **Why Database Design Matters: Redundancy and Update, Insert, Delete Anomalies (SQL)** — GrowAsEngineers — approx 7:30 — https://www.youtube.com/watch?v=8m4n065ETsk — For the constraints reference in its description and the "one fact, one place" rule behind this chapter's DDL.
