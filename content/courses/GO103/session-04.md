## Chapter 4 — Interface embedding, assertions, and type switches

**Objectives.** By the end of this session you can: compose a larger
interface from smaller ones by embedding; recover a concrete type from
an interface with a type assertion — safely, with the comma-ok form; use
a type switch to handle a closed set of dynamic types; and recognise
assertion-heavy code as a design smell with a specific remedy.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### Interface embedding

Interfaces embed like structs do. `io.ReadWriter` is defined in the
standard library as, in effect:

```go
type ReadWriter interface {
	Reader
	Writer
}
```
**(fragment)**

The embedded interfaces contribute their method sets; the composed
interface is the union. This is how Chapter 1's small interfaces scale:
consumers with narrow needs take the pieces, consumers with broad needs
take the composition, and implementers satisfy whichever they are handed
— because satisfaction is per-method-set, one good implementation serves
all three levels at once (Worked Example 1).

Rules worth knowing: an interface may embed other interfaces (and, since
Go 1.14, method lists may overlap provided the signatures agree);
embedding a **non-interface** type into an interface is how constraints
are built — that is Chapter 14's territory, and such interfaces cannot
be used as ordinary value types. Within this chapter, embedding is only
ever interface-into-interface.

#### The empty interface: `any`

`any` — the alias for `interface{}` — is the interface with no methods,
satisfied by every type. It is the typesystem's trapdoor: a value of
type `any` makes no promises, so the compiler can verify nothing about
what you do with it, and every use must recover the concrete type at run
time. There are legitimate homes for it: data whose shape is genuinely
open (decoding arbitrary JSON in Chapter 23), heterogeneous containers
at system boundaries, reflection-driven libraries. In ordinary domain
code, a parameter of type `any` where a two-method interface would do
is a small act of giving up. Pike's proverb applies again: `interface{}`
says nothing.

#### Type assertions

An assertion `v.(T)` asks an interface value for its dynamic type. It
comes in two forms, and the difference is a panic:

- **Single-value form:** `t := v.(Task)` — if the dynamic type is not
  `Task`, the program panics: the runtime error names both types
  (`interface conversion: interface {} is main.TaskDone, not
  main.LinkAdded`, captured in Worked Example 2).
- **Comma-ok form:** `t, ok := v.(Task)` — no panic; `ok` reports whether
  the assertion held, and `t` is `Task`'s zero value when it did not.

Use the single-value form only when failure is genuinely impossible and
a panic is the right response (a bug, caught immediately). Everywhere
else — everywhere a value arrived from outside your control — comma-ok.

A related form, `v.(type)`, is legal only as a switch head, which brings
us to the tool assertions are usually reaching for.

#### Type switches

```go
switch ev := e.(type) {
case TaskCreated:
	// ev is a TaskCreated here
case TaskDone:
	// ev is a TaskDone here
default:
	// ev is still the original interface type
}
```
**(fragment)**

A type switch handles a **closed** set of dynamic types in one statement,
with the variable re-typed per case. It is the right tool at genuine
boundaries — event dispatch, decoding variants, test helpers — anywhere
the set of cases is finite, known, and owned by the same code that
switches.

#### The smell: assertions where a method belongs

Both tools extract type knowledge at run time, which means both tools
can be a symptom. If a function asserts its parameter to three concrete
types to call three different methods, the design is missing an
interface with one method that all three types implement — the compiler
could then check the whole arrangement statically, and adding a fourth
type would not require editing the function. The rule of thumb: an
assertion is justified when the **caller** legitimately cannot know the
type (it came from a boundary); it is a smell when the **callee** is
recovering information the type system was perfectly placed to carry.
This session's lab makes you do the rewrite once, by hand, so the
difference is in your fingers, not just your notes.

### Worked example 1 — composed interfaces over one implementation

