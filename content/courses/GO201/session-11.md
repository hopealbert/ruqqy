## Chapter 11 — Safe queries, mapping, contexts, and database errors in Go

**Objectives.** Write injection-safe, context-aware Go queries; map database failures to meaningful application errors; manage rows and nullable data correctly.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Parameter binding is the whole defence — for values

SQL injection happens when user input is pasted into SQL text and the database parses part of it as structure. Binding a value as a parameter removes the possibility: the statement's structure is fixed at prepare time, and the value travels separately, typed, never re-parsed. Every value in every query in this course is bound. Full stop.

The structural exception is **identifiers and keywords**: a sort column, a sort direction, a table name cannot be bound as parameters. The defence there is an **allow-list**: map the user's choice ("price", "name", "created") through a fixed dictionary to a known-safe SQL fragment, and reject anything not in the dictionary. Never interpolate raw input, even "just the column name".

#### Errors are a taxonomy, not a string

A data layer that returns raw driver errors forces every caller to parse strings. Instead, classify once, at the repository boundary:

- **Not found** — `sql.ErrNoRows` from a single-row query, or a `pgx` no-rows equivalent in Chapter 16. Callers render a 404 or an empty state.
- **Conflict** — unique-violation (PostgreSQL SQLSTATE 23505) and foreign-key violation (23503): the request collides with existing facts. Callers render 409-style responses; the constraint **name** (Chapter 3's deliberate naming) says which rule fired.
- **Validation** — check-violation (23514) and not-null violation (23502): the data itself is unacceptable.
- **Transient** — connection failures, deadlocks (40P01), serialisation failures (40001): retry may succeed (Chapter 9's bounded whole-transaction rule).

In Go, classification is done with `errors.Is` / `errors.As`: extract the PostgreSQL error (`*pgconn.PgError` via `errors.As`) and switch on its `Code`, while wrapping with context (`fmt.Errorf("create product: %w", err)`) so the cause survives. The repository then exposes a small vocabulary of sentinel errors or typed errors that the service layer understands. What must never happen: leaking the raw database error — schema names, constraint internals, the rejected row — to an API client. GO202 builds the HTTP side of that rule; here you build the data side.

#### Contexts, deadlines and row discipline

Every database call takes the caller's context. A handler's deadline cancelling mid-query is a feature: the server stops work nobody is waiting for and the connection returns to the pool. Set deliberate per-operation timeouts where the caller has none. Row discipline from Chapter 10 becomes policy now: explicit column lists, `rows.Close()` deferred immediately, `rows.Err()` always checked, and scanning destinations whose types match the schema (money as an exact representation — a decimal type or integer minor units — never a float).

Nullable design also becomes policy: prefer `sql.Null*` types at the boundary and convert to your domain representation immediately (a `*string`, an optional-field struct, or a documented zero value), so NULL semantics do not leak through the whole codebase by accident.

### Worked example: error classification you have already executed

Two verified fragments from this pack's own code. First, the not-found classification from Chapter 10's program — its real output ends with:

```go
err = db.QueryRowContext(ctx, `SELECT id FROM products WHERE sku=$1`, "NOPE").Scan(&p.ID)
fmt.Println("not found is ErrNoRows:", err == sql.ErrNoRows)
```

```text
not found is ErrNoRows: true
```

(In production code the comparison is `errors.Is(err, sql.ErrNoRows)`, which keeps working when the error is wrapped; the direct comparison is shown here because at this point in the program the error is unwrapped.)

Second, a domain sentinel from the order-placement code you will meet in full in Chapter 12 — stock exhaustion is a **business outcome**, so it is classified before any SQL runs it into a constraint:

```go
var ErrInsufficientStock = errors.New("insufficient stock")

if stock < qty {
	return 0, ErrInsufficientStock
}
```

And its verified behaviour, from the executed program: the second purchase attempt against a stock of 1 returns this error and the caller tests it with `errors.Is`:

```text
second order insufficient: true err: insufficient stock
```

For PostgreSQL-raised classifications, the pattern (fragment) is:

```go
// (fragment)
var pgErr *pgconn.PgError
if errors.As(err, &pgErr) {
	switch pgErr.Code {
	case "23505": // unique_violation
		return fmt.Errorf("%w: %s", ErrConflict, pgErr.ConstraintName)
	case "23503": // foreign_key_violation
		return fmt.Errorf("%w: %s", ErrConflict, pgErr.ConstraintName)
	case "23514": // check_violation
		return fmt.Errorf("%w: %s", ErrValidation, pgErr.ConstraintName)
	}
}
```

The constraint name in the wrapped message is for **logs and developers**; the sentinel is what callers branch on.

### Guided lab

1. Refactor the Chapter 10 prototype into a repository package: `products` and `customers`, each with create/get/list, all context-aware, all values bound.
2. Add a list endpoint function with a user-chosen sort column implemented through an allow-list map; write a test proving a hostile sort value is rejected.
3. Implement the error taxonomy: sentinels for not-found, conflict and validation; a classifier using `errors.As` on the PostgreSQL error code; wrap every returned error with the operation name.
4. Add nullable profile fields to customers and map them at the boundary; write tests for the principal error cases (duplicate SKU to conflict, missing customer to not-found, negative price to validation).


> ***Guided lab.***
>
> Expected checkpoint: your tests demonstrate each classification against the real database — duplicate, missing and invalid inputs produce three distinguishable, wrapped errors, and no code path in the package builds SQL by concatenating a value.


### Practice exercises

1. **(Core)** Find the injection: a query builder constructs `"SELECT ... ORDER BY " + sortKey` and `"... WHERE name = '" + name + "'"`. Repair both — one with binding, one with an allow-list — and explain why the repairs differ.
2. **(Core)** Classify five supplied PostgreSQL errors (SQLSTATEs 23505, 23503, 23514, 40001, 40P01) as not-found, conflict, validation or transient, and state the caller behaviour for each.
3. **(Core)** A repository returns `fmt.Errorf("db error")` for everything. List three concrete failures this causes downstream (HTTP mapping, retry logic, debugging) and refactor one path properly.
4. **(Stretch)** Decide and defend: for a product's optional subtitle, do you expose `sql.NullString`, `*string`, or a domain `Optional` type from the repository? Trace the consequences through two callers.

### Deep dive: the classification table, complete

For the capstone's data layer, the full working taxonomy is small enough to print and pin: **23505 unique violation** → conflict, callers may offer the existing record; **23503 foreign key violation** → conflict on insert/update, validation of the reference on the API surface; **23502 not-null** and **23514 check** → validation, the request's data is unacceptable as stated; **40001 serialisation failure** and **40P01 deadlock** → transient, whole-transaction retry within bounds; **08006 / 08003 connection failures** → transient at the infrastructure level, surfaced as unavailability, not as a domain error; **42P01 undefined table** and friends → a deployment defect (migrations not applied), paged to the operators, never shown to users as a 400-anything. Everything else is unclassified: wrap it, log it with its SQLSTATE, and let it fail loudly — an honest unknown beats a confident misclassification.

Two refinements separate a taxonomy from a list. First, classification happens on the **cause**, through any wrapping: `errors.As` walks the chain, so a repository can wrap for context at each layer without breaking the classifier at the boundary. Second, the taxonomy is a product decision as much as a technical one: which conflicts deserve a dedicated user experience ("that email is already registered" — a sentence with account-recovery consequences GO202 will think about carefully) versus a generic problem response is decided with the API design, and the data layer's job is to preserve enough information — sentinel plus constraint name in logs — for either choice to be implemented.

### Extended lab: manufacture every error class

Do not wait for production to introduce you to the taxonomy — summon each class deliberately, in a scratch program, and record what your classifier does with it. (1) Unique violation: insert the keyboard's SKU twice; capture the `PgError`, print its SQLSTATE and constraint name from the code (not from a log you eyeballed). (2) Foreign key violation: place an order item for product 9999. (3) Check violation: a negative price. (4) Not-null violation: a product with no name. (5) A transient: run the placement function's transaction pattern against a second session holding the row lock with a forced deadlock arrangement, or simulate by classifying a hand-built 40P01 error through the same code path — and say, in the lab note, which of the two you did and why the distinction matters for honesty of evidence. For each class, the lab note records: the sentinel or category your classifier produced, and the HTTP-shaped consequence the API layer (GO202) will eventually derive from it.

**Checkpoint:** five summoned errors, five correct classifications, zero classified by matching on the human-readable message text — grep your classifier to prove the message string appears nowhere in it.

### Common errors and pitfalls

- **String-matching error text.** Messages change across versions and locales; SQLSTATE codes and `errors.Is`/`As` are the stable contract.
- *Swallowing `rows.Err()`.* A network drop mid-iteration otherwise looks exactly like "fewer rows than expected".
- **Logging the classified error and also returning the raw one upward "for detail".** Detail belongs in logs (with care); the client contract is the sentinel.

### Session summary

You can keep values injection-proof by binding, identifiers safe by allow-list, classify PostgreSQL failures into a small honest taxonomy with `errors.As` on SQLSTATE, and thread contexts and deadlines through every call. The repository package you built is the shape the rest of the course refines.


> ***Key points.***
>
> 
> - Bind values, allow-list identifiers — there is no third safe way to build a query.
> - Classify once at the boundary: not-found, conflict, validation, transient.
> - Constraint names are developer-facing diagnostics; sentinels are the caller-facing contract.
> 


### Recommended videos

- No new video is assigned for this session; revisit the CodeWithLari build (Chapter 10) and compare how its handlers surface database errors with the taxonomy you implemented here — the difference is this chapter's point.
