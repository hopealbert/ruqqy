## Chapter 18 — Application services and read paths

**Objectives.** Structure use cases as application services; separate write and read paths where the evidence justifies it; state precisely when that separation is overkill.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on. **Weekly checkpoint quiz 3** closes the session.

### Theory: writes protect invariants; reads serve screens

By now the write path has a settled shape: a use case (`PlaceOrder`) orchestrates ports, the domain aggregates enforce the rules, transactions wrap the act. Application services are that shape, generalised: *one struct per use case, an `Execute` method, constructor-injected ports.* It is also the natural home of the concerns that belong to no aggregate: transaction boundaries (Chapter 17) and authorisation checks handed over from GO202's middleware — the use case is where "may this customer see this order?" is answered, because it is the first layer that knows both the caller's identity and the resource's owner.

Read paths are different work, and pretending otherwise has a measurable price. A list screen wants flattened, joined, paginated rows — order ID, status, total, line count — for fifty orders at once. Forcing that read through the aggregate means: load each order (one query), load its lines (another), reconstruct fifty aggregates through validating constructors, sum their totals in Go, throw the objects away, and keep only the sums. Every invariant is re-checked on data that was valid when written; nothing is being decided, so nothing is being protected. The reconstruction is ceremony purchased with queries.

The pragmatic split — CQRS-**lite**, with the emphasis on lite — is:

- **Writes** go through the domain: aggregates, invariants, transactions. Always.
- **Reads may** query SQL directly into DTOs shaped for the screen: one query, joins and aggregation in the database, no aggregate reconstruction.
- It is **not** full CQRS: no separate read database, no event-sourced projection, no eventual consistency to explain to anyone. Same database, same transaction visibility, one extra query shape. GO204 will meet the real thing's costs; this is a local optimisation.

And it has a **maintenance price**, which must be stated whenever the split is proposed: the same fact (an order's total) now exists in two shapes — the aggregate's computation and the read query's `SUM` — and they must agree forever, kept consistent by tests, not by hope. The split is justified by **measurement** (a benchmark showing the read path is meaningfully cheaper) or by **obvious shape mismatch** (a screen whose data no aggregate resembles) — never by fashion, and never pre-emptively for reads nobody has profiled. The lab measures both paths on the real service and records the numbers, whatever they say; a negligible difference is a finding, and it feeds Chapter 23's audit, where "keep the simpler thing" is a legitimate conclusion.

### Worked example: the orders read path, split and measured

The read model and its port (in `app`):

```go
// OrderSummary is a read-model DTO: flattened, joined and shaped for
// list screens. It is deliberately NOT the aggregate — Chapter 18
// explains when reads may bypass the domain and what that costs.
type OrderSummary struct {
	ID         string
	Customer   string
	Status     string
	TotalMinor int64
	Currency   string
	LineCount  int
	PlacedAt   time.Time
}

// OrderReader is the read-path port: one query, DTOs out.
type OrderReader interface {
	SummariesByCustomer(ctx context.Context, customer string) ([]OrderSummary, error)
}

// ListOrders serves the order-list screen from the read path.
type ListOrders struct {
	reader OrderReader
}
```

The PostgreSQL implementation — one query doing in the database what the aggregate path does in fifty round trips:

```go
// SummariesByCustomer is the read path of Chapter 18: one query,
// DTOs out, no aggregate reconstruction.
func (a Orders) SummariesByCustomer(ctx context.Context, customer string) ([]app.OrderSummary, error) {
	rows, err := a.S.db(ctx).Query(ctx,
		`SELECT o.id, o.customer, o.status, o.created_at,
		        COALESCE(sum(l.qty * l.unit_price_minor), 0) AS total_minor,
		        COALESCE(max(l.currency), 'GBP') AS currency,
		        count(l.sku) AS line_count
		 FROM go203_a_orders o
		 LEFT JOIN go203_a_order_lines l ON l.order_id = o.id
		 WHERE o.customer = $1
		 GROUP BY o.id, o.customer, o.status, o.created_at
		 ORDER BY o.created_at, o.id`, customer)
	// ... scan rows into []app.OrderSummary ...
}
```

Note the second computation of "total" now in the codebase: `sum(l.qty * l.unit_price_minor)` in SQL, mirroring `Order.Total()` in Go. That duplication is the maintenance price, made explicit — and it is why the end-to-end test (Chapter 17) asserts the two agree on the same placed order: the read path reported `TotalMinor 3375` for the order the write path totalled at 3375.

The measurement. Benchmarks seed 50 orders for one customer, then read them both ways — via aggregate reconstruction (`ByCustomer`, which loads each order and its lines) and via the summary query. The benchmark code itself is part of the deliverable, so it is printed here in full — note `b.ResetTimer()` after seeding, and the length assertions that stop the benchmark from timing an empty result:

```go
func seedManyOrders(b *testing.B) {
	b.Helper()
	ctx := context.Background()
	_, err := pool.Exec(ctx, `TRUNCATE go203_a_order_lines, go203_a_orders, go203_a_products`)
	if err != nil {
		b.Fatal(err)
	}
	price, _ := order.NewMoney(1250, "GBP")
	sku, _ := order.NewSKU("MUG-001")
	qty, _ := order.NewQuantity(2)
	for i := 0; i < 50; i++ {
		o := order.NewOrder(fmt.Sprintf("ord-bench-%03d", i), "alice@example.com")
		_ = o.AddLine(order.NewLine(sku, qty, price))
		_ = o.AddLine(order.NewLine(sku, qty, price))
		_ = o.Place()
		if err := pgOrders.Save(ctx, o); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReadViaAggregates(b *testing.B) {
	seedManyOrders(b)
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got, err := pgOrders.ByCustomer(ctx, "alice@example.com")
		if err != nil {
			b.Fatal(err)
		}
		if len(got) != 50 {
			b.Fatalf("got %d orders, want 50", len(got))
		}
	}
}

func BenchmarkReadViaSummaries(b *testing.B) {
	seedManyOrders(b)
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got, err := pgOrders.SummariesByCustomer(ctx, "alice@example.com")
		if err != nil {
			b.Fatal(err)
		}
		if len(got) != 50 {
			b.Fatalf("got %d summaries, want 50", len(got))
		}
	}
}
```

(A sharp-eyed reader will notice the two `AddLine` calls use the same SKU, so the aggregate **merges** them into one line of quantity 4 — Chapter 8's rule, operating inside the benchmark's own fixture. The measurement is unaffected: what differs between the paths is per-order round trips, not line counts.) The results:

```text
goos: linux
goarch: amd64
pkg: orders/internal/adapters/postgres
cpu: AMD EPYC 9D25 126-Core Processor
BenchmarkReadViaAggregates-4          30	  65965377 ns/op
BenchmarkReadViaSummaries-4           30	   3482920 ns/op
PASS
ok  	orders/internal/adapters/postgres	2.732s
```

≈66 ms versus ≈3.5 ms per 50-order list — a factor of about 19 on this hardware, against a local database. Honest interpretation, because numbers without interpretation are how splits get adopted for the wrong reasons: the ratio is dominated by round trips (the aggregate path issues 101 queries for a 50-order list — one for the ID list, then a header query and a lines query per order; the read path issues 1), so it **grows** with list size and with network latency to a real database, and **shrinks** toward parity for single-order reads — which is why `GetOrder` deliberately stays on the domain path in this design: for one order, reconstruction is cheap, and the detail screen wants the aggregate's own shape. The split is per-endpoint, evidence-led, and reversible — the use case's port is the seam either way.

For completeness, the write side's application service in full — the anatomy every use case in the service shares (Chapter 9's ports in the constructor, the domain deciding, the transaction wrapping, context added with `%w` at each step):

