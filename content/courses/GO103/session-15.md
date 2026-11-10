## Chapter 15 — Generic types, methods, and the standard generic packages

**Objectives.** By the end of this session you can: define a generic type
and its methods; state the rule that methods may not introduce new type
parameters, and the function-based workaround; recognise when inference
needs explicit type arguments; and reach for `slices`, `maps`, and
`cmp` before hand-writing another helper.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Generic types: the parameter moves to the declaration

A generic **type** declares its parameters once and carries them in every
use:

```go
type Set[T comparable] struct { m map[T]struct{} }
```
**(fragment)**

Methods are declared on the instantiated receiver — `func (s *Set[T])
Add(v T)` — and use **the type's** parameters. Which brings the rule that
shapes all generic-type design:

**Methods may not introduce new type parameters.** A method like `func
(s Set[T]) Map[U any](...) Set[U]` is illegal Go, however reasonable it
looks. The sanctioned shape is a package-level function taking the
generic value as an ordinary argument: `func MapSet[T, U comparable]
(s Set[T], f func(T) U) Set[U]`. This is not pedantry: it keeps method
sets (Chapter 5) closed and interface satisfaction decidable. Design
consequence: generic types expose their **own** operations as methods,
and operations producing **other** instantiations live as functions.
Exercise 4 makes you feel the rule and apply the workaround.

#### Inference, and its limits

Instantiation sites usually infer parameters from arguments
(`NewCache[string, int]` — actually written explicitly there because
the constructor's arguments do not include a `V`). The recurring cases
where you must spell out type arguments: constructors whose parameters
don't mention all type parameters (`NewSet[string]()`), zero-value
declarations (`var s Stack[int]`), and calls where a type appears only
in the result. The compiler's failures here are prompts, not traps —
each names the parameter it could not infer.

#### The standard generic packages: your first call now

Go 1.21+ ships the toolbox Chapter 13 wrote by hand, maintained and
optimised by the standard library team:

- `slices` — `Sort`, `Sorted`, `Contains`, `Index`, `Clone`,
  `Compact`, `Delete`, `Reverse`, `Max`/`Min`, and the `...Func`
  variants for custom comparisons and non-comparable elements.
- `maps` — `Keys`, `Values` (iterator-returning in current Go),
  `Clone`, `Copy`, `DeleteFunc`, `Equal`.
- `cmp` — `Compare` (the three-way comparison), `Less`, and `Or` (the
  first non-zero argument — a configuration-cascade gem, demonstrated
  in Worked Example 2).

The professional habit is blunt: *check the standard packages before
writing a helper.* Your Chapter 13 `Contains` was a learning artefact;
production code calling `slices.Contains` inherits edge-case fixes you
would never write. The lab includes the migration explicitly: deleting
your own helpers where the library now covers them is part of the
session's deliverable, not an admission of defeat.

### Worked example 1 — Set and Cache, two honest generic types

```go
// Chapter 15, Example 1: generic types. Set needs comparable keys;
// Cache needs comparable keys and any values. Methods on generic types
// use the type parameters of the type — they may not add new ones.
package main

import "fmt"

// Set is a mathematical set backed by a map.
type Set[T comparable] struct {
	m map[T]struct{}
}

func NewSet[T comparable]() *Set[T] { return &Set[T]{m: map[T]struct{}{}} }

func (s *Set[T]) Add(v T)      { s.m[v] = struct{}{} }
func (s *Set[T]) Has(v T) bool { _, ok := s.m[v]; return ok }
func (s *Set[T]) Len() int     { return len(s.m) }

// Cache is a capacity-bounded key/value store with oldest-first
// eviction. (No expiry — time-based behaviour is Chapter 22's topic,
// and eviction policy beyond FIFO is an exercise.)
type Cache[K comparable, V any] struct {
	capacity int
	order    []K // oldest first
	data     map[K]V
}

func NewCache[K comparable, V any](capacity int) *Cache[K, V] {
	return &Cache[K, V]{capacity: capacity, data: map[K]V{}}
}

func (c *Cache[K, V]) Put(k K, v V) {
	if _, ok := c.data[k]; !ok {
		c.order = append(c.order, k)
		if len(c.order) > c.capacity {
			delete(c.data, c.order[0])
			c.order = c.order[1:]
		}
	}
	c.data[k] = v
}

func (c *Cache[K, V]) Get(k K) (V, bool) {
	v, ok := c.data[k]
	return v, ok
}

func main() {
	tags := NewSet[string]()
	tags.Add("go")
	tags.Add("backend")
	tags.Add("go") // duplicate: sets absorb it
	fmt.Println("set len:", tags.Len(), "| has go:", tags.Has("go"), "| has rust:", tags.Has("rust"))

	cache := NewCache[string, int](2)
	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Put("c", 3) // evicts "a"
	_, okA := cache.Get("a")
	vC, _ := cache.Get("c")
	fmt.Println("a still cached:", okA, "| c =", vC)
}
```

Output:

```
set len: 2 | has go: true | has rust: false
a still cached: false | c = 3
```

Read the constraints as the types' contracts: `Set[T comparable]`
because elements become map keys; `Cache[K comparable, V any]` because
keys do and values are merely stored. The `Get` signature returns
`(V, bool)` — comma-ok, Chapter 4's idiom — because the zero value of
an unconstrained `V` cannot double as "absent" (Exercise 1's stack
learns the same lesson). And the eviction comment defers expiry to
Chapter 22 honestly: a bounded FIFO cache is a complete teaching
artefact, not a production cache, and the type says nothing it cannot
back up.

### Worked example 2 — the standard toolbox, in action

```go
// Chapter 15, Example 2: the standard generic packages are the first
// call now — most hand-rolled helpers from earlier chapters are
// already written, tested, and optimised there.
package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type Task struct {
	ID    int
	Title string
}

func main() {
	titles := []string{"Write", "Review", "Book", "Review"}
	fmt.Println("contains Review:", slices.Contains(titles, "Review"))
	fmt.Println("index of Book:", slices.Index(titles, "Book"))

	uniq := slices.Clone(titles)
	slices.Sort(uniq)
	uniq = slices.Compact(uniq) // removes consecutive duplicates (post-sort: all)
	fmt.Println("sorted unique:", uniq)

	byID := map[int]Task{2: {2, "Review"}, 1: {1, "Write"}}
	keys := slices.Sorted(maps.Keys(byID))
	fmt.Println("sorted keys:", keys)

	// cmp.Or returns the first non-zero value — configuration cascades.
	fmt.Println("chosen port:", cmp.Or(0, 8080))
	fmt.Println("compare 3, 5:", cmp.Compare(3, 5))
}
```

Output:

```
contains Review: true
index of Book: 2
sorted unique: [Book Review Write]
sorted keys: [1 2]
chosen port: 8080
compare 3, 5: -1
```

Two details to carry into practice. `slices.Sort` sorts **in place** —
hence the `Clone` first, because mutating the caller's slice as a side
effect of "making a sorted copy" would be a nasty surprise; the
library's naming tells you which is which (`Sort` mutates, `Sorted`
returns a new slice), and reading signatures for that distinction is a
standing habit. And `maps.Keys` returns an iterator in current Go —
`slices.Sorted(...)` materialises it in one call; if you meet older
material showing `maps.Keys` returning a slice, that is pre-final API
history, not a different language.

