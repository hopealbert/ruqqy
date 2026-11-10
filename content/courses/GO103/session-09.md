## Chapter 9 — Sentinel errors and custom error types

**Objectives.** By the end of this session you can: define sentinel errors
and document them as the API contract they are; recognise when a
sentinel is the wrong tool and a data-carrying error type is required;
build a custom error type whose `Unwrap` ties it to its sentinel; and
aggregate independent failures with `errors.Join`, knowing how `Is` and
`As` traverse the result.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Sentinels: named conditions, published on purpose

A **sentinel** is a package-level error value standing for one named
condition:

```go
var ErrNotFound = errors.New("not found")
```
**(fragment)**

The value's identity is the point: callers test classification with
`errors.Is(err, ErrNotFound)`, not by reading messages. And note what a
sentinel **is** in API terms — a promise. The day another package writes
`errors.Is(err, yourpkg.ErrNotFound)`, that variable is load-bearing
for them: renaming it, removing it, or letting a code path stop
returning it are breaking changes. So the duties are: `Err` prefix,
declared in the package that owns the condition, one line of
documentation each stating **when the error is returned** (not what its
message says). And the restraint: create a sentinel for every condition
a caller might legitimately branch on — and for nothing else. Three
well-chosen sentinels is a vocabulary; twelve is a changelog published
as API.

#### When the sentinel is the wrong tool

A sentinel carries identity and nothing else — no data. The moment a
caller needs **which** field failed, **which** ID was missing, or **how far**
over a limit the attempt went, a bare sentinel cannot answer, and
encoding the answer in the message string just re-invents string
matching with extra steps. That is the custom error type's job:

```go
type ValidationError struct {
	Field   string
	Problem string
}
func (e *ValidationError) Error() string { ... }
```
**(fragment)**

A struct with fields, an `Error()` method, and — the move that keeps
the two tools cooperating — an `Unwrap()` method returning the
category sentinel:

```go
func (e *ValidationError) Unwrap() error { return ErrInvalidInput }
```
**(fragment)**

Now one value serves both questions from Chapter 8: `errors.Is(err,
ErrInvalidInput)` classifies it, and `errors.As` extracts the
`*ValidationError` with its fields. Rich type **unwraps to** its
sentinel: that pattern is this chapter's workhorse, and the project's
frozen taxonomy (Chapter 10, and the Project Brief) is built from it.
Worked Example 2 shows the same shape carrying numbers a caller
computes with — identity for branching, data for acting.

A note on receivers: error types almost always implement `error` on the
**pointer** receiver, and are returned as pointers — because
`errors.As(err, &ve)` needs an addressable target type to extract, and
because a struct copied by value through a chain is a struct whose
fields can diverge from the original. Consistency with Chapter 5's
discipline: if the type has identity, it travels by pointer.

#### errors.Join: many failures, one value

Validation, imports, batch operations: sometimes several things fail
independently and reporting only the first is a disservice.
`errors.Join(errs...)` (Go 1.20+) returns one error holding them all:
its message is the members' messages separated by newlines, and both
`Is` and `As` traverse **every** member's chain, because a joined error
unwraps to a slice (`Unwrap() []error`) — a tree, not a list. Join
discards nils, and joining zero non-nil errors returns nil, which makes
the accumulate-then-join pattern clean:

```go
var errs []error
for _, item := range items {
	if err := check(item); err != nil {
		errs = append(errs, err)
	}
}
return errors.Join(errs...)
```
**(fragment)**

Join is for **siblings**, not sequences: never join a cause with its own
wrapper — chains are `%w`'s shape, forests are Join's. Worked Example 1
joins two rich validation errors and then demonstrates the traversal:
`Is` finds the shared sentinel through the tree, and `As` finds the
**first** matching rich type — one more fact worth fixing now: `As`
returns the first match in traversal order, so joined rich errors of
the same type are individually reachable only by walking the tree
yourself; design joined types accordingly (Example 1's
`ValidationError` carries a `Problems` list precisely so one value can
hold several findings).

