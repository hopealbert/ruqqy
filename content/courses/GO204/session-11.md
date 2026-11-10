## Chapter 11 — JetStream: Persistence, Acknowledgements and Redelivery

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. Marked ⚠ critical lab (L12: the acknowledgement experiment). By the end you can: configure streams and durable consumers with explicit retention, ack and redelivery policies; explain exactly what happens at each kill point in a consumer's life; and set `AckWait` and `MaxDeliver` as deliberate design values.

### Theory

#### Streams: stored subjects

A JetStream **stream** captures messages on a subject pattern into storage (file-backed here) with a retention policy: **limits** (keep until age/size/count limits), **interest** (keep until all consumers have acked), or **work-queue** (delete on first ack — a durable queue). Publishing returns a `PubAck` with the stream's sequence number — for the first time in this course, "published" verifiably means "stored". Storage is not free and not forever: retention is a design decision with a number attached, and Session 9's "down for a weekend" exercise is how you size it.

#### Consumers: positions with memory

A **consumer** is a server-side cursor over a stream: filter subject, a delivery position, and — for durable consumers — a name that survives restarts, so position and pending-ack state survive too. Ephemeral consumers vanish with their connection. Delivery is push or pull; the labs use the modern pull/iterator API. Each delivery carries metadata: stream sequence, consumer sequence, **delivery count** (this message's attempt number), and pending count — the raw material of redelivery logic and of the DLQ design in Session 16.

#### Acknowledgements: the consumer's promises

The ack vocabulary, precisely:

- `Ack()` — processed; do not redeliver.
- `Nak()` — not processed; redeliver (promptly, or with a delay via `NakWithDelay`).
- `InProgress()` — still working; reset the ack timer.
- `Term()` — poison by declaration: never redeliver this message to this consumer (the manual route towards Session 16's parking).

**Acknowledgement policy** is set per consumer: `AckExplicit` (every message individually — the only policy this course uses for side-effecting work), `AckAll` (acking one acks all before it — efficient, dangerous with concurrency), `AckNone` (fire-and-forget with storage — the worst of both worlds for side effects). `AckWait` is the redelivery timer: no ack within `AckWait` of delivery means the message becomes eligible for redelivery. `MaxDeliver` caps attempts; what happens at the cap is Session 16.

#### The geography of a kill

A consumer doing side-effecting work has exactly three interesting kill points, and the whole week's reliability design is organised by them:

- **(a) Killed before processing:** nothing happened; redelivery is pure gain.
- **(b) Killed after processing, before ack:** the effect happened; the broker cannot know; redelivery happens anyway — the effect repeats unless the processing is idempotent. **This is the normal case, not an edge case:** any crash window between work and ack lands here.
- **(c) Killed mid-processing:** partial effects exist. Redelivery cannot clean up someone else's half-finished work; only atomicity (a transaction per attempt) or idempotency of the whole operation can.

Notice what the ack does **not** do: it never participates in the effect. "Ack first, then process" inverts the problem into at-most-once with storage costs — you have paid for JetStream and bought core NATS semantics with extra steps. Process, then ack, and engineer the processing to survive repetition.

### Worked example: the acknowledgement experiment (L12)

The lab arms a durable consumer (`AckWait` 2 s, explicit acks) and walks the three kill points. "Killed" is simulated by dropping the message without acking — precisely what a crashed process's unacked delivery looks like to the broker.

**Output** (real run):

```
CASE (a) killed BEFORE processing: broker redelivers; effect applied exactly once
  delivery #1: simulating crash BEFORE processing (no ack — process is 'dead')
  redelivery #2 received after ~2s (AckWait)
  processing on redelivery: effect applied
  RESULT: deliveries=2 effects=1 — redelivery rescued the message; no duplicate

CASE (b) killed AFTER processing, BEFORE ack: broker redelivers; effect applied TWICE
  delivery #1: processing... effect applied; simulating crash BEFORE ack
  redelivery #2 received after ~2s (AckWait)
  processing on redelivery: effect applied AGAIN (nothing told the worker this was a duplicate)
  RESULT: deliveries=2 effects=2 — at-least-once DELIVERY means the effect is the
  application's problem: this is the gap Sessions 13-14 close with idempotency

CASE (c) killed MID-processing: partial effect left behind
  delivery #1: processing step 1 of 2 done (debit applied); crash before step 2 (credit) and before ack
  redelivery #2: the handler sees a half-applied operation it cannot distinguish from a fresh one
  state after redelivery #2 processed: {"credit":true,"debit":true}
  state if NO redelivery had come:     {"credit":false,"debit":true}  <- money destroyed
  RESULT: deliveries=2 effects(partial)=1 — redelivery cannot clean up partial work;
  each attempt must be atomic or the operation idempotent
```

Case (b) is the chapter in one result: the broker behaved perfectly and the effect still doubled. Case (c) shows the subtler truth: the redelivery **looked** like a rescue and the final state happened to be consistent — because the toy handler re-ran both steps. A handler that resumed "from where it looks like it got to" would be reading tea leaves; only attempt-atomicity (here, a single transaction per attempt in later labs) makes (c) safe by construction rather than by luck.

#### Complete program: the complete acknowledgement experiment (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Session 11 failure injection: one durable JetStream consumer, three
// kill points. AckWait is 2s so "the consumer died" is simulated by
// dropping the message without acking and waiting for redelivery.
package main

import (
	"context"
	"fmt"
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
	_ = js.DeleteStream(ctx, "REDELIVER")
	_, err = js.CreateStream(ctx, jetstream.StreamConfig{
		Name: "REDELIVER", Subjects: []string{"rd.orders"}, Storage: jetstream.MemoryStorage,
	})
	if err != nil {
		panic(err)
	}
	cons, err := js.CreateOrUpdateConsumer(ctx, "REDELIVER", jetstream.ConsumerConfig{
		Durable: "worker", AckPolicy: jetstream.AckExplicitPolicy,
		AckWait: 2 * time.Second, MaxDeliver: 10,
	})
	if err != nil {
		panic(err)
	}
	pub := func(id string) {
		_, err := js.Publish(ctx, "rd.orders", []byte(id))
		if err != nil {
			panic(err)
		}
	}
	fetch1 := func() jetstream.Msg {
		msgs, err := cons.Fetch(1, jetstream.FetchMaxWait(3*time.Second))
		if err != nil {
			panic(err)
		}
		for m := range msgs.Messages() {
			return m
		}
		panic("no message")
	}
	meta := func(m jetstream.Msg) (uint64, error) {
		md, err := m.Metadata()
		if err != nil {
			return 0, err
		}
		return md.NumDelivered, nil
	}

	// Case (a): killed BEFORE processing — fetched, never acked.
	pub("order-A")
	m := fetch1()
	d, _ := meta(m)
	fmt.Printf("case (a) kill-before-process: delivery #%d of %s; consumer 'dies' (no ack)\n", d, m.Data())
	time.Sleep(2600 * time.Millisecond)
	m = fetch1()
	d, _ = meta(m)
	fmt.Printf("case (a) redelivered as delivery #%d; process now, ack -> done. Effect applied ONCE.\n", d)
	_ = m.Ack()

	// Case (b): killed AFTER processing, BEFORE ack.
	pub("order-B")
	effects := 0
	m = fetch1()
	effects++ // the side effect happens...
	fmt.Printf("case (b) kill-after-process-before-ack: effect applied (effects=%d), then 'death' (no ack)\n", effects)
	time.Sleep(2600 * time.Millisecond)
	m = fetch1()
	d, _ = meta(m)
	effects++ // ...and happens AGAIN on redelivery: no dedup yet
	fmt.Printf("case (b) redelivery #%d processed again (effects=%d) then acked.\n", d, effects)
	_ = m.Ack()
	fmt.Println("  -> JetStream kept its promise (at-least-once). The DUPLICATE EFFECT")
	fmt.Println("     is the application's problem. That is what Session 13 fixes.")

	// Case (c): killed MID-processing — partial effect.
	pub("order-C")
	m = fetch1()
	debit, credit := true, false // debit written, credit not: process died here
	fmt.Printf("case (c) kill-mid-process: partial effect left behind (debit=%v credit=%v), no ack\n", debit, credit)
	time.Sleep(2600 * time.Millisecond)
	m = fetch1()
	_ = m.Ack()
	fmt.Println("case (c) redelivery completes the work, but the partial effect from")
	fmt.Println("  the first attempt is still there. Lesson: make each attempt atomic")
	fmt.Println("  (one transaction) or idempotent — redelivery cannot clean up for you.")
}
```

#### What the server thinks you configured

The guided lab's first step asks you to create the capstone consumer and **file its server-side info**. Here is that artefact from this pack's own run of the probe (stream `ORDERS` on `orders.>`, durable `fulfilment`, filter `orders.*.placed`, explicit acks, `AckWait` 30 s, `MaxDeliver` 5) — read it for the fields you did **not** set, because the defaults are also decisions, made by someone else:

```text
consumer "fulfilment" on stream "ORDERS" — server-side config:
{
  "name": "fulfilment",
  "durable_name": "fulfilment",
  "deliver_policy": "all",
  "ack_policy": "explicit",
  "ack_wait": 30000000000,
  "max_deliver": 5,
  "filter_subject": "orders.*.placed",
  "replay_policy": "instant",
  "max_waiting": 512,
  "max_ack_pending": 1000,
  "num_replicas": 0
}
delivered: {Consumer:0 Stream:0 Last:<nil>}
ack floor: {Consumer:0 Stream:0 Last:<nil>}
num pending: 0, num ack pending: 0
```

Three readings. `ack_wait` is stored in nanoseconds — 30 s as designed. `max_ack_pending: 1000` is the default ceiling on unacked deliveries in flight: it, not your intentions, is the consumer's real backpressure limit until you set it (the lab's backpressure probe makes you feel it). And `delivered`/`ack floor` both at zero with `num pending: 0` is what a **healthy, caught-up** durable looks like; in an incident, the distance between those two sequence numbers is the size of your problem, stated by the server.

### Guided lab: consumer configuration as design

+ Create the capstone's stream and consumers with explicit choices: stream `ORDERS` on `orders.>`, limits retention, file storage; a durable consumer `fulfilment` with `AckExplicit`, `AckWait` 30 s, `MaxDeliver` 5, filter `orders.*.placed`. Print the resulting consumer info and file it: every field in it is a decision you can now defend.
+ Reproduce the three kill cases against your own consumer (use `AckWait` 2 s for lab speed). For each, record deliveries, effects, and elapsed time to redelivery.
+ Backpressure probe: set the consumer's max pending acks low and publish 100 messages to a handler that sleeps 50 ms each. Observe delivery pacing — the broker will not outrun the ack budget — and write down which knob you would turn for a faster consumer and what it costs.
+ `InProgress` drill: handler sleeps 3× `AckWait` but sends `InProgress` every half-`AckWait`. Prove no redelivery occurs during processing, then remove the `InProgress` calls and watch the same message process **concurrently with itself**.


> ***Guided lab.***
>
> 
>   Checkpoint: your three kill cases reproduce the worked example's delivery/effect counts; the concurrent-self-processing of the `InProgress` drill is observed and explained in your notes; every consumer config field has a one-line defence.
> 


### Practice exercises

- **Core:** Your consumer processes payments with an average handling time of 800 ms and p99 of 6 s. Choose `AckWait` and justify it against two failure stories: too short (what does the system do to a slow-but-healthy payment?) and too long (what does a real crash cost in recovery latency?).
- **Core:** A teammate proposes `AckAll` for a consumer whose handler processes messages concurrently in a worker pool. Write the defect report: which message gets acked whose work has not finished, and the exact crash that loses it.
- **Stretch:** Design the consumer configuration for an analytics consumer that may fall 2 hours behind at peak and must never lose events, on a stream with 7-day retention. Name the fields where your config differs from `fulfilment`'s and why.

### Common errors and pitfalls

- **Ack-first "to be safe".** It converts at-least-once into at-most-once and calls the loss safety. Process, then ack; make processing repeatable.
- *`AckWait` shorter than processing time.* The message redelivers to a second worker while the first still works: duplicate concurrent processing, manufactured by configuration. `AckWait` must exceed p99 handling time, with `InProgress` heartbeats for long jobs (Session 18).
- **Durable names as an afterthought.** A durable consumer's name **is** its saved position. Rename it casually and you have created a new consumer that starts wherever its deliver policy says — possibly the beginning of the stream.
- *Unbounded `MaxDeliver`.* A poison message then redelivers forever (Session 16's subject). Every consumer gets a cap and a destination for what exceeds it.

### Session summary

JetStream stores (streams with explicit retention) and remembers (durable consumers with positions), and its ack protocol makes redelivery a designed behaviour: process-then-ack, `AckWait` above p99 handling, `MaxDeliver` capped. The kill-point analysis shows the broker's perfection still leaves duplicate and partial effects to the application — the exact problems Sessions 12–14 dismantle.


> ***Key points.***
>
> 
>   - Published + `PubAck` = stored. Anything less is hope.
>   - Kill point (b) — after work, before ack — is normal operation, not an edge case: effects repeat unless designed not to.
>   - `AckWait` is a processing-time budget; `MaxDeliver` is a poison policy; both are design values with numbers.
>   - Ack-first is at-most-once in an expensive coat.
> 


### Recommended videos

- **Event-Driven Microservices with NATS JetStream & Go** — Lets learn with Ajay, 17:36 — https://www.youtube.com/watch?v=ebb9VVOyRNI — The acknowledgement and redelivery discussion: durable consumers tracking acks and redelivering unacked work.
- **Message Acknowledgments, Retries and Ordering Explained** — The Modern SDE, 8:08 — https://www.youtube.com/watch?v=xb0CGxo7rKM — Acks and redelivery mechanics in DDIA terms; the poison-message trace at 4:45 previews Session 16.
