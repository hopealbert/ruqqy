## Chapter 21 — Restructuring the rest: strangler-style migration

**Objectives.** Move the capstone's remaining areas — catalogue/products, the GO202 auth integration points — behind the same boundaries in small, always-green steps.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory: grow the new structure around the old, one slice at a time

Weeks 2–3 restructured order placement — the known, bounded, highest-value slice. The rest of the service still lives in the old shape. The strangler pattern, borrowed from legacy-system replacement and applied **inside** one codebase, is how the rest follows without a big-bang rewrite: new structure grows around old code one slice at a time; both shapes coexist; the service is deployable at every step; a slice is finished when its old shape has no callers left and can be deleted. The pattern's name comes from the strangler fig, which grows around a host tree until the host can be removed — the metaphor's useful part is the **gradualism with a deletion at the end**, not the botany.

Three disciplines make strangling safe rather than merely slow:

+ **Characterisation tests first.** Before a slice moves, pin its **current** behaviour — including its quirks — in tests written against the old code. "No behaviour change" then becomes a verified property of each step instead of a hope. Where current behaviour is a bug, the characterisation test records it as known; fixing it is a separate, visible decision, not a side effect smuggled into a refactor.
+ **Migration order follows volatility.** Move the most-changed code first — Chapter 1's change scatter is the ordering evidence — because structure pays where change happens. Quiet corners of the codebase may stay in the old shape indefinitely, legitimately (Chapter 23 will say so with a straight face).
+ **Git discipline is part of the technique.** Small commits, each independently green and revertible, each saying what moved and why. A migration commit that also changes behaviour is two decisions in one diff and neither is reviewable.

The slice for this session is the catalogue/products area plus the auth hand-off points — chosen because the catalogue already touches the new structure (the `ProductStore`, `InventoryChecker` and `Pricer` ports exist; product data already flows through them) while its **domain** still lives scattered in the old code. The GO202 auth integration is smaller still: the token check already terminates at the HTTP adapter (Chapter 11 shrank it to a constructor argument); what remains is to confirm the boundary — auth decides **who is calling** at the edge, and resource-level authorisation ("may **this** customer see **this** order?") lives in the use cases, as Chapter 18 established. Identity at the edge, authorisation in the application: the strangler step is verifying and pinning that split, not redesigning auth.

### Worked example: the catalogue, migrated in the reference service

The catalogue's domain aggregate — Chapter 8's rules applied to a second area, which is itself the point: the pattern of work is now routine.

```go
// Product is the catalogue aggregate: one product, its price and the
// stock the shop can actually sell.
type Product struct {
	sku   order.SKU
	name  string
	price order.Money
	stock int
}

func NewProduct(sku order.SKU, name string, price order.Money, stock int) (*Product, error) {
	if name == "" {
		return nil, fmt.Errorf("product %s: name must not be empty", sku)
	}
	if stock < 0 {
		return nil, fmt.Errorf("product %s: stock must not be negative", sku)
	}
	return &Product{sku: sku, name: name, price: price, stock: stock}, nil
}

// Reserve removes qty from available stock, enforcing the invariant
// that stock never goes negative.
func (p *Product) Reserve(qty order.Quantity) error {
	if qty.Int() > p.stock {
		return fmt.Errorf("%w: %s has %d, need %d",
			ErrInsufficientStock, p.sku, p.stock, qty.Int())
	}
	p.stock -= qty.Int()
	return nil
}

// Restock adds qty back to available stock.
func (p *Product) Restock(qty order.Quantity) { p.stock += qty.Int() }
```

Note the cross-aggregate vocabulary: `Product` speaks in the order domain's value objects (`SKU`, `Money`, `Quantity`) — shared **value objects** are the legitimate common ground between aggregates (Chapter 8: references across aggregates are by ID; a SKU **is** an ID with validation), while neither aggregate holds the other's entity. The stock invariant the before-service enforced mid-handler in SQL (`if p.Stock < l.Qty`, Chapter 5) now lives in `Reserve`, in the aggregate, in domain vocabulary — and order placement calls it **inside** its transaction (Chapter 17), so the rule and the atomicity finally live in their right homes simultaneously.

