## Chapter 3 — Modules and Packages

**Objectives.** Create a module and explain every line of its `go.mod`; organise code into packages inside one module; keep the module truthful with `go mod tidy`. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### What a module is

A module is a directory tree with a `go.mod` file at its root. The file declares the module's path (its identity), the Go version it targets, and — when the course later adds them — its dependencies. Everything under that root belongs to the module; each directory is one package, addressed by the module path plus the directory: module `taskman` plus directory `store` is the import path `taskman/store`.

`go mod init taskman` writes:

```text
module taskman

go 1.27
```

Three disciplines ride on this small file. The module path is an identity, not a folder name — for code you publish it is conventionally the repository URL; for this programme's local projects, short names like `taskman` are correct. The `go` directive pins the language version the code is written against: `go 1.27` everywhere in this programme, matched to the installed Go 1.27.3 toolchain. And the file must stay **truthful**: `go mod tidy` reconciles it with the imports your code actually has (adding missing requirements and removing unused ones, recording checksums in `go.sum` once real dependencies exist). GO101 adds no third-party dependencies at all — deliberately, so the module system is learned without dependency noise.

#### Packages inside a module

- One package per directory; the package name usually matches the directory's last element.
- Import paths are how packages find each other — within a module, always the full path (`taskman/greet`), never a relative path like `./greet`.
- The `internal/` convention: a package under a directory named `internal` can be imported only by code inside the parent of that `internal` directory. It is the compiler-enforced version of "this is not public API". You meet it again in Session 19; know it exists from now.

A useful mental model: a module is the unit of versioning and delivery; a package is the unit of organisation and encapsulation; a file is just storage.

#### What a dependency is (and why you have none yet)

A dependency is another module your module requires. Adding one is a deliberate, recorded act (`go get`, reflected in `go.mod` and `go.sum`). Every dependency is code you ship but did not write, versioned by the module system with **minimal version selection**: the build uses the lowest version that satisfies every requirement in the graph. That machinery matters from GO103 onwards. In GO101 the standard library is enough for everything — which is itself a lesson about how much the standard library holds.

### Worked example

#### Example 3.1 — A module with two packages

The module (see `go.mod` above) has this layout:

```text
taskman/
  go.mod
  ex1/main.go        (package main, shown here as the program's entry)
  greet/greet.go     (package greet)
  calc/calc.go       (package calc)
```

`greet/greet.go`:

```go
// Package greet builds greeting lines for the CLI.
package greet

// Hello returns a greeting for the named user.
func Hello(name string) string {
	return "hello, " + name + " — ready when you are"
}
```

`calc/calc.go`:

```go
// Package calc provides the small arithmetic helpers the CLI needs.
package calc

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}

// Multiply returns a * b.
func Multiply(a, b int) int {
	return a * b
}
```

`ex1/main.go`:

```go
// Example 3.1 — a module with two packages, called from main.
package main

import (
	"fmt"

	"taskman/calc"
	"taskman/greet"
)

func main() {
	fmt.Println(greet.Hello("Ada"))
	fmt.Println("3 + 4 =", calc.Add(3, 4))
	fmt.Println("3 * 4 =", calc.Multiply(3, 4))
}
```

Output:

```text
hello, Ada — ready when you are
3 + 4 = 7
3 * 4 = 12
```

Read the imports once more: the standard library (`fmt`) and the module's own packages share one import block, and every referenced name is qualified by its package. There is no way to import "into the current namespace" — `greet.Hello` always says where `Hello` lives. That explicitness is a design stance you will appreciate in large codebases.

### Guided lab

1. Take a loose folder of small programs from earlier sessions and convert it into one module: `go mod init practice`, one package per directory.
2. Move a greeting function into package `greet` and an arithmetic helper into `calc`; call both from `main`. 

> ***Guided lab.***
>
> Expected: the program builds and runs; imports read `practice/greet`, `practice/calc`.


3. Break the build on purpose: add a fake `require` line to `go.mod`, run `go mod tidy`, and observe the line disappear. Then rename a package directory without fixing the import and read the error. 

> ***Guided lab.***
>
> Expected: `go mod tidy` removes requirements nothing imports; the renamed directory produces a "package ... is not in" style error naming the path it expected.


4. Annotate your `go.mod`: for each line, write a comment in your notes (module identity, go directive). You will be asked to do this from memory in the checkpoint quiz.

### Practice exercises

- **Exercise 3.1 (core).** In one module, write package `units` with `FeetToMeters` and `MilesToKm`, and a `main` that uses both.
- **Exercise 3.2 (core).** Add package `report` that itself imports `units` and formats a summary line; `main` calls only `report`. Draw the dependency direction in a comment.
- **Exercise 3.3 (core).** Write package `greet` with two exported styles of greeting and call both from `main`.
- **Exercise 3.4 (stretch).** Two packages both export `Add`. Import both into one file using import aliases and call each unambiguously; in a comment, say when aliases are justified and when they are noise.

Solutions are in the appendix (Appendix A, Chapter 3).

### Common errors and pitfalls

- **Relative imports** (`import "./greet"`): not supported in module mode. The error is immediate; use the full import path.
- **Package name not matching the directory**: legal, but every reader (and some tooling) will stumble. Keep them equal.
- *Editing `go.mod` by hand and forgetting `go mod tidy`*: the file drifts from reality. Tidy is cheap; run it whenever imports change.
- **Two modules nested by accident** (a stray `go.mod` in a subdirectory): the inner directory silently leaves the outer module and imports break in confusing ways. One module root per project in this course.

### Session summary

A module is a versioned collection of packages rooted at `go.mod`; packages are directories addressed by module path plus directory; `go mod tidy` keeps the record truthful. GO101 uses no external dependencies, so the machinery you see is the machinery itself, undistracted.


> ***Key points.***
>
> 
> - `go.mod` = module path + `go 1.27` + (later) requirements. `go mod tidy` reconciles it with your imports.
> - Import paths are absolute within the module: `taskman/store`, never `./store`.
> - `internal/` packages are importable only from inside their parent tree — the compiler enforces your API boundaries.
> 


### Recommended videos

- **Go Modules, Versions and Workspaces, End to End** — Ghaznix — https://www.youtube.com/watch?v=24iRLLn5ico — ≈10 min. Watch the whole video: packages at 0:50, `go.mod` at 2:16, versioning and `internal` after — it is this chapter in miniature.
- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the chapter at 2:22:36 (organise code with Go packages) shows the same ideas inside a growing application.
