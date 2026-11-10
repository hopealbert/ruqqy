## Chapter 1 — Meet the testing package

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Explain how `go test` discovers, builds, and runs tests, and what binary it produces.
- Write passing and failing tests with correct failure semantics (`Error` vs `Fatal`).
- Use `-run`, `-v`, and `-count=1` deliberately, and explain the test cache.

### Theory

#### Why Go tests look the way they do

Go has no separate test framework to install, no assertion library in the standard distribution, and no test runner configuration file. Testing is a property of the toolchain itself: the `go` command finds files whose names end in `_test.go`, compiles them together with the package under test into a single temporary test binary, generates a small `main` for that binary, and runs the test functions it discovers. Understanding that one mechanism explains almost every behaviour you will meet in this course: why test files live beside the code, why a test binary can be built and kept with `go test -c`, why `go vet` runs a subset of its checks during `go test`, and why a broken test file breaks the build of the whole package's tests.

A test is an ordinary function with a strict signature: its name begins with `Test`, the next character is upper-case or a digit, and it takes exactly one argument, a pointer to `testing.T`. The compiler does not enforce this; the test runner discovers functions by that naming pattern. A function named `TestparseDue` is silently never run, which is why this course's first discipline is to read the `-v` output and count the tests that actually executed. A test that never runs is worse than no test: it lends confidence it has not earned.

#### Failure semantics: Error, Fatal, and Log

The `testing.T` value is your only channel to the runner. `t.Error` and `t.Errorf` record a failure and let the test continue; `t.Fatal` and `t.Fatalf` record a failure and stop the test immediately by calling `runtime.Goexit` in the test's goroutine. Choose by asking: can anything after this line still produce useful information? If a precondition failed — the file did not load, the parse returned an error you did not expect — continuing usually produces cascading noise, so `Fatal` is right. If you are checking a table of independent expectations, `Error` is right, because you want every broken case reported in one run.

`t.Log` writes only when the test fails or `-v` is on. That makes it the correct place for context you want in a failure report but not in routine output: the input that produced a wrong answer, the seed of a random generator, the path of a fixture.

#### The cache, and why -count=1 exists

The `go` tool caches successful test results, keyed by the package's files, flags, and environment. Run `go test` twice in a row and the second run prints `(cached)` and completes almost instantly. This is a gift during development and a trap when you believe you have just verified a fix against new data on disk: the cache cannot see files your tests read unless they are accessed through the mechanisms the tool tracks. The professional habit, used throughout this course, is `-count=1` whenever the run is evidence — a checkpoint, a CI gate, a bug report. `-count` also repeats tests, which Session 12 turns into a flakiness detector.

#### Comparison with other ecosystems

If you come from JUnit, NUnit, or pytest, the missing pieces are deliberate. There are no assertion helpers because Go's designers considered `if got != want { t.Errorf(...) }` clearer than a fluent assertion DSL, and because a failure message written by the test's author names the values that matter. There are no fixtures or lifecycle annotations; setup is ordinary code called from the test, which keeps the cost of a test visible in the test. There is no mocking framework in the standard library; Session 10 builds doubles by hand so that the mechanism is never magic. What the standard library does ship is unusually complete: subtests, benchmarks, fuzzing, coverage, and profiling hooks are all the same `testing` package you meet today.

### Worked examples

#### Example 1.1 — First tests for the task package

The task manager's core package validates titles and parses due dates. These are the first four tests written for it — plain functions, no table yet, each checking one behaviour. Note `TestParseDueValid` uses `Fatalf` when the parse error makes the later checks meaningless, while the others use `Errorf` and continue.

File: `task.go`

```go
package task

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrEmptyTitle = errors.New("title must not be empty")
var ErrTitleTooLong = errors.New("title exceeds 80 characters")
var ErrDuplicateID = errors.New("duplicate task ID")

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string { return fmt.Sprintf("invalid %s: %s", e.Field, e.Msg) }

func ValidateTitle(title string) error {
	t := strings.TrimSpace(title)
	if t == "" {
		return ErrEmptyTitle
	}
	if len([]rune(t)) > 80 {
		return ErrTitleTooLong
	}
	return nil
}

func ParseDue(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, &ValidationError{Field: "due", Msg: "date is required"}
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse due date %q: %w", s, err)
	}
	return t, nil
}

func FormatDue(t time.Time) string { return t.Format("2006-01-02") }
```

File: `task_test.go`

