## Chapter 11 — Slices II: append, aliasing and safe copying

**Objectives.** Predict when `append` shares memory and when it reallocates; use `copy` and the full slice expression defensively; apply the everyday `slices` package functions. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### append: one function, two outcomes

`append(xs, v)` returns a slice that includes `v`. What it does underneath depends on capacity:

- *Spare capacity (`len < cap`):* `append` writes into the existing backing array and returns a descriptor with len+1. Any other slice viewing that array element now sees the new value — the append is **visible through aliases**.
- *Full (`len == cap`):* `append` allocates a new, larger backing array, copies the elements, writes `v`, and returns a descriptor pointing at the new array. Existing aliases keep pointing at the old array and see nothing.

Two rules fall out. First: **always use the return value** — `append(xs, v)` as a statement discards the only descriptor that knows about `v` when reallocation happened (the compiler rejects appending without using the result, for exactly this reason). Second: whether two slices share after an append is a question about capacity at the moment of the call — which is why Session 10 made you draw descriptors.

Growth: when reallocating, the runtime grows aggressively (roughly doubling for small slices, gentler for large ones) so appends stay amortised-cheap. The precise numbers are an implementation detail, not a contract — Exercise 10.4 had you observe them rather than memorise them.

#### Defensive tools: copy and the three-index slice

`copy(dst, src)` copies min(len(dst), len(src)) elements and returns how many — the explicit way to get an independent slice: `cp := make([]T, len(xs)); copy(cp, xs)`.

The **full slice expression** `xs[low:high:max]` caps the result's capacity at `max - low`. Its purpose is surgical: hand someone a slice whose appends **cannot** scribble into your array, because its capacity ends where you say. Whenever you return a sub-slice from a function and the caller might append, this is the professional move.

#### The slices package (Go 1.21+)

The standard `slices` package covers the everyday operations generically: `Sort`, `Contains`, `Index`, `Clone` (the one-call independent copy), `Compact` (drop consecutive duplicates), `Delete`, `Reverse`, `Max`/`Min`, `Equal`. Rule of thumb: if the operation has a name in `slices`, use it rather than hand-rolling — the hand-rolled versions of these are where off-by-one bugs breed.

### Worked examples

#### Example 11.1 — Same append, two outcomes

```go
// Example 11.1 — append: in capacity it shares; past capacity it moves.
package main

import "fmt"

func describe(name string, s []int) {
	fmt.Printf("%s: len=%d cap=%d %v\n", name, len(s), cap(s), s)
}

func main() {
	base := make([]int, 2, 4)
	base[0], base[1] = 1, 2
	describe("base", base)

	alias := append(base, 3) // room in capacity: writes into the shared array
	describe("alias", alias)
	describe("base (len still 2)", base)
	base = append(base, 99) // base grows into the slot alias already used
	describe("base after append 99", base)
	describe("alias sees the write!", alias)

	grown := append(alias, 4, 5) // len 3 + 2 > cap 4: reallocates and copies
	describe("grown (reallocated)", grown)
	alias[0] = -1 // writes to the OLD array only
	describe("alias", alias)
	describe("grown unaffected", grown)
}
```

Output:

```text
base: len=2 cap=4 [1 2]
alias: len=3 cap=4 [1 2 3]
base (len still 2): len=2 cap=4 [1 2]
base after append 99: len=3 cap=4 [1 2 99]
alias sees the write!: len=3 cap=4 [1 2 99]
grown (reallocated): len=5 cap=8 [1 2 99 4 5]
alias: len=3 cap=4 [-1 2 99]
grown unaffected: len=5 cap=8 [1 2 99 4 5]
```