### Worked example 1 — a package vocabulary, joined

```go
// Chapter 9, Example 1: a package error vocabulary — sentinels for
// identity, a typed error for data, errors.Join for many failures.
package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
)

// ValidationError carries every problem found in one input.
type ValidationError struct {
	Problems []string // each is "field: problem"
}

func (e *ValidationError) Error() string {
	return "invalid input: " + strings.Join(e.Problems, "; ")
}

// Unwrap ties the type to the sentinel: Is finds ErrInvalidInput,
// As finds the *ValidationError and its data.
func (e *ValidationError) Unwrap() error { return ErrInvalidInput }

// validateTask checks all fields and joins the per-field failures,
// so the user fixes everything in one pass.
func validateTask(title string, priority int) error {
	var errs []error
	if strings.TrimSpace(title) == "" {
		errs = append(errs, &ValidationError{Problems: []string{"title: must not be empty"}})
	}
	if priority < 1 || priority > 5 {
		errs = append(errs, &ValidationError{Problems: []string{"priority: must be between 1 and 5"}})
	}
	return errors.Join(errs...)
}

func main() {
	err := validateTask("", 9)
	fmt.Println("message:", err)
	fmt.Println("Is ErrInvalidInput:", errors.Is(err, ErrInvalidInput))
	fmt.Println("Is ErrNotFound:", errors.Is(err, ErrNotFound))

	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Println("first ValidationError found by As:", ve.Problems)
	}
}
```

Output:

```
message: invalid input: title: must not be empty
invalid input: priority: must be between 1 and 5
Is ErrInvalidInput: true
Is ErrNotFound: false
first ValidationError found by As: [title: must not be empty]
```

Now the reading. The joined message prints its members on separate
lines — the `message:` line flows into a second line because Join
separates members with newlines, which is also why a joined error looks
unusual in a one-line log (a real ergonomic footnote for Chapter 24's
polish). `Is ErrInvalidInput: true` was earned twice over: each member
unwraps to the sentinel, so the tree matches through either branch.
`Is ErrNotFound: false` matters just as much — a vocabulary whose checks
also return false correctly is a classification system, not a pile of
trues. And `As` delivered the first `*ValidationError` with its
`Problems` — data, for the caller who renders field-level messages.

### Worked example 2 — when the caller needs numbers

```go
// Chapter 9, Example 2: when the caller needs numbers, not just identity,
// the error type carries them. errors.As is the extraction mechanism.
package main

import (
	"errors"
	"fmt"
)

var ErrQuotaExceeded = errors.New("quota exceeded")

// QuotaError carries the figures a caller needs to act (retry later,
// ask for a bigger plan) — data a sentinel cannot express.
type QuotaError struct {
	Limit int
	Got   int
}

func (e *QuotaError) Error() string {
	return fmt.Sprintf("quota exceeded: limit %d, attempted %d", e.Limit, e.Got)
}

func (e *QuotaError) Unwrap() error { return ErrQuotaExceeded }

func addBatch(current, limit, adding int) error {
	if current+adding > limit {
		return &QuotaError{Limit: limit, Got: current + adding}
	}
	return nil
}

func main() {
	err := addBatch(48, 50, 5)
	fmt.Println("Is quota:", errors.Is(err, ErrQuotaExceeded))

	var qe *QuotaError
	if errors.As(err, &qe) {
		fmt.Printf("caller can compute headroom: %d slots free\n", qe.Limit-(qe.Got-5))
	}
}
```

Output:

```
Is quota: true
caller can compute headroom: 2 slots free
```

The headroom computation is the whole argument. The caller did not
parse `limit 50, attempted 53` out of a message string; it read two
ints and did arithmetic. Any error detail a caller might **compute**
with — counts, offsets, IDs, retry delays — belongs in fields, for the
same reason data anywhere else belongs in fields. The sentinel still
does the branching (`Is quota` could gate a "plan limit" UI state);
the type does the informing.

