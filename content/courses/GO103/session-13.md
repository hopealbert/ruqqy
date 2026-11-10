## Chapter 13 — Generics I: type parameters and generic functions

**Objectives.** By the end of this session you can: write generic functions
with type parameters; state what problem generics solve that neither
interfaces nor duplication can; read a constraint as a contract on a type
parameter; and predict when type inference will fill in type arguments —
and when it will refuse.

**Time budget.** Theory 45 minutes · hands-on 75 minutes.

### Theory

#### The pre-generics trio, and its costs

Before Go 1.18, an algorithm over "any element type" had three homes,
and you have lived in all of them this month:

1. **Duplication** — `containsInt`, `containsString`, `containsTask`,
   identical bodies in triplicate. Correct, typed, unmaintainable in
   proportion to the type count.
2. *`any` plus assertions* — one function, no static guarantees: every
   call site pays Chapter 4's runtime tax and every misuse ships.
3. **Code generation** — duplication with a build step and a diff
   problem.

Generics — type parameters — are the fourth option: write the algorithm
once, **parameterise what varies** (the element type), and let the
compiler instantiate and check it per use. The syntax puts the parameter
list in square brackets where it cannot be confused with anything else:

```go
func Contains[T comparable](s []T, v T) bool
```
**(fragment)**

Read it aloud: "Contains, for some type T that is comparable, takes a
slice of T and a T." `T` is a **type parameter**; `comparable` is its
**constraint** — the contract stating what the body may assume about T
(here: that `==` works). Callers supply **type arguments** — usually
without writing them, because the compiler infers them from the value
arguments (`Contains(ids, 2)` infers `T = int`). Inference is the
ergonomic fact that makes generics feel like ordinary Go: most call
sites look exactly like non-generic code.

#### Constraints are contracts — and they are interfaces

A constraint is an interface used in the type-parameter position
(Chapter 14 builds them from type sets; today needs three citizens of
the standard vocabulary):

- `any` — no assumptions; the body may do nothing with a `T` except
  store it, pass it, and return it (Worked Example 1's `Filter` needs
  nothing more, and says so).
- `comparable` — the type supports `==`/`!=`; required by `Contains`,
  and by any type used as a map key.
- Method constraints — an ordinary interface (`fmt.Stringer`) in the
  constraint position promises those methods.

Choosing the constraint is choosing the **weakest sufficient contract** —
Week 1's interface discipline, transplanted. Too strong (`comparable`
where you never compare) locks out legitimate types; too weak and the
body cannot compile. The compiler is the clinic: it refuses bodies that
exceed the constraint and call sites that violate it, both in so many
words.

#### How to think about compilation (briefly, honestly)

You do not need the implementation to reason well, but two sentences
prevent superstition: generic functions are compiled with a combination
of shared code and per-instantiation dictionaries (the "GCShape"
approach) — which means a generic function is **not** simply copied per
type like a C++ template, and its performance profile is "usually
indistinguishable, occasionally different, measure if it matters"
(Chapter 16 returns to performance honesty). What you **can** rely on:
every instantiation is fully type-checked. Type parameters are not
`any` in a trench coat; the contract is enforced at compile time on
both sides.

### Worked example 1 — one algorithm, many element types

```go
// Chapter 13, Example 1: one algorithm, many element types.
// Before generics this file held three near-identical Contains
// functions (for int, string, and Task) — or one any-based version
// that gave up type safety. Type parameters state exactly what varies.
package main

import "fmt"

type Task struct {
	ID    int
	Title string
}

// Contains reports whether v is in s. comparable is the constraint:
// the body uses ==, so the element type must support it.
func Contains[T comparable](s []T, v T) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// Map transforms each element; input and output types may differ.
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, len(s))
	for i, x := range s {
		out[i] = f(x)
	}
	return out
}

// Filter keeps the elements for which keep reports true.
func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, x := range s {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func main() {
	ids := []int{1, 2, 3}
	fmt.Println("contains 2:", Contains(ids, 2)) // types inferred
	fmt.Println("contains 9:", Contains(ids, 9))
	fmt.Println("contains pack:", Contains([]string{"pack", "review"}, "pack"))

	tasks := []Task{{1, "Write"}, {2, "Review"}, {3, "Book"}}
	titles := Map(tasks, func(t Task) string { return t.Title })
	fmt.Println("titles:", titles)

	open := Filter(tasks, func(t Task) bool { return t.ID != 2 })
	fmt.Println("filtered:", open)
}
```

Output:

```
contains 2: true
contains 9: false
contains pack: true
titles: [Write Review Book]
filtered: [{1 Write} {3 Book}]
```

Annotate the constraints, because they are the lesson. `Contains`
compares with `==`, so `comparable` — and note it admits `Task` (a
struct of comparable fields) just as it admits `int`. `Map` carries two
parameters, `T` and `U`, because input and output types genuinely
differ — and inference still works at its call site, reading `T` from
the slice and `U` from the function's result. `Filter` needs **nothing**
about its elements beyond existence, so `any` — any stronger constraint
would be a lie about the body's needs. Three functions, three honest
contracts. This trio (with `Keys`/`Values` below) replaces a shelf of
duplicated helpers in the lab, and Chapter 15 will show you the
standard library versions you should usually call instead of your own.

