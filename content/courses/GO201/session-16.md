## Chapter 16 — Native `pgx` and `pgxpool`

**Objectives.** Explain what native `pgx` adds beyond `database/sql`; implement selected read and write paths with `pgxpool` and typed PostgreSQL values.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### The approach rule, applied to drivers

`database/sql` standardises: one API across databases, at the cost of the lowest common denominator — PostgreSQL-specific types arrive as generic values, some protocol features are unreachable, and error detail needs unwrapping. Native `pgx` is the same author's PostgreSQL driver used directly: it speaks the protocol without the abstraction layer. What that buys, concretely:

- *`pgxpool.Pool`* — a pool designed for PostgreSQL from the start, with connection configuration parsed from the same DSN style, plus pool statistics and health checks.
- *`pgtype` types* — faithful mappings for PostgreSQL types (`NUMERIC` as `pgtype.Numeric` with exact arithmetic helpers, arrays, ranges, `UUID`, intervals), so money and timestamps keep their meaning instead of degrading into strings and floats.
- **Row-to-struct helpers** — `pgx.CollectRows` and `pgx.RowToStructByName` reduce scanning boilerplate while keeping the SQL explicit.
- **Batches and COPY** — `SendBatch` pipelines several statements in one round trip; `CopyFrom` bulk-loads at protocol speed. Awareness-to-introductory in this course; both matter in GO204's world.
- **Errors in the open** — `*pgconn.PgError` is the natural return, so Chapter 11's SQLSTATE classification needs no unwrapping ceremony.

The cost is portability: native `pgx` code cannot be pointed at another database by changing a driver name. For a PostgreSQL-committed backend — this programme's stance — that trade is usually right for hot paths, while `database/sql` remains the correct teaching foundation and a fine choice for portable or simple layers. The decision rule from the outline stands: keep the SQL text as the source of truth in **both** implementations; the access layer around it is replaceable, the queries are the asset.

### Worked example: `pgxpool`, typed scan, and a first race (full race in Chapter 17)

Verified with Go 1.27.3, `pgx` v5:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dsn = "postgres://postgres:curriculum@localhost:5432/curriculum?search_path=go201_lab&sslmode=disable"

