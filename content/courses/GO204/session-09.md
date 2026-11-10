## Chapter 9 — From RPC to Events: Why Messaging?

### Objectives and time budget

Time: 2 hours — 45 minutes theory, 75 minutes hands-on. By the end you can: distinguish temporal from spatial coupling in a real call graph; choose deliberately between a call, a queue and a log for a given interaction; and state precisely what changes — and what new problems arrive — when a synchronous call becomes a published event.

### Theory

#### Two kinds of coupling

Week 1's calls are **request–reply**: the caller needs the answer to proceed. That creates two couplings. **Temporal**: both sides must be up at the same moment — the inventory service's `Unavailable` error in the capstone drill is temporal coupling failing. **Spatial**: the caller must know who to call, where they live, and their contract.

Messaging attacks the temporal coupling first: a producer hands a message to a broker and leaves; the consumer takes it when ready. The order service can accept an order while fulfilment is down, and fulfilment drains the backlog when it returns. That single property — surviving each other's outages — is the main thing queues buy you. What it costs: the producer no longer learns the outcome (Session 1's ambiguity, now permanent and by design), ordering and duplication become your problem (Session 12), and the system gains a component whose failure modes (backlogs, poison messages) are new. Messaging is not "RPC but better"; it is a different contract: **I have told the world a fact / asked for work; what happens next is not my call to observe.**

#### Three shapes

- **Command over a queue** — "fulfil order 123": directed work, one worker should do it, the queue is a buffer and a load-leveller.
- **Event over a stream/log** — "order 123 was placed": a fact, published once, consumed by whoever cares (fulfilment, analytics, notifications), retained for replay.
- **Request–reply over messaging** — possible (Session 10 implements it on NATS), useful inside a messaging-native system, but it reintroduces temporal coupling through the back door; treat it as RPC with extra steps unless the decoupling of location is what you needed.

Choosing: if the caller cannot proceed without the answer, it is a call (or your design is wrong). If work must happen exactly by one worker eventually, it is a queue command. If several parties react to a fact, or latecomers must catch up, it is an event on a retained stream. The capstone uses both of the latter: order events on a JetStream stream (facts, multiple consumers, replayable) and a work queue for fulfilment jobs.

#### Properties of the broker shapes

