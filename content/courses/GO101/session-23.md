## Chapter 23 — Consolidation lab: finish, refactor, document

**Objectives.** Run the full quality-gate set on the project — format, vet, documentation, README — and refactor against a written review checklist. **Time budget:** about 2 hours, roughly 40 minutes of theory and 80 minutes hands-on.

### Theory

#### The gates, in the order you run them

1. `gofmt -l .` — prints files whose formatting differs from canonical. Empty output is the only passing state. (`go fmt ./...` rewrites in place; CI-style checking uses `-l`.)
2. `go vet ./...` — the standard analysers: `Printf` verb/argument mismatches, suspicious constructs, unreachable patterns. Silence is passing.
3. `go build ./...` and a manual run of the acceptance script — it compiles **and behaves** (Sessions 20–21).
4. Documentation pass: package comments present, every exported name documented, `go doc` reads clean (Session 19).
5. README: what the program is, how to build, how to run, the command list, the storage format. Written for the next reader — who is usually you in three months.

Gates are cheap, mechanical and non-negotiable: they run before every commit in GO102's workflow and before every assessment submission in this programme. The point of mechanising them is to free human review for what tools cannot check.

#### Refactoring against a checklist

Human review — of your own code first — checks the things this course taught as judgement:

- Names say what things are (Session 2); no `data`, `tmp`, `helper` survivors.
- Functions are short enough to hold in view; the happy path is at the margin (Sessions 7–8).
- Errors are checked where they occur and say what failed with context (Sessions 8, 22).
- Receiver choices are consistent per type (Session 14); no value-receiver mutators.
- No discarded errors without a written reason; no `_` that lies (Session 8).
- Deterministic output anywhere a map is involved (Session 12).
- Comments explain **why**, doc comments document contracts; commented-out code is deleted, not kept (version control — GO102 — remembers).

Refactoring rule for this session: behaviour-preserving changes only, gates green after each small step. If a "cleanup" changes behaviour, it is not a refactor; it is a change wearing a disguise, and it gets its own step and its own verification.

#### The README as a deliverable

A minimal professional README for this project contains: one-paragraph purpose; build (`go build`), run examples covering every command; the file format (three lines: record kinds, field order, the counter rule); and known limits stated plainly (single file storage, no concurrency, plain-text format by design). Honesty in the limits section is a quality signal, not an admission.

### Worked example

#### Example 23.1 — The gates, run on the reference build

Real output on the finished project (Sessions 19–21):

```text
$ gofmt -l .
(no output — every file canonical)

$ go vet ./...
(no output — no findings)

$ go build ./... && echo BUILD-OK
BUILD-OK
```

Three silences and one OK: that **is** the report. A gate that prints something has failed, and its output is the work list. Keep this transcript shape in your own submission notes — assessors read gate output, not gate intentions.

#### Example 23.2 — Before/after: the review checklist at work

Before (compiles, passes gates — and still not acceptable):

```go
func f(d []Task) string {
	x := 0
	for _, t := range d {
		if !(t.Status != StatusDone) {
			x++
		}
	}
	return fmt.Sprintf("%d", x)
}
```

After (same behaviour; names, guard shape, no double negative, result named for its meaning):

```go
// summarise renders one line per task count.
func summarise(pending, done int) string {
	if pending == 0 && done == 0 {
		return "no tasks yet"
	}
	return fmt.Sprintf("%d pending, %d done", pending, done)
}
```

The verified solution file for this session's Exercise 23.1 contains the runnable version of the "after" — the transformation's lesson is that gates are the floor, and the checklist is the standard.

### Guided lab

1. Gate run: execute all five gates on your project build and record outputs verbatim. Fix findings one at a time, re-running the failing gate after each fix. 

> ***Guided lab.***
>
> Expected: a transcript ending in silence from `gofmt -l` and `go vet`, a successful build, and the acceptance script passing.


2. Self-review: swap roles — review your Session 20 code as if a colleague wrote it, against the checklist, in writing. Then apply the top three findings as behaviour-preserving refactors, gates green between steps. 

> ***Guided lab.***
>
> Expected: a written findings list; each applied fix is a separate, verified step.


3. Write the README for your build to the theory's five-part shape; test it by following it literally — build and run using **only** the README's instructions, from a clean copy of the directory.

### Practice exercises

- **Exercise 23.1 (core).** Refactor a provided messy-but-working program: canonical format, honest names, guard clauses, no dead code — gates silent at the end, behaviour identical on the given inputs.
- **Exercise 23.2 (core).** Documentation pass on a small API: package comment plus a doc comment per exported name, each starting with the name and stating a contract (not a repetition).
- **Exercise 23.3 (stretch).** A five-command demo script (as data in a program that prints it, numbered) that shows the whole CLI in under a minute — plus, on paper, the README section it belongs in.

Solutions are in the appendix (Appendix A, Chapter 23); the sample README is Appendix E material — compare yours against the shape, not the words.

### Common errors and pitfalls

- **Running gates at the end only.** Gates are per-step hygiene; a final-only run turns ten one-line fixes into an archaeological dig.
- **"Refactoring" that changes behaviour.** Split the work: refactor (verified identical) or change (verified intended) — never both in one step.
- **Documentation that repeats the name.** `// Add adds a task` documents nothing. State the guarantee: what it returns, what it allocates, what it persists.
- **README drift.** Commands change; the README does not — until a reader follows it literally (the lab's test). Treat doc updates as part of the change that made them necessary.

### Session summary

Quality is a pipeline, not an inspection: format and vet mechanically, documentation and README by habit, human review by checklist, refactoring in small verified steps. The project now passes all five gates — the state every later course assumes as its starting line.


> ***Key points.***
>
> 
> - Gates, in order: `gofmt -l`, `go vet`, build + acceptance run, `go doc` pass, README.
> - Silence is the passing output. Anything printed is the work list.
> - Refactors preserve behaviour and land in small, gate-green steps.
> - Doc comments state contracts; READMEs are tested by following them literally.
> 


### Recommended videos

- **Go Modules, Versions and Workspaces, End to End** — Ghaznix — https://www.youtube.com/watch?v=24iRLLn5ico — its `go.mod` and layout hygiene sections are the module-level half of this session's gates.
- **Golang Tutorial for Beginners | Full Go Course** — TechWorld with Nana — https://www.youtube.com/watch?v=yyUHQIec83I — the packages chapter (2:22:36) is a good final check on whether your layout reads like idiomatic Go.
