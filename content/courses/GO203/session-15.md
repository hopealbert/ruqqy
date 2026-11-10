## Chapter 15 — Error boundaries between layers

**Objectives.** Classify the service's errors by layer; translate infrastructure errors at adapter edges; keep API error responses stable while internals change.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: three families, three owners, one direction of translation

Every error in the service belongs to one of three families, and the families have different owners, different audiences and different rules.


| **Family** | **Meaning** | **Owner** | **Examples** |
| --- | --- | --- | --- |
| Domain | Expected, meaningful failures of business rules. Part of the model's vocabulary; callers act on them. | The domain package | `ErrEmptyOrder`, `ErrInsufficientStock`, `ErrInvalidTransition`, `ErrNotFound` |
| Infrastructure | The world failed: driver errors, timeouts, connection loss, constraint violations with no domain meaning. | The adapter that met it | pgx errors, Redis connection refused, disk full |
| Transport | The request itself was malformed: bad JSON, failed validation, missing auth. | The driving adapter | Unparseable body, unknown token, wrong content type |


Translation rules follow from ownership:

+ **Adapters translate on the way in.** Where an infrastructure error **has** a domain meaning, the adapter converts it — `pgx.ErrNoRows` becomes `ErrNotFound` inside the PostgreSQL adapter, and pgx is never heard of again. Where it has no domain meaning, the adapter wraps it with operation context and it travels upward as an **opaque internal error**: the application may add context ("place order: …") but must not re-classify what it does not understand.
+ **Wrapping preserves identity.** Every layer wraps with `fmt.Errorf("...: %w", err)`, adding **its own** context and never swallowing the cause, so `errors.Is`/`errors.As` keep working from the boundary that finally classifies. A layer that formats with `%v` or returns a fresh error has cut the chain and made classification guesswork.
+ **Status codes live in the HTTP adapter only.** A domain that knows about 404 is leaking: 404 is a transport's opinion about `ErrNotFound` (a message consumer's opinion might be "dead-letter and alert"). The mapping table — domain error → status + envelope code — is written once, in the adapter, and is a contract artefact.
+ **Nothing internal crosses to the client.** SQL text, table names, driver messages, file paths: these are debugging gold and an attacker's reconnaissance (GO202's security requirements said so first). The client receives a stable code and a human message written for clients; the detail goes to the log, once, at the boundary (Chapter 16).

The before-service violates every rule in one file, as Chapter 5's trace showed: `err.Error()` written straight into responses (raw driver text to clients), a scan failure **reinterpreted** as "unknown SKU" (classification by accident), status codes chosen mid-transaction inside business logic. This chapter's refactor is the systematic repair.

### Worked example: the taxonomy applied to order placement

Follow one failure through the finished code — a customer orders 99 teas with 3 in stock.

In the domain's neighbouring aggregate, the rule fires in its own vocabulary (Chapter 8/21): `product.ErrInsufficientStock`, wrapped with the facts — "insufficient stock: TEA-250 has 3, need 99". The application service adds use-case context without re-classifying:

```go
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
	// ... reservations and the order save ...
})
if err != nil {
	return nil, fmt.Errorf("place order: %w", err)
}
```

The chain reads `place order: insufficient stock: TEA-250 has 3, need 99` — each layer's context present, the sentinel intact at the bottom, `errors.Is(err, product.ErrInsufficientStock)` true at the top. The HTTP adapter's mapping — the single place status codes exist:

```go
// writeError maps an application/domain error onto the envelope.
func (s *Server) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, order.ErrNotFound):
		s.fail(c, http.StatusNotFound, "not_found", "order not found", nil)
	case errors.Is(err, product.ErrInsufficientStock):
		s.fail(c, http.StatusConflict, "insufficient_stock",
			"insufficient stock for one or more lines", nil)
	case errors.Is(err, order.ErrEmptyOrder):
		s.fail(c, http.StatusBadRequest, "empty_order",
			"order must contain at least one line", nil)
	case errors.Is(err, order.ErrInvalidTransition):
		s.fail(c, http.StatusConflict, "invalid_state",
			"the order cannot change state that way", nil)
	case errors.Is(err, order.ErrInvalidSKU), errors.Is(err, order.ErrInvalidQuantity):
		s.fail(c, http.StatusBadRequest, "invalid_request",
			"a line has an invalid SKU or quantity", nil)
	case errors.Is(err, app.ErrProductNotFound):
		s.fail(c, http.StatusBadRequest, "unknown_product",
			"a line names a product the shop does not sell", nil)
	default:
		s.fail(c, http.StatusInternalServerError, "internal", "internal error", err)
	}
}
```

