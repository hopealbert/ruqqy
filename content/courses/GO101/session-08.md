## Chapter 8 — Functions I: signatures and multiple return values

**Objectives.** Design functions with multiple return values; use the `(value, error)` convention fluently; apply named results and the blank identifier with judgement. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### Multiple returns are the error mechanism

Go functions may return several values, and the language's whole error-handling style is built on that: a function that can fail returns `(result, error)`, where `error` is `nil` on success. Callers check immediately:

```go
n, err := parsePositive("42")
if err != nil {
	// handle: return it, wrap it (GO103), or report it
}
```

There are no exceptions for ordinary failures in Go. The discipline is explicit and local: every call site shows its decision. Coming from try/catch languages, this reads as verbosity for about a week, after which the locality — you can see every failure path by reading one function — starts to feel like the point. (GO103 formalises error design: sentinel errors, wrapping with `%w`, `errors.Is/As`. This course builds the habit; GO103 builds the toolkit.)

#### Conventions that make returns readable

- **Result first, error last.** Always. A function's signature advertises "what you get, and whether it worked".
- **Zero value plus error on failure.** Return the type's zero value beside a non-nil error, so callers can trust "if err is nil, the other values are real".
- **Early returns over nested success paths** — the guard-clause shape from Session 7.
- Boolean results come from predicates named as questions: `Exists`, `Valid`, `Contains`.

#### Named results and the blank identifier

Return values may be named in the signature (`func split(s string) (head, tail string)`), which declares them as variables inside the body and enables the **naked return** (`return` with no values). Named results earn their keep as documentation in short functions and when a later session's `defer` must modify a result. They turn harmful in long functions, where a naked return hides what is actually being handed back. This programme's rule: name results when the names document the contract; keep functions short enough that the names stay honest; prefer explicit returns in anything long.

The blank identifier `_` discards a value you are required to receive but do not need: `n, _ := strconv.Atoi(s)` says "I accept this cannot fail here" — a claim you should only make when it is true. `_` works in any position of an assignment (`a, _, c := f()` discards a middle result quite legally). What you cannot do is **omit** a position: assigning three results to two variables is an "assignment mismatch" compile error, because the compiler refuses to guess which value you meant to drop. Each `_` is a small assertion a reviewer may test.

### Worked examples

#### Example 8.1 — (value, error), the shape of Go

```go
// Example 8.1 — multiple return values and the (value, error) convention.
package main

import (
	"fmt"
	"strings"
)

// MinMax returns the smallest and largest of xs — or an error when
// there is nothing to measure. Result values first, error last.
func MinMax(xs []int) (int, int, error) {
	if len(xs) == 0 {
		return 0, 0, fmt.Errorf("MinMax: empty slice")
	}
	lo, hi := xs[0], xs[0]
	for _, x := range xs[1:] {
		if x < lo {
			lo = x
		}
		if x > hi {
			hi = x
		}
	}
	return lo, hi, nil
}

func main() {
	lo, hi, err := MinMax([]int{4, 1, 9, 2})
	fmt.Println("min:", lo, "max:", hi, "err:", err)

	_, _, err = MinMax(nil)
	fmt.Println("err:", err)
	fmt.Println(strings.Repeat("-", 20))
}
```

Output:

```text
min: 1 max: 9 err: <nil>
err: MinMax: empty slice
--------------------
```

Watch the error print as `<nil>` on success — `err` is an interface value (GO103 unpacks this) whose nil prints that way, and `err != nil` is the only test you need. On failure the caller discards the numbers with `_` because the convention promises they are meaningless zero values.

#### Example 8.2 — Named results and the blank identifier

```go
// Example 8.2 — named results document the contract; _ discards honestly.
package main

import "fmt"

// splitName separates a full name at its first space.
// Named results (first, last) declare variables the body fills in.
func splitName(full string) (first, last string) {
	for i := 0; i < len(full); i++ {
		if full[i] == ' ' {
			first, last = full[:i], full[i+1:]
			return // naked return: hands back the named results
		}
	}
	return full, ""
}

func main() {
	first, last := splitName("Ada Lovelace")
	fmt.Println(first, "|", last)

	// The blank identifier discards a value you must still receive.
	_, only := splitName("Prince")
	fmt.Println("only:", only)
}
```

Output:

```text
Ada | Lovelace
only: 
```

The second call's `last` is `""` (printed as nothing after `only:`), and `_` throws away the duplicated `first`. The naked return works here because the function is six lines long; at sixty lines it would be a liability.

### Guided lab

1. Write five small functions in the `(value, error)` shape: parse a positive integer, divide with a zero check, find-in-slice returning position or error, validate a title non-empty, convert minutes to hours-and-minutes (two results, no error). 

> ***Guided lab.***
>
> Expected: every failure path returns zero values beside a descriptive error; every caller checks `err` before touching the result.


2. Take one function and write it three ways — unnamed results, named results with naked returns, named results with explicit returns. In your notes, pick the clearest and say why in two sentences.
3. Grep your own code (or be given code) for discarded errors: every `_` where an error was thrown away. For each, write whether the discard is defensible and what would prove it wrong.

### Practice exercises

- **Exercise 8.1 (core).** `ParseRange("3-9")` returning `(lo, hi int, err error)`; malformed strings and lo > hi are errors.
- **Exercise 8.2 (core).** `FirstTwo(xs []int) (int, int, bool)` — comma-ok style: the boolean reports whether two elements existed.
- **Exercise 8.3 (core).** Rewrite a function with three unnamed results using named results; keep it under ten lines and justify the choice in a comment.
- **Exercise 8.4 (stretch).** A function returns `(head string, skipped int, tail string)`. Receive all three with the middle one blanked — then try assigning only two variables and record the compiler's "assignment mismatch" message in a comment, with one sentence on why Go refuses to guess.

Solutions are in the appendix (Appendix A, Chapter 8).

### Common errors and pitfalls

- **Ignoring the error and using the value.** If `err` is non-nil the companion values are zero values; code that proceeds anyway manufactures phantom data. Check first, always.
- **Returning a real value beside an error "to be helpful".** It breaks the convention and invites callers to use it. Zero value + error.
- **Naked returns in long functions.** Reviewers must simulate the whole body to know what is returned. Name results for documentation; return explicitly anyway once a function grows.
- **Inventing boolean-flag returns instead of an error.** `ok bool` is right for "did it exist" (comma-ok); it is wrong for "why did it fail" — that is an error's job.

### Session summary

Functions return what they computed plus an error saying whether it worked; callers check immediately and return early. Named results document short functions; the blank identifier discards values explicitly and honestly.


> ***Key points.***
>
> 
> - `(value, error)` — result first, error last, zero value beside a non-nil error.
> - No exceptions for ordinary failure: the failure path is visible in the function you are reading.
> - Named results: documentation in short functions, a trap in long ones.
> - `_` is an assertion ("this value cannot matter here") — make it a true one.
> 


### Recommended videos

- **Go Tutorial #9 | Go functions can return two values** — SyntaxPilot — https://www.youtube.com/watch?v=Xck3U16fmrA — ≈11 min. A compact walkthrough of exactly this session's core convention.
- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 1:58:37 (functions) shows multi-return functions in a realistic program.