### Guided lab — the project's error vocabulary

Give your task manager its documented vocabulary, exactly as the
project will freeze it in Week 4:

1. Sentinels in the store/domain package: `ErrNotFound`,
   `ErrDuplicate`, `ErrInvalidInput` — each with a one-line doc comment
   stating when it is returned.
2. A `ValidationError` type carrying the field name and the problem,
   unwrapping to `ErrInvalidInput`; validation of a whole input
   accumulates one `ValidationError` per bad field and Joins them.
3. Update the callers: classification by `Is`, details by `As`.


> ***Guided lab.***
>
> 
>   `grep` finds no `strings.Contains` (or any comparison) applied to
>   error text anywhere in the repository, and a validation run against
>   an input with three bad fields reports all three in one pass.
> 


### Practice exercises

1. **(core)** Define a sentinel for one condition and a function that
   returns it wrapped once; show `errors.Is` succeeding and plain `==`
   failing on the same value, with the reason in a comment.
2. **(core)** Build a typed error with two data fields and an `Unwrap`
   to its sentinel; extract it with `errors.As` through one layer of
   `%w` wrapping and print the fields.
3. **(core)** Write a validator that collects every problem in an input
   (at least three independent checks) and returns them as one joined
   error; print the joined message and one `Is` verdict per check.
4. **(stretch)** Prove the traversal claim: join two chains that each
   wrap different sentinels at depth, and show `Is`/`As` finding
   targets in **both** branches of the joined tree.

### Common errors and pitfalls

- **String comparison for classification.** It worked in your first
  program and will betray you at the first wrap. `errors.Is` is the
  comparison; the message is for humans.
- **Sentinel sprawl.** Every exported sentinel is a promise your package
  must keep forever. Classify conditions callers branch on; let the
  rest ride as wrapped unexported causes.
- *An `As` target of the wrong shape.* `errors.As` panics on a
  non-pointer or a pointer to a non-error type. It is the one panicking
  API in this week, and the panic is intentional — fix the call, never
  recover from it.
- **Joining a chain.** Join siblings; `%w` causes. A join containing a
  wrapper of another member double-counts the failure in both message
  and matching.
- **Error types on value receivers, returned by value.** They defeat
  `As` extraction patterns and invite divergent copies. Pointer
  receiver, pointer returns — for error types, make it a reflex.


> ***Watch out.***
>
> 
>   Documenting a sentinel means writing **when it is returned**, not
>   restating its message. "ErrNotFound is returned when no task exists
>   with the given ID" is a contract a caller can code against;
>   "ErrNotFound is the not found error" is a caption.
> 


### Summary

Sentinels name the conditions callers branch on — few, documented,
stable. Custom error types carry the data sentinels cannot, and their
`Unwrap` to the category sentinel lets one value serve classification
and detail alike. `errors.Join` aggregates sibling failures into a tree
that `Is` and `As` still traverse fully. Next session: the discipline
that governs all of it across package boundaries.


> ***Key points.***
>
> 
>   - Sentinel = one exported value per branch-worthy condition, each
>     documented with when it is returned.
>   - Rich type + `Unwrap() → sentinel` is the vocabulary's workhorse.
>   - `errors.As` extracts data; it returns the **first** match in a
>     joined tree.
>   - Join siblings only; zero non-nil members join to `nil`.
>   - Error types: pointer receivers, returned as pointers.
> 


### Recommended videos

- **Learn Go #2: values, structs, methods, errors as values** — Learn Go, \"Zero to Hero\" series, ≈9 min
  (revisit from Chapter 7).
  https://www.youtube.com/watch?v=e2EgWQjF1mQ — Its classification
  segments are the companion to this chapter's `Is`/`As` mechanics.
