## Chapter 19 — Testing strategy per layer

**Objectives.** Assign every kind of test to the layer it protects; shape the capstone's test pyramid deliberately; remove redundant cross-layer tests with justification.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: the pyramid is an architecture property

The restructured service can be tested in layers because it **has** layers — each boundary built in Weeks 2–3 is a place a test can attach. The strategy assigns each kind of test to exactly the layer it protects, in deliberate proportions:


| **Layer of tests** | **What it protects** | **Cost profile** |
| --- | --- | --- |
| Domain unit tests | Rules and invariants: constructors, transitions, money maths. Table-driven, no I/O, the majority of the suite. | Milliseconds each; the whole domain in ~0.15 s |
| Application tests | Use-case orchestration against fakes: happy paths, validation, "writes nothing on failure". | Fast; no infrastructure |
| Adapter contract tests | Every implementation of a port behaves identically (Chapter 12's suites, generalised). | Fake side instant; real side needs Compose |
| Adapter integration tests | The SQL is true: real PostgreSQL/Redis, rollback, end-to-end over real adapters. | Seconds; needs the stack |
| End-to-end API tests | The GO202 contract holds over HTTP: routes, envelope, status mapping. | Thin layer — dozens of cases, not hundreds |
| Fitness functions | The dependency rules themselves (Chapter 20). | One test, ~1.4 s of `go list` |


Three strategy rules give the pyramid its shape. **Test each rule once, at the lowest layer that owns it.** The empty-order rule is a domain test; the same rule re-verified through HTTP, through the use case, and through the repository is not thoroughness — it is three maintenance obligations for one fact, and it slows every run. The end-to-end layer checks the **mapping** (status, envelope shape), not the rule. **Do not test the framework.** Gin's JSON binding and pgx's scanning are their authors' problems, covered by **their** suites; your integration tests verify **your SQL and your mapping**, which is a different and smaller claim. **Test speed is feedback about structure.** A suite that takes minutes is telling you tests are attached at the wrong layers — rules verified through a database, orchestration verified through HTTP. The target set in the outline — domain + application tests under 5 seconds — is not vanity: it is the property that lets a developer run the suite on every save, which is when tests actually prevent things.

Redundancy removal is part of the strategy, not heresy: when a rule migrates to its correct layer (Chapter 5's rules going home), the cross-layer duplicates that guarded it in the old structure are deleted **with the justification recorded** — what the deleted test protected, and which lower-layer test now protects it. Deleting a test without that sentence is how coverage quietly evaporates; keeping every duplicate forever is how suites become too slow to run. The inventory in the lab forces the sentence.

### Worked example: the finished suite, counted and timed

The reference service's full run:

```text
$ go test ./...
?   	orders/cmd/configdemo	[no test files]
?   	orders/cmd/orders	[no test files]
?   	orders/internal/adapters/cachecontract	[no test files]
ok  	orders/internal/adapters/httpapi	0.103s
ok  	orders/internal/adapters/memory	(cached)
ok  	orders/internal/adapters/postgres	0.366s
ok  	orders/internal/adapters/rediscache	(cached)
?   	orders/internal/adapters/storecontract	[no test files]
ok  	orders/internal/app	0.060s
ok  	orders/internal/archtest	(cached)
ok  	orders/internal/config	(cached)
ok  	orders/internal/domain/order	(cached)
ok  	orders/internal/domain/product	(cached)
```

Test functions per file (counted with `grep -c "^func Test"`):


| **File** | **Tests** | **Layer** |
| --- | --- | --- |
| `domain/order/order_test.go` | 8 | Domain: money, SKU, quantity, lifecycle, merging, float trap |
| `domain/product/product_test.go` | 2 | Domain: construction, reservation |
| `app/place_order_test.go` | 3 | Application: happy path, writes-nothing, validation table |
| `config/config_test.go` | 5 | Configuration: defaults, precedence, sabotage, redaction |
| `adapters/postgres/postgres_test.go` | 4 | Integration: store contract runner, rollback, end-to-end, (plus `TestMain`) |
| `adapters/memory/contract_test.go` | 2 | Contract runners: store + cache against the fakes |
| `adapters/rediscache/contract_test.go` + `productcache_test.go` | 1 + 1 | Contract runner vs Redis; decorator behaviour |
| `adapters/httpapi/httpapi_test.go` | 2 | API contract: place-order shape; 6-case error envelope with leak scan |
| `archtest/arch_test.go` | 1 | Fitness: the dependency rules (Chapter 20) |


(Subtests multiply the effective cases: the two contract runners expand into 4 + 5 behaviour checks per adapter, the envelope test into 6 scenarios, `TestPlaceOrderValidation` into a 5-row table.)

One application test deserves a full read, because it shows what the fake-based layer buys — the use case's most important failure property, asserted in milliseconds, without a database:

```go
func TestPlaceOrderInsufficientStockWritesNothing(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	_, err := f.uc.Execute(ctx, app.PlaceOrderRequest{
		Customer: "alice@example.com",
		Lines:    []app.LineRequest{{SKU: "MUG-001", Qty: 2}, {SKU: "TEA-250", Qty: 99}},
	})
	if !errors.Is(err, product.ErrInsufficientStock) {
		t.Fatalf("error = %v, want ErrInsufficientStock", err)
	}
	saved, err := f.orders.ByCustomer(ctx, "alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 0 {
		t.Fatalf("orders saved = %d, want 0", len(saved))
	}
	sku, _ := order.NewSKU("MUG-001")
	avail, _ := f.products.Available(ctx, sku)
	if avail != 10 {
		t.Fatalf("mug stock = %d, want 10 (untouched)", avail)
	}
}
```

The fixture that makes that test — and its two siblings — possible in a dozen lines each. One shared in-memory store behind both adapter faces, the use case wired exactly as `main` wires it (Chapter 11's graph, at test scale), and deterministic IDs from `SeqIDs`:

```go
type fixture struct {
	store    *memory.Store
	orders   memory.Orders
	products memory.Products
	uc       *app.PlaceOrder
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	s := memory.NewStore()
	f := &fixture{store: s, orders: memory.Orders{S: s}, products: memory.Products{S: s}}
	f.uc = app.NewPlaceOrder(f.orders, f.products, f.products, f.products,
		memory.UnitOfWork{}, &memory.SeqIDs{})
	ctx := context.Background()
	seed := []struct {
		sku   string
		name  string
		price int64
		stock int
	}{
		{"MUG-001", "Enamel mug", 1250, 10},
		{"TEA-250", "Tea 250g", 875, 3},
	}
	for _, sd := range seed {
		sku, _ := order.NewSKU(sd.sku)
		price, _ := order.NewMoney(sd.price, "GBP")
		p, err := product.NewProduct(sku, sd.name, price, sd.stock)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.products.Save(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	return f
}
```

Note what this test can and cannot claim. It proves the **orchestration** honours validate-before-mutate — because the fake is stateful and semantic (Chapter 12), "nothing was written" is a real observation about a real store-shaped thing. It cannot prove atomicity against a real database crash — that is Chapter 17's rollback test, at the integration layer, where it belongs. Each claim at its own layer: that sentence is the whole strategy.

### Guided lab: inventory, fill the gap, prune with reasons

+ Inventory every capstone test by layer: file, layer (per the table above), what it protects, wall time. `go test ./...` with timings is your raw data.
+ Find the largest gap — in most restructures it is adapter contract coverage for a port with two implementations, or use-case failure paths at the application layer. Fill it.
+ Identify duplicated protection: rules asserted at two or more layers. For each, keep the lowest-layer test, delete or demote the others, and record the justification (rule / deleted test / surviving test) in the inventory.
+ Time the full suite and the domain+application subset. Record both against the under-5-seconds target for the fast subset.


> ***Guided lab.***
>
> 
> The inventory is complete with per-layer counts and timings; the largest gap is filled with tests at the correct layer; every deletion carries its one-sentence justification; and the fast subset's time is recorded, meeting the target or with a named reason it does not.
> 


### Practice exercises

+ **(core)** Take one rule currently tested **only** end-to-end in your capstone. Write its domain- or application-layer test, then state what the end-to-end test should still assert about that rule afterwards (usually: one mapping case, not the rule's matrix).
+ **(core)** A test in your suite is flaky once a month. Using the layer model, list the three most likely structural causes (shared state, real clock, real network) and the port or fake that removes each.
+ **(stretch)** Mutation-test the `Order` aggregate (the outline's stretch): introduce small defects one at a time — an off-by-one in quantity bounds, a dropped transition check, a merge that replaces instead of adds — and record which mutants survive your suite. Close every gap a surviving mutant exposes.

### Common errors and pitfalls

- **Pyramid inversion by habit.** Teams restructure the code and keep testing everything through HTTP "because that's the suite we have". The old suite's **contract** cases stay; its rule cases must migrate down or be deleted with justification.
- **Testing getters and constructors trivially.** A test that `NewOrder` stores its arguments protects nothing; a test that `Place` refuses an empty order protects a rule. Volume is not coverage of **behaviour**.
- **Mock-verified orchestration.** If the application tests assert call sequences on mocks, a correct refactor of the use case breaks them all. Stateful fakes make the same tests assert outcomes (Chapter 12).
- **One giant integration test in place of layers.** It fails rarely, diagnoses nothing, and takes long enough that nobody runs it before pushing. Layers exist so failure tells you **where**.

### Session summary


> ***Key points.***
>
> 
> - Every test belongs to the layer whose behaviour it protects: domain (rules), application (orchestration over fakes), contract (port interchangeability), integration (SQL truth), end-to-end (contract mapping), fitness (the rules about rules).
> - Test each rule once, at the lowest owning layer; framework behaviour is the framework authors' suite, not yours.
> - Redundant cross-layer tests are removed **with a recorded justification** — the inventory is the audit trail.
> - Speed is a structural signal: domain + application under 5 seconds keeps the suite in the edit loop. The reference: ~29 test functions, full suite ≈11 s cold including compilation, fast layers in tenths of seconds.
> 


### Recommended videos

- **Backend Testing: 10 Core Concepts (Unit, Integration, Mocks)** — channel not named on the video page, ≈10 min. [youtube.com/watch?v=VzGhNjL_17A](https://www.youtube.com/watch?v=VzGhNjL_17A) — Watch 0:26 for the pyramid and 5:12 for integration tests against a real database in Docker — this chapter's shape, in another stack.
- **Designing for Testable Code with a Testable Architecture** — Ted M. Young (Calgary Software Crafters Meetup), ≈1 h 45 min. [youtube.com/watch?v=dT3jORSx6C4](https://www.youtube.com/watch?v=dT3jORSx6C4) — Watch 3:55–11:18 for what makes tests effective rather than merely numerous, and 55:34 for domain-logic testing at the bottom of the pyramid.
