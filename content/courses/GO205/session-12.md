## Session 12 — Data Operations: Migrations, Backups, and Disposable State

**Session 12 of 24 · about 2 hours (35 min theory / 85 min hands-on)**

**Objectives.** By the end of this session you can run migrations and backups as explicit release operations, explain exactly which parts of your system are disposable and which are not — and prove it by destroying the database volume and restoring the data, verified row by row.

### Theory: the one component you cannot redeploy

Everything so far in this course is replaceable: images rebuild, containers recreate, configuration re-supplies. Data is the exception. A lost image costs a rebuild; a lost production database costs the business. So data operations get release-grade treatment — planned, scripted, verified, and recorded in the runbook — and the state in your stack is classified honestly:


| **Component** | **State** | **Disposable?** |
| --- | --- | --- |
| API container | None (stateless by design) | Yes — recreate at will |
| Redis (cache role) | Derived data; rebuildable from PostgreSQL | Yes — losing it costs warmth, not truth |
| PostgreSQL volume | The orders. The system's memory. | **No** — backup or lose it |
| Uploads / object data | (Capstone-dependent) user content | No — same rule |


The Redis row deserves its sentence: ordersvc's cache is **cache-aside** — PostgreSQL is the source of truth, Redis holds copies with a 60-second TTL. That design decision (GO201/GO203 territory) is what makes the cache disposable. The day Redis holds the only copy of anything — a queue, a session store without backing — it moves to the "No" rows and inherits backup duties.

#### Migrations are a release step, not a boot behaviour

GO201 taught `golang-migrate` and migration craft. This course fixes the **operational** rule: migrations run as an explicit step of the release — the one-shot Compose service of Session 7 locally, a step in the deploy procedure on the server (Session 18) — never inside the application binary at startup. Three reasons, in ascending order of pain avoided: (1) two replicas booting simultaneously race to migrate; (2) a failed migration at boot crash-loops the service instead of failing the release where a human is watching; (3) boot-time migration makes rollback ambiguous — the old binary starts against a schema it may not understand, which is Session 18's data-compatibility question arriving uninvited. **Expand-and-contract** is the discipline that keeps rollbacks legal: migrations first add (expand: new column, nullable, dual-written), code follows that tolerates both shapes, cleanup comes in a later release (contract). A migration that drops a column the previous release still reads converts every rollback into a data incident.

#### Backup is a procedure with a verification step

`pg_dump` produces the backup; `pg_restore` consumes it; and neither fact means you **have** a backup. You have a backup when a restore has been performed and the data verified — recently, by the runbook, on a schedule. The course standard: custom-format dumps (`--format=custom`: compressed, selectively restorable, the format `pg_restore` speaks), taken by script, timestamped, stored off the database host, and **restore-tested** — Session 24 re-runs the test on the live deployment, because a backup procedure untested since Session 12 is a hope, not a procedure.

The scripts (syntax-verified, and the round trip itself executed during pack production):

```sh
#!/usr/bin/env bash
# backup.sh [output-file] — PostgreSQL backup as a release operation.
set -euo pipefail

: "${DATABASE_URL:?set DATABASE_URL to the database connection string}"
STAMP="$(date +%Y%m%d-%H%M%S)"
OUT="${1:-backups/orders-$STAMP.dump}"
mkdir -p "$(dirname "$OUT")"

pg_dump --format=custom --no-owner --file="$OUT" "$DATABASE_URL"
echo "backup written: $OUT ($(du -h "$OUT" | cut -f1))"
```

```sh
#!/usr/bin/env bash
# restore.sh <dump-file> — restore a backup.sh dump.
# --clean drops existing objects first: this REPLACES the database's
# contents. On production this is a deliberate, announced operation.
set -euo pipefail

: "${DATABASE_URL:?set DATABASE_URL to the database connection string}"
DUMP="${1:?usage: restore.sh <dump-file>}"
[ -f "$DUMP" ] || { echo "restore: no such file: $DUMP" >&2; exit 1; }

pg_restore --clean --if-exists --no-owner --dbname="$DATABASE_URL" "$DUMP"
echo "restored from: $DUMP"
```

#### Worked example: the round trip, executed

During pack production this exact procedure ran against a real PostgreSQL holding the Capstone schema and Session 8's seed data — the three development orders: Aisha (USB-C cable, 2, 2598 cents), Ben (notebook, 1, 499), Chen (desk lamp, 1, 3499). The sequence:

+ Migrations applied (000001 creates `orders`; 000002 seeds the three rows) — verified by query.
+ `backup.sh` wrote a custom-format dump (4.0K for this data volume — small because the format compresses, and because three orders are three orders).
+ The table was **dropped** — the destruction step, standing in for a lost volume.
+ `restore.sh` replayed the dump.
+ Verification query returned all three rows, ids, customers, items, and totals exact.

That is the entire discipline in one paragraph: backup, destroy, restore, **verify the content** (not "restore exited 0" — the rows themselves). The lab now makes you do it inside the Compose stack, where the destruction is the volume, and Session 24 repeats it against production.

### Deepening: backup policy, RPO/RTO, and the honest limits of pg_dump

