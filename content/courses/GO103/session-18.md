## Chapter 18 — Package design II: splitting a program (Week 3 checkpoint)

**Objectives.** By the end of this session you can: split a single-package
program into layered packages with one-way dependencies; read an import
cycle as a design diagnosis rather than a compiler nuisance; choose a
flat or layered layout in proportion to a program's size; and place the
`Store` interface correctly at whole-program scale. This session also
sits **Checkpoint Quiz 3** (Sessions 13–18).

**Time budget.** Theory 30 minutes · hands-on 90 minutes (including the
quiz).

### Theory

#### Dependency direction: the whole doctrine in one picture

A layered Go program's import graph points one way:

```
        cmd/taskman        (main: parses flags, wires, prints, exits)
            │
            ▼
         domain            (types, sentinels, business rules —
            │               knows nothing of storage or CLI)
            ▼
   storage implementations (file, JSON — implement the interface the
                            consumer side declares)
```
**(diagram)**

The rules that keep the arrows honest:

- *`main` wires.* The entry point constructs concrete implementations,
  injects them where interfaces are expected, owns flag parsing,
  printing, and exit codes (Chapter 12's single point, now at program
  scale) — and contains no business logic worth testing.
- **Domain knows nothing.** The domain package imports nothing from the
  program's other layers. It defines the types, the sentinel
  vocabulary (Chapter 9), and the rules. If domain code reaches for a
  file path or a flag, the arrow has reversed.
- **Storage knows nothing of the CLI.** Implementations satisfy
  interfaces; they do not print, prompt, or exit. (Chapter 19's
  streaming and Chapter 23's JSON store both slot in here without
  touching domain or `main`'s call sites — that is the payoff being
  bought.)
- **The interface lives with its consumer** — Chapter 1's rule, restated
  at program scale: the package that **calls** through the seam declares
  it; implementations merely satisfy it.

#### Import cycles: the compiler as design critic

Go forbids import cycles outright, and the refusal is information-rich:
a cycle almost always means a *type or an interface is in the wrong
package* — two packages each needing something from the other is the
graph telling you a third thing wants to exist (usually the shared
types or the interface, moved to the lower layer), or that one package
is doing two jobs. The broken example below is the canonical shape:
`a` calls `b` for a service; `b` needs one symbol from `a`; the mutual
reach is the design's own confession.

```
package codecheck/ch18ex1broken
	imports codecheck/ch18ex1broken/a from main.go
	imports codecheck/ch18ex1broken/b from a.go
	imports codecheck/ch18ex1broken/a from b.go: import cycle not allowed
```

