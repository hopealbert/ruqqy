## Chapter 17 — Repository and service patterns, without ceremony

**Objectives.** Shape repositories per aggregate with domain-named methods; place transaction boundaries deliberately and consistently; reject the generic CRUD repository.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: a repository is a collection of one aggregate, not a table with ambitions

The word "repository" arrives in Go carrying Java luggage. Unpacked honestly, a repository in this course is simply the persistence port of Chapter 9 seen from the storage side: a **collection-shaped interface for one aggregate**, whose methods speak the domain's language — `Save(order)`, `ByID(id)`, `ByCustomer(customer)` — and behind which SQL lives. Everything else the word is made to mean elsewhere is negotiable, and one popular meaning is rejected outright: the generic CRUD repository — `Repository[T]` with generated `Create/Get/Update/Delete` — duplicates what `sqlc` already generates from your SQL for free, knows nothing about aggregates (it will happily persist a half-built order), and exists mostly so a codebase can say it has repositories. Misconception 6, rejected with its alternative: per-aggregate ports with domain-named methods — or, where even that adds nothing over direct `sqlc` calls, an honest absence of a repository layer. What the per-aggregate shape genuinely adds over raw query code is two things: domain **translation** (rows become aggregates, Chapter 10) and one **discoverable home** for an aggregate's persistence, where a reader finds every way orders are stored by looking in one package.

The session's second decision is the one with real consequences: **where do transactions live?** Transactions belong to the use case — only the use case knows which writes form one atomic act ("reserve stock for every line and save the order, or none of it"). A repository method that begins and commits its own transaction makes multi-write atomicity impossible from above; a handler that owns the transaction (the before-service's arrangement) welds storage mechanics to transport. Three Go-workable patterns recur:

+ *Transaction carried in `context`.* A unit-of-work wrapper opens the transaction, parks it in the context, and adapter calls pick it up. The application names no database type; the mechanism is invisible unless you look. Risk: the participation is implicit — a call made with the wrong context silently runs outside the transaction.
+ **An explicit unit-of-work port.** The same mechanism, but declared as a port the use case depends on (`WithinTx(ctx, fn)`), which is pattern 1 with its contract stated in the type system and fakeable in tests. This is the course's choice.
+ **Repository methods accepting a querier handle.** Explicit at every call site, and the handle type (`pgx.Tx` or an interface over pool-and-tx) leaks storage mechanics into the application layer's signatures. Honest, and heavier; chosen by teams who distrust context-carried state.

Whichever pattern a codebase picks, it picks **one**, applies it uniformly, and records the reasoning — Chapter 22 turns this session's choice into ADR-003. Uniformity is worth more than the marginal superiority of any candidate: a reader must be able to predict, for any use case, where its transaction begins.

