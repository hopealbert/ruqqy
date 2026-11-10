## Chapter 5 — Constants, conversions and operators

**Objectives.** Use constants idiomatically (including `iota` enumerations); explain typed versus untyped constants; convert values explicitly and predict arithmetic behaviour. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### Constants are compile-time values

A `const` is computed by the compiler, not at run time, and never changes. Constants can be numbers, strings or booleans. Two properties distinguish them from variables in other languages you know:

- **Untyped constants keep arbitrary precision** until they meet a context. The constant `0.1 + 0.2` is the exact mathematical sum — which is why `0.1 + 0.2 == 0.3` is `true` when written with constants, and `false` with variables (whose `float64` values carry binary rounding). A constant takes a type only when one is demanded: assignment to a typed variable, an operation that needs one, or an explicit declaration (`const x int = 5` makes a **typed** constant).
- Constant expressions that cannot work are compile errors: `const x int = 256` assigned to an `int8` fails at build time, not with a wrap-around at run time.

#### iota: the enumeration machinery

Inside a `const` block, `iota` is the index of the current entry, starting at 0. The idiomatic enumeration:

```go
const (
	StatusPending Status = iota // 0
	StatusActive                // 1 — the expression repeats
	StatusDone                  // 2
)
```

The first line carries the expression; following lines repeat it with `iota` advancing. Variants you will meet in real code: `_ = iota` to discard 0 when values must start at 1, and bit-flag arithmetic like `1 << iota` for permission sets. Note the enumeration's type: `Status` is a named type over `int` (Sessions 13–14 add its methods). A plain `iota` block without a named type gives you untyped integer constants — useful, but without the type safety the project wants, so the outline's project enum is typed from the start.

#### Conversions are calls, and arithmetic stays in its type

Go never converts numeric types implicitly. `int` to `float64`, `float64` to `int`, `int` to `int32` — every change of representation is an explicit conversion you write: `float64(n)`, `int(f)`. The consequences are exact and predictable:

- Converting a float to an int **truncates toward zero**: 9.99 becomes 9, −9.99 becomes −9. Not rounding — truncation.
- Arithmetic happens **within one type**: mixing `int` and `float64` in one expression is a compile error until you convert. Integer division truncates (`7/2 = 3`, remainder from `%`: 1), and the signs follow the dividend: `−7/2 = −3` remainder `−1`.
- Overflow at run time wraps silently for integers: a `uint8` at 255 plus 1 is 0. (Constant overflow, by contrast, is a compile error.) Sized types demand awareness; that is the price of the sizes Session 4 told you to choose deliberately.
- Converting a **constant** with a fractional part to an integer type is a compile error — `int(9.99)` with a literal does not build. Convert a variable instead. The compiler refuses because a literal losing its fraction silently is almost never intended.

### Worked examples

#### Example 5.1 — The Status enumeration

```go
// Example 5.1 — an enumeration with iota, in the project's shape.
package main

import "fmt"

// Status is the lifecycle state of a task.
type Status int

const (
	StatusPending Status = iota // 0
	StatusActive                // 1
	StatusDone                  // 2
)

// Describe names a status. (Session 14 turns this into a method.)
func Describe(s Status) string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusActive:
		return "active"
	case StatusDone:
		return "done"
	}
	return "unknown"
}

func main() {
	fmt.Println(int(StatusPending), int(StatusActive), int(StatusDone))
	fmt.Println(Describe(StatusActive))
}
```

Output:

```text
0 1 2
active
```

The conversion `int(StatusPending)` works both ways between a named integer type and `int` — explicitly, as always.

#### Example 5.2 — Conversions and integer arithmetic, exactly as specified

```go
// Example 5.2 — conversions are explicit; arithmetic stays in its type.
package main

import "fmt"

func main() {
	price := 9.99 // a variable: converting it is legal
	fmt.Println("int(9.99):", int(price))
	fmt.Println("int(-9.99):", int(-price))

	fmt.Println("7/2:", 7/2, "remainder:", 7%2)
	fmt.Println("-7/2:", -7/2, "remainder:", -7%2)

	var b uint8 = 255
	fmt.Println("uint8 255 + 1:", b+1) // wraps to 0 at run time

	big := 9007199254740993 // 2^53 + 1: not representable in float64
	fmt.Println("float64(2^53+1):", float64(big))
	fmt.Println("back to int:    ", int(float64(big)))
}
```