### Worked example 2 — generic helpers over maps

```go
// Chapter 13, Example 2: generic helpers over maps. Keys must be
// comparable because they are map keys; values are unconstrained.
package main

import (
	"fmt"
	"sort"
)

// Keys returns the map's keys in unspecified order.
func Keys[K comparable, V any](m map[K]V) []K {
	out := make([]K, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Values returns the map's values in unspecified order.
func Values[K comparable, V any](m map[K]V) []V {
	out := make([]V, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func main() {
	byID := map[int]string{3: "Book flights", 1: "Write the GO103 pack", 2: "Review pull requests"}

	keys := Keys(byID)
	sort.Ints(keys) // sorted only so the output is stable to read
	fmt.Println("keys:", keys)
	fmt.Println("count of values:", len(Values(byID)))
}
```

Output:

```
keys: [1 2 3]
count of values: 3
```

The naming convention — `K` for key types, `V` for value types, `T`
generally, `U` for a second unrelated type — is community habit worth
adopting; readers pattern-match it instantly. And notice what the
example's comment confesses: map iteration order is unspecified, so
the sort exists **for the reader of the output**, not the correctness of
`Keys`. A generic helper that promises order it cannot keep would be
a Chapter 10 boundary lie in miniature; honest helpers state
"unspecified order" in their first line, as this one does. (The
standard `maps` package of Chapter 15 returns iterators for these;
today's slice versions are the teaching shape.)

### Guided lab — de-duplicate the utility file

1. Take the three near-identical slice helpers in your project (same
   algorithm over `int`, `string`, and `Task` — if your file does not
   have all three, write the duplicated versions first; the pain is
   instructional).
2. Replace each family with one generic function; state each
   constraint and defend it in one line.
3. Implement generic `Keys`/`Values` for maps and migrate one call
   site.
4. Delete the duplicated code. All previous call sites must compile
   with unchanged behaviour.


> ***Guided lab.***
>
> 
>   `grep` finds exactly one implementation per algorithm, every call
>   site compiles unchanged in behaviour, and each constraint in the file
>   can be justified by an operation in its body.
> 


### Practice exercises

1. **(core)** Write generic `Reverse[T any]([]T) []T` and demonstrate it
   on two element types. State why `any` is the right constraint.
2. **(core)** Write `GroupBy[T any, K comparable]([]T, func(T) K)
   map[K][]T`. State, in a comment, why the key type must be
   `comparable` while the element type is free.
3. **(core)** Write a de-duplication helper that preserves first-seen
   order, choosing its constraint deliberately, and demonstrate it on
   strings with duplicates.
4. **(stretch)** Write a `Zip` function with two type parameters that
   pairs two slices element-wise into a slice of a small two-field
   struct, stopping at the shorter input; comment on the length policy
   you chose and why.

### Common errors and pitfalls

- **Reaching for generics where an interface belongs.** If the types vary
  in **behaviour** (each does something different), that is Week 1's
  polymorphism, not a type parameter. Generics are for *identical
  algorithms* over varying types. Chapter 16 is the full court on this.
- **Constraints stronger than the body.** `comparable` on a function that
  never compares is a locked door for no reason — and the first slice
  or map element type you meet will bounce off it.
- **Spelling out inferable type arguments everywhere.** `Contains[int](
  ids, 2)` is noise once inference works; write explicit arguments
  only where inference cannot see the type (for instance, when a type
  appears only in the result).
- **Expecting inference from the result side.** Go infers from arguments,
  not from the assignment target: `var x = Map(...)` patterns that
  rely on knowing the destination type will be refused. Provide the
  argument or the explicit type argument.
- **Generic methods.** Methods may not introduce new type parameters
  (Chapter 15 shows the function-based workaround). A design that
  needs `store.Map[U](...)` as a method is a design asking to be
  restructured into functions.


> ***Watch out.***
>
> 
>   Generics delete duplication of **code**; they do not delete duplication
>   of **thought**. If three helpers have the same shape but different
>   meanings that might diverge next month, three small functions are
>   honest and one generic is a coupling. The lab's deletions are of
>   algorithms that are identical in meaning, not merely in silhouette.
> 


### Summary

Type parameters state exactly what varies in an algorithm; constraints
— interfaces in parameter position — state what the body may assume;
inference keeps call sites clean. The toolbox (`Contains`, `Map`,
`Filter`, `Keys`, `Values`) is small on purpose: tomorrow's constraints
deepen the contracts, and Chapter 15 hands you the standard library's
versions of most of today's code.


> ***Key points.***
>
> 
>   - Generics replace: duplication, `any`+assertions, code generation —
>     for identical algorithms over many types.
>   - Constraint = weakest sufficient contract: `any`, `comparable`,
>     method interfaces.
>   - Inference reads type arguments from value arguments; results do
>     not feed it.
>   - Name parameters `T`, `U`, `K`, `V` — readers pattern-match them.
> 


### Recommended videos

- **Generics!** — Robert Griesemer & Ian Lance Taylor, ≈40 min.
  https://www.youtube.com/watch?v=Pa_e9EeCdy8 — The designers' own
  tour: type parameters, constraints as interfaces, and the design
  restraint behind both. Watch before Chapter 14's type sets.
