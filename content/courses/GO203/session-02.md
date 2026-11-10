## Chapter 2 — Project layout with judgement: `cmd/`, `internal/`, `pkg/`

**Objectives.** Explain the compiler mechanics of `internal/`; decide correct placement for any given package; critique cargo-cult layouts — including thoughtless copies of the community "standard layout".

**Time budget.** About 2 hours: 45 minutes theory, 75 minutes hands-on.

### Theory: three directories, three different promises

Go project layout is mostly convention, but one part of it is enforced by the compiler, and confusing the two categories is the root of most layout superstition.

*`cmd/`* is pure convention. By custom, each subdirectory of `cmd/` holds the `main` package of one binary: `cmd/orders`, `cmd/worker`. The compiler does not care. What the convention buys is a reader's expectation: code under `cmd/` is a thin entry point — parse flags, build the world, start it — and the interesting logic lives elsewhere. A `main` package that contains business rules has broken the convention's promise even though it compiles fine.

*`internal/`* is a compiler rule, and the only layout rule Go enforces. A package under a directory named `internal` may be imported only by code rooted at the parent of that `internal` directory. `example.com/shop/internal/pricing` can be imported by anything inside `example.com/shop`, and by nothing outside it. This is not a lint suggestion; the compiler rejects violations. `internal/` is therefore a **visibility boundary**: it lets a module grow packages for its own use without those packages becoming public API that strangers depend on (and that you must then support forever).

*`pkg/`* is also pure convention — and the most commonly cargo-culted of the three. Packages under `pkg/` carry no compiler meaning whatsoever. The convention signals "these are safe for outsiders to import". For an application — a service you deploy, not a library you publish — that signal is usually a promise you do not want to make. Most services should not have a `pkg/` directory at all. If a package is genuinely meant for import by other modules, it belongs at the module root or in a clearly named top-level package, and the decision deserves a sentence in writing, because you have just taken on API stability obligations.

A word on the famous layout repository. The widely copied `golang-standards/project-layout` project is a **community convention**, maintained by community members; it is not a Go-team standard, and the Go team's own guidance has never mandated it. Copying its full tree — `api/`, `build/`, `configs/`, `deployments/`, `pkg/`, `vendor/` thinking included — into a small service produces a map of directories that mostly sit empty or hold one file each. Layout should follow the service's actual boundaries. A directory earns its existence when a reader can say what promise it makes.

And the honest limiting case: **a flat, single-package layout is the correct choice for genuinely small services.** A 600-line internal tool with one author, one transport and one storage mechanism gains nothing from `internal/` subdivisions except hops for the reader. Chapter 1's audit condemned the before-service not for being one package, but for what that one package contained at capstone scale: a global database handle touched from everywhere, rules welded to handlers, and a change rate that had already made the flatness expensive. Flatness is a decision whose correctness depends on size, lifespan and change rate — Chapters 23–24 return to exactly this judgement.

Placement rules of thumb that survive contact with real code:

- One binary → `cmd/<name>` with a thin `main`; several binaries sharing code → the shared code goes under `internal/`.
- A package only this module uses → `internal/`. A package another module must import → not `internal/`, and think hard before offering it at all.
- If you cannot state a proposed package's responsibility in one sentence, it is not a package yet — it is a pile. Chapter 3 takes this up.

### Worked example: the `internal/` rule, enforced

A tiny module `example.com/shop` with an internal pricing package, and a `main` inside the same module importing it:

```go
// Package pricing is internal to example.com/shop: only code inside
// that module may import it.
package pricing

// VATBps returns the VAT rate in basis points.
func VATBps() int { return 2000 }
```

```go
package main

import (
	"fmt"

	"example.com/shop/internal/pricing"
)

func main() {
	fmt.Println("VAT (bps):", pricing.VATBps())
}
```

Running it inside the module works, as expected:

```text
$ go run ./cmd/shop
VAT (bps): 2000
```

Now a second module, `example.com/other`, attempts the same import:

```go
package main

import (
	"fmt"

	"example.com/shop/internal/pricing"
)

func main() {
	fmt.Println(pricing.VATBps())
}
```

```text
$ go run .
package example.com/other
	main.go:6:2: use of internal package example.com/shop/internal/pricing not allowed
```

That error is the entire mechanism. No configuration, no linter, no code review vigilance — the compiler refuses, at build time, every time. Note what the rule keys on: the **importer's** position relative to the `internal` directory's parent, not on the package's name or any annotation. Nested `internal` directories are possible (an `internal` inside a subtree restricts to that subtree), but reach for them rarely; one `internal` at the module root covers nearly every service.

### Worked example: a placement decision table, filled in

The lab at the end of this chapter asks you to complete a placement table for ten packages. Here is the same exercise done for the capstone's pieces, with the reasoning style expected — every row names the **promise** the placement makes, not a template it copies:


