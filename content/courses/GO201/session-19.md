## Chapter 19 — Integrating access layers and testing the data layer

**Objectives.** Combine `database/sql` knowledge, native `pgx`, and `sqlc` into a coherent data layer; test behaviour against real PostgreSQL rather than relying only on mocks.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### One data layer, chosen per query

Three chapters gave you three access methods. Integration is a judgement exercise: stable CRUD and well-shaped reads go to `sqlc` (compile-checked, boring — boring is praise); paths needing PostgreSQL-specific behaviour (guarded stock updates, batch operations, typed numerics) go to native `pgx`; `database/sql` remains where portability or existing code argues for it, and everywhere as the conceptual foundation. What must not survive integration is duplication: the same query implemented twice in two layers will diverge, and the divergence will be discovered by a customer. One query, one home, chosen by the Chapter 18 rule (generate the stable, handwrite the dynamic, reach for native features when the database offers something the abstraction hides).

Repository boundaries here stay deliberately modest — a package that owns the SQL for one aggregate area, exposing typed functions and the Chapter 11 error taxonomy. Full architectural layering (ports, adapters, dependency rules) is GO203's subject, restructuring this very codebase; your job now is a data layer clean enough to be worth restructuring.

#### Testing against the real database

GO104 taught test design; this chapter applies it where mocking lies most fluently. A mock of a database returns what you told it the database returns — it cannot catch a constraint you misremembered, a join that multiplies, a transaction that does not roll back, or an isolation behaviour you imagined. Data-layer tests therefore run against **real PostgreSQL**, on a database built by the **real migrations** (Chapter 13), with these disciplines:

- **Isolation between tests:** each test (or suite) starts from a known state — a dedicated test database migrated from empty, transactions rolled back per test where the code under test does not itself manage transactions, or truncate-and-reseed between tests. State leaking between tests manufactures both false passes and false failures.
- **Fixtures over factories over improvisation:** the seeded edge cases from Chapter 1 (no email, zero stock, inactive product) exist precisely so tests share the same sharp corners.
- **Assert invariants, not just returns:** after a failed order, the test checks that orders, items and stock are **all** unchanged — the property Chapter 8 defined and Chapter 12 implemented.
- **Repeatability:** the suite passes from a clean environment, in any order, twice in a row. A suite that needs a warmed database is a demo, not a test suite.

### Worked example: an integration test that earns its name

This test belongs to Chapter 12's verified module and was executed for this pack with `go test`. It places an order against a product with zero stock and then proves the invariant — the order count — survived untouched:

```go
func TestPlaceOrderInsufficientStockRollsBack(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	var before int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM orders`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	// Product 4 (Cable) has stock 0.
	_, err := PlaceOrder(ctx, db, 1, 4, 1)
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("want ErrInsufficientStock, got %v", err)
	}
	var after int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM orders`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("orders changed on failed placement: before=%d after=%d", before, after)
	}
}
```

(`testDB` opens the pool from the environment DSN, pings, and skips with a clear message if no database is available in a **developer** environment — in CI the database is a required service and a skip is a failure you configure, not a pass.)

Real output:

```text
=== RUN   TestPlaceOrderInsufficientStockRollsBack
--- PASS: TestPlaceOrderInsufficientStockRollsBack (0.11s)
PASS
ok      codecheck/ch12ex1   0.157s
```

### Guided lab

