## Chapter 14 — Generics II: constraints and type sets

**Objectives.** By the end of this session you can: read and write
constraint interfaces built from type sets; explain the approximation
operator `~` in terms of underlying types; combine method requirements
with type elements in one constraint; and read a constraint-violation
error and state precisely what it is telling you.

**Time budget.** Theory 45 minutes · hands-on 75 minutes.

### Theory

#### Constraints are interfaces over types

Chapter 13 used constraints as ready-made contracts (`any`,
`comparable`). Today you build them. A constraint is an interface —
but where an ordinary interface lists **methods a value must have**, a
constraint may also list **types a type parameter may be**. The listing
mechanism is a union of **type elements**:

```go
type Number interface {
	~int | ~float64
}
```
**(fragment)**

Read it as a set: "the types whose underlying type is `int`, plus the
types whose underlying type is `float64`." That set **is** the
constraint. A type parameter `[T Number]` may be instantiated with any
member of the set, and — the operative fact — inside the generic body,
the compiler permits exactly the operations that **every** member of the
set supports. `+` works on ints and floats, so `Sum` may add. This is
why operators require type elements: no method set can promise `+`,
but a type set can enumerate the types that have it.

#### The `~` operator and underlying types

Every defined type has an **underlying type**: `type Score int` has
underlying type `int`. The two spellings in a union behave differently,
and the difference is the session's central fact:

- `int` in a type set admits exactly `int` (and nothing defined from
  it).
- `~int` admits `int` *and every type whose underlying type is `int`*
  — `Score`, `Seconds`-style siblings, your `type Money int64`.

Defined types with numeric underlying types are how real codebases
model domains (scores, cents, durations-as-numbers). A constraint
without `~` silently excludes all of them — and the compiler says so,
in the most helpful error of the generics era, which Worked Example 1's
companion breakage captures verbatim: `Score does not satisfy Integers
(possibly missing ~ for int in Integers)`. When the compiler suggests
the fix, it is usually right; the design question is whether admitting
defined types is what you **mean**. For domain-numeric constraints, it
nearly always is.

#### The standard vocabulary, and narrowness as a discipline

You rarely start from unions. The working set:

- `cmp.Ordered` — types supporting `<`, `<=`, `>`, `>=` in a total
  order (numbers, strings). The right constraint for `Min`/`Max`/
  sorting-shaped work: it promises exactly the operators used and
  nothing about arithmetic.
- `comparable` — `==`/`!=` only.
- `any` — nothing promised, nothing permitted beyond storage.
- Method constraints — an ordinary interface (`fmt.Stringer`) in the
  constraint slot promises behaviour, exactly as in Chapter 13.
- **Combined constraints** — an interface may embed **both** a type union
  and methods: admitted types must be in the set **and** have the
  methods (Exercise 4 builds one). This is the full expressiveness of
  the system, and it is deliberately still just interface syntax.

The discipline is the same weakest-sufficient rule as everywhere in
this course: `Min` needs ordering, so `cmp.Ordered` — not `Number`
(which would also demand arithmetic shape `Min` never uses, and lock
out strings for no reason). Read Worked Example 1's `Min` signature
next to its `Sum`: different operations, different contracts, each as
narrow as its body.

#### Constraints are not value types

An interface containing type elements cannot be used as the type of a
value — `var n Number` is refused. Type sets exist to constrain type
parameters, full stop. If you catch yourself wanting a `Number`
**variable**, the concept you actually want is a concrete type, an
ordinary interface (Chapter 1), or a generic function — a small design
fork worth recognising early, because the compiler's refusal message
assumes you already know it.

### Worked example 1 — a statistics core, constraints as sets

```go
// Chapter 14, Example 1: constraints as type sets.
//
// Number admits any type whose UNDERLYING type is int or float64 —
// the ~ is what lets user-defined types like Score and Seconds in.
package main

import (
	"cmp"
	"fmt"
)

// Number is a constraint interface: an embedded union of type elements.
type Number interface {
	~int | ~float64
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func Mean[T Number](xs []T) float64 {
	if len(xs) == 0 {
		return 0
	}
	return float64(Sum(xs)) / float64(len(xs))
}

// Min needs ordering only, so its constraint is the standard cmp.Ordered
// — as narrow as the operation requires, and no narrower.
func Min[T cmp.Ordered](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x < m {
			m = x
		}
	}
	return m
}

// User-defined types with underlying int / float64 are admitted by ~.
type Score int
type Seconds float64

func main() {
	fmt.Println("sum ints:", Sum([]int{1, 2, 3, 4}))
	fmt.Println("mean floats:", Mean([]float64{1.5, 2.5, 4.0}))
	fmt.Println("sum scores:", Sum([]Score{10, 20, 30}))
	fmt.Println("mean seconds:", Mean([]Seconds{30, 90}))
	fmt.Println("min string:", Min([]string{"pear", "apple", "fig"}))
}
```

