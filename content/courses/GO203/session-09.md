## Chapter 9 — Ports: interfaces where they belong

**Objectives.** Define persistence and gateway ports in the consuming package; size interfaces at one to three methods; apply "accept interfaces, return structs".

**Time budget.** About 2 hours: 45 minutes theory, 75 minutes hands-on.

### Theory: the consumer declares the port

Go's implicit interfaces invert the usual ports-and-adapters story, and the inversion is the single biggest difference from Java-style hexagonal code. In Java, the domain defines an interface and every adapter **implements** it explicitly, importing the domain to say so. In Go, an interface is satisfied by any type with the right methods — no declaration, no import, no ceremony. So the declaration can live where it is **used**: the consumer declares the interface describing exactly the behaviour it needs, and the adapter satisfies it without ever naming it.

Follow the consequences through, because they are the course in miniature:

- **The adapter need not know the port exists.** The PostgreSQL adapter was written against the application's needs; the compile-time assertion in the composition root (and in tests) is where satisfaction is checked. The adapter imports the **domain** types it translates; it does not import a "ports package" to register itself.
- **Ports are sized by the consumer's need, not the provider's capability.** A use case that only checks stock declares a one-method interface, even if the store behind it can do twenty things. Small interfaces — one to three methods — compose; fat interfaces couple every consumer to every method.
- **"Accept interfaces, return structs."** Functions take the smallest interface that covers what they call, and return concrete types so callers keep the full API. Applied to constructors: `NewPlaceOrder` accepts six small ports and returns `*PlaceOrder`.

Which raises the honest question this course refuses to dodge: **when is a port worth anything at all?** A port earns its interface when at least one of these holds: (a) a second implementation exists or is genuinely expected — a different storage engine, a second transport; (b) **tests are the second consumer** — a fake lets use-case tests run without infrastructure (Chapter 12 is built on this); (c) the boundary protects the dependency rule — the consumer must not import the provider's technology, so something must stand between them. A port with none of these — one implementation, never faked, never swapped, bought "for future flexibility" — is a **premature port**: indirection purchased for nothing, and doubly wasteful in Go, because implicit interfaces mean the port can be introduced **later, at the moment the second consumer arrives, at near-zero cost**. You do not need to guess in advance. This is the pricing Chapter 6 promised and Chapter 23 will audit.

Mockability is a side effect, not the goal. If a port exists only so a mocking library can generate expectations, the tests it enables will be call-sequence tests — brittle, and coupled to the implementation they claim to free you from. The ports below exist because the **design** needs the boundary; that fakes turn out to be easy is a dividend.

### Worked example: the order-placement ports

Declared in `internal/app` — by the consumers, in the application's vocabulary. Note the sizes, and note the one deliberate piece of naming: `OrderStore` is shaped by the use cases (save an aggregate, load an aggregate, list a customer's aggregates), not by the tables (no `InsertOrderRow`, no `UpdateStockColumn`).

```go
// Package app holds the application services (use cases) and the
// ports they depend on. Ports are declared here, by their consumer,
// in the application's vocabulary — adapters implement them without
// this package importing any adapter.
package app

// OrderStore persists orders. It is shaped by the use cases that
// consume it — not by the database schema.
type OrderStore interface {
	Save(ctx context.Context, o *order.Order) error
	ByID(ctx context.Context, id string) (*order.Order, error)
	ByCustomer(ctx context.Context, customer string) ([]*order.Order, error)
}

// ProductStore persists catalogue products.
type ProductStore interface {
	Save(ctx context.Context, p *product.Product) error
	BySKU(ctx context.Context, sku order.SKU) (*product.Product, error)
}

// InventoryChecker reports whether stock can cover a quantity.
// In this service it reads the same store as ProductStore, but the
// use case names the capability it actually needs.
type InventoryChecker interface {
	Available(ctx context.Context, sku order.SKU) (int, error)
}

// Pricer supplies the current price of a SKU.
type Pricer interface {
	Price(ctx context.Context, sku order.SKU) (order.Money, error)
}

// Cache is the small testability port of Chapter 12: product reads
// are cached behind it. Production uses Redis; tests use a fake.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// UnitOfWork runs fn inside one database transaction. The adapters
// carry the transaction in the context, so port implementations join
// it without the application naming a database type. This is the
// transaction pattern chosen in Chapter 17 (see ADR-003).
type UnitOfWork interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// IDGen generates order identifiers; a port because tests are a
// second consumer that needs deterministic IDs.
type IDGen interface {
	NewID() string
}
```

