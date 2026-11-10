## Chapter 13 — Structs I: modelling data

**Objectives.** Define structs for the project's domain; use keyed literals, the zero value, field tags (awareness) and struct comparability deliberately. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### A struct is a product of fields

A struct type groups named fields of possibly different types into one value:

```go
type Task struct {
	ID     int
	Title  string
	Status Status
}
```

The project's entire domain is two such types — `Task` (an item with lifecycle) and `Link` (a code, a URL, a visit count) — designed here and carried, unchanged in shape, into the storage and CLI sessions. Design stance for this programme: structs model **data with meaning**; behaviour arrives in Session 14 as methods; persistence arrives as explicit encoding in Session 18.

Construction rules that matter daily:

- **Keyed literals** name the fields (`Task{ID: 1, Title: "write", Status: StatusPending}`): readable, robust against field reordering, and the only form allowed for structs from other packages. Unkeyed literals (`Task{1, "write", 0}`) compile for same-package structs and become a maintenance trap the day a field is added — treat them as forbidden in this programme.
- **Omitted fields take zero values.** `Task{Title: "x"}` has ID 0 and Status pending. Combined with Session 4's guarantee, a partially built struct is still a **valid** struct.
- Field order in the declaration affects memory layout (alignment padding) — an awareness point for now; order fields for readability, and let GO204 worry about the bytes.

#### Comparability and copying

Structs whose fields are all comparable are themselves comparable with `==` (Example 13.1) — a slice or map field anywhere inside destroys that. Structs are values: assignment and argument passing copy the whole struct. For small structs that is cheap and clarifying; for large ones you pass pointers (Session 15 decides case by case). Note what copying **means** for a struct containing a slice or map field: the header is copied, the elements are shared — Session 10's rule, one level up.

#### Tags: metadata on fields

A field may carry a **tag** — a string literal after the field:

```go
type Config struct {
	Name string `json:"name"`
}
```

Tags are inert strings until some package reads them via reflection. This course shows one in the example for recognition only: the JSON machinery that consumes `json` tags is GO103's subject, across the seam. In GO101 your persistence is your own plain-text format, and it needs no tags.

### Worked example

#### Example 13.1 — The domain, as values

```go
// Example 13.1 — the project's domain model: plain structs, as values.
package main

import "fmt"

type Status int

const (
	StatusPending Status = iota
	StatusActive
	StatusDone
)

// Task is one to-do item. Small and comparable: all fields are.
type Task struct {
	ID     int
	Title  string
	Status Status
}

// Link is one shortened URL with its visit count.
type Link struct {
	Code   string
	URL    string
	Visits int
}

func main() {
	// Keyed literal: fields named, order-proof, subset allowed.
	t := Task{ID: 1, Title: "write report", Status: StatusPending}
	fmt.Println(t)

	// Zero value: a valid, usable Task — pending, empty title, ID 0.
	var zero Task
	fmt.Println("zero:", zero)

	l := Link{Code: "1", URL: "https://go.dev", Visits: 3}
	fmt.Println(l)

	// Comparable structs: == compares field by field.
	same := Task{ID: 1, Title: "write report", Status: StatusPending}
	fmt.Println("t == same:", t == same)
}
```

Output:

```text
{1 write report 0}
zero: {0  0}
{1 https://go.dev 3}
t == same: true
```

`fmt` prints structs positionally (`{1 write report 0}`) — use `%+v` when debugging to see field names. The zero `Task` prints two spaces where the empty title sits: a real value, not a null. Go has no null object for structs; a `Task` is always a `Task`.

### Guided lab

1. Draft the domain on paper first: for `Task` and `Link`, list fields with types and one-line justifications; mark which fields have meaningful zero values (all should).
2. Implement the types; construct values three ways (full keyed literal, partial literal, `var` + field assignment) and print each with `%v` and `%+v`. 

> ***Guided lab.***
>
> Expected: `%+v` shows field names; the partial literal's omitted fields show their zero values.


3. Break comparability on purpose: add a `Tags []string` field to a scratch copy of `Task` and attempt `==`. Read the compiler's refusal, then remove the field. In your notes: which single field in the real project would destroy comparability if its type changed, and to what? (Consider `Link` carefully — all its fields are comparable today.)

### Practice exercises

- **Exercise 13.1 (core).** Define `Point{X, Y int}` and `Rect{Min, Max Point}` (struct in struct); construct a rectangle and print its width and height computed from the points.
- **Exercise 13.2 (core).** Copy-with-change: from a `Task`, produce a variant with a different `Status` in two statements; print both to prove the first is untouched.
- **Exercise 13.3 (core).** Build a `[]Task` of four items with keyed literals and print those that are `StatusDone` (loop + if — no methods yet).
- **Exercise 13.4 (stretch).** Define `Event{At string; Kind string}` in a struct with a tag-shaped field (any string tag, e.g. `note:"primary"`) and print the struct; in a comment, state what consumes tags and why this course does not (the GO103 seam).

Solutions are in the appendix (Appendix A, Chapter 13).

### Common errors and pitfalls

- **Unkeyed literals in maintained code.** They silently reinterpret when fields are added or reordered. Keyed, always.
- **Comparing structs that contain slices/maps.** A compile error — compare with `slices.Equal` field-wise or `reflect.DeepEqual` (the latter is a testing tool, mainly — GO105).
- **Treating a struct copy as deep.** A copied struct shares its slices' and maps' contents. Deep copies are deliberate constructions, not defaults.
- **Pointer sprawl by habit.** Not every struct needs `*Task` everywhere; small value structs passed by value are simpler and often faster. Session 15 gives the decision rules — do not pre-apply them.

### Session summary

Structs are comparable-when-their-fields-are, copy-on-assignment values, constructed with keyed literals, always valid at their zero value. The project's `Task` and `Link` are modelled here and will not change shape for the rest of the course.


> ***Key points.***
>
> 
> - Keyed literals only; omitted fields are zero values, and zero values are valid.
> - Struct `==` exists iff every field is comparable.
> - Copying a struct copies fields — slice/map fields still share their contents.
> - Tags are metadata for other packages (JSON is GO103); GO101 needs none.
> 


### Recommended videos

- **Learn Go Programming - Golang Tutorial for Beginners** — Michael Van Sickle (freeCodeCamp.org) — https://www.youtube.com/watch?v=YS4e4q9oBaU — the chapter at 2:17:20 (maps and structs) builds structs in this style.
- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 2:53:20 (structs and custom types) arrives at the same domain-modelling shape.
