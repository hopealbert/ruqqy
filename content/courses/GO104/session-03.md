## Chapter 3 — Subtests and parallel subtests

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Structure table cases as named subtests with `t.Run` and select individual subtests from the command line.
- Explain how spaces in subtest names are sanitised and how `-run` patterns match hierarchy levels.
- Run independent subtests in parallel with `t.Parallel`, and diagnose the shared-fixture failure it can expose.

### Theory

#### What t.Run buys you

`t.Run(name, f)` executes `f` as a subtest: a named child of the running test, with its own `*testing.T`, its own failure accounting, and its own line in the `-v` output. Inside a table loop, it turns each row into an independently reported, independently selectable unit — the remedy for the one weakness of the plain table form, where the first `Fatal` hides the remaining rows and a failure names a line in the loop rather than a case you can rerun alone.

Selection is the practical payoff. `-run TestParseDueSubtests/leap_day_common_year` runs exactly one case. The pattern is a slash-separated sequence of regular expressions, one per hierarchy level. Names are sanitised for matching: spaces become underscores, and non-printing characters are escaped. This is why case names in this course are written as short phrases — they reappear, underscored, in every command you type to rerun them.

Subtests also change failure semantics usefully: a `t.Fatal` inside one subtest ends that subtest, not the table. Each row reports its own verdict, so one broken case no longer conceals the state of the rest — the property Session 1 noted a single large test can never have.

#### Parallel subtests and the pause rule

A subtest that calls `t.Parallel()` pauses until its parent test function returns, then runs concurrently with its sibling parallel subtests. The pause is the mechanism that makes the table idiom safe to write: the loop finishes creating all subtests before any of them starts, so in Go 1.22 and later — where each loop iteration has its own variables — the captured row is the right row. This is precisely why the pre-1.22 loop-variable capture bug, famous in older Go code, no longer bites here, and this pack (Go 1.27.3) does not teach the old workaround.

Parallelism is not free, and it is not automatically safe. It is safe when cases are independent: separate inputs, no shared mutable state, no shared files. The moment subtests write to a shared variable, a shared buffer, or the same path, parallelism converts a correct-looking suite into a race — and the race detector, which you meet properly in Session 17, is already able to show you the crime today, as Example 3.2 does. The rule for this course: mark a subtest parallel only when you can name its fixtures and they are its own.

### Worked examples

#### Example 3.1 — Table rows as parallel subtests

The date table restructured with `t.Run`, each subtest marked parallel. The `-v` output shows the mechanics honestly: subtests pause (`PAUSE`), resume together (`CONT`), and report individually.

File: `task_test.go`

```go
package task

import "testing"

func TestParseDueSubtests(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"ordinary date", "2026-03-01", false},
		{"leap day leap year", "2028-02-29", false},
		{"leap day common year", "2026-02-29", true},
		{"empty input", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := ParseDue(tt.input)
			if tt.wantErr && err == nil {
				t.Errorf("ParseDue(%q) succeeded, want error", tt.input)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("ParseDue(%q) error = %v, want nil", tt.input, err)
			}
		})
	}
}
```

Two runs are captured. The full run shows all four subtests passing with hierarchical names. The second run selects exactly one subtest by its sanitised name, `leap_day_common_year` — the spaces in the case name became underscores in the pattern. This is the workflow you will use constantly: a checkpoint failure names a subtest, and you rerun that subtest alone in under a second while you work on it.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestParseDueSubtests
=== RUN   TestParseDueSubtests/ordinary_date
=== PAUSE TestParseDueSubtests/ordinary_date
=== RUN   TestParseDueSubtests/leap_day_leap_year
=== PAUSE TestParseDueSubtests/leap_day_leap_year
=== RUN   TestParseDueSubtests/leap_day_common_year
=== PAUSE TestParseDueSubtests/leap_day_common_year
=== RUN   TestParseDueSubtests/empty_input
=== PAUSE TestParseDueSubtests/empty_input
=== CONT  TestParseDueSubtests/ordinary_date
=== CONT  TestParseDueSubtests/empty_input
=== CONT  TestParseDueSubtests/leap_day_common_year
=== CONT  TestParseDueSubtests/leap_day_leap_year
--- PASS: TestParseDueSubtests (0.00s)
    --- PASS: TestParseDueSubtests/ordinary_date (0.00s)
    --- PASS: TestParseDueSubtests/empty_input (0.00s)
    --- PASS: TestParseDueSubtests/leap_day_common_year (0.00s)
    --- PASS: TestParseDueSubtests/leap_day_leap_year (0.00s)