(`context`, `time`, and the two domain packages are the file's only imports — elided here for brevity of the listing; the file compiles as part of the verified module.)

Three sizing decisions worth studying. `InventoryChecker` and `Pricer` are one-method ports split off from `ProductStore` even though, in this service, the same adapter will provide all three — because the **use case** names capabilities, and a future external pricing service (stretch exercise, Chapter 4) can then replace one port without touching the others. `IDGen` is a port with, honestly, the weakest case: it exists because deterministic IDs make application tests readable — condition (b), tests as the second consumer — and it is small enough that its price is one method. `Cache` is three methods because caching genuinely has three operations; nothing is padded.

Satisfaction is asserted at compile time where it matters — in the adapters' own packages, against the ports they claim:

```go
// Compile-time proof that the fakes satisfy the ports they claim to.
var (
	_ app.OrderStore       = Orders{}
	_ app.OrderReader      = Orders{}
	_ app.ProductStore     = Products{}
	_ app.InventoryChecker = Products{}
	_ app.Pricer           = Products{}
)
```

Those assertions (from the in-memory adapter) fail the build the day a port changes shape — the contract is enforced by the compiler long before any test runs.

And here is the consumer side of those ports — the use case's struct and constructor, complete:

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
	return &PlaceOrder{orders: orders, products: products, stock: stock, prices: prices, uow: uow, ids: ids}
}
```

This is "accept interfaces, return structs" with nothing left abstract: six parameters, each the smallest interface covering what `Execute` actually calls; unexported fields, so no caller can rewire a built use case; a concrete `*PlaceOrder` returned, so callers keep the full API. Note what is **not** here — no registry, no tags, no reflection. The constructor is the port pricing made visible: six lines of signature in exchange for a use case that Chapter 12's fakes can drive without a database, and that Chapter 11 wires in one expression.

**A design discovery from building this for real.** One struct cannot implement both `OrderStore` and `ProductStore`: both declare `Save`, with different parameter types, and Go has no method overloading. The adapters therefore expose **two faces over one shared store** — `postgres.Orders` and `postgres.Products`, each a thin type wrapping the same `*Store` (and likewise in the memory adapter). Expect this shape in real Go hexagonal code; the ports stay consumer-shaped, and the provider adapts its shape to them, not the reverse.

### Guided lab: define your ports, adapt one repository

+ From your Chapter 6 design, declare the order-placement ports in your `app` package: `OrderStore`, `InventoryChecker`, `Pricer` at minimum. Size each by what the use case calls — check your Chapter 5 trace for the actual operations.
+ Take one existing GO201 repository function and adapt it behind `OrderStore` **without changing its SQL**: the adapter translates rows to aggregates; the queries stay. Add the compile-time satisfaction assertion.
+ Run the existing repository integration tests against the adapted code; they must pass unmodified — the port changed where the dependency lives, not what the code does.
+ For each port, write its earning case (a), (b) or (c) from the theory in one line. Any port with no case gets deleted now, while deletion is free — note the deletion in your lab record.


> ***Guided lab.***
>
> 
> Ports compile, one repository runs behind its port with SQL untouched and tests green, and every surviving port has a written earning case. At least one candidate port should have been rejected during this lab — if none was, the pricing test was not applied honestly.
> 


### Practice exercises

+ **(core)** Price three hypothetical ports for your capstone: an `EmailSender` (one implementation, sends via one provider, never faked — use-case tests use a recording stub today), a `Clock` (one implementation, but every time-based test currently sleeps), a `PaymentGateway` (one provider today; sales is negotiating a second). Apply (a)/(b)/(c) to each and give a verdict with reasons.
+ **(core)** Your `OrderStore` grows a proposed method `Delete(ctx, id)`. No use case deletes orders. Decide: add it "for completeness" or not — and write the two-sentence rule your team will apply to the next such proposal.
+ **(stretch)** Split an existing fat interface in your codebase (six or more methods) into consumer-sized ports. Count how many consumers actually needed each method, and report the distribution — most fat interfaces turn out to be two or three small ones stapled together.

### Common errors and pitfalls

- **A "ports package".** Declaring all interfaces in one neutral package re-creates the Java shape and couples every adapter to a package none of them needed. Ports live with their consumers.
- **Provider-shaped ports.** `InsertOrderRow`, `ExecSQL` — a port that mirrors the database is the database, wearing an interface. Consumers name capabilities; adapters translate.
- **Interface-per-type reflex.** One interface per struct, declared beside it, "for testability" — with no fake ever written. That is the premature port at industrial scale.
- **Returning interfaces.** A constructor returning the port interface hides the concrete type's other methods and forces type assertions downstream. Accept interfaces; return structs.

### Session summary


> ***Key points.***
>
> 
> - Go's implicit interfaces let the **consumer** declare the port; the adapter satisfies it without importing or naming it.
> - Ports are sized by the consumer's need (one to three methods), named in the application's vocabulary, and asserted at compile time.
> - A port earns its existence via a second implementation, tests as a second consumer, or protection of the dependency rule — otherwise it is a premature port, and Go makes late introduction cheap, so waiting is free.
> - One struct cannot satisfy two ports that both declare `Save` with different types: expect two adapter faces over one shared store.
> 


### Recommended videos

- **The Hexagonal — Ports & Adapters Architecture \| Alistair Cockburn \| SAG 2025** — Alistair Cockburn (iSAQB Software Architecture Gathering), 45 min per the talk description. [youtube.com/watch?v=ChUlRa0xsWo](https://www.youtube.com/watch?v=ChUlRa0xsWo) — Watch for why the port is defined from the application's side: the technology is interchangeable precisely because it never gets to name the boundary.
- **Your Domain Shouldn't Know What HTTP Is** — ArjanCodes, ≈25 min. [youtube.com/watch?v=FXwBWS4qDAA](https://www.youtube.com/watch?v=FXwBWS4qDAA) — Watch 12:54, "define the port", for a port introduced at the moment of need and sized by its consumer, in a live refactor.
