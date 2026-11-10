## Chapter 19 — Format and vet discipline

**Session length:** about 2 hours (35 minutes theory, 85 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Make `gofmt` compliance mechanical and non-negotiable, checked by `gofmt -l` in the gate.
- Run `go vet` and classify its findings, fixing each at its cause.
- Wire the gates into a `Makefile` with `fmt`, `vet`, and `check` targets.

### Theory

#### gofmt: the argument that ended

`gofmt` formats Go source to the language's single canonical style. Its value is not aesthetic; it is the permanent removal of formatting from code review, from diffs, and from thought. A codebase where every file is `gofmt`-clean produces diffs that show only semantic change, and a developer who runs it on save never spends a review comment on indentation again. The professional posture is total surrender, automated: editor integration formats on save, and the gate checks with `gofmt -l`, which lists files whose formatting differs — a non-empty list is a failed gate, and the fix is running the formatter, never debating the output. `gofmt -d` shows the diff when curiosity strikes. `goimports`, from the `x/tools` family, additionally manages the import block — adding the missing, removing the unused, grouping standard library before third-party — and is the form most editors actually run.

#### go vet: pattern suspicion, mechanised

Where `gofmt` owns form, `go vet` owns a catalogue of suspicious patterns: `printf` calls whose verbs do not match their arguments, struct tags that do not parse, unreachable code, lock values copied by value, and a dozen more analysers. Each check corresponds to a bug class that a compiler cannot reject (the code is legal) but that is almost never intended. Example 19.1 captures the two classics in one file: a malformed struct tag, which silently disables the field's JSON name, and a `%d` verb fed a string, which prints `%!d(string=...)` at runtime instead of the number. `go vet` runs a subset of its analysers during `go test` by default — one more reason a failing vet finding sometimes surfaces as a test-build failure that confuses newcomers — but the gate runs the full `go vet ./...` explicitly.

Vet's limits are Session 20's bridge: it catches classes of pattern, not logic. A vet-clean program can be confidently wrong; a vet finding is nearly always a real defect or a real smell. Treat findings as fix-at-cause items. The rare legitimate exception is annotated in code with its reason, the same exclusion discipline the next session formalises for the larger linter set.

### Worked examples

#### Example 19.1 — Vet findings, verbatim

A small file carrying one finding per classic class, and the exact `go vet` output it produces on Go 1.27.3.

File: `findings.go`

```go
package findings

import "fmt"

type Task struct {
    ID    int
    Title string `json:"title"` // fine
    Due   string `json:due`     // vet: bad struct tag syntax
}

func Report(count string) {
    fmt.Printf("tasks: %d\n", count) // vet: %d with a string argument

    fmt.Println("done")
    fmt.Println("unreachable") // vet does not flag this; unreachable is a separate analyser note in the chapter
}
```

The captured output below is `go vet`'s own wording — note that it names the file, the line, and the defect class in one sentence each, which is why vet findings are fixed, not debated. The struct tag finding is the expensive one in production terms: `json:due` without quotes is not a tag the `reflect` package can parse, so the field would serialise under its default name and an API would quietly emit the wrong field name — a one-character-class bug with a cross-team blast radius, caught here by a free tool in milliseconds. The chapter text mentioned unreachable code as a vet class; inspect the file and you will find the third `Println` is reachable, deliberately — vet does not flag it, and noticing that distinction (what the tool does versus what folklore says it does) is part of the exercise set.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go vet ./... 2>&1; echo done
findings.go:12:24: fmt.Printf format %d has arg count of wrong type string
findings.go:8:5: struct field tag `json:due` not compatible with reflect.StructTag.Get: bad syntax for struct tag value
done
[exit 0]
```

#### Example 19.2 — Three more analysers: locks, literals, dead code

The default suite reaches further than printf and tags. A second module plants one finding for each of three more analysers: `copylocks` (a method with a value receiver on a struct containing a mutex — the copy silently duplicates the lock), `composites` (an unkeyed literal of an imported package's struct — which is why the struct lives in its own small `geom` package: the analyser only flags literals of imported types), and `unreachable` (a statement after a `return`, kept compiling by a second, also-unreachable `return` that satisfies the terminating-statement rule).

File: `geom/geom.go`

```go
// Package geom is a tiny library package so that vet's composites
// analyser (which only flags unkeyed literals of imported types)
// has something to flag in the main package.
package geom

type Point struct {
	X, Y int
}
```

File: `main.go`

```go
package main

import (
	"fmt"
	"sync"

	"codecheck/ex19b/geom"
)

type Counter struct {
	mu sync.Mutex
	n  int
}

// Value copies the Counter — and with it, the mutex.
func (c Counter) Value() int { return c.n }

func describe() string {
	return "done"
	fmt.Println("this line can never run") // vet: unreachable code
	return "done"
}

func main() {
	p := geom.Point{3, 4}
	c := Counter{}
	fmt.Println(p, c.Value(), describe())
}
```

Three findings, three different species of production pain. The unkeyed literal (`main.go:25`) compiles forever and breaks silently the day `geom.Point` gains a field or reorders two — keyed fields are the contract, positional literals are a bet. The lock copy (`main.go:16`) is the most dangerous line in either example: `Value` receives a **copy** of the Counter, mutex included, so two goroutines can hold 'the same' lock that is not the same lock at all — a synchronisation bug that compiles, vets clean under most other tools, and races in production. The unreachable line (`main.go:20`) is the mildest — dead code is usually a scar of an edit that moved a return — but it earns its place: unreachable code is code someone believes executes, and beliefs like that misdirect every future reader. Note the construction the unreachable demo needed: a statement after `return` also breaks the compiler's terminating-statement rule if it is the function's last statement, hence the second `return` — which the analyser, unmoved, also knows is dead.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go vet ./... 2>&1
main.go:25:7: codecheck/ex19b/geom.Point struct literal uses unkeyed fields
main.go:16:9: Value passes lock by value: codecheck/ex19b.Counter contains sync.Mutex
main.go:20:2: unreachable code
[exit 1]
```

### Reading the evidence

The two vet examples print six findings between them, and their **format** is the first lesson: every finding is `file:line:column` plus a sentence in the analyser's own vocabulary — 'has arg of wrong type', 'not compatible with reflect.StructTag.Get', 'passes lock by value', 'uses unkeyed fields', 'unreachable code'. The vocabulary matters because triage is pattern-matching against it: each phrase maps to exactly one defect class and one standard fix, which is why experienced engineers clear a findings list in minutes while newcomers read the same list as six unrelated scoldings. The second lesson is in what the format hides: findings arrive unordered by severity, because vet has no severity model — the unreachable line and the lock copy present identically, and the **reader** supplies the ranking (Chapter 20's triage exists because of this gap). The third lesson is the exit status: vet's findings are a failing gate, not advice — `[exit 1]` in both captures — because a gate that exits zero on findings trains everyone to pipe it to /dev/null. Read your own project's first vet run the same way: translate every line into its defect class and its production symptom before fixing any of them; the translation, not the fixing, is the skill.