Read the middle lines twice — they are the whole session. `base` keeps len 2 after `alias` appends (descriptors don't grow because the array did), yet when `base` itself appends 99, it lands in the same slot `alias` sees as its element 3: `alias sees the write!` is literal. Then `grown` outgrows cap 4 and reallocates (cap 8), after which writes through `alias` (`-1`) are invisible to `grown` — sharing severed by the move, exactly as the descriptor model predicts.

#### Example 11.2 — copy, capped views, and the slices package

```go
// Example 11.2 — deliberate copying: copy, the full slice expression, slices pkg.
package main

import (
	"fmt"
	"slices"
)

func main() {
	// copy copies min(len(dst), len(src)) elements and reports the count.
	src := []int{1, 2, 3, 4}
	dst := make([]int, 2)
	n := copy(dst, src)
	fmt.Println("copied:", n, "dst:", dst)

	// A full slice expression caps the subslice, so append must reallocate:
	// the classic way to stop a small slice pinning a large backing array.
	big := make([]int, 1000)
	big[0], big[1] = 7, 8
	firstTwo := big[0:2:2] // len 2, cap 2
	grown := append(firstTwo, 9)
	fmt.Println("grown:", grown, "cap:", cap(grown))
	fmt.Println("big[2] untouched:", big[2])

	// The standard slices package covers the everyday operations.
	nums := []int{5, 2, 9, 2}
	clone := slices.Clone(nums)
	slices.Sort(nums)
	fmt.Println("sorted:", nums, "clone kept order:", clone)
	fmt.Println("contains 9:", slices.Contains(nums, 9))
}
```

Output:

```text
copied: 2 dst: [1 2]
grown: [7 8 9] cap: 4
big[2] untouched: 0
sorted: [2 2 5 9] clone kept order: [5 2 9 2]
contains 9: true
```

Three lessons in one run. `copy` truncates to the shorter side and **tells** you (`copied: 2`). The capped view `big[0:2:2]` forces its append to reallocate (new cap 4) — so `big[2]` is never scribbled on, and, just as important in real systems, the small surviving slice does not keep a 1000-element array alive by pointing into it. And `slices.Sort` mutates in place, which is why the clone was taken **before** sorting: `clone kept order` is the proof the discipline worked.

### Guided lab

1. Engineer both append outcomes deliberately: build a view with spare capacity, append through it, and print the parent before/after; then repeat with len == cap. 

> ***Guided lab.***
>
> Expected: in the first case the parent array's element changes (visible via a longer view); in the second, nothing shared changes.


2. Take a function returning `xs[:2]` and make it return the capped form `xs[:2:2]`; write a caller that appends aggressively and show the parent array surviving in both prints.
3. Replace hand-written loops with `slices` calls: sort a copy (original order preserved — check!), test membership, clone-then-mutate. 

> ***Guided lab.***
>
> Expected: the original slice's order is unchanged after sorting the clone; if your original changed, you sorted the alias, not a clone — fix and note the difference.


### Practice exercises

- **Exercise 11.1 (core).** Grow a nil slice by appending 0..7 one at a time, printing len and cap after each; mark the steps where reallocation must have happened.
- **Exercise 11.2 (core).** Write `duplicate(xs []int) []int` with `make` + `copy`; prove independence by mutating the copy.
- **Exercise 11.3 (core).** Use the full slice expression to hand out a three-element capped view; append to it and prove the parent array is untouched beyond those elements.
- **Exercise 11.4 (stretch).** With `slices`: sort names, `Compact` consecutive duplicates after sorting, `Delete` a range, and `Reverse` — printing after each step.

Solutions are in the appendix (Appendix A, Chapter 11).

### Common errors and pitfalls

- **Assuming append always copies (or never).** Neither is a rule. The only honest answer is: what was len versus cap at the call? Code that **depends** on either outcome without controlling capacity is a bug waiting for a caller.
- **Discarding append's result.** A compile error when written bare, but the same mistake survives as `xs = append(other, v)` misunderstandings — the descriptor you keep must be the one append returned.
- **Returning internal sub-slices bare.** A caller appending to your returned `xs[:2]` can overwrite `xs[2]`. Return capped views or clones from APIs.
- **Sorting the original when you needed sorted order for display.** `slices.Sort` mutates in place. Clone first when the original order matters.

### Session summary

`append` writes in place while capacity lasts and reallocates when it runs out — always keep its return value. `copy`/`Clone` make independence explicit, and the three-index slice expression caps what a shared view's appends can reach. The `slices` package is the default toolkit.


> ***Key points.***
>
> 
> - Append outcome = capacity question. len < cap: shared write. len == cap: new array.
> - Always `xs = append(xs, v)`.
> - `xs[lo:hi:max]` caps a view's capacity — the safe way to hand out sub-slices.
> - `slices.Clone` before mutating something you do not own.
> 


### Recommended videos

- **Go Tutorial #13 | A list that grows: Go slices** — SyntaxPilot — https://www.youtube.com/watch?v=vO7BDqLtk1k — ≈12 min. Its growth walkthrough pairs with the len/cap prints from your lab.
- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 57:16 (arrays & slices) demos append in a project context.