The migration, as the log records it in the reference build (reconstructed faithfully from the stages the code passed through — your log will name your own commits):


| **Step** | **Move** | **Suite state** |
| --- | --- | --- |
| 1 | Characterisation tests for catalogue reads (get product by SKU: found, not found, exact price/stock fields) against the old code path. | Green — behaviour pinned before anything moves |
| 2 | `domain/product` added: `Product` aggregate with `NewProduct`, `Reserve`, `Restock`; invariant tests. | Green — new package, no callers yet |
| 3 | PostgreSQL product face (`Products`) translates rows through the aggregate; contract suite extended to it. | Green — old read path untouched |
| 4 | `GetProduct` use case + HTTP route switched to the new path; cache-aside decorator wired for this read only (Chapter 11). | Green — characterisation tests pass against the new path unchanged |
| 5 | Order placement's stock operations switched to `Reserve` via the ports; old catalogue code paths deleted. | Green — full suite, contract suites, fitness function |


The product package's own tests are two functions — construction validation and reservation behaviour — deliberately few: the aggregate is small, and most catalogue behaviour is proven at the contract and HTTP layers (Chapter 19's assignment logic applied to a new area without ceremony).

```text
$ go test ./internal/domain/product/ ./internal/app/ ./internal/adapters/...
ok  	orders/internal/domain/product	0.041s
ok  	orders/internal/app	0.060s
ok  	orders/internal/adapters/httpapi	0.103s
ok  	orders/internal/adapters/postgres	0.366s
```

The migrated read path in code — the use case is twelve lines of orchestration, and the cache decorator (Chapter 12's mechanism, now earning its keep in a second area) is the only place caching exists:

```go
// GetProduct loads one catalogue product (Chapter 21's migrated area).
type GetProduct struct {
	products ProductStore
}

func NewGetProduct(products ProductStore) *GetProduct { return &GetProduct{products: products} }

func (uc *GetProduct) Execute(ctx context.Context, skuRaw string) (*product.Product, error) {
	sku, err := order.NewSKU(skuRaw)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	p, err := uc.products.BySKU(ctx, sku)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	return p, nil
}
```

```go
// ProductCache decorates a ProductStore with cache-aside reads
// (Chapter 12): catalogue reads are served from the cache when
// present and populated on a miss. Writes pass through and
// invalidate. It is wired only into read paths — order placement
// always reads stock from the store itself, never from a cache.
type ProductCache struct {
	next  app.ProductStore
	cache app.Cache
	ttl   time.Duration
}

func NewProductCache(next app.ProductStore, cache app.Cache, ttl time.Duration) *ProductCache {
	return &ProductCache{next: next, cache: cache, ttl: ttl}
}

var _ app.ProductStore = (*ProductCache)(nil)

type productJSON struct {
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	PriceMinor int64  `json:"price_minor"`
	Currency   string `json:"currency"`
	Stock      int    `json:"stock"`
}

func (c *ProductCache) BySKU(ctx context.Context, sku order.SKU) (*product.Product, error) {
	key := "product:" + sku.String()
	if raw, found, err := c.cache.Get(ctx, key); err == nil && found {
		var pj productJSON
		if err := json.Unmarshal(raw, &pj); err == nil {
			price, err := order.NewMoney(pj.PriceMinor, pj.Currency)
			if err == nil {
				return product.Restore(sku, pj.Name, price, pj.Stock), nil
			}
		}
	}
	p, err := c.next.BySKU(ctx, sku)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(productJSON{
		SKU: sku.String(), Name: p.Name(), PriceMinor: p.Price().Minor(),
		Currency: p.Price().Currency(), Stock: p.Stock(),
	})
	if err == nil {
		_ = c.cache.Set(ctx, key, raw, c.ttl) // a failed cache write is not a failed read
	}
	return p, nil
}

func (c *ProductCache) Save(ctx context.Context, p *product.Product) error {
	if err := c.next.Save(ctx, p); err != nil {
		return err
	}
	if err := c.cache.Delete(ctx, "product:"+p.SKU().String()); err != nil {
		return fmt.Errorf("invalidate cache for %s: %w", p.SKU(), err)
	}
	return nil
}
```

Two details reward attention. A corrupt or unparseable cache entry falls through to the store rather than failing the read — the cache is an optimisation, never a single point of failure for correctness. And `Save` writes through **then invalidates**: the decorator cannot serve a stale product after its own write, while order placement's reservations bypass the decorator entirely (Chapter 11's wiring), so the stock a placement decision sees is never cache-shaped at all.

