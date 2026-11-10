## Chapter 4 — Variables, Zero Values and Basic Types

**Objectives.** Declare variables the idiomatic ways; state the zero value of every basic type without hesitating; choose numeric types deliberately. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### var, :=, and inference that is not dynamic typing

Go is statically typed: every variable has one type, fixed at declaration, checked by the compiler. What surprises newcomers from Python or JavaScript is how rarely you write the type:

```go
var count int = 3   // full form: type stated
var total int       // type stated, value defaults (see zero values)
name := "tasks"     // short declaration: type inferred from the value
```

Inference reads the value's type — it does not make the variable dynamic. `name` is a `string` forever after that line. Declaration rules of thumb:

- Inside functions, `:=` is the default. It declares and initialises in one move, and requires at least one new variable on its left.
- `var` is for package-level declarations, for declaring without an initial value when the zero value is the point, and for when you need a specific type that inference would not pick (Session 5).
- Redeclaring with `:=` in the same scope is an error ("no new variables"), a frequent first-week papercut with a precise message.

#### The zero-value guarantee

Every variable in Go begins life holding a **defined** value: the zero value of its type. `int` starts at 0, `float64` at 0, `string` at `""`, `bool` at `false`. There is no "uninitialised garbage", no indeterminate state, no equivalent of C's wild reads. This is a design feature with a slogan worth memorising: **make the zero value useful**. When you design types later (Sessions 13–17), you will aim for structs that are valid and usable the moment they are declared, because the language guarantees you can rely on zero values everywhere.

#### The basic types, chosen deliberately

- `bool` — true/false. It does not convert to or from numbers; `if 1` does not compile.
- Integers — `int8`…`int64`, `uint8`…`uint64`, and the unsized `int`/`uint` (64-bit on modern platforms). Default to `int` unless a size is part of the meaning (file formats, memory layout). `uintptr` exists for unsafe-level work; you will not use it in this programme.
- Floats — `float32`, `float64`. Default to `float64`. Floating point is approximate by construction: **money is never stored in a float** — use integer cents (Exercise 4.4 makes the point painfully concrete).
- `complex64`/`complex128` exist for scientific work; this programme names them and sets them aside.
- `byte` is an alias for `uint8` — use it when the value is raw data. `rune` is an alias for `int32` — use it when the value is a Unicode character (Session 6). `%T` prints the underlying names (`uint8`, `int32`); the aliases exist for the reader, not the machine.

### Worked examples

#### Example 4.1 — Zero values, all of them

```go
// Example 4.1 — every basic type starts at a defined zero value.
package main

import "fmt"

func main() {
	var count int
	var price float64
	var name string
	var ready bool
	var letter rune
	var small byte

	fmt.Printf("int:     %d\n", count)
	fmt.Printf("float64: %v\n", price)
	fmt.Printf("string:  %q\n", name)
	fmt.Printf("bool:    %v\n", ready)
	fmt.Printf("rune:    %d (%q)\n", letter, letter)
	fmt.Printf("byte:    %d\n", small)
}
```

Output:

```text
int:     0
float64: 0
string:  ""
bool:    false
rune:    0 ('\x00')
byte:    0
```

Nothing here was assigned, and nothing is undefined. The `%q` verb quotes strings, which is how you **see** that `name` is empty rather than, say, a space.

#### Example 4.2 — Inference picks a concrete type

```go
// Example 4.2 — := infers a concrete type; Go is still statically typed.
package main

import "fmt"

func main() {
	a := 42         // int
	b := 4.2        // float64
	c := "tasks"    // string
	d := true       // bool
	e := 'x'        // rune (int32)
	var f int64 = 7 // declared type wins over inference

	fmt.Printf("a: %T = %v\n", a, a)
	fmt.Printf("b: %T = %v\n", b, b)
	fmt.Printf("c: %T = %v\n", c, c)
	fmt.Printf("d: %T = %v\n", d, d)
	fmt.Printf("e: %T = %v\n", e, e)
	fmt.Printf("f: %T = %v\n", f, f)
}
```

Output:

```text
a: int = 42
b: float64 = 4.2
c: string = tasks
d: bool = true
e: int32 = 120
f: int64 = 7
```

Two things to notice. A character literal like `'x'` has type `rune`, and `%T` reports its underlying name `int32`; its value is the Unicode code point, 120. And the defaults are fixed rules: an unadorned integer literal becomes `int`, a decimal becomes `float64`. When a different type is required, say so with `var` (as with `f`) — Session 5 covers conversions between values.

### Guided lab

1. **Predict, then run.** For each line, write down value and type before running: `var x int`, `y := 3.0`, `z := 'a'`, `var s string`, `ok := 2 > 1`. Then write a program that prints each with `%v` and `%T` and reconcile every wrong prediction in your notes. 

> ***Guided lab.***
>
> Expected: predictions and program agree after the run; any miss is explained in one written sentence — that sentence is the lab's real deliverable.


2. Rewrite a page of declarations from your previous language's style (type-first, everything initialised defensively) into idiomatic Go: `:=` where inference serves, `var` where the zero value is the intent.
3. Add a deliberate type error — assign a `string` to an `int` variable — and read the compiler's message aloud. It names the line, the types, and the direction of the mismatch.

### Practice exercises

- **Exercise 4.1 (core).** Declare `retries`, `ratio`, `label` and `enabled` with no initial values and print them; predict the output before running.
- **Exercise 4.2 (core).** In one program, use `var` for a deliberate zero value and `:=` for computed values; prove each type with `%T`.
- **Exercise 4.3 (core).** Print the value `'A'` as a `byte` and as a `rune`: its number, its character, and its `%T` name for each.
- **Exercise 4.4 (stretch).** Show why money avoids floats: with **variables** `a, b, c := 0.1, 0.2, 0.3`, print `a + b == c`; then do the same sum in integer cents. In a comment, explain why the **constant** expression `0.1 + 0.2 == 0.3` behaves differently (untyped constants keep arbitrary precision — Session 5 develops this).

Solutions are in the appendix (Appendix A, Chapter 4).

### Common errors and pitfalls

- *`no new variables on left side of :=`.* You redeclared in the same scope. Assign with `=` to existing variables, or rename.
- **Shadowing:** declaring `x := ...` inside a block creates a **new** `x` that hides the outer one; the outer value never changes. The bug is silent and classic — `go vet`'s shadow check is not enabled by default, so your eyes are the defence. Prefer distinct names when both must live.
- *Assuming `int` is 32-bit.* On the platforms you will deploy to, `int` is 64-bit. When a size is contractual, name the sized type.
- *Reaching for `float64` for money, counts of cents, or IDs.* Approximations compound; integers are exact. (Misconception 6 from the outline is the mirror image: zero values are not garbage — they are the guarantee that makes all of this predictable.)

### Session summary

Declarations come in two idiomatic shapes — `:=` inside functions, `var` for package level and deliberate zero values — and inference never makes a variable dynamic. Every type has a defined zero value; designing around that guarantee is a Go habit you will use in every type you write.


> ***Key points.***
>
> 
> - Statically typed, always: inference chooses the type, then it is fixed.
> - Zero values: `0`, `0.0`, `""`, `false` — defined, usable, designed for.
> - `int` by default; `float64` by default; money in integer cents, never floats.
> - `byte` = `uint8` for data, `rune` = `int32` for characters.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 22:02 (variables and constants) walks the same declarations in a live editor.
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapter at 0:57:05 (primitives) is the careful second pass over the basic types and their defaults.
