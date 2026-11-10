## Chapter 10 — Go and `database/sql`: connections, execution, and scanning

**Objectives.** Connect a Go program to PostgreSQL through the `database/sql` abstraction; execute statements and scan rows into typed Go values.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Standard library first, deliberately

This programme's approach rule says: learn the standard-library way, understand what it abstracts, then judge libraries against it. For data access the standard library is `database/sql`: a generic, driver-based API for SQL databases. The actual PostgreSQL wire protocol is spoken by a **driver** you register by importing it for its side effect. In this phase of the course the driver is `pgx`'s `stdlib` adapter — used purely as transport, while every API you touch (`sql.Open`, `QueryContext`, `Scan`) belongs to `database/sql`. Chapter 16 switches to `pgx`'s native API and you will be able to say exactly what changed and what did not.

#### `sql.DB` is a pool, not a connection

The single most important mental correction in this chapter: `*sql.DB` is a thread-safe handle to a **pool** of connections, managed for you. You open it once at program start, share it across goroutines, and close it at shutdown. `QueryContext` checks a connection out, runs, and returns it when the rows are closed. Code that opens a fresh `sql.DB` per request pays full connection cost per request and defeats pooling (Chapter 12 tunes the pool; today, just do not defeat it).

#### The three execution shapes

- `ExecContext` — a statement where you care about the result tag (rows affected), not returned rows: inserts without `RETURNING`, updates, deletes.
- `QueryContext` — zero or more rows. You own the returned `*sql.Rows` and **must** close it; an unclosed Rows holds its connection hostage. Iterate with `Next`, `Scan` each row into typed destinations, and check `rows.Err()` after the loop — an error mid-iteration is otherwise silent.
- `QueryRowContext` — exactly one row expected; errors surface at `Scan` time, including `sql.ErrNoRows` when the row does not exist (Chapter 11 builds error policy on this).

Placeholders (`$1`, `$2` in PostgreSQL dialect) bind values separately from SQL text. Never build query text by concatenating user input — Chapter 11 shows the injection that results and the one structural exception (identifiers) with its allow-list fix.

Contexts are not decoration: a `QueryContext` with a timed-out context cancels the query server-side and frees the connection. Thread the request's context through every call, as GO106 taught for handlers.

Nullable columns scan into `sql.NullString`, `sql.NullInt64` and friends (or `*string` style pointers) — Chapter 11 compares the styles; today, notice that scanning a NULL into a plain `string` is an error, by design.

### Worked example: a complete `database/sql` program, executed

