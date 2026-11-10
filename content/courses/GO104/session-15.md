## Chapter 15 — Fuzzing I: targets and seed corpora

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Write a fuzz target expressing invariants — never panic, and round-trip where the format allows.
- Seed the corpus from existing table-test cases and run a time-boxed fuzzing session with `-fuzztime`.
- Read fuzzing output: execs, coverage of new inputs, and where corpora live.

### Theory

#### Mutation fuzzing, in one mechanism

A fuzz target is a test-shaped function, `FuzzXxx(f *testing.F)`, that registers seed inputs with `f.Add` and defines a property the code must hold for **every** input of the given types. Run as an ordinary test (`go test`), it executes the seeds as unit cases. Run with `-fuzz`, the engine mutates the seeds — flipping bytes, splicing inputs, trying the interesting integers and string fragments it keeps in its dictionaries — executes millions of variants, keeps the ones that reach new code paths, and reports any input that violates the property or crashes the process. The seeds are therefore not decoration: they are the gene pool. Seeding from your existing table cases, as this session does, gives the mutator valid and near-valid starting material, which is why the pack's first target begins from Session 2's date table.

What the target asserts is the design work. The universal invariant is **never panic**: a parser that panics on hostile input is a denial-of-service in a server. Beyond that, properties must be true of the specification, not of the implementation. The round-trip property used in Example 15.1 — if the parser accepts a string, formatting the result must reproduce that string exactly — is the classic shape: it constrains the pair of functions against each other and against the format, without transcribing either one's code.

#### Corpora, on disk and in cache

Two corpora exist. The cache corpus, under the build cache, is where the engine accumulates interesting inputs during a run; it is machine-local and disposable. The repository corpus, under `testdata/fuzz/<TargetName>/`, is where **failing** inputs are written when a crash is found — those files are source code: they are committed, and from then on the ordinary test run executes them as regression cases. Understanding that distinction explains the session's deliverable discipline: a clean run's growth in the cache corpus is a statistic to note; a written corpus file is an artefact to triage, which is Session 16.

### Worked examples

#### Example 15.1 — A fuzz target for the date parser

The due-date parser fuzzed against two invariants: no panic on any input, and exact round-trip for anything accepted. Seeds are Session 2's table cases. The captured run is a real 30-second session on the pack's machine.

File: `parse.go`

```go
package task

import (
	"fmt"
	"time"
)

func ParseDue(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse due date %q: %w", s, err)
	}
	return t, nil
}

func FormatDue(t time.Time) string { return t.Format("2006-01-02") }
```

File: `fuzz_test.go`

```go
package task

import "testing"

func FuzzParseDue(f *testing.F) {
	f.Add("2026-03-01")
	f.Add("2028-02-29")
	f.Add("")
	f.Add("not-a-date")
	f.Fuzz(func(t *testing.T, s string) {
		parsed, err := ParseDue(s)
		if err != nil {
			return // rejection is always acceptable
		}
		// Invariant: anything accepted must round-trip exactly.
		if FormatDue(parsed) != s {
			t.Errorf("round trip broken: ParseDue(%q) formatted back to %q", s, FormatDue(parsed))
		}
	})
}
```