```go
// PlaceOrder is the order-placement use case. It orchestrates the
// domain and the ports; every business rule lives in the domain,
// every storage and transport detail lives behind a port.
type PlaceOrder struct {
	orders   OrderStore
	products ProductStore
	stock    InventoryChecker
	prices   Pricer
	uow      UnitOfWork
	ids      IDGen
}

func NewPlaceOrder(orders OrderStore, products ProductStore, stock InventoryChecker,
	prices Pricer, uow UnitOfWork, ids IDGen) *PlaceOrder {
	return &PlaceOrder{orders: orders, products: products, stock: stock,
		prices: prices, uow: uow, ids: ids}
}

// Execute validates the request against the domain, checks stock,
// and persists the placed order inside one transaction. If any step
// fails, nothing is written — Chapter 17's rollback test proves it.
func (uc *PlaceOrder) Execute(ctx context.Context, req PlaceOrderRequest) (*order.Order, error) {
	if req.Customer == "" {
		return nil, fmt.Errorf("place order: customer is required")
	}
	if len(req.Lines) == 0 {
		return nil, fmt.Errorf("place order: %w", order.ErrEmptyOrder)
	}
	o := order.NewOrder(uc.ids.NewID(), req.Customer)
	for _, lr := range req.Lines {
		sku, err := order.NewSKU(lr.SKU)
		if err != nil {
			return nil, fmt.Errorf("place order: %w", err)
		}
		qty, err := order.NewQuantity(lr.Qty)
		if err != nil {
			return nil, fmt.Errorf("place order: %w", err)
		}
		price, err := uc.prices.Price(ctx, sku)
		if err != nil {
			return nil, fmt.Errorf("place order: price %s: %w", sku, err)
		}
		if err := o.AddLine(order.NewLine(sku, qty, price)); err != nil {
			return nil, fmt.Errorf("place order: %w", err)
		}
	}
	if err := o.Place(); err != nil {
		return nil, fmt.Errorf("place order: %w", err)
	}

	err := uc.uow.WithinTx(ctx, func(txCtx context.Context) error {
		// Validate everything before mutating anything: availability
		// for every line is checked before the first write.
		for _, line := range o.Lines() {
			available, err := uc.stock.Available(txCtx, line.SKU())
			if err != nil {
				return fmt.Errorf("check stock %s: %w", line.SKU(), err)
			}
			if available < line.Quantity().Int() {
				return fmt.Errorf("%w: %s has %d, need %d",
					product.ErrInsufficientStock, line.SKU(), available, line.Quantity().Int())
			}
		}
		for _, line := range o.Lines() {
			p, err := uc.products.BySKU(txCtx, line.SKU())
			if err != nil {
				return fmt.Errorf("load product %s: %w", line.SKU(), err)
			}
			if err := p.Reserve(line.Quantity()); err != nil {
				return err
			}
			if err := uc.products.Save(txCtx, p); err != nil {
				return fmt.Errorf("save product %s: %w", line.SKU(), err)
			}
		}
		if err := uc.orders.Save(txCtx, o); err != nil {
			return fmt.Errorf("save order: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("place order: %w", err)
	}
	return o, nil
}
```