Verified with Go 1.27.3 against the seeded schema (the `go.mod` requires `github.com/jackc/pgx/v5` and states `go 1.27`):

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Product struct {
	ID    int64
	SKU   string
	Name  string
	Price string
	Stock int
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("ping: ok")
	var p Product
	err = db.QueryRowContext(ctx, `SELECT id, sku, name, price::text, stock FROM products WHERE sku=$1`, "KB-01").Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("product: %+v\n", p)
	rows, err := db.QueryContext(ctx, `SELECT sku, name FROM products ORDER BY sku`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var sku, name string
		if err := rows.Scan(&sku, &name); err != nil {
			log.Fatal(err)
		}
		fmt.Println("row:", sku, name)
	}
	fmt.Println("rows err:", rows.Err())
	err = db.QueryRowContext(ctx, `SELECT id FROM products WHERE sku=$1`, "NOPE").Scan(&p.ID)
	fmt.Println("not found is ErrNoRows:", err == sql.ErrNoRows)
}
```

Commentary: `sql.Open` does not connect — it validates arguments and builds the pool handle; `PingContext` is the first real contact, which is why startup smoke tests ping explicitly. The price is read as text (`price::text`) to keep this first program free of decimal-library concerns while staying exact; Chapter 11 discusses typed money handling. Note the three habits that are already production-shaped: context with timeout, `defer rows.Close()` immediately after a successful query, and `rows.Err()` checked after iteration.

Real output:

```text
ping: ok
product: {ID:1 SKU:KB-01 Name:Keyboard Price:79.99 Stock:10}
row: CB-01 Cable
row: KB-01 Keyboard
row: MN-01 Monitor
row: MS-01 Mouse
rows err: <nil>
not found is ErrNoRows: true
```

### Guided lab

1. Create the lab module, add the driver dependency, and reproduce the worked example against your seeded database.
2. Extend it into a small data-access program: create, get-by-ID and list for both products and customers, driven by simple command-line arguments.
3. Add a nullable field (a customer's optional phone or a product's optional subtitle) to your scratch schema and scan it with a `sql.Null*` type; print all three states (value, NULL, row missing) distinctly.
4. Deliberately leak a `Rows` (comment out the close) under a tiny pool (Chapter 12 preview: `SetMaxOpenConns(1)`) and observe the next query block until the context times out. Restore the close and explain the mechanism in your notes.


> ***Guided lab.***
>
> Expected checkpoint: your program performs product and customer CRUD against real PostgreSQL, distinguishes "no row" from "row with NULL", and you have seen — once, on purpose — what an unclosed Rows does to a pool.


### Practice exercises

1. **(Core)** Write `GetCustomerByEmail` returning a typed "not found" outcome rather than a bare error string, using `sql.ErrNoRows` as the signal.
2. **(Core)** List products with a maximum-price filter supplied at run time, bound as a parameter. Then write the same filter by string concatenation and explain, precisely, what input breaks it.
3. **(Core)** Scan a query returning `count(*)` and a nullable `max(price)` for an empty table. What does each destination receive, and why?
4. **(Stretch)** Benchmark (informally, with `time`) a per-request `sql.Open` design against a shared pool for 100 sequential queries, and report the difference.

### Deep dive: the driver boundary and what `database/sql` really promises

It is worth being exact about the contract you have been using. `database/sql` defines interfaces (`Driver`, `Conn`, `Stmt`, `Tx`) and a pooling, concurrency-safe front end; the driver translates. Prepared statements, connection attributes and error types all cross that boundary with some loss of fidelity — which is the deep reason Chapter 16 exists. A practical consequence shows up in error handling: through the `stdlib` adapter, a PostgreSQL error still arrives as a `*pgconn.PgError` (Chapter 11's classification works unchanged), but some metadata — and any feature the generic API has no verb for — is simply not reachable. Knowing where the abstraction leaks is what separates choosing `database/sql` from merely defaulting to it.

A second under-taught part of the contract is cancellation plumbing. When a context is cancelled mid-query, `database/sql` signals the driver, the driver asks PostgreSQL to cancel the running statement, and the connection is returned to the pool in a clean state or discarded if its state is uncertain. That machinery is why the contexts in this course's code are load-bearing rather than decorative: a handler timeout (GO106) becomes a database cancellation becomes a freed connection, end to end. Code that substitutes `context.Background()` at the repository boundary severs that chain at exactly the layer where the expensive work happens — the single most consequential "small shortcut" in Go data access, and one your Chapter 19 reviews should grep for.

### Extended lab: reading the pool's mind with `Stats`

The catalogue program (Appendix H.1) runs and exits too quickly to observe its pool. Extend a scratch copy — never the reference listing — as follows. (1) Set maximum open connections to 2 and launch ten concurrent queries through it, each holding its connection briefly with a sleep statement; log `db.Stats()` before, during and after. (2) Identify, in the counters, the queue forming: waits recorded, connections in use pinned at the ceiling, idle at zero. (3) Raise the ceiling to 10 and repeat: the queue should vanish — and the database now holds ten sessions for a program that needed them for milliseconds. (4) Set a short maximum connection lifetime and show connections being recycled across runs. (5) Write the paragraph Chapter 12 will formalise: what each counter is evidence **of**, and why "the pool was slow" is never a diagnosis until the wait counter has been read.

**Checkpoint:** three `Stats` snapshots with your annotations, and a stated ceiling you can justify per instance for the capstone's deployment shape.

### Common errors and pitfalls

- **"sql: database is closed" / hangs under load** — usually `Rows` never closed, or `db.Close()` called per operation. The pool handle is for the process lifetime.
- **Scanning in the wrong column order or with mismatched types** — `Scan` is positional and strict. Select explicit column lists (never `SELECT *` in application code) so the contract is visible.
- *Treating `sql.Open` errors as connection errors.* Open almost never fails; the failure appears at first use. Ping at startup if you want to fail fast.

### Session summary

You can connect Go to PostgreSQL through `database/sql` with a driver as transport, execute all three statement shapes with contexts, scan rows and NULLs into typed values, and name the resource discipline (close rows, check iteration errors, one pool per process) that keeps the pool healthy.


> ***Key points.***
>
> 
> - `sql.DB` is a pool handle: open once, share, close at shutdown.
> - `Exec` for effects, `Query` for rows (close them, check `Err`), `QueryRow` for one row (`ErrNoRows` is data, not disaster).
> - Placeholders bind values; contexts cancel work. Both are defaults, not options.
> 


### Recommended videos

- **Build a Go API with PostgreSQL — HTTP, JSON and Neon for Beginners** — CodeWithLari — approx 1:17 — https://www.youtube.com/watch?v=8AYKcw6CWvo — From 36:02 the tables are created, and from 44:58 Go connects with pgx and gains a health endpoint; compare its shape with this chapter's standard-library version.
