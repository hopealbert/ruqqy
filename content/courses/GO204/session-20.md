## Chapter 20 — Kafka, Conceptually

### Objectives and time budget

Time: 2 hours — 50 minutes theory, 70 minutes hands-on (paper labs). By the end you can: explain the partitioned-log model, consumer groups and offset semantics precisely enough to design with them; place Kafka correctly against JetStream and RabbitMQ for a given workload; and write the assessed Kafka critique in the Week 4 checkpoint.

Scope honesty, per the Master Plan: Kafka is studied **conceptually only** in this course — no broker is installed, no client is built. The session's rigour lives in its paper labs: partition arithmetic, offset scenarios and a design critique. Treat any sentence here about behaviour as a claim about the documented model, and check the two recommended videos against it.

### Theory

#### The partitioned log

Kafka's unit is the **topic**: an append-only log split into **partitions**. Each record gets an **offset** — its position within its partition — and offsets are the only ordering that exists: records are ordered **within** a partition, full stop. Producers choose the partition, typically by key hash, which yields the model's central bargain: **all records with the same key land in one partition, in order** — per-key ordering (Chapter 12's per-entity scope, as a platform feature) — while different keys interleave freely across partitions.

Retention is time/size-based and independent of consumption: the log is a durable record that consumers read at their own pace — the event-stream shape of Chapter 9 at industrial scale, built for high-throughput appends and parallel reads.

#### Consumer groups and offsets

A **consumer group** divides a topic's partitions among its members: each partition is read by exactly one member of the group (a partition with no member is unread; a member beyond the partition count is **idle** — the second recommended video's central exhibit). Scaling consumption means scaling partitions, which makes **partition count an architecture decision taken early**: too few caps your consumer parallelism forever; too many taxes the cluster and complicates rebalancing.

Each group tracks, per partition, a **committed offset** — "processed up to here". Committing is the ack, with the same semantics you know: commit before processing is at-most-once; commit after processing is at-least-once with redelivery as **re-read from the last commit** (there is no per-message ack and no broker-side redelivery machinery; a poison record blocks its partition until the consumer's own DLQ logic skips or parks it — Session 16's problem in its starkest form, since the blocked partition is also an ordering boundary). Rebalance events (members joining/leaving/crashing) reassign partitions and are a normal, designable-around fact of group life.

#### "Exactly-once semantics", scoped honestly

