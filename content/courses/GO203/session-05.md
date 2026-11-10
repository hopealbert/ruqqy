## Chapter 5 — The layered starting shape — and where it leaks

**Objectives.** Describe the handler → service → repository shape precisely as it exists in the capstone; recognise pass-through layers and anaemic domain models; decide when plain layering is sufficient.

**Time budget.** About 2 hours: 45 minutes theory, 75 minutes hands-on.

### Theory: layering is a good start and a common stopping point

Most Go services the learner has met — including the capstone as GO106–GO202 built it — settle into three layers. A request arrives at a **handler**, which parses and validates the transport shape; it calls a **service**, which is supposed to hold the business logic; the service calls a **repository**, which runs the SQL. Data flows down as parameters and back up as structs. This shape is not wrong. For many services it is the right amount of structure, and it is certainly better than handlers doing everything — it at least gives rules a candidate home and SQL a single neighbourhood.

But layering as commonly practised leaks in four canonical places. Learn to spot them on sight, because each one quietly refunds the benefit the layers were bought for:

+ **SQL types surfacing in responses.** The struct the repository scans into is the struct the handler serialises. Column names become JSON field names; a schema change becomes an API change; clients learn your table layout. (Seen in the capstone: `unit_price`, `created_at`.)
+ **Business rules living in handlers.** A rule is placed wherever the code happened to be when it was written — inside a handler, between a JSON bind and a SQL call. Rules in handlers cannot be reused by a second transport, cannot be unit-tested without HTTP plumbing, and are invisible to anyone reading "the service layer" for the system's behaviour.
+ **Repositories as unstructured query bags.** A repository that grows a method per screen, per report, per caller whim — thirty methods, no aggregate in sight — is not a boundary; it is a shared SQL attic. Callers rummage; nobody can say what the persistence contract **is**.
+ **Services that only forward.** A service method that calls exactly one repository method with the same arguments and returns its result adds a hop and no judgement. Pass-through layers are the tell-tale of layering done by template rather than by decision — and, mirrored, of an **anaemic domain model**: structs that are pure data bags while every rule about them lives somewhere else.

The honest cost ledger of layering cuts both ways. Costs, paid now: indirection (a reader follows three hops to find a rule), mapping code between layer-shaped structs, more files. Benefits, collected later: one home per rule, SQL in one place, a service layer testable without HTTP. The ledger balances in layering's favour when the service has real rules and a real change rate — and against it for honest CRUD, where there are few rules to home. Deciding **which service you have** is the skill; Chapter 23 formalises it.

### Worked example: tracing `POST /orders` through the before-service

Here is the before-service's order placement, in full. It is a layered service's handler that has absorbed the other two layers — the trace that follows is the lab's method applied to the reference code:

```go
// placeOrder does everything in one function: parse the request, read
// products, check stock (a business rule), apply the bulk discount
// (another business rule), write three tables, build the response.
// This is the "before" picture Sessions 5 and 10 take apart.
func placeOrder(c *gin.Context) {
	var req placeOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request: " + err.Error()})
		return
	}
	if len(req.Lines) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order must contain at least one line"})
		return
	}
	ctx := c.Request.Context()
	tx, err := DB.Begin(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback(ctx)

	var total float64
	lines := make([]OrderLine, 0, len(req.Lines))
	for _, l := range req.Lines {
		var p Product
		err := tx.QueryRow(ctx,
			`SELECT id, sku, name, price, stock FROM go203_products WHERE sku = $1`,
			l.SKU).Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unknown sku %q", l.SKU)})
			return
		}
		if p.Stock < l.Qty {
			c.JSON(http.StatusConflict, gin.H{
				"error": fmt.Sprintf("insufficient stock for %s: have %d, need %d", l.SKU, p.Stock, l.Qty)})
			return
		}
		total += lineTotal(p.Price, l.Qty)
		lines = append(lines, OrderLine{SKU: l.SKU, Qty: l.Qty, UnitPrice: p.Price})
		if _, err := tx.Exec(ctx,
			`UPDATE go203_products SET stock = stock - $1 WHERE sku = $2`, l.Qty, l.SKU); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	// Business rule, living in a handler: orders of £100 or more get 5% off.
	if total >= 100 {
		total = total * 0.95
	}
	var orderID int
	err = tx.QueryRow(ctx,
		`INSERT INTO go203_orders (customer, status, total) VALUES ($1, 'placed', $2) RETURNING id`,
		c.GetString("customer"), total).Scan(&orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	for _, l := range lines {
		if _, err := tx.Exec(ctx,
			`INSERT INTO go203_order_lines (order_id, sku, qty, unit_price) VALUES ($1,$2,$3,$4)`,
			orderID, l.SKU, l.Qty, l.UnitPrice); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("order %d placed for %s, total %.2f", orderID, c.GetString("customer"), total)
	c.JSON(http.StatusCreated, gin.H{
		"id": orderID, "status": "placed", "total": total, "lines": lines,
	})
}
```

Now the rule-placement table — every rule this request encounters, and where it lives:


| **Rule** | **Lives in** | **Consequence of the placement** |
| --- | --- | --- |
| Request body must be valid JSON with lines | handler (bind) | Correct home — this is a transport concern. |
| An order must contain at least one line | handler | A business rule. A CLI or a message consumer placing orders would not know it exists. |
| Every SKU must exist in the catalogue | a SQL scan error, reinterpreted | The rule is enforced by accident of storage; its error says "unknown sku" only because the scan failed. |
| Stock must cover every line | handler, mid-transaction | Policy, stranded between two SQL statements; untestable without HTTP and a database. |
| Orders of £100 or more get 5% off | handler, after the loop | Invisible in any "pricing" place; a reader of the service layer would swear no discount exists. |
| Money is summed correctly | `float64` arithmetic | Not enforced at all — Chapter 7 shows 0.10 × 3 ≠ 0.30 in this representation. |
| The writes are atomic | the handler opens the transaction | Transaction ownership sits with whichever layer happened to need it — Chapter 17 deliberate-ises this. |