1. Assemble the capstone data package from your best earlier implementations, applying the one-query-one-home rule; record each placement decision in the design note.
2. Build the test harness: a script that creates a disposable database, runs migrations from empty, seeds fixtures, and runs the suite — from a clean checkout, unattended.
3. Add integration tests for: CRUD round trips, each critical constraint (duplicate SKU, negative price, orphan order), order rollback, stock reservation races (Chapter 17's invariant assertions), and one query-behaviour test (the Chapter 15 join at its correct grain).
4. Break something on purpose (remove a constraint in a scratch migration; drop the `FOR UPDATE`) and confirm a named test catches each break. A test that has never failed is a hypothesis.


> ***Guided lab.***
>
> Expected checkpoint: the full suite runs green from an empty database via one command, survives being run twice, and has demonstrably caught two deliberately introduced defects.


### Practice exercises

1. **(Core)** Write the test matrix for order placement: five cases (success, insufficient stock, unknown product, unknown customer, concurrent final unit) with the exact invariant assertions for each.
2. **(Core)** A suite passes only when run in file order. Name the two most likely state leaks and the isolation strategy that fixes each.
3. **(Core)** Argue both sides of one mock: the payment-provider client (not the database) in an order test. Where does the real-thing rule apply, and where does it stop?
4. **(Stretch)** Add a test that counts statements for the order-history operation and fails if it exceeds one — the N+1 tripwire from Chapter 15, automated.

### Deep dive: the shape of a trustworthy suite

A trustworthy data-layer suite has a recognisable anatomy, and its absence is recognisable too. The harness owns the environment: it creates or resets the database, applies migrations from empty, loads fixtures, and tears down — a test file never assumes a predecessor prepared anything. Tests are **named by invariant**, not by function: "failed placement leaves stock untouched" outlives refactors of the function it exercises, where "TestPlaceOrder3" rots immediately. Assertions read the database directly for state claims (counts, stock, totals) rather than trusting the code under test to report itself — the suite is a second, independent implementation of the expected outcomes, kept deliberately dumb.

Runtime discipline matters more than it sounds: a suite that takes twenty minutes will be skipped, and a skipped suite is a rumour. The techniques that keep this suite fast are mundane — a small, sharp fixture set rather than a production-sized one; volume tests (Chapter 14's generated data) living in a separate, clearly-labelled performance check rather than the correctness suite; and parallelism only where test isolation was designed for it. The milestone's requirement — green from empty, twice, by one command — is calibrated so that meeting it forces every one of these properties into existence.

### Extended lab: mutate the code, watch the suite notice

A suite you have not seen fail is a hypothesis. Practice mutation testing by hand on the placement function — in a scratch copy, introduce each defect, run the suite, and record whether it catches the mutation and which test does the catching. (1) Remove the stock guard from the update. (2) Commit after the order insert instead of at the end. (3) Compute the total from client-supplied prices rather than the locked rows. (4) Drop the ascending-ID lock order (test with the concurrent case). (5) Swallow the transaction's error and return success. A suite worthy of the milestone catches at least the first three deterministically and the fifth by assertion on the returned error; the fourth may need repeated runs — record how many, because "flaky about the thing that matters most" is itself a finding that sends you back to strengthen the concurrent test's assertions.

**Checkpoint:** a mutation table — defect, caught by, runs needed — with every surviving mutation treated as a test to write, not a defect to forgive. The table is prime capstone-defence material.

### Common errors and pitfalls

- **Testing the mock's imagination.** If no test ever ran a real constraint, the suite's green is decorative.
- **Shared mutable fixtures.** Tests that mutate the seed data other tests read will eventually fail in an order nobody can reproduce. Fixtures are read-only; mutations belong to the test's own rows.
- **Skipping when the database is absent in CI.** A skip is silent green. Make the environment provide the database; make absence loud.

### Session summary

You can integrate three access layers into one coherent, non-duplicated data package, and prove its behaviour with a repeatable integration suite that runs real migrations against real PostgreSQL and asserts invariants — including failure invariants — rather than return values alone.


> ***Key points.***
>
> 
> - One query, one home: duplication across layers is divergence waiting for a witness.
> - Data-layer truth lives in the real database: real migrations, real constraints, real rollback.
> - A test that has never failed is a hypothesis — break things on purpose to promote it.
> 


### Recommended videos

- **Complete REST API in Go — Build an Event App (Gin, JWT, SQL, Swagger)** — Level Up Go — approx 2:04 — https://www.youtube.com/watch?v=ERZadn9artM — The database-query segment (45:45) and the curl testing segments show an integrated data layer being exercised end to end; compare its test discipline with this chapter's.