```go
package task

import "testing"

func TestValidateTitleAcceptsNormalTitle(t *testing.T) {
	if err := ValidateTitle("Write the report"); err != nil {
		t.Errorf("ValidateTitle(%q) returned error %v, want nil", "Write the report", err)
	}
}

func TestValidateTitleRejectsEmpty(t *testing.T) {
	if err := ValidateTitle("   "); err == nil {
		t.Error("ValidateTitle(blank) returned nil, want an error")
	}
}

func TestParseDueValid(t *testing.T) {
	got, err := ParseDue("2026-03-01")
	if err != nil {
		t.Fatalf("ParseDue returned unexpected error: %v", err)
	}
	if got.Day() != 1 || got.Month() != 3 || got.Year() != 2026 {
		t.Errorf("ParseDue(2026-03-01) = %v, want 1 March 2026", got)
	}
}

func TestParseDueRejectsGarbage(t *testing.T) {
	if _, err := ParseDue("next Friday"); err == nil {
		t.Error("ParseDue(garbage) returned nil error, want an error")
	}
}
```

Line by line: the file is named `task_test.go`, so the `go` tool includes it only in test builds. Each `TestXxx` function is discovered by name. In `TestValidateTitleRejectsEmpty`, the check `err == nil` after calling with a blank title records a failure with `t.Error` — nothing follows in that test, so `Error` and `Fatal` would behave identically, and the simpler one is used. In `TestParseDueValid`, the error check uses `t.Fatalf` because the next line dereferences the parsed date; continuing would risk a misleading second failure. The messages follow the course convention used everywhere from now on: function name, input, what happened, what was wanted.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestValidateTitleAcceptsNormalTitle
--- PASS: TestValidateTitleAcceptsNormalTitle (0.00s)
=== RUN   TestValidateTitleRejectsEmpty
--- PASS: TestValidateTitleRejectsEmpty (0.00s)
=== RUN   TestParseDueValid
--- PASS: TestParseDueValid (0.00s)
=== RUN   TestParseDueRejectsGarbage
--- PASS: TestParseDueRejectsGarbage (0.00s)
PASS
ok  	codecheck/ex01	0.016s
[exit 0]
```

#### Example 1.2 — A failing test, read properly

This test is wrong on purpose: it expects 29 February 2026 to be a valid date. 2026 is not a leap year, so the parser is right and the test is wrong. Session 1 starts here because the reflex it builds — check the test before you check the code — is the one you will use most.

File: `task_test.go`

```go
package task

import "testing"

// The expectation below is wrong on purpose: 2026 is not a leap year,
// so 2026-02-29 does not exist and ParseDue must reject it.
func TestParseDueLeapDay(t *testing.T) {
    if _, err := ParseDue("2026-02-29"); err != nil {
        t.Errorf("ParseDue(2026-02-29) returned error %v, want a valid date", err)
    }
}
```

Read the failure output like a professional: the file and line (`task_test.go:9`) name the assertion that failed; the message shows the actual error, which quotes the standard library's own words, `day out of range`. The code under test even wrapped the parse error with context (`parse due date ...`), which is the GO103 error style arriving in your test output. Nothing in this output says the parser is broken; the test's calendar claim is. Fixing the test — not the code — is the correct change, and Session 2 turns this case into a boundary row of a table.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestParseDueLeapDay
    task_test.go:9: ParseDue(2026-02-29) returned error parse due date "2026-02-29": parsing time "2026-02-29": day out of range, want a valid date
--- FAIL: TestParseDueLeapDay (0.00s)
FAIL
FAIL	codecheck/ex01fail	0.064s
FAIL
[exit 1]
```

### Reading the evidence

Worked Example 1.2's failure block is the single most-read artefact of your testing life, and it repays slow reading. Take it line by line. `=== RUN TestParseDueLeapDay` — the runner announces the test; if this line is absent for a test you wrote, the test was never discovered (Chapter 1's naming rule), no matter what the final verdict says. The indented line `task_test.go:9: ParseDue(2026-02-29) returned error ...` is your own `Errorf` speaking: file, line, and the message **you** composed — which is why message composition is a skill: it contains the input, the actual outcome, and (in the passing example) the wanted outcome, because at 2 a.m. this line is all you get. `--- FAIL: TestParseDueLeapDay (0.00s)` closes the test's account: verdict, name, duration. A duration that suddenly grows is itself a finding (Chapter 18's world leaking into Chapter 1's). Then the package verdicts repeat `FAIL` at three levels — test binary, package, run — before `[exit 1]` records what CI actually sees. Read failures bottom-up for the verdict and top-down for the cause: the first indented line under the first `RUN` is almost always the root; everything below it is consequence. The habit to build now: for every failure you meet in this course, say out loud which line is the **assertion**, which is the **verdict**, and which is the **exit** — three different audiences (you, the runner, the pipeline) reading one block.

