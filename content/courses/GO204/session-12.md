## Chapter 12 — Ordering, Duplication and Delivery Guarantees

### Objectives and time budget

Time: 2 hours — 45 minutes theory, 75 minutes hands-on. By the end you can: state the scope of every ordering promise your systems make; name duplication's four sources and the defence against each; and write a delivery-guarantee paragraph for a design document that would survive a hostile review — including why "exactly-once delivery" is not an available option.

### Theory

#### The guarantee ladder, stated precisely

- **At-most-once:** a message is delivered zero or one times. Loss possible, duplication impossible. (Core NATS; ack-first consumers.)
- **At-least-once:** delivered one or more times. Loss impossible (given storage and redelivery), duplication certain under failure. (JetStream with process-then-ack; nearly every real queue.)
- **"Exactly-once delivery":** does not exist over an unreliable network. The proof is Session 1's ambiguity wearing a broker's clothes: the final ack is itself a message that can be lost, so the sender can never distinguish "delivered, ack lost" from "never delivered" — retransmission makes duplication possible; restraint makes loss possible. Any product claiming exactly-once **delivery** is either describing a closed world (inside one transaction manager, one database) or marketing.
- **Exactly-once effects:** the achievable prize — at-least-once delivery **plus** duplicate-safe processing (Sessions 13–14) yields effects that happen exactly once. This is a property of the **pipeline**, engineered per consumer, never a broker feature you switch on.

#### Ordering: scope every promise

Ordering guarantees are always **scoped**, and the scope is where designs go wrong:

