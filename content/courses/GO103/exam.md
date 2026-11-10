## Final Exam

**Weight:** 30% of the course grade. **Form:** theory 40% (written) /
practical 60% (a timed refactor-and-extend task on an unseen small
program, marked against the course rubric). Held in the Semester 1
assessment week alongside the running-project demo. The specimen below
is representative in structure, length, and standard; the live paper
differs in content.

### Theory paper (specimen) — 40 marks, 45 minutes

**Answer all questions. Marks per question in brackets.**

1. An interface value is assigned a nil `*StoreError`. A colleague
   insists the result "is nil, obviously". Explain, in terms of what
   an interface value holds, why they are wrong, and state the
   signature-level habit that prevents the bug class entirely. [5]
2. "Embedding is Go's inheritance." Refute in at most six lines,
   covering subtyping, method promotion, and dispatch. [5]
3. Two `fmt.Errorf` calls print the same message; one uses `%v`, the
   other `%w`. Describe the difference in the **values**, and name the
   two standard functions whose behaviour diverges because of it. [4]
4. Design the error vocabulary for a small library that stores notes:
   callers must distinguish "note absent" from "input invalid", and
   for invalid input need to know **which field** failed. Give the
   declarations (types and one-line docs) and one caller snippet per
   condition. [6]
5. A constraint reads `interface{ ~int | ~float64 }`. (a) Why the `~`?
   (b) Inside a function constrained by it, which operations are
   legal, and what decides legality? (c) Why can a variable not be
   declared of this type? [5]
6. Give the four-question decision framework for generics vs interface
   vs concrete code, and apply it to: a deduplication helper; a
   payment-provider seam; a repository for the codebase's only entity.
   [6]
7. State the dependency-direction rules for a layered Go program, and
   explain what an import cycle is telling you. [4]
8. A save function writes directly to its target file with a buffered
   writer and `defer`d close. Identify two distinct correctness risks
   and the idioms that retire them. [5]

#### Theory marking scheme (summary)

1. Pair model (dynamic type + value) [2]; typed nil sets the type
   word so the interface is non-nil [2]; habit: declare error returns
   as the `error` interface [1].
2. No subtyping — a `Task` embedding `Base` is not a `Base` [2];
   promotion is selector sugar to the embedded value [1]; no dynamic
   dispatch — embedded methods run with the embedded receiver and
   never see the container; shadowing ≠ overriding [2].
3. `%w` builds an `Unwrap()` chain containing the cause; `%v` renders
   text only [2]. Divergence: `errors.Is` and `errors.As` [2].
4. Two sentinels with when-returned docs [2]; a typed validation
   error with a field member, `Error()`, and `Unwrap()` to the
   invalid sentinel [2]; callers: `errors.Is` for absence, `errors.As`
   (or `Is`) for invalid with field use [2].
5. (a) admits defined types whose underlying type is listed [2].
   (b) operations supported by **every** member of the set [2].
   (c) constraint interfaces define type sets for parameters, not
   value types [1].
6. Framework stated (identical algorithm → generics; varying behaviour
   → interface; one type today → concrete; runtime substitution →
   interface) [2]; verdicts: dedupe = generics [1], payment seam =
   interface [2], single-entity repository = concrete [1].
7. `main` wires; domain imports nothing of the program; storage knows
   nothing of the CLI; interfaces live with consumers [2]. A cycle
   signals a misplaced type/interface (or a package doing two jobs)
   [2].
8. Risks: unflushed buffer data loss / close error unread [2]; torn
   or truncated file on crash mid-write [1]. Idioms: explicit
   flush-then-close with errors checked on write paths [1];
   temp-in-same-directory + rename atomic publish [1].

### Practical paper (specimen) — 60 marks, 2 hours

**The task.** You are given an unseen single-package program (~250
lines): a bookmark manager with a working happy path and the full set
of faults this course exists to fix — a producer-side fat interface, a
typed-nil bug latent in one error return, string-matching
classification, log-and-return at two layers, a hand-rolled generic
helper the standard library covers, direct-write saves, an unguarded
`Scanner` import, and pattern-style date formatting (`YYYY-MM-DD`)
that misprints.

Refactor and extend it, keeping observable happy-path behaviour
identical (a transcript is provided and re-run by the marker):

1. Place a small consumer-side interface at the storage seam and add a
   second implementation behind it. [10]
2. Give the program a documented error vocabulary; convert all
   classification to `Is`/`As`; concentrate printing and exit codes at
   the top level. [14]
3. Fix the typed-nil return at its signature. [6]
4. Replace the hand-rolled helper with the standard generic package
   equivalent; simplify or justify any remaining generic code in
   comments. [8]
5. Make saves atomic and the import survive an over-long line,
   reporting the failure class. [10]
6. Fix the date output using a reference-time layout, with one
   regression check demonstrating the before/after. [6]
7. Package split: at minimum a domain package and a `cmd` entry,
   acyclic, doc comments on exported identifiers. [6]

#### Practical marking scheme (summary)

Marked against the course rubric (correctness, code quality, tests/
evidence, error handling, documentation, design) with the
task-specific anchors above. Behaviour: the provided transcript must
pass byte-identically for full correctness credit on items 1–6; any
happy-path difference caps the practical at the competent band.
Item-specific notes: (2) full marks require the vocabulary documented
in a package comment and zero string-matching greps; (3) requires the
**signature** changed, not a caller-side workaround; (5) requires the
temp file in the target's directory and `Scanner.Err()` checked;
(6) requires the regression check to fail on the old layout and pass
on the new.

### Remediation

Below the 70% pass mark, one re-assessment per component is offered
after targeted re-study routed by the "What to review if you are
stuck" map in this pack's appendices.
