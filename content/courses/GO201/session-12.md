## Chapter 12 — Pooling and transactions with `database/sql`

**Objectives.** Configure a `database/sql` pool deliberately; implement a transactional Go use case with correct commit, rollback, and context behaviour.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### The four pool knobs, and what each one costs

- `SetMaxOpenConns(n)` — the ceiling on simultaneous connections. Every open connection is a backend process on the server with its own memory; PostgreSQL's own default ceiling is famously modest. Your application's ceiling across **all its instances** must fit inside the server's capacity with room for admin and migrations. More is not better: beyond the server's real parallelism, extra connections queue inside the database instead of in your pool, where at least you can see them.
- `SetMaxIdleConns(n)` — connections kept warm for reuse. Too low and you pay connect cost under bursty load; too high and idle backends accumulate.
- `SetConnMaxLifetime(d)` — retire connections older than `d`, so load balancers, failovers and credential rotations actually take effect.
- `SetConnMaxIdleTime(d)` — retire connections idle longer than `d`.

Pool exhaustion has a signature: queries that are individually fast start timing out **waiting** — visible in `db.Stats()` (`WaitCount`, `WaitDuration`). Chapter 12's lab makes you produce it deliberately at a tiny ceiling, because recognising "fast queries, slow application, waits in pool stats" in production starts here. And the context rule sharpens: a caller whose context has no deadline can wait for a connection forever; deadlines bound pool waits as well as query execution.

#### Transactions in Go

`db.BeginTx(ctx, opts)` reserves **one** connection and returns `*sql.Tx`. Every statement of the unit of work must run on that `Tx` object — a helper that quietly uses the pool `db` instead escapes the transaction entirely (a misconception this course calls out by name, because it compiles, looks right, and corrupts). `Commit` ends the unit; `Rollback` abandons it; the idiom `defer tx.Rollback()` immediately after a successful begin makes every error path safe, because rollback after commit is a harmless `sql.ErrTxDone`. The transaction inherits its begin-context: if that context dies, the transaction is rolled back — one more reason the boundary belongs to one operation with its own deadline.

Isolation is chosen per transaction through `sql.TxOptions{Isolation: sql.LevelRepeatableRead}` (or serializable) when Chapter 9's analysis demands more than the default `READ COMMITTED`. Retrying an aborted transaction means re-running the whole function — which is why this chapter's worked example packages placement as a single function whose only job is one attempt.

### Worked example: transactional order placement, executed

The complete, verified program (the `PlaceOrder` function is also exercised by the integration test in Chapter 19):

