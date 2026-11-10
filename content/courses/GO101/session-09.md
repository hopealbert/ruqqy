## Chapter 9 — Functions II: variadic, closures and defer

**Objectives.** Write and call variadic functions; store and pass functions as values; use `defer` correctly — LIFO order, argument timing, and cleanup patterns. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### Variadic: the last parameter is a slice in disguise

A parameter declared `...T` accepts any number of `T` arguments, including none. Inside the function it is an ordinary `[]T`. Callers pass values one by one (`Sum(1, 2, 3)`) or spread an existing slice with `...` (`Sum(nums...)`). `fmt.Println` is variadic; half the standard library's convenience functions are. Design rule: variadic is for "a list is the natural input"; it is not a way to make parameters optional — that way lies unreadable calls.

#### Functions are values

A function can be assigned to a variable, stored in a slice or a map, passed as an argument and returned as a result. Its **type** is its signature: `func(int) int` is a type like any other. Three uses dominate real code:

- **Strategies and callbacks**: sorting comparators, handlers, retry policies.
- **Dispatch tables**: a map from name to function — the CLI's command table in Session 20 is exactly this, and it replaces long if/else dispatch chains.
- **Closures**: a function literal that **captures** variables from its enclosing scope. The captured variables live as long as the closure does, and the closure sees their current values — it captures variables, not copies. That one fact explains both closure counters (below) and a family of loop-capture surprises that modern Go (1.22+) has largely defused by giving each iteration fresh variables.

Anonymous functions are written inline: `func(x int) int { return x * 2 }`. Named function types (`type Handler func(...)`) make signatures readable when a function type is used repeatedly.

#### defer: run this when the function returns

`defer f(x)` schedules the call for when the **surrounding function** returns — normally or by panicking. Three mechanics, all testable and all tested in the lab:

1. **Arguments are evaluated immediately.** `defer fmt.Println(x)` captures `x`'s value at the defer statement, not at return time. (A deferred **closure** reads the variable when it runs — a different behaviour, deliberately distinguishable.)
2. **Deferred calls run LIFO** — last deferred, first run. Stack discipline: resources release in reverse order of acquisition.
3. **Deferred calls can modify named results** — Session 8 flagged this; GO103's error handling uses it. For now: know it exists.

The everyday pattern is acquire-then-defer-release on adjacent lines (`f, err := os.Open(...); defer f.Close()`), which makes leaks structurally hard. Two costs to respect: defer is for cleanup, not control flow; and a defer inside a loop in a long-running function accumulates until the function returns — a classic resource trap Session 18 revisits with files.

### Worked examples

#### Example 9.1 — Variadic, both call shapes

```go
// Example 9.1 — variadic functions: pass values, or spread a slice.
package main

import "fmt"

// Sum accepts any number of ints (zero included).
// Inside, nums is an ordinary []int.
func Sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	fmt.Println("none:", Sum())
	fmt.Println("three:", Sum(1, 2, 3))

	xs := []int{10, 20, 30, 40}
	fmt.Println("spread:", Sum(xs...)) // the ... spreads the slice
}
```

Output:

```text
none: 0
three: 6
spread: 100
```

Zero arguments is legal and yields the zero behaviour — design variadic functions so the empty call means something sensible, as `Sum`'s 0 does.

#### Example 9.2 — Closures capture variables; defer is LIFO

```go
// Example 9.2 — closures capture variables; defer runs last-in-first-out.
package main

import "fmt"

// counter returns a closure. Each call to the closure mutates the
// SAME captured variable n.
func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	a := counter()
	b := counter()
	fmt.Println("a:", a(), a()) // 1, 2 — a's n persists between calls
	fmt.Println("b:", b())      // 1 — b captured a different n

	x := 1
	defer fmt.Println("deferred 1 sees x =", x) // arguments evaluated NOW
	x = 10
	defer fmt.Println("deferred 2 sees x =", x)
	defer fmt.Println("deferred 3 sees x =", x)
	fmt.Println("body ends with x =", x)
}
```

Output:

```text
a: 1 2
b: 1
body ends with x = 10
deferred 3 sees x = 10
deferred 2 sees x = 10
deferred 1 sees x = 1
```

Read the last four lines slowly. The body prints first — defers wait for return. Then LIFO: deferred 3 runs before 2 before 1. And the argument rule shows its teeth: deferred 1 captured `x = 1` because the defer statement executed while `x` was 1; deferred 2 and 3 were registered after `x = 10`. Same mechanism, two outcomes, zero mystery once you know the rule.

### Guided lab

1. Build the command-dispatch skeleton the project will use: a `map[string]func()` with three commands (add, list, done) printing placeholder lines; look up and invoke from a hard-coded input. 

> ***Guided lab.***
>
> Expected: adding a fourth command means adding one map entry — no dispatch code changes. That is the point.


2. Predict-then-run the defer drills: three defers with changing values (as Example 9.2); a deferred closure reading a variable that changes after registration; defers inside a helper function called from main (when do **those** run?). 

> ***Guided lab.***
>
> Expected: helper defers run when the helper returns, not when main does. Defer belongs to a function, not a program.


3. Write a closure-based generator that yields successive multiples of a base number; keep two generators with different bases alive at once and interleave their calls.

### Practice exercises

- **Exercise 9.1 (core).** Variadic `JoinWith(sep string, parts ...string)`; call it with values and with a spread slice.
- **Exercise 9.2 (core).** A closure factory `multiplier(factor) func(int) int`; produce a doubler and a tripler and show independent use.
- **Exercise 9.3 (core).** Four deferred prints with a variable mutated between registrations; predict the output in a comment before running (your printed program must match your prediction — run it and see).
- **Exercise 9.4 (stretch).** A mini dispatcher over `map[string]func(int) int` (square, double, negate) driven by a slice of `(name, value)` pairs.

Solutions are in the appendix (Appendix A, Chapter 9).

### Common errors and pitfalls

- **Expecting deferred arguments to be lazy.** They are evaluated at the defer statement. If you need the final value, defer a closure that reads the variable.
- **Deferring in a loop.** Each iteration's defer waits for the **function** to return; a loop opening 10,000 files defers 10,000 closes and exhausts file handles first. Extract per-iteration work into its own function so its defers fire per iteration.
- **Assuming closures copy captured variables.** They capture the variables themselves; two closures over one variable share its fate. (Loop variables: since Go 1.22 each iteration has its own — old blog posts showing the classic capture bug describe pre-1.22 semantics.)
- **Variadic as optional-parameters.** `f(a, rest...)` hides arity; callers cannot tell what is required. Use explicit parameters for required things.

### Session summary

Variadic parameters collect trailing arguments into a slice; functions are values that can be stored, passed and captured in closures; `defer` schedules LIFO cleanup with arguments frozen at registration time.


> ***Key points.***
>
> 
> - `...T` = "however many"; spread a slice with `xs...` at the call.
> - Closures capture variables, not values — state lives as long as the closure.
> - `defer`: arguments now, execution at return, last-in-first-out.
> - A map of functions is a dispatch table — the CLI's skeleton is built here.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 1:58:37 (functions) extends into function values and callbacks.
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapters at 4:21:30 (functions) and 3:41:34 (defer, panic and recover) cover the mechanics — defer is this session's share; panic/recover belong to GO103's error course.