PASS
ok  	codecheck/ex03	0.096s
[exit 0]
$ go test -v -count=1 -run 'TestParseDueSubtests/leap_day_common_year' ./...
=== RUN   TestParseDueSubtests
=== RUN   TestParseDueSubtests/leap_day_common_year
=== PAUSE TestParseDueSubtests/leap_day_common_year
=== CONT  TestParseDueSubtests/leap_day_common_year
--- PASS: TestParseDueSubtests (0.00s)
    --- PASS: TestParseDueSubtests/leap_day_common_year (0.00s)
PASS
ok  	codecheck/ex03	0.164s
[exit 0]
```

#### Example 3.2 — The shared fixture, caught by the race detector

The same shape, broken on purpose: every parallel subtest writes its result into one shared variable. The values happen to be equal often enough that the test can pass silently — but run under `-race`, the detector reports the unsynchronised writes immediately.

File: `task_test.go`

```go
package task

import "testing"

// BROKEN ON PURPOSE: every parallel subtest writes to the same shared
// variable. The race detector shows the bug immediately.
func TestSharedFixture(t *testing.T) {
    shared := ""
    for _, input := range []string{"2026-03-01", "2028-02-29", "2030-12-25"} {
        t.Run(input, func(t *testing.T) {
            t.Parallel()
            got, err := ParseDue(input)
            if err != nil {
                t.Fatalf("ParseDue(%q): %v", input, err)
            }
            shared = FormatDue(got) // data race: unsynchronised shared write
            _ = shared
        })
    }
}
```

Read the captured output for three things: the `WARNING: DATA RACE` banner, the two stack traces identifying the writing goroutines and the test file lines, and the non-zero exit. The fix is not a lock — it is deleting the sharing: each subtest keeps its result in its own local variable (and, in real suites, its own `t.TempDir`, its own fake store, its own fixture copy). Session 17 teaches you to read a race report line by line; today, simply register that the detector turned an invisible, intermittent bug into a printed diagnosis.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -race -count=1 -run TestSharedFixture ./...
==================
WARNING: DATA RACE
Write at 0x00c00012a2e0 by goroutine 11:
  codecheck/ex03fail.TestSharedFixture.func1()
      deliverables/packs-work/GO104/codecheck/ex03fail/task_test.go:16 +0x18d
  testing.tRunner()
      src/testing/testing.go:2195 +0x21c
  testing.(*T).Run.gowrap1()
      src/testing/testing.go:2260 +0x38

Previous write at 0x00c00012a2e0 by goroutine 9:
  codecheck/ex03fail.TestSharedFixture.func1()
      deliverables/packs-work/GO104/codecheck/ex03fail/task_test.go:16 +0x18d
  testing.tRunner()
      src/testing/testing.go:2195 +0x21c
  testing.(*T).Run.gowrap1()
      src/testing/testing.go:2260 +0x38

Goroutine 11 (running) created at:
  testing.(*T).Run()
      src/testing/testing.go:2260 +0xb12
  codecheck/ex03fail.TestSharedFixture()
      deliverables/packs-work/GO104/codecheck/ex03fail/task_test.go:10 +0x104
  testing.tRunner()
      src/testing/testing.go:2195 +0x21c
  testing.(*T).Run.gowrap1()
      src/testing/testing.go:2260 +0x38

Goroutine 9 (running) created at:
  testing.(*T).Run()
      src/testing/testing.go:2260 +0xb12
  codecheck/ex03fail.TestSharedFixture()
      deliverables/packs-work/GO104/codecheck/ex03fail/task_test.go:10 +0x104
  testing.tRunner()
      src/testing/testing.go:2195 +0x21c
  testing.(*T).Run.gowrap1()
      src/testing/testing.go:2260 +0x38
==================
--- FAIL: TestSharedFixture (0.00s)
    --- FAIL: TestSharedFixture/2030-12-25 (0.00s)
        testing.go:1867: race detected during execution of test
    --- FAIL: TestSharedFixture/2026-03-01 (0.00s)
        testing.go:1867: race detected during execution of test
FAIL
FAIL	codecheck/ex03fail	0.310s
FAIL
[exit 1]
```

### Reading the evidence