The repairs, in the order to try them: (1) move the shared symbol down
(b's need from `a` usually belongs with the domain types); (2) move the
**interface** down and invert the dependency — `b` declares what it needs
from "something like a", `a` satisfies it; (3) merge the packages,
admitting they were one purpose wearing two names. What you never do
is route around the refusal with globals, init-order tricks, or a
third package that exists only to launder the cycle.

#### Flat versus layered, in proportion

The layered layout above is not a mandate for every program. A
300-line tool is honest as a single `main` package with good internal
organisation; the split earns its complexity when the program has
**seams that want testing or substitution** — storage implementations,
a domain with rules worth isolating, multiple entry points. The
anti-pattern to recognise from other ecosystems is the reflexive
Java-style explosion — `controllers/`, `services/`, `repositories/`,
`models/`, each layer a pass-through to the next — which Go's culture
rejects for the same reason it rejects fat interfaces: machinery
without a customer. Split along **dependency and substitution** lines,
not along file-type lines.

The reference implementation accompanying this pack (the `taskman`
module in the project brief) is the doctrine instantiated:
`internal/task` (domain: types, validation, sentinels), `internal/
store` (memory, file, JSON implementations), `cmd/taskman` (wiring,
interfaces declared at the consumer, the only error printer). Week 4's
chapters extend exactly this skeleton.

### Worked example — the cycle, refused

The three files of the companion breakage, complete:

`main.go`:

```go
package main

import (
	"fmt"

	"codecheck/ch18ex1broken/a"
)

func main() { fmt.Println(a.A()) }
```

`a/a.go`:

```go
// Package a imports b — and b imports a. The compiler refuses cycles:
// they almost always mean a type or an interface is in the wrong package.
package a

import "codecheck/ch18ex1broken/b"

func A() string { return "a calls " + b.B() }
```

`b/b.go`:

```go
package b

import "codecheck/ch18ex1broken/a"

func B() string { return "b" }

var _ = a.A
```

Build output:

```
package codecheck/ch18ex1broken
	imports codecheck/ch18ex1broken/a from main.go
	imports codecheck/ch18ex1broken/b from a.go
	imports codecheck/ch18ex1broken/a from b.go: import cycle not allowed
```

Notice how little `b` actually needs `a` — a single reference
(`var _ = a.A`) — and that is typical: cycles usually hang on one or
two misplaced symbols, not on deep mutual dependence. The compiler
even prints the import **path** that closes the loop, which is your
repair map: follow the chain, find the symbol that crosses back, move
it down or invert it.

### Guided lab — the great split

Restructure your task manager from one `main` package into the layered
shape, compile-verified at each move:

1. Create the domain package: move types, sentinels, validation, and
   business rules. Nothing in it may import the program's other layers.
   Compile.
2. Create the storage package(s): move the implementations behind the
   interface. Compile.
3. Reduce `main` to `cmd/taskman`: wiring, interface declaration at the
   consumer, printing, exit codes. Compile.
4. Run the golden command sequences: behaviour byte-identical to the
   single-package version.
5. Draw the import graph by hand (packages as nodes, imports as
   arrows) — the deliverable's diagram.


> ***Guided lab.***
>
> 
>   The graph is acyclic and one-directional; domain imports nothing from
>   the program; the golden diff is empty; and you can point at the
>   diagram and state, for each arrow, why it points the way it does.
> 


### Checkpoint Quiz 3

Now sit **Checkpoint Quiz 3 (Sessions 13–18)**, printed in the Checkpoint
Quizzes part near the end of this pack, in the remaining session time.

### Practice exercises

1. **(core)** Perform a three-package split in miniature: take a small
   single-package program (a greeter is the appendix solution's shape)
   and split it into `cmd/…` (wiring only), `internal/domain` (rules;
   imports nothing of the program), and `internal/store` (storage),
   compile-verified at each move with behaviour unchanged.
2. **(core)** Given a two-package cycle of your own construction (five
   lines per side is enough), apply each of the chapter's three
   repairs in turn and state which fits best and why. (Written
   exercise.)
3. **(core)** Draw the import graph of your split task manager before
   and after one deliberate improvement — move one symbol to break the
   least-clean arrow — and caption each graph in two sentences.
   (Written exercise — the drawing is also this session's deliverable.)
4. **(stretch)** Argue both sides in writing (six lines each): a
   400-line single-file tool should stay one package; the same tool at
   4,000 lines with a second storage backend should split. Cite the
   chapter's proportionality rule.

### Common errors and pitfalls

- **Splitting by file type.** `types.go` packages, `helpers` packages,
  layer-per-category: the graph ends up dense and directionless. Split
  by dependency direction and substitution seams.
- **Domain importing convenience.** One `import` of a storage or CLI
  package "just for a constant" reverses the arrow and quietly makes
  the domain untestable in isolation. Constants belong with their
  owner; copies are cheaper than cycles.
- **main as a second domain.** Business rules that "only run at start-up"
  still belong in domain packages — `main` wires and translates, it
  does not decide.
- **Laundering a cycle.** A third package created solely to hold the
  symbol both sides need, with no purpose of its own, delays the
  design conversation one sprint. Move the abstraction, not the
  furniture.


> ***Watch out.***
>
> 
>   The import graph is the architecture, rendered honestly. If you
>   cannot draw yours from memory, the structure is not yet simple
>   enough to be the milestone this checkpoint grades.
> 


### Summary

Layered programs point one way: `main` wires, domain decides, storage
implements, interfaces sit with their consumers. Cycles are diagnoses
— a misplaced type or interface asking to move down or invert. And the
split's worth is proven the way every refactor's is in this course:
the graph becomes drawable and the behaviour diff stays empty.


> ***Key points.***
>
> 
>   - Arrows: cmd → domain ← implementations satisfy consumer-side
>     interfaces; domain imports nothing of the program.
>   - A cycle means a symbol or interface is in the wrong package:
>     move it down, invert through an interface, or merge.
>   - Layer in proportion to seams, not by file-type reflex.
>   - Golden outputs guard the split, as always.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol
(titles and links confirmed against the video page itself).
