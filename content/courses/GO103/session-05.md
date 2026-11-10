## Chapter 5 — Receivers, method sets, and interface satisfaction in practice

**Objectives.** By the end of this session you can: state the method-set
rules for `T` and `*T` exactly; explain why a value sometimes fails to
satisfy an interface its pointer satisfies; decide receiver types for a
new type in one pass, with reasons; and fix the addressability errors
(map values, interface values) that method sets produce.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### The method-set rules, complete

A type's **method set** is the collection of methods callable on a value
of that type — and, for interface satisfaction, the collection that
counts. The rules fit on an index card:

- The method set of `T` contains exactly the methods declared with a
  value receiver `T`.
- The method set of `*T` contains every method declared on `T` **or**
  `*T`.
- A value satisfies an interface only if the interface's methods are all
  in the value's method set.

Everything in this chapter is those three lines applied. `PointerOnly{}`
fails the `Title` interface in Worked Example 1 not because of anything
about the call site, but because the value's method set lacks the
method. The wildcard in the system is **addressability**:

#### Calls are sugar; assignments are not

Calling a pointer method on an addressable value compiles because the
compiler silently rewrites `p.Title()` to `(&p).Title()`. This is a
courtesy of method **calls** only. Assigning a value to an interface
variable is not a call — no address is taken on your behalf, because the
compiler cannot promise the value has a stable address worth pointing
at. Three common places the sugar runs out:

- **Map values.** `m[1].Complete()` fails to compile with `cannot call
  pointer method Complete on Task`: map values are not addressable
  (the map may rehash and move them). Copy the value out, mutate, store
  it back — or store pointers in the map.
