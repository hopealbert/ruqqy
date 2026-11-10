## Appendices

### Appendix A — Exercise solutions (model answers)

Solutions are deliberately concise: they state the design and the reasoning. Where a chapter's lab built the artefact, the solution points at the property to verify rather than re-listing code.

#### Session 1
- **Payment timeout enumeration:** final states: charged once (first attempt landed, reply lost; retry charged again → charged twice; or retry's reply also lost), charged twice with the client believing one/zero charges, charged once correctly, charged zero times (all attempts lost pre-processing). The client can distinguish only "at least one reply received". Undistinguishable pairs — (charged once, reply lost) vs (never charged) — are the point: without an idempotency key the client cannot safely retry at all.
- **Stretch (concurrency):** throughput scales sub-linearly; first bottleneck is typically connection/loopback stack and server accept behaviour, then CPU in serialisation — the fallacy-2 lesson becomes "latency per call is fixed-ish; parallelism buys throughput until a shared resource saturates".

#### Session 2
- **CancelReservation:** fresh numbers only (e.g. request fields 1–2, response 1–3), enum with `RESERVATION_STATUS_UNSPECIFIED = 0`. Any solution reusing a live number fails regardless of neatness.
- **Delete-field review:** two mistakes — (1) deleting without reserving number 2 lets a future field inherit the number and silently reinterpret old bytes; (2) renaming does not need a new field at all: names are not on the wire, so `product_id` could simply have been renamed in place. Correct procedure: rename in place if only the name is wrong; if the meaning must change, deprecate + reserve 2, add `sku` at the next fresh number.

#### Session 3
- **Graceful shutdown:** `GracefulStop` in a goroutine + `time.AfterFunc(5s, Stop)`; the in-flight slow call completes, new calls get `Unavailable` — that pair of observations is the pass evidence.
- **Ports/seeds behind flags:** fallacy 5 (topology changes) and fallacy 6 (one administrator) — configuration must not be compiled in.
- **Stretch:** one `ClientConn` multiplexes all 100 goroutines over a small number of HTTP/2 connections — the server log shows one peer address; connection count ≠ caller count.

#### Session 4
- **Discontinued product:** `FailedPrecondition` with `ErrorInfo{reason: PRODUCT_DISCONTINUED}`; client action: surface "no longer available", do not retry. Rejected: `NotFound` (the product exists — the catalogue must still render it), `InvalidArgument` (the request could never be fixed by the caller into a reservable one — well, it could pick another product, but the **request as addressed** is state-refused, which is the precondition family; the permanent-ness is carried by the reason constant).
- **ResourceExhausted + RetryInfo:** count outstanding reservations per product under the same lock; return `ResourceExhausted` with `RetryInfo{retry_delay: 2s}`; client honours it once, then surfaces.
- **Stretch:** codes and reason discipline survive; `errdetails` types do not — which is why the contract's load-bearing parts are the code + documented reason semantics, with details as refinement.

#### Session 5
- **Budget allocation (1 s promise):** e.g. API keeps 80 ms own work + 120 ms reserve; orders granted 500 ms of which it keeps 100 ms and grants inventory 400 ms; inventory grants PostgreSQL 250 ms. The exact split is defensible if it sums, reserves exist, and each hop checks remaining budget. First measurement on breach: per-hop latency histograms (where the budget is actually spent), not error counts.
- **Stretch (watch leak):** if the handler selects only on its send path and never on `ctx.Done()`, a disconnected watcher leaks the goroutine and the watcher registration forever; the fix is the `select` on both, which the worked example shows.

#### Session 6
- **ListProducts:** unary is fine at 10 and defensible at 10,000 (one fat message); at 1,000,000, streaming wins on memory, time-to-first-item and cancellation — the answer must name message size and client memory, not fashion.
- **Bidi import acks:** new questions: two directions of failure, ack ordering vs line ordering, who closes first, and whether acks are cumulative or per-batch — any complete answer raises at least the first two.
- **Stretch:** drop onset depends on mutation rate vs watcher read rate; buffer 16 absorbs bursts of 16 — sizing is burst tolerance, not throughput.

#### Session 7
- **Metrics interceptor:** counters keyed by (method, code); expose read-only; the burst evidence is the counters summing to the client's call count.
- **Stream logging:** log at start/end with a `SendMsg`-counting wrapper — counting is O(1) per message; logging each is O(payload) I/O per message and can backpressure the stream it observes.
- **Stretch:** token bucket per method (rate + burst), excess → `ResourceExhausted` + `RetryInfo`; tune so the Chapter 3 client's legitimate burst passes.

#### Session 8
- **Dependency-aware health:** background refresher every ~3 s sets status; probes read the cached status — 10 probes during a 10 s outage cost ~3–4 downstream checks, and status flips to `NOT_SERVING` within one refresh interval.

#### Session 9
- **Queue-for-payments counter-analysis:** the caller loses the authorisation answer, so checkout cannot complete synchronously; the order gains `payment_pending` + a reconciler/webhook path; the user experience becomes "order placed, payment confirming". It becomes right when the business accepts async payment confirmation as the product behaviour (common for invoices/BACS, wrong for card-present checkout).
- **Analytics retention:** a retained stream/log shape; retention ≥ max downtime + replay margin. A month of downtime ⇒ retention measured in months or an explicit snapshot+delta bootstrap; "the broker will keep it" stops being a plan.

#### Session 10
- **Queue-group phantom worker:** with core NATS, roughly 1/4 of jobs are delivered to the faulty worker and vanish, silently — no store means no redelivery and no DLQ. The catching signal is end-to-end (jobs published vs effects recorded) — Chapter 9's reconciliation instinct — since broker metrics show "delivered" happily.
- **Stretch (scatter-gather):** new failure modes: replies after the window (ignored work), duplicate responders quoting the same underlying capacity, and the requester becoming a synchronisation point — plus deciding what "no replies" means vs "all replies lost".

#### Session 11
- *`AckWait` for payments (avg 800 ms, p99 6 s):* `AckWait` must exceed p99 handling with margin — ~15–30 s — with `InProgress` heartbeats if the tail is longer. Too short: a slow, healthy payment is redelivered and processed concurrently (duplicate charge risk lands on dedup). Too long: a real crash delays redelivery by the full wait; that cost is bounded and visible, the duplicate cost is neither — err long + heartbeat.
- *`AckAll` defect:* worker finishes message 9 of 10 in flight, acks it, and `AckAll` acknowledges 1–8 whose goroutines are still running; a crash now loses the unfinished ones permanently — they were "processed" as far as the broker is concerned.
- **Stretch (analytics config):** differences: much larger max pending/bytes, deliver policy all, longer `AckWait` tolerance, retention-driven — lag is acceptable, loss is not; `MaxDeliver` still capped with a park path.

#### Session 12
- **Loyalty points:** interleavings: both publishers independent ⇒ `Paid` and `Cancelled` in either observed order, plus redelivery duplicates of either. Unsafe as written. Redesign: consumer records per-order event state (keyed, dedup'd), grants points only from a state machine that treats `Cancelled` as absorbing regardless of arrival order, and reconciles grants against final order state.
- **Dedup window vs 10-minute retries:** duplicates are guaranteed for retries landing after minute 2; the absorbing layer is the consumer's dedup store keyed on the event ID — stated in the design, not discovered in production.
- **Stretch (per-key sequencing):** buffer out-of-order arrivals per key up to a bounded wait (e.g. 30 s), then proceed-with-gap-flag + alert; the guarantee being provided is per-key order **tolerance with detection**, not order itself.

#### Session 13
- **Single-transaction merge:** `BEGIN; INSERT dedup (conflict → ROLLBACK, ack as duplicate); apply effect; COMMIT; ack.` The test: force the effect to fail (e.g. a constraint) → the key insert rolls back → redelivery reprocesses successfully. If the key survived, the message would be skipped forever — a lost effect with a clean conscience.
- **Two effects, one message:** both effects + dedup key in one transaction; recovery story is "the transaction is the unit" — commit means all three rows exist; crash before commit means none do and redelivery redoes the whole.
- **Stretch (external API):** client key per request replaces the dedup row; the provider's stored outcome replaces the effect transaction. Lost: atomicity between "key recorded" and "effect applied" on **your** side — replaced by the provider's guarantee + your reconciliation job comparing intents to provider outcomes.

#### Session 14
- **POST /orders idempotency:** `Idempotency-Key` header (client-generated per intended order, reused across retries); server stores (key → request hash, response, order ID) with the order insert in one transaction; replay returns the stored response with the same order ID; same key + different body → 409/`AlreadyExists`; retention ≥ the client's max retry horizon (24 h is a sane floor), stated in the API docs.
- **Cancel twice / cancel nonexistent:** cancel existing → success (outcome stored); cancel again → same success replayed (not an error); cancel nonexistent → `NotFound`. All three distinguishable, none harmful.

#### Session 15
- *`RetryInfo` vs computed backoff:* the server's explicit signal wins — it knows its recovery time; honour 5 s. Absent `RetryInfo`, fall back to the computed policy. (Ignoring a server-provided delay is how clients DDoS a recovering service politely.)
- **Budget:** e.g. 10-minute window, retries ≤ 10% of total requests to that dependency; when exhausted, fail fast with the dependency's error surfaced as `Unavailable` + a `retries_budget_exhausted` metric/alert — the observable behaviour is **fewer, faster** failures during real outages.
- **Stretch:** 5,000 clients, full jitter over [0, 5 s] caps ⇒ roughly uniform spread: ~1,000 rps average over the first 5 s, ~1,000 in the first second — compare with server capacity; the point is jitter converts a 5,000 rps spike into a ramp.

#### Session 16
- **PII in the DLQ:** encrypt or tokenise payloads at park time where feasible, cap DLQ retention (e.g. 30 days) with a documented audit exception path, and restrict DLQ read access like production data — because it is. Replayability is preserved by keeping the decryption path part of the replay tool's permissions, not by keeping plaintext forever.
- **Parker watching:** the parker is monitored by stream/consumer lag on the advisory consumer + a heartbeat metric; a dead parker surfaces as advisories accumulating — alert on that depth too.
- **Stretch (park-fast):** pre-checks: JSON/schema validity, field ranges, known event versions. Eager-parking risk: a **validator bug** parks good messages at scale — Drill 4 is exactly that; the mitigation is the same (fix + replay) plus versioning the validator's rules with the consumer.

#### Session 17
- **Handler-publish rebuttal:** (1) publish succeeds, response to the user fails / process dies before anyone records that the event was sent — retries from a **new** request duplicate the order intent; (2) DB commit succeeds, publish retries exhaust, process restarts — the event is gone and nothing in either system records the intention. Detection: nobody can — that is the defect.
- **Two event types, one relay:** order rows by outbox `id`; consumers tolerate cross-type reordering by keying state per order (a `Cancelled` processed before `Placed` creates a tombstone the `Placed` must respect).
- **Stretch (CDC):** a WAL reader (Debezium-class) replaces polling; `published` becomes the reader's offset; new failure modes: replication-slot lag/disk growth, schema evolution mid-stream, and exactly-once claims that still end at the consumer's dedup.

#### Session 18
- **45 s job, 30 s grace:** heartbeat every ~5 s; at t=25 (decision point) the worker estimates completion: if it cannot finish + ack by t=30, it naks at the decision point so a peer starts immediately rather than at `AckWait`. Ledger: running (attempt n) until the nak → pending again → running on the peer (attempt n+1); at t=30 the old container is gone mid-nothing, because it handed over cleanly.
- **Throughput halving on fleet doubling:** two likely causes: prefetch hostage imbalance (some workers hoard, others starve — check per-worker delivery counts) and `AckWait` redelivery storms (more workers → more concurrent duplicates of slow jobs — check attempts distribution in the ledger).
- **Stretch:** drain order: stop the **slowest/most-loaded** workers last; the sequence is per-worker Session 18 protocol, staggered so at least N−k workers keep full throughput throughout.

#### Session 19
- **Poison in RabbitMQ:** nack-requeue loops the poison record at the head of its queue indefinitely (no native cap in classic queues) — one consumer slot burns forever and the message never parks. Fixes: quorum queue with delivery limit + DLX, or consumer-side attempt counting with reject-to-DLX.
- **Bindings:** `orders.eu` ← `orders.eu.#` (or `.eu.*` by shape), likewise `us`, `apac`; publisher unchanged — routing keys already carry the region; adding a region is a topology declaration, not a release.

#### Session 20
- **Slow consumer (4 partitions, 4 consumers):** the group runs at the slow member's pace for its partition; throughput ≈ 3 healthy partitions + 1 slow. Remedies: fix/replace the member (cheap, right) or raise partitions (helps only future parallelism, not this imbalance) — plus per-partition lag alerting to see it.
- **"Delete the dedup table":** the offset commit lives in Kafka; the effect lives in PostgreSQL; no transaction spans them. EOS ends at Kafka's boundary — the consume-commit ordering still forces at-least-once into the database, so the dedup store stays.

#### Session 21
- **9 services, 3 engineers:** surviving the trigger analysis: plausibly none yet — payments **might** extract early for compliance blast radius if card data is in scope. The rest become modules of a modular monolith. The metric that changes the answer: independent deploy cadence pressure (teams blocking each other weekly) or a module whose load shape diverges by an order of magnitude.
- **Reporting vs checkout:** first: module-internal separation + a read replica for reporting (cheap, reversible, no new failure domains). Extraction only when reporting needs independent scaling/deployment beyond what a replica solves.

#### Sessions 22–24
- **22 / notification buckets:** at test end: submitted 200, notified < 200, in-flight = the backlog; after catch-up notified = 200 (minus any dead-lettered). Temporarily false equality is the **definition** of asynchronous delivery; the dashboard must show lag, not pretend synchrony.
- **22 / orders at risk:** in-flight aged beyond threshold + dead-lettered count; the never-approximated bucket is unexplained — it is computed by subtraction from exact counts or not at all.
- **23 / cancel during pending:** order state `cancelled` is absorbing; the sweep skips cancelled orders (checked in its transaction); no reservation is attempted; tallies reconcile because the order never enters `stock_reserved`.
- **23 / slow database:** orders enter `accepted_pending_stock` on `DeadlineExceeded`; the sweep reserves with the same stable IDs; the secretly-landed original reservations replay as stored outcomes (Session 14) — reserved totals count each order once, which the reconciliation then proves.

### Appendix B — Glossary

- **Acknowledgement (ack):** a consumer's signal that a delivery is dealt with. Acking is a promise about the **effect**, made only after it.
- **At-least-once / at-most-once:** delivery guarantees — one-or-more times (duplicates certain under failure) / zero-or-one times (loss possible).
- **bufconn:** in-memory transport that runs a real gRPC server and client in one process for tests.
- **Consumer (JetStream):** a durable or ephemeral cursor over a stream, with its own ack/redelivery state.
- **Dead-letter queue/stream (DLQ):** the parking destination for messages that exhaust deliveries, with context, awaiting triage.
- **Deduplication store:** a table of applied effect keys, written in the same transaction as the effects.
- **Exactly-once effects:** at-least-once delivery + duplicate-safe processing = effects applied exactly once. A pipeline property, never a broker feature.
- **Idempotency key:** a client-chosen identity for an intended operation, reused across its retries.
- **Nak / Term:** negative acknowledgement (redeliver) / terminal acknowledgement (never redeliver to this consumer).
- **Outbox:** a table written in the same transaction as business state, whose rows a relay publishes.
- **Partial failure:** some components failed, others working, and no observer can see the whole truth — including whether a given operation happened.
- **Poison message:** a message that can never be processed successfully as-is.
- **Queue group:** competing consumers sharing deliveries; each message to exactly one member.
- **Reconciliation:** accounting for every unit of work in exactly one bucket, from stored state — submitted = done + in-flight + parked + unexplained.
- **Stream (JetStream):** stored messages on a subject pattern, with retention policy.
- **Subject:** NATS's dot-separated routing address; wildcards `*` (one token) and `>` (the rest).
- *Visibility timeout / `AckWait`:* how long a delivery stays invisible to other workers before redelivery.

### Appendix C — Command reference

```sh
# Toolchain
go version                                   # go1.27.3 for this course
export PATH=$HOME/workspace/tools/go/bin:$PATH

# Schema (Session 2)
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
protoc -I . --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative inventory/v1/inventory.proto
buf lint && buf breaking --against .git#branch=main   # when buf is installed

# gRPC service (Week 1)
go test -race ./...                          # bufconn suite, race detector on
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext -d '{"service":"inventory.v1.Inventory"}' localhost:50051 grpc.health.v1.Health/Check

# NATS / JetStream (Weeks 2-3)
nats-server -js -p 4223 -store_dir ./jsstore # lab server (JetStream on, file store)

# PostgreSQL evidence checks
psql "$DATABASE_URL" -c "SELECT count(*) FROM go204_effects;"
psql "$DATABASE_URL" -c "SELECT status, count(*) FROM go204_jobs GROUP BY 1;"

# Pack build
~/workspace/tools/typst/typst compile main.typ <output.pdf>
```

### Appendix D — Troubleshooting

- *`context deadline exceeded` from the client, server logs nothing:* the request may never have left the client (connection refused surfaces differently — check), or the handler ignored `ctx` and is still running: check the server's in-flight work before concluding anything about the effect (Chapter 1).
- **Duplicate effects despite a dedup table:** check, in order — the key (is it the effect's identity, stable across republication?), the transaction (key and effect in the **same** commit?), the protocol (insert-first, or check-then-insert racing?), and retention (was the key pruned before a replay arrived?).
- **Consumer processes nothing, stream has messages:** consumer's filter subject doesn't match; durable name typo created a **new** consumer with a different deliver policy; or max-pending is exhausted by unacked deliveries — inspect consumer info before touching code.
- **Redelivery storm after a deploy:** new build rejects a field the old one accepted (or vice versa). Check the DLQ growth and the parked payloads' versions before rolling anything.
- **Queue "freezes" after every deploy:** prefetch hostages + unclosed sessions (Session 18): deliveries sit invisible until `AckWait` lapses. Fix the shutdown sequence; measure with the ledger.
- *`buf breaking` passes but production broke:* your baseline is not what's deployed. The check is only as honest as its baseline branch.

### Appendix E — If you are stuck: the review map

- Timeouts and "did it happen?" → Sessions 1 and 5. Then Session 14 for the retry-safety mechanism.
- A schema change broke a client → Session 2 (evolution rules) and Session 4 (what the client should have branched on).
- Duplicates in production → Session 12 (sources) → Session 13 (dedup) → Session 17 (is the producer a dual write?).
- Messages vanishing → Session 10 (was it ever stored?) → Session 11 (ack policy) → Session 16 (did they park?).
- A queue that stalls → Session 18 (prefetch/AckWait/shutdown) and Session 15 (is a retry storm holding it down?).
- "Should this be a service / a queue / Kafka?" → Session 9 (shapes), Session 20 (Kafka placement), Session 21 (the judgement, with arithmetic).