The service layer's role settles in passing: orchestration. A use case coordinates ports and the domain — opens the transaction, sequences the checks, commits. Thin when the domain is rich, and a smell when it re-implements the domain's rules in procedural form (Chapter 5's anaemic trap, viewed from the other side).

### Worked example: the unit-of-work pattern, with its rollback proof

The port (declared in `app`, from Chapter 9): `WithinTx(ctx, fn) error` — run `fn` inside one transaction; commit on success, roll back on any error. The PostgreSQL implementation:

```go
// UnitOfWork implements app.UnitOfWork over the pool: it opens a
// transaction, parks it in the context, and commits or rolls back
// with fn's result. Application code names no pgx type; adapters
// pick the transaction up in Store.db.
type UnitOfWork struct {
	pool *pgxpool.Pool
}

func NewUnitOfWork(pool *pgxpool.Pool) *UnitOfWork { return &UnitOfWork{pool: pool} }

var _ app.UnitOfWork = (*UnitOfWork)(nil)

func (u *UnitOfWork) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) // no-op after a successful commit
	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
```

The adapter side of the trick is one small method: the store keeps a `querier` interface (the three methods both a pool and a transaction offer), and `db(ctx)` returns the transaction parked in the context when present, the pool otherwise:

```go
// db returns the transaction from the context if the unit of work
// opened one, and the pool otherwise.
func (s *Store) db(ctx context.Context) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return s.pool
}
```

That is the entire mechanism — about forty lines, no framework, and the known implicitness risk mitigated by the lab's discipline: ports receive the context the use case hands them, never a stored or background one. The in-memory fake's `UnitOfWork` is a pass-through (`return fn(ctx)`) — honestly labelled in its source: there is no transaction in memory, and the atomicity contract is proven where it can be, against real PostgreSQL:

```go
// Chapter 17's rollback proof: inside one unit of work, decrement a
// product's stock and save an order, then fail. Afterwards the
// database must show neither change.
func TestUnitOfWorkRollsBackEverything(t *testing.T) {
	clean(t)
	ctx := context.Background()
	seedProduct(t, "MUG-001", 1250, 10)
	uow := postgres.NewUnitOfWork(pool)
	boom := errors.New("second write failed")

	err := uow.WithinTx(ctx, func(txCtx context.Context) error {
		sku, _ := order.NewSKU("MUG-001")
		p, err := pgProds.BySKU(txCtx, sku)
		if err != nil {
			return err
		}
		qty, _ := order.NewQuantity(4)
		if err := p.Reserve(qty); err != nil {
			return err
		}
		if err := pgProds.Save(txCtx, p); err != nil { // write 1: stock 10 -> 6
			return err
		}
		o := order.NewOrder("ord-rollback", "alice@example.com")
		price, _ := order.NewMoney(1250, "GBP")
		_ = o.AddLine(order.NewLine(sku, qty, price))
		_ = o.Place()
		if err := pgOrders.Save(txCtx, o); err != nil { // write 2: the order
			return err
		}
		return boom // the second write "fails"
	})
	if !errors.Is(err, boom) {
		t.Fatalf("WithinTx error = %v, want the injected failure", err)
	}
	// ... assertions: stock is still 10; the order is ErrNotFound ...
}
```

(The comment `// write 1` / `// write 2` annotations are added here for the reader; the test as run asserts, after the failure: available stock is still 10, and loading `ord-rollback` returns the domain's `ErrNotFound`.) Real run, alongside the end-to-end use-case test over the same adapters:

```text
=== RUN   TestUnitOfWorkRollsBackEverything
--- PASS: TestUnitOfWorkRollsBackEverything (0.12s)
=== RUN   TestPlaceOrderEndToEnd
--- PASS: TestPlaceOrderEndToEnd (0.20s)
PASS
ok  	orders/internal/adapters/postgres	0.813s
```

Note how the use case itself was written to deserve this test: inside the transaction, **all** availability checks run before **any** mutation (Chapter 15's listing), so the common failure — insufficient stock on line three — exits before the first write even needs rolling back. The transaction is the guarantee; the ordering is the courtesy that makes the guarantee rarely load-bearing.

### Guided lab: convert your transaction pattern

+ Find every transaction in your capstone's order placement and note who owns each today (handler, service, repository). If the owners differ, that inconsistency is the finding.
+ Convert order placement to the unit-of-work port pattern (or to one of the other two patterns — with the reasoning written down for Chapter 22's ADR-003). Apply it uniformly to every multi-write use case in the orders area.
+ Write the rollback test: a use-case execution whose final write is forced to fail, asserting no partial order and no stock movement survive. Use the real database via Compose; a fake cannot prove atomicity.
+ Check the validate-before-mutate ordering inside your transaction and reorder if writes precede the last check.


> ***Guided lab.***
>
> 
> One pattern, uniformly applied; the rollback test passes against real PostgreSQL; and the decision — pattern chosen, alternatives rejected, why — is drafted in ADR form for Chapter 22.
> 


### Practice exercises

+ **(core)** A reporting query needs data from orders and products joined together. A junior proposes a `ReportingRepository` spanning both aggregates. Evaluate against this chapter's rules: is a read-side cross-aggregate query a repository concern at all? (Chapter 18 answers fully; argue your position now.)
+ **(core)** Your codebase has one use case that legitimately needs **two** independent transactions (reserve stock now; charge payment in a separate act). Explain why the unit-of-work pattern does not forbid this, and where the boundary between the two transactions should be visible in the code.
+ **(stretch)** Implement the third pattern (explicit querier handle) for one use case alongside the unit-of-work version, in a branch. Compare: signature noise, test shape, and the failure mode each invites. Bring numbers (lines changed per call site) to the comparison.

### Common errors and pitfalls

- **Transactions inside repository methods.** Each `Save` committing on its own makes the use case's multi-write atomicity unimplementable from above, forever, without another refactor.
- **The generic repository.** `Repository[T]` generated CRUD persists invalid aggregates cheerfully and duplicates `sqlc`. Per-aggregate, domain-named, or honestly absent.
- **Context smuggling beyond the pattern.** The transaction rides the context because the **port design** sanctions exactly that one value. The day contexts start carrying loggers, configs and callers' identities "because they're already there", the signatures stop telling the truth.
- **Two patterns in one codebase.** Pattern A in orders, pattern B in catalogue, a handler-owned transaction in a third area: every reader must re-derive atomicity per use case. Uniformity beats optimality.

### Session summary


> ***Key points.***
>
> 
> - A repository is a per-aggregate persistence port with domain-named methods — translation plus one discoverable home for an aggregate's storage. Generic CRUD repositories are rejected as `sqlc` duplication with no domain knowledge.
> - Transactions belong to the use case. The course's pattern: an explicit unit-of-work port, transaction carried in context, adapters joining via the `db(ctx)` pick-up — one pattern, uniformly applied, ADR-recorded.
> - Atomicity is proven, not asserted: a rollback test against the real database shows neither write survives a forced failure.
> - Validate everything before mutating anything inside the transaction; services orchestrate, domains decide.
> 


### Recommended videos

- **#78 Aggregate Root and Repository in DDD. ERP Refactoring in Practice** — Refactoring in Practice, ≈15 min. [youtube.com/watch?v=Ni23zVDT4Rc](https://www.youtube.com/watch?v=Ni23zVDT4Rc) — Watch 5:48 (repository by aggregate) and 6:48 ("repository is not a table DAO") for this chapter's central distinction argued inside a live codebase.