- **Interface values.** A value extracted from an interface is a copy with
  no address; pointer methods on it are unreachable. (And mutating the
  copy would be pointless anyway — Chapter 2's value word again.)
- **Function results and literals in place.** `NewTask().Complete()` —
  the result is not addressable, so the call is refused; bind it to a
  variable first.

These refusals feel pedantic until you see what they prevent: mutation
silently applied to a copy that is then discarded — the exact bug class
Worked Example 2's discipline exists to kill.

#### Choosing receivers: the three legitimate reasons for a pointer

1. **The method mutates the receiver.** `Complete()` sets a field; a
   value receiver would mutate a copy and lose the change. (Or worse —
   appear to work in one test that reads the copy.)
2. **The receiver is large.** Copying a big struct per call is real cost.
   "Large" arrives sooner than intuition suggests once slices' backing
   arrays and strings are involved, but this is the weakest of the three
   reasons — profile before you reach for it.
3. **Consistency and identity.** If some methods need pointer receivers,
   prefer pointer receivers throughout (with named exceptions below),
   because a mixed set is a guessing game for every reader and caller.
   And some types have **identity** — a counter, a buffer, anything whose
   meaning is "this particular one" — where copying is a logic error in
   itself, not just a cost. Identity types take pointer receivers and,
   in real code, are usually made un-copyable on purpose.

The value-receiver case is equally principled: value receivers say
"this type is a value" — small, immutable, copyable, comparable, like a
date, a point, a duration. Values get value receivers, and every
holder — value, pointer, map slot, interface — can use them all.

#### The `String()` exception, learned now rather than later

`fmt.Stringer` is satisfied by a type with a `String()` method. If
`String` has a pointer receiver, then plain **values** of your type do not
satisfy `Stringer` — and values are exactly what usually sit in a
`[]Task` being printed. The symptom is maddening (your beautiful format
ignored, struct dump printed) and the cause is one character. The
standing rule for this course: `String()` always takes a value
receiver, even in an otherwise all-pointer type. Worked Example 2 shows
the shape.

### Worked example 1 — method sets, as verdicts

```go
// Chapter 5, Example 1: method sets decide interface satisfaction.
//
// Rule: the method set of T holds value-receiver methods only; the
// method set of *T holds both. The assertions below are the compiler's
// own verdict — remove any comment marker and the build tells the truth.
package main

import "fmt"

// Title is the small interface under test.
type Title interface{ Title() string }

// ValueOnly has a value receiver: both ValueOnly and *ValueOnly satisfy.
type ValueOnly struct{ S string }

func (v ValueOnly) Title() string { return v.S }

// PointerOnly has a pointer receiver: only *PointerOnly satisfies.
type PointerOnly struct{ S string }

func (p *PointerOnly) Title() string { return p.S }

var (
	_ Title = ValueOnly{}
	_ Title = (*ValueOnly)(nil)
	_ Title = (*PointerOnly)(nil)
	// _ Title = PointerOnly{} // does NOT compile: method Title has
	// pointer receiver and is not in PointerOnly's method set.
)

func show(t Title) { fmt.Println("title:", t.Title()) }

func main() {
	show(ValueOnly{S: "value receiver, stored as value"})
	show(&ValueOnly{S: "value receiver, stored as pointer"})
	show(&PointerOnly{S: "pointer receiver, stored as pointer"})

	// Calling a pointer method through an addressable value works —
	// the compiler silently takes &p. That sugar is exactly what makes
	// the interface case above surprising: assignment is not a method
	// call, so no address is taken and no sugar applies.
	p := PointerOnly{S: "via addressable value"}
	fmt.Println("title:", p.Title()) // compiles: (&p).Title()
}
```

Output:

```
title: value receiver, stored as value
title: value receiver, stored as pointer
title: pointer receiver, stored as pointer
title: via addressable value
```

The commented-out assertion is the whole lesson in one line. Uncomment
it and the compiler reports — in the pattern of Chapter 1's breakage —
that `PointerOnly` does not implement `Title` because method `Title`
has a pointer receiver and is not in `PointerOnly`'s method set. The
assertion technique from Chapter 1 is what turns this from a runtime
surprise into a build-time line number.

### Worked example 2 — one type, one discipline

```go
// Chapter 5, Example 2: one type, one receiver discipline.
//
// Task mutates (Complete, Rename), so its behaviour methods take pointer
// receivers — consistently. String is the exception that proves the
// rule: it must be a value method, or Task values could not satisfy
// fmt.Stringer when held in interface values that are not addressable.
package main

import "fmt"

type Task struct {
	ID    int
	Title string
	Done  bool
}

func (t *Task) Complete()           { t.Done = true }
func (t *Task) Rename(title string) { t.Title = title }

// String has a value receiver so every Task — value or pointer —
// satisfies fmt.Stringer.
func (t Task) String() string {
	mark := " "
	if t.Done {
		mark = "x"
	}
	return fmt.Sprintf("[%s] %d. %s", mark, t.ID, t.Title)
}

func main() {
	tasks := []Task{
		{ID: 1, Title: "Write the GO103 pack"},
		{ID: 2, Title: "Review pull requests"},
	}

	// Range copies are values, but slice elements are addressable, so
	// pointer methods work through the index — not through the copy.
	for i := range tasks {
		if tasks[i].ID == 2 {
			tasks[i].Rename("Review pull requests (urgent)")
			tasks[i].Complete()
		}
	}
	for _, t := range tasks {
		fmt.Println(t) // Stringer, on values
	}
}
```

Output:

```
[ ] 1. Write the GO103 pack
[x] 2. Review pull requests (urgent)
```

Annotate the decisions, because on your own types you will have to make
them: `Complete` and `Rename` mutate, so pointer receivers (reason 1);
all behaviour methods follow them (reason 3, consistency); `String` is
the licensed exception, value receiver, because it must work on values
inside slices and interfaces. And the loop's shape is a lesson too: the
range variable `t` is a copy, so mutating **through the index**
(`tasks[i].Rename(...)`) is the correct form. `for _, t := range tasks
{ t.Complete() }` would fail to compile — `t` is addressable, actually,
so it would **compile** and mutate copies, discarding every change: the
quietest bug in this chapter's territory, and a reason review should
linger on range loops over pointer-method types.

The addressability trap in its pure form, from this example's companion
breakage (`m` is a `map[int]Task`):

```go
m[1].Complete()
```

```
./main.go:15:10: cannot call pointer method Complete on Task
```

Not a runtime surprise — a compile refusal, with the remedy implicit:
`list := m[1]; list.Complete(); m[1] = list`, or store `*Task`.

### Guided lab — the satisfaction matrix

For a small type of your choosing (a `Note`, a `Link`), build the full
matrix and make the compiler fill it in:

1. Declare the type once with a value-receiver method and once with a
   pointer-receiver method.
2. For each version, attempt all four: value in interface, pointer in
   interface, value method call, pointer method call. Record which
   compile — as assertions where possible, so the record is executable.
3. Then write the receiver policy for your task type as a comment block
   of at most six lines: which receivers, which exceptions, which of
   the three reasons justifies each.


> ***Guided lab.***
>
> 
>   Your matrix has eight cells and a compiler verdict in each, and the
>   policy block names a reason from the theory for every choice — no
>   "it felt right" survives this lab.
> 


### Practice exercises

1. **(core)** Using a `Title` interface, show in one program: a value
   type satisfying it, a pointer-receiver type failing as a value
   (in a comment, with the compiler's words), and the same type
   satisfying it as a pointer.
2. **(core)** Put a value-receiver `String()` on a `Task` type whose other
   methods take pointer receivers, and show values held in a `[]any`
   (not addressable, so no sugar can save a pointer-receiver `String`)
   still printing in your format.
3. **(stretch)** Call pointer methods through a slice index to mutate
   elements in place; then show the range-variable version that
   silently mutates a copy, and explain in a comment why it compiles
   yet does nothing.

### Common errors and pitfalls

- **Mutating a range copy.** `for _, t := range tasks { t.Complete() }`
  compiles (the copy is addressable) and does nothing persistent.
  Mutate through the index, or range over pointers deliberately.
- **Mixed receivers without reasons.** One value, one pointer, alternating
  by day of the week — every call site becomes a method-set question.
  Consistency, with `String()` as the standing exception.
- **Pointer receiver on a value-like type.** A `Date` with pointer-receiver
  getters cannot be used as a map value, an interface value, or a struct
  field without friction everywhere. Identity-free types earn value
  receivers.
- **Copying identity types.** Passing a counter or buffer by value
  duplicates its state; subsequent behaviour is a coin flip between the
  copies. If copying is wrong, pointer receivers are the first signal —
  and the type's documentation should say so.
- **Expecting assignment to take an address.** `var s Store = MemoryStore{}`
  where `Save` is a pointer method fails at the assignment, not the
  call. Chapter 1's assertion shows it; this chapter explained it.


> ***Watch out.***
>
> 
>   When a program "mysteriously" prints a struct dump instead of your
>   format, or an interface assignment fails for a type you **know** has the
>   method, do not debug the logic — print the method set question first:
>   which receiver, which value form, is it addressable? Method sets cause
>   a large share of early-Go confusion and yield to a ten-second check.
> 


### Summary

Method sets are mechanical: `T` has the value methods, `*T` has
everything, interfaces check the value you hand them. Calls enjoy an
address-taking courtesy that assignments, map values, and interface
extractions do not. Choose receivers by mutation, size, and identity —
consistently, with `String()` on a value receiver — and the whole rule
set stops being trivia and becomes a design tool.


> ***Key points.***
>
> 
>   - Method set of `T`: value-receiver methods. Of `*T`: all methods.
>   - Address-of sugar applies to calls, never to interface assignment.
>   - Pointer receivers for: mutation, size, consistency/identity.
>   - Map values and interface extractions are not addressable — copy
>     out and back, or store pointers.
>   - `String()` takes a value receiver. Always.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself). Chapter 2's
talk continues to repay attention here: receivers and nil are the same
conversation.
