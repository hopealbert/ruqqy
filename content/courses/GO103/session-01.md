## Chapter 1 — Interfaces as behaviour contracts

**Objectives.** By the end of this session you can: define an interface as a
method set and state how a type comes to satisfy it; explain why Go
interfaces are usually one to three methods; place an interface in the
package that consumes it, not the package that implements it; and apply
the working rule **accept interfaces, return concrete types**.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### An interface is a method set, nothing more

An interface type in Go is a list of method signatures. That is the whole
definition, and everything distinctive about Go's design follows from it:

```go
type Store interface {
	Save(t Task) error
	Load(id int) (Task, error)
	List() []Task
}
```
**(fragment)**

A type satisfies the interface if its method set contains those methods
— same names, same signatures. There is no registration step. If you are
coming from Java or C#, the absence of an `implements` clause feels like
a missing feature; it is the opposite. Because satisfaction is
**structural** (checked from the shape of the type, not from a declaration
on it), a type can satisfy an interface that was written later, in a
different package, by a different author, without the type's code changing
at all. The standard library exploits this constantly: your GO101 types
already satisfy interfaces you have never seen.

The compiler checks satisfaction at the point of assignment or argument
passing. Fail, and it names exactly what is missing:

```
./main.go:21:9: cannot use &HalfStore{} (value of type *HalfStore) as Store value in argument to report: *HalfStore does not implement Store (missing method List)
```

That precision is deliberate. The interface is a contract between the
code that needs behaviour and the code that provides it, and the compiler
is the contract's enforcement officer.

#### Why small interfaces win

Look at the interfaces the standard library is built from. `error` has
one method. `io.Reader` has one. `io.Writer` has one. `fmt.Stringer` has
one. `sort.Interface` — one of the larger famous ones — has three. This
is not minimalism for its own sake; three forces push towards small:

- **Satisfaction gets easier.** Every method you add to an interface is a
  method every implementer must write and every test double must fake.
  A one-method interface is satisfied by types that were never designed
  for it.
- **Consumers stay honest.** A function that accepts a ten-method interface
  but calls two methods is lying about its needs, and every caller must
  supply the other eight. Rob Pike's proverb states the limit case: the
  bigger the interface, the weaker the abstraction.
- **Composition stays open.** Small interfaces combine into larger ones by
  embedding (Chapter 4). A fat interface cannot be taken apart.

The practical rule: an interface should describe *one job its consumer
needs done*. Define the largest interface you actually call every method
of — which, in real code, is usually one to three methods.

#### Define consumer-side interfaces

Because satisfaction needs no declaration, the interface belongs with
the code that **uses** the behaviour. This inverts the habit from class-based
languages, where the abstraction ships with the implementation.

Consumer-side definition buys three things. First, each consumer asks for
exactly its own slice: the report code in Example 1 needs `Save`, `Load`,
and `List`; a future export feature may need only `List`, and it can say
so with its own one-method interface without touching the storage package.
Second, the implementing package stays free of abstractions it does not
need — it exports concrete types and lets a hundred consumers define a
hundred interfaces against them. Third, test doubles get cheap: a fake
only has to implement the methods of the small interface the code under
test actually consumes. GO104 builds its entire doubling strategy on this
point, using the interfaces you define in this course.

The producer-side habit — an interface exported next to every concrete
type, "for flexibility" — is called **interface pollution**. It creates
abstractions before anyone knows what varies, and it couples consumers to
methods they never call. Go's convention is the reverse: **discover**
interfaces from real seams. Two implementations in use, or one
implementation plus test doubles, is a seam. A single concrete type used
in a single way is not.

#### Accept interfaces, return concrete types

The twin rule governs function signatures:

- **Parameters:** accept the smallest interface that covers what the
  function calls. Callers can then pass anything that fits — today's
  store, tomorrow's decorator, a test fake.
- **Return values:** return the concrete type. The caller receives the
  full API of the thing, not the slice your interface happened to name,
  and remains free to assign it to any interface they define. A
  constructor that returns an interface hides the concrete type forever
  and forces every caller to live inside your guess about their needs.

There are honourable exceptions — factory functions whose whole purpose
is to hide which implementation you get, and the `error` return, which is
an interface by design. Chapter 2 will show why `error` must be one.
Treat exceptions as exceptions: they should be rare enough to remark on.

#### Naming

Interface names describe the behaviour, and one-method interfaces are
named for the method plus `-er`: `Reader`, `Writer`, `Stringer`,
`Closer`. If you cannot name an interface with an `-er` word or a clear
job noun (`Store`, `Cache`), that is often a sign it bundles unrelated
jobs and should be split. Avoid names that merely restate a type
(`TaskInterface`) and package stutter in interface names — inside package
`store`, the interface is `store.Store`, not `store.StoreInterface`.

### Worked example 1 — satisfaction with no declaration

A complete program: an interface defined by the consumer, an
implementation that never mentions it, and compile-time assertions that
keep both honest.

