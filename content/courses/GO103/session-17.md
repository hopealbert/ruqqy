## Chapter 17 — Package design I: naming, cohesion, API surface

**Objectives.** By the end of this session you can: name a package for what
it provides and audit a tree for stutter; write package comments and doc
comments that make `go doc` read as an API page; judge a package's
cohesion and API surface as design, not style; and place a helper under
`internal/` with the compiler enforcing the boundary.

**Time budget.** Theory 40 minutes · hands-on 80 minutes.

### Theory

#### A package is a unit of cohesion, named for what it provides

A Go package is not a folder of related files and not a namespace for a
category ("models", "utils", "helpers" — three names that say nothing).
It is a **cohesion unit**: one purpose, stated in one lowercase word, no
underscores, no plurals by default — `store`, `slug`, `task`. The name
is the first half of every exported identifier's full name at every call
site, which is why the standing test is spoken: callers will say
`store.Store`, `slug.Slugify`, `time.Parse`. If the sentence stutters,
the design does.

**Stutter** is the canonical smell: `taskstore.TaskStore`,
`slug.SlugMaker`. The package name already supplies the noun's context;
the exported name supplies the difference. The rule has a deliberate
exception class — when the type **is** the package's sole purpose and the
name would become empty without it (`store.Store` is fine, and
`store.S` would be absurd) — but the default stands: if the identifier
repeats the package name without adding meaning, rename the identifier.

#### Exported is a promise; documentation is its text

Chapter 10 taught this for errors; it is true of the whole surface.
Every exported identifier is API that other code — possibly other
**people's** code — builds on. Two disciplines follow:

- *Doc comments are the API's documentation, written where the API
  lives.* Every exported identifier gets a comment beginning with its
  name (`// Store persists tasks...`), in complete sentences, stating
  behaviour and contracts — the same "when is it returned / what may
  callers assume" standard as Chapter 9's sentinels. The *package
  comment* (`// Package store ...` above the package clause, in any one
  file) introduces the package's purpose and its important concepts.
- *`go doc` is the rendering.* These comments are not decoration for
  the source reader; `go doc` publishes them as the package's API page.
  The lab's verification is literally to read your own packages through
  `go doc` and judge whether a stranger could use them from that page
  alone.

