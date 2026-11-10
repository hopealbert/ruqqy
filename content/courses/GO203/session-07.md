## Chapter 7 — Domain modelling I: entities and value objects

**Objectives.** Model money, quantity and order lines as Go types; enforce invariants in constructors; distinguish identity from equality.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory: two kinds of thing

Domain modelling starts with a distinction that decides almost everything else. An **entity** is a thing whose identity persists while its state changes: this specific order, which was a draft yesterday and is placed today, is the same order throughout — if you copied its fields into a fresh struct, you would have a description of it, not it. A **value object** is a thing defined entirely by its values: £12.50 is £12.50 wherever it appears; two of them are interchangeable, and asking "which £12.50 is this?" is nonsense.

Go expresses the distinction without classes. Entities are structs (usually held by pointer) whose identity field never changes and whose state mutates only through methods. Value objects are small structs or named scalar types, treated as immutable, compared by value, and — the crucial move — **constructed through validating constructors** so that illegal values are unrepresentable. A `Quantity` that cannot be zero or negative anywhere in the program is a rule enforced once, at construction, instead of a check repeated (or forgotten) at forty call sites.

That principle — **make illegal states unrepresentable** — is the whole technique. Unexported fields plus a constructor that validates: afterwards, any `Money` value a function receives is known-good by construction, and the type system carries the rule. Compare the before-service, where a price is a bare `float64`: every function touching it must wonder if it is negative, in pounds or pence, rounded or not. The wonder is the cost; value objects delete it.

Why `float64` is wrong for money — not aesthetically, but arithmetically — is the worked example below. Binary floating point cannot represent most decimal fractions exactly; 0.10 has no finite binary expansion, so `float64` stores an approximation, and approximations accumulate visibly in exactly the domain where auditors notice. The industry-standard fix is integer minor units (pence, cents) plus an explicit currency: exact addition, exact comparison, and a currency that cannot be silently mixed.

Immutability in Go is by convention and value semantics: value objects are passed by value, their fields are unexported, and their methods return new values rather than mutating (`Add` returns a `Money`; it does not reach into its receiver). The standard library is welcome here — `fmt`, `errors`, `strings` — per Chapter 4: the domain bans volatile details, not stable infrastructure.

### Worked example 1: the float defect, demonstrated

This program reproduces the before-service's money representation exactly, and then the domain representation that replaces it:

```go
package main

import "fmt"

func main() {
	// Prices held in float64 variables — the way the "before" service
	// stores them, read back from the database.
	a, b := 0.10, 0.20
	fmt.Printf("£0.10 + £0.20 = %.17g (== 0.30? %v)\n", a+b, a+b == 0.30)
	fmt.Printf("3 x £0.10 = %.17g (== 0.30? %v)\n", a*3, a*3 == 0.30)

	// Ten items at £0.10, accumulated the way a handler accumulates a total.
	total := 0.0
	for i := 0; i < 10; i++ {
		total += a
	}
	fmt.Printf("10 x £0.10 accumulated = %.17g (== 1.00? %v)\n", total, total == 1.00)
	fmt.Printf("the same total printed for a customer: £%.2f\n", total)

	// The domain representation the course adopts: integer minor units.
	cents := 0
	for i := 0; i < 10; i++ {
		cents += 10
	}
	fmt.Printf("10 x 10p in integer minor units = %d (== 100? %v)\n", cents, cents == 100)
}
```

Real output:

```text
£0.10 + £0.20 = 0.30000000000000004 (== 0.30? false)
3 x £0.10 = 0.30000000000000004 (== 0.30? false)
10 x £0.10 accumulated = 0.99999999999999989 (== 1.00? false)
the same total printed for a customer: £1.00
10 x 10p in integer minor units = 100 (== 100? true)
```

Line by line: `0.10 + 0.20` is not `0.30`; `0.10 × 3` — the exact computation in the before-service's `lineTotal` — is not `0.30` either. The accumulated total of ten 10p items is **less than a pound** by a hair, while printing as £1.00: the customer sees a correct number that the program does not hold, so any later comparison (`total >= 1.00` for a discount threshold, say) quietly disagrees with the printed receipt. The before-service's own test suite records this defect rather than hiding it:

```text
    main_test.go:16: lineTotal(0.10, 3) = 0.30000000000000004, not 0.30
--- PASS: TestLineTotalFloatDefect (0.00s)
```

(A test that asserts a defect exists is a documentation device, not a quality practice — it existed to make the problem undeniable before this chapter replaced the representation. Do not imitate it in production code; write the test that asserts correct behaviour against the **new** representation.)