```go
// Chapter 4, Example 1: interface embedding — larger contracts composed
// from smaller ones, the way io.ReadWriter is Reader + Writer.
package main

import "fmt"

type Task struct {
	ID    int
	Title string
}

// Reader is the read half of the store contract.
type Reader interface {
	Load(id int) (Task, error)
	List() []Task
}

// Writer is the write half.
type Writer interface {
	Save(t Task) error
	Delete(id int) error
}

// ReadWriter is composed by embedding — it lists no methods of its own.
type ReadWriter interface {
	Reader
	Writer
}

// memoryStore implements all four methods, so it satisfies all three
// interfaces. Consumers ask for the smallest one they need.
type memoryStore struct{ tasks []Task }

func (m *memoryStore) Save(t Task) error {
	m.tasks = append(m.tasks, t)
	return nil
}

func (m *memoryStore) Load(id int) (Task, error) {
	for _, t := range m.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return Task{}, fmt.Errorf("task %d not found", id)
}

func (m *memoryStore) List() []Task { return m.tasks }

func (m *memoryStore) Delete(id int) error {
	for i, t := range m.tasks {
		if t.ID == id {
			m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

var _ ReadWriter = (*memoryStore)(nil)

// countTasks needs only the read half — it cannot delete anything,
// because its parameter type has no Delete method.
func countTasks(r Reader) int { return len(r.List()) }

func main() {
	var rw ReadWriter = &memoryStore{}
	_ = rw.Save(Task{ID: 1, Title: "Write the GO103 pack"})
	_ = rw.Save(Task{ID: 2, Title: "Review pull requests"})
	fmt.Println("count via Reader:", countTasks(rw))
	_ = rw.Delete(1)
	fmt.Println("after delete:", rw.List())
}
```

Output:

```
count via Reader: 2
after delete: [{2 Review pull requests}]
```

One implementation, three contracts. `countTasks` receives the
`ReadWriter` value as a `Reader` — widening and narrowing between
interfaces that share methods is just assignment, checked statically.
The guarantee "this function cannot delete" is not a promise in a
comment; it is the type of its parameter.

### Worked example 2 — assertions and a type switch, with the panic shown

```go
// Chapter 4, Example 2: type assertions, the comma-ok form, type
// switches — and the panic that the single-value form hides.
package main

import "fmt"

// Events flowing through an import pipeline, as values of type any.
type TaskCreated struct{ Title string }
type TaskDone struct{ ID int }
type LinkAdded struct{ Slug string }

// Describe renders an event. A type switch states every case in one
// place; the default arm is where unknown events land safely.
func Describe(e any) string {
	switch ev := e.(type) {
	case TaskCreated:
		return "created task " + ev.Title
	case TaskDone:
		return fmt.Sprintf("completed task %d", ev.ID)
	case LinkAdded:
		return "added link /" + ev.Slug
	default:
		return fmt.Sprintf("unknown event of type %T", e)
	}
}

func main() {
	events := []any{
		TaskCreated{Title: "Write the GO103 pack"},
		TaskDone{ID: 1},
		LinkAdded{Slug: "go-doc"},
		"a stray string",
	}
	for _, e := range events {
		fmt.Println(Describe(e))
	}

	// Comma-ok assertion: no panic, just a boolean.
	var v any = TaskDone{ID: 7}
	if d, ok := v.(TaskDone); ok {
		fmt.Println("asserted TaskDone with ID", d.ID)
	}
	if _, ok := v.(LinkAdded); !ok {
		fmt.Println("not a LinkAdded — and nobody panicked")
	}

	// The single-value form panics on a wrong guess. Recovered here so
	// the message can be printed; in real code, prefer comma-ok.
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("single-value assertion panicked:", r)
			}
		}()
		_ = v.(LinkAdded) // wrong dynamic type
	}()
}
```

Output:

```
created task Write the GO103 pack
completed task 1
added link /go-doc
unknown event of type string
asserted TaskDone with ID 7
not a LinkAdded — and nobody panicked
single-value assertion panicked: interface conversion: interface {} is main.TaskDone, not main.LinkAdded
```