### Guided lab — Set, Cache, and the migration

1. Implement `Set[T comparable]` and the capacity-bounded
   `Cache[K comparable, V any]` in your project's utility package
   (oldest-first eviction; no expiry).
2. Sweep the project for hand-written helpers that `slices`, `maps`, or
   `cmp` now cover; replace each call site; delete the helpers.
3. Keep the list of migrated call sites as part of the deliverable.


> ***Guided lab.***
>
> 
>   Set and Cache pass a short demonstration (duplicates absorbed,
>   eviction at capacity in order), and the migration list is real: every
>   entry names the deleted helper and the standard function that
>   replaced it.
> 


### Practice exercises

1. **(core)** Implement a generic `Stack[T any]` whose `Pop` returns
   `(T, bool)` — the zero value of `T` is not a safe "empty" sentinel,
   and your comment should say so.
2. **(core)** Implement `Optional[T any]`: a value that is explicitly
   present or absent, with `Get() (T, bool)` and a way to construct
   both states. Comment on where it beats a bare pointer.
3. **(core)** Migrate: take three hand-written helpers (search, sort a
   copy, map keys — from your own earlier chapters if you kept them)
   and rewrite their call sites with `slices`/`maps`, showing
   before/after for one of them.
4. **(stretch)** Hit the methods rule deliberately: attempt a method on
   `Stack[T]` that introduces its own type parameter (a mapping
   method), capture the compiler's refusal, then implement the
   operation as a package-level function and comment on the design
   difference.

### Common errors and pitfalls

- **Zero-value-as-absent.** For unconstrained `T`, every value is a legal
  value — including the zero. Absence needs a `bool`, a pointer, or a
  dedicated `Optional`. This is Chapter 2's value-discipline in generic
  dress.
- **Mutating the caller's slice.** `Sort` in place because it was
  shorter, then a bewildered caller downstream. Clone when the
  contract doesn't say "mutates".
- **Generic types where a map would do.** A `Set` type earns its place
  when the set **operations** (union, membership policies) matter; for
  pure membership bookkeeping, `map[T]struct{}` at the site is often
  the honest amount of machinery.
- **Hand-rolling against the library.** Every helper you keep is a
  helper you maintain; the standard packages' edge cases (nil slices,
  empty inputs, stability) are already somebody else's solved problem.


> ***Watch out.***
>
> 
>   Inference failures and the methods rule are the two "the compiler is
>   being difficult" moments of generic types. Both are design signals,
>   not obstacles: the first says "state the type you mean", the second
>   says "this operation is a function, not a method". Hear them that
>   way and generic code stays calm.
> 


### Summary

Generic types carry their parameters through every method; methods use
the type's parameters and may not add their own; absence is represented
with `bool` or dedicated types, never with zero values. And most of
what you would write by hand now lives in `slices`, `maps`, and `cmp`
— checking there first is a professional reflex, not a shortcut.


> ***Key points.***
>
> 
>   - Methods on generic types: the type's parameters only — new
>     parameters mean a package-level function.
>   - `(V, bool)` is how unconstrained values report absence.
>   - `Sort` mutates; `Sorted` copies. Read signatures for side effects.
>   - Standard generic packages first; hand-written helpers need a
>     reason to exist.
> 


### Recommended videos

- **Generics!** — Robert Griesemer & Ian Lance Taylor, ≈40 min
  (revisit from Chapter 13).
  https://www.youtube.com/watch?v=Pa_e9EeCdy8 — The generic-types
  segments ground this chapter's `Set`/`Cache` design space.
