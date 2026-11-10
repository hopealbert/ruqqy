## Chapter 13 — Versioned migrations with `golang-migrate`

**Objectives.** Convert an evolving schema into a controlled migration history; apply, inspect, and recover from migrations predictably.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Why ad hoc DDL is not schema management

Until now you have run DDL by hand and by script. That works for one developer and one database. It fails the moment there are two of either: which changes has the staging database had? In what order? Can a fresh environment reach the same shape? A **migration** answers all three: schema change as a numbered, versioned, append-only history of small files, applied by a tool that records how far each database has got.

`golang-migrate` conventions: each change is a pair of files, `<version>_<name>.up.sql` and `<version>_<name>.down.sql`, in one directory. Versions are sequential (or timestamped); the tool stores the current version — and a **dirty** flag — in a bookkeeping table in the target database. `migrate up` applies pending ups in order; `migrate down` applies downs; `migrate version` tells you where a database stands; `migrate force <version>` is the manual recovery lever described below.

#### The honest rules

- **Up migrations are the product.** Down migrations are a development convenience and a partial safety net. Any change that destroys or transforms data (dropping a column, rewriting values) cannot truly be undone by a down file — the data is gone. Production discipline therefore treats deployment rollback as **forward-fix**: a new migration that repairs, written with the same care.
- **Dirty state is information, not corruption.** If a migration fails halfway, the tool marks the version dirty and refuses to continue. PostgreSQL applies most DDL transactionally, which limits the blast radius, but a multi-statement file can still be part-applied where transactional DDL does not reach. Recovery is a manual sequence: inspect what actually applied, finish or undo it by hand, then `force` the version to the truthful value. The lab makes you do this once in a scratch database so the first time is not in production.
- **Migrations are a deployment step.** Run them explicitly — in the release pipeline or a one-shot job, before the new code starts — never lazily inside request handlers, and never concurrently from several app instances racing to be first. Seed data for development belongs in fixtures or clearly-named seed migrations, kept separate from production data concerns.
- **Never edit an applied migration.** Other databases have recorded its version and checksum of history; changing the file forks reality. Corrections are new migrations.

### Worked example: a real migration chain, executed in order

These are the exact files used to verify this chapter, in `golang-migrate` format, applied in version order to a real PostgreSQL database:

```sql
-- 000001_create_customers_products.up.sql
CREATE TABLE IF NOT EXISTS go201_mig_customers (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email TEXT UNIQUE, full_name TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS go201_mig_products (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  sku TEXT NOT NULL UNIQUE,
  price NUMERIC(12,2) NOT NULL CHECK (price >= 0),
  stock INT NOT NULL DEFAULT 0 CHECK (stock >= 0));
-- 000001_create_customers_products.down.sql
DROP TABLE IF EXISTS go201_mig_products;
DROP TABLE IF EXISTS go201_mig_customers;
-- 000002_add_product_name.up.sql
ALTER TABLE go201_mig_products ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
-- 000002_add_product_name.down.sql
ALTER TABLE go201_mig_products DROP COLUMN IF EXISTS name;
```

Real output from applying the chain in order and describing the result (abridged — full description in Chapter 7):

```text
CREATE TABLE
CREATE TABLE
ALTER TABLE
                      Table "public.go201_mig_products"
 Column |     Type      | Collation | Nullable |           Default
--------+---------------+-----------+----------+------------------------------
 id     | bigint        |           | not null | generated always as identity
 sku    | text          |           | not null |
 price  | numeric(12,2) |           | not null |
 stock  | integer       |           | not null | 0
 name   | text          |           | not null | ''::text
```