Output:

```
sum ints: 10
mean floats: 2.6666666666666665
sum scores: 60
mean seconds: 60
min string: apple
```

`Score` and `Seconds` flow into functions written against `~int` and
`~float64` — the approximation operator earning its keep. And `Min`
accepts strings: ordering, nothing more, exactly as its constraint
says. Now the two deliberate breakages the lab also asks for, with the
compiler's exact words (captured from this example's companion
programs):

Passing a type outside the set:

```
./main.go:20:17: string does not satisfy Number (string missing in ~int | ~float64)
```

Omitting the `~`:

```
./main.go:23:17: Score does not satisfy Integers (possibly missing ~ for int in Integers)
```

Learn to **read** these as the compiler's side of the design
conversation: the first names the set and the missing member; the
second diagnoses the likely intent and proposes the operator. Fluency
in constraint errors is a course outcome (the outline's S14 lab makes
you provoke both deliberately) because in generic code the compiler is
your first reviewer — and it is unusually articulate here.

### Guided lab — a statistics mini-library

1. Build `Min`, `Max`, `Sum`, and `Mean` over numeric type sets; each
   function's constraint must be as narrow as its operations allow,
   with a one-line justification comment per choice.
2. Add `SortBy` using `cmp.Ordered`.
3. Deliberately attempt the two violations: (a) call a numeric function
   with a type outside its set; (b) use a constraint written without
   `~` on a defined type. Capture both compiler errors and annotate
   what each is telling you.


> ***Guided lab.***
>
> 
>   The library compiles, every constraint carries its justification, and
>   your annotated error captures explain both messages in your own
>   words — predictions first, compiler second, from now on.
> 


### Practice exercises

1. **(core)** Write `Max[T cmp.Ordered]` and justify — in one comment
   line — why `cmp.Ordered` and not a numeric union is the correct
   constraint for it.
2. **(core)** Define `type Money int64` (cents) and a `Total` function
   whose constraint admits it; state what role the `~` plays in
   admitting `Money`.
3. **(core)** Repair a broken constraint: you are given (write it
   yourself first) a constraint `int | float64` and a call with a
   defined type it rejects. Produce the compiler error, then the
   corrected constraint, and say in one line what changed semantically.
4. **(stretch)** Build a constraint combining a type element with a
   method — admitted types must be `~int` **and** implement
   `fmt.Stringer` — and write a function that uses both the arithmetic
   and the method.

### Common errors and pitfalls

- *Forgetting `~`.* The defined types of your own domain bounce off the
  constraint, and the fix is one character — after you have decided
  that admitting defined types is semantically right (it nearly always
  is for numeric domains).
- **Union sprawl.** A constraint listing eleven types "to be safe" is
  eleven promises to maintain. Enumerate what the algorithm means, not
  what callers might someday want.
- **Reaching for a fat constraint out of habit.** Reusing `Number` for a
  function that only orders values imports arithmetic requirements for
  nothing. Per-function narrowness beats file-level convenience.
- **Using a constraint interface as a variable type.** Refused, and
  rightly: sets constrain parameters. Redesign (ordinary interface or
  generics) rather than fighting it.
- **Reading violation errors as insults instead of specifications.**
  They name the set, the candidate, and often the fix. The outline
  calls this "predictable" as the fluency bar: predict first, then run.


> ***Watch out.***
>
> 
>   Constraint interfaces are exported API in exactly Chapter 10's sense:
>   widening a constraint later is compatible; **narrowing** it breaks
>   every caller who instantiated with the excluded type. Publish
>   constraints as narrowly as today's bodies justify — you can widen
>   next release; you cannot take back.
> 


### Summary

Constraints are interfaces whose method lists may be joined by type
sets: unions of elements, with `~` admitting defined types by their
underlying type. Operations in a generic body are legal exactly when
every set member supports them — which is why operators need type
elements and why the narrowest sufficient contract is always the right
one. Tomorrow: generic **types**, and the standard library's generic
packages that retire half of this week's hand-written code.


> ***Key points.***
>
> 
>   - Type set = union of elements; a body may use only operations every
>     member supports.
>   - `~T` admits T and every defined type with underlying type T.
>   - `cmp.Ordered` for ordering, `comparable` for equality, `any` for
>     storage; methods and type elements combine in one constraint.
>   - Constraint interfaces cannot be value types.
>   - Violation errors name the set and the miss — learn their grammar.
> 


### Recommended videos

- **Generics!** — Robert Griesemer & Ian Lance Taylor, ≈40 min
  (revisit from Chapter 13).
  https://www.youtube.com/watch?v=Pa_e9EeCdy8 — The type-set model in
  this chapter is their design; the talk's constraint segment is the
  primary source.
