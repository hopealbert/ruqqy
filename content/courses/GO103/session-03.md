## Chapter 3 — Composition through struct embedding

**Objectives.** By the end of this session you can: embed a struct to reuse
its fields and methods; predict which members are promoted and which are
shadowed; explain exactly why embedding is not inheritance; and recognise
— and resolve — an ambiguous selector.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Anonymous fields and promotion

Embedding is done by naming a type without a field name:

```go
type Task struct {
	Base // embedded
	Title string
}
```
**(fragment)**

`Base`'s fields and methods are **promoted**: they are reachable as if
they were `Task`'s own — `task.ID`, `task.CreatedAt`,
`task.Label()`. The embedded value is still there underneath, reachable
by its type name (`task.Base.ID`), and promotion is only a shortcut to
it. When two paths lead to the same name, the shallower one wins: a
member declared directly on `Task` **shadows** the promoted one at the
same depth (Worked Example 1), and two promoted members at the same
depth with the same name make the selector **ambiguous** — the compiler
refuses to guess, and Worked Example 2 shows its exact words and the
honest fix.

Promotion follows method sets (Chapter 5): embedding a `T` promotes
`T`'s value methods; embedding a `*T` promotes both. The outer type's
own method set is the union of its declared methods, its promoted
methods, and the promoted methods of what it embeds — which is how a
struct comes to satisfy an interface by embedding a type that already
does. Chapter 4's decorator pattern runs on exactly this.

#### Why embedding is not inheritance

If you arrive from Java, C++, or Python, embedding looks like subclassing
with the keyword filed off. It is not, and the differences are observable
behaviour, not philosophy:

- **No subtyping.** A `Task` that embeds `Base` is not a `Base`. You
  cannot pass a `Task` where a `Base` is required, and there is no
  is-a relationship in the type system at all.
- **No polymorphism through the embedded type.** When `Base.Label()` runs
  — even when called as `task.Label()` — its receiver is the `Base`
  value. It cannot see `Task`, its fields, or its methods. There is no
  overriding and no late binding: `Task.Label`, if defined, is a
  separate method that **shadows** for calls made on `Task`, while
  `Base`'s own methods keep calling `Base`'s version.
- **No self-reference.** An embedded helper that needs the container's
  data must be given it. Embedding is delegation with syntactic sugar,
  and the sugar never changes who the receiver is.

This is deliberate. Inheritance couples the subclass to the superclass's
internals and behaviour in ways that compound over years; Go's designers
chose composition with promotion so that reuse stays explicit: you can
always see whose method is running, and the answer is never "it depends
on the runtime type." The discipline embedding asks of you is the mirror
image: model **has-a** relationships with it, and reach for an interface
(Chapter 1) when what you actually need is **behaves-like**.

#### Shadowing is not overriding

Worked Example 1 lets you watch the distinction. `Task` defines its own
`Label`; calls through a `Task` use it; `task.Base.Label()` still exists
and still runs the base version; and any `Base` method that internally
called `Label` would call `Base`'s, even when the receiver arrived via a
`Task`. If you have ever debugged a template-method hierarchy in another
language, you know the alternative. Go trades that flexibility for the
property that a method's behaviour can be determined by reading the type
it is defined on.

#### Multiple embedding and ambiguity

A struct may embed several types. If two of them promote the same name
at the same depth, the selector is ambiguous and the compile fails:

```
./main.go:24:16: ambiguous selector r.Describe
```

The compiler will not rank them, because any ranking rule would be a
guess about your intent. The fix is an explicit method on the outer type
that states the policy — delegate to one, or combine both. Ambiguity is
the mechanism working as designed: it surfaces a design question (which
of these did you mean?) at the only moment it is cheap to answer.

### Worked example 1 — promotion and shadowing

```go
// Chapter 3, Example 1: struct embedding — promotion and shadowing.
//
// Base is embedded in Task and Link. Its fields and methods are promoted
// to the outer types. Task.Label shadows Base.Label for Task values only.
package main

import (
	"fmt"
	"time"
)

// Base holds what every stored entity shares.
type Base struct {
	ID        int
	CreatedAt time.Time
}

// Label is defined on Base and promoted to everything embedding it.
func (b Base) Label() string {
	return fmt.Sprintf("#%d created %s", b.ID, b.CreatedAt.Format("2006-01-02"))
}

type Task struct {
	Base  // embedded: no field name, just the type
	Title string
	Done  bool
}

// Label shadows the promoted Base.Label for Task. Base.Label still
// exists and is reachable as t.Base.Label — shadowing is not overriding,
// and there is no dynamic dispatch: a Base method never sees this one.
func (t Task) Label() string {
	return fmt.Sprintf("task #%d: %s", t.ID, t.Title)
}

type Link struct {
	Base
	URL  string
	Slug string
}

func main() {
	when := time.Date(2026, 11, 9, 10, 30, 0, 0, time.UTC)

	t := Task{Base: Base{ID: 1, CreatedAt: when}, Title: "Write the GO103 pack"}
	l := Link{Base: Base{ID: 2, CreatedAt: when}, URL: "https://go.dev/doc", Slug: "go-doc"}

	// Promoted field access: t.ID is t.Base.ID.
	fmt.Println("t.ID:", t.ID, "| l.Slug:", l.Slug)

	// Promoted method on Link; shadowed method on Task.
	fmt.Println("link label:", l.Label())
	fmt.Println("task label:", t.Label())
	fmt.Println("task's base label:", t.Base.Label())
}
```

Output:

```
t.ID: 1 | l.Slug: go-doc
link label: #2 created 2026-11-09
task label: task #1: Write the GO103 pack
task's base label: #1 created 2026-11-09
```