### Guided lab

1. In your task-manager repository, locate the title-validation and due-date parsing functions from Block 1. If they live inside a larger file, note their exact signatures before touching anything.
2. Create `validate_test.go` and `dates_test.go` beside the code. Write at least eight tests in the style of Example 1.1: valid title, blank title, whitespace-only title, over-long title, valid date, leap day in a leap year, garbage input, empty input.
3. Run `go test -v ./...` and count the tests that executed. The count must match the number of `TestXxx` functions you wrote; if it does not, find the naming problem before continuing.
4. Deliberately change one expectation to a wrong value. Run the suite, read the failure output aloud in terms of input, got, and want, then decide — with evidence — whether the test or the code is wrong. Restore the correct expectation.
5. Run the suite twice. The second run should report `(cached)`. Run it a third time with `-count=1` and note the difference in wall-clock time and output.
6. For each test, add a one-line comment only where you chose `Fatal` over `Error`, stating why continuing would have been noise.
7. Add the deliberately-failing leap-day test from Example 1.2 to your suite, run it, and read the failure aloud once — then fix the expectation and keep both runs in your notes as the anatomy reference for the course.
8. Run `go test -list '.*'` on your packages and file the output: it is your discovery inventory, the baseline for every count reconciliation from here on.


> ***Guided lab.***
>
> Checkpoint: `go test -v -count=1 ./...` is green, the executed-test count matches the written count, and you can explain, for one chosen test, why it uses `Error` and another uses `Fatal`.


### Practice exercises

- **(core)** Write a test for a function in your project that returns `(string, error)`. Cover the success path and two distinct error paths. Use `Fatal` exactly once, where it is justified, and add a comment saying why.
- **(core)** Run `go test -run` with a pattern that matches exactly one of your tests, then with a pattern that matches none. Record the exact output of the no-match run and explain why a green result there is dangerous.
- **(stretch)** Use `go test -c` to build the test binary for one package, run the binary directly with `-test.v`, and write two sentences on what this proves about how `go test` works.
- **(stretch)** Capture `go test -json ./...` output for a failing run and identify the JSON events corresponding to the run, fail and output actions. State one thing a CI system can learn from the JSON stream that it cannot learn from the exit code alone.

### Common errors and pitfalls

The classic first-day failure is a test that never runs: a lowercase letter after `Test`, a missing `*testing.T` parameter, or a file named `task_test` without the `.go` suffix. The suite is green and the count is short. Always reconcile the count.

Second: `t.Fatal` called from a helper goroutine you spawned does not stop the test — `FailNow` must be called from the test's own goroutine. This course does not spawn goroutines in tests until Session 18, where the rule is revisited with evidence.

Third: trusting a cached result as verification. If the output says `(cached)`, the code did not just run. Evidence runs in this course always use `-count=1`.

A real compiler message you will meet when the signature is wrong:

```text
wrong signature for TestParseDue, must be: func TestParseDue(t *testing.T)
```

The fix is the signature, never a build tag or a rename of the file.

### Session summary

Tests in Go are ordinary functions discovered by name, compiled with the package into one binary, and reported through `testing.T`. `Error` continues, `Fatal` stops, `Log` speaks only on failure or under `-v`. The result cache is a development convenience; `-count=1` is how you turn a run into evidence.


> ***Key points.***
>
> - A test is `func TestXxx(t *testing.T)` in a file ending `_test.go`; if it is not discovered, it silently does not run.
> - Choose `Fatal` when continuing would only produce noise; choose `Error` when later checks still carry information.
> - `(cached)` means nothing ran. Evidence runs use `-count=1`.
> - When a test fails, the test itself is a suspect — check it first.


### Recommended videos

- **Intro to Unit Testing in Golang** — Utkarsh Mani Tripathi (Go Singapore) (≈43 min). Watch the techniques survey from 17:06 — subtests, parallel tests, mocking, fuzzing — as a map of where this course is going. https://www.youtube.com/watch?v=SzFsEmt9lhA
- **How I Test Production Go Code (And Why Most Tutorials Are Wrong)** — BackendCraftHQ (see video page). Watch how a production suite is organised beyond toy examples, and note which of its habits this course adopts in Week 1 and which it deliberately postpones. https://www.youtube.com/watch?v=L2nFD6ve4Qc