```go
// Chapter 1, Example 1: an interface is a method set, satisfied implicitly.
//
// There is no "implements" keyword anywhere in this file. MemoryStore
// satisfies Store because it has the right methods — nothing more.
package main

import "fmt"

// Task is the running project's central type, reduced to the essentials.
type Task struct {
	ID    int
	Title string
	Done  bool
}

// String makes Task satisfy fmt.Stringer — again, with no declaration.
func (t Task) String() string {
	mark := " "
	if t.Done {
		mark = "x"
	}
	return fmt.Sprintf("[%s] %d. %s", mark, t.ID, t.Title)
}

// Store is defined here, in the consuming code, with exactly the three
// operations this program needs from persistence.
type Store interface {
	Save(t Task) error
	Load(id int) (Task, error)
	List() []Task
}

// MemoryStore is one implementation: a slice in memory.
type MemoryStore struct {
	tasks []Task
}

func (m *MemoryStore) Save(t Task) error {
	m.tasks = append(m.tasks, t)
	return nil
}

func (m *MemoryStore) Load(id int) (Task, error) {
	for _, t := range m.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return Task{}, fmt.Errorf("task %d not found", id)
}

func (m *MemoryStore) List() []Task { return m.tasks }

// Compile-time assertions: if either type ever stops satisfying its
// interface, the build breaks here, next to the claim, not at a call site.
var (
	_ Store        = (*MemoryStore)(nil)
	_ fmt.Stringer = Task{}
)

// report depends on the interface, never on the concrete store.
func report(s Store) {
	for _, t := range s.List() {
		fmt.Println(t) // calls Task.String via fmt.Stringer
	}
}

func main() {
	var s Store = &MemoryStore{}
	_ = s.Save(Task{ID: 1, Title: "Write the GO103 pack"})
	_ = s.Save(Task{ID: 2, Title: "Review pull requests", Done: true})

	report(s)

	one, err := s.Load(2)
	fmt.Println("loaded:", one, "| err:", err)

	_, err = s.Load(99)
	fmt.Println("missing:", err)
}
```

Output:

```
[ ] 1. Write the GO103 pack
[x] 2. Review pull requests
loaded: [x] 2. Review pull requests | err: <nil>
missing: task 99 not found
```

Read the program the way the compiler does. `MemoryStore` is declared a
`Store` nowhere; the assignment `var s Store = &MemoryStore{}` is where
the claim is tested, and it passes because the three methods exist with
the right signatures on the pointer (Chapter 5 explains why the pointer
matters). The two `var _` assertions turn that incidental fact into a
maintained guarantee: delete `List` six months from now and the build
fails on the assertion line with the compiler's "missing method List"
message, in the package that made the promise.

The second interface, `fmt.Stringer`, is satisfied by `Task` for a
different consumer — the `fmt` package — which knows nothing about task
managers. One type, two contracts, zero coupling between them. That is
the structural-satisfaction dividend.

Note also what `report` cannot do: it cannot reach any other method
`MemoryStore` might grow later. The interface is the whole surface.
Writing functions against interfaces is how Go programs stay decoupled
without frameworks, containers, or annotations.

### Worked example 2 — one method buys the decorator pattern

Small interfaces compose with the whole ecosystem. `io.Writer` is one
method, so wrapping a writer takes one method too:

```go
// Chapter 1, Example 2: the standard library's small interfaces compose.
//
// CountingWriter satisfies io.Writer. Because it does, it can be wrapped
// by anything that writes, and it can wrap anything that writes — the
// decorator pattern falls out of one method.
package main

import (
	"bytes"
	"fmt"
	"io"
)

// CountingWriter counts the bytes that pass through it.
type CountingWriter struct {
	W     io.Writer // the writer being decorated
	Count int
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.W.Write(p)
	c.Count += n
	return n, err
}

var _ io.Writer = (*CountingWriter)(nil)

func main() {
	var buf bytes.Buffer
	cw := &CountingWriter{W: &buf}

	// fmt.Fprintf accepts any io.Writer — including ours.
	fmt.Fprintf(cw, "added task %d: %s\n", 1, "Write the GO103 pack")
	fmt.Fprintf(cw, "added task %d: %s\n", 2, "Review pull requests")

	fmt.Printf("bytes counted: %d\n", cw.Count)
	fmt.Printf("buffer holds:\n%s", buf.String())
}
```

Output:

```
bytes counted: 70
buffer holds:
added task 1: Write the GO103 pack
added task 2: Review pull requests
```

`CountingWriter` works with `fmt.Fprintf` here, and it would work
unchanged with a file, a network connection, or an HTTP response in
GO106 — because all of those are also `io.Writer`. One-method interfaces
are the standard library's universal adapters. Chapter 19 is devoted to
what that buys you.