In your environment the same history is driven by the tool (commands for the learner's machine, where the CLI is installed):

```sh
migrate -path ./migrations -database "$DATABASE_URL" create -ext sql -dir ./migrations -seq add_product_status
migrate -path ./migrations -database "$DATABASE_URL" up
migrate -path ./migrations -database "$DATABASE_URL" version
migrate -path ./migrations -database "$DATABASE_URL" down 1
```

### Guided lab

1. Split your capstone `schema_v2.sql` into a sequence of at least four migrations (base tables; constraints and indexes; seed fixture strategy decided and documented).
2. From an empty database, migrate up; inspect the recorded version; migrate down one step and back up; rebuild from empty a second time to prove determinism.
3. In a scratch database, manufacture a dirty state: start a migration whose second statement fails, observe the dirty flag, inspect what applied, repair by hand, and `force` the truthful version. Write the recovery as a runbook paragraph.
4. Take one destructive change (dropping a column your v1 code used) and write the forward-fix plan instead of trusting the down file.


> ***Guided lab.***
>
> Expected checkpoint: a reviewer can take an empty database to the capstone schema using only your migration directory and README, and your runbook covers dirty-state recovery from experience, not from documentation memory.


### Practice exercises

1. **(Core)** Decide whether each proposed down migration is safe — dropping a just-added nullable column; reversing a data backfill that merged duplicate customers; restoring a dropped table — and write the forward-fix alternative for each unsafe one.
2. **(Core)** A teammate edits migration 000003 after it shipped to staging "to fix a typo in a column name". Explain the two ways this breaks, and the correct procedure.
3. **(Core)** Write the expand-and-contract migration sequence (as numbered file names with one-line purposes) for renaming `full_name` to `display_name` on a live customers table.
4. **(Stretch)** Argue the versioning scheme: sequential integers versus timestamps, for a team of five with parallel branches. Pick one for the capstone and defend it.

### Deep dive: migrations in a deployment, minute by minute

A production release with a schema change runs in an order that respects one fact: for some minutes, old code and new schema — or new code and old schema — must coexist. Expand-and-contract (Chapter 7) is what makes coexistence possible; the migration step's placement in the pipeline is what makes it actual. The safe sequence: run migrations (the expand step) against the production database; deploy the new code, which tolerates both shapes by design of the change; verify; and run the contract step in a **later** release, once no running code can still reference the old shape. Reversing the order — code first, schema second — creates a window where new code queries columns that do not exist yet, the single most common self-inflicted migration outage.

Two more disciplines complete the picture. Migrations must be **fast or explicitly scheduled**: a migration that rewrites a large table inside the deployment pipeline extends the release and holds locks while it does (Chapter 9's lock awareness applies to DDL — an `ACCESS EXCLUSIVE` lock queues behind one long reporting transaction, and then every application query queues behind the DDL; this is why experienced teams set a lock timeout on migration sessions and rehearse big changes against a restored copy, Chapter 24's rehearsal habit). And migrations must be **observable**: the deployment records which version it applied, so that "which schema is production on" is a query, not an investigation. The tool's version table exists for exactly this; the runbook habit is to read it before and after every release.

### Extended lab: the rehearsed rollback

(1) Apply the full chain to a scratch database with the `migrate` CLI, then step **down** one version and confirm, from the catalogue, that 000002's column is gone and its data went with it — write the sentence the runbook needs: what a down migration destroys, stated before anyone runs one in anger. (2) Step back up and confirm the chain is whole. (3) Manufacture the dirty state in the scratch database (force the version dirty, as the troubleshooting appendix describes), diagnose it from the version table, repair it with `force`, and write the incident note: cause, detection, repair, and the prevention (a migration session lock timeout, per the deep dive). (4) Time the full from-empty chain; if it is slow enough to matter in a deployment, say why in the note.

**Checkpoint:** up, down, up, dirty, repaired — five states visited deliberately in scratch, none of them first met in production. The CLI transcript belongs in the lab note as evidence; if any step in your environment cannot run the CLI itself, the pack's standing honesty rule applies: record what was executed and what was rehearsed by applying the files directly, and never blur the two.

### Common errors and pitfalls

- **Running migrations from application startup in every instance.** Instances race; the deployment step exists precisely to serialise this.
- **Believing the down file.** Test downs in development, plan forward-fixes in production.
- **Putting seed data in production migrations.** Environments diverge; seeds are fixtures with their own lifecycle.

### Session summary

You can express schema evolution as an append-only, numbered migration history, drive it with `golang-migrate`, recover a dirty database by inspection and `force`, and state honestly which changes no down file can undo — the discipline Chapters 23 and 24 will apply to the capstone.


> ***Key points.***
>
> 
> - Migrations are history: append-only, numbered, never edited after application.
> - Dirty means "a human must look" — inspect, repair, then force the truthful version.
> - Rollback in production is a forward fix wearing a plan, not a down file.
> 


### Recommended videos

- **Complete REST API in Go — Build an Event App (Gin, JWT, SQL, Swagger)** — Level Up Go — approx 2:04 — https://www.youtube.com/watch?v=ERZadn9artM — Watch the migrations segment at 4:07 for the `golang-migrate` workflow in a real project layout, then compare its discipline with this chapter's rules.