Study the decisions embedded here. Client messages are **authored**, not forwarded: the client learns "insufficient stock for one or more lines" (enough to act) but not the stock count or the SKU list (the shop's operational detail). Domain rejections are passed to `fail` with a nil error — they are expected outcomes, not failures to log at Error level (Chapter 16's rule); the `default` branch alone receives the real error, logs it once inside `fail`, and answers with the opaque `internal`. And the mapping is exhaustive-by-construction: any new domain error that nobody maps falls into `internal`, which is wrong loudly (a 500 in tests) rather than wrong silently.

The contract test for the envelope — six scenario cases, each also scanning its message for leaked internals (`pgx`, `sql`, `go203`, `SELECT`):

```text
--- PASS: TestPlaceOrderContract (0.01s)
--- PASS: TestErrorEnvelopeContract (0.00s)
    --- PASS: TestErrorEnvelopeContract/no_token (0.00s)
    --- PASS: TestErrorEnvelopeContract/empty_order (0.00s)
    --- PASS: TestErrorEnvelopeContract/bad_sku (0.00s)
    --- PASS: TestErrorEnvelopeContract/unknown_product (0.00s)
    --- PASS: TestErrorEnvelopeContract/insufficient_stock (0.00s)
    --- PASS: TestErrorEnvelopeContract/missing_order (0.00s)
ok  	orders/internal/adapters/httpapi	0.116s
```

### Guided lab: refactor your error paths

+ Build your error taxonomy table (family / owner / translation rule / one real example from your capstone) and file it in the capstone docs.
+ PostgreSQL adapter: translate every driver error that has domain meaning; wrap the rest with operation context. Grep the adapter's returns to confirm no raw driver error escapes unwrapped.
+ Application services: add context with `%w` at each step; delete any place that string-matches an error message to decide behaviour (that is what sentinels are for).
+ HTTP adapter: write the single mapping function onto your GO202 envelope; author client messages; route the default case to a logged, opaque 500.
+ Prove stability: capture your API's error responses for the six canonical failures **before** the refactor (from git stash or the GO202 contract fixtures) and diff them against after. The diff must be empty.


> ***Guided lab.***
>
> 
> The taxonomy table is filed, the before/after error-response diff is empty, and a leak scan over the error-path tests finds no driver, SQL or schema vocabulary in any client-facing message.
> 


### Practice exercises

+ **(core)** A unique-violation from PostgreSQL (duplicate SKU on product create) currently surfaces as a 500. Give it its full treatment: does it have domain meaning? If so, name the domain error, the translating adapter code, the status and envelope code, and the client message. If not, defend the 500.
+ **(core)** Find one place in your capstone where an error is logged **and** returned. Decide, by Chapter 16's rule (the handler of the error logs it), which of the two should survive, and note the change for next session.
+ **(stretch)** Design the taxonomy's extension for a second transport: the same `PlaceOrder` use case exposed over a message queue. Which parts of this chapter's machinery carry over unchanged, and what replaces the status-code mapping table?

### Common errors and pitfalls

- **Classification by string matching.** `strings.Contains(err.Error(), "no rows")` breaks the first time a driver rewords a message. Sentinels and `errors.Is` exist precisely so identity survives wrapping.
- **Re-classifying upward.** An application service that converts an adapter's opaque failure into a domain error "to be helpful" invents meaning it cannot have. Context yes; reclassification no.
- **Helpful client messages with operational detail.** "Only 3 left in warehouse B" helps exactly one audience, and it is not the customer. Author messages for the client; log the facts for the operator.
- **A default case that leaks.** The unmapped-error branch is where tired code writes `err.Error()` into the response "temporarily". It is the most important branch to get right, because it catches everything nobody foresaw.

### Session summary


> ***Key points.***
>
> 
> - Three error families — domain, infrastructure, transport — each with one owner and its own rules.
> - Adapters translate infrastructure errors into domain vocabulary where meaning exists; otherwise the error travels wrapped and opaque, classified once, at the boundary that handles it.
> - `errors.Is` must survive every layer: wrap with `%w`, add context, never re-classify upward.
> - Status codes and client messages are authored in the HTTP adapter only; the domain has never heard of a 404.
> - API error stability is proven by a before/after diff and a leak scan — the GO202 contract does not move while internals are rebuilt.
> 


### Recommended videos

- **Your Domain Shouldn't Know What HTTP Is** — ArjanCodes, ≈25 min. [youtube.com/watch?v=FXwBWS4qDAA](https://www.youtube.com/watch?v=FXwBWS4qDAA) — Watch 9:39, domain errors introduced as their own vocabulary, for the moment a refactor gives failures names the transport cannot invent.
- **Learn Go #2: values, structs, methods, errors as values** — Zero to Hero series, ≈10 min. [youtube.com/watch?v=e2EgWQjF1mQ](https://www.youtube.com/watch?v=e2EgWQjF1mQ) — Watch 3:46–6:45 for why a bare `fmt.Errorf` string cannot be inspected by callers, and how an `Unwrap` method makes `errors.Is`/`errors.As` work — the mechanical foundation of this chapter's taxonomy.
