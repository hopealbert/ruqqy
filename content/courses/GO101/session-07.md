## Chapter 7 — Control flow, the Go way

**Objectives.** Choose between `if`, tagged and tagless `switch`, and the three `for` forms without hesitation; structure error handling with guard clauses. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### if, with an initialiser and a preference for guards

Go's `if` needs no parentheses and takes an optional **initialiser statement** scoped to the whole if/else chain:

```go
if n, err := strconv.Atoi(s); err == nil {
	// n and err live here and in the else branch
}
```

The shape you will write most is the **guard clause**: check the problem case, handle it, and leave, keeping the happy path at the left margin:

```go
n, err := strconv.Atoi(input)
if err != nil {
	return fallback // or report and exit
}
// happy path continues, unindented
```

Deeply nested if/else pyramids are a code smell in Go precisely because guards make them unnecessary. Errors get checked immediately, at the point of failure — the habit that pervades all Go code (developed fully in Session 8).

#### switch: tagged, tagless, and typed by later courses

A tagged `switch` matches a value against cases; there is **no fallthrough by default** — each case ends when it ends. Multiple values share a case with commas. A **tagless** switch (`switch { case cond: ... }`) is an if/else chain in cleaner clothing, ideal for range classification. `fallthrough` exists but is rare and writes itself only when a case must deliberately cascade; treat its appearance as a prompt to re-read the code. A third form — the type switch — arrives with interfaces in GO103 and is noted here only so the word is not new.

#### for: the only loop, in three forms

Go has one loop keyword. Everything is `for`:

1. The C-style form: `for i := 0; i < n; i++` — when you need the index as a counter.
2. The condition form: `for cond { ... }` — Go's `while`. With no condition at all, `for { ... }` is an intentional infinite loop, exited by `break` or `return`.
3. The range form: `for i, v := range xs` — over slices, maps, strings, channels, and (since Go 1.22) over integers: `for i := range 10` counts 0..9.

Loop control labels exist (`break OuterLoop`) for nested structures; use sparingly. Post-statements in form 1 are statements, not just increments — `i += 2`, `i--` and function calls are all legal.

### Worked examples

#### Example 7.1 — Guard clauses doing error work

```go
// Example 7.1 — guard clauses: handle the failure, then the happy path.
package main

import (
	"fmt"
	"strconv"
)

func parseCount(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		fmt.Printf("bad input %q — using 0\n", s)
		return 0
	}
	if n < 0 {
		fmt.Println("negative count — using 0")
		return 0
	}
	return n
}

func main() {
	fmt.Println("count:", parseCount("12"))
	fmt.Println("count:", parseCount("many"))
	fmt.Println("count:", parseCount("-3"))
}
```

Output:

```text
count: 12
bad input "many" — using 0
count: 0
negative count — using 0
count: 0
```

Each failure returns the moment it is known. The function reads top to bottom as: try, guard, guard, succeed.

#### Example 7.2 — Switch and the three for forms

```go
// Example 7.2 — switch (tagged and tagless) and the three for forms.
package main

import "fmt"

func classifyDay(d int) string {
	switch d {
	case 6, 7:
		return "weekend"
	case 1, 2, 3, 4, 5:
		return "weekday"
	}
	return "not a day"
}

func energyLabel(load int) string {
	switch { // tagless: cases are conditions
	case load < 30:
		return "light"
	case load < 70:
		return "steady"
	}
	return "heavy"
}

func main() {
	fmt.Println("day 6:", classifyDay(6))
	fmt.Println("day 3:", classifyDay(3))
	fmt.Println("load 55:", energyLabel(55))

	for i := 0; i < 3; i++ { // form 1: counter
		fmt.Print(i, " ")
	}
	fmt.Println()

	n := 1
	for n < 100 { // form 2: condition only (Go's "while")
		n *= 2
	}
	fmt.Println("doubled to:", n)

	for i := range 3 { // form 3: range over an integer
		fmt.Print(i, " ")
	}
	fmt.Println()
}
```

Output:

```text
day 6: weekend
day 3: weekday
load 55: steady
0 1 2 
doubled to: 128
0 1 2 
```

The tagless switch reads as the condition ladder it replaces — and note it needs no variable repeated on every line, which is exactly where chained `else if` gets noisy.

### Guided lab

1. Classify inputs twice: write `weekdayName` with a tagged switch, then `gradeFor` (score bands) with a tagless switch. Note which form each problem chose, and why.
2. Rewrite a nested-if page (provided or your own) with guard clauses; count indentation levels before and after. 

> ***Guided lab.***
>
> Expected: the rewrite has no block nested deeper than one level, and identical behaviour on your test inputs.


3. Range-versus-index: print a slice's elements three ways — index loop, range with both values, range with value only. Then deliberately write the classic bug: ignore the index in a range and try to use the loop variable's **address of iteration** pattern you may know from other languages. Session 9 (closures) and Session 15 (pointers) explain what modern Go does there; for now record the output.

### Practice exercises

- **Exercise 7.1 (core).** FizzBuzz for 1..20 with a tagless switch (divisible by 15 first, then 3, then 5).
- **Exercise 7.2 (core).** A ticket-price function: age bands via tagless switch returning integer pence; invalid ages return an error message string.
- **Exercise 7.3 (core).** Sum 1..100 two ways (counter loop; condition loop) and print both — they must agree.
- **Exercise 7.4 (stretch).** Print the first 10 multiples of 7 using `continue` for values divisible by 3, and demonstrate a labelled `break` escaping a nested loop.

Solutions are in the appendix (Appendix A, Chapter 7).

### Common errors and pitfalls

- **Expecting fallthrough.** Coming from C or Java, a case "leaking" into the next is muscle memory; in Go it never happens silently. If you need cascade, write `fallthrough` and expect reviewers to question it.
- **The if-initialiser used after its scope.** Variables declared in `if x := ...; cond` die with the chain. If later code needs `x`, declare it before the `if`.
- **Condition loops that never approach their condition.** `for n < 100` with no update inside is an infinite loop with extra steps. Every condition loop needs its progress statement visible.
- **Shadowing the range variable you meant to modify.** Ranging gives you copies (Sessions 10 and 17 make this precise); writing to the loop variable does not write to the collection.

### Session summary

Guard clauses keep error handling flat and immediate; switch — tagged for values, tagless for conditions — replaces most if/else chains; one `for` keyword covers counters, conditions and ranges, including range-over-integer.


> ***Key points.***
>
> 
> - Check errors where they happen and return early; the happy path stays at the margin.
> - No implicit fallthrough in `switch`. Tagless switch = the readable if/else ladder.
> - Three `for` forms only: counter, condition, range.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapters at 1:11:12 (loops), 1:24:24 (conditionals) and 1:54:02 (switch statements) cover this session end to end.
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapter at 2:48:00 (if and switch statements) and 3:21:17 (looping) give the second pass.