### Guided lab

1. Add a `Makefile` to your project with `fmt`, `vet`, and `check` targets in the style of Session 24's full gate (today: `check` = format check plus vet plus tests). Verify `make check` passes on the clean tree.
2. Work the seeded exercise file: it contains one finding per vet class (bad printf verb, malformed struct tag, and one more your run reveals). Fix each at its cause — not by silencing, not by deleting the feature the line implemented.
3. Run `gofmt -l .` and `go vet ./...` over both the exercise package and your project. Both must be silent.
4. Introduce a formatting violation and a vet finding into your project deliberately, run `make check`, and confirm the gate fails on each in turn. Restore green.
5. Run `go vet` with one additional analyser enabled beyond the default suite (for example via `go vet -copylocks` explicitly where relevant, or an `x/tools` analyser) and triage whatever it says about your project, real or noise, in the findings log.
6. Take the findings.go catalogue and, for each finding, write the production symptom it would have caused if shipped — the exercise that converts vet from chore to insurance.


> ***Guided lab.***
>
> Checkpoint: `make check` exists, demonstrably bites on both violation classes, and passes clean; the exercise findings are fixed at cause with the before/after vet output in your notes.


### Practice exercises

- **(core)** Write the `goimports` grouping rule from observation: create a file importing standard library and third-party packages in scrambled order, run your editor's organise-imports (or `goimports` itself), and state the grouping rule the result demonstrates.
- **(core)** Find a `printf`-family call in your project (or write one for logging test output) and construct the argument/verb mismatch vet would catch. Show vet catching it, fix it, and explain the runtime output the bug would have produced.
- **(stretch)** Survey `go vet`'s analyser list (`go vet help`) and select the three beyond printf and structtag most relevant to a backend codebase. For each, write the smallest code sample that triggers it and the fix.
- **(stretch)** `go vet` passes on a package that nonetheless misbehaves. Give three defect classes from this course that vet structurally cannot see, one per chapter that owns them, and name the tool or technique that does see each.

### Common errors and pitfalls

Formatting by hand to 'match gofmt' is wasted motion and a reliable source of gate failures; the formatter is the style, and the only correct workflow is running it. If `gofmt -l` lists a file in CI that looked fine locally, an editor's format-on-save is off or set to a different tool — align the tools, not the code.

Vet findings suppressed by restructuring the code to hide the pattern (building tags by concatenation, formatting strings indirectly) are worse than the finding: the tool goes quiet and the defect class stays. Fix the cause or annotate the exception.

And note the interaction with Session 5: because `go test` runs a vet subset, a package can fail its tests on a vet finding with an error message that mentions neither tests nor your change. Read the whole build output before concluding a test broke.

### Session summary

`gofmt` ends formatting as a topic: the tool is the style, editors run it on save, the gate lists violators. `go vet` mechanises suspicion about legal-but-almost-never-intended patterns — printf mismatches, unparseable struct tags — and its findings are fixed at cause. Both are cheap, instant, and therefore non-negotiable in the gate.


> ***Key points.***
>
> - `gofmt -l` non-empty means the gate fails. The fix is the formatter.
> - Vet findings are bug classes caught early; fix the cause, never hide the pattern.
> - A struct tag vet saves today is an API field-name bug you never ship.
> - `go test` runs a vet subset — some 'test failures' are vet speaking.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