func main() {
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("pgxpool ping: ok, maxConns:", cfg.MaxConns)
	var name, price string
	err = pool.QueryRow(ctx, `SELECT name, price::text FROM products WHERE sku=$1`, "MN-01").Scan(&name, &price)
	fmt.Println("pgx product:", name, price, "err:", err)

	// Optimistic stock reservation: compare-and-swap on stock itself.
	if _, err := pool.Exec(ctx, `UPDATE products SET stock=1 WHERE sku='MS-01'`); err != nil {
		log.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan string, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			tag, err := pool.Exec(ctx, `UPDATE products SET stock=stock-1 WHERE sku='MS-01' AND stock>=1`)
			if err != nil {
				results <- fmt.Sprintf("buyer %d error %v", n, err)
				return
			}
			if tag.RowsAffected() == 1 {
				results <- fmt.Sprintf("buyer %d WON", n)
			} else {
				results <- fmt.Sprintf("buyer %d lost (no stock)", n)
			}
		}(i)
	}
	wg.Wait()
	close(results)
	for r := range results {
		fmt.Println(r)
	}
	var stock int
	_ = pool.QueryRow(ctx, `SELECT stock FROM products WHERE sku='MS-01'`).Scan(&stock)
	fmt.Println("final stock:", stock)
	rows, err := pool.Query(ctx, `SELECT sku FROM products ORDER BY sku`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
	}
	fmt.Println("products listed via pgx rows:", count, "rows err:", rows.Err())
}
```

Real output (buyer order varies run to run — the result does not):

```text
pgxpool ping: ok, maxConns: 10
pgx product: Monitor 249.00 err: <nil>
buyer 7 WON
buyer 0 lost (no stock)
buyer 1 lost (no stock)
buyer 2 lost (no stock)
buyer 4 lost (no stock)
buyer 6 lost (no stock)
buyer 3 lost (no stock)
buyer 5 lost (no stock)
final stock: 0
products listed via pgx rows: 4 rows err: <nil>
```

Trace the atomic guard: `UPDATE ... WHERE stock >= 1` is a single statement, so its check and decrement cannot interleave — exactly one buyer's statement affects a row. This is the optimistic pattern Chapter 17 develops and compares with row locking.

### Guided lab

1. Refactor three Chapter 11 repository paths (product lookup, order history, stock update) to native `pgx` with `pgxpool`, keeping the SQL text byte-identical.
2. Configure the pool through parsed config (max conns, lifetimes) and print its statistics after a burst of concurrent reads.
3. Scan one query into structs with `CollectRows`/`RowToStructByName`; note exactly which boilerplate disappeared and what the struct tags now promise.
4. Write the comparison note: for each refactored path, code size, error handling, and type behaviour versus the `database/sql` version — and one path you would **not** migrate, with the reason.


> ***Guided lab.***
>
> Expected checkpoint: the `pgx` slice runs the same queries with the same results as the `database/sql` version, and your comparison note argues from your own code, not from library marketing.


### Practice exercises

1. **(Core)** For six query scenarios (simple CRUD; a `NUMERIC`-heavy billing read; a bulk import; a portable admin tool; a batch status update; a report) choose `database/sql`, native `pgx`, or "either, team convention decides" — one line each.
2. **(Core)** Explain what `pgtype.Numeric` preserves that a `float64` scan destroys, using a sum of prices as the example.
3. **(Core)** Convert the Chapter 10 program to `pgxpool` and list every API difference you touched, grouped by: pool setup, execution, scanning, errors.
4. **(Stretch)** Use `SendBatch` to insert three order items in one round trip inside a transaction, and state when batching is **not** allowed to change semantics.

### Deep dive: listening, notifications and other protocol citizens

Native access buys a few capabilities with no `database/sql` analogue, worth knowing as awareness for later courses. PostgreSQL's `LISTEN`/`NOTIFY` turns the database into a lightweight event channel: a transaction can `NOTIFY` a channel on commit, and `pgx` can hold a connection listening for those events — the raw material of "invalidate the cache when this table changes" designs and of GO204's first messaging intuitions, with honest limits (no durability, no replay: a listener that was disconnected simply missed the news). Prepared statement control is finer-grained natively, which matters for workloads that must pin plan behaviour (Chapter 15's parameter sensitivity). And server-side error detail — the `PgError`'s fields for constraint, table, column, hint and position — arrives unfiltered, which is what makes Chapter 11's classification precise instead of approximate.

None of these argue for rewriting working `database/sql` code today. They argue for keeping the database-facing seams of the codebase **thin and explicit**, so that a package which later needs notifications or batch loading can adopt native `pgx` locally — one query, one home, Chapter 19's rule — without a programme-wide migration. Architecture, in this course's deliberately modest sense, is mostly the art of keeping future choices cheap.

### Extended lab: the race at honest scale

The worked example races eight goroutines for the final units. Extend it in a scratch copy. (1) Raise the field to 64 goroutines against stock 10 and verify the invariant form changes shape: exactly ten winners, fifty-four clean `ErrNoRows`-style losers, final stock exactly zero — never negative, never eleven winners. (2) Add a retrying loser variant: on losing the guarded update, re-read and retry once while stock remains; count total attempts and state what the retries bought and cost. (3) Introduce a deliberate fault — one goroutine whose context is cancelled mid-race — and show the pool returns to its baseline connection count afterwards (leaked connections are the quiet killer this check exists to catch). (4) Record timings, then write the Chapter 17 preview in your own words: this strategy serialises on attempts, not on a queue; what workload shape would make you choose the lock-and-hold strategy instead?

**Checkpoint:** invariants hold at 64 racers, the pool is provably clean after a cancellation, and the lab note distinguishes "the invariant held" from "the system is fast" — only the first was measured.

### Common errors and pitfalls

- **Mixing layers casually.** A repository half in `database/sql`, half in native `pgx`, with two pools to the same database, doubles connection pressure and confusion. Migrate deliberately, per package, and consolidate pools.
- *Scanning `NUMERIC` into floats "for now".* Now becomes forever, and the rounding arrives in a finance report.
- *Forgetting `pgx.Rows` discipline is the same discipline.* Close rows, check `Err` — the API changed, the contract did not.

### Session summary

You can state precisely what native `pgx` adds (pool design, faithful types, batching, direct errors), refactor real paths to `pgxpool` without changing the SQL, and defend where `database/sql` remains the right layer. The access-layer question is now a judgement you own, not a default you inherited.


> ***Key points.***
>
> 
> - The SQL is the asset; the access layer around it is a replaceable choice.
> - `pgx` buys type fidelity and protocol features; it costs portability.
> - One pool per process per database, whichever library owns it.
> 


### Recommended videos

- **Build a Go API with PostgreSQL — HTTP, JSON and Neon for Beginners** — CodeWithLari — approx 1:17 — https://www.youtube.com/watch?v=8AYKcw6CWvo — The pgx connection segment (44:58) is the same journey as this chapter, in an API setting; note how little of the SQL changes.
