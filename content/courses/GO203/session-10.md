## Chapter 10 — Adapters I: HTTP in, PostgreSQL out

**Objectives.** Convert existing Gin handlers into a primary adapter that only translates; convert `pgx` repositories into a driven adapter that only translates.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory: translation, and nothing else

An adapter's job description fits in one sentence: **translate between the port's vocabulary and a technology's vocabulary.** The HTTP adapter translates JSON and status codes into use-case calls and back. The PostgreSQL adapter translates aggregates into rows and back. Neither contains a business rule. This is not an aesthetic preference — it is a **testable claim**, and the tests are specific: an adapter's test suite should be able to change any business rule without a single adapter test noticing, and the domain's suite should pass with every adapter deleted. If a rule change breaks an adapter test, a rule was living in the adapter.

Concretely, translation at the HTTP edge means: request DTOs (structs shaped by the **wire**, with JSON tags) are converted to use-case input; domain results are converted to response DTOs (shaped by the GO202 OpenAPI contract — a fixed external promise that this refactor must leave byte-identical); and errors are converted to the contract's error envelope (Chapter 15 does the taxonomy; this chapter establishes the mechanism). The domain types never acquire JSON tags, and the wire types never enter the application.

At the PostgreSQL edge: rows are scanned into plain values, then rebuilt into domain types **through the validating constructors** where cheap (a stored SKU that fails `NewSKU` is data corruption, and the adapter is the right place to discover it); domain errors replace driver errors at the boundary (`pgx.ErrNoRows` becomes the domain's `ErrNotFound` — pgx never leaks past this package, as Chapter 15 formalises). SQL stays SQL: this course does not apologise for hand-written queries, and mapping is hand-written too. Code generation for mapping was considered and rejected at this codebase's size — the mapping functions are few, they are exactly where translation decisions deserve to be readable, and a generator is one more tool between the reader and the behaviour. That is a size-dependent decision; Chapter 23's audit re-opens it honestly.

### Worked example: the two adapters for order placement

First the driven side — the PostgreSQL adapter's order face:

```go
// Orders is the order-side adapter face over the shared store.
// (Go has no method overloading: app.OrderStore.Save takes an
// *order.Order and app.ProductStore.Save takes a *product.Product,
// so the two faces are separate types over one Store.)
type Orders struct{ S *Store }

var _ app.OrderStore = Orders{}

// Save inserts or replaces an order and its lines.
func (a Orders) Save(ctx context.Context, o *order.Order) error {
	q := a.S.db(ctx)
	_, err := q.Exec(ctx,
		`INSERT INTO go203_a_orders (id, customer, status) VALUES ($1,$2,$3)
		 ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status`,
		o.ID(), o.Customer(), string(o.Status()))
	if err != nil {
		return fmt.Errorf("save order %s: %w", o.ID(), err)
	}
	if _, err := q.Exec(ctx,
		`DELETE FROM go203_a_order_lines WHERE order_id = $1`, o.ID()); err != nil {
		return fmt.Errorf("replace lines of %s: %w", o.ID(), err)
	}
	for _, l := range o.Lines() {
		_, err := q.Exec(ctx,
			`INSERT INTO go203_a_order_lines (order_id, sku, qty, unit_price_minor, currency)
			 VALUES ($1,$2,$3,$4,$5)`,
			o.ID(), l.SKU().String(), l.Quantity().Int(),
			l.UnitPrice().Minor(), l.UnitPrice().Currency())
		if err != nil {
			return fmt.Errorf("save line %s of %s: %w", l.SKU(), o.ID(), err)
		}
	}
	return nil
}

// ByID loads one order. A missing row is translated to the domain's
// ErrNotFound: pgx never leaks past this package.
func (a Orders) ByID(ctx context.Context, id string) (*order.Order, error) {
	q := a.S.db(ctx)
	var customer, status string
	err := q.QueryRow(ctx,
		`SELECT customer, status FROM go203_a_orders WHERE id = $1`, id).
		Scan(&customer, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("order %s: %w", id, order.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("load order %s: %w", id, err)
	}
	lines, err := a.S.loadLines(ctx, id)
	if err != nil {
		return nil, err
	}
	return order.Restore(id, customer, order.Status(status), lines), nil
}
```

(The `Save` listing above is complete: an upsert of the order row, then a delete-and-reinsert of its line rows — the simple, honest way to persist an aggregate whose lines are owned children. `loadLines`, used by `ByID`, is the mirror discipline on the way out:)

```go
func (s *Store) loadLines(ctx context.Context, orderID string) ([]order.Line, error) {
	rows, err := s.db(ctx).Query(ctx,
		`SELECT sku, qty, unit_price_minor, currency FROM go203_a_order_lines
		 WHERE order_id = $1 ORDER BY sku`, orderID)
	if err != nil {
		return nil, fmt.Errorf("load lines of %s: %w", orderID, err)
	}
	defer rows.Close()
	var lines []order.Line
	for rows.Next() {
		var skuRaw, currency string
		var qty int
		var minor int64
		if err := rows.Scan(&skuRaw, &qty, &minor, &currency); err != nil {
			return nil, fmt.Errorf("scan line of %s: %w", orderID, err)
		}
		sku, err := order.NewSKU(skuRaw)
		if err != nil {
			return nil, fmt.Errorf("stored line of %s: %w", orderID, err)
		}
		quantity, err := order.NewQuantity(qty)
		if err != nil {
			return nil, fmt.Errorf("stored line of %s: %w", orderID, err)
		}
		price, err := order.NewMoney(minor, currency)
		if err != nil {
			return nil, fmt.Errorf("stored line of %s: %w", orderID, err)
		}
		lines = append(lines, order.NewLine(sku, quantity, price))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load lines of %s: %w", orderID, err)
	}
	return lines, nil
}
```

Every stored value passes back through its validating constructor, so corrupt rows fail here — at the boundary, in domain vocabulary — rather than as a wrong total three layers up. The product face of the same adapter shows the second translation target, the application's own `ErrProductNotFound`:

```go
// BySKU loads one product, translating a missing row to
// app.ErrProductNotFound.
func (a Products) BySKU(ctx context.Context, sku order.SKU) (*product.Product, error) {
	var name, currency string
	var minor int64
	var stock int
	err := a.S.db(ctx).QueryRow(ctx,
		`SELECT name, price_minor, currency, stock FROM go203_a_products WHERE sku = $1`,
		sku.String()).Scan(&name, &minor, &currency, &stock)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", app.ErrProductNotFound, sku)
	}
	if err != nil {
		return nil, fmt.Errorf("load product %s: %w", sku, err)
	}
	price, err := order.NewMoney(minor, currency)
	if err != nil {
		return nil, fmt.Errorf("stored product %s: %w", sku, err)
	}
	return product.Restore(sku, name, price, stock), nil
}
```

Read the translation seams: values cross into SQL as the domain's own terms (minor units and a currency column — the schema stores `price_minor bigint` and `currency text`, so the storage model now mirrors the domain representation instead of `float8`); the one driver error with domain meaning is translated; every other error is wrapped with operation context and returned for the layers above to classify. No rule appears: `Save` does not ask whether the order **may** be saved. That was decided before the call, by the aggregate and the use case.

Now the driving side — the HTTP adapter's place-order handler and its DTO mapping:

```go
func (s *Server) placeOrder(c *gin.Context) {
	var dto placeOrderDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		s.fail(c, http.StatusBadRequest, "invalid_request",
			"request body is not valid JSON", nil)
		return
	}
	req := app.PlaceOrderRequest{Customer: c.GetString("customer")}
	for _, l := range dto.Lines {
		req.Lines = append(req.Lines, app.LineRequest{SKU: l.SKU, Qty: l.Qty})
	}
	o, err := s.uc.PlaceOrder.Execute(c.Request.Context(), req)
	if err != nil {
		s.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toOrderDTO(o))
}

type orderDTO struct {
	ID         string    `json:"id"`
	Customer   string    `json:"customer"`
	Status     string    `json:"status"`
	TotalText  string    `json:"total"`
	TotalMinor int64     `json:"total_minor"`
	Currency   string    `json:"currency"`
	Lines      []lineDTO `json:"lines"`
}

func toOrderDTO(o *order.Order) orderDTO {
	dto := orderDTO{ID: o.ID(), Customer: o.Customer(), Status: string(o.Status())}
	for _, l := range o.Lines() {
		dto.Lines = append(dto.Lines, lineDTO{
			SKU: l.SKU().String(), Qty: l.Quantity().Int(),
			UnitPriceText: l.UnitPrice().String(),
			UnitMinor:     l.UnitPrice().Minor(), Currency: l.UnitPrice().Currency(),
		})
	}
	if total, err := o.Total(); err == nil {
		dto.TotalText = total.String()
		dto.TotalMinor = total.Minor()
		dto.Currency = total.Currency()
	}
	return dto
}
```

The handler is fifteen lines of translation: bind, convert, call, map errors, serialise. The customer identity comes from the auth middleware's context value (the GO202 hand-off; Chapter 11 wires it), never from the request body — compare the before-service, where the body's `customer` field and the token's identity coexisted without a decision. The DTO carries both the human rendering (`"total": "£33.75"`) and the exact machine values (`total_minor`, `currency`) — the wire shape is the adapter's design choice, made here and only here.

The same order placed against both versions shows what the restructure did to the boundary. Before:

```text
{"id":1,"lines":[{"sku":"MUG-001","qty":2,"unit_price":12.5},{"sku":"TEA-250","qty":1,"unit_price":8.75}],"status":"placed","total":33.75}
```

After:

```text
{"id":"ord-1794261480383582549","customer":"alice@example.com","status":"placed","total":"£33.75","total_minor":3375,"currency":"GBP","lines":[{"sku":"MUG-001","qty":2,"unit_price":"£12.50","unit_price_minor":1250,"currency":"GBP"},{"sku":"TEA-250","qty":1,"unit_price":"£8.75","unit_price_minor":875,"currency":"GBP"}]}
```

Same business fact — 2 mugs and a tea, £33.75 — carried exactly (3375 minor units, no float anywhere on the wire), with storage naming (`created_at`, bare floats) gone from the response.

### Guided lab: move your handlers and repositories

+ Move the capstone's order handlers into the HTTP adapter package. Replace handler-side logic with use-case calls per your Chapter 6 design; DTOs and mapping functions live in the adapter.
+ Move order persistence into the PostgreSQL adapter implementing `OrderStore` from Chapter 9. Translate `pgx.ErrNoRows` (and any unique-violation with domain meaning) at the boundary.
+ After **each** move, run the GO202 API contract tests and the repository integration tests. The contract tests define "no behaviour change"; a failure means the move leaked a decision.
+ Deliberately introduce a rule change in the domain (raise the maximum quantity) and confirm: domain tests notice, adapter tests do not. That asymmetry is the translation-only claim, verified.


> ***Guided lab.***
>
> 
> Both adapters are in place; contract and integration suites are green; and the deliberate rule change touched no adapter test. If a contract test failed and you "fixed" the test, stop — the contract is the GO202 promise and the adapter must conform to it, not the reverse.
> 


### Practice exercises

+ **(core)** The adapter's `loadLines` validates stored values through the domain constructors. A legacy row contains SKU `"mug-001"` (lowercase, written by an older system). Trace what happens on read, decide whether the adapter should repair, reject, or tolerate it, and defend the decision in the migration log.
+ **(core)** Write the mapping for a `CancelOrder` response and a "get product" response from the reference DTO patterns. Note every place where the wire wants something the domain does not have (a display string, a count) and state which side of the boundary computes it.
+ **(stretch)** Measure the mapping cost: count the hand-written mapping functions in your two adapters and the lines they occupy. Keep the number for Chapter 23's audit, with a note on which mappings a generator would actually have eliminated versus merely hidden.

### Common errors and pitfalls

- **Rules drifting into adapters "temporarily".** A stock check in the repository because it was one SQL query away is how Chapter 5's handler happened. The adapter is where rules go to be lost; refuse the shortcut.
- **Domain types with JSON tags.** The moment `Order` grows a `json:"..."` tag, the wire owns the domain. DTOs are cheap; unpicking that coupling is not.
- **Leaking driver errors upward.** Returning raw `pgx` errors forces every caller to know pgx. Translate what has domain meaning; wrap the rest opaquely (Chapter 15 completes this).
- **Regenerating the contract to fit the refactor.** The OpenAPI contract is external and fixed. If the adapter cannot produce it, the adapter is wrong.

### Session summary


> ***Key points.***
>
> 
> - An adapter translates and nothing else — a claim testable by changing a rule and watching adapter tests stay silent.
> - HTTP edge: DTOs shaped by the wire, mapping by hand, status and envelope owned by the adapter; domain types carry no JSON tags.
> - PostgreSQL edge: rows rebuilt through validating constructors; driver errors with domain meaning translated at the boundary; money stored as minor units + currency.
> - The GO202 OpenAPI contract is a fixed promise: the refactor conforms to it, verified by its contract tests after every move.
> 


### Recommended videos

- **Hexagonal Architecture — Episode 2 — Ports & Adapters** — Valentina Jemuovic (Optivem), duration not displayed on the video page. [youtube.com/watch?v=bw7So5GMkyg](https://www.youtube.com/watch?app=desktop&v=bw7So5GMkyg) — Watch for how thin an adapter stays when the port was declared by the consumer: translation code and nothing else.
- **Your Domain Shouldn't Know What HTTP Is** — ArjanCodes, ≈25 min. [youtube.com/watch?v=FXwBWS4qDAA](https://www.youtube.com/watch?v=FXwBWS4qDAA) — Watch 24:36, the translation-only adapter, for the end state of this chapter in another stack: the framework appears in exactly one package.
