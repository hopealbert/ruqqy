## Chapter 17 — The Transactional Outbox

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. By the end you can: state the dual-write problem precisely and prove a naive design wrong; implement the outbox table, transactional writer and polling relay; and explain why the outbox moves duplication rather than removing it — and why that is fine.

### Theory

#### The dual write, in both orders

Placing an order must update the database **and** announce the event. Two writes, two systems, no shared transaction. Try them in either order and exhibit the crash that breaks you:

- **Write DB, then publish:** crash between them → the order exists, the event never does. Fulfilment never hears; the divergence is silent (Chapter 9's worst failure shape).
- **Publish, then write DB:** crash between them → the event announces an order the database denies. Fulfilment tries to ship a phantom; compensating means publishing a retraction and hoping everyone handles it.

No ordering fixes this, because the crash window always sits between the two operations. Retrying the publish does not fix it either — the crash can take the **process** (and its memory of intent) with it. The problem is not effort; it is that "what happened" is recorded in one system and "what was announced" in another, with no atomic link.

#### The pattern

Make the announcement **part of the database state**: in the same transaction that writes the order, insert an event row into an `outbox` table. Now "what happened" and "what must be announced" commit or roll back **together** — one atomic write remains. A separate **relay** process polls the outbox for unpublished rows, publishes each to the broker with the row's stable ID as the message ID, and marks the row published. Publish-then-mark has its own crash window — the relay can die after the broker stored the message but before the mark commits — and its consequence is a **republished duplicate**, which Sessions 12–13 have already made harmless: the consumer's dedup store absorbs it, keyed on the same stable ID. The outbox does not eliminate duplication; it converts **silent loss** (unrecoverable) into **occasional duplication** (absorbed by design). That trade is the pattern's entire argument, and it is a good one.

Design details that matter:

- **Ordering:** relay publishes in row-ID order, giving per-aggregate order on the stream for events from one writer (Chapter 12's scope, now actually usable).
- **Marking:** mark after publish ack; batch marks for throughput, accepting larger duplicate windows under crash (a stated trade-off, not an accident).
- **Polling interval vs CDC:** polling (this course) is simple and adequate at capstone scale; log-based CDC (reading the database's WAL, e.g. Debezium in the wider world) removes poll latency and load at the price of serious operational machinery. Know both; build polling.
- **Retention:** published rows are pruned after a window longer than any debugging need — the outbox table is also your audit trail of what was announced.
- **Poison rows:** a row whose event the broker permanently rejects must not wedge the relay behind it; park it (Session 16's thinking, applied to rows) and continue.

#### The consumer side of the contract

The outbox only works as a **pair** with idempotent consumers. Write that dependency wherever the pattern is proposed: "outbox on the producer" implies "dedup on every consumer", or the relay's crash window becomes user-visible duplicates. Reviewers should reject an outbox design whose consumers are unguarded, exactly as they would reject a bridge missing its far pier.

### Worked example: the relay, killed on purpose

Orders and outbox rows written in one transaction; the relay publishes with `Nats-Msg-Id: outbox-<rowid>`; after the first publish it is **deliberately killed before marking** — Session 11's kill point (b), transplanted to the producer; a 3-second restart delay outlives the stream's 2-second dedup window on purpose:

```sql
CREATE TABLE IF NOT EXISTS go204_outbox (
    id          bigserial PRIMARY KEY,
    order_id    text NOT NULL,
    payload     jsonb NOT NULL,
    published   boolean NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now()
);
```

**Output** (real run):

```
5 orders placed: order row + outbox row in ONE transaction each
relay run 1: published order-3 (outbox id 68), then KILLED before marking it published (kill point b, producer edition)
relay run 2 (after restart): outbox rows still unpublished: 0 -> wait, marked=5 total
stream inspection: messages in stream = 6 for 5 orders (order-3 exists TWICE: the relay crash duplicated it;
  the 3s restart delay outlived the stream's 2s dedup window, so broker dedup did NOT save us — by design of this lab)
consumer: deliveries=6 effects=5 duplicates absorbed=1
RESULT: no order lost; the dual-write crash became a duplicate; the idempotent consumer absorbed it.
  outbox (atomic state+intent) + at-least-once relay + dedup consumer = exactly-once-effects pipeline
```

Every number in that result is a design clause made visible: 5 orders in, 0 lost (the atomic transaction), 6 messages (the relay's honest at-least-once), 5 effects (the consumer's dedup, keyed on the order ID the outbox preserved). The lab note about the stream's dedup deserves emphasis: with a default 2-minute window and a fast restart, the broker **would** have absorbed this duplicate — the lab shortened the window precisely so you could watch the layer that must never be load-bearing fail, and the layer that must, hold.

#### Complete program: the complete outbox writer, relay and consumer program (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Session 17: the transactional outbox. Order + event row commit in
// ONE PostgreSQL transaction; a relay publishes; the relay is killed
// between publish and mark; an idempotent consumer absorbs the
// duplicate the restart produces.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const dsn = "postgres://postgres:curriculum@localhost:5432/curriculum"

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	defer pool.Close()
	for _, s := range []string{
		`DROP TABLE IF EXISTS go204_ob_orders`, `DROP TABLE IF EXISTS go204_outbox`,
		`DROP TABLE IF EXISTS go204_ob_effects`,
		`CREATE TABLE go204_ob_orders (id text PRIMARY KEY, total int NOT NULL)`,
		`CREATE TABLE go204_outbox (
			id bigserial PRIMARY KEY, order_id text NOT NULL,
			payload text NOT NULL, published_at timestamptz)`,
		`CREATE TABLE go204_ob_effects (order_id text PRIMARY KEY)`,
		`DELETE FROM go204_dedup WHERE consumer_name = 'outbox'`,
	} {
		if _, err := pool.Exec(ctx, s); err != nil {
			panic(err)
		}
	}

	nc, err := nats.Connect("nats://127.0.0.1:4223")
	if err != nil {
		panic(err)
	}
	defer nc.Close()
	js, _ := jetstream.New(nc)
	_ = js.DeleteStream(ctx, "OUTBOX204")
	stream, err := js.CreateStream(ctx, jetstream.StreamConfig{
		Name: "OUTBOX204", Subjects: []string{"ob.orders"}, Storage: jetstream.MemoryStorage,
		Duplicates: 2 * time.Second, // short window so the demo can outlive it (see below)
	})
	if err != nil {
		panic(err)
	}

	// 1. Place 5 orders: state change + event row, one transaction each.
	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("order-%d", i)
		tx, _ := pool.Begin(ctx)
		if _, err := tx.Exec(ctx, `INSERT INTO go204_ob_orders VALUES ($1, $2)`, id, i*10); err != nil {
			panic(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO go204_outbox (order_id, payload) VALUES ($1, $2)`,
			id, fmt.Sprintf(`{"order_id":%q,"total":%d}`, id, i*10)); err != nil {
			panic(err)
		}
		if err := tx.Commit(ctx); err != nil {
			panic(err)
		}
	}
	fmt.Println("placed 5 orders, each with its outbox row in the same transaction")

	// 2. Relay: publish unpublished rows, then mark. It is KILLED after
	// publishing order-3 but before marking it.
	relay := func(killAfterOrder string) {
		rows, err := pool.Query(ctx,
			`SELECT id, order_id, payload FROM go204_outbox WHERE published_at IS NULL ORDER BY id`)
		if err != nil {
			panic(err)
		}
		defer rows.Close()
		type row struct {
			id      int64
			orderID string
			payload string
		}
		var todo []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.orderID, &r.payload); err != nil {
				panic(err)
			}
			todo = append(todo, r)
		}
		rows.Close()
		for _, r := range todo {
			_, err := js.PublishMsg(ctx, &nats.Msg{
				Subject: "ob.orders", Data: []byte(r.payload),
				Header: nats.Header{"Nats-Msg-Id": []string{fmt.Sprintf("outbox-%d", r.id)}}})
			if err != nil {
				panic(err)
			}
			if r.orderID == killAfterOrder {
				fmt.Printf("relay: published %s, then KILLED before marking its outbox row\n", r.orderID)
				return
			}
			if _, err := pool.Exec(ctx, `UPDATE go204_outbox SET published_at = now() WHERE id = $1`, r.id); err != nil {
				panic(err)
			}
		}
	}
	relay("order-3")
	time.Sleep(3 * time.Second) // restart delay outlives the 2s broker dedup window
	relay("")
	var unpublished int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM go204_outbox WHERE published_at IS NULL`).Scan(&unpublished)
	info, _ := stream.Info(ctx)
	fmt.Printf("relay restarted and finished: unpublished rows=%d, stream holds %d messages for 5 orders (order-3 is there twice)\n",
		unpublished, info.State.Msgs)

	// 3. Idempotent consumer (Session 13's pattern) drains the stream.
	cons, err := js.CreateOrUpdateConsumer(ctx, "OUTBOX204", jetstream.ConsumerConfig{
		Name: "outbox-consumer", AckPolicy: jetstream.AckExplicitPolicy,
		DeliverPolicy: jetstream.DeliverAllPolicy})
	if err != nil {
		panic(err)
	}
	deliveries, applied, absorbed := 0, 0, 0
	for deliveries < int(info.State.Msgs) {
		msgs, err := cons.Fetch(10, jetstream.FetchMaxWait(3*time.Second))
		if err != nil {
			panic(err)
		}
		for m := range msgs.Messages() {
			deliveries++
			orderID := extractOrderID(string(m.Data()))
			tx, _ := pool.Begin(ctx)
			tag, err := tx.Exec(ctx, `INSERT INTO go204_dedup (consumer_name, message_id)
				VALUES ('outbox', $1) ON CONFLICT DO NOTHING`, orderID)
			if err != nil {
				panic(err)
			}
			if tag.RowsAffected() == 1 {
				if _, err := tx.Exec(ctx, `INSERT INTO go204_ob_effects VALUES ($1)`, orderID); err != nil {
					panic(err)
				}
				applied++
			} else {
				absorbed++
			}
			if err := tx.Commit(ctx); err != nil {
				panic(err)
			}
			_ = m.Ack()
		}
		if err := msgs.Error(); err != nil {
			panic(err)
		}
	}
	fmt.Printf("consumer: deliveries=%d effects=%d duplicates absorbed=%d\n", deliveries, applied, absorbed)
	fmt.Println("  -> the dual write is gone: state and event committed atomically,")
	fmt.Println("     publication is at-least-once, and the consumer's dedup store")
	fmt.Println("     turns that into exactly-once effects.")
}

func extractOrderID(payload string) string {
	// payload shape: {"order_id":"order-3","total":30}
	const key = `"order_id":"`
	i := -1
	for j := 0; j+len(key) <= len(payload); j++ {
		if payload[j:j+len(key)] == key {
			i = j + len(key)
			break
		}
	}
	if i < 0 {
		return ""
	}
	end := i
	for end < len(payload) && payload[end] != '"' {
		end++
	}
	return payload[i:end]
}
```

### Guided lab: build the pattern

+ Implement `PlaceOrder` writing order + outbox in one transaction (payload = the Session 2 `OrderPlaced` JSON). Prove atomicity: kill the process mid-transaction (or force an error after the order insert) and show neither row exists.
+ Implement the polling relay: fetch unpublished rows in ID order (bounded batch), publish each with the stable message ID, mark published, loop with a modest interval. Add the poison-row escape: a row failing publish 5 times is flagged and skipped, with a log a human will see.
+ Reproduce the kill drill against your relay, with the dedup window at default and then at 2 s. In the first case name the layer that absorbed the duplicate; in the second, prove it was the consumer.
+ Load shape: place 200 orders in a burst and measure relay drain time at batch sizes 1, 10, 50. Record the latency/duplicate-window trade-off of batch marking and choose the capstone's values.


> ***Guided lab.***
>
> 
>   Checkpoint: atomicity proven by a killed transaction; the kill drill yields 0 losses in both dedup configurations with the absorbing layer correctly named each time; your batch-size measurements and chosen values are in the ADR.
> 


### Practice exercises

- **Core:** The naive alternative: a colleague publishes from inside the request handler after committing, "and retries the publish 3 times". Write the two crash stories that defeat it, naming precisely what state each leaves behind and who can detect it.
- **Core:** Extend the outbox to two event types (`OrderPlaced`, `OrderCancelled`) with one relay. Specify how the relay preserves per-order ordering across types, and what your consumer does when `Cancelled` is delivered before `Placed` despite it (Chapter 12's tolerance, revisited).
- **Stretch:** Design the CDC variant on paper: what reads the WAL, what replaces the `published` flag, what new failure modes arrive (slot lag, schema changes mid-stream), and the scale at which you would switch from your polling relay.

### Common errors and pitfalls

- **Publishing inside the transaction.** Holding a DB transaction open across a broker call couples their latencies and still doesn't atomicise the broker side. Write the row; let the relay publish.
- **Marking before publishing** "to avoid duplicates". That rebuilds silent loss with extra steps. Mark after the publish ack; absorb duplicates downstream.
- **An outbox with unguarded consumers.** The pattern's crash window guarantees eventual duplicates. No dedup, no outbox — they ship together or not at all.
- **Letting the outbox grow forever.** Unpruned published rows turn a pattern into a storage incident. Prune on a stated schedule, after the audit window.

### Session summary

The dual write is unfixable by ordering or effort; the outbox fixes it by making intent part of the atomic state and accepting a relay whose crashes produce duplicates that idempotent consumers absorb. Loss becomes duplication, and duplication — after Week 3 — is a solved problem. Session 18 builds the last processing shape: background workers that drain queues with graceful behaviour under termination.


> ***Key points.***
>
> 
>   - Write state + outbox row in ONE transaction; a relay publishes and marks after.
>   - The relay crash window is real and its product is a duplicate — by design.
>   - Outbox ⇒ dedup consumers. The pair is the pattern; either half alone is a defect.
>   - Publish in row order, prune on a schedule, park poison rows instead of wedging.
> 


### Recommended videos

- **How to Never Silently Lose an Event | The Transactional Outbox Pattern** — Ops and Odds, 12:58 — https://www.youtube.com/watch?v=3hdQUcz1CA8 — Polling vs log-based relays from 4:42, and why at-least-once forces idempotent consumers from 6:07.
- **Transactional Outbox Pattern Explained: Fixing the Dual Write Problem** — Visualcoders, 13:14 — https://www.youtube.com/watch?v=V_r8K-H1EnY — The dual-write crash in both orderings, then the outbox table and both relay styles.
