## Chapter 16 — When NOT to use generics

**Objectives.** By the end of this session you can: evaluate a design
against the generics/interfaces/concrete decision framework and defend
the verdict in code-review language; refactor over-generic code back to
simpler forms without losing behaviour; and identify the genuinely
generic case in a line-up — and keep it, with its justification
written down.

**Time budget.** Theory 45 minutes · hands-on 75 minutes.

### Theory

#### The decision framework

Week 3's three tools solve three different problems, and most
over-generic code is a category error — one tool applied to another's
problem. The framework is four questions, in order:

1. **Is the algorithm identical for every type it touches?** Same steps,
   same operations, nothing type-specific anywhere → **generics**
   (Chapters 13–15). Deduplication, containers, statistics: the
   algorithm is the constant, the type is the variable.
2. **Does behaviour vary per type?** Each type does something different
   and the caller shouldn't care which → **interface** (Week 1).
   Polymorphism is behaviour substitution; a type parameter cannot
   express "call the method this type chose".
3. *Is there exactly one type today — with no second one actually
   scheduled?** → **concrete code.* A generic abstraction for one
   instantiation is a bet placed with the codebase's readability as
   the stake, on a future that usually does not arrive. "Don't
   generalise prematurely" is the community's phrasing; Effective Go's
   stance rhymes: write the code the problem has, not the family of
   problems it resembles.
4. **Is the seam about runtime substitution** — plugins, test doubles,
   implementations chosen at start-up? → **interface**, again. Type
   parameters are resolved at compile time; they cannot be swapped by
   configuration, a flag, or a test. (This is why your `Store` stayed
   an interface through all of Week 3 untouched.)