| **Piece of code** | **Placement** | **The promise the placement makes** |
| --- | --- | --- |
| HTTP handlers and the error envelope | `internal/adapters/httpapi` | Module-only, and transport-shaped: the envelope is a wire format, so it lives with the transport that owns it — never in the domain |
| Order and product SQL | `internal/adapters/postgres` | Storage detail stays beside the port implementation it satisfies; nothing outside the adapter may import it |
| `Money`, `SKU`, `Quantity` | `internal/domain/order` | Policy, imported by the application layer and adapters inside this module — and by nobody outside it, ever |
| The configuration loader | `internal/config` | One home for environment knowledge; every other package receives values, never reads the environment |
| An admin CLI for the same service | `cmd/admin`, same module | A second binary in the same module shares `internal/config` for free; a second **module** would force the config out of `internal/` — placement decisions have this kind of downstream price |
| A metrics helper used by both binaries | `internal/` | Shared inside the module, promised to no one outside it |
| Order ID generation | Behind the `IDGen` port in `internal/app`; implementation in `cmd/orders` | Tests are a second consumer needing deterministic IDs, so the capability is a port; the trivial implementation needs no package of its own |
| The contract test suites | `internal/adapters/storecontract`, `internal/adapters/cachecontract` | Test-only helpers are still code with an audience of two adapters; `internal/` keeps them importable by both and invisible outside |
| A client SDK for other teams | **Not** `pkg/` — a separate small module, if ever | `pkg/` would publish this service's internals as a supported API. If a client is ever genuinely needed, it is a deliberate product with its own module and versioning, not a directory |
| The link-shortener module (Semester 1) | `internal/` of the task manager | A feature module inside one service is not a library; `internal/` says exactly that |


Read the rows as decisions with prices, not as a sorting quiz. Two rows deserve a second look. The admin CLI row: the cheapest-looking alternative — a separate repository for the CLI — would have forced the shared configuration code out of `internal/` or into duplication, so the layout question was really a module-boundary question. And the SDK row: the correct placement was **nowhere yet**. A placement table that cannot answer "do not create this" is a template, not a judgement.

### Guided lab: restructure the task manager

Work on the Semester 1 task manager with a link-shortener module — small enough to restructure safely.

+ Move its `main` package under `cmd/taskmanager/` (keep the binary's behaviour identical). `go build ./...` and the existing tests must pass before you continue.
+ Move every non-`main` package under `internal/`, fixing imports as the compiler directs. Run the full test suite again.
+ Deliberately attempt the forbidden import: from a scratch module outside the service, import one of its `internal` packages and capture the compiler's refusal. Save the message in your lab notes.
+ Complete a placement decision table for ten packages (your tutor's list, or ten drawn from the capstone): for each, state `cmd/`, `internal/`, module-root, or `pkg/`, with a one-line reason that names the promise the placement makes.


> ***Guided lab.***
>
> 
> `go build ./...` and `go test ./...` are green, the forbidden import failed with the compiler's own message in your notes, and every row of the placement table has a reason that would still make sense to a reader in six months.
> 


### Practice exercises

+ **(core)** A colleague proposes adding `pkg/` to the capstone "because the standard layout has one". Write the three-sentence reply: what `pkg/` promises, why the capstone should not promise it, and what you would do instead if another team genuinely needed to import a capstone type.
+ **(core)** For each of these, choose a placement and defend it in one line: the HTTP handlers; the SQL queries for orders; the `Money` type; a CLI admin tool sharing the service's config loader; a metrics helper used by two binaries in the same module.
+ **(stretch)** Find a real open-source Go service whose layout you admire and one whose layout is cargo cult. Write a paragraph on each, naming the promises their directories make and whether the code keeps them.

### Common errors and pitfalls

- *Believing `pkg/` restricts or organises anything.* It does neither; it is a social signal only. The compiler will happily let your own code ignore it entirely.
- **Creating the full standard-layout tree on day one.** Empty directories are lies about structure you do not have yet. Grow directories when a second package needs the boundary.
- *`internal/` for everything, reflexively.* Packages under `internal/` cannot be imported by a **separate module** — including a future CLI you split into its own module. Placement is an API decision.
- *Fat `main` packages.* If `cmd/orders/main.go` contains a pricing rule, the layout is decoration. `main` wires; it does not decide.

### Session summary


> ***Key points.***
>
> 
> - `cmd/` and `pkg/` are conventions; `internal/` is a compiler-enforced visibility boundary — the only layout rule Go itself imposes.
> - `pkg/` promises importability to strangers. Most services should not make that promise and should not have the directory.
> - The popular "standard layout" is a community convention, not a Go-team standard; copying it wholesale is cargo cult.
> - Flat single-package layout is correct for genuinely small services; it stops being correct when change rate and shared global state make it expensive — a judgement, not a rule.
> 


### Recommended videos

- **GopherCon 2018: Kat Zien — How Do You Structure Your Go Apps** — Kat Zien (Gopher Academy), 46 min. [youtube.com/watch?v=oL6JBUk6tj0](https://www.youtube.com/watch?v=oL6JBUk6tj0) — Watch for the four structure styles compared on one codebase, and "as simple as possible, but no simpler" as the selection rule. (URL, channel and duration corroborated by the project-layout README and GopherCon listings; the video page itself was rate-limited at verification.)
- **10 Tips to Keep Your Software Simple** — ArjanCodes, ≈21 min. [youtube.com/watch?v=0U-RwnWaFIM](https://www.youtube.com/watch?v=0U-RwnWaFIM) — Watch 14:52, "don't overcomplicate module structure", for the same anti-cargo-cult argument from the Python ecosystem.
