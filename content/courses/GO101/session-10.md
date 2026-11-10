## Chapter 10 — Arrays and slices I: the model

**Objectives.** Explain a slice as a (pointer, length, capacity) view; predict len/cap behaviour; use `make` deliberately and distinguish a nil slice. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### Arrays: fixed-size values

An array `[3]int` is a value of exactly three ints — its size is part of its type, so `[3]int` and `[4]int` are different types that cannot be assigned to each other. Assigning or passing an array **copies the whole thing**. Arrays are rarely the right tool in application code; they matter here because they are what slices stand on, and because their copy semantics are the cleanest demonstration that Go values copy on assignment.

#### Slices: a window onto an array

A slice is a small descriptor — three words: a **pointer** to an element of a backing array, a **length** (how many elements the slice sees), and a **capacity** (how many it could see before reaching the backing array's end). Drawing it once ends most slice confusion:

- Slicing `xs[1:3]` makes a new descriptor pointing at `xs[1]`, with its own len/cap — **the same backing array**. Writing through one view is visible through the other.
- Copying a slice (`b := a`) copies the descriptor, not the elements: both look at the same array. This is the precise sense in which "slices share" — they share elements, while the descriptors are independent values.
- `len` is what you can index; `cap` is what `append` can use before it must reallocate (Session 11).
- A **nil slice** (`var xs []int`) has no backing array: len 0, cap 0 — and it is fully usable: you can range it (zero iterations), take its len, and append to it. An **empty slice** (`[]int{}` or `make([]int, 0)`) is non-nil with the same lengths. The distinction matters in exactly one famous place — how the two encode in JSON — and that belongs to GO103; here, know both exist and that nil is the normal starting state.

#### make, and literal forms

`make([]int, 3)` creates a slice with len 3 (three zero values — indexes 0..2 usable immediately); `make([]int, 0, 10)` creates len 0 with capacity reserved for 10. Confusing length and capacity in `make` is the classic first-month bug: `make([]int, 10)` then `append` produces ten zeros followed by your values. Literals (`[]int{1, 2, 3}`) give exact contents; `nil` gives the empty starting state; choose per intent, and say which you chose in code review.

#### range gives copies

`for i, v := range xs` copies each element into `v`. Mutating `v` does nothing to `xs`. To modify in place: index (`xs[i] = ...`) or take addresses (Session 15). Every collection session in Week 3 and 4 leans on this sentence.

### Worked examples

#### Example 10.1 — Arrays copy; slices share

```go
// Example 10.1 — an array is a value; a slice is a view.
package main

import "fmt"

func main() {
	// Arrays are values: assignment copies every element.
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 99
	fmt.Println("array a:", a) // unchanged

	// A slice header points at a shared backing array.
	xs := []int{1, 2, 3, 4}
	ys := xs[1:3] // elements 2,3 — a view, not a copy
	ys[0] = 20
	fmt.Println("slice xs:", xs) // the write through ys is visible
	fmt.Println("slice ys:", ys)

	// Copying the slice HEADER also shares the elements.
	zs := xs
	zs[3] = 40
	fmt.Println("via zs:  ", xs)
}
```

Output:

```text
array a: [1 2 3]
slice xs: [1 20 3 4]
slice ys: [20 3]
via zs:   [1 20 3 40]
```

One backing array, three descriptors. `ys[0] = 20` rewrote `xs[1]` because `ys` **starts** at `xs[1]`. Nothing here is spooky once the descriptor picture is in your head.

#### Example 10.2 — len, cap, make, and the nil slice

```go
// Example 10.2 — len, cap, make, and the perfectly usable nil slice.
package main

import "fmt"

func main() {
	var nilSlice []int // declared, never made: nil
	fmt.Println("nil:  ", nilSlice == nil, "len", len(nilSlice), "cap", cap(nilSlice))
	nilSlice = append(nilSlice, 7) // nil slices accept append just fine
	fmt.Println("after append:", nilSlice)

	made := make([]int, 3) // length 3: three zero values already there
	fmt.Println("make len 3:", made, "cap", cap(made))

	reserved := make([]int, 0, 5) // length 0, capacity 5
	reserved = append(reserved, 1, 2)
	fmt.Println("reserved:  ", reserved, "len", len(reserved), "cap", cap(reserved))

	empty := []int{}
	fmt.Println("empty literal: nil?", empty == nil, "len", len(empty))
}
```

Output:

```text
nil:   true len 0 cap 0
after append: [7]
make len 3: [0 0 0] cap 3
reserved:   [1 2] len 2 cap 5
empty literal: nil? false len 0
```

`make([]int, 3)` hands you three real zeros ready to index — appending to it would add a **fourth** element. The `0, 5` form is the preallocation idiom: length zero, room reserved.

### Guided lab

1. Draw before you run: for `xs := []int{1,2,3,4,5}` sketch the descriptor (pointer target, len, cap) of `xs`, `xs[1:3]`, `xs[:2]`, `xs[2:]`. Run a program printing all four with values, len and cap, and correct your sketch. 

> ***Guided lab.***
>
> Expected: `xs[1:3]` has len 2, cap 4 — capacity runs to the end of the backing array, not to the end of the view.


2. Nil-slice drill: range a nil slice (zero iterations, no panic), append three values, print len/cap after each append and note cap growth — Session 11 explains the pattern you observe.
3. Write `doubleInPlace(xs []int)` using index assignment, and `doubled(xs []int) []int` returning a new slice. Prove with prints that the first mutates the caller's data and the second does not.

### Practice exercises

- **Exercise 10.1 (core).** Predict, then verify: for `xs := []int{5,6,7,8}`, print len and cap of `xs`, `xs[1:3]`, `xs[:2]`, `xs[3:]`.
- **Exercise 10.2 (core).** Show the range-copy trap: attempt to zero a slice by assigning to the range value (nothing changes — print proof), then fix it with index assignment.
- **Exercise 10.3 (core).** Build `make([]string, 0, 4)`, append four names, and print len and cap; then do the same starting from a nil slice and compare capacities.
- **Exercise 10.4 (stretch).** Append until capacity doubles at least three times, printing len/cap at each step; in a comment, describe the growth pattern you actually observed on Go 1.27.3 and add the words "observed, not contractual".

Solutions are in the appendix (Appendix A, Chapter 10).

### Common errors and pitfalls

- **"I modified the slice but the original didn't change" / the reverse.** Both directions come from not knowing which descriptor shares which array. When behaviour surprises you, draw pointer/len/cap — the drawing always predicts correctly.
- *`make([]T, n)` then append.* You made n real elements; appended values start at position n. For "reserve space", the second `make` argument pair is `(0, n)`.
- **Treating a nil slice as broken.** Nil is the zero value and works everywhere a length-0 slice does. Code that special-cases nil slices is usually code that misunderstood them.
- *Comparing slices with `==`.* Slices are not comparable (only against `nil`). Use `slices.Equal` (Session 11) or a loop.

### Session summary

Arrays are fixed-size copy-on-assign values; slices are (pointer, len, cap) descriptors viewing a shared backing array. Nil slices are valid and appendable; `make` distinguishes length from capacity; range hands out copies.


> ***Key points.***
>
> 
> - Slice = pointer + len + cap. Slicing and copying headers share elements; assigning arrays copies elements.
> - len = indexable now; cap = room before reallocation.
> - `make([]T, n)` creates n elements; `make([]T, 0, n)` reserves room for n.
> - Range values are copies — mutate by index.
> 


### Recommended videos

- **Go Tutorial #13 | A list that grows: Go slices** — SyntaxPilot — https://www.youtube.com/watch?v=vO7BDqLtk1k — ≈12 min, devoted to slices as growing views; watch it with Example 10.1 open.
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapter at 1:47:53 (arrays and slices) contrasts the two types directly.
