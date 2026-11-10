## Chapter 23 — Capstone Integration II: The gRPC Inventory Service

### Objectives and time budget

Time: 2 hours — 30 minutes theory/design review, 90 minutes hands-on. Marked ⚠ critical lab (L24: the outage-and-recovery drill). By the end you can: run the finished inventory service as the pipeline's synchronous dependency; execute its documented outage policy end to end; and reconcile stock across the service boundary after a real outage and recovery.

### The service, finished

The inventory service at milestone state is the sum of Week 1 plus Session 14: schema under `buf` breaking-change discipline (Session 2); unary + server-streaming + client-streaming methods (Sessions 3, 6); the documented error model with details (Session 4); deadline budgeting at its callers (Session 5); interceptor chain — recovery, logging, auth stub (Session 7); health by the standard protocol and a `-race` bufconn suite (Session 8); idempotent reservation with stored outcomes and mismatch rejection (Session 14). Nothing in this session is new mechanism; the session is about the service **in the system** — as a dependency that will fail.

### The outage policy, as a designed artefact

"In inventory is down, checkout degrades" is a wish. The milestone's policy is a document with four clauses, each testable:

1. **Detection:** checkout's inventory client uses an 800 ms budget (Session 5). `Unavailable` or `DeadlineExceeded` beyond a small retry allowance (Session 15: `Unavailable` only, policy C parameters, keyed calls only) triggers the policy — not the first slow call, and never for `FailedPrecondition` (a business answer, not an outage).
2. **Degradation:** the order is accepted and marked `accepted_pending_stock`; the customer sees "processing", never a false promise and never a spurious failure. Stock is **not** optimistically reserved.
3. **Catch-up:** a reconciler (the Session 18 worker shape) sweeps `accepted_pending_stock` orders once inventory reports health `SERVING` (Session 8's protocol, consumed as designed), reserving with the order's stable reservation ID (`cap-order-<n>` — Session 14 keys, so a half-completed sweep is safe to rerun).
4. **Reconciliation:** after recovery, reserved total per product at inventory must equal the count of `stock_reserved` orders in the order store. Disagreement is an incident with a number attached, not a mystery.

### Worked example: the outage drill (L24)

**Output** (reference run — inventory genuinely down, then started, then swept):

```
PART 2 — inventory down: place order cap-order-1 with stock check
  ReserveStock -> code=Unavailable after 800ms (inventory is down)
  policy applied: order accepted, marked accepted_pending_stock (customer told 'processing')
PART 2 — inventory restored; reconciling 10 pending orders
  reserve cap-order-1 (reservation cap-order-1) -> OK; order marked stock_reserved
  ...
  reserve cap-order-10 (reservation cap-order-10) -> OK; order marked stock_reserved
RECONCILIATION Part 2
  orders stock_reserved: 10
  inventory reports reserved=10 for SKU-1 (on_hand=100)
  counts agree: the outage delayed reservations; it lost none of them
```

Read the two counts as the drill's verdict: the order store's view (10 orders reserved) and the inventory service's view (10 units reserved against SKU-1) are **independent** tallies kept by **different systems** — their agreement after an outage is the strongest evidence the milestone produces, because a divergence anywhere in the chain (a lost order, a double reservation, a sweep that skipped) breaks it. Note also what made the sweep safe to run at all: reservation IDs derived from order IDs, so rerunning the reconciler after its own crash replays stored outcomes (Session 14) instead of double-reserving.

### The PostgreSQL move

The labs' inventory store is in-memory; the milestone's stretch (and the reference implementation's design) moves the same semantics onto PostgreSQL: the reservations table keyed by `reservation_id` (the unique constraint **is** Session 13's dedup discipline at the RPC layer), stock updates in the same transaction as the reservation insert, and the race in the 20-caller test answered by the constraint rather than a mutex. The bufconn suite must pass unchanged against the PostgreSQL-backed implementation — that invariance is the proof the semantics live in the design, not in the storage accident. (Local verification in this pack's environment exercised the in-memory implementation; the PostgreSQL dedup mechanics it relies on are Session 13's, executed against the real database.)

### Guided lab: break it, recover it, reconcile it

+ Wire checkout's inventory client to the policy: budgets, retry rules, the `accepted_pending_stock` path. Unit-test the policy's trigger conditions against the error model (each code from Session 4 → policy action).
+ Run the outage drill at 10 orders, then at 100 with 5% of reservations hitting genuine `FailedPrecondition` shortfalls mixed in (those must NOT enter the pending sweep as outages — they are business outcomes awaiting stock or rejection per the order flow). Reconcile both tallies.
+ Crash the reconciler mid-sweep (kill it after ~half the reservations) and rerun it. Final tallies must still agree exactly; identify the mechanism (stable reservation IDs + stored outcomes) in your evidence notes.
+ Milestone assembly: re-run the Session 8 suite (`go test -race ./...`), the scenario client, and the drills from Sessions 22–23 back to back as one acceptance script. Its output, with the ADRs and the Kafka critique, is the Week 4 checkpoint submission, ahead of Quiz 4.


> ***Guided lab.***
>
> 
>   Checkpoint: both tallies agree after outage, recovery, shortfall mixing and a mid-sweep reconciler crash; the acceptance script runs end to end green; and your policy document's four clauses each cite the drill line that proves them.
> 


### Practice exercises

- **Core:** During the outage, a customer cancels a `accepted_pending_stock` order. Specify the states and the sweep's behaviour when it later reaches that order, such that no reservation is made and no tally diverges.
- **Core:** Inventory is **up** but its database is slow: calls return `DeadlineExceeded` at 800 ms while actually succeeding server-side 200 ms later. Walk the policy: what state do orders enter, what does the sweep do, and which session's mechanism prevents double reservation when the original call secretly landed?
- **Stretch:** Replace the in-memory store with PostgreSQL per the design above. Keep the suite green, then re-run the 20-caller concurrency test and compare its evidence (constraint violations absorbed) with the mutex version's.

### Common errors and pitfalls

- **Degrading on any error.** `FailedPrecondition` entering the pending sweep turns business rejections into infinite reconciliation work. The policy triggers on availability signals only.
- **Optimistic reservation during outage.** Marking stock reserved without the service's answer fabricates the very tally the reconciliation trusts. Accept now, reserve later, reconcile always.
- **A sweep without stable keys.** Rerunning a crashed reconciler must be boring. If rerun behaviour needs a runbook paragraph, the keys are wrong.
- **Reconciling in one direction.** Checking only "orders say reserved" against nothing, or only the service's count. The evidence is two independent tallies agreeing.

### Session summary

The synchronous half meets the same standard as the async half: a written outage policy with testable clauses, degradation that preserves truth, a key-safe reconciler, and two independent tallies agreeing after real failure. The milestone is complete. Session 24 closes the course: guarantees restated, judgement consolidated, and the exam.


> ***Key points.***
>
> 
>   - An outage policy is clauses with tests: detection, degradation, catch-up, reconciliation.
>   - Degrade on availability signals, never on business answers.
>   - Reconcilers rerun safely or they are incidents waiting for a crash: stable keys, stored outcomes.
>   - Two independent tallies agreeing is the strongest evidence a distributed system can offer.
> 


### Recommended videos

No separate video was verified for this session. The drill is the content; Session 5's verified video (**The Bug That Charges Your Card Twice** — The Hot Path, 9:10 — https://www.youtube.com/watch?v=hLoIWC2NSNI) is the right warm-up for the slow-database exercise above.