Three lessons in one run. The `default` arm keeps the switch total — a
stray string degrades to a labelled line instead of a crash, which is
the posture you want at input boundaries. The comma-ok assertions cost
one `if` each and cannot panic. And the final line is the panic the
single-value form was hiding, message and all: notice it tells you the
actual dynamic type, which is the debugging information you would want —
at the price of a crashed program.

### Guided lab — build ReadWriteStore, then de-assert

1. In your task manager, split your `Store` interface (from Session 1)
   into `TaskReader` and `TaskWriter` halves along the read/write line,
   and compose a `TaskStore` from them by embedding. Existing code that
   took the whole interface should keep compiling against the composed
   one.
2. Find one function that currently takes the full store but calls only
   read methods; narrow its parameter to `TaskReader`.


> ***Guided lab.***
>
> 
>   The program builds unchanged in behaviour, at least one consumer now
>   depends on the read half only, and your concrete store type did not
>   change at all.
> 


3. Write `Describe` (a type switch over your task, link, and any other
   two shapes your program distinguishes) and run it over a mixed slice.
4. Now the de-assertion drill: take the version of an event handler you
   would naturally write with an assertion chain (`if _, ok := e.(A);
   ok { ... } else if ...`), and rewrite it so the behaviour lives in a
   method on an interface the event types implement. Keep both versions.
   In two or three sentences, record which is easier to extend with a
   new event type, and why.

### Practice exercises

1. **(core)** Compose a `ReadWriter` interface from `Reader` and `Writer`
   halves for a simple in-memory buffer type; prove with an assertion
   variable that your type satisfies the composed interface, and use a
   value of it through each half separately.
2. **(core)** Write `stringsOnly([]any) []string` using comma-ok
   assertions — no panics on any input, including nils.
3. **(core)** Write a `census` function using a type switch that counts
   ints, strings, and everything else in a `[]any`.
4. **(stretch)** Rewrite an assertion chain (three types, three different
   behaviours) as a single interface method, as in the lab. Present both
   versions and a sentence on what the rewrite bought.

### Common errors and pitfalls

- **Single-value assertions on untrusted values.** If the value came from
  a file, a network, or another package, the comma-ok form is not
  optional caution; it is the correct form.
- *Type switches without a `default`.* A closed set stays closed only
  until someone adds a case. Decide what unknown means — ignore, log, or
  error — and write the arm.
- **Asserting to concrete types to dodge an interface.** Each assertion
  re-couples code the interface existed to decouple, and the compiler
  stops helping. See the smell section — add the method.
- *Using `any` as a parameter type "for flexibility".* You have not made
  the function flexible; you have moved its type errors to run time and
  its documentation into your head.
- **Forgetting that assertion to an interface is also possible.** `v.(io.Reader)`
  checks behaviour, not concreteness, and is often the most useful
  assertion of all — comma-ok, of course.


> ***Watch out.***
>
> 
>   A panic from a failed assertion is a runtime type error in a language
>   whose whole pitch is catching type errors at compile time. Treat
>   every single-value assertion in review as a claim — "this cannot
>   fail" — and make the author prove it or downgrade it to comma-ok.
> 


### Summary

Interfaces compose by embedding, up from Chapter 1's small pieces.
Assertions and type switches recover concrete types from interfaces at
boundaries where the type genuinely is not statically known — with
comma-ok as the safe form and the panic as the price of the other. And
when assertions start accumulating inside ordinary logic, the missing
interface method is the real fix.


> ***Key points.***
>
> 
>   - Compose big interfaces from small ones by embedding; implementers
>     satisfy each level independently.
>   - `any` makes no promises; use it at genuine boundaries only.
>   - Comma-ok assertions cannot panic. Single-value assertions can, and
>     the runtime message names both types when they do.
>   - Type switches handle closed sets; always decide the `default`.
>   - Repeated assertions in business logic = a missing interface method.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself). The chapter
stands alone without one.