Kafka advertises exactly-once **semantics** (EOS): idempotent producers (per-partition sequence numbers dedup retries — a wider, broker-managed version of Session 12's window idea) plus transactions spanning produce-and-offset-commit **within Kafka**. The scope boundary is the lesson: EOS is exact for Kafka→Kafka pipelines (consume-transform-produce). The moment the effect is an external database write or an API call, you are back in Chapter 12's world — the offset commit and the external write are a dual write, and the defence is the same idempotent consumer from Session 13. The first video's companion (offsets) states it in its title: exactly-once stops at your database.

#### Placing Kafka

Reach for Kafka when: event volume and retention are the point (a durable, replayable record of everything, feeding many independent consumer groups — analytics, ML features, audit, reprocessing), per-key ordering matters at scale, and the organisation can operate it (or pay for it operated). Do not reach for it when: you need per-message task-queue semantics with individual acks and rich routing (RabbitMQ/JetStream work-queue shapes fit better), the scale is ordinary, or the team is small — the operational weight is real and continuous. The capstone's workload (hundreds of orders, a handful of consumers) would run on Kafka **fine** and **pointlessly**: the critique lab makes you argue both sides.

### Worked analysis: a partitioning exercise, done on paper

Capstone events, Kafka edition. Volume: 50,000 orders/day at peak bursts of 200/second; consumers: fulfilment (must process each order's events in order), analytics (throughput-hungry, order-tolerant), notifications.

- **Topic:** `orders` with key = `order_id`. Per-key ordering gives fulfilment its requirement for free; analytics reads all partitions in parallel.
- **Partitions:** fulfilment parallelism is the binding constraint today — 6 partitions allows 6 fulfilment members. Burst maths: 200/s ÷ 6 ≈ 34/s per partition against a fulfilment handling time of ~200 ms ⇒ ~7 concurrent in-flight per partition — comfortable with a small pool. Choosing 6 now, knowing the count is painful to raise later, versus 24 now "for growth": 24 costs rebalance weight and per-partition overhead today for headroom the business may never need. The defensible answer argues from the burst maths and names the trigger for revisiting — that argument, not the number, is the lab's product.
- **Offsets:** fulfilment commits after the effect transaction (Session 13's store, Kafka-flavoured: the commit and the DB write cannot be atomic, so dedup by order ID remains — the EOS boundary, applied).
- **Poison:** a malformed record at partition 3, offset 881: fulfilment's policy — park to a DLQ topic after 3 attempts and commit past it, alerting (Chapter 16 verbatim), accepting that this one order's later events may arrive before its `Placed` is resolved, which fulfilment tolerates because its operations are keyed and guarded (Chapter 14).

### Worked analysis: one partition, three commit disciplines

Partition 2 of `orders` holds offsets 880–884 (five records, all for different order keys). A fulfilment consumer processes them. Trace each discipline:


| **Discipline** | **Sequence** | **Outcome on crash after offset 882's effect** |
| --- | --- | --- |
| Commit-then-process (at-most-once) | Commit 885 upfront; process 880…884 | Offsets 883–884 never processed and never redelivered. Two orders silently unfulfilled — Session 11's ack-first in Kafka clothing. |
| Process-then-commit (at-least-once) | Process each; commit 885 after 884's effect | Crash before the commit: restart re-reads from the last committed offset; 880–882 may reprocess. Safe **only** with Session 13's dedup at the effect. |
| Commit per record, after effect | Process 880, commit 881; process 881, commit 882; … | Restart re-reads from 883 exactly. Finest granularity Kafka offers — and it is still per-partition bookkeeping, not per-message acks: a **rebalance** mid-batch replays whatever the new owner has not seen committed. |


The table is the session in miniature: Kafka gives you a cursor and the discipline is yours. Nothing about the log changes Session 11's kill-point analysis; only the granularity of the bookkeeping differs.

### Guided lab: paper drills

+ Partition arithmetic: given 3 partitions and a group growing 1 → 2 → 4 members, draw the assignment at each size and mark the idle member. Then the reverse (a member crashes): which partitions stall until rebalance, and what does the group observe?
+ Offset scenarios: for each of the three kill points of Session 11, state the Kafka outcome (what is redelivered, from where, what the consumer must defend). The mapping should feel familiar — write the one genuine difference (no per-message ack; partition-scoped blocking).
+ The critique (assessed, Week 4 checkpoint): 600 words — "The capstone on Kafka: gains, losses, and the operational bill." Required content: per-key ordering vs your current per-publisher scope; offset commits vs your ack/DLQ machinery; EOS's boundary against your dedup store; the operational delta for a two-person team. Both directions argued; a verdict defended.
+ Retention design: analytics wants 90-day replay; fulfilment wants 7 days. One topic or two? Cost both in storage terms (50k orders/day × ~1 KB × retention) and in operational terms, and connect the answer to Chapter 9's retention discussion.


> ***Guided lab.***
>
> 
>   Checkpoint: the assignment drawings show the idle-fourth-consumer fact without prompting; your critique names EOS's boundary at the external effect and prices operations for a small team — advocacy in either direction without those two elements does not pass.
> 


### Practice exercises

- **Core:** A topic has 4 partitions; the group has 4 consumers; one consumer is twice as slow (a bad deploy). Describe the group's throughput and the two remedies available, with their costs.
- **Core:** Explain, to a colleague who read it in marketing, why "Kafka gives us exactly-once, so we can delete the dedup table" is wrong, citing the dual-write boundary precisely.
- **Stretch:** Design the capstone as a Kafka Streams-style consume-transform-produce pipeline (orders in, fulfilment commands out) where EOS genuinely applies, and identify the exact step where an external effect re-enters and EOS exits.

### Common errors and pitfalls

- **Partitions as a runtime knob.** Partition count caps consumer parallelism and is painful to change; it is capacity planning, done early, from arithmetic.
- **Committing offsets on a timer, decoupled from processing.** That is ack-first by the back door (at-most-once) or worse, commits past failures. Commit follows effects.
- **Believing EOS covers your database.** It covers Kafka-internal pipelines. External effects keep Session 13's defences.
- **Kafka for every queue-shaped problem.** Task queues with per-message semantics fight the log model; choose the broker whose native shape matches the work.

### Session summary

Kafka is the partitioned log as a platform: per-key ordering, consumer groups dividing partitions, offsets as the ack, retention independent of consumption — with exactly-once that ends, precisely, at the boundary of Kafka itself. You now have three broker shapes and the vocabulary to choose among them. Session 21 steps back to the largest choice of all: whether to distribute at all.


> ***Key points.***
>
> 
>   - Ordering exists within a partition; keys buy per-entity order; partition count caps parallelism.
>   - Offset commit = the ack, with the same before/after semantics as every ack in this course.
>   - EOS is exact only inside Kafka; external effects re-enter Chapter 13's world.
>   - Kafka earns its operational weight at event-log scale, not as a default queue.
> 


### Recommended videos

- **Kafka Partitions Explained: Why More Consumers Do Not Always Make You Faster** — Code with Sam, 5:51 — https://www.youtube.com/watch?v=BTEAzv90W4E — Four consumers, three partitions: the idle fourth consumer, and why partition count is an architecture decision.
- **Kafka Offsets Explained: Why Exactly Once Stops At Your Database** — Code with Sam, 11:07 — https://www.youtube.com/watch?v=RwctwkYUi7Q — What an offset commit actually commits, and where "exactly once" ends: at the external side effect.
