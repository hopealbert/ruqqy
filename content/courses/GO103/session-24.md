## Chapter 24 — Integration studio and course review (Week 4 checkpoint)

**Objectives.** By the end of this session you can: audit your own project
against the course's idiom checklist — interface size, error surface,
package graph, generic-code justification, documentation — and fix what
the audit finds; present the task manager in its Block 2 milestone
state; and account for your own progress against learning outcomes
LO1–LO8. This session also sits **Checkpoint Quiz 4** (Sessions 19–23).

**Time budget.** Theory 30 minutes · hands-on 90 minutes (including the
quiz and the integration studio).

### Guided self-review — the idiom checklist

Work the checklist against your project, item by item, in writing.
Each item names its chapter of origin; a "no" is a fix to schedule,
not a confession to file. This is the same checklist style the course
project's rubric uses (see the Project Brief in this pack), so an
honest pass here is a rehearsal for the grading itself.

**Interfaces (LO1, LO3 — Chapters 1–6)**
- Every interface is declared by its consumer, not its implementer.
- No interface exceeds the methods a named caller needs; fat
  interfaces and pollution are gone or justified in writing.
- Constructors return concrete types; parameters accept interfaces.
- Embedding expresses has-a reuse; nothing models inheritance.

**Interface mechanics (LO2 — Chapters 2, 5)**
- No error-returning function declares a concrete error return type
  (the typed-nil trap's root).
- Receiver choices are consistent per type, with a reason; `String()`
  is a value method; no type with identity is copied by value.

**Errors (LO4 — Chapters 7–12)**
- Every error is handled exactly once; the CLI's top level is the only
  place that prints errors and sets exit codes.
- No string matching on error text anywhere (`grep` proves it).
- Sentinels are few, documented with when they are returned, and each
  has a caller branching on it; rich types unwrap to their sentinels.
- Wrapping uses `%w` with operation context and no repeated layers;
  package boundaries translate rather than leak.

**Generics (LO5 — Chapters 13–16)**
- Every generic function/type carries a one-line justification a
  Chapter 16 verdict would accept; constraints are as narrow as their
  bodies.
- Hand-written helpers the standard packages cover have been migrated
  to `slices`/`maps`/`cmp` or carry a reason to exist.

**Packages (LO6 — Chapters 17–18)**
- The import graph is acyclic, one-directional, and drawable from
  memory; the domain imports nothing of the program.
- Every package has a purpose-stating comment; every exported
  identifier a name-first doc comment; `go doc` reads as an API page.
- No stutter; no category packages (`utils`, `models`, `helpers`).

**Standard library (LO7 — Chapters 19–23)**
- Streaming seams are `io.Reader`/`io.Writer`; unbounded inputs are
  capped; buffered writes are flushed and closed with errors checked.
- Saves publish atomically (temp + rename); scanner reads check
  `Err()`.
- Dates are UTC in storage, formatted by reference-time layouts;
  JSON tags are deliberate, the store decodes strictly, and the
  custom `Date` form is the only date form on the wire.

**Craft (LO8)**
- `gofmt` clean, `go vet` clean, and the project's README describes
  the layout, the error surface, and how to run the behaviour checks.

### Integration studio (main work)

Finish and polish the course project to its submitted state (the
Project Brief in this pack is the specification and its acceptance
criteria are the grading rubric):

1. Final package layout per Chapter 18, with the JSON store as the
   default persistence.
2. Error surface documented in one place.
3. `gofmt` and `go vet` clean across the module.
4. A README for the project state: what it is, how it is laid out,
   how to run it and its checks.
5. Any checklist item from the self-review still open is either fixed
   now or recorded in the README as known-and-deferred, with a reason.
   (Silent deferrals fail the audit; argued ones are engineering.)

The remaining studio time is structured clinic time: bring the audit
items you are unsure about, in checklist order.

### Checkpoint Quiz 4

Sit **Checkpoint Quiz 4 (Sessions 19–23)**, printed in the Checkpoint
Quizzes part of this pack, in the session's remaining time.

### Course close — where this leaves you

GO103's claim was that idiomatic Go is a set of load-bearing habits,
not a style guide: interfaces as contracts placed with consumers,
errors as values carried with discipline, generics with a framework
for refusal as well as use, packages as small documented promises, and
the standard library as a vocabulary rather than a reference shelf.
The courses ahead spend every one of these: GO104 tests and lints the
codebase you have built (and its doubles live behind this course's
seams), GO105 adds concurrency to programs whose boundaries can bear
it, and GO106 serves this task manager over HTTP — handlers, JSON
contracts, and error surfaces included. Keep the checklist. It
generalises.


> ***Key points.***
>
> 
>   - The audit is the deliverable's first draft: checklist first,
>     fixes second, submission third.
>   - Milestone state = layered packages, JSON store default,
>     documented error surface, vet/gofmt clean, golden behaviour
>     unchanged since Block 1.
>   - Deferred items are written down with reasons — or they are not
>     deferred, they are missed.
> 


### Recommended videos

No video was verified for this session's topics to the pack's protocol.
Revisit any of the course's five recorded talks (Chapters 1, 2, 7, 13)
for the thread you most want to consolidate before the exam.
