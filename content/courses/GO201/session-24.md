## Chapter 24 — Capstone build II: Redis cache, performance pass, and data-layer review

**Objectives.** Complete the GO201 capstone milestone; audit performance and integrity; explain and defend the resulting data design.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Finishing the milestone: cache, pools, plans

The final integration connects Chapter 21–22's cache to the capstone catalogue exactly as designed there: cache-aside reads for product detail and the featured list, course key convention, per-class TTLs from your decision table, invalidation strictly after committed product writes, and fail-open behaviour when Redis is unavailable. The capstone's pool settings are set from Chapter 12's arithmetic for a single service instance, with the reasoning recorded — a future GO205 deployment will revisit them with real instance counts, and the note you leave is what makes that revisit engineering rather than archaeology.

The performance pass is a checklist, not a fishing trip: run `EXPLAIN (ANALYZE, BUFFERS)` over the critical query list (product by SKU; customer history; pending-orders queue; order detail with items; the revenue report), confirm each plan is the shape Chapter 15 taught you to expect **at the milestone's data volume**, and fix only what the evidence indicts — one index addition to the migration chain, with before-and-after plans, beats three speculative ones.

#### Operational honesty: backup, retention, limits

A data layer you cannot restore is a liability with good test coverage. At recipe level: `pg_dump` produces a logical backup of schema and data; restoring it into a scratch database and running the test suite against the restore is the rehearsal that proves the backup is real. For this pack, a dump of the migration-built tables was produced and verified as a file artefact (150 lines of restorable SQL for the two-table rehearsal schema) — your lab does the same for the full capstone schema and restores it. Retention and destructive change get the same plain treatment: state what is kept, what is deleted and when, and which operations (a `DELETE` without a `WHERE`, a down migration in production) require a second pair of eyes by policy.

Finally, the data-design note — the milestone's written defence. It records: the invariants and where each is enforced; transaction boundaries and isolation choices; index choices with their plan evidence; cache keys, TTLs and invalidation rules; known limits (single-instance pool assumptions, the residual invalidation race and its bound, reporting queries kept handwritten) and the concerns deliberately deferred to GO202–GO206. A reviewer should be able to attack the design from the note — that is what makes it a defence document rather than a summary.

### Worked example: the milestone's evidence, assembled

The components you have already executed, now read as one acceptance story:

```text
-- Migrations apply in order and describe the target shape (Chapters 7, 13)
CREATE TABLE / CREATE TABLE / ALTER TABLE  ->  products with id, sku, price, stock, name

-- Placement invariants under success and refusal (Chapter 12)
first order id: 6 err: <nil>
second order insufficient: true err: insufficient stock
mouse stock after: 0

-- Invariant test, automated (Chapter 19)
--- PASS: TestPlaceOrderInsufficientStockRollsBack (0.11s)

-- Cache correctness across a committed write (Chapters 21-22)
call 1: {SKU:KB-01 Name:Keyboard Price:79.99} via cache MISS -> DB fill
call 2: {SKU:KB-01 Name:Keyboard Price:79.99} via cache HIT
ttl seconds (approx): 60 db fills: 1
after price update + invalidate: {KB-01 Keyboard 84.99} via cache MISS -> DB fill

-- Plan evidence at volume (Chapter 14)
Seq Scan  20000 rows, 1.625 ms  ->  Bitmap Index Scan, 0.271 ms, after one workload-named index
```

Each line is a claim with an artefact behind it. The demonstration you prepare in the lab strings them together live: migrate from empty, place an order, refuse one, race for the last unit, change a price and watch the cache, stop Redis and keep serving.

### Guided lab

1. Connect the cache to the capstone catalogue (detail plus featured list) with your TTL table and invalidation rules; run the Chapter 22 outage test against the assembled system.
2. Run the critical-query plan checklist at a generated volume; fix what the evidence indicts via a new migration; save before-and-after plans.
3. Perform the backup-and-restore rehearsal: dump the capstone database, restore into a scratch database, run the integration suite against the restore.
4. Execute the full acceptance sequence from an empty database — migrations, seeds, tests, demonstration — and write the data-design note.


