## Checkpoint Quizzes

Four quizzes close the four weeks. Each has five questions; the pass mark for a quiz is 4 of 5. Answers and explanations follow each quiz — attempt the questions before reading them.

### Quiz 1 — Week 1: gRPC foundations (after Session 8)

**Q1.** A teammate renumbers proto field `reserved` from 3 to 6 "to tidy the schema" and regenerates. The code compiles. What is the actual state of the system? \
A) Fine — the compiler checked it. B) Breaking: in-flight and stored data tagged 3 is now misread; the change needed a fresh field plus reserving 3. C) Fine if all services redeploy together. D) Breaking only for streaming methods.

**Q2.** A client receives `code = FailedPrecondition` with `ErrorInfo{reason: INSUFFICIENT_STOCK}`. The correct client action is: \
A) Retry after 100 ms. B) Retry with a smaller quantity automatically. C) Do not retry as-is; surface the shortfall — the state forbids this request now. D) Treat as `Unavailable`.

**Q3.** An API promises 800 ms end to end. Its handler calls inventory, which queries PostgreSQL. The deadline discipline that honours the promise is: \
A) 800 ms timeout at each hop. B) One deadline set at the edge and propagated; each hop checks remaining budget before working. C) No deadlines internally; only the edge times out. D) inventory gets 800 ms; the database gets 800 ms; total worst case 2.4 s is acceptable.

**Q4.** Your interceptor chain is ordered: logging, auth, recovery (outermost last). A handler panics. What goes wrong that the correct order prevents? \
A) Nothing; order does not matter. B) The panic escapes past recovery's position — recovery must be outermost so every other interceptor and the handler run inside it. C) The log line is duplicated. D) Auth runs twice.

**Q5.** A test suite calls the service struct's methods directly and is fully green. The error model's `BadRequest` details have never been observed by any test. The right fix is: \
A) More unit tests. B) Test through the wire with bufconn — codes and details exist only after serialisation and status conversion. C) A code review checklist. D) Test in production.

#### Answers — Quiz 1

1. **B.** Field numbers are the wire contract; compiling proves nothing about data already encoded with the old numbering. Redeploying together (C) does not rescue persisted or in-flight bytes and is usually impossible anyway.
2. **C.** `FailedPrecondition` means the request is well-formed but state forbids it; retrying unchanged cannot succeed until state changes, and silently shrinking the quantity (B) changes the user's order.
3. **B.** Per-hop fresh timeouts multiply the budget (D states the resulting lie). Propagation passes the **remaining** budget down.
4. **B.** Recovery outermost: panics in logging or auth are also caught, and the failure is converted to `Internal` with the stack logged server-side.
5. **B.** Session 8's seam discipline: wire-level behaviour needs wire-level tests; bufconn provides them in-process under `-race`.

### Quiz 2 — Week 2: messaging and guarantees (after Session 12)

**Q1.** A durable JetStream consumer with explicit acks processes a message (effect committed) and crashes before acking. On restart it will: \
A) Never see the message again. B) Receive a redelivery and must absorb the duplicate via idempotency. C) Receive the message only if `MaxDeliver` is unset. D) See the stream rewind to that message for all consumers.

**Q2.** Two publishers each publish 10 sequenced messages to one stream. A consumer may rely on: \
A) Global publish order. B) Timestamp order. C) Each publisher's own sequence arriving in order on the stream; no cross-publisher order; redelivery may still reorder what it **observes**. D) Strict FIFO of processing completion.

**Q3.** A producer publishes with the same `Nats-Msg-Id` twice, 10 minutes apart; the stream's dedup window is 2 minutes. Result: \
A) One stored message. B) Two stored messages — the window expired; dedup is a retry convenience, not a guarantee. C) The second publish is rejected with an error. D) The broker merges them.

**Q4.** Core NATS, no subscribers connected: a publisher publishes and `Flush` succeeds. The message is: \
A) Stored for later subscribers. B) Gone — core NATS is at-most-once with no store. C) Held by the publisher. D) Dead-lettered.

**Q5.** "Our pipeline is exactly-once" is claimed because the broker redelivers and the consumer acks after processing. The precise correction: \
A) The claim is correct. B) Delivery is at-least-once; exactly-once **effects** additionally require duplicate-safe processing — ack discipline alone cannot provide it, because the ack itself can be lost. C) Exactly-once requires Kafka. D) Acks make it exactly-once if `AckWait` is long enough.

#### Answers — Quiz 2

