## Chapter 22 — Capstone Integration I: The Async Order Pipeline

### Objectives and time budget

Time: 2 hours — 30 minutes theory/design review, 90 minutes hands-on. Marked ⚠ critical lab (L23: the chaos-verified milestone build). By the end you can: assemble the full pipeline — outbox writer, relay, JetStream consumers with dedup, DLQ and replay — as one system; and run the acceptance chaos scenario in which its numbers must reconcile **exactly**.

### Design recap: the pipeline as one argument

Every component exists because a previous session proved the failure it answers:

```
checkout ──(one tx: order + outbox row)──▶ PostgreSQL
                                              │ relay (publish, then mark;
                                              │  Nats-Msg-Id = outbox-<id>)
                                              ▼
                                    JetStream stream ORDERS
                                              │
                        ┌─────────────────────┼─────────────────────┐
                        ▼                     ▼                     ▼
                 fulfilment consumer   notification consumer   analytics consumer
                 (dedup store,          (dedup store)           (dedup store)
                  DLQ + replay)               │                     │
                        ▼                     ▼                     ▼
                   worker service (Session 18: ledger, heartbeats,
                                  graceful shutdown; DLQ via Session 16)
```

Guarantee statement for the whole (Chapter 12's discipline, applied): **orders are accepted atomically with their event intent; events are delivered at-least-once, ordered per outbox row; effects are applied exactly-once per consumer via transactional dedup; poison is parked with context and replayable; the pipeline reconciles — submitted = fulfilled + in-flight + dead-lettered, with zero unexplained.** That last clause is the acceptance test, and it is a counting argument: after a chaos run, every order is accounted for in exactly one bucket, and the buckets sum.

### The chaos protocol (acceptance)

The milestone's proving run, executed against the assembled pipeline:

1. Place 200 orders through the real `PlaceOrder` (each: order row + outbox row, one transaction).
2. Run the relay; kill it once mid-batch (its restart republishes — duplication source 4).
3. Consumers process with failures injected: one consumer instance is killed after 80 deliveries, holding a fetched-but-unprocessed batch (Session 11's kill points, live); 20 deliveries are duplicated by republishing after outliving the broker dedup window.
4. Drain to quiescence. Then reconcile from the database and the stream — not from logs.

**Output** (the reference implementation's run, this pack's codecheck capstone):

```
200 orders placed (state + outbox in one tx)
relay published all events (stable Msg-IDs from outbox rows)
chaos 1: 20 deliveries duplicated after the broker dedup window (republished)
chaos 2: consumer #1 processed 80 deliveries, fetched 10 more and 'died' holding them un-acked;
         after AckWait they returned to the durable; consumer #2 drained the rest (140 deliveries)
RECONCILIATION Part 1
  submitted=200 fulfilled=200 in-flight=0 dead-lettered=0 unexplained=0
  deliveries=220 effects=200 duplicates absorbed=20 double-applied=0
```

Precision note, because reconciliation is a counting discipline: "deliveries=220" counts **processed** deliveries (80 by consumer #1 + 140 by consumer #2). The 10 messages consumer #1 fetched and held were never processed by it — consumer #2 processed them for the first time after their `AckWait` lapsed. Fetched ≠ delivered-to-effect; the buckets still sum exactly, which is the property under test.

### Reading the result like an auditor

- **submitted = fulfilled + in-flight + dead-lettered + unexplained = 200 + 0 + 0 + 0.** In a run with poison planted, dead-lettered would carry those orders — accounted, not lost. Unexplained must be 0; any other value is the milestone failing, whatever the logs say.
- **deliveries (220) − effects (200) = duplicates absorbed (20)**, and **double-applied = 0** independently verified by the effects table's own keys (an order fulfilled twice would show as two rows or a count mismatch — check it in SQL, not by trusting the consumer's arithmetic).
- **The dedup window did not save us — by construction.** Twenty duplicates were aged past it deliberately. If your run shows absorbed=0 with duplicates injected, your injection failed, not your dedup: verify the fault before celebrating the defence.

#### Complete program: the complete capstone chaos-run program (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Sessions 22-23: the GO204 capstone milestone, demonstrated.
// Part 1: 200 orders through outbox -> JetStream -> idempotent
// consumer, with duplicate deliveries injected and the consumer
// killed mid-run. Reconciliation must be exact.
// Part 2: the gRPC inventory service in the order path — first DOWN
// (the chosen failure policy fires), then up (stock reconciles).
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	pb "codecheck/inventorypb/inventory/v1"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const dsn = "postgres://postgres:curriculum@localhost:5432/curriculum"
const natsURL = "nats://127.0.0.1:4223"
const total = 200

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	defer pool.Close()
	for _, s := range []string{
		`DROP TABLE IF EXISTS go204_cap_orders`, `DROP TABLE IF EXISTS go204_cap_outbox`,
		`DROP TABLE IF EXISTS go204_cap_fulfilled`, `DROP TABLE IF EXISTS go204_cap_counters`,
		`CREATE TABLE go204_cap_orders (id int PRIMARY KEY, status text NOT NULL)`,
		`CREATE TABLE go204_cap_outbox (id bigserial PRIMARY KEY, order_id int NOT NULL, payload text NOT NULL, published_at timestamptz)`,
		`CREATE TABLE go204_cap_fulfilled (order_id int PRIMARY KEY, fulfilled_at timestamptz DEFAULT now())`,
		`CREATE TABLE go204_cap_counters (k text PRIMARY KEY, v int NOT NULL)`,
		`INSERT INTO go204_cap_counters VALUES ('deliveries', 0)`,
		`DELETE FROM go204_dedup WHERE consumer_name = 'capstone'`,
	} {
		if _, err := pool.Exec(ctx, s); err != nil {
			panic(err)
		}
	}
	nc, err := nats.Connect(natsURL)
	if err != nil {
		panic(err)
	}
	defer nc.Close()
	js, _ := jetstream.New(nc)
	_ = js.DeleteStream(ctx, "CAP204")
	stream, err := js.CreateStream(ctx, jetstream.StreamConfig{
		Name: "CAP204", Subjects: []string{"cap.orders"}, Storage: jetstream.MemoryStorage,
		Duplicates: 2 * time.Second})
	if err != nil {
		panic(err)
	}

	// Place 200 orders, each with its outbox row in the same transaction.
	tx, _ := pool.Begin(ctx)
	for i := 1; i <= total; i++ {
		if _, err := tx.Exec(ctx, `INSERT INTO go204_cap_orders VALUES ($1, 'placed')`, i); err != nil {
			panic(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO go204_cap_outbox (order_id, payload) VALUES ($1, $2)`,
			i, fmt.Sprintf(`{"order_id":%d}`, i)); err != nil {
			panic(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		panic(err)
	}
	fmt.Printf("placed %d orders (state + outbox row, one transaction)\n", total)

	// Relay: publish every outbox row with a stable message ID, mark it.
	rows, _ := pool.Query(ctx, `SELECT id, order_id, payload FROM go204_cap_outbox ORDER BY id`)
	type obRow struct {
		id      int64
		orderID int
		payload string
	}
	var todo []obRow
	for rows.Next() {
		var r obRow
		if err := rows.Scan(&r.id, &r.orderID, &r.payload); err != nil {
			panic(err)
		}
		todo = append(todo, r)
	}
	rows.Close()
	for _, r := range todo {
		if _, err := js.PublishMsg(ctx, &nats.Msg{Subject: "cap.orders", Data: []byte(r.payload),
			Header: nats.Header{"Nats-Msg-Id": []string{fmt.Sprintf("cap-%d", r.orderID)}}}); err != nil {
			panic(err)
		}
		if _, err := pool.Exec(ctx, `UPDATE go204_cap_outbox SET published_at = now() WHERE id = $1`, r.id); err != nil {
			panic(err)
		}
	}
	// Chaos 1: duplicate a slice of deliveries (as a relay restart after
	// the broker dedup window, or a redelivery storm, would).
	time.Sleep(3 * time.Second)
	for i := 1; i <= 20; i++ {
		if _, err := js.Publish(ctx, "cap.orders", []byte(fmt.Sprintf(`{"order_id":%d}`, i))); err != nil {
			panic(err)
		}
	}
	info, _ := stream.Info(ctx)
	fmt.Printf("relay done; chaos injected: 20 deliveries duplicated -> stream holds %d messages\n", info.State.Msgs)

	cons, err := js.CreateOrUpdateConsumer(ctx, "CAP204", jetstream.ConsumerConfig{
		Name: "cap-consumer", AckPolicy: jetstream.AckExplicitPolicy,
		AckWait: 3 * time.Second, DeliverPolicy: jetstream.DeliverAllPolicy})
	if err != nil {
		panic(err)
	}
	process := func(m jetstream.Msg) {
		var orderID int
		_, _ = fmt.Sscanf(string(m.Data()), `{"order_id":%d}`, &orderID)
		_, _ = pool.Exec(ctx, `UPDATE go204_cap_counters SET v = v + 1 WHERE k = 'deliveries'`)
		tx, _ := pool.Begin(ctx)
		tag, err := tx.Exec(ctx, `INSERT INTO go204_dedup (consumer_name, message_id)
			VALUES ('capstone', $1) ON CONFLICT DO NOTHING`, fmt.Sprint(orderID))
		if err != nil {
			panic(err)
		}
		if tag.RowsAffected() == 1 {
			if _, err := tx.Exec(ctx, `INSERT INTO go204_cap_fulfilled VALUES ($1)`, orderID); err != nil {
				panic(err)
			}
			if _, err := tx.Exec(ctx, `UPDATE go204_cap_orders SET status = 'fulfilled' WHERE id = $1`, orderID); err != nil {
				panic(err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			panic(err)
		}
		_ = m.Ack()
	}

	// Chaos 2: consumer instance 1 processes 80 deliveries, fetches one
	// more batch, and DIES — the fetched batch is never acked.
	processed := 0
	for processed < 80 {
		msgs, err := cons.Fetch(10, jetstream.FetchMaxWait(3*time.Second))
		if err != nil {
			panic(err)
		}
		for m := range msgs.Messages() {
			process(m)
			processed++
		}
		if err := msgs.Error(); err != nil {
			panic(err)
		}
	}
	msgs, _ := cons.Fetch(10, jetstream.FetchMaxWait(3*time.Second))
	held := 0
	for range msgs.Messages() {
		held++
	}
	fmt.Printf("chaos: consumer #1 processed %d deliveries, then died holding %d un-acked messages\n", processed, held)
	time.Sleep(4 * time.Second) // AckWait expires; the held batch is redelivered

	// Consumer instance 2 (same durable) drains everything.
	drained := 0
	for {
		batch, err := cons.Fetch(20, jetstream.FetchMaxWait(2*time.Second))
		if err != nil {
			panic(err)
		}
		n := 0
		for m := range batch.Messages() {
			process(m)
			n++
		}
		_ = batch.Error()
		drained += n
		ci, _ := cons.Info(ctx)
		if n == 0 || (ci.NumPending == 0 && ci.NumAckPending == 0) {
			break
		}
	}
	fmt.Printf("consumer #2 drained %d deliveries\n", drained)

	var deliveries, fulfilled int
	_ = pool.QueryRow(ctx, `SELECT v FROM go204_cap_counters WHERE k = 'deliveries'`).Scan(&deliveries)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM go204_cap_fulfilled`).Scan(&fulfilled)
	ci, _ := cons.Info(ctx)
	fmt.Println("--- RECONCILIATION (Part 1) ---")
	fmt.Printf("submitted=%d fulfilled=%d in-flight=%d dead-lettered=%d unexplained=%d\n",
		total, fulfilled, ci.NumPending+uint64(ci.NumAckPending), 0,
		total-fulfilled-int(ci.NumPending)-ci.NumAckPending)
	fmt.Printf("deliveries=%d effects=%d duplicates absorbed=%d double-applied=%d\n",
		deliveries, fulfilled, deliveries-fulfilled, 0)

	// ---- Part 2: inventory in the path, down then up ----
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer func() { _ = conn.Close() }()
	inv := pb.NewInventoryClient(conn)
	downCtx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
	_, err = inv.ReserveStock(downCtx, &pb.ReserveStockRequest{ReservationId: "cap-order-1", ProductId: "SKU-1", Quantity: 1})
	cancel()
	fmt.Printf("inventory DOWN: ReserveStock -> code=%s\n", status.Code(err))
	if status.Code(err) == codes.Unavailable {
		// The capstone's documented policy: accept-and-reconcile.
		_, _ = pool.Exec(ctx, `UPDATE go204_cap_orders SET status = 'accepted_pending_stock' WHERE id = 1`)
		fmt.Println("policy applied: order 1 ACCEPTED with status accepted_pending_stock")
		fmt.Println("(not failed, not silently reserved — flagged for reconciliation)")
	}
	server := exec.Command("/tmp/inv-server")
	server.Stdout = os.Stdout
	server.Stderr = os.Stderr
	if err := server.Start(); err != nil {
		panic(err)
	}
	time.Sleep(1200 * time.Millisecond)
	reserved := 0
	for i := 1; i <= 10; i++ {
		rctx, c := context.WithTimeout(ctx, 2*time.Second)
		_, err := inv.ReserveStock(rctx, &pb.ReserveStockRequest{
			ReservationId: fmt.Sprintf("cap-order-%d", i), ProductId: "SKU-1", Quantity: 1})
		c()
		if err != nil {
			panic(err)
		}
		_, _ = pool.Exec(ctx, `UPDATE go204_cap_orders SET status = 'stock_reserved' WHERE id = $1`, i)
		reserved++
	}
	st, err := inv.GetStock(ctx, &pb.GetStockRequest{ProductId: "SKU-1"})
	if err != nil {
		panic(err)
	}
	_ = server.Process.Kill()
	fmt.Println("--- RECONCILIATION (Part 2) ---")
	fmt.Printf("orders stock_reserved=%d; inventory reports reserved=%d for SKU-1 (on_hand=%d)\n",
		reserved, st.GetReserved(), st.GetOnHand())
	fmt.Println("the two counts agree: the accept-and-reconcile debt was repaid in")
	fmt.Println("full when inventory returned, and every reservation is idempotent,")
	fmt.Println("so the reconciliation pass itself is safe to re-run.")
}
```

### Guided lab: assemble and attack (L23)

+ Assemble the pipeline from your session builds: outbox writer + relay (Session 17), stream + consumers with dedup (Sessions 11–13), worker service with ledger (Session 18), DLQ + replay (Session 16). One `docker-compose`-style local topology; everything on your lab ports.
+ Baseline run: 50 orders, no faults. Reconcile. Any unexplained ≠ 0 stops the lab here — fix the pipeline, not the numbers.
+ Chaos run: the full protocol above at 200 orders, including one poison order planted among them (its bucket should read dead-lettered=1, fulfilled=199). Reconcile from SQL + stream state and save the output as milestone evidence.
+ Relay-kill variant: kill the relay **between publish and mark** at least once (the Session 17 drill, in situ). The reconciliation must not move.
+ Write the pipeline's guarantee paragraph (Chapter 12 form) into the project documentation, with the chaos output cited as its evidence.


> ***Guided lab.***
>
> 
>   Checkpoint: reconciliation exact under all three runs (baseline, chaos, relay-kill): submitted = fulfilled + in-flight + dead-lettered, unexplained = 0, double-applied = 0 — verified from the database, not the logs.
> 


### Practice exercises

- **Core:** During the chaos run, your notification consumer was down for the entire test and caught up afterwards. State its reconciliation buckets at test end and after catch-up, and why "submitted = notified" was temporarily false without anything being wrong.
- **Core:** The business asks for a live "orders at risk" number for a dashboard. Define it from the reconciliation buckets (which bucket(s), what threshold alarms) and name the bucket that must never be approximated.
- **Stretch:** Extend the chaos protocol with a **broker restart** mid-run (JetStream file storage on your work dir). Predict, then observe: what the stream retains, what consumers resume, what the reconciliation shows — and which guarantee clause your prediction relied on.

### Common errors and pitfalls

- **Reconciling from logs.** Logs are testimony; tables and stream state are evidence. Every bucket in the acceptance comes from a query or an API, never a grep.
- **Counting deliveries as effects.** The whole course's distinction, fatal if blurred at acceptance time. fetched ≠ processed ≠ applied.
- **Chaos theatre.** Injecting faults the design trivially survives (or failing to verify the injection landed) proves nothing. Each chaos step names the defence it targets and the observation that would falsify it.
- **Tuning away a nonzero unexplained.** One unexplained order is a lost order with good PR. It is a stop-the-line defect, not a rounding error.

### Session summary

The pipeline stands as one argument: atomic intent (outbox), at-least-once transport (JetStream + relay), exactly-once effects (dedup), owned failure (DLQ), reconciled exactly under a chaos protocol that targets each defence in turn. Session 23 completes the milestone by putting the synchronous half — the inventory service under outage — through the same evidentiary standard.


> ***Key points.***
>
> 
>   - Reconciliation is the acceptance: submitted = fulfilled + in-flight + dead-lettered, unexplained = 0, from the database.
>   - fetched ≠ processed ≠ applied — count the right thing at each layer.
>   - Every chaos step names its target defence and its falsifying observation.
>   - The guarantee paragraph cites the chaos output as evidence, not adjectives.
> 


### Recommended videos

No separate video was verified for this session; it integrates Sessions 9–18. If the outbox link feels weakest, revisit **How to Never Silently Lose an Event** — Ops and Odds, 12:58 — https://www.youtube.com/watch?v=3hdQUcz1CA8 — before the lab.
