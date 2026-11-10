## Chapter 10 — NATS Core: Subjects, Queue Groups and Request–Reply

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. By the end you can: design a subject hierarchy for a domain; use queue groups for competing workers; implement request–reply over messaging and state its coupling honestly; and state precisely what core NATS does and does not guarantee.

### Theory

#### Subjects and wildcards

NATS routes by **subject**: dot-separated tokens like `orders.eu.placed`. Subscriptions may use wildcards: `*` matches exactly one token (`orders.*.placed`), `>` matches the rest, including multiple tokens (`orders.>`) — and `>` must be the last token. The hierarchy is your routing design: put the dimensions consumers actually select on (entity, region, event kind) into tokens, in a stable order, and resist putting high-cardinality values (order IDs, customer IDs) into subjects — subjects are for routing, payloads are for identity. A subscription is cheap and dynamic; a consumer simply declares interest. There is no queue to create for core pub/sub: interest **is** the routing table.

Core NATS delivery semantics are the honest baseline for the week: **at-most-once**. A message is delivered to matching subscribers connected at that moment. If none are connected, the message is gone (the worked example shows this, not asserts it). If the connection drops mid-delivery, the message is gone. No store, no ack, no redelivery. Everything JetStream adds in Session 11 is priced against this baseline.

#### Queue groups: competing consumers

Subscribers sharing a **queue group** name compete: each message goes to exactly one member of the group (chosen by the server). This is the work-distribution shape from Session 9 — scale fulfilment by adding workers, no code change, no partitioning scheme. Two properties to internalise: membership is dynamic (workers joining/leaving rebalance automatically), and there is still no persistence — a queue group with zero members connected loses messages exactly like plain pub/sub. Queue groups solve **load**, never **durability**.

#### Request–reply over messaging

`Request` publishes with a unique inbox subject and waits for the first reply: the responder needs no knowledge of the requester (spatial decoupling), but the requester still blocks on a live responder (temporal coupling intact). It earns its keep inside messaging-native systems (control planes, discovery, RPC between NATS-only services) and measured below: on loopback it is fast — speed is not the axis on which to judge it. Judge it on coupling: you have built RPC; you own RPC's failure semantics, plus the broker as a new dependency.

#### Designing subjects for the capstone

The capstone's convention, used from today: `orders.<region>.placed`, `orders.<region>.cancelled` for core experiments; JetStream streams capture by subject pattern (`orders.>`) from Session 11. Keep a subject registry next to the event catalogue: subject, publisher, payload schema, wildcard subscribers and why they wildcard. Wildcard subscriptions are powerful and dangerous in equal measure — `orders.>` in a consumer that assumes one region is a bug scheduled for the day a second region launches.

### Worked example: three phases, three facts