### Guided lab: split your orders read path, with benchmarks

+ Move the order list endpoint onto a direct read path: a read-model DTO, a reader port, one SQL query with joins/aggregation. Keep single-order reads on the domain path; keep **all** writes there.
+ Add the agreement test: place an order via the write path; assert the read path's summary matches the aggregate's totals exactly.
+ Benchmark both implementations of the list read (the `testing` benchmark style from GO104), over a realistic volume — seed at least 50 orders. Record the numbers **and** your interpretation in a short findings note: list sizes, latency context, where the ratio comes from.
+ If your measured difference is negligible, write that down as the finding and consider reverting the split for your service. The note — not the split — is the deliverable that matters; it becomes evidence in Chapters 22 (ADR-005) and 23.


> ***Guided lab.***
>
> 
> List reads run on the read path, the agreement test passes, and the findings note states measured numbers with their interpretation — including, if true, "not worth it here", which is a passing result for this lab. **Weekly checkpoint quiz 3** follows.
> 


### Practice exercises

+ **(core)** A product page shows "customers also bought" — a ranked list over all orders. Argue its placement: read path, domain path, or neither (precomputed elsewhere)? Name the invariant, if any, that a domain path would protect.
+ **(core)** The read query's `COALESCE(max(l.currency), 'GBP')` papers over a real modelling question (what is the currency of an empty order?). Trace when an order with no lines can appear in this query at all, and decide whether the default is defensible or a smell.
+ **(stretch)** Load-test both read paths (the stretch from the outline) under concurrent traffic at production-like latency — a `tc`-delayed or remote database if available — and quantify whether the maintenance price is repaid at your service's actual list sizes and request rates.

### Common errors and pitfalls

- **Splitting every read on principle.** Single-order reads, reads that feed decisions, reads inside transactions: domain path. The split is for display-shaped, high-volume, invariant-free reads.
- **Two totals, no agreement test.** The duplicated computation is the price; the test that keeps the two honest is non-negotiable. Without it, the first schema change forks the truth.
- **Drifting into full CQRS.** A separate read store, projections, event plumbing — each is a system to operate. This chapter's split shares one database on purpose; crossing further is GO204's deliberation, not a local optimisation.
- **Benchmark theatre.** Three orders on a laptop database "proving" a 19× win, or hiding an unfavourable result. Seed realistically, report the setup, publish the number you got.

### Session summary


> ***Key points.***
>
> 
> - Application services: one struct per use case, orchestrating ports and domain, owning transactions and resource-level authorisation.
> - Writes always go through the domain. Reads may bypass it — DTO-shaped SQL, one query — when measurement or shape mismatch justifies it.
> - The price is a second shape of the same facts, kept honest by an agreement test. Measured here: ≈66 ms vs ≈3.5 ms for a 50-order list (≈19×), driven by round-trip count; single-order reads stay on the domain path.
> - CQRS-lite is a local optimisation inside one database — not an architecture migration, and never adopted by fashion.
> 


### Recommended videos

- **Domain-Driven Design (DDD) — The Complete Guide \| Visually Explained** — Nexus Dots, ≈20 min. [youtube.com/watch?v=0c2fj6z6Zso](https://www.youtube.com/watch?v=0c2fj6z6Zso) — Watch 17:07 for event sourcing and CQRS placed on the map — so you can locate this chapter's deliberately small split relative to the full pattern and its costs.
- **Designing for Testable Code with a Testable Architecture** — Ted M. Young (Calgary Software Crafters Meetup), ≈1 h 45 min. [youtube.com/watch?v=dT3jORSx6C4](https://www.youtube.com/watch?v=dT3jORSx6C4) — Watch 1:25:27, application layer and use cases, for the orchestration-only service layer argued from a testability standpoint.