```go
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var ErrInsufficientStock = errors.New("insufficient stock")

// PlaceOrder inserts an order and decrements stock in one transaction.
func PlaceOrder(ctx context.Context, db *sql.DB, customerID, productID int64, qty int) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // no-op after Commit

	var price string
	var stock int
	err = tx.QueryRowContext(ctx, `SELECT price::text, stock FROM products WHERE id=$1 FOR UPDATE`, productID).Scan(&price, &stock)
	if err != nil {
		return 0, fmt.Errorf("load product: %w", err)
	}
	if stock < qty {
		return 0, ErrInsufficientStock
	}
	var orderID int64
	err = tx.QueryRowContext(ctx, `INSERT INTO orders(customer_id,status,total) VALUES ($1,'pending', $2::numeric * $3) RETURNING id`, customerID, price, qty).Scan(&orderID)
	if err != nil {
		return 0, fmt.Errorf("insert order: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO order_items(order_id,product_id,quantity,unit_price) VALUES ($1,$2,$3,$4::numeric)`, orderID, productID, qty, price); err != nil {
		return 0, fmt.Errorf("insert item: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE products SET stock=stock-$1 WHERE id=$2`, qty, productID); err != nil {
		return 0, fmt.Errorf("decrement stock: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return orderID, nil
}

func main() {
	dsn := os.Getenv("GO201_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx := context.Background()
	// Mouse (id 2) has stock 1: first order succeeds, second must fail cleanly.
	id, err := PlaceOrder(ctx, db, 2, 2, 1)
	fmt.Println("first order id:", id, "err:", err)
	_, err = PlaceOrder(ctx, db, 2, 2, 1)
	fmt.Println("second order insufficient:", errors.Is(err, ErrInsufficientStock), "err:", err)
	var stock int
	_ = db.QueryRowContext(ctx, `SELECT stock FROM products WHERE id=2`).Scan(&stock)
	fmt.Println("mouse stock after:", stock)
	// Restore for repeatability of the lab.
	_, _ = db.ExecContext(ctx, `UPDATE products SET stock=1 WHERE id=2`)
	_, _ = db.ExecContext(ctx, `DELETE FROM orders WHERE id=$1`, id)
}
```

Design points to trace: the product row is locked with `SELECT ... FOR UPDATE` **inside** the transaction, so the stock check and the decrement cannot be interleaved by a twin purchase (Chapter 9 in code); the price is read from the database inside the same transaction, never trusted from the caller; the total is computed by the database from that price; every failure path returns through the deferred rollback; the sentinel error is raised **before** any write when the business answer is simply "no stock".

Real output:

```text
first order id: 6 err: <nil>
second order insufficient: true err: insufficient stock
mouse stock after: 0
```

First order committed (stock 1 to 0), second refused cleanly with the classified error, and the final stock proves no partial or negative state exists.

### Guided lab

1. Reproduce the worked example; then remove the `FOR UPDATE` and race two concurrent placements for the final unit (goroutines are GO105 knowledge — use them) and record what breaks or merely survives, and why `READ COMMITTED`'s update locking saved or did not save you.
2. Pool observation: set `MaxOpenConns` to 2, fire 10 concurrent reads with small sleeps in the query (`pg_sleep` via a query), and print `db.Stats()` before and after. Raise the ceiling and repeat. Record wait counts.
3. Add a per-call context timeout to placement and demonstrate a timeout mid-transaction rolling everything back.
4. Write Week 2's integration evidence: tests or a scripted run proving success, insufficient-stock rollback, and invalid-product rollback leave orders, items and stock unchanged.


> ***Guided lab.***
>
> Expected checkpoint: placement passes success and both failure cases against real PostgreSQL; your pool notes state each knob's value and the reason; and you can point at the exact line that keeps every statement inside the transaction.


### Practice exercises

1. **(Core)** Predict pool behaviour: `MaxOpenConns` 5, `MaxIdleConns` 0, 20 concurrent 200 ms queries, no context deadlines. What do callers experience, and which stat proves it?
2. **(Core)** A helper function takes `*sql.DB` and is called from inside a transaction function that holds a `*sql.Tx`. Describe the failure mode precisely and refactor the signature so the mistake cannot compile.
3. **(Core)** Extend `PlaceOrder` to multiple items with one transaction; define where the stock check for each item happens and in what lock order (Chapter 9's rule).
4. **(Stretch)** Wrap placement in a bounded retry that only retries SQLSTATE 40001/40P01 raised at commit time, with attempt logging; explain why `ErrInsufficientStock` must never enter the retry loop.

### Deep dive: pool sizing as an operational story

The arithmetic of Chapter 12 becomes concrete with the capstone's shape. PostgreSQL's default connection ceiling is famously around one hundred. From that budget subtract: a handful for administration and emergencies, several for the migration job (which must never queue behind application traffic to fix the schema the application is failing on), and headroom for the pooler or additional services GO205 will introduce. What remains, divided by the number of application instances, is the honest `MaxOpenConns` — a small, defensible number, typically in the low tens per instance for workloads like this one. Two failure stories bound the choice from both sides. Too high across many instances, the database spends its memory and scheduling on connection overhead and every query slows together — a cliff, not a slope. Too low, the application queues internally during bursts while the database idles, and the queue is invisible to database monitoring — visible only in `db.Stats()` waits, which is why this course teaches reading them before it teaches tuning anything else.

Lifetime settings have their own operational story: they exist so that the fleet can change underneath the pool — a database failover, a DNS move, a credential rotation — without a deploy. A pool that never recycles connections pins the old world; a pool that recycles too aggressively pays handshake costs (meaningful with TLS) on the hot path. Thirty minutes of maximum lifetime with a few minutes of idle retirement is the kind of unremarkable, defensible default this course favours — stated in the design note, revisited when measurements say otherwise.

### Extended lab: fail the placement at every statement

The integration test proves rollback for the insufficient-stock path. Generalise it: for each statement of the placement function, in turn, engineer its failure — a quantity that trips the guarded update, a product ID that violates the items foreign key mid-transaction, a second item whose stock is short after the first item succeeded — and assert the invariant set after each: no order row, no item rows, both products' stock untouched. Then the positive control: a two-item order that succeeds, asserting order, items, decrements and total together. Finally, run the whole suite twice in a row and from a freshly migrated empty database, because a suite that only passes on a warm database is testing the database's history, not the code.

**Checkpoint:** a failure-injection table in the lab note — statement, injected fault, assertions, result — with every row green. This table, almost unchanged, becomes evidence in the Chapter 23 milestone review and the course project's invariant argument.

### Common errors and pitfalls

- **Using the pool inside a transaction.** The chapter's named trap: helpers must receive the `Tx` (or an interface both satisfy), never reach for the global `db`.
- **Forgetting the deferred rollback** and leaking the connection when an early return skips both commit and rollback. The deferred call is the safety net; its `ErrTxDone` after a successful commit is expected and ignored deliberately.
- **Setting pool limits by folklore.** The ceiling is arithmetic (server capacity divided by instances, minus headroom), not a number copied from a blog post.

### Session summary

You can configure a `database/sql` pool with reasons, read its wait statistics, and implement a multi-statement transactional use case in Go with correct lock use, commit/rollback discipline and context behaviour. Week 2's milestone — the transactional `database/sql` prototype — is this chapter, evidenced.


> ***Key points.***
>
> 
> - Pool ceilings are server arithmetic; waits appear in `db.Stats()`, not in query times.
> - One transaction, one connection, one `Tx` object — helpers included.
> - `defer tx.Rollback()` after begin; retry whole transactions, never statements.
> 


### Recommended videos

- **Build a Go API with PostgreSQL — HTTP, JSON and Neon for Beginners** — CodeWithLari — approx 1:17 — https://www.youtube.com/watch?v=8AYKcw6CWvo — Revisit the connection and health-check segments (44:58 onwards) and compare its pool defaults with the deliberate settings you chose here.