### Worked example 2: `Money`, `SKU`, `Quantity`

The domain package, `internal/domain/order`, in full. Note what is absent: no imports beyond the standard library, no database types, no JSON tags — this package has never heard of the outside world.

```go
// Money is a value object: an amount in integer minor units (pence,
// cents) plus its currency. Integer minor units are used because
// float64 cannot represent common prices exactly — see Chapter 7.
type Money struct {
	minor    int64
	currency string
}

// NewMoney validates the currency code. Supported codes are the ones
// the shop trades in; anything else is a programming or data error.
func NewMoney(minor int64, currency string) (Money, error) {
	switch currency {
	case "GBP", "EUR", "USD":
		return Money{minor: minor, currency: currency}, nil
	default:
		return Money{}, fmt.Errorf("unsupported currency %q", currency)
	}
}

// Zero returns the zero amount in the given (already valid) currency.
func Zero(currency string) Money { return Money{currency: currency} }

func (m Money) Minor() int64     { return m.minor }
func (m Money) Currency() string { return m.currency }

// Add combines two amounts of the same currency.
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, fmt.Errorf("%w: %s and %s", ErrCurrencyMismatch, m.currency, other.currency)
	}
	return Money{minor: m.minor + other.minor, currency: m.currency}, nil
}

// Times scales an amount by a quantity.
func (m Money) Times(qty int) Money {
	return Money{minor: m.minor * int64(qty), currency: m.currency}
}

// String renders major units for humans: GBP 1250 minor -> "£12.50".
func (m Money) String() string {
	symbol := map[string]string{"GBP": "£", "EUR": "€", "USD": "$"}[m.currency]
	sign := ""
	abs := m.minor
	if abs < 0 {
		sign, abs = "-", -abs
	}
	return fmt.Sprintf("%s%s%d.%02d", sign, symbol, abs/100, abs%100)
}
```

Design points to absorb: the fields are unexported, so the only `Money` values in existence came through `NewMoney` (or `Zero`) — validity is a construction-time fact, not a call-site hope. `Add` refuses mixed currencies with a sentinel error (`ErrCurrencyMismatch`) wrapped with context, so callers classify with `errors.Is` (Chapter 15 builds the error taxonomy on exactly this). `Times` takes an `int` because it is an internal arithmetic helper; the validated public quantity type is separate:

```go
// SKU identifies a product. It is a value object: two SKUs with the
// same text are the same SKU, and an invalid SKU cannot be built.
type SKU string

// NewSKU enforces the shop's SKU shape: 3–20 characters, upper-case
// letters, digits and dashes (e.g. MUG-001).
func NewSKU(raw string) (SKU, error) {
	if len(raw) < 3 || len(raw) > 20 {
		return "", fmt.Errorf("%w: %q must be 3-20 characters", ErrInvalidSKU, raw)
	}
	for _, r := range raw {
		ok := (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-'
		if !ok {
			return "", fmt.Errorf("%w: %q contains %q", ErrInvalidSKU, raw, r)
		}
	}
	if strings.HasPrefix(raw, "-") || strings.HasSuffix(raw, "-") {
		return "", fmt.Errorf("%w: %q must not start or end with '-'", ErrInvalidSKU, raw)
	}
	return SKU(raw), nil
}

// Quantity is a value object for line quantities: 1 to 10,000.
type Quantity int

func NewQuantity(n int) (Quantity, error) {
	if n < 1 || n > 10000 {
		return 0, fmt.Errorf("%w: %d is outside 1-10000", ErrInvalidQuantity, n)
	}
	return Quantity(n), nil
}
```

`SKU` and `Quantity` are named scalar types — cheap, comparable, and impossible to confuse with a raw `string` or `int` at a call site. Every invariant test is table-driven, in the GO104 style; the domain test run for the finished packages:

```text
$ go test ./internal/domain/...
ok  	orders/internal/domain/order	0.105s
ok  	orders/internal/domain/product	0.041s
```

The invariant tests, in the table-driven style of GO104 — note how each rejected input is a rule stated once, in the constructor's contract:

```go
func TestSKUValidation(t *testing.T) {
	for _, bad := range []string{"", "AB", "mug-001", "MUG 001", "-MUG", "MUG-"} {
		if _, err := NewSKU(bad); err == nil {
			t.Errorf("NewSKU(%q): expected an error", bad)
		}
	}
	if _, err := NewSKU("MUG-001"); err != nil {
		t.Errorf("NewSKU(MUG-001): unexpected error %v", err)
	}
}

func TestQuantityRange(t *testing.T) {
	for _, bad := range []int{0, -1, 10001} {
		if _, err := NewQuantity(bad); err == nil {
			t.Errorf("NewQuantity(%d): expected an error", bad)
		}
	}
}

func TestMoneyRejectsFloatTraps(t *testing.T) {
	tenP, err := NewMoney(10, "GBP")
	if err != nil {
		t.Fatal(err)
	}
	total := Zero("GBP")
	for i := 0; i < 10; i++ {
		total, err = total.Add(tenP)
		if err != nil {
			t.Fatal(err)
		}
	}
	if total.Minor() != 100 {
		t.Fatalf("10 x 10p = %d minor units, want 100", total.Minor())
	}
	if got := total.String(); got != "£1.00" {
		t.Fatalf("String() = %q, want £1.00", got)
	}
}
```

`TestMoneyRejectsFloatTraps` is Worked Example 1's program, reborn as a regression test against the new representation: the float trap is now **unrepresentable**, and the test exists to keep it that way rather than to document a defect (compare the before-service's defect-recording test, which this replaces in spirit).

In your capstone, create the domain package per your Chapter 6 target (`internal/domain/order` or your equivalent).

+ Implement `Money` (integer minor units + currency) with `NewMoney`, `Add`, `Times`, `String`, and `ErrCurrencyMismatch`. Support exactly the currencies your shop trades in.
+ Implement `SKU` and `Quantity` with validating constructors shaped by **your** catalogue's real rules — check the actual data before inventing constraints.
+ Implement `OrderLine` (Chapter 8's `Line`): SKU, quantity, unit price captured at the moment the line is added, with a `Total` method.
+ Write a unit test for **every** invariant: each rejected input, each boundary value, currency mismatch, and the float-trap case (ten 10p lines totalling exactly 100 minor units).


> ***Guided lab.***
>
> 
> The domain package imports nothing outside the standard library — check with `go list -f "{{.Imports}}" ./internal/domain/...` — every constructor rejection has a test, and `go test ./internal/domain/...` is green in well under a second.
> 


### Practice exercises

+ **(core)** A colleague models money as `type Money int64` (minor units, no currency field) "because we only trade in GBP". Write the case for and against; name the future event that would make the currency-less version expensive, and decide.
+ **(core)** Add a `Percentage` value object (0–100, two decimal places of precision) suitable for the discount rule of Chapter 5, with constructor validation and tests. Where in the Chapter 6 design will the discount rule itself live?
+ **(stretch)** Negative money: `NewMoney` currently accepts negative minor units. Decide whether refunds/credits in your domain require them, and either tighten the constructor with a test or document — in the package comment — why negatives are legitimate.

### Common errors and pitfalls

- *Using `float64` "just for display".* The display value must be derived from the exact value at the boundary (as `Money.String` does), never stored or compared as a float upstream of the display.
- **Exported fields on value objects.** One exported field and any caller can construct `Money{minor: -5, currency: "XXX"}` directly, bypassing the constructor — the invariant is gone and nothing fails to compile.
- **Validating at every use instead of at construction.** If a function receives a `Quantity` and re-checks `qty > 0`, the type is not doing its job; either the constructor guarantees it, or the type is a costume over `int`.
- **Modelling value objects as entities.** Giving `Money` an ID, a repository and a lifecycle is the mirror error: identity theatre for something defined by its contents.

### Session summary


> ***Key points.***
>
> 
> - Entities have identity that persists through change; value objects are defined by their contents and are interchangeable.
> - Unexported fields + validating constructors make illegal states unrepresentable: validity becomes a construction-time fact.
> - `float64` cannot represent common prices (0.10 + 0.20 ≠ 0.30, demonstrably); money is integer minor units plus an explicit currency.
> - Value-object methods return new values; mutation belongs to entities, through their methods (Chapter 8).
> - The domain package imports the standard library only — verified with `go list`, not assumed.
> 


### Recommended videos

- **Value Object Pattern Explained \| Defined by Contents, Not Identity** — System by Design, duration not displayed on the video page. [youtube.com/watch?v=l8_bFieW9WM](https://www.youtube.com/watch?v=l8_bFieW9WM) — Watch for equality-by-contents and immutability argued from examples, and the point where a value object that grows an identity turns back into an entity.
- **Domain-Driven Design (DDD) — The Complete Guide \| Visually Explained** — Nexus Dots, ≈20 min. [youtube.com/watch?v=0c2fj6z6Zso](https://www.youtube.com/watch?v=0c2fj6z6Zso) — Watch 12:32, entities and value objects, for the distinction drawn over one online shop end to end.