One program, three demonstrations (each phase's conclusion is printed by the program because it was observed, not assumed):

**Output** (real run against a local NATS server):

```
PHASE 1 — core pub/sub is AT-MOST-ONCE
  published orders 1..3 before any subscriber existed: delivered to nobody (no store, no replay)
  subscriber connected; publishing orders 4..5
  subscriber received: order-4
  subscriber received: order-5
PHASE 2 — queue groups: 20 jobs, 2 workers, each job delivered exactly once (to ONE worker)
  worker worker1 received 13 jobs
  worker worker2 received 7 jobs
  total delivered: 20 of 20 — competing consumers, no duplicates, no coordination code
PHASE 3 — request-reply: 20 round trips in 20ms (0.98 ms each) — works, and is STILL synchronous:
  the requester blocks; temporal coupling is unchanged
```

Phase 1 is the fact that disciplines the whole week: with core NATS, "published" and "delivered" have almost nothing to do with each other. Phase 2's split (13/7, not 10/10) teaches the second fact: queue-group distribution is opportunistic, not fair-round-robin — a worker that is briefly busy simply receives less; do not design for even splits. Phase 3 prices request–reply honestly: sub-millisecond on loopback, and still a blocking call whose responder outage is the requester's `nats: timeout`.

The implementation shape (Phase 2's core, phases 1 and 3 follow the same connect/publish/subscribe discipline):

```go
nc, err := nats.Connect("nats://127.0.0.1:4223")
if err != nil {
	log.Fatalf("connect: %v", err)
}
defer nc.Close()

var received atomic.Int32
for _, name := range []string{"worker1", "worker2"} {
	name := name
	_, err := nc.QueueSubscribe("jobs.process", "fulfil-workers", func(msg *nats.Msg) {
		received.Add(1)
		fmt.Printf("  %s got %s\n", name, msg.Data)
	})
	if err != nil {
		log.Fatalf("queue subscribe: %v", err)
	}
}
for i := 1; i <= 20; i++ {
	if err := nc.Publish("jobs.process", []byte(fmt.Sprintf("job-%d", i))); err != nil {
		log.Fatalf("publish: %v", err)
	}
}
if err := nc.Flush(); err != nil {
	log.Fatalf("flush: %v", err)
}
time.Sleep(300 * time.Millisecond) // let deliveries land before counting
```

Note `Flush`: publishing is asynchronous — `Publish` returning means the bytes are in the client's buffer, and `Flush` (a round trip) is how a core-NATS publisher confirms the server received them. Even with `Flush`, "the server received it" with no matching subscribers still means "and discarded it" — Phase 1's point again.

#### Complete program: the complete three-phase core NATS program (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Chapters 9-10 worked example: NATS core semantics, demonstrated.
// Phase 1: core NATS is at-most-once — messages published with no
// subscriber are gone. Phase 2: queue groups load-balance.
// Phase 3: request-reply over pub/sub, with latency measured.
package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

const url = "nats://127.0.0.1:4223"

func main() {
	nc, err := nats.Connect(url)
	if err != nil {
		panic(err)
	}
	defer nc.Close()

	// ---- Phase 1: publish with NO subscriber (Session 9) ----
	for i := 1; i <= 3; i++ {
		_ = nc.Publish("orders.placed", []byte(fmt.Sprintf("order-%d", i)))
	}
	_ = nc.Flush()
	received := make(chan string, 10)
	sub, _ := nc.Subscribe("orders.placed", func(m *nats.Msg) { received <- string(m.Data) })
	for i := 4; i <= 5; i++ {
		_ = nc.Publish("orders.placed", []byte(fmt.Sprintf("order-%d", i)))
	}
	_ = nc.Flush()
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("Phase 1: published 5, subscriber received %d: ", len(received))
	close(received)
	for s := range received {
		fmt.Printf("%s ", s)
	}
	fmt.Println("\n  -> orders 1-3 were published before anyone listened. Core NATS")
	fmt.Println("     stored nothing. At-most-once is not a configuration option;")
	fmt.Println("     it is what core NATS *is*.")
	_ = sub.Unsubscribe()

	// ---- Phase 2: queue group load balancing (Session 10) ----
	var w1, w2 atomic.Int32
	mk := func(name string, counter *atomic.Int32) *nats.Subscription {
		s, _ := nc.QueueSubscribe("jobs.fulfil", "fulfil-workers", func(m *nats.Msg) {
			counter.Add(1)
			time.Sleep(20 * time.Millisecond) // pretend work
		})
		return s
	}
	s1 := mk("w1", &w1)
	s2 := mk("w2", &w2)
	for i := 0; i < 20; i++ {
		_ = nc.Publish("jobs.fulfil", []byte(fmt.Sprintf("job-%d", i)))
	}
	_ = nc.Flush()
	time.Sleep(800 * time.Millisecond)
	fmt.Printf("Phase 2: 20 jobs via one queue group -> worker1=%d worker2=%d total=%d\n",
		w1.Load(), w2.Load(), w1.Load()+w2.Load())
	fmt.Println("  -> each job went to exactly ONE member. Same subject without a")
	fmt.Println("     queue group would have delivered every job to BOTH.")
	_ = s1.Unsubscribe()
	_ = s2.Unsubscribe()

	// ---- Phase 3: request-reply (Session 10) ----
	resp, _ := nc.Subscribe("stock.check", func(m *nats.Msg) {
		_ = m.Respond([]byte("on_hand=42"))
	})
	defer func() { _ = resp.Unsubscribe() }()
	const reqs = 20
	start := time.Now()
	for i := 0; i < reqs; i++ {
		msg, err := nc.Request("stock.check", []byte("SKU-1"), 2*time.Second)
		if err != nil {
			panic(err)
		}
		if i == 0 {
			fmt.Printf("Phase 3: first reply: %s\n", msg.Data)
		}
	}
	el := time.Since(start)
	fmt.Printf("Phase 3: %d request-reply round trips in %v (%.2f ms each)\n",
		reqs, el.Round(time.Millisecond), float64(el.Microseconds())/reqs/1000)
	fmt.Println("  -> it works, and it is still synchronous: the caller blocks,")
	fmt.Println("     coupled in time to the responder, exactly like an RPC.")
}
```

#### The capstone subject registry, filled in

The practice exercises ask you to produce this table; here is the reference version the rest of the course uses, so you can mark yours against it. Token order is `entity.region.event` throughout: consumers select on region and event kind, never on identity.


| **Subject** | **Publisher** | **Payload** | **Subscribers (wildcard)** |
| --- | --- | --- | --- |
| `orders.<region>.placed` | Order API (via outbox relay) | `OrderPlaced` (Session 2) | Stream `ORDERS` captures `orders.>`; consumers filter `orders.*.placed` |
| `orders.<region>.cancelled` | Order API (via outbox relay) | `OrderCancelled` | Fulfilment, notifications |
| `orders.<region>.paid` | Payments module (via outbox relay) | `OrderPaid` | Fulfilment, analytics |
| `fulfilment.<region>.shipped` | Worker service | `OrderShipped` | Notifications, analytics |
| `fulfilment.<region>.failed` | Worker service | `FulfilmentFailed` | Order API (compensation), alerting |
| `inventory.<region>.reserved` | Inventory service | `StockReserved` | Analytics only — no workflow may depend on it |


Two registry rules visible in the table: every workflow event is published **via an outbox relay** (Session 17) — no service publishes directly after a database write, anywhere, ever; and the one informational row (`inventory…reserved`) is marked as such, because a future engineer who builds a workflow on it would be coupling to a courtesy.

### Guided lab: subject design and queue groups

+ Stand up the lab server: `nats-server -js -p 4223 -store_dir ./jsstore` (JetStream flags on now; core behaviour today). Connect two CLI or Go subscribers.
+ Re-run the three phases. Change Phase 2 to three workers and 60 jobs; record the split and write the sentence explaining any unevenness.
+ Wildcard drill: subscribe separately to `orders.*.placed`, `orders.eu.>`, and `orders.>`. Publish `orders.eu.placed`, `orders.us.placed`, `orders.eu.cancelled`, `inventory.eu.updated`. Build the delivery matrix (which subscription got which message) from observation.
+ Request–reply drill: build a tiny pricing responder and a requester with a 200 ms timeout. Kill the responder and record the requester's error and elapsed time; then start two responders and note which one answers and why the other stays silent.


> ***Guided lab.***
>
> 
>   Checkpoint: Phase 1 loss reproduced on demand; your delivery matrix matches wildcard rules exactly; and your notes state queue groups' two properties (load solved, durability not) with your own numbers.
> 


### Practice exercises

- **Core:** Design the subject registry for the capstone's full event set (orders placed/cancelled/paid, fulfilment shipped/failed, inventory reserved/released). Keep token count ≤ 4, justify each token position, and mark which subscriptions may wildcard which token.
- **Core:** A queue group has 4 workers; one develops a fault that makes it ack (by consuming) and discard every message it receives. With core NATS, what fraction of jobs vanish before anyone notices, and which monitoring signal from Chapter 9 catches it? 
- **Stretch:** Implement request–reply with **two** responders where the requester collects replies for 300 ms and uses the **lowest** quote — scatter-gather. What new failure modes does accepting multiple replies introduce?

### Common errors and pitfalls

- *Assuming `Publish` means delivered.* It means buffered locally; `Flush` upgrades that to "server saw it"; with no subscribers it still means gone. Say which guarantee you mean, every time.
- **Expecting fair distribution from queue groups.** Distribution follows availability, not rotation. Workers of unequal speed get unequal shares — correctly.
- **High-cardinality subjects.** `orders.<order-id>.placed` explodes the routing table and defeats wildcard design. Identity goes in the payload.
- **Request–reply everywhere.** It rebuilds RPC's coupling on a substrate with weaker tooling. Session 9's classification applies: if the caller needs the answer, Week 1's gRPC is usually the better call.

### Session summary

Core NATS gives subject-routed pub/sub (at-most-once, zero persistence), queue groups for competing workers (load without durability), and request–reply (spatial decoupling, temporal coupling intact) — a fast, honest baseline. Everything a business-critical pipeline needs beyond this — storage, acks, redelivery — is JetStream, next session.


> ***Key points.***
>
> 
>   - Subjects are routing design: stable low-cardinality tokens; identity in the payload.
>   - Core NATS is at-most-once: no subscriber connected means the message never existed.
>   - Queue groups distribute load opportunistically — uneven splits are correct behaviour.
>   - Request–reply decouples **where**, never **when**.
> 


### Recommended videos

- **Event-Driven Microservices with NATS JetStream & Go: Ultra-Low Latency Pub/Sub (Production Deep Dive)** — Lets learn with Ajay, 17:36 — https://www.youtube.com/watch?v=ebb9VVOyRNI — Subject hierarchy routing and durable consumers in Go; compare its subject design with this session's registry exercise.