And the leaks, verbatim from the code above: `err.Error()` is written straight into responses (a pgx error would carry driver and SQL detail to the client — Chapter 15 forbids this, and GO202's security requirements already did); a storage struct (`Product`, `OrderLine` from `model.go`) **is** the response body; `log.Printf` fires mid-handler because there is no logging boundary (Chapter 16). None of this is carelessness — it is what a codebase looks like when each feature landed where it was easiest at the time. The restructure is simply the decision to give each concern its home, once, and then keep it there.

The model file deserves its own look, because it is where the "storage struct is the wire struct" leak is **defined**:

```go
// Product mirrors the go203_products table. Price is a float64 because
// that is how the GO201 schema grew; Session 7 of GO203 shows the cost.
type Product struct {
	ID    int     `json:"id"`
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// Order mirrors go203_orders. The JSON shape leaks storage naming
// (unit_price, created_at) straight to API clients.
type Order struct {
	ID        int         `json:"id"`
	Customer  string      `json:"customer"`
	Status    string      `json:"status"`
	Total     float64     `json:"total"`
	Lines     []OrderLine `json:"lines"`
	CreatedAt time.Time   `json:"created_at"`
}

type OrderLine struct {
	SKU       string  `json:"sku"`
	Qty       int     `json:"qty"`
	UnitPrice float64 `json:"unit_price"`
}
```

One struct, three jobs: the pgx scan target, the program's idea of a product, and the client's JSON. Each job changes for different reasons — a renamed column, a new rule, a contract revision — and every change touches the other two jobs' concerns. The comments in the file already know it ("The JSON shape leaks storage naming straight to API clients"): leaks like this are rarely unknown to the team; they are **unpriced**. The trace's job is to price them.

### Guided lab: trace one request in your capstone

+ Choose `POST /orders` (or your capstone's richest write endpoint). Trace it end to end: every function it passes through, in order, with file and function names.
+ Catalogue every business rule encountered on the path — including rules enforced implicitly (a SQL constraint, a scan failure, a default value). Rules enforced by accident count double; they are the ones nobody knows about.
+ Build the rule-placement table (rule / lives in / consequence), and mark each rule: **right home**, **wrong home**, or **no home** (enforced by accident or not at all).
+ Note every leak: internal error text reaching a response, a storage struct serialised directly, a log line inside business logic.


> ***Guided lab.***
>
> 
> Your trace document names functions, not layers-in-the-abstract, and your table has at least one rule in each of "wrong home" and "no home". A trace that finds nothing misplaced has not looked at the discount-rule-shaped things hiding between the SQL statements.
> 


### Practice exercises

+ **(core)** Write the pass-through test: pick three methods in your capstone's service layer. For each, state what judgement it adds beyond the repository call it wraps — validation, a rule, a transaction, a translation — or mark it as a pure forward. Pure forwards are layering theatre; note what removing them would cost.
+ **(core)** Find your capstone's own discount-rule: one business rule that lives in a handler, a migration, or a SQL string rather than in code a reader would search for it in. Write where it should live in the Chapter 6 target structure, and what test would prove the move.
+ **(stretch)** Argue the other side: describe a real service (yours or one you know) where the three-layer shape with its small leaks is **sufficient**, and the full restructure of this course would not pay. Name the property — rule count, change rate, lifespan — that decides it.

### Common errors and pitfalls

- **Counting layers instead of tracing rules.** A service can have four layers and every rule still in the handlers. The layer diagram is a claim; the trace is the evidence.
- **Missing implicit rules.** "SKU must exist" enforced by a failing scan, "quantity must be positive" enforced by a database check constraint — implicit rules are still rules, and they belong in the table.
- **Treating the anaemic model as a style choice.** Data-bag structs plus rules-in-services is how the leaks happen. Chapter 8 builds the alternative: objects that enforce their own invariants.
- **Fixing leaks during the trace.** The lab produces a table, not a refactor. Chapter 6 designs the destination first; moving rules before the design exists just relocates the mess.

### Session summary


> ***Key points.***
>
> 
> - The handler → service → repository shape is a sound starting point, and leaks in four canonical places: SQL types in responses, rules in handlers, query-bag repositories, pass-through services over anaemic models.
> - The before-service's `placeOrder` holds transport, policy, storage and logging in one function; the rule-placement table makes each misplacement explicit and costed.
> - Error text passed straight to clients (`err.Error()` in responses) is both a leak and a security defect.
> - Layering is sufficient for honest CRUD; the trace tells you whether your service is honest CRUD or a rules engine in denial.
> 


### Recommended videos

- **Your Domain Shouldn't Know What HTTP Is** — ArjanCodes, ≈25 min. [youtube.com/watch?v=FXwBWS4qDAA](https://www.youtube.com/watch?v=FXwBWS4qDAA) — Watch the opening refactor: the same leak pattern in another codebase, and the moment the handler stops knowing business rules.
- **Clean Code — Uncle Bob / Lesson 5** — Robert C. Martin (Coding Better World Together), ≈2 h 5 min. [youtube.com/watch?v=sn0aFEMVTpA](https://www.youtube.com/watch?v=sn0aFEMVTpA) — Watch 1:15:14, "the web is a delivery mechanism": the handler is a delivery detail, and treating it as the system's centre is the original misplacement.