> ***Guided lab.***
>
> Expected checkpoint: the GO201 milestone demonstrates end to end — schema and migrations reproducible, transactional placement passing success, failure and race cases, catalogue cache invalidating only after commit, correct reads with Redis stopped, and a design note a reviewer can argue with.


### Practice exercises

1. **(Core)** Write the known-limits section of your design note: at least four honest limits, each with the course or event that revisits it.
2. **(Core)** From your plan checklist, pick the query closest to a pathological shape and write its full diagnosis-and-evidence paragraph.
3. **(Core)** State the restore objective you rehearsed (what was dumped, how long restore took, what the suite proved) and one way the rehearsal could have failed silently.
4. **(Stretch)** Draft the handover paragraph for GO202's author (who is also you, in the parallel seat): what the data layer guarantees, what it pointedly does not, and where authentication data should and should not live.

### Deep dive: what the next five courses will do to this data layer

GO202 arrives with identity: users, credentials and sessions will need tables, and the design choices made here — surrogate keys, checked status sets, exact timestamps — determine whether that addition is a migration or a renovation. GO203 will then take the data package you assembled in Chapter 19 and restructure it behind ports and adapters; the one-query-one-home rule and the error taxonomy are what make that restructure mechanical rather than archaeological. GO204 will ask the hardest question of this layer: what happens when order placement must also **announce** itself to other systems — and the answer (the transactional outbox, foreshadowed in Chapter 8's idempotency discussion) only works because placement is already one honest transaction. GO205 will put the pool arithmetic of Chapter 12 under real instance counts, and GO206 will turn this chapter's plan checklists and fill counters into continuous signals.

None of that requires clairvoyance today. It requires the properties this course graded: invariants enforced in the database, transactions with clean boundaries, migrations that rebuild from nothing, and written reasons for every performance and caching decision. A data layer with those properties can be restructured, distributed, deployed and observed. A data layer without them can only be rewritten — usually during an incident. That is the whole argument of GO201, and you have now built the first kind.

### Extended lab: back up, restore, rehearse the worst morning

(1) Take a logical backup of the lab database with `pg_dump` and inspect the file: it is a script — schema statements, data statements, the migration version state included. (2) Restore it into a fresh database under a different name and run the count queries and one placement test against the restore: a backup is only a backup when a restore has succeeded, so this step **is** the lab; everything before it was preparation. (3) Write the restore runbook entry: source file, target, commands, verification queries, expected figures, and the honest recovery-point sentence (a nightly dump loses a day; say so). (4) Then the clinic's final exercise: pick the single worst query from your Week 3 report, write its incident-style review — symptom, plan evidence, diagnosis, fix, verification plan on restored data — as if it had paged you at 3 a.m.

**Checkpoint:** a restorable backup **proved** by a restore, a runbook entry a tired colleague could follow, and one incident review that would survive being read out in a post-mortem.

### Common errors and pitfalls

- **Declaring performance done by feel.** The checklist is plans and numbers, or it did not happen.
- **A backup that has never been restored.** An untested dump is a hope in a file. The rehearsal is the deliverable.
- **A design note that lists tools.** Tools are not decisions. Invariants, boundaries, evidence and limits are.

### Session summary

The GO201 capstone milestone is complete: a migrated schema, transactional order placement that survives failure and concurrency, a Redis cache that is fast **and** honest, a measured performance pass, a rehearsed restore, and a design note that defends all of it. You now hold EO4 in working form — the data layer every later Semester 2 course will build on, restructure, distribute, deploy and instrument.


> ***Key points.***
>
> 
> - Finish with evidence: plans, invariant tests, outage tests, a restored backup.
> - The design note records decisions and limits, not tool names.
> - Correctness survives the cache vanishing; performance is a checklist with numbers.
> 


### Recommended videos

- No new video is assigned for the final session; the course's verified set (see the video index in Appendix F) is your revision list — in particular the EXPLAIN ANALYZE method video (Chapter 15) before the plan checklist, and the caching-layer video (Chapters 20–22) before the outage test.