Output:

```text
int(9.99): 9
int(-9.99): -9
7/2: 3 remainder: 1
-7/2: -3 remainder: -1
uint8 255 + 1: 0
float64(2^53+1): 9.007199254740992e+15
back to int:     9007199254740992
```

The last two lines earn their place: 2^53 + 1 cannot be represented exactly as a `float64`, so the round trip loses 1. This is not a bug in Go; it is the IEEE 754 format behaving as specified, and the reason Session 4 banned floats for money and IDs.

### Guided lab

1. Build the project's constant set: the `Status` enumeration from Example 5.1, `SecondsPerDay`, and a `DefaultLimit`. Print each with type and value.
2. Deliberately trigger the three constant errors: overflow a typed constant (`const c int8 = 128`), convert a fractional constant to int, and divide constant integers expecting a fraction. Read each error; write one line per error saying **when** it was caught and by whom. 

> ***Guided lab.***
>
> Expected: all three are compile-time failures. Constants never fail at run time — they never reach run time.


3. Repair this line so it compiles without changing its meaning, choosing the conversion points yourself: `var ratio float64 = 3 / 2` used later as a float. Decide: convert the operands, or write the constant as `1.5`? In your notes, say why integer division made the original compute 1.

### Practice exercises

- **Exercise 5.1 (core).** Define weekday constants with `iota` starting at Monday = 1 (discard 0 deliberately) and print two of them with values and names.
- **Exercise 5.2 (core).** Produce a float64 average of an int total and count, choosing conversion points; state in a comment why the result is 3.5 and not 3.
- **Exercise 5.3 (core).** With variables `int8(127)` and `uint8(0)`, print `int8` + 1 and `uint8` − 1. Then write the constant version as a comment with the compiler's actual error text.
- **Exercise 5.4 (stretch).** Define bit-flag constants with `1 << iota` (`FlagRead`, `FlagWrite`, `FlagExec`) and combine two with `|`; check membership with `&`.

Solutions are in the appendix (Appendix A, Chapter 5).

### Common errors and pitfalls

- **Expecting implicit conversion anywhere.** There is none — between numeric types, between `string` and numbers, between named types and their underlying types in assignments that mix them. If the compiler says "mismatched types", it is telling the truth; convert explicitly.
- *`iota` drifting.* Inserting a new constant in the middle of a block renumbers everything below it. For persisted values (like `Status`, stored in files from Session 18), append new states at the end, never insert.
- **Rounding when you meant truncation, or vice versa.** Go gives you truncation for free and rounding only when you ask (`math.Round`). Money and display code care about the difference.
- **Treating constants as variables.** `const` declarations cannot take run-time values: `const n = len(s)` does not compile. If it is computed at run time, it is a variable.

### Session summary

Constants are compile-time values; untyped ones keep exact precision until a type is demanded, typed ones behave like their type. `iota` builds enumerations positionally. All numeric change is explicit conversion, with truncation, type-internal arithmetic and run-time wrap as the specified behaviours.


> ***Key points.***
>
> 
> - Untyped constants are exact; variables are not. `0.1 + 0.2 == 0.3` is true for constants, false for `float64` variables.
> - `iota` counts entries in a `const` block, from 0; repeat the expression by omitting it.
> - Conversions are explicit calls. Float→int truncates toward zero. Integer division truncates; `%` takes the dividend's sign.
> - Constant problems are compile errors; run-time integer overflow wraps silently.
> 


### Recommended videos

- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapters at 0:57:05 (primitives) and 1:26:29 (constants, including `iota`) are the direct companions to this session.
- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 22:02 covers constants alongside variables; contrast its treatment of types with this chapter's conversion rules.
