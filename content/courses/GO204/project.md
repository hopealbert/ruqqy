## Course Project — Orders That Cannot Be Lost or Doubled

The GO204 project **is** the capstone milestone for the e-commerce order system, built across Sessions 22–23 and drawing on every week. Weight: 35% of the course grade.

### The brief

Deliver a two-part system, running locally, in which orders flow from checkout to fulfilment across a network boundary that fails in all the ways this course has catalogued — and reconcile exactly afterwards.

#### Part 1 — The gRPC inventory service

- Schema managed with `buf` (or protoc with the same generated artefacts): lint-clean, breaking-change check against a committed baseline in CI or a documented local gate.
- Methods: the unary surface (`GetStock`, `ReserveStock`, `CancelReservation`) plus one server-streaming and one client-streaming method, used meaningfully.
- The documented error model: a table of failures → codes → details → prescribed client actions, implemented on both sides.
- Deadline discipline: callers set budgets; handlers check remaining budget and honour context throughout.
- Interceptor chain in the course order (recovery → logging/metrics → auth stub), with request-ID correlation.
- Health by the standard protocol, per-service status; reflection gated by configuration.
- A test suite through the wire (bufconn), passing under `go test -race ./...`, including the 20-caller idempotency invariant and the deadline test.

#### Part 2 — The async order pipeline

- `PlaceOrder` writes order state + outbox row in one transaction; a polling relay publishes with stable message IDs and marks after publish ack; poison rows cannot wedge the relay.
- One JetStream stream; consumers for fulfilment (and at least one other) with explicit consumer configuration (ack policy, `AckWait`, `MaxDeliver`) defended in writing.
- Transactional dedup at every side-effecting consumer; dedup retention horizon stated and ≥ the replay horizon.
- A worker service with a job ledger, heartbeats for long jobs, bounded prefetch, and the Session 18 shutdown protocol.
- A DLQ fed by the max-deliveries advisory, parked with full context (payload, subject, stream sequence, deliveries, reason, timestamps), a depth alert, and a rate-limited replay tool.
- Retries and redelivery exist at exactly one layer per dependency path; the retry policy (classes, backoff, jitter, budget) is written down.
- The outage policy for inventory (Session 23's four clauses) implemented at checkout.

#### Acceptance (all demonstrated, none asserted)

1. **Chaos reconciliation:** 200 orders placed; relay killed mid-batch; 20 deliveries duplicated beyond the broker dedup window; one consumer killed holding un-acked deliveries; one poison order planted. Final buckets from the database: submitted = fulfilled + in-flight + dead-lettered; unexplained = 0; double-applied = 0.
2. **Relay kill:** between publish and mark, no event is lost (duplicates permitted and absorbed).
3. **Inventory outage:** with inventory down, orders are accepted under the policy; after recovery, two independent tallies (orders marked `stock_reserved`; units reserved at inventory) agree exactly — including the reconciler being killed and rerun mid-sweep.
4. **Repeat safety:** every mutating operation in the system is shown safe to repeat (test or drill evidence per operation, from the Session 14 table).
5. **The guarantee paragraph** for the whole system, in the Session 24 template, each clause citing its evidence.

### Deliverables

- The repository: schemas, services, pipeline, workers, tests, migrations, and a README that runs the whole system and the acceptance script from a clean checkout.
- Evidence pack: chaos-run reconciliation output; outage-drill tallies; the `go test -race ./...` output; one real `grpcurl` transcript (list, health, one call, one replayed call).
- Documents: the error-model table; the event catalogue + subject registry; the retry policy; the DLQ runbook (alert, triage verdicts, replay procedure); ADRs for the gRPC boundary, the outbox adoption, and Session 21's "next boundary" decision; the Kafka critique from Session 20.

### Marking rubric (35% of course grade)

- **Correctness under failure (40% of project mark).** The acceptance criteria are the mark scheme. A system correct only when nothing fails earns at most half of this component (the course's standing rule).
- **Guarantee literacy (20%).** The guarantee paragraph and design documents state scopes and mechanisms precisely; any use of "exactly-once" without the delivery/effects distinction caps this component at half.
- **Error and deadline discipline (15%).** Error-model table implemented on both sides; budgets propagated and observable in the drill evidence.
- **Operability (15%).** Health, structured logs with correlation, DLQ alerting, ledger completeness.
- **Code and test quality (10%).** Generated code unedited; suite runs under `-race`; chaos steps named with their target defences.

### Reference solution outline

The pack's production codecheck follows this architecture exactly, and its captured outputs are quoted throughout Sessions 22–23: a bufconn-tested inventory service (in-memory store; PostgreSQL variant per Session 23's design), a PostgreSQL outbox + polling relay with stable `outbox-<id>` message IDs, JetStream consumers with transactional insert-first dedup, an advisory-driven DLQ parker with a replay tool, and a worker service whose SIGTERM drill and job ledger are Session 18's worked example. Its chaos run reconciled 200/200 with 20 duplicates absorbed and 0 unexplained; its outage drill reconciled 10/10 across two independent tallies. Your implementation may differ in shape; it may not differ in the standard of evidence.