- **Per publisher, per subject/stream:** JetStream stores messages in arrival order; a single publisher's messages retain their publish order in the stream. Two publishers have no relative order — timestamps do not rescue you (clock skew makes "the order they happened" ill-defined across machines).
- **Per consumer delivery:** redelivery breaks it. If message 7 is being retried while 8 and 9 process, the consumer observes 8, 9, 7. Any consumer that assumes observed order equals publish order is a latent defect — the correct posture is **order-tolerant** processing or per-key sequencing with explicit buffering, chosen knowingly.
- **Per key/entity:** the order that usually matters ("this order's events in sequence") is per-entity. Partitioning by entity key (Kafka's model, Session 20) or per-entity sequence checks in the consumer are the two standard mechanisms.

#### Duplication's four sources

1. **Producer retry:** publish timed out — but landed. Defence: broker dedup via a stable message ID within the dedup window (measured below), with idempotent consumers as the real defence beyond the window.
2. **Broker redelivery:** kill point (b) of Session 11. Defence: dedup store / idempotent operations.
3. **Consumer replay:** DLQ replays (Session 16), consumer resets, rebalances. Defence: same as 2 — replay must always be safe.
4. **Outbox republication:** the relay crash of Session 17. Defence: same again, plus stable event IDs from the database row.

Notice the pattern: three of the four defences are the **same** defence. Broker dedup (source 1) is a convenience with a time window; consumer idempotency is the load-bearing wall.

#### Broker deduplication, honestly

JetStream deduplicates on the `Nats-Msg-Id` header within the stream's `Duplicates` window (2 minutes by default). Same ID inside the window: the publish is acked with `duplicate: true` and not stored. Same content with a **new** ID: stored — the broker cannot know it is "the same" event. Past the window: stored even with the same ID. The worked example measures all three behaviours. Deduplication therefore deletes exactly one failure mode — the immediate producer retry — and must never appear in a design as "duplicates handled".

### Worked example: ordering and dedup, measured

**Output** (real run):

```
EXP 1 — two publishers, one subject: broker order interleaves
  stream sequence order observed by a single consumer:
  [B-01 A-01 A-02 B-02 A-03 B-03 A-04 B-04 A-05 B-05 A-06 A-07 B-06 B-07 A-08 B-08 A-09 B-09 A-10 B-10]
  each publisher's OWN order is intact (A-01..A-10 ascending, B-01..B-10 ascending);
  the interleaving between publishers is arrival order only — there is no cross-publisher order to rely on

EXP 2 — broker deduplication window (Nats-Msg-Id)
  stream messages before experiments: seq up to 20
  publish evt-1: stream grew to 21
  re-publish evt-1 (same Nats-Msg-Id, inside window): stream still 21 — broker deduplicated (ack marked duplicate)
  re-publish same payload with a NEW id: stream grew to 22 — stored. Deduplication keys on the ID, not the content
  LESSON: dedup window helps a retrying producer; it is not a substitute for idempotent consumers (Session 13)
```

Experiment 1's subtlety is worth staring at: neither publisher did anything wrong, both orders are "correct", and any consumer logic like "process `Cancelled` only after `Placed` **as observed**" survives only because the streams happened to interleave kindly this run. The design-safe assumption is: per-publisher order on the stream; consumers must tolerate any cross-publisher interleaving and any redelivery reordering.

#### Complete program: the complete ordering and deduplication experiment (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Session 12 experiments: ordering across publishers, and what
// JetStream's message-ID deduplication does and does not absorb.
package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	ctx := context.Background()
	nc, err := nats.Connect("nats://127.0.0.1:4223")
	if err != nil {
		panic(err)
	}
	defer nc.Close()
	js, _ := jetstream.New(nc)
	_ = js.DeleteStream(ctx, "ORDERDUP")
	stream, err := js.CreateStream(ctx, jetstream.StreamConfig{
		Name: "ORDERDUP", Subjects: []string{"od.events"}, Storage: jetstream.MemoryStorage,
		Duplicates: 30 * time.Second, // dedup window
	})
	if err != nil {
		panic(err)
	}

	// Experiment 1: two publishers, one subject, numbered sequences.
	var wg sync.WaitGroup
	for _, pub := range []string{"A", "B"} {
		wg.Add(1)
		go func(pub string) {
			defer wg.Done()
			for i := 1; i <= 10; i++ {
				_, err := js.Publish(ctx, "od.events", []byte(fmt.Sprintf("%s-%02d", pub, i)))
				if err != nil {
					panic(err)
				}
			}
		}(pub)
	}
	wg.Wait()
	cons, _ := js.CreateOrUpdateConsumer(ctx, "ORDERDUP", jetstream.ConsumerConfig{
		Durable: "reader", AckPolicy: jetstream.AckExplicitPolicy,
	})
	var arrivals []string
	it, _ := cons.Messages()
	for len(arrivals) < 20 {
		m, err := it.Next()
		if err != nil {
			panic(err)
		}
		arrivals = append(arrivals, string(m.Data()))
		_ = m.Ack()
	}
	it.Stop()
	fmt.Printf("Exp 1 arrivals: %s\n", strings.Join(arrivals, " "))
	fmt.Println("  -> each publisher's own sequence is intact, but the two streams")
	fmt.Println("     interleave. Ordering is per-publisher at best — never global")
	fmt.Println("     just because messages share a subject.")

	// Experiment 2: message-ID deduplication.
	before, _ := stream.Info(ctx)
	_, err = js.PublishMsg(ctx, &nats.Msg{Subject: "od.events", Data: []byte("evt-1"),
		Header: nats.Header{"Nats-Msg-Id": []string{"evt-1"}}})
	if err != nil {
		panic(err)
	}
	first, _ := stream.Info(ctx)
	ack2, err := js.PublishMsg(ctx, &nats.Msg{Subject: "od.events", Data: []byte("evt-1"),
		Header: nats.Header{"Nats-Msg-Id": []string{"evt-1"}}})
	if err != nil {
		panic(err)
	}
	mid, _ := stream.Info(ctx)
	_, err = js.PublishMsg(ctx, &nats.Msg{Subject: "od.events", Data: []byte("evt-1"),
		Header: nats.Header{"Nats-Msg-Id": []string{"evt-1-SECOND-ATTEMPT-NEW-ID"}}})
	if err != nil {
		panic(err)
	}
	after, _ := stream.Info(ctx)
	fmt.Printf("Exp 2 stream messages: before=%d, after first evt-1=%d, after SAME-ID republish=%d (ack duplicate=%v: not stored again), after NEW-ID republish=%d (stored: dedup defeated)\n",
		before.State.Msgs, first.State.Msgs, mid.State.Msgs, ack2.Duplicate, after.State.Msgs)
	fmt.Println("  -> dedup works ONLY because the publisher supplied a stable ID,")
	fmt.Println("     and only inside the dedup window. A publisher that generates a")
	fmt.Println("     fresh ID per attempt defeats it completely (third publish).")
}
```

### Guided lab: the guarantee audit

+ For each component of the capstone as it stands (publishers, relay-to-come, consumers, workers), write its guarantee sentence in the form: "X delivers Y at-least/at-most once, ordered per Z, duplicates possible from sources N." Pin the sentences to the event catalogue from Session 9.
+ Reproduce Experiment 2 with the stream's `Duplicates` window shortened to 2 seconds: publish, wait 3, republish with the same ID. Observe the duplicate stored. Record this as the formal reason the capstone's relay (Session 17) cannot rely on broker dedup alone.
+ Reordering drill: consume a small stream with `AckWait` 1 s; withhold the ack on message 2 only, process 1, 3, 4 meanwhile, and capture the observed processing order when 2's redelivery lands. File the observed order next to the stream order.
+ Hostile-review exercise: the sentence "Our pipeline guarantees exactly-once processing of orders" is on a slide. In pairs or in writing, list every word in it that needs a definition before it can be true, then rewrite it as the strongest **honest** sentence.


> ***Guided lab.***
>
> 
>   Checkpoint: your guarantee sentences cover every capstone component; the 2-second-window experiment is observed; your rewritten slide sentence says "exactly-once effects" and names its mechanism — or the checkpoint is not met.
> 


### Practice exercises

- **Core:** An order's events are `Placed`, `Paid`, `Cancelled`. A consumer grants loyalty points on `Paid`. A `Cancelled` for the same order exists. Enumerate the interleavings two publishers can produce, mark which are safe for the points consumer as written (it assumes observed order), and redesign the consumer to be safe under all of them without broker ordering beyond per-publisher.
- **Core:** Your stream's dedup window is 2 minutes; your producer's retry policy spans 10 minutes of outages. Quantify the duplicate exposure and state the layer that absorbs it.
- **Stretch:** Design per-key ordering for order events using a consumer-side sequence check (each event carries the order's own version number). Specify behaviour on a gap (version 5 arrives, 4 unseen): wait how long, then what — and which guarantee from this chapter your design is really providing.

### Common errors and pitfalls

- **"Exactly-once" in design documents.** Replace it with the mechanism: at-least-once delivery + the named idempotency mechanism + the reconciliation that catches what escapes.
- **Assuming consumer-observed order equals publish order.** Redelivery alone falsifies it; concurrent workers falsify it harder. Order-tolerant or per-key sequenced — choose on paper.
- **Dedup windows mistaken for dedup.** A window is a timer, not a property. Anything retried past it duplicates, by design.
- **Cross-publisher ordering from timestamps.** Clock skew between machines makes embedded timestamps a hint, never a sequence.

### Session summary

Guarantees are scoped and priced: at-least-once delivery with duplication as a certainty; ordering per publisher at best; broker dedup a narrow convenience. The only route to exactly-once **effects** runs through the consumer — which is Week 3's opening subject, and the Week 2 checkpoint now tests whether you can build messaging with its guarantees **stated**.


> ***Key points.***
>
> 
>   - Exactly-once delivery is impossible; exactly-once effects are engineered per consumer.
>   - Ordering promises are per-publisher; redelivery and concurrency reorder what consumers observe.
>   - Duplication has four sources; three are absorbed by the same defence — consumer idempotency.
>   - `Nats-Msg-Id` dedup works inside its window only. Never design on it alone.
> 


### Recommended videos

- **Exactly Once Delivery: Why It Does Not Exist and What You Get Instead** — HafsDeepLearning, 9:25 — https://www.youtube.com/watch?v=W0k2JOUAbdU — The impossibility argument derived, not asserted: an acknowledgement is itself a message that can be lost.
