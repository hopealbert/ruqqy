## Chapter 8 — Domain modelling II: aggregates at Go scale

**Objectives.** Define the `Order` aggregate and its consistency boundary; make aggregate methods the only mutation paths; express domain rules as domain errors.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: a boundary around what must agree

An **aggregate** is a cluster of objects that must stay consistent with each other, treated as one unit for change. The word that does the work is **consistency boundary**: inside the boundary, every rule holds at every moment; across boundaries, consistency may be eventual, negotiated, or simply not required. For an order system the natural boundary is small: an order and its lines. The total must always equal the sum of the lines; a placed order must have at least one line; lines may only be added to a draft. Those rules involve the order and its lines together — so order and lines form one aggregate, with the `Order` as its **root**: the only object outsiders may hold and the only entrance for change.

Deliberately scaled down for Go. Textbook DDD examples sometimes draw aggregates spanning catalogues and customers; that is almost always wrong here. The catalogue (Chapter 21's `Product`) is its **own** aggregate: its stock invariant (never negative) is internal to a product, and an order references products **by SKU** — the cross-aggregate reference is by identifier, never by holding the other aggregate's object. Two consequences follow. Transactions stay small: placing an order touches its own aggregate and reserves stock product-by-product through ports, it does not lock a graph. And aggregates evolve independently: the catalogue can change its shape without the order aggregate recompiling its rules.

State transitions are the aggregate's second job. An order's lifecycle — `Draft → Placed → Cancelled` — is a rule set, and it belongs inside the aggregate where the state lives:


| **From** | **Place** | **Cancel** | **AddLine** |
| --- | --- | --- | --- |
| Draft | allowed if ≥1 line, else `ErrEmptyOrder` | allowed | allowed (merges same SKU) |
| Placed | `ErrInvalidTransition` | allowed | `ErrInvalidTransition` |
| Cancelled | `ErrInvalidTransition` | `ErrInvalidTransition` | `ErrInvalidTransition` |


Every cell of that table is a test (the lab). Note the mechanism that makes the table real rather than aspirational: **the aggregate's methods are the only mutation paths.** Fields are unexported; `Lines()` returns a copy so a caller cannot reach in and append; there is no setter for status. A caller holding an `*Order` literally cannot put it into an illegal state without the compiler's help in circumventing the package — which is code review's job to refuse.

**Domain errors are vocabulary.** The aggregate reports rule violations as named sentinel errors — `ErrEmptyOrder`, `ErrInvalidTransition`, `ErrNotFound` — because the **identity** of the failure is domain information that callers legitimately act on (the HTTP adapter will map them to status codes in Chapter 15), while the **message** is for humans. Wrapping with context via `%w` keeps both. Chapter 15 builds the full taxonomy; here it is enough that the domain speaks in its own terms and never in `pgx`'s or HTTP's.

One deliberate omission: **domain events.** When an order is placed, other parts of a system may care — that caring is modelled in GO204, where events become messages. This course names the concept (an aggregate **could** record "order placed" as a fact) and builds nothing, because inside one process a method call does the same job with none of the machinery.

### Worked example: the `Order` aggregate

From `internal/domain/order/order.go`, complete:

```go
// Status is the order lifecycle. Transitions are enforced by the
// aggregate's methods, which are the only mutation paths.
type Status string

const (
	StatusDraft     Status = "draft"
	StatusPlaced    Status = "placed"
	StatusCancelled Status = "cancelled"
)

var (
	// ErrEmptyOrder is returned when an order with no lines is placed.
	ErrEmptyOrder = errors.New("order has no lines")
	// ErrInvalidTransition is returned for a state change the lifecycle forbids.
	ErrInvalidTransition = errors.New("invalid order state transition")
	// ErrNotFound reports a missing order at the domain boundary.
	ErrNotFound = errors.New("order not found")
	// ErrInsufficientStock reports stock that cannot cover an order.
	ErrInsufficientStock = errors.New("insufficient stock")
)

// Line is one line of an order: what, how many, at what unit price.
// The price is captured when the line is added — a later catalogue
// price change must not rewrite an existing order.
type Line struct {
	sku       SKU
	quantity  Quantity
	unitPrice Money
}

func NewLine(sku SKU, qty Quantity, unitPrice Money) Line {
	return Line{sku: sku, quantity: qty, unitPrice: unitPrice}
}

func (l Line) SKU() SKU           { return l.sku }
func (l Line) Quantity() Quantity { return l.quantity }
func (l Line) UnitPrice() Money   { return l.unitPrice }

// Total is the line's extended price.
func (l Line) Total() Money { return l.unitPrice.Times(l.quantity.Int()) }

// Order is the aggregate: an order and its lines form one consistency
// boundary. All mutation goes through its methods, so the invariants
// below cannot be bypassed by a caller holding the struct.
type Order struct {
	id       string
	customer string
	status   Status
	lines    []Line
}

// NewOrder creates an empty draft order for a customer.
func NewOrder(id, customer string) *Order {
	return &Order{id: id, customer: customer, status: StatusDraft}
}

// Restore rebuilds an order from stored state (used by adapters).
// It trusts the stored status and lines; validation happened when
// the order was first built and when the rows were written.
func Restore(id, customer string, status Status, lines []Line) *Order {
	return &Order{id: id, customer: customer, status: status, lines: lines}
}

func (o *Order) ID() string       { return o.id }
func (o *Order) Customer() string { return o.customer }
func (o *Order) Status() Status   { return o.status }

// Lines returns a copy so callers cannot mutate the aggregate.
func (o *Order) Lines() []Line {
	out := make([]Line, len(o.lines))
	copy(out, o.lines)
	return out
}

// AddLine adds a line, merging with an existing line for the same SKU.
// Lines may only be added to a draft.
func (o *Order) AddLine(line Line) error {
	if o.status != StatusDraft {
		return fmt.Errorf("%w: cannot add lines to a %s order", ErrInvalidTransition, o.status)
	}
	for i, existing := range o.lines {
		if existing.sku == line.sku {
			merged, err := NewQuantity(existing.quantity.Int() + line.quantity.Int())
			if err != nil {
				return err
			}
			o.lines[i].quantity = merged
			return nil
		}
	}
	o.lines = append(o.lines, line)
	return nil
}

// Place moves a draft with at least one line to placed.
func (o *Order) Place() error {
	if o.status != StatusDraft {
		return fmt.Errorf("%w: cannot place a %s order", ErrInvalidTransition, o.status)
	}
	if len(o.lines) == 0 {
		return ErrEmptyOrder
	}
	o.status = StatusPlaced
	return nil
}

// Cancel moves a draft or placed order to cancelled.
func (o *Order) Cancel() error {
	if o.status == StatusCancelled {
		return fmt.Errorf("%w: order is already cancelled", ErrInvalidTransition)
	}
	o.status = StatusCancelled
	return nil
}

// Total sums the line totals. All lines share one currency — the
// application service prices them — so a mismatch here is a bug, and
// Total reports it rather than silently mixing currencies.
func (o *Order) Total() (Money, error) {
	if len(o.lines) == 0 {
		return Money{}, ErrEmptyOrder
	}
	total := Zero(o.lines[0].unitPrice.Currency())
	for _, l := range o.lines {
		sum, err := total.Add(l.Total())
		if err != nil {
			return Money{}, err
		}
		total = sum
	}
	return total, nil
}
```

Points a careful reader should interrogate. `Restore` exists because adapters must rebuild aggregates from rows — and it **trusts** stored state. That is a deliberate, documented trade: data written by this system was validated on the way in; re-validating on every read would tax every query for protection against corruption the system itself cannot produce. If your threat model includes hand-edited rows, the adapter is the place to re-validate (Chapter 10's adapter runs stored SKUs and quantities through the constructors as it loads — belt and braces where it is cheap). `AddLine` merges same-SKU lines rather than rejecting them: a business decision (a customer adding the same mug twice has one line of two mugs), recorded in code and tested, not an accident of implementation. And `Total` can fail: an empty order has no total, and a currency mismatch inside one order is a bug the type refuses to paper over — the signature says so honestly.

The lifecycle test — the transition table, executed:

```go
func TestOrderLifecycle(t *testing.T) {
	o := NewOrder("ord-1", "alice@example.com")
	line := NewLine(mustSKU(t, "MUG-001"), mustQty(t, 2), mustMoney(t, 1250, "GBP"))
	if err := o.AddLine(line); err != nil {
		t.Fatal(err)
	}
	total, err := o.Total()
	if err != nil {
		t.Fatal(err)
	}
	if total.Minor() != 2500 {
		t.Fatalf("Total = %d, want 2500", total.Minor())
	}
	if err := o.Place(); err != nil {
		t.Fatal(err)
	}
	if err := o.AddLine(line); err == nil {
		t.Fatal("expected AddLine on a placed order to fail")
	}
	if err := o.Place(); err == nil {
		t.Fatal("expected a second Place to fail")
	}
	if err := o.Cancel(); err != nil {
		t.Fatal(err)
	}
	if err := o.Cancel(); err == nil {
		t.Fatal("expected a second Cancel to fail")
	}
}

func TestPlaceEmptyOrder(t *testing.T) {
	o := NewOrder("ord-1", "alice@example.com")
	if err := o.Place(); err != ErrEmptyOrder {
		t.Fatalf("Place() error = %v, want ErrEmptyOrder", err)
	}
}
```

The order package carries 8 test functions covering money, SKU, quantity, lifecycle, merging and the float trap; the whole domain runs in about a tenth of a second:

```text
$ go test ./internal/domain/...
ok  	orders/internal/domain/order	0.105s
ok  	orders/internal/domain/product	0.041s
```

The remaining cells of the table have their tests too — merging (a rule of `AddLine`, not a detail), and placement's precondition:

```go
func TestAddLineMergesSameSKU(t *testing.T) {
	o := NewOrder("ord-1", "alice@example.com")
	price := mustMoney(t, 875, "GBP")
	_ = o.AddLine(NewLine(mustSKU(t, "TEA-250"), mustQty(t, 1), price))
	_ = o.AddLine(NewLine(mustSKU(t, "TEA-250"), mustQty(t, 2), price))
	if got := len(o.Lines()); got != 1 {
		t.Fatalf("lines = %d, want 1 merged line", got)
	}
	if got := o.Lines()[0].Quantity().Int(); got != 3 {
		t.Fatalf("merged quantity = %d, want 3", got)
	}
}
```

The catalogue aggregate's tests (Chapter 21's area, same discipline) cover construction validation and reservation — including that a failed `Reserve` leaves the stock untouched, an assertion whose use-case-level twin appears in Chapter 19. The pattern to carry forward: **every cell of every table is a test, and every invariant has exactly one home where it is enforced and one where it is proven.**

+ Implement the aggregate per your Chapter 6 design: lifecycle states your capstone actually has (no more), mutation only through methods, `Lines()` (or equivalent) returning a copy.
+ Move the rules from your Chapter 5 trace into it: every rule whose home is "the order itself" becomes a method or a constructor check; each gets its sentinel error.
+ Write the transition table for your lifecycle and a test for **every cell**, legal and illegal.
+ Decide your `Restore` policy and write it in the package comment: trust stored state, or re-validate on load — with the reason.


> ***Guided lab.***
>
> 
> Every cell of your transition table has a test; `go list -f "{{.Imports}}"` still shows standard library only; and a caller with an `*Order` cannot mutate it except through the methods — demonstrate by trying, in a scratch test, and watching the compiler refuse (unexported fields) or the copy semantics protect you.
> 


### Practice exercises

+ **(core)** Your shop wants "orders over £100 get 5% off" (the Chapter 5 handler rule) in the domain. Where does it live — aggregate method, or a domain service over aggregates? Defend the choice against the aggregate-purity argument both ways, in writing.
+ **(core)** A requirement arrives: "a placed order's lines may be amended within 15 minutes." Redraw the transition table, list the new invariants, and name which existing tests change.
+ **(stretch)** Mutation-test the aggregate by hand: introduce three deliberate defects (drop the empty check in `Place`; let `AddLine` run on placed orders; stop merging duplicate SKUs). Confirm a specific test catches each one; if any survives, close the gap and note it for Chapter 19.

### Common errors and pitfalls

- **Aggregates that swallow the schema.** If your `Order` aggregate contains the customer aggregate and the catalogue, the boundary is the database, not a consistency rule — transactions balloon and every change touches everything.
- **References by object instead of by ID.** Holding `*Product` inside `Line` couples the aggregates' lifecycles and loading; the SKU is the reference.
- **Public fields "temporarily".** One exported field is a mutation path the aggregate cannot police. There is no temporary in a codebase with users.
- **Setters as methods.** `SetStatus(placed)` is a public field with extra steps. Methods should be named for the business act (`Place`, `Cancel`), and each should enforce its precondition.

### Session summary


> ***Key points.***
>
> 
> - An aggregate is a consistency boundary with one root; everything inside agrees at all times, everything outside is referenced by ID.
> - Right-sized for Go: an order and its lines — not a cluster spanning the catalogue.
> - Methods are the only mutation paths; unexported fields and copy-out accessors make illegal states unreachable.
> - Lifecycle transitions are rules, expressed in a table and enforced per cell with sentinel domain errors.
> - Domain events are named as a concept here; their machinery belongs to GO204 and is deliberately not built.
> 


### Recommended videos

- **Aggregate Root Pattern Explained \| Protect Business Rules in DDD** — System by Design, ≈8 min. [youtube.com/watch?v=3nB76T-A5uY](https://www.youtube.com/watch?v=3nB76T-A5uY) — Watch for the order example drawn exactly as this chapter builds it: one public entrance, rules behind it, and a boundary kept deliberately small.
- **Domain-Driven Design (DDD) — The Complete Guide \| Visually Explained** — Nexus Dots, ≈20 min. [youtube.com/watch?v=0c2fj6z6Zso](https://www.youtube.com/watch?v=0c2fj6z6Zso) — Watch 13:34, aggregates and eventual consistency, for why cross-aggregate consistency is a different (and weaker) promise than consistency inside the boundary.
- **#78 Aggregate Root and Repository in DDD. ERP Refactoring in Practice** — Refactoring in Practice, ≈15 min. [youtube.com/watch?v=Ni23zVDT4Rc](https://www.youtube.com/watch?v=Ni23zVDT4Rc) — Watch 4:22 for aggregates communicating by ID in a live refactoring, the reference discipline of this chapter.