What stays unexported is the inverse discipline: everything that is not
a commitment. Default to unexported; export on demonstrated need
(Chapter 1's consumers). Getters and setters are not idiomatic defaults
either — exported fields for plain data, methods when there is
behaviour or an invariant to protect.

#### internal/: the compiler as bouncer

Some helpers are for **this project only** — not secret, not shameful,
simply not promises you want strangers depending on. Go's mechanism is
the `internal/` directory: a package under `internal/` may be imported
only by code in the tree rooted at `internal/`'s parent. The
enforcement is the compiler's, not a README's — Worked Example 1 shows
it working and the companion breakage shows the refusal an outsider
gets. Use it for project-internal shared code; do not use it to hide
design you are avoiding (an `internal/` dumping ground is `utils` with
a lock on the door).

### Worked example 1 — internal/, working and refused

The example is a small module in three files.

`go.mod`:

```
module codecheck/ch17ex1

go 1.27
```

`internal/greet/greet.go`:

```go
// Package greet is internal: only code inside the ch17ex1 module's
// tree — specifically, code rooted at the parent of internal/ — may
// import it. The compiler enforces what a README could only request.
package greet

// Hello returns a greeting for name.
func Hello(name string) string { return "hello, " + name }
```

`cmd/hello/main.go`:

```go
package main

import (
	"fmt"

	"codecheck/ch17ex1/internal/greet"
)

func main() {
	fmt.Println(greet.Hello("gopher"))
}
```

Output:

```
hello, gopher
```

Note the doc comments doing Chapter 17's work in two lines: the package
comment states the package's **rule**, and `Hello`'s comment begins with
its name. Now the boundary, tested from outside. A second module
declares a dependency on the first and attempts the same import:

```go
// Chapter 17, Example 1 (broken on purpose): an outside module trying
// to import another module's internal package.
package main

import (
	"fmt"

	"codecheck/ch17ex1/internal/greet"
)

func main() {
	fmt.Println(greet.Hello("gopher"))
}
```

The compiler's answer:

```
main.go:8:2: use of internal package codecheck/ch17ex1/internal/greet not allowed
```

No warning level, no flag, no escape hatch: the import is *not
allowed*, full stop. This is the property that makes `internal/` a
design tool rather than a convention — the boundary you drew in the
tree is a boundary in the type system. (One nuance for your own
projects: the rule is about the importer's location relative to the
`internal/` directory, so a monorepo's sibling applications under the
parent tree **can** share the internal packages; the public cannot.)

### Guided lab — rename and re-document the project

Work across your running project's packages:

1. Rename for stutter: list every exported identifier whose full name
   repeats its package name without adding meaning; rename the
   identifier (not the package), and let the compiler find the call
   sites.
2. Write or repair the package comment for every package, and doc
   comments for every exported identifier — name-first, contract-
   stating.
3. Move one helper package that only this project uses under
   `internal/`, adjusting imports.
4. Read the result as a stranger: run `go doc` per package.


> ***Guided lab.***
>
> 
>   `go doc` output for each package reads as a coherent API page: a
>   purpose-stating package comment, no stuttering names, and no exported
>   identifier without a contract-stating comment. If a stranger would
>   need the source to use the package, the comments are not finished.
> 


### Practice exercises

1. **(core)** Design a small package's names to avoid stutter: package
   `store`, with its central type, its constructor, and two methods —
   callers should write each full name exactly as a Go programmer
   expects to read it. Show a call site proving it.
2. **(core)** Write a fully documented small package (a slug or
   validation helper): package comment plus a name-first doc comment
   on every exported identifier, verified by reading its `go doc`
   output.
3. **(core)** Place a helper under `internal/` in a two-package module
   and show the in-tree import working; then show (in a comment, with
   the compiler's words) what an outside module would get.

### Common errors and pitfalls

- **Category packages.** `models`, `utils`, `common`, `helpers`: packages
  named by what their files have in common with each other instead of
  what they provide a caller. They accrete everything and cohere
  around nothing. Split by purpose or fold into the consumer.
- **Stutter by inheritance.** Names carried over from another language's
  conventions (`TaskManagerClass`-thinking) or from the directory's
  history. The call site is the audit: read full names aloud.
- **Comments that restate the signature.** `// Get gets the task` is a
  caption, not documentation. State behaviour: ordering, errors,
  ownership, cost — whatever a caller cannot see.
- **Exporting defensively.** "Someone might need it" exports the
  implementation along with the API. Unexported until a consumer
  exists; Chapter 10's boundary economics apply to every symbol.
- **Hiding behind internal/.** If everything lives under `internal/`,
  nothing was designed — the boundary just moved. `internal/` is for
  the few shared helpers a project genuinely owns.


> ***Watch out.***
>
> 
>   Package design is where this course's earlier disciplines compound:
>   interface placement (Chapters 1–6), error surfaces (Chapters 7–12),
>   and now naming and documentation. A package whose `go doc` page you
>   would be proud to hand a stranger is the week's first real portfolio
>   artefact.
> 


### Summary

Packages are cohesion units named in one word for what they provide;
exported names are read as package-dot-name sentences and must not
stutter; doc comments are contracts rendered by `go doc`, not
captions; and `internal/` lets the compiler enforce the boundary
between a project's shared helpers and its public promises. Tomorrow
the units become a program: dependency direction, layers, and the
great split.


> ***Key points.***
>
> 
>   - One package, one purpose, one lowercase word.
>   - Read `pkg.Name` aloud: stutter is a rename waiting to happen.
>   - Doc comments start with the identifier's name and state the
>     contract; the package comment states the purpose.
>   - Export on demonstrated need; getters/setters are not defaults.
>   - `internal/` = importable only within the parent tree — enforced,
>     not requested.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself). Chapter 1's
Proverbs talk — "clear is better than clever", naming as design — is
the spirit of the session.