Two honesty notes the framework demands. *Readability and error costs
are real:* deeply parameterised APIs produce signatures nobody can hold
in their head and constraint errors (Chapter 14's, at their worst)
that read like compiler internals — a design tax paid by every reader,
forever. And **performance honesty:** generics are not automatically
faster than interface dispatch, nor automatically slower; the
implementation shares code with dictionaries (Chapter 13), and the
answer for any hot path is a benchmark in GO104's tooling, not a
vibe. Generics chosen "for speed" without a measurement are
superstition with brackets.

#### The refactoring court's docket

This session's lab tries three standard offenders. You will meet them
in the wild exactly as often as here:

- **The generic repository for one entity** — `Repository[T, ID]` where
  the codebase has one entity type and a roadmap slide. Worked
  Example 1 is this defendant, tried in full.
- **The type-parameterised logger** — a `Logger[T]` whose parameter
  appears in one signature and changes nothing about logging. The
  parameter is decoration; decoration that type-checks is still
  decoration.
- **The generic pipeline of one step** — `Pipeline[T, U, V]` plumbing
  built for a transformation that happens once, in one direction,
  between two known types. Functions with names would say more.

And one case the court **acquits**: deduplication over any comparable
element type — identical algorithm, many real types, behaviour the
same for all. Acquittal matters as much as conviction: the framework
is a filter, not a prejudice, and Exercise 2 is the kept case.

### Worked example 1 — exhibit A, both designs side by side

```go
// Chapter 16, Example 1: the refactoring court, exhibit A.
// A generic repository for exactly one entity type. It compiles and it
// works — the chapter's argument is about what it COSTS, not whether
// it runs. Compare the two halves: same behaviour, different weight.
package main

import "fmt"

type Task struct {
	ID    int
	Title string
}

// --- the over-generic design (one entity exists; one is planned) ---

type Repository[T any, ID comparable] struct {
	items map[ID]T
	getID func(T) ID
}

func (r *Repository[T, ID]) Save(v T) {
	if r.items == nil {
		r.items = map[ID]T{}
	}
	r.items[r.getID(v)] = v
}

func (r *Repository[T, ID]) Get(id ID) (T, bool) {
	v, ok := r.items[id]
	return v, ok
}

// --- the concrete design ---

type TaskStore struct {
	items map[int]Task
}

func (s *TaskStore) Save(t Task) {
	if s.items == nil {
		s.items = map[int]Task{}
	}
	s.items[t.ID] = t
}

func (s *TaskStore) Get(id int) (Task, bool) {
	t, ok := s.items[id]
	return t, ok
}

func main() {
	generic := &Repository[Task, int]{getID: func(t Task) int { return t.ID }}
	generic.Save(Task{ID: 1, Title: "Write the GO103 pack"})
	t, _ := generic.Get(1)
	fmt.Println("generic repo:", t)

	concrete := &TaskStore{}
	concrete.Save(Task{ID: 1, Title: "Write the GO103 pack"})
	t, _ = concrete.Get(1)
	fmt.Println("concrete store:", t)
}
```

Output:

```
generic repo: {1 Write the GO103 pack}
concrete store: {1 Write the GO103 pack}
```

Identical output — the court does not dispute that the generic design
**works**. Itemise what it charges for that identical result. The
signature tax: every reader of every call site must now resolve `T`
and `ID` mentally. The `getID` tax: the generic version cannot know
that a `Task`'s identity is its `ID` field, so the knowledge is
re-supplied as a function value at construction — a whole mechanism to
reconnect what the concrete type simply **says**. The future tax: when
the "planned" second entity arrives with different storage semantics
(they always arrive different), the generic repository must grow
conditionals or split anyway — the abstraction was bought against a
future that does not match it. And the tell in the comment: "one is
planned". Plans are not call sites. Question 3 of the framework
(convict: concrete), with the door left open — if a second entity ever
genuinely shares this exact algorithm, re-generalising from two
concrete implementations is a small, **informed** refactor, far cheaper
than years of carrying the parameters speculatively.

### Guided lab — the refactoring court

Three provided designs stand trial (they accompany this pack's lab
materials): the generic repository, the type-parameterised logger, and
the one-step generic pipeline.

1. For each: rewrite in the simpler idiomatic form the framework
   selects, behaviour unchanged.
2. Write the verdict per case — a short paragraph citing the framework
   questions by number. "Simpler" is not a verdict; "Q3: one type
   today, none scheduled" is.
3. The fourth exhibit is a genuinely generic case (deduplication over
   comparable elements): defend it and keep it, verdict written the
   same way.


> ***Guided lab.***
>
> 
>   Three simplified designs run with identical behaviour, three verdicts
>   cite the framework, and the kept case's justification would survive a
>   sceptical reviewer asking "why is this one different?"
> 


### Practice exercises

1. **(core)** Simplify a type-parameterised logger: rewrite
   `Logger[T]`-style code (write the over-generic version first if you
   must) as the concrete/interface design the framework selects, and
   state which question convicted it.
2. **(core)** Present the case the court keeps: implement deduplication
   over an unknown-but-comparable element type generically, and write
   its acquittal — the framework questions answered in its favour.

### Common errors and pitfalls

- **"Generics are the modern way."** Fashion is not a framework answer.
  Most code in most codebases is concrete code, and Go's own standard
  library — written after generics shipped — remains overwhelmingly
  concrete and interface-based, with generics precisely where the
  algorithm is the constant.
- **Parameterising against a roadmap.** The second use case that never
  comes, or comes different. Generalise from two real cases, never
  from one real and one imagined.
- **Interfaces re-implemented as type parameters.** A `Processor[T]`
  with per-type behaviour bolted on through function fields is an
  interface wearing a heavier costume — with worse errors.
- **Verdicts without the framework.** "This feels over-engineered" loses
  arguments; "Q2 — behaviour varies per type, so this is interface
  territory" wins them. The court's language is the deliverable as
  much as the code.


> ***Watch out.***
>
> 
>   De-generalising is refactoring, with refactoring's rules: behaviour
>   identical, evidence by tests or golden outputs, one case at a time.
>   A court that rewrites three designs and changes two behaviours has
>   not simplified anything — it has forked it.
> 


### Summary

Generics for identical algorithms over many types; interfaces for
varying behaviour and runtime substitution; concrete code for the one
type you actually have. The framework's four questions, answered in
order and cited in verdicts, turn taste into reviewable engineering —
and the honest default, when the answers are unclear, is the concrete
design you can generalise later from evidence.


> ***Key points.***
>
> 
>   - Q1 identical algorithm → generics. Q2 varying behaviour →
>     interface. Q3 one type today → concrete. Q4 runtime swap →
>     interface.
>   - Type parameters are compile-time; they cannot be configured,
>     flagged, or mocked into place.
>   - Generalise from two real cases, never one real + one imagined.
>   - Generics are not automatically faster. Measure, or don't claim.
> 


### Recommended videos

- **Generics!** — Robert Griesemer & Ian Lance Taylor, ≈40 min
  (final revisit from Chapter 13).
  https://www.youtube.com/watch?v=Pa_e9EeCdy8 — The designers are
  notably restrained about their own feature; this chapter is their
  restraint operationalised.
