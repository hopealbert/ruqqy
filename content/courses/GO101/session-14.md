## Chapter 14 — Methods and receiver choice

**Objectives.** Attach methods to named types; choose value versus pointer receivers deliberately; use `String()`-style methods and constructor conventions. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### A method is a function with a receiver

Go has no classes. Behaviour attaches to any named type declared in the same package via a **receiver**:

```go
func (t Task) IsDone() bool        // value receiver
func (t *Task) MarkDone()          // pointer receiver
```

The receiver appears between `func` and the name; the method is called as `t.IsDone()`. Methods can be defined on any named type in the package — including non-struct types like the project's `Status int`, which gains its `Describe()` here. You cannot define methods on types from other packages, nor on unnamed or pointer types themselves; that boundary keeps method sets coherent.

#### The receiver decision

This is the choice the whole session turns on:

- **Pointer receiver** (`*T`): the method can mutate the value; it receives the same value, not a copy. Required if any method must mutate — and consistency then argues for pointer receivers on **all** methods of that type, because mixing leads to method-set surprises (a `T` value stored somewhere only exposes value methods).
- **Value receiver** (`T`): the method gets a copy; it cannot mutate the original (Example 14.2 shows a mutation silently evaporating). Right for small, immutable-feeling types: queries, formatting, computed views.

Decision rules used throughout this programme: mutating method → pointer receiver. Type contains a mutex/slice-header-you-reassign/noCopy-ish state → pointer. Small pure query → value is fine. When in doubt on a domain type, pointer receivers everywhere keep the set uniform. Note that Go auto-takes addresses for addressable values (`t.MarkDone()` on a `Task` variable works), so pointer-receiver methods are not awkward to call — but a `Task` inside an interface or a map value is **not addressable**, and pointer methods disappear from its callable set. That sentence becomes critical in GO103; plant it now.

#### String() and constructors

A method `String() string` on your type is picked up automatically by `fmt`: printing the value uses it. It is the first interface you meet — unnamed and everywhere (GO103 names it: `fmt.Stringer`). Use it for display forms like the project's task lines.

Go has no constructors; the convention is a function `NewX(...)` in the type's package when zero values are not enough or validation is needed. When the zero value **is** ready (Session 13's design goal), skip the constructor theatre — `New` earns its existence only by adding guarantees.

### Worked examples

#### Example 14.1 — Methods on the domain types

```go
// Example 14.1 — methods on the domain types: queries by value,
// mutations through pointers, and a String() for free display.
package main

import "fmt"

type Status int

const (
	StatusPending Status = iota
	StatusActive
	StatusDone
)

// Describe is a method on a non-struct named type.
func (s Status) Describe() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusActive:
		return "active"
	case StatusDone:
		return "done"
	}
	return "unknown"
}

type Task struct {
	ID     int
	Title  string
	Status Status
}

// Label is a value-receiver query: it cannot (and must not) mutate.
func (t Task) Label() string {
	return fmt.Sprintf("#%d [%s] %s", t.ID, t.Status.Describe(), t.Title)
}

// String makes fmt print tasks readably everywhere.
func (t Task) String() string { return t.Label() }

// MarkDone mutates: pointer receiver, or the change evaporates.
func (t *Task) MarkDone() { t.Status = StatusDone }

func main() {
	t := Task{ID: 1, Title: "write report", Status: StatusPending}
	fmt.Println(t) // uses String()
	t.MarkDone()
	fmt.Println("after MarkDone:", t.Label())
}
```

Output:

```text
#1 [pending] write report
after MarkDone: #1 [done] write report
```

`fmt.Println(t)` called `String()` without being told — the first taste of interface satisfaction by shape alone.

#### Example 14.2 — The value-receiver trap, live

```go
// Example 14.2 — a value receiver CANNOT mutate the caller's value.
package main

import "fmt"

type Counter struct{ N int }

// AddWrong has a value receiver: n is a copy; ++ dies with the copy.
func (c Counter) AddWrong() { c.N++ }

// Add has a pointer receiver: the mutation reaches the caller.
func (c *Counter) Add() { c.N++ }

func main() {
	c := Counter{}
	c.AddWrong()
	fmt.Println("after AddWrong:", c.N) // still 0 — silently
	c.Add()
	fmt.Println("after Add:     ", c.N) // 1
}
```

Output:

```text
after AddWrong: 0
after Add:      1
```

No warning, no error — the compiler considers `AddWrong` perfectly legal; it just cannot do what its name promises. When a method "does nothing", check the receiver before anything else. It is the single most common beginner bug in Go, and the reason this example exists.

### Guided lab

1. Add to the domain: `Link.RecordVisit()` (pointer — it mutates `Visits`), `Link.Summary()` (value — a query), and `Status` a complete method set. Then write down, per method, the receiver rule you applied. 

> ***Guided lab.***
>
> Expected: every mutator is on `*T`; queries may be on `T`; `Status` (small, immutable-feeling) uses value receivers throughout.


2. Reproduce Example 14.2 from memory, then "fix" it both ways: pointer receiver, and value receiver returning the new `Counter` — in your notes, state which fix the project's style prefers and why (uniform method sets; mutation reads as mutation).
3. Method-set probe: put a `Task` value into a `[]Task`, range it, and try to call the pointer method on the range variable — it works (the variable is addressable). Now store tasks in a `map[int]Task` and try to mutate one in place; read the compiler's "cannot assign" complaint and recall Session 12: map values are not addressable. Session 17's store design exists because of this probe.

### Practice exercises

- **Exercise 14.1 (core).** Give `Status` an `IsTerminal() bool` (true for done) with the receiver choice written in a comment.
- **Exercise 14.2 (core).** A `Rect` with `Area()` and `Perimeter()` (value receivers — say why), plus `Scale(f int)` (pointer — say why).
- **Exercise 14.3 (core).** Implement `String()` for `Link` producing `code -> url (N visits)`; print a slice of links with `%v`.
- **Exercise 14.4 (stretch).** A `Playlist`-style struct holding a slice, with `AddTrack(title)` and `Total()` methods; observe that a value receiver CAN append-mutate shared slice contents — and write the comment explaining why that does not contradict Example 14.2 (header copy, shared backing — Session 11).

Solutions are in the appendix (Appendix A, Chapter 14).

### Common errors and pitfalls

- **The silent value-receiver mutation.** Example 14.2. If a method should change the value, the receiver is a pointer — full stop.
- **Mixed receiver sets by accident.** Some methods on `T`, others on `*T`: values of `T` then expose only half the API, and interface satisfaction flips depending on how the value is held. Choose per-type and stay consistent.
- **Methods on foreign or unnamed types.** `func (s string) Shout()` is rejected ("cannot define new methods on non-local type"). Wrap in a named local type instead.
- **Expecting map values to be method-mutable.** `m[k].MarkDone()` does not compile. Fetch, mutate, store back — or store pointers (Session 17 picks deliberately).

### Session summary

Methods attach behaviour to named types via receivers. Pointer receivers mutate and define the uniform set for domain types; value receivers serve small pure queries. `String()` hooks into `fmt` by shape; constructors are plain `New` functions when zero values need help.


> ***Key points.***
>
> 
> - Mutator → pointer receiver. Query on a small type → value receiver is fine.
> - A value receiver's mutations die with its copy — silently.
> - Keep a type's receiver choice consistent; the method set depends on it.
> - `String() string` is used by `fmt` automatically.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 2:53:20 (structs and custom types) extends naturally into methods on those types.
- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the functions chapter at 4:21:30 plus the pointers chapter at 4:03:57 together motivate receiver choice; the next session is the pointer deep-dive itself.
