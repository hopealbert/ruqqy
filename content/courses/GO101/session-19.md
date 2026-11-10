## Chapter 19 — Multi-package organisation and documentation

**Objectives.** Restructure everything you have written into the project's package layout — `model`, `store`, `shorten`, thin `main` — and read your own API through `go doc`. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on. This is Block 1 of the Semester 1 running project; the full specification is in the Project section of this pack.

### Theory

#### The layout, and why each boundary exists

```text
taskman/
  go.mod            (module taskman, go 1.27)
  main.go           package main — flags, load/save, command table
  model/model.go    package model — Status, Task, Link + their methods
  store/store.go    package store — the task collection + its line format
  shorten/shorten.go package shorten — base-62 codes + the link collection
```

Every boundary answers a question from an earlier session:

- **model** depends on nothing. It is the vocabulary: `Status` (Session 5's enum + Session 14's `Describe`/`ParseStatus`), `Task`, `Link`. Session 3's rule — dependencies point one way — starts here: `store` and `shorten` import `model`; `model` imports nobody.
- **store** owns tasks: the slice-backed collection from Session 17, plus its own persistence (`Encode`/`DecodeTask` for Session 18's format). Persistence lives **with** the collection because the format is the collection's private detail.
- **shorten** owns links and the code scheme; Session 21 builds its insides. Today it exists as a package with the same store shape so the layout is complete.
- **main** is thin by design: parse flags, load, dispatch, print. Any logic that smells like domain behaviour belongs in a package; `main`'s job is translation between the terminal and the model.

#### Documentation is part of the build

The package comment on `model` and the doc comments on every exported name (Sessions 2 and 3's habits) pay off now: `go doc taskman/model` prints your API as its readers will see it. Make documentation a build gate, not an afterthought: if `go doc` output reads badly, the API probably **is** bad — names and comments are the same design act.

#### internal/, revisited honestly

Nothing in this project needs `internal/` — with one module and one binary, unexported names already hide everything worth hiding. `internal/` earns its place when a module is imported by **other people's** modules and some packages must stay unimportable. Know the mechanism (Exercise 19.4 builds one); do not sprinkle it where unexported suffices.

### Worked example

#### Example 19.1 — The model package, final form

```go
// Package model defines the domain types of the task manager:
// tasks and shortened links. It contains data and behaviour only —
// no storage, no command-line code — so every other package can use it.
package model

// Status is the state of a task, built with iota (Session 5).
type Status int

const (
	StatusPending Status = iota
	StatusActive
	StatusDone
)

// Describe renders the status for display.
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

// ParseStatus converts a display name back to a Status.
func ParseStatus(name string) (Status, bool) {
	switch name {
	case "pending":
		return StatusPending, true
	case "active":
		return StatusActive, true
	case "done":
		return StatusDone, true
	}
	return StatusPending, false
}

// Task is one to-do item. Its zero value is a valid pending task.
type Task struct {
	ID     int
	Title  string
	Status Status
}

// MarkDone moves the task to StatusDone (Session 14: pointer receiver,
// because the method mutates).
func (t *Task) MarkDone() {
	t.Status = StatusDone
}

// Link is one shortened URL with a visit counter.
type Link struct {
	Code   string
	URL    string
	Visits int
}
```

Every line is a previous session, landed: enum (5), methods (14), zero-value-valid struct (13), doc comments (2). The package is 59 lines; small packages with sharp boundaries are the goal, not a consolation.

#### Example 19.2 — Reading your API with go doc

Actual output of `go doc taskman/model` on the reference build:

```text
package model // import "taskman/model"

Package model defines the domain types of the task manager: tasks and shortened
links. It contains data and behaviour only — no storage, no command-line code —
so every other package can use it.

type Link struct{ ... }
type Status int
    const StatusPending Status = iota ...
    func ParseStatus(name string) (Status, bool)
type Task struct{ ... }
```

and `go doc taskman/model.Task`:

```text
package model // import "taskman/model"

type Task struct {
	ID     int
	Title  string
	Status Status
}
    Task is one to-do item. Its zero value is a valid pending task.

func (t *Task) MarkDone()
```

This is the exact view a consumer of your package gets — note that unexported details are invisible, and the constants collapse into one line. If a learner (or a future colleague) cannot understand your package from this page, the fix is in names and comments, not in a wiki.

### Guided lab

1. Perform the restructure: take your accumulated single-package code from Sessions 13–18 and move it into the layout above, package by package, compiling after each move. 

> ***Guided lab.***
>
> Expected: the program builds and behaves identically after every single move — small steps, green at each one. If a move breaks the build, the error names the import or visibility problem; fix by moving the missing piece or exporting deliberately, never by merging packages back.


2. Run `go doc` for each package and read the output as a stranger. Rewrite any comment that merely repeats the name (`// Add adds` earns nothing — say what it guarantees).
3. Draw the import graph (four boxes, arrows for imports) and verify it with `go list -f "{{.Imports}}" ./...`. 

> ***Guided lab.***
>
> Expected: arrows only main → {model, store, shorten}, store → model, shorten → model. Any other arrow is a design smell to justify or remove.


### Practice exercises

- **Exercise 19.1 (core).** Restructure a provided single-file program into `main` + one logic package; logic in the package, printing in main.
- **Exercise 19.2 (core).** Write a small package whose exported API is fully doc-commented, then read it with `go doc` and fix one comment that only repeated the name.
- **Exercise 19.3 (core).** Design package `validate` with `LooksLikeEmail(s string) bool` (deliberately simple rule, documented as such) and call it from main.
- **Exercise 19.4 (stretch).** Create an `internal/rules` package with a shared constant and import it from two places in the module; in a comment, state the rule that decides who **may** import it.

Solutions are in the appendix (Appendix A, Chapter 19).

### Common errors and pitfalls

- **Import cycles.** `model` importing `store` while `store` imports `model` is a compile error ("import cycle not allowed") — and a design signal: the shared concept belongs in the lower package. Keep the graph a DAG pointing at `model`.
- **One giant package "to keep it simple".** Simplicity lives in boundaries; a single package with forty files has none. The layout above is four packages because there are four responsibilities.
- **Exporting by default.** Every capital letter is a promise. Start unexported; export when a caller needs it, with a doc comment as the price of admission.
- **Package named after mechanics** (`utils`, `helpers`, `common`). Name packages for what they provide: `model`, `store`, `shorten` — a reader should predict contents from the import path.

### Session summary

The project is one module, four packages, dependencies pointing at `model`, a thin `main`, and documentation checked with `go doc` as a build gate. Sessions 20 and 21 now fill in the two halves — task commands, then the shortener — without changing the layout.


> ***Key points.***
>
> 
> - Layout: `model` (vocabulary) ← `store`, `shorten` (collections) ← `main` (terminal translation).
> - `go doc <pkg>` is your API's public face — read it as a stranger before calling a package done.
> - `internal/` is for multi-module audiences; unexported names suffice inside one module.
> 


### Recommended videos

- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 2:22:36 (organising code with packages) shows the same restructure in a larger app.
- **Go Modules, Versions and Workspaces, End to End** — Ghaznix — https://www.youtube.com/watch?v=24iRLLn5ico — the sections on packages (0:50) and `internal` are the direct companions.
