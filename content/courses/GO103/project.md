## Project Brief — "Task Manager, Idiomatically"

The course project is the Block 2 milestone of the Semester 1 running
project: take your Block 1 task manager CLI (with its link-shortener
module) and refactor it — **behaviour unchanged** — into the idiomatic
form this course teaches. Its second half (the full test suite, race
detector, and lint in CI) is GO104's deliverable, built in parallel on
the seams this refactor creates.

**Weight:** 35% of the course grade. **Pass standard:** the acceptance
criteria below, assessed with the rubric in this brief.

### Requirements

1. **Persistence behind an interface.** A small consumer-side `Store`
   interface, with three working implementations:
   in-memory; file (line-based, atomic save); JSON (streaming, strict
   decoding).
2. **A documented error vocabulary.** Sentinel errors for
   not-found/duplicate/invalid states; a typed `ValidationError`
   carrying field-level detail (joined for multiple failures); `%w`
   wrapping at every layer boundary. The CLI is the only component
   that prints errors or sets exit codes.
3. **Package structure.** At least three packages (`cmd/…` entry point,
   domain, storage) with an acyclic, one-way import graph. Every
   exported identifier carries a doc comment.
4. **Generics, justified.** Generics appear only where the Session 16
   framework justifies them, each with a one-line justification
   comment. The standard generic packages (`slices`, `maps`, `cmp`)
   are used instead of hand-rolled helpers.
5. **Features absorbed.** Due dates (Session 22) and slug generation
   (Session 21) are integrated as features, delivered through the
   refactored structure — the refactor must absorb new features, not
   just rearrange old ones.

### Acceptance criteria

- The Block 1 behaviour test script (command transcripts) passes
  identically against the refactored program.
- `gofmt` and `go vet` are clean across the module.
- The error vocabulary is documented in the domain package's package
  comment.
- No error is classified by string matching anywhere in the code.
- The import graph is acyclic, verified with `go list`.

### Reference solution outline

The pack ships a complete reference implementation; its shape (not its
exact code) is the expected target:

```
taskman/                          module taskman
├── cmd/
│   └── taskman/
│       └── main.go               wiring; consumer-side interfaces;
│                                 the only error printer / exit codes
└── internal/
    ├── task/
    │   └── task.go               Base, Task, Link; Date; Slugify;
    │                             ValidateNewTask; the error vocabulary
    └── store/
        ├── memory.go             Memory: slice-backed
        ├── file.go               File: line format, atomic save
        └── json.go               JSON: streaming Encoder/Decoder,
                                  DisallowUnknownFields
```
**(diagram)**

- *Interfaces (declared by the consumer, in `cmd/taskman`):*
  `TaskReader` (`Get`, `List`), `TaskWriter` (`Add`, `Complete`),
  composed `TaskStore`; `LinkStore` (`Shorten`, `Links`); a top-level
  `Store` composing both. Implementations in `internal/store` are
  returned as concrete types and only ever consumed through these.
- *Error catalogue (`internal/task`, documented in its package
  comment):* `ErrNotFound` (no task/link with the given key),
  `ErrDuplicate` (a task or slug already exists), `ErrInvalidInput`
  (the sentinel behind `*ValidationError`, which carries the field and
  problem and unwraps to it). Store implementations wrap OS causes
  with `%w`; `cmd/taskman` classifies with `Is`/`As`, prints once, and
  exits non-zero on failure.
- **Domain details:** `Base` (ID, CreatedAt) embedded in `Task` and
  `Link` (Session 3); `Date` wrapping `time.Time` with the
  `2006-01-02` JSON form (Sessions 22–23); `Slugify` per Session 21's
  policy.
- **Refactor sequence** (mirroring Sessions 6, 12, 18, 24): interface
  first (behaviour identical, two implementations) → error pass
  (vocabulary, single printing point) → package split (acyclic,
  golden outputs re-verified) → features (slugs, due dates, JSON
  store) absorbed through the finished structure.

Verified behaviour of the reference (from its own runs): JSON store
add/list/done/shorten/links round-trip; duplicate add reports
`taskman: add task "Write the GO103 pack": already exists`; a missing
task reports `taskman: task 99: not found`; invalid input reports
`taskman: invalid input: title: must not be empty`; the file store's
lines read `1<TAB>0<TAB>2026-12-01<TAB>File store task` (id, done flag,
due date, title); a stored due date appears in JSON as
`"due": "2026-11-20"` via the custom `Date` marshalling.

### Marking rubric

Each dimension is scored *excellent / competent / developing /
insufficient*; the project grade aggregates them against the
acceptance criteria.


| **Dimension** | **What the bands mean** |
| --- | --- |
| Correctness | Excellent: Block 1 transcripts pass identically and edge cases (empty input, missing file, bad JSON) behave deliberately. Competent: transcripts pass; an edge case is unhandled but not corrupting. Developing: a transcript difference or a silently-wrong edge case. Insufficient: behaviour changed in normal use. |
| Code quality | Excellent: gofmt/vet clean, names read aloud without stutter, small functions, no pollution, generics all justified. Competent: minor naming/style lapses. Developing: unjustified generics or a fat interface survives. Insufficient: pervasive anti-patterns from the clinics. |
| Tests (in-course) | Excellent: behaviour transcripts plus voluntarily added checks/scenario runs covering the failure zoo. Competent: transcripts and demonstrated scenarios. Developing: transcripts only, scenarios partial. Insufficient: no runnable evidence. |
| Error handling | Excellent: full Section-8 discipline — documented sentinels, `Is`/`As` only, chains intact, single printing point, boundary translation where relevant. Competent: one lapse (a restated wrap, an extra print site). Developing: string matching or log-and-return present. Insufficient: errors swallowed or panic reachable from input. |
| Documentation | Excellent: `go doc` reads as an API page; error vocabulary in the package comment; README complete. Competent: all exported symbols documented; README thin. Developing: missing doc comments. Insufficient: exported surface undocumented. |
| Design | Excellent: interface small and consumer-placed, graph acyclic and drawable, packages cohesive. Competent: one questionable placement, defended in writing. Developing: producer-side interface or a reversed arrow. Insufficient: cycles laundered or a monolith renamed, not split. |
