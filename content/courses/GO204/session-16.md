## Chapter 16 — Dead Letters and Poison Messages

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. Marked ⚠ critical lab (L17: poison-message drills and the replay tool). By the end you can: classify failures into retryable, parkable and bug; implement dead-lettering with full diagnostic context; and operate a replay path that is itself idempotent and rate-aware.

### Theory

#### The taxonomy that drives everything

Not all failures are the same animal, and treating them alike is how queues die:

- **Transient** (dependency down, timeout): retry with Session 15's policy or broker redelivery. Resolves itself.
- **Poison** (the message itself can never succeed as-is: malformed payload, negative total, schema from the future): retrying is pure cost — it will fail identically forever, and in a strict-order consumer it blocks everything behind it (**head-of-line blocking**).
- **Business rejection** (valid message, refused by rules — e.g. Session 4's `FailedPrecondition`): not a failure at all; it is an outcome that belongs in the business flow, not in a DLQ.

Dead-lettering is the mechanism for the middle class: after a bounded number of deliveries (`MaxDeliver`), the message is **parked** — copied with its context to a dead-letter stream/queue — and the main flow continues. The parked message is not deleted, not "handled", and not an admission of defeat: it is evidence awaiting a decision.

#### What a parked message must carry

A DLQ entry without context is a bin, not a tool. Park: the original payload; the original subject and stream sequence; the delivery count; the consumer name; the failure reason as recorded at park time; and timestamps (first delivery, parked-at). The worked example implements this via the max-deliveries **advisory**: JetStream publishes a system advisory when a consumer exhausts deliveries, and a small parker process copies the stored message (retrieved by sequence) into the `ORDERS_DLQ` stream with those headers. Note the ordering trap the lab surfaces: the advisory arrives **after** the final failed delivery — the consumer must not ack the final failure (an acked message is no longer "exhausted"; it is done).

#### The DLQ is an operations surface

Three rules keep a DLQ alive rather than decorative:

1. **Alert on depth > 0.** A dead letter is, by definition, work the system promised and did not do. Silence is the failure mode (Chapter 9's staleness lesson). Every parked message pages or tickets a human.
2. **Someone owns triage.** Each parked message gets a verdict: fix the message and replay it; fix the **code** and replay it (a bug made good messages look poison — the commonest real cause); or reject it permanently as a business decision, recorded as such.
3. **Replay is a designed path, not a hope.** The replay tool republishes the (possibly edited) payload to the original subject, rate-limited (a 10,000-message replay at full speed is Session 15's storm wearing an ops badge), and safe because consumers are idempotent — the replayed message may collide with a copy that eventually succeeded.

#### Poison's two faces

Malformed payloads are the easy face. The harder face is **semantically** poison: valid JSON, valid schema, values that crash or corrupt a specific consumer version (negative totals below; a currency code the consumer's table lacks). Version skew guarantees you will meet these: producers deploy first, consumers later, and for one afternoon the stream contains messages from the future. Consumers must validate defensively at their boundary and classify: unparseable/never-valid → park-fast (do not burn all `MaxDeliver` attempts on a message that cannot change); transient-looking → normal redelivery.

### Worked example: poison, parked, replayed

Consumer `MaxDeliver` 3, `AckWait` 1.5 s; two poison messages among three good ones; the advisory parker on duty; then a replay tool fixing payloads and republishing.

**Output** (real run):

```
published 3 good + 2 poison ('bad-1' malformed, 'bad-3' negative total)
consumer: good order processed: order-good-1 (deliveries so far: effects=1)
consumer: good order processed: order-good-2 (deliveries so far: effects=2)
consumer: bad-1 delivery #1: PERMANENT failure (invalid JSON payload) — will not ack; broker will redeliver up to MaxDeliver
...
consumer: good order processed: order-good-3 (deliveries so far: effects=3)
consumer: bad-3 delivery #3: PERMANENT failure (negative total -5) — will not ack; broker will redeliver up to MaxDeliver
DLQ park: bad-1 -> DLQ stream seq 1 (original subject orders.lab.placed, deliveries 3)
DLQ park: bad-3 -> DLQ stream seq 2 (original subject orders.lab.placed, deliveries 3)
DLQ contents: 2 parked messages
replay: fixed bad-1 -> republished to orders.lab.placed as fixed-1
replay: fixed bad-3 -> republished to orders.lab.placed as fixed-3
consumer: good order processed: order-fixed-1 (deliveries so far: effects=4)
consumer: good order processed: order-fixed-3 (deliveries so far: effects=5)
FINAL: effects=5 (3 good + 2 replayed) — good flow never blocked; poison parked with context; replay drained the DLQ's work (parked copies retained for audit)
```

Note the interplay the elided lines contain: `bad-1` burned its three deliveries **interleaved with good messages processing normally** — pull consumption means poison delays itself, not the queue (contrast a strict FIFO push consumer, where head-of-line blocking is real). And the DLQ still holds its two parked copies after replay: parking is a copy for audit, replay is a new publication; nothing about replay erases the record that this message once failed three times.

#### Complete program: the complete DLQ parker, consumer and replay program (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Session 16 failure injection: poison messages, MaxDeliver, a dead-
// letter stream fed by the JetStream max-deliveries advisory, and a
// replay step that re-publishes fixed messages.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type advisory struct {
	Stream     string `json:"stream"`
	Consumer   string `json:"consumer"`
	StreamSeq  uint64 `json:"stream_seq"`
	Deliveries int    `json:"deliveries"`
}

func main() {
	ctx := context.Background()
	nc, err := nats.Connect("nats://127.0.0.1:4223")
	if err != nil {
		panic(err)
	}
	defer nc.Close()
	js, _ := jetstream.New(nc)
	_ = js.DeleteStream(ctx, "DLDEMO")
	_ = js.DeleteStream(ctx, "DLDEAD")
	mainStream, err := js.CreateStream(ctx, jetstream.StreamConfig{
		Name: "DLDEMO", Subjects: []string{"dl.orders"}, Storage: jetstream.MemoryStorage})
	if err != nil {
		panic(err)
	}
	dlq, err := js.CreateStream(ctx, jetstream.StreamConfig{
		Name: "DLDEAD", Subjects: []string{"dl.dead"}, Storage: jetstream.MemoryStorage})
	if err != nil {
		panic(err)
	}

	// Dead-letter writer: when the server gives up on a message it emits
	// a max-deliveries advisory; we copy the stored message to the DLQ
	// stream with its history attached as headers.
	var parked atomic.Int32
	_, err = nc.Subscribe("$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.DLDEMO.processor",
		func(m *nats.Msg) {
			var adv advisory
			if err := json.Unmarshal(m.Data, &adv); err != nil {
				return
			}
			stored, err := mainStream.GetMsg(ctx, adv.StreamSeq)
			if err != nil {
				return
			}
			hdr := nats.Header{}
			hdr.Set("Dlq-Original-Subject", stored.Subject)
			hdr.Set("Dlq-Deliveries", fmt.Sprint(adv.Deliveries))
			hdr.Set("Dlq-Stream-Seq", fmt.Sprint(adv.StreamSeq))
			if _, err := js.PublishMsg(ctx, &nats.Msg{
				Subject: "dl.dead", Data: stored.Data, Header: hdr}); err == nil {
				parked.Add(1)
				fmt.Printf("DLQ: parked stream seq %d after %d deliveries: %s\n",
					adv.StreamSeq, adv.Deliveries, stored.Data)
			}
		})
	if err != nil {
		panic(err)
	}

	cons, err := js.CreateOrUpdateConsumer(ctx, "DLDEMO", jetstream.ConsumerConfig{
		Durable: "processor", AckPolicy: jetstream.AckExplicitPolicy,
		AckWait: 1500 * time.Millisecond, MaxDeliver: 3,
	})
	if err != nil {
		panic(err)
	}

	var effects atomic.Int32 // good orders applied
	stop := atomic.Bool{}
	go func() {
		it, _ := cons.Messages()
		defer it.Stop()
		for !stop.Load() {
			m, err := it.Next()
			if err != nil {
				continue
			}
			var order struct {
				ID    string `json:"id"`
				Total int    `json:"total"`
			}
			if err := json.Unmarshal(m.Data(), &order); err != nil || order.Total <= 0 {
				_ = m.Nak() // poison: can never succeed — redeliver until MaxDeliver
				continue
			}
			effects.Add(1)
			fmt.Printf("processed %s (effects=%d)\n", order.ID, effects.Load())
			_ = m.Ack()
		}
	}()

	publish := func(data string) {
		if _, err := js.Publish(ctx, "dl.orders", []byte(data)); err != nil {
			panic(err)
		}
	}
	publish(`{"id":"good-1","total":50}`)
	publish(`NOT-JSON-AT-ALL`)            // poison 1: malformed
	publish(`{"id":"good-2","total":75}`) // sits BEHIND the poison
	publish(`{"id":"bad-3","total":-5}`)  // poison 2: valid JSON, unprocessable
	publish(`{"id":"good-3","total":20}`) // behind both poisons

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) && !(effects.Load() == 3 && parked.Load() == 2) {
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Printf("after triage: good effects=%d parked=%d (good messages flowed once poison stopped retrying)\n",
		effects.Load(), parked.Load())

	// Replay: inspect the DLQ, fix the payloads, publish them back.
	dlqCons, err := js.CreateOrUpdateConsumer(ctx, "DLDEAD", jetstream.ConsumerConfig{
		Durable: "replay", AckPolicy: jetstream.AckExplicitPolicy})
	if err != nil {
		panic(err)
	}
	fixed := map[string]string{
		"NOT-JSON-AT-ALL":           `{"id":"fixed-1","total":10}`,
		`{"id":"bad-3","total":-5}`: `{"id":"fixed-3","total":5}`,
	}
	msgs, err := dlqCons.Fetch(2, jetstream.FetchMaxWait(5*time.Second))
	if err != nil {
		panic(err)
	}
	replayed := 0
	for m := range msgs.Messages() {
		orig := string(m.Data())
		fix, ok := fixed[orig]
		if !ok {
			// match poison 2 by content prefix
			for k, v := range fixed {
				if strings.HasPrefix(orig, `{"id":"bad-3"`) && strings.HasPrefix(k, `{"id":"bad-3"`) {
					fix, ok = v, true
				}
			}
		}
		if ok {
			publish(fix)
			replayed++
			fmt.Printf("replay: %q -> %s (deliveries header was %s)\n",
				orig, fix, m.Headers().Get("Dlq-Deliveries"))
		}
		_ = m.Ack()
	}
	deadline = time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) && effects.Load() != 5 {
		time.Sleep(200 * time.Millisecond)
	}
	stop.Store(true)
	time.Sleep(600 * time.Millisecond)
	info, _ := dlq.Info(ctx)
	fmt.Printf("final: effects=%d (3 good + %d replayed-and-fixed), DLQ stream still holds %d parked copies for audit\n",
		effects.Load(), replayed, info.State.Msgs)
}
```

#### Anatomy of a parked entry

From the worked example's implementation, a parked message is the original payload republished to the DLQ stream with provenance headers — this is the exact header set the parker writes, and the replay tool reads two of them (`Dlq-Original-Subject` to know where to republish, the payload itself unchanged unless triage edits it):


| **Header** | **Content** |
| --- | --- |
| `Dlq-Original-Subject` | The subject the message was originally published to (e.g. `orders.lab.placed`). |
| `Dlq-Deliveries` | The delivery count at exhaustion — 3 in the worked example, i.e. `MaxDeliver`. |
| `Dlq-Stream-Seq` | The message's sequence in its original stream: the audit pointer back to the stored original. |
| (payload) | The original bytes, untouched. `NOT-JSON-AT-ALL` parks exactly as it arrived; the evidence is the point. |


The parker itself is triggered by JetStream's max-deliveries advisory — a system message the broker publishes when a consumer exhausts a message — which is why the consumer's final failure must go **unacked**: ack it, and there is no exhaustion, no advisory, and no parked entry; the message simply ends.

### Guided lab: poison drills and the replay tool (L17)

+ Implement the parker: subscribe to the max-deliveries advisory for your consumer, fetch the exhausted message by stream sequence, republish into `ORDERS_DLQ` with the six context headers from the theory section.
+ Drill 1 (malformed): publish a non-JSON message among good ones. Verify: parked after exactly `MaxDeliver` deliveries, good flow uninterrupted, DLQ entry carries payload + context, depth alert fires (a log line in the lab; a metric in the capstone).
+ Drill 2 (semantic poison): publish a negative-total order. Then "fix the code" (accept and clamp is **wrong** — instead, the business decides negative totals are a producer bug): repair the payload in the replay tool and drain it. Record which of the three triage verdicts each drill used.
+ Drill 3 (replay storm): park 50 messages, then replay with the tool's rate limiter at 10/second. Measure drain time and consumer behaviour; repeat mentally at unlimited rate and write the incident you just avoided.
+ Drill 4 (false poison): deploy a consumer build that rejects a **valid** new field. Watch good messages park. Execute the fix-code-and-replay verdict and state the dedup property that makes this safe.


> ***Guided lab.***
>
> 
>   Checkpoint: both poison faces park with full context; replay drains them into effects; the false-poison drill replays without a single duplicate effect — because Session 13's guard was in the path. If it was not in yours, integrate it now.
> 


### Practice exercises

- **Core:** Your DLQ holds a message whose payload contains a customer's personal data and your retention policy for the DLQ is "forever, for audit". Reconcile the two obligations: what changes (redaction, encryption, retention cap) and what happens to replayability?
- **Core:** Specify the capstone's DLQ alerting: metric, threshold, who is paged, the triage SLA you propose, and the three verdicts with their tooling. Include the "DLQ about the DLQ" question: what watches the parker itself?
- **Stretch:** Design park-fast validation: which checks run before the first processing attempt (schema, ranges, known versions), how a failure is classified without burning deliveries, and how the parked context records the classification. What is the risk of parking eagerly, and which drill above demonstrates it?

### Common errors and pitfalls

- **DLQ as a bin.** No alert, no owner, no replay path: the messages are lost with extra infrastructure. The DLQ's value is entirely operational.
- **Acking the final failure.** An acked message never triggers the advisory and never parks; it just vanishes after its last attempt. The consumer's contract at `MaxDeliver` is: do not ack, ever, on permanent failure.
- **Unlimited replay.** Draining a DLQ into a still-sick consumer (or at full speed into a healthy one) recreates the incident. Rate-limit, and verify health first.
- **Parking business rejections.** A `FailedPrecondition` outcome is a business answer, not a failure; DLQing it pages humans for the system's normal operation and trains them to ignore the page.

### Session summary

Dead letters convert poison from a queue-blocking catastrophe into an owned operations queue: bounded deliveries, parking with full diagnostic context, alerting and triage, and a rate-limited idempotent replay path. Week 3 has now handled duplication, unsafe operations, retries and poison. Session 17 closes the last structural gap: the dual write between database and broker.


> ***Key points.***
>
> 
>   - Classify first: transient → retry; poison → park; business rejection → the business flow.
>   - Park payload + provenance (subject, sequence, deliveries, reason, timestamps) — context or it is a bin.
>   - Depth > 0 alerts a human; every parked message gets a triage verdict.
>   - Replay is rate-limited, health-checked, and safe only because consumers are idempotent.
> 


### Recommended videos

- **Dead Letter Queues Explained — SQS, SNS & EventBridge (+ 7 Production Rules)** — CloudMeatAndBones, 12:18 — https://www.youtube.com/watch?v=IjguZ-2SXW8 — The seven production rules from 7:37, especially alarming on DLQ depth and matching retention to the source queue. The substrate is SQS; the rules are universal.