The target's shape repays study. The rejection path returns silently — rejection is always acceptable, so the property constrains only accepted inputs. That asymmetry is the most common fuzz-design error in reverse: asserting that valid-looking inputs must parse would fail the target on inputs the specification is entitled to refuse. Read the run output for its vocabulary: `execs` counts executions, `new interesting input` events mark corpus growth, and the elapsed-time lines are the engine reporting its own exploration. A clean 30 seconds with growth and no failure is a good first session: the parser's contract held against everything the mutator found.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -count=1 ./...
ok  	codecheck/ex15	0.010s
[exit 0]
$ go test -run '^$' -fuzz FuzzParseDue -fuzztime=30s .
fuzz: elapsed: 0s, gathering baseline coverage: 0/52 completed
fuzz: elapsed: 0s, gathering baseline coverage: 52/52 completed, now fuzzing with 4 workers
fuzz: elapsed: 3s, execs: 31924 (10633/sec), new interesting: 10 (total: 62)
fuzz: elapsed: 6s, execs: 47365 (5148/sec), new interesting: 12 (total: 64)
fuzz: elapsed: 9s, execs: 84720 (12415/sec), new interesting: 18 (total: 70)
fuzz: elapsed: 12s, execs: 84720 (0/sec), new interesting: 18 (total: 70)
fuzz: elapsed: 15s, execs: 84720 (0/sec), new interesting: 18 (total: 70)
fuzz: elapsed: 18s, execs: 84720 (0/sec), new interesting: 18 (total: 70)
fuzz: elapsed: 21s, execs: 84720 (0/sec), new interesting: 18 (total: 70)
fuzz: elapsed: 24s, execs: 153061 (22783/sec), new interesting: 19 (total: 71)
fuzz: elapsed: 27s, execs: 235452 (27478/sec), new interesting: 25 (total: 77)
fuzz: elapsed: 30s, execs: 372357 (44701/sec), new interesting: 29 (total: 81)
fuzz: elapsed: 31s, execs: 372357 (0/sec), new interesting: 29 (total: 81)
PASS
ok  	codecheck/ex15	31.096s
[exit 0]
```

### Reading the evidence

Example 15.1's final statistics line compresses a 30-second campaign into four numbers, and each has a reading. `execs: 372357` — the engine executed a third of a million inputs; divide by elapsed time and you have the throughput that tells you whether your target is fuzzable at speed or spends its budget on setup (a target doing file I/O per input will show it here first). `new interesting: 29 (total: 81)` — twenty-nine inputs earned permanent corpus status during the run by reaching code no previous input had reached; the corpus grew from your seeds to 81 citizens, each one a path the engine refuses to forget. A run whose 'new interesting' stays at zero is not a clean bill of health; it is a target the engine cannot learn from — usually because the property is checked before the interesting code, or the input grammar is unreachable from your seeds. And the number that is **absent**: failures. The line reports exploration, not verdict; the verdict is the run's exit and the presence or absence of a filed input. Read fuzz statistics the way Chapter 14 taught you to read benchstat: for what they can claim (paths explored, throughput, growth), never for what they cannot (correctness).

### Guided lab

1. Write the fuzz target for your project's due-date parser with the two invariants of Example 15.1. Seed it from your table-test cases, valid and invalid alike.
2. Run it as a unit test first (`go test`) — the seeds must pass as ordinary cases before any fuzzing begins.
3. Run a 60-second fuzzing session (`-fuzztime=60s`). Record in your notes: total execs, corpus growth events, and anything that surprised you.
4. Inspect the cache corpus location the output names. Confirm no failing input was written to `testdata/fuzz` (a clean run writes none).
5. Add one seed of your own design — an input you believe is near a boundary the table cases do not touch — and note why you chose it.
6. Extend the seed corpus of your target with every row of your existing unit tables for the same function, then re-run and compare corpus growth against the un-seeded run; file both statistics lines.
7. State the acceptance half of your property out loud and try to falsify it against the specification; if it survives, write the specification sentence that justifies it beside the target.


> ***Guided lab.***
>
> Checkpoint: the target passes as a unit test, the 60-second run is recorded with its statistics, and your seed choices are traceable to the table cases plus one deliberate boundary seed.


### Practice exercises

- **(core)** Write a fuzz target for the title validator. Its invariant cannot be round-trip; design one from the specification (for example: accepted titles trim to themselves within the length limit, and validation never panics). Defend the property in two sentences.
- **(core)** Demonstrate the seed effect: run two 20-second sessions, one with only an empty-string seed and one with your full seed set, and compare corpus growth. Explain the difference in terms of the mutator's starting material.
- **(stretch)** Extend the date target with a second property: any accepted date, incremented by one day through the time package and reformatted, must also parse. Run 60 seconds and report whether the stronger property held.
- **(stretch)** Write the property set (at least four properties) for a fuzz target over a title **normaliser** (trim, collapse internal whitespace, cap length). At least one property must relate input to output structurally (idempotence is the classic), and one must be about inputs the function must leave untouched.

### Common errors and pitfalls

The inverted property is the beginner's standard failure: asserting acceptance where the specification permits rejection, producing a target that 'finds' the same false bug forever. When a fuzz run fails instantly on a seed, suspect the property before the code.

Fuzzing stateful or global-state code without resetting state makes failures irreproducible — the engine replays a single input against a fresh process, and your target must be a pure function of its input. Keep targets on parsers, validators, encoders: the stateless surface.

And never fuzz with the full suite running: `-fuzz` accepts one target per run and occupies the package; the command in the lab, with `-run` narrowed, is deliberate.

### Session summary

A fuzz target states properties that must hold for all inputs; the engine mutates seeds toward new code paths and reports violations with the exact input. Seed from your tables, assert asymmetrically (rejection is free; acceptance is constrained), keep targets stateless, and treat a written corpus file as a bug report — the subject of the next session.


> ***Key points.***
>
> - Properties belong to the specification, not the implementation.
> - Seeds are the gene pool: start from your table cases.
> - Never panic is the universal invariant; round-trip is the classic second.
> - Cache corpus is statistics; `testdata/fuzz` files are committed regression cases.


### Recommended videos

- **How to write a fuzz test | Demo** — Go (official channel) (≈7 min). The canonical seven-minute demonstration: seed corpus, target, and reading the log when a crash lands. https://www.youtube.com/watch?v=y8Rpb3nrJn8
- **Intro to Unit Testing in Golang** — Utkarsh Mani Tripathi (Go Singapore) (≈43 min). The fuzzing segment at 29:59 places fuzzing in the unit-testing toolkit this course has been assembling. https://www.youtube.com/watch?v=SzFsEmt9lhA