There is a subtlety in `Write` worth carrying forward: it returns the
count from the wrapped writer and accumulates only what was actually
written. When the wrapped write is partial (it returns `n < len(p)` with
an error), the count stays truthful. Interface contracts include the
fine print — `io.Writer`'s documentation says a `Write` returning
`n < len(p)` must return an error, and decorators inherit the obligation.

### Guided lab — extract the Store interface from your task manager

Work in your Block 1 task manager repository. Your CLI currently talks to
its storage code concretely (a struct, package-level functions, or direct
file calls — Block 1 styles varied). You are going to find the interface
that is already latent in that code.

1. List every storage operation your program actually performs: grep your
   main package for calls into the storage code and write the list down.
   Typical Block 1 lists are: add/save, load one, list all, mark done,
   delete. Operations on the list that nothing calls do not go in the
   interface.
2. Declare the **consumer-side** interface (in the package with `main`),
   with one method per operation from your list, named for the job
   (`Store` is a good name). Keep signatures exactly as the existing code
   uses them; this session is about the seam, not redesign.
3. Change one call path — the list command is a good start — to go
   through a variable of the interface type, initialised in `main` with
   the existing implementation.
4. Add a compile-time assertion for your implementation.
5. Route the remaining commands through the interface the same way.


> ***Guided lab.***
>
> 
>   After step 3, the program builds and `list` behaves exactly as before.
>   After step 5, `grep` for the concrete store type's name in your main
>   package should find it only in the construction line and the assertion.
> 


6. Write the design note the outline asks for: for each method in the
   interface, one line on which command needs it. Any method you cannot
   justify this way comes out.


> ***Guided lab.***
>
> 
>   Deliverable check: the interface has no method without a named caller,
>   the assertion compiles, and the program's observable behaviour is
>   unchanged from your Block 1 transcripts.
> 


### Practice exercises

Solutions are in Appendix A. Attempt each before looking.

1. **(core)** Define a one-method interface `Notifier` with method
   `Notify(msg string) error`. Implement it with an `EmailNotifier` type
   that prints the notification. Add a compile-time assertion, and a
   function `alert(n Notifier, msg string)` that uses only the interface.
2. **(core)** Write an `UpperWriter` that satisfies `io.Writer`, wraps
   another `io.Writer`, and upper-cases everything passing through it.
   Be careful about which byte count you return, and about not mutating
   the caller's slice.
3. **(core)** A function `report` needs to save tasks and list them, but
   never delete. Given a store type with `Save`, `List`, and `Delete`
   methods, write the smallest interface `report` should accept, and the
   code that uses it.
4. **(stretch)** Make one type satisfy `error` and another satisfy
   `fmt.Stringer`, with compile-time assertions for both, in a single
   program that prints a value of each through its interface.

### Common errors and pitfalls

- **Defining the interface next to the implementation.** Nothing breaks —
  that is what makes it insidious. The cost arrives when a second consumer
  needs a different slice and must either widen your interface or bypass
  it. Define interfaces where they are consumed.
- **One interface per type, declared in advance.** If a type has exactly
  one implementation and no test double, an interface for it is pure
  ceremony: every change must be made twice. Discover interfaces at
  seams; do not manufacture them.
- **Returning interfaces from constructors.** `func NewStore() Store`
  hides the concrete type and everything else it can do. Return
  `*MemoryStore`; let each caller decide which interface to view it
  through.
- **Assuming satisfaction is checked at the type declaration.** It is
  checked at assignment. That is why the `var _ Iface = (*T)(nil)`
  assertion idiom exists: it moves the check to a place of your choosing.
- **Forgetting the pointer.** An interface value holding a `T` only has
  `T`'s value-receiver methods in its method set. The compiler's message
  (missing method …) is the symptom; Chapter 5 is the full treatment.


> ***Watch out.***
>
> 
>   A fat interface is technical debt denominated in other people's time:
>   every implementer, every fake, and every reader pays for methods only
>   you use. When in doubt, split it — consumers can always embed the
>   pieces back together (Chapter 4).
> 


### Summary

An interface is a method set; satisfaction is structural and checked at
assignment; small interfaces are easier to satisfy, compose, and fake;
interfaces belong to consumers; functions accept interfaces and return
concrete types. None of this is etiquette — each rule falls directly out
of how the compiler and the standard library work.


> ***Key points.***
>
> 
>   - Interface = method set. No `implements`, no registration.
>   - One to three methods is the normal size; `error`, `io.Reader`,
>     and `fmt.Stringer` each have one.
>   - Define consumer-side interfaces; discover them at real
>     seams (two implementations, or one plus test doubles).
>   - Accept interfaces, return concrete types.
>   - Assert satisfaction at compile time with `var _ Iface = (*T)(nil)`.
> 


### Recommended videos

- **Gopherfest 2015 | Go Proverbs with Rob Pike** — Rob Pike, ≈22 min.
  https://www.youtube.com/watch?v=PAAkCSZUG1c — Watch for "the bigger
  the interface, the weaker the abstraction" and "interface{} says
  nothing": this chapter's design rules in their original form.
