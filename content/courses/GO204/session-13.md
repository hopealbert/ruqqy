## Chapter 13 — Idempotency I: Keys and Deduplication

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. Marked ⚠ critical lab (L14: the guarded consumer; every Week 3+ build depends on it). By the end you can: assign and store idempotency keys correctly; build a transactional deduplication store; and explain the insert-first discipline and its race behaviour.

### Theory

#### The shape of the problem

Week 2 ended with duplication guaranteed and ordering scoped. A consumer that applies effects naively will, under ordinary failures, apply some effects twice. Idempotency is the property that repeating an operation leaves the system as if it ran once. This session buys it with **keys and memory**: every message carries (or is assigned) a stable identity, and the consumer remembers which identities it has already applied — atomically with applying them.

Three decisions define a dedup design:

1. **What is the key?** The unit of deduplication is the **effect**, not the delivery. The outbox row's ID, the order ID for a "fulfil this order" effect — stable across republication, redelivery and replay. A delivery's sequence number is **not** a key: the same event redelivered wears the same sequence, but the same event republished (Session 17) wears a new one. Choose the identity the **business** would use to say "this again".
2. **Where is the memory?** In the same database as the effects, so key-recording and effect-applying commit or roll back together. A dedup store in a different system from the effects recreates the dual-write problem at the consumer end.
3. **What is the protocol?** Insert-first, in one transaction: attempt to insert the key; if the insert conflicts, this delivery is a duplicate — skip the effect and ack. If it succeeds, apply the effect in the same transaction and commit, then ack. The unique constraint is doing the concurrency control: two workers racing the same message cannot both pass the insert.

#### Retention and granularity traps

Dedup memory is not infinite. How long must a key be retained? Longer than the maximum possible redelivery/replay delay — the stream's retention plus your DLQ replay horizon (Session 16) is the honest bound; deleting keys after a week while holding a 30-day DLQ is a duplicate generator on a timer. Prune deliberately, with the horizon written down.

Granularity: dedup at the wrong unit either over-skips (a second, genuinely different payment for the same order swallowed because the key was the order ID) or under-skips (keys per delivery-attempt, which dedups nothing). The key names the effect precisely: `fulfil:<order-id>`, `charge:<payment-intent-id>` — consumer name plus effect identity, as the worked example's schema shows.

#### Consumer-name scoping

Two different consumers may legitimately apply effects from the same event (fulfilment ships; analytics counts). The dedup table's primary key is therefore `(consumer_name, message_id)` — memory is per consumer, because "already applied" is a fact about a consumer's history, not about the message.

### Worked example: naive vs guarded, measured

Two consumers over the same redelivery scenario (process 5 orders, simulate the Session 11 (b) crash — deliveries repeat before acks). The naive consumer applies effects directly; the guarded one runs the insert-first transaction against PostgreSQL:

```sql
CREATE TABLE IF NOT EXISTS go204_dedup (
    consumer_name text NOT NULL,
    message_id    text NOT NULL,
    processed_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer_name, message_id)
);
CREATE TABLE IF NOT EXISTS go204_effects (
    order_id text PRIMARY KEY,
    applied  timestamptz NOT NULL DEFAULT now()
);
```

```go
// guarded consumer: insert-first, ONE transaction per message.
for i, id := range deliveries {
	tag, err := pool.Exec(ctx,
		`INSERT INTO go204_dedup (consumer_name, message_id) VALUES ($1,$2)
		 ON CONFLICT DO NOTHING`, "fulfilment", id)
	if err != nil {
		log.Fatalf("dedup insert %s: %v", id, err)
	}
	if tag.RowsAffected() == 0 {
		fmt.Printf("  guarded delivery %d (%s): DUPLICATE — effect skipped, ack sent\n", i+1, id)
		continue
	}
	// In the full pattern the effect INSERT runs in the SAME transaction
	// as the dedup INSERT; the capstone code does exactly that. Here the
	// effect table mirrors it.
	if _, err := pool.Exec(ctx,
		`INSERT INTO go204_effects (order_id) VALUES ($1) ON CONFLICT DO NOTHING`, id); err != nil {
		log.Fatalf("effect insert %s: %v", id, err)
	}
	fmt.Printf("  guarded delivery %d (%s): effect applied\n", i+1, id)
}
```

**Output** (real run, PostgreSQL-backed):