Example 3.2's captured race report is short — two goroutines, one map, one warning — and it teaches the report's grammar, which Chapter 17 uses at full scale. The header `WARNING: DATA RACE` is the detector's only verdict line; everything after it is evidence. The first block names a **write** (`Write at 0x... by goroutine 9`) and the stack that performed it: read it bottom-up — `main` code at the bottom frames, your test's frame in the middle, the top frame is the exact instruction. The second block names the **previous** access by another goroutine, with its stack. Between the two blocks sits the whole diagnosis: same address (the shared fixture map), no synchronisation edge mentioned anywhere — because none exists. Two features distinguish a race report from an ordinary failure. First, the addresses and goroutine numbers change between runs; the **shape** never does, and shape is what you learn to recognise. Second, the program often continues and may even pass its assertions: the race is reported on stderr by the runtime, and the test verdict and the race verdict are separate accounts — which is why `-race` changes the exit status even when every test 'passed'. When you meet this in your own suite, resist fixing by instinct: identify the two stacks, name the shared object, then choose the Chapter's remedy (fresh fixture per subtest) rather than the reflexive one (a mutex around shared test state, which serialises the tests and hides the design smell).

### Guided lab

1. Restructure your Session 2 tables as subtests. Keep the case names; run with `-v` and confirm the hierarchy in the output.
2. Select one failing-or-passing subtest from the command line using its sanitised name. Break that case's expectation and show that only that subtest fails while its siblings still report.
3. Mark the date-parsing subtests parallel. They are independent — separate inputs, no shared state — and the suite should stay green under `-count=10`.
4. Now reproduce Example 3.2's mistake in a scratch test: a shared result variable written by parallel subtests. Run it normally (watch it possibly pass), then under `-race`. Record both outcomes in your notes with the explanation.
5. Fix the scratch test by removing the sharing, and confirm `-race` is silent.
6. Take the shared-fixture race from Example 3.2, fix it by fixture construction, and then prove the fix by running `-race -count=10`: file the before and after outputs side by side.
7. Write one parallel subtest set for a read-only function and justify, in a comment, why sharing is safe **for reads** — naming the exact property that makes it so.


> ***Guided lab.***
>
> Checkpoint: you can rerun any single case by name in one command, and your notes contain a race report from your own shared-fixture experiment with the fix explained in one sentence.


### Practice exercises

- **(core)** Convert one more of your project's tables to parallel subtests. Before marking them parallel, write down each subtest's fixtures and why they are independent; keep the note with the test file as a comment.
- **(core)** Using `-run` with a pattern that matches a parent but only some children, demonstrate partial selection. Record the command and the output lines that prove which subtests ran.
- **(stretch)** Create a scratch suite in which a parent test's `t.Fatal` and a subtest's `t.Fatal` both occur. From the `-v` output alone, explain the execution order and which failures were reported, and why.
- **(stretch)** Construct a test that is green with `-count=1`, red under `-count=10` **without** `-race`, and green again once its hidden shared state is removed. Name the state, and explain why repetition found what the race detector was not needed for.

### Common errors and pitfalls

Calling `t.Parallel()` in the parent test rather than in each subtest is a common slip; the parent is not what you meant to parallelise, and the semantics surprise everyone the first time.

A subtest name containing a slash creates an extra hierarchy level, which changes the `-run` pattern needed to select it. Keep names slash-free.

Parallel subtests that share a fixture file path corrupt each other exactly like Example 3.2's variable, only slower and harder to see. Per-subtest `t.TempDir()` (Session 5) is the standard cure.

Finally: parallelism hides ordering bugs by making them intermittent. If a suite passes serially and fails in parallel, believe the parallel run — it has found shared state you did not know you had.

### Session summary

`t.Run` turns table rows into named, individually selectable, independently failing subtests. Parallel subtests pause until the parent returns, then run together — safe exactly when their fixtures are their own. The race detector converts the shared-fixture mistake from an intermittent mystery into a printed report.


> ***Key points.***
>
> - Subtest names are case names with spaces turned into underscores for `-run` selection.
> - A `Fatal` in a subtest ends only that subtest.
> - `t.Parallel` pauses until the parent returns; Go 1.22+ loop variables make row capture safe.
> - Parallel plus shared mutable state equals a race. Fixtures must be per-subtest.


### Recommended videos

- **Intro to Unit Testing in Golang** — Utkarsh Mani Tripathi (Go Singapore) (≈43 min). The subtests segment at 17:49 and parallel tests at 18:22 show the mechanics of this session on live code. https://www.youtube.com/watch?v=SzFsEmt9lhA