+ Characterise first: write behaviour tests for the catalogue area's current observable behaviour (reads, stock effects of order placement, error cases) against the old code. Commit them separately.
+ Migrate in no more than five commits, suite green at each: domain aggregate; adapter translation; use-case/route switch; placement integration; deletion of the old paths. Each commit message says what moved and why.
+ Pin the auth boundary: verify identity is decided only at the HTTP edge and resource authorisation only in use cases; write the test or the documented check that proves no handler consults token state directly any more.
+ Keep the migration log in the docs: commits, decisions taken mid-migration, surprises (there will be at least one — legacy behaviour nobody remembered is the usual one).


> ***Guided lab.***
>
> 
> The catalogue is fully behind the same boundaries as orders; characterisation tests written against the old code pass against the new; the migration log names ≤5 green commits and at least one surprise, honestly recorded.
> 


### Practice exercises

+ **(core)** A slice of your capstone is proposed for migration next: the reporting queries. Apply this session's ordering rule (volatility) and the characterisation discipline: write the migration plan — slices, tests first, deletion criteria — in one page.
+ **(core)** Mid-migration, a characterisation test pins behaviour you now believe is a bug (a discount applied twice in an edge case). Write the decision: pin-and-keep, or fix-as-separate-change — with the commit structure each choice implies, and who must approve the behaviour change.
+ **(stretch)** Measure your migration: from the log, compute commits, days, and test-count delta for the catalogue slice, and compare with the order-placement restructure of Weeks 2–3. What got cheaper the second time, and what did not?

### Common errors and pitfalls

- **Moving code before pinning behaviour.** Without characterisation tests, "no behaviour change" is unfalsifiable, and every post-migration bug report becomes an archaeology project.
- **The eternal coexistence.** Strangling that never deletes the old path leaves two structures to maintain — the worst outcome, worse than not starting. A slice is done when the old shape has no callers.
- **Migration as behaviour improvement in disguise.** Fixing the bug you found **inside** the migration commit destroys the green-at-every-step property. Two changes, two commits, two decisions.
- **Migrating the quiet corners first because they are easy.** Volatility orders the queue: easy-and-static code gains least from structure.

### Session summary


> ***Key points.***
>
> 
> - Strangler-style migration inside one codebase: new structure grows slice by slice, deployable at every step, old shape deleted when its callers reach zero.
> - Characterisation tests pin current behaviour before code moves — quirks included; bug fixes are separate, visible decisions.
> - Migration order follows change scatter: the most-changed code first; quiet corners may legitimately never migrate.
> - Small, green, single-decision commits **are** the technique; the migration log is its evidence.
> - The catalogue migration is deliberately routine: a second aggregate (`Product`, stock invariant in `Reserve`), the same ports, the same proof pattern.
> 


### Recommended videos

- **Strangling the dragon: modernizing legacy systems with the Strangler Fig pattern** — Daniel Raniz Raneland, duration not displayed on the video page. [youtube.com/watch?v=THj_rwSTuMU](https://www.youtube.com/watch?v=THj_rwSTuMU) — Watch for a field report on gradual replacement under real constraints: characterisation, slicing by value, and the discipline of never being undeployable mid-migration.