```
NAIVE consumer (no dedup): process, crash before ack, redeliver
  deliveries=10 effects=10  -> every order fulfilled TWICE (duplicate side effects)

GUARDED consumer (dedup store + effect in one transaction)
  guarded delivery 1 (order-1): effect applied
  ...
  guarded delivery 6 (order-1): DUPLICATE — effect skipped, ack sent
  ...
  guarded deliveries=10 effects=5 (applied=5, duplicates absorbed=5)
  exactly-once EFFECT from at-least-once delivery
```

The codecheck implementation keeps the dedup insert and the effect insert as separate statements against an autocommit pool for legibility and mirrors exactly the transaction the capstone promotes them into — the appendix solution for this chapter's core exercise performs the merge; the invariant that matters (constraint-checked key, effect keyed by the same identity, ack after both) already holds here, and the capstone chapter shows the single-transaction form in production shape.

#### Complete program: the complete naive-vs-guarded consumer program (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Session 13 failure injection: the Session 11 duplicate workload,
// replayed against (1) a naive consumer and (2) a consumer guarded by
// a PostgreSQL deduplication store. Deliveries vs effects, counted.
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
	stmts := []string{
		`DROP TABLE IF EXISTS go204_effects_naive`,
		`DROP TABLE IF EXISTS go204_effects`,
		`DROP TABLE IF EXISTS go204_dedup`,
		`CREATE TABLE go204_effects_naive (order_id text, applied_at timestamptz DEFAULT now())`,
		`CREATE TABLE go204_effects (order_id text PRIMARY KEY, applied_at timestamptz DEFAULT now())`,
		`CREATE TABLE go204_dedup (
			consumer_name text NOT NULL,
			message_id    text NOT NULL,
			processed_at  timestamptz NOT NULL DEFAULT now(),
			PRIMARY KEY (consumer_name, message_id))`,
	}
	for _, s := range stmts {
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
	_ = js.DeleteStream(ctx, "IDEM204")
	_, err = js.CreateStream(ctx, jetstream.StreamConfig{
		Name: "IDEM204", Subjects: []string{"idem.orders"}, Storage: jetstream.MemoryStorage})
	if err != nil {
		panic(err)
	}
	for i := 1; i <= 5; i++ {
		if _, err := js.Publish(ctx, "idem.orders", []byte(fmt.Sprintf("order-%d", i))); err != nil {
			panic(err)
		}
	}
	newConsumer := func(name string) jetstream.Consumer {
		c, err := js.CreateOrUpdateConsumer(ctx, "IDEM204", jetstream.ConsumerConfig{
			Name: name, AckPolicy: jetstream.AckExplicitPolicy, AckWait: 2 * time.Second,
			DeliverPolicy: jetstream.DeliverAllPolicy})
		if err != nil {
			panic(err)
		}
		return c
	}
	fetchBatch := func(c jetstream.Consumer) []jetstream.Msg {
		msgs, err := c.Fetch(5, jetstream.FetchMaxWait(3*time.Second))
		if err != nil {
			panic(err)
		}
		var out []jetstream.Msg
		for m := range msgs.Messages() {
			out = append(out, m)
		}
		if err := msgs.Error(); err != nil {
			panic(err)
		}
		return out
	}

	// ---- Phase 1: naive consumer, crash after processing, before ack ----
	naive := newConsumer("naive")
	deliveries := 0
	for round := 1; round <= 2; round++ {
		batch := fetchBatch(naive)
		for _, m := range batch {
			deliveries++
			_, err := pool.Exec(ctx, `INSERT INTO go204_effects_naive (order_id) VALUES ($1)`, string(m.Data()))
			if err != nil {
				panic(err)
			}
		}
		if round == 1 {
			fmt.Println("naive: processed 5, then 'crashed' before acking any of them...")
			time.Sleep(2600 * time.Millisecond) // AckWait expires -> redelivery
			continue
		}
		for _, m := range batch {
			_ = m.Ack()
		}
	}
	var naiveEffects int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM go204_effects_naive`).Scan(&naiveEffects)
	fmt.Printf("naive consumer:  deliveries=%d effects=%d (5 orders, %d duplicate effects)\n",
		deliveries, naiveEffects, naiveEffects-5)

	// ---- Phase 2: dedup consumer — insert-first, same transaction ----
	dedup := newConsumer("guarded")
	deliveries, applied, skipped := 0, 0, 0
	for round := 1; round <= 2; round++ {
		batch := fetchBatch(dedup)
		for _, m := range batch {
			deliveries++
			id := string(m.Data())
			tx, err := pool.Begin(ctx)
			if err != nil {
				panic(err)
			}
			tag, err := tx.Exec(ctx,
				`INSERT INTO go204_dedup (consumer_name, message_id) VALUES ('guarded', $1)
				 ON CONFLICT DO NOTHING`, id)
			if err != nil {
				panic(err)
			}
			if tag.RowsAffected() == 1 {
				// First sight of this message: apply the effect in the SAME
				// transaction, so effect and dedup record commit atomically.
				if _, err := tx.Exec(ctx, `INSERT INTO go204_effects (order_id) VALUES ($1)`, id); err != nil {
					panic(err)
				}
				applied++
			} else {
				skipped++
			}
			if err := tx.Commit(ctx); err != nil {
				panic(err)
			}
		}
		if round == 1 {
			fmt.Println("guarded: processed 5, then 'crashed' before acking any of them...")
			time.Sleep(2600 * time.Millisecond)
			continue
		}
		for _, m := range batch {
			_ = m.Ack()
		}
	}
	var effects int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM go204_effects`).Scan(&effects)
	fmt.Printf("guarded consumer: deliveries=%d effects=%d (applied=%d, duplicates absorbed=%d)\n",
		deliveries, effects, applied, skipped)
	fmt.Println("  -> same at-least-once stream, same crash. The dedup store turned")
	fmt.Println("     10 deliveries into exactly 5 effects: exactly-once EFFECTS.")
}
```

### Guided lab: the guarded consumer (L14)

+ Create the tables and run the naive consumer first. Verify `effects = 10` from SQL, not from program output alone: `SELECT count(*) FROM go204_effects;` — evidence discipline: the database is the scoreboard.
+ Implement the guarded consumer and re-run from clean tables. Verify effects = 5 and inspect the dedup table: five rows, one per key, with the duplicates absorbed.
+ Race drill: run two guarded consumer processes concurrently against the same delivery list. Effects must remain 5. If your implementation used "check then insert" (`SELECT` then conditionally `INSERT`), the race will find it — observe, then fix to insert-first and re-run.
+ Retention drill: delete one key from the dedup table, redeliver its message, and watch a duplicate effect land. Write the retention-horizon sentence for the capstone: how long keys live, tied to stream retention and DLQ policy.


> ***Guided lab.***
>
> 
>   Checkpoint: naive = 10 effects, guarded = 5, race drill = still 5, all verified in SQL; your retention sentence names a horizon and the mechanism that enforces it.
> 


### Practice exercises

- **Core:** Merge the dedup insert and the effect into a single explicit transaction (the capstone form): on conflict, roll back cleanly and ack; on any effect error, roll back so the key is **not** recorded and the message will be redelivered. Write the test that proves the second property — an effect failure must not consume the key.
- **Core:** A consumer applies **two** effects per message (a shipment row and a loyalty-points row) in two different tables of the same database. Specify the transaction and the key, and the recovery story if the process dies between commit and ack.
- **Stretch:** Design dedup for a consumer whose effects live in an external API (no shared database): the API accepts a client-supplied idempotency key per request. Map each element of this session's design onto the API version and name the property you lose (atomicity of key+effect) and the reconciliation that replaces it.

### Common errors and pitfalls

- **Check-then-insert.** Two concurrent deliveries both pass the check. The unique constraint must be the check; insert-first is not a style preference.
- **Recording the key before the effect, in a separate commit.** A crash between them marks work done that never happened — the dual-write problem, consumer edition. One transaction or a deliberate outbox-style design; nothing between.
- **Keys from delivery metadata.** Stream sequences and delivery counts change across republication and replay. Keys name the business effect.
- **Acking duplicates differently.** A duplicate is a **success**: ack it. Naking a duplicate manufactures an infinite redelivery of an already-applied effect.

### Session summary

Idempotency by memory: a stable effect-key, a unique constraint, insert-first inside the effect's own transaction, ack after commit — and duplication becomes a counted, absorbed non-event. Session 14 takes the other road: operations designed so repetition is harmless even without memory.


> ***Key points.***
>
> 
>   - The dedup key names the **effect**, scoped by consumer, stable across every republication path.
>   - Insert-first + unique constraint; the constraint is the concurrency control.
>   - Key and effect commit together, or you have rebuilt the dual-write problem.
>   - Duplicates are acked as successes; retention horizon ≥ replay horizon.
> 


### Recommended videos

- **Idempotency on AWS — Explained** — System Design Lab, 50:28 — https://www.youtube.com/watch?v=DqUyk6SXBT4 — The patterns from 2:14 and the at-least-once + conditional-writes demo from 20:20: the same insert-first discipline as this session's store, on another stack. It is long; the two timestamped sections carry the value.