**Queues** compete: each message goes to one of a group of workers; acking removes it. **Logs/streams** retain: messages stay for a retention window; each consumer tracks its own position and can replay. NATS JetStream (Weeks 2–3's laboratory) offers both shapes on one system: a stream captures messages, and consumers — with queue-group-like delivery across a consumer's replicas, or work-queue retention — read them. RabbitMQ (Session 19) is queue-native with rich routing; Kafka (Session 20) is log-native at scale. The vocabulary differs; the guarantees underneath are this week's real subject: **delivery guarantees** (at-most-once, at-least-once), **ordering scope**, and **what an acknowledgement actually promises**.

#### The failure you trade for

A synchronous failure is loud: the caller gets `Unavailable` and the user sees an error. An asynchronous failure is quiet: the message sits, the consumer is down, the backlog grows, and nobody's request fails — the failure surfaces as **staleness** (orders placed, nothing shipping) discovered by monitoring or by customers. Every messaging design therefore owes an operability answer from day one: backlog depth alerts, consumer lag, and the dead-letter path of Sessions 16–18. A queue without a lag alert is a silent-failure generator, which is Session 1's "fails silently" lesson wearing new clothes.

### Worked example: the coupling, measured

The capstone inventory drill (built fully in Session 23; its Part 2 evidence belongs to this chapter's argument) ran the order pipeline against an inventory service that was **down**:

```
PART 2 — inventory down: place order cap-order-1 with stock check
  ReserveStock -> code=Unavailable after 800ms (inventory is down)
  policy applied: order accepted, marked accepted_pending_stock (customer told 'processing')
PART 2 — inventory restored; reconciling 10 pending orders
  ...
RECONCILIATION Part 2
  orders stock_reserved: 10
  inventory reports reserved=10 for SKU-1 (on_hand=100)
  counts agree: the outage delayed reservations; it lost none of them
```

Because the order flow was event-shaped, the outage **delayed** reservations instead of refusing orders; a synchronous-only design would have turned the same outage into failed checkouts. The price is visible in the output too: the system needed a **named state** for the gap (`accepted_pending_stock`) and a **reconciliation** to close it. That is the honest shape of every async design: not the removal of failure handling, but its relocation into states and reconcilers you can inspect.

#### The capstone's interactions, classified

The guided lab asks you to produce this classification yourself; the reference version, with the deciding factor named for each row:


| **Interaction** | **Shape** | **Why** |
| --- | --- | --- |
| Checkout → inventory: "can I reserve 3 of SKU-2?" | Call (gRPC) | Checkout cannot complete without the answer; the caller owns the decision. Its outage is **designed around** (Session 23), not removed. |
| Checkout → payments: authorise card | Call | Same reason: an authorisation is an answer, not a fact. |
| Orders → fulfilment: "order placed" | Event on a stream | Several consumers, replay required, fulfilment may be down at placement time — temporal decoupling is the point. |
| Orders → notifications: "tell the customer" | Event consumer | A fact with one current consumer and more coming; notifications must survive their own outages without touching checkout. |
| Orders → analytics | Event consumer | Late-joining, replay-hungry, order-tolerant: the retained-stream shape exactly. |
| Fulfilment internal: pick/pack/ship steps | Queue commands via worker service | Directed work for exactly one worker, with a ledger — not facts for the world. |


### Guided lab: draw the couplings

+ Take the capstone's interaction list (checkout → inventory, checkout → payments, orders → fulfilment, orders → notifications, orders → analytics). For each, classify: call, queue command, or event — and write the one-sentence justification naming the coupling or the consumer count that decided it.
+ For the two interactions you classified as calls, write the temporal-coupling failure story: who is down, what the user sees, what state the system is left in. For the two you classified as events, write the staleness story: who notices, how, and what the backlog alert threshold should be.
+ Run this week's broker: start the NATS server with JetStream enabled (`nats-server -js -p 4223` or your environment's equivalent), and connect with the `nats` CLI or a scratch Go program. Publish and subscribe to a test subject with **core** NATS and demonstrate Session 10's first fact ahead of time: a message published before the subscriber starts is simply gone.
+ Draft the event catalogue for the capstone: event name, producer, payload fields (from Session 2's schema work), consumers, and the guarantee each consumer needs. This table is graded in the Week 2 checkpoint.


> ***Guided lab.***
>
> 
>   Checkpoint: your interaction classification covers all five capstone interactions with coupling-based justifications, both failure stories are written, and your event catalogue names payloads and per-consumer guarantees — not just topics.
> 


### Practice exercises

- **Core:** Your team proposes replacing the checkout→payments call with a queue "for reliability". Write the counter-analysis: what the caller loses (the answer), what the user experience becomes, which new states the order needs, and the one circumstance under which the proposal would still be right.
- **Core:** An analytics consumer must see every order event, including ones published while it was down for a weekend. Which broker shape satisfies this, and what retention does it imply? What happens when the weekend becomes a month?
- **Stretch:** Design the staleness alerting for the fulfilment backlog: pick the metric (depth, age of oldest message, consumer lag), the threshold, and the runbook's first three steps. Justify age-of-oldest over raw depth for this workload.

### Common errors and pitfalls

- **Messaging as a reliability synonym.** "Put a queue in front of it" without dedup, DLQ and lag alerts converts loud failures into silent data divergence. The queue changes the failure's shape; it does not remove it.
- **Request–reply over messaging by default.** You keep temporal coupling and add broker failure modes. Use it when location decoupling is the actual need.
- **Events as remote procedure calls in disguise.** An "event" named `PleaseChargeCard` with one consumer who must reply is a command with worse tooling. Name facts as facts, past tense.
- **No owner for the backlog.** Every stream/queue in the catalogue needs a named consumer owner and an alert. Unowned queues fail silently by design.

### Session summary

Messaging buys temporal decoupling — producers and consumers surviving each other's outages — at the price of unobservable outcomes, new failure shapes (backlog, poison, duplication), and mandatory staleness operability. Choose queue commands for directed work, retained event streams for facts with many or late consumers, and keep calls where the caller genuinely needs the answer. Next session makes the shapes concrete on NATS.


> ***Key points.***
>
> 
>   - Queues decouple in **time**; they do not make outcomes observable or guaranteed.
>   - Call when the answer is needed; queue for directed work; publish events for facts with multiple or late consumers.
>   - Async failure looks like staleness, not errors — budget for lag alerts and reconcilers.
>   - Every event needs a catalogue entry: payload, producer, consumers, guarantee per consumer.
> 


### Recommended videos

- **Inter-System Messaging with NATS & Jetstream (with Jeremy Saenz)** — Developer Voices, 1:11:04 — https://www.youtube.com/watch?v=5NXvU17a-iU — A NATS maintainer on what the system is really for; the first ~35 minutes cover the queue/log/request-reply shapes from this session.