Two terms turn backup talk into engineering. **RPO** (recovery point objective): how much data, measured in time, the business accepts losing — "we can lose at most an hour of orders". **RTO** (recovery time objective): how long restoration may take — "service back within thirty minutes of the decision to restore". This session's procedure implies an RPO of "since the last dump" and an RTO dominated by restore-plus-verification time on your data volume — which is why Session 24's drill **times** the restore: an RTO you have never measured is a wish. The policy that follows from the numbers, for a Capstone-scale system: dump on every release (Session 23's checklist enforces it) **and** on a daily schedule; retain seven daily and four release dumps off-host; restore-test monthly and after every schema change. Each clause is a sentence a small team can actually keep — a policy with forty clauses has zero.

The honest limit, named rather than hidden: `pg_dump` gives point-in-time **snapshots**, not continuous recovery. Between dumps, committed orders exist only in the live database. Closing that gap is **point-in-time recovery** — WAL archiving plus `pg_basebackup`, replaying the write-ahead log to a chosen moment — and it is deliberately beyond this course's scope: the recommended video for this session demonstrates it with the same honesty, labelling its PITR segments as not-run. Know the term, know the RPO your current procedure actually delivers, and let the ADR-style honesty of Week 4 record the gap if the business's RPO is tighter than your dumps. Engineering is mostly this: matching the mechanism to the number, and writing down where they do not yet match.

Format choice, settled for completeness: custom format (used by the scripts) supports selective and parallel restore and is the default for anything scripted; plain SQL dumps are for inspection and portability across major versions; directory format parallelises the **dump** itself at larger scales. The course standard is custom, and the runbook names the others so a future operator knows the choice was made, not inherited.

### Guided lab: migrations as a step, backup as a proof

(Learner-machine for the Compose operations; the dump mechanics are identical locally. Core lab 12.)

+ Confirm your stack runs migrations via the one-shot service (Session 7) — then remove the migration service temporarily and let the API boot against an unmigrated database. Read the failure, and write down why this failure belongs to the **release**, watched by a human, rather than to every replica at boot. Restore the service.
+ Take a backup of the running stack's database with `backup.sh` (from a tools container or the host — decide, and note the decision in the runbook; the stretch exercise in Session 8 built exactly the right vehicle).
+ Destroy: `docker compose down -v`, then `up` fresh, migrations and seeds applied.
+ Restore the backup into the fresh stack and verify: the three known orders, by content. Where a seed and a restore overlap, explain what the verification must account for.
+ Write the runbook entries: **Backup** (command, schedule, storage location), **Restore** (command, the announcement rule, the verification query), **Volume loss** (what is lost, what is not, in the classification table's terms).


> ***Guided lab.***
>
> 
> a destroyed volume, a restored database, and three verified rows; a migration failure demonstrated as a release event; and runbook entries a stranger could execute. Week 2's checkpoint assembles all of it — stack, configuration, secrets audit, and this restore — cold, from a clean checkout.
> 


### Practice exercises

+ **(Core)** Core lab 12's deliverables: migration-enabled stack plus the tested backup/restore runbook procedure.
+ **(Core)** Classify every component of **your** full Capstone (including the GO204 worker and any queues) into the disposability table, with the design reason for each "disposable" verdict. Any component whose classification surprises you gets a paragraph.
+ **(Core)** A migration adds a `NOT NULL` column with no default to a table the current release writes to. Walk the failure: deploy order, what breaks, why rollback does not save you, and the expand-and-contract rewrite that makes the change safe.
+ **(Stretch)** Extend `backup.sh` into a rotation: keep the newest seven daily dumps, name them unambiguously, and log each run's size and duration. Then answer honestly: where do the dumps **live**, and what failure takes both the database and its backups at once? (If the answer is "the same disk", fix the design, not the wording.)

### Common errors and pitfalls

- *`docker compose down -v` typed from muscle memory.* The `-v` removes named volumes — the database. It has its place (this lab uses it deliberately); as a reflex it is the most destructive command in the course. Many teams alias or guard it; at minimum, know it cold.
- **Backups that have never been restored.** An untested backup is a file of unknown content in a hopeful format. The restore test is not extra credit; it is the backup.
- **Seeds restored over production data.** Backup/restore and seed data live in different worlds (development vs recovery). The lab's overlap question trains the instinct: know which rows **should** exist after each operation, and check.
- **Application-boot migrations "because it is simpler".** Simpler until the second replica, the failed migration, or the rollback. The one-shot step is the simplicity that survives contact with production.

### Session summary


> ***Key points.***
>
> 
> Classify state honestly — caches are disposable, the database is not. Migrations are an explicit, watched release step, written expand-and-contract so rollback stays legal. A backup is a script plus a restore test with content verification; anything less is a hope stored in a file. Week 2 closes with the local platform complete. Week 3 puts it under automation and onto a server.
> 


### Recommended videos

- **PostgreSQL Backups and Point-in-Time Recovery: pg_dump, pg_basebackup, WAL Archiving, Restore Tests** — GrowAsEngineers, about 8 min. The restore test at 2:51 is this session's whole argument, demonstrated; the later segments preview point-in-time recovery honestly labelled beyond this course's scope. https://www.youtube.com/watch?v=tQkhbFl59wY
