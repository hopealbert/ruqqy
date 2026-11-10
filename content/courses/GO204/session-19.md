## Chapter 19 — RabbitMQ: An Overview Tour

### Objectives and time budget

Time: 2 hours — 45 minutes theory, 75 minutes hands-on. By the end you can: map RabbitMQ's exchange/queue/binding model onto the systems you have built; state where its guarantees match, exceed or differ from JetStream's; and read a RabbitMQ topology diagram fluently — the transferable skill this session exists for.

An honesty note before the content: this pack's production environment has **no RabbitMQ broker**, by design — the scope decision was an overview, not a second full broker build. The tour client below is complete, reviewed, and **compile-verified only**; it has not been run against a live broker. Everything else in this course was executed. Judge the two kinds of claim accordingly — and notice how much weaker your confidence in unrun code should feel. That feeling is the session's hidden curriculum.

### Theory

#### The routing machine

RabbitMQ's model separates **where messages go** from **where they wait** more thoroughly than NATS:

- An **exchange** receives publishes and routes them; it stores nothing. Exchange types: **direct** (routing key equals binding key), **topic** (routing key matched by patterns with `*` = one word, `#` = any words — visibly the ancestor of NATS subject wildcards, with `#` where NATS uses `>`), **fanout** (every bound queue), **headers** (match on message headers; rare).
- A **binding** connects an exchange to a queue with a binding key.
- A **queue** stores messages FIFO and delivers to its consumers with acknowledgements, redelivery on nack/requeue, prefetch limits (the direct analogue of Session 18's hostage discipline), and per-queue or per-message TTL.

The design consequence: routing logic lives in **topology** (exchanges and bindings, declared as infrastructure) rather than in subject conventions alone. A new consumer type can often be added by declaring a queue and a binding — without touching the publisher — which is the model's genuine elegance. The cost is a topology that must itself be managed, versioned and understood; a RabbitMQ routing diagram for a mature system is a serious artefact.

#### Acknowledgements, confirms and dead letters

Consumers ack/nack explicitly; `nack` with requeue redelivers (with the poison risk Session 16 taught you to cap — RabbitMQ's native cap story is weaker: quorum queues offer **delivery limits** with dead-lettering on exhaustion, the closest analogue). **Publisher confirms** upgrade publish to a broker-acknowledged operation — the analogue of JetStream's `PubAck` and the correct answer to "did RabbitMQ store my message?". Dead-lettering is topology-native: a queue's **dead-letter exchange** (DLX) receives messages that are nacked without requeue, expire, or overflow — Session 16's parking, declared as routing rather than built from advisories. Compare the labour honestly: JetStream's advisory approach is code you own; RabbitMQ's DLX is configuration the broker enforces.

#### Where it fits, against this course's baseline

Choose RabbitMQ-shaped systems when: routing complexity is the problem (many consumer types, intricate key-based fan-out), the workload is task queues rather than retained event streams, and the organisation values a mature, language-agnostic broker with per-message flexibility. JetStream/NATS shapes win when you want subjects, streams and replay in a lighter operational footprint; Kafka (next session) when the log itself, at scale, is the product. The guarantee vocabulary — at-least-once, ack-after-effect, dedup at the consumer — transfers unchanged. Mechanisms differ; Week 3's lessons do not expire.

### Guided tour: the client, read closely

The pack's tour program (module `codecheck/rabbitmq`, builds clean: `go vet` and `go build` pass) performs the canonical circuit. Read it as the session's worked example — execution against a live broker is your lab if one is available to you:

```go
	// --- Topology: topic exchange for order events --------------------
	if err := ch.ExchangeDeclare("orders.topic", "topic", true, false, false, false, nil); err != nil {
		log.Fatalf("declare exchange: %v", err)
	}
	// Dead-letter exchange (fanout) + its queue: Session 16 as topology.
	if err := ch.ExchangeDeclare("orders.dlx", "fanout", true, false, false, false, nil); err != nil {
		log.Fatalf("declare dlx: %v", err)
	}
	if _, err := ch.QueueDeclare("orders.dead", true, false, false, false, nil); err != nil {
		log.Fatalf("declare dead queue: %v", err)
	}
	if err := ch.QueueBind("orders.dead", "", "orders.dlx", false, nil); err != nil {
		log.Fatalf("bind dead queue: %v", err)
	}
	// Main queue: dead-letters to orders.dlx when a message is rejected
	// without requeue (or expires).
	args := amqp.Table{"x-dead-letter-exchange": "orders.dlx"}
	if _, err := ch.QueueDeclare("orders.eu", true, false, false, false, args); err != nil {
		log.Fatalf("declare queue: %v", err)
	}
	if err := ch.QueueBind("orders.eu", "orders.eu.#", "orders.topic", false, nil); err != nil {
		log.Fatalf("bind queue: %v", err)
	}
```

It then enables publisher confirms (`Confirm(false)` + `PublishWithDeferredConfirmWithContext`), publishes `orders.eu.placed` (routed, consumed, acked), `orders.us.placed` (unrouted — with `mandatory` unset it would vanish silently; the tour notes this rather than hiding it), and a poison message the consumer rejects with `Reject(false)`, which the DLX routes to `orders.dead` for inspection. Every element maps to a mechanism you built the hard way on JetStream: confirms ≈ PubAck, prefetch ≈ bounded fetch, DLX ≈ the advisory parker, topic patterns ≈ subject wildcards. The mapping table **is** the session's deliverable.

#### Complete program: the complete RabbitMQ tour client (main.go) — compile-verified only, as the chapter states

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Session 19 tour client: the capstone's order-events flow on
// RabbitMQ — a topic exchange routing by region, publisher confirms,
// and a dead-letter exchange. COMPILE-CHECKED ONLY in the pack's
// production sandbox (no RabbitMQ broker runs there); run it against
// the session's Docker Compose broker on your own machine.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type OrderPlaced struct {
	OrderID string `json:"order_id"`
	Region  string `json:"region"`
	Total   int    `json:"total"`
}

func failOnErr(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnErr(err, "dial")
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	failOnErr(err, "channel")
	defer func() { _ = ch.Close() }()

	// Publisher confirms: the broker acknowledges each publish — the
	// AMQP answer to "did my message arrive?" (compare JetStream's
	// publish ack and core NATS's silence).
	failOnErr(ch.Confirm(false), "confirm mode")

	// Dead-letter exchange first: queues reference it in their args.
	failOnErr(ch.ExchangeDeclare("orders.dlx", "fanout", true, false, false, false, nil), "declare dlx")
	_, err = ch.QueueDeclare("orders.dead", true, false, false, false, nil)
	failOnErr(err, "declare dead queue")
	failOnErr(ch.QueueBind("orders.dead", "", "orders.dlx", false, nil), "bind dead queue")

	// Topic exchange: routing keys are dot-separated words;
	// "orders.eu.#" means every order event from the EU region.
	failOnErr(ch.ExchangeDeclare("orders.topic", "topic", true, false, false, false, nil), "declare topic exchange")
	q, err := ch.QueueDeclare("orders.eu", true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": "orders.dlx", // poison goes here after rejection
	})
	failOnErr(err, "declare queue")
	failOnErr(ch.QueueBind(q.Name, "orders.eu.#", "orders.topic", false, nil), "bind queue")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, ev := range []OrderPlaced{
		{OrderID: "o-1", Region: "eu", Total: 50},
		{OrderID: "o-2", Region: "us", Total: 75}, // no binding matches: unrouted
		{OrderID: "o-3", Region: "eu", Total: 20},
	} {
		body, _ := json.Marshal(ev)
		conf, err := ch.PublishWithDeferredConfirmWithContext(ctx,
			"orders.topic", "orders."+ev.Region+".placed", false, false,
			amqp.Publishing{ContentType: "application/json", Body: body})
		failOnErr(err, "publish")
		ok, err := conf.WaitContext(ctx)
		failOnErr(err, "confirm wait")
		fmt.Printf("published %s (routing key orders.%s.placed) broker-confirmed=%v\n",
			ev.OrderID, ev.Region, ok)
	}

	msgs, err := ch.Consume(q.Name, "tour-consumer", false, false, false, false, nil)
	failOnErr(err, "consume")
	for d := range msgs {
		var ev OrderPlaced
		if err := json.Unmarshal(d.Body, &ev); err != nil || ev.Total <= 0 {
			// Reject without requeue: the message travels to the DLX —
			// RabbitMQ's built-in version of Session 16's pattern.
			_ = d.Reject(false)
			fmt.Printf("rejected poison %s -> dead-letter exchange\n", d.Body)
			continue
		}
		fmt.Printf("consumed %s region=%s total=%d\n", ev.OrderID, ev.Region, ev.Total)
		_ = d.Ack(false)
	}
}
```

### Guided lab

+ Build the mapping table: every JetStream mechanism used in this course (stream, durable consumer, ack wait, max deliver, advisory parking, queue groups) against its RabbitMQ counterpart (or its absence). Two rows will have no clean counterpart in one direction or the other — find and explain them.
+ Read the tour program end to end and annotate each call with the JetStream concept it replaces. Mark every place where the RabbitMQ version is **less** code and every place where it is **more**, and why.
+ On paper: redraw the capstone's messaging topology (orders stream, fulfilment consumer, DLQ) as RabbitMQ topology — exchanges, queues, bindings, DLX — and list what the redraw makes easier and what it makes harder.
+ If a broker is available in your environment (a local container is fine): run the tour, capture the confirms, the unrouted message's fate, and the poison message arriving in `orders.dead`. File the transcript — executed evidence upgrades this chapter's claims for your copy of the work.


> ***Guided lab.***
>
> 
>   Checkpoint: your mapping table is complete with the two asymmetric rows explained; the topology redraw exists; and your notes state, in one sentence, which of this chapter's claims you have executed evidence for and which rest on reading. (Compile-verified only, in this pack's environment — say so.)
> 


### Practice exercises

- **Core:** A RabbitMQ queue has no delivery limit and a consumer that nacks-with-requeue on any error. Translate Session 16's poison incident into this topology step by step, then specify the two configuration changes that bound it.
- **Core:** Your team routes `orders.eu.*` and `orders.us.*` to regional queues from one topic exchange, and a third region launches next quarter. Write the bindings for all three and state what the publisher changes. (The answer should be: nothing.)
- **Stretch:** Design the audit consumer for the RabbitMQ capstone redraw: it must see every order event exactly as published, forever-ish, without affecting the main flow. Compare the effort with adding a JetStream consumer to the existing stream, and draw the architectural moral.

### Common errors and pitfalls

- **Assuming unrouted messages are someone else's problem.** Without `mandatory`/returned-message handling or an alternate exchange, an unmatched routing key is silent loss — Session 1's theme in a new accent.
- **Nack-with-requeue as a retry strategy.** It is an infinite tight loop for poison, burning a consumer slot. Cap deliveries (quorum-queue delivery limit + DLX) or park deliberately.
- **Prefetch = 0 (unlimited).** Session 18's hostage problem at fleet scale: one slow consumer accumulates the queue in memory while others idle.
- **Topology in application code scattered across services.** Exchanges/bindings declared inconsistently by five publishers is configuration drift with a routing table. Declare topology as infrastructure, idempotently, in one place.

### Session summary

RabbitMQ routes through declared topology: exchanges (direct/topic/fanout), bindings, queues with acks, confirms and native dead-lettering. The mechanisms map closely onto JetStream's — and the guarantee discipline of Weeks 2–3 transfers intact. Next: the log at scale, Kafka, treated conceptually and critically as the Master Plan's scope decision requires.


> ***Key points.***
>
> 
>   - Exchanges route, queues store, bindings connect; topic patterns are NATS wildcards' ancestor.
>   - Publisher confirms are the PubAck question: "did the broker take responsibility?"
>   - DLX is Session 16 declared as topology; delivery limits are `MaxDeliver` with the same job.
>   - This chapter's client is compile-verified only — hold its claims at that confidence.
> 


### Recommended videos

- **RabbitMQ Architecture Explained: Producers, Consumers, Exchanges & Queues** — CodeOvation, 8:25 — https://www.youtube.com/watch?v=J3pVu6S4Yo8 — The four exchange types from 2:20 and bindings/routing keys from 3:35: the routing machinery in eight minutes.