Three facts to fix in memory from this output. `Link` gets `Label` for
free and it runs with the `Base` receiver (the format is `Base`'s).
`Task`'s own `Label` wins for `Task` selectors. And `t.Base.Label()`
proves nothing was replaced: shadowed, not overridden.

### Worked example 2 — ambiguity, refused and resolved

```go
// Chapter 3, Example 2: two embedded types promoting the same method.
//
// The ambiguous selector does not compile (see ch03-ex2-broken for the
// compiler's exact words). The fix is an explicit outer method that says
// which promotion it means — composition stays honest.
package main

import "fmt"

type Audit struct{ Who string }

func (a Audit) Describe() string { return "audited by " + a.Who }

type Metrics struct{ Count int }

func (m Metrics) Describe() string {
	return fmt.Sprintf("seen %d times", m.Count)
}

type Record struct {
	Audit
	Metrics
	Name string
}

// Describe resolves the ambiguity: the compiler refused to guess, so
// the programmer states the policy — combine both.
func (r Record) Describe() string {
	return r.Name + ": " + r.Audit.Describe() + ", " + r.Metrics.Describe()
}

func main() {
	r := Record{Audit: Audit{Who: "sam"}, Metrics: Metrics{Count: 3}, Name: "task 1"}
	fmt.Println(r.Describe())
}
```

Output:

```
task 1: audited by sam, seen 3 times
```

Without the explicit `Record.Describe`, the final line fails to compile
with `ambiguous selector r.Describe`. Note the shape of the resolution:
the outer method's body refers to `r.Audit.Describe()` and
`r.Metrics.Describe()` — selectors through the embedded field names are
never ambiguous, so the explicit method always has a way to say what it
means.

### Guided lab — give Task and Link a shared Base

Work in your task manager repository.

1. Identify the fields your task type and link type have in common
   (typically: an ID and a creation time; if your Block 1 versions lack
   one of these, add it — creation time first, set at creation).
2. Extract them into a `Base` struct and embed it in both types. Update
   literals and field accesses to compile; promoted access should let
   most call sites stay unchanged.
3. Move one genuinely shared behaviour onto `Base` as a method (a label,
   an age, a formatted ID) and call it through both outer types.


> ***Guided lab.***
>
> 
>   Both types compile, the shared method runs through promotion on each,
>   and no field is declared twice anywhere in the two types.
> 


4. Deliberately create an ambiguity: give both a second embedded helper
   type promoting the same method name, call it, and read the compiler's
   error. Resolve it with an explicit outer method, then remove the
   experiment (or keep it, if the composition is genuinely useful, with
   the resolution in place).
5. Commit with a message that says what moved and what behaviour changed
   (the answer should be: none).

### Practice exercises

1. **(core)** Define a `Timestamps` struct with `CreatedAt`/`UpdatedAt`
   and an `Age(now)` method. Embed it in two types of your choosing and
   call the promoted method through each.
2. **(core)** Shadow deliberately: give a `Base` a `Name` field and an
   outer type its own `Name` field. Print both, using the two selector
   forms, and comment which is which.
3. **(stretch)** Embed an **interface** in a struct: define a `Store`
   interface, a memory implementation, and a `loggingStore` that embeds
   the `Store` interface and overrides exactly one method to add a log
   line before delegating. Use it through the interface.

### Common errors and pitfalls

- **Expecting overriding.** A shadowed method does not affect the embedded
  type's own internal calls. If `Base.render()` calls `Base.Label()`,
  embedding `Base` in a type with its own `Label` changes nothing inside
  `render`. Design shared behaviour to be self-contained, or pass
  variation in as an interface.
- **Modelling is-a with embedding.** If you find yourself wanting `Task`
  to be usable wherever `Base` is, you wanted an interface (or a plain
  field). Embedding will not give you substitutability, ever.
- **Deep embedding chains.** Promotion searches outward level by level;
  three levels of embedding makes every selector a small research
  project. One level is normal, two is a smell, three is a design
  review.
- **Embedding pointers carelessly.** Embedding `*Base` promotes the full
  method set but a zero outer value holds a nil `*Base` — promoted field
  access then panics. Initialise embedded pointers in constructors.
- **Ambiguity by accident after adding a method.** Adding a method to one
  embedded type can make a previously fine selector ambiguous in every
  outer type. The compile error is loud; resolve it by policy, not by
  renaming under pressure.


> ***Watch out.***
>
> 
>   Embedding exports what it promotes. An embedded field's **exported**
>   fields and methods become part of the outer type's public API — you
>   cannot embed a type and keep its surface private. If that surface is
>   not a commitment you want to make, use a named, unexported field and
>   write the three forwarding methods you actually mean to publish.
> 


### Summary

Embedding promotes the embedded type's fields and methods to the outer
type; the outer type's own members shadow at equal depth; equal-depth
collisions are ambiguous and refused; and none of it is inheritance —
no subtyping, no overriding, no dynamic dispatch into the container.
Reuse without coupling is the entire point.


> ***Key points.***
>
> 
>   - Embed for **has-a** reuse; use interfaces for **behaves-like**.
>   - Promotion is a selector shortcut to the embedded value, nothing
>     deeper.
>   - Shadowing ≠ overriding: embedded methods keep their own receiver
>     and their own internal calls.
>   - Ambiguous selectors fail compilation; resolve them with an
>     explicit outer method stating the policy.
>   - Promoted exported members join the outer type's public API.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself). The chapter
is complete without one; Chapter 1's Proverbs talk touches composition
in passing.