1. **B.** Kill point (b) of Session 11: the broker behaved perfectly and the effect still repeats unless the consumer is duplicate-safe.
2. **C.** Ordering is scoped per publisher; observed order is further disturbed by redelivery and concurrency.
3. **B.** Measured in Session 12's lab. The load-bearing defence is the consumer's dedup/idempotency, not the window.
4. **B.** Session 10, Phase 1: published ≠ delivered; with no interest, the message never existed as far as the system is concerned.
5. **B.** The acknowledgement is itself a message on an unreliable network (Chapter 12's impossibility). Kafka (C) scopes its EOS to Kafka-internal pipelines.

### Quiz 3 — Week 3: reliability under attack (after Session 18)

**Q1.** A dedup implementation does `SELECT` to check for the key, then `INSERT`s it if absent, in a consumer with 4 concurrent workers. The defect: \
A) Performance. B) Two workers can both pass the check for the same message and both apply the effect — insert-first with the unique constraint as the check is required. C) The table needs an index. D) None; it is equivalent.

**Q2.** Against a dependency failing **because it is overloaded**, measured policy outcomes were: immediate retry succeeded 5/50 with 275 attempts; backoff+jitter+budget succeeded 49/50 with 168. The principle: \
A) Retries are always bad. B) Retry policy is a property of the failure regime; load-caused failure makes immediate retry a load multiplier. C) Jitter is cosmetic. D) Budgets matter only for billing.

**Q3.** A consumer never acks permanent failures and `MaxDeliver` is 3. After the third failed delivery, JetStream: \
A) Deletes the message. B) Publishes a max-deliveries advisory; your parker copies the message (still retrievable by sequence) into the DLQ with context. C) Blocks the consumer forever. D) Acks it automatically.

**Q4.** The outbox relay publishes a row's event and crashes before marking the row published. On restart, the net effect on the pipeline, with this course's consumers, is: \
A) A lost event. B) A duplicated event, absorbed by the consumers' dedup keyed on the stable event/order ID. C) A corrupted stream. D) The transaction rolls back.

**Q5.** A worker is SIGTERMed mid-job. It neither naks its in-flight delivery nor closes its consumer session; its fetch batch was 50. The consequence: \
A) Nothing; redelivery is instant. B) The in-flight job waits out `AckWait`, and up to 49 prefetched-but-unstarted messages are held hostage until their `AckWait`s lapse — the post-deploy stall. C) The broker reassigns instantly. D) Jobs are lost.

#### Answers — Quiz 3

1. **B.** Session 13's race drill demonstrates it; the constraint must be the check.
2. **B.** Session 15's two regimes, measured. Against random failure all policies passed; regime determines policy.
3. **B.** Session 16's advisory mechanism. Acking the final failure (the common bug) would make the message vanish instead — no advisory, no parking.
4. **B.** The outbox converts loss into duplication by design; dedup consumers are the other half of the pattern.
5. **B.** Session 18's measured stall. The shutdown protocol — stop, nak, close, exit — exists precisely to avoid it.

### Quiz 4 — Week 4: brokers, judgement and the milestone (after Session 24)

**Q1.** A Kafka topic has 3 partitions. A consumer group grows from 3 to 4 members. What changes? \
A) Throughput rises ~33%. B) Nothing for throughput: one member is idle; partition count caps group parallelism. C) Kafka adds a partition automatically. D) Offsets reset.

**Q2.** "Kafka's exactly-once semantics let us delete our dedup table; the effect is a PostgreSQL write." The error: \
A) None. B) EOS is exact only for Kafka-internal consume-transform-produce; the offset commit and the external write remain a dual write, so dedup stays. C) EOS needs exactly 3 partitions. D) PostgreSQL cannot be written from Kafka consumers.

**Q3.** Two services must always deploy together, share a database, and call each other synchronously. The diagnosis and first remedy: \
A) Healthy microservices. B) A distributed monolith — merge them (or redraw the boundary) until they can deploy independently; they currently pay distribution's full price for none of its benefits. C) Add a queue between them. D) Add more services.

**Q4.** After the 200-order chaos run, the buckets read: fulfilled 198, in-flight 0, dead-lettered 1, and one order cannot be found in any table. The milestone verdict: \
A) Pass — 99.5% is excellent. B) Fail — unexplained = 1; reconciliation must be exact, and a missing order is a lost order. C) Pass if the logs look clean. D) Re-run until it passes.

**Q5.** Inventory is down; checkout's policy accepts orders as `accepted_pending_stock`. A reservation attempt for one such order returns `FailedPrecondition` (insufficient stock) during the outage. The correct handling: \
A) Keep it in the pending sweep forever. B) It is a business outcome, not an outage symptom — route it to the order flow's shortfall handling, not the availability sweep. C) Fail the whole reconciliation. D) Reserve optimistically anyway.

#### Answers — Quiz 4

1. **B.** Session 20's central arithmetic; the idle member is the visible proof.
2. **B.** The dual-write boundary is exactly where EOS stops — Session 20's named lesson.
3. **B.** The deploy-together test (Session 21). Queues (C) do not fix lockstep deployment or shared-state coupling.
4. **B.** Session 22's counting discipline: unexplained must be 0; logs are testimony, tables are evidence.
5. **B.** Session 23's policy triggers on availability signals only; business rejections belong to the business flow (Session 16's taxonomy).
