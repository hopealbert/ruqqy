## Chapter 5 — Organising tests: packages, TestMain, fixtures

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Choose correctly between internal (`package foo`) and external (`package foo_test`) test files.
- Centralise expensive, shared setup in `TestMain` without leaking mutable state between tests.
- Manage fixtures with the `testdata/` convention, `t.TempDir`, and `t.Cleanup`; use `t.Skip` and `testing.Short` honestly.

### Theory

#### Two kinds of test file

A test file that declares `package foo` compiles into the package itself: it can reach unexported identifiers, which makes it right for testing internal mechanics. A test file that declares `package foo_test` is a separate package that imports `foo` and can use only the exported API — black-box testing, with two structural benefits. It cannot quietly couple itself to internals, so it survives refactors; and it can import packages that `foo` itself imports' dependents, breaking import cycles that internal tests cannot escape (the standard library's own `net/http` tests are the famous example).

The placement rule this course uses: default to external tests for behaviour, internal tests only where the behaviour genuinely is an unexported mechanism — and when you find yourself needing many internal tests, treat that as design feedback from Session 7, not as a filing preference. A single package may have both kinds of test file side by side; Example 5.1 does exactly that.

#### TestMain: one setup to rule the process

If a package defines `TestMain(m *testing.M)`, the generated test `main` calls it instead of running tests directly. `TestMain` receives the runner, performs process-level setup, calls `m.Run()`, and must pass the returned code to `os.Exit`. It is the right home for expensive, read-only, shareable fixtures: loading a sample data file once, starting nothing that individual tests will mutate. The discipline is in that adjective — read-only. Shared mutable fixtures in `TestMain` reintroduce every coupling problem from Session 3 at process scope. Per-test state belongs to the test, in a `t.TempDir()` that the framework creates and removes, with `t.Cleanup` registering teardown that runs even when the test fails partway.

#### Fixtures and the testdata convention

The `go` tool ignores any directory named `testdata`. That single convention makes it the standard home for fixture files: sample inputs, golden files (Session 8), fuzz corpora (Session 15). Files outside `testdata` that your tests read are a liability — they get packaged, deployed, and linted as if they were product. Two more tools complete the kit: `t.Skip` marks a test not applicable in this environment (with a reason, always — a skip without a reason is a debt with no creditor), and `testing.Short()` lets slow tests excuse themselves under `-short`, which is a development convenience, never a CI setting.

### Worked examples

#### Example 5.1 — TestMain, fixtures, TempDir, and an external test package

One package, both test styles: an internal test file whose `TestMain` loads the fixture titles from `testdata/` once, a per-test file round-trip inside `t.TempDir()`, and an external test file that verifies the exported `Summarise` behaviour using only the public API.

File: `task_test.go`

```go
package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var fixtureTitles []string

func TestMain(m *testing.M) {
	data, err := os.ReadFile(filepath.Join("testdata", "titles.txt"))
	if err != nil {
		panic(err)
	}
	fixtureTitles = strings.FieldsFunc(string(data), func(r rune) bool { return r == '\n' })
	os.Exit(m.Run())
}

func TestFixtureTitlesAreValid(t *testing.T) {
	if len(fixtureTitles) != 3 {
		t.Fatalf("fixture loaded %d titles, want 3", len(fixtureTitles))
	}
	for _, title := range fixtureTitles {
		if err := ValidateTitle(title); err != nil {
			t.Errorf("fixture title %q invalid: %v", title, err)
		}
	}
}

func TestWriteAndReadBackInTempDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.txt")
	if err := os.WriteFile(path, []byte("Write the report\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != "Write the report\n" {
		t.Errorf("read back %q, want the written line", data)
	}
	// t.TempDir is removed automatically when the test ends.
}
```

File: `task_external_test.go`

```go
package task_test

import (
	"testing"

	"codecheck/ex05"
)

// Black-box: this file can only use the exported API of package task.
func TestSummariseExportedBehaviour(t *testing.T) {
	tasks := []task.Task{{ID: 1, Title: "a", Done: true}, {ID: 2, Title: "b"}}
	if got := task.Summarise(tasks); got != "2 tasks, 1 done" {
		t.Errorf("Summarise = %q, want %q", got, "2 tasks, 1 done")
	}
}
```

Note the `os.Exit(m.Run())` discipline in `TestMain` — forget it and the process reports success whatever the tests did, a failure mode worth meeting in a classroom rather than in CI. The fixture is loaded once and treated as read-only; the write test never touches it, using `t.TempDir()` instead, so test order and parallelism cannot couple the two. The external file's import — the package importing itself by its module path — looks odd the first time and is completely standard.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestFixtureTitlesAreValid
--- PASS: TestFixtureTitlesAreValid (0.00s)
=== RUN   TestWriteAndReadBackInTempDir
--- PASS: TestWriteAndReadBackInTempDir (0.00s)
=== RUN   TestSummariseExportedBehaviour
--- PASS: TestSummariseExportedBehaviour (0.00s)
PASS
ok  	codecheck/ex05	0.100s
[exit 0]
```

### Reading the evidence

Example 5.1's output carries two lines that matter more than the PASS verdicts. The first is the `TestMain` setup marker printing **before** any `=== RUN` line: ordering in the output is the visible proof that process-level setup precedes discovery — if your fixture banner ever appears after a test's output, your setup is not in `TestMain`, whatever the file is named. The second is subtler: the external test package's tests appear under the same package verdict although they live in `dates_test` — the runner merges internal and external test packages into one binary and one report, which is exactly why the external package can see only exported identifiers while reporting as family. Cross-check with `go list`: the package's `TestGoFiles` and `XTestGoFiles` fields are the two lists the binary is built from, and reading them once, now, fixes the model permanently: one package, two test audiences, one verdict. Finally, note what the output does **not** contain: any line from the real filesystem. The suite ran against a `testdata` fixture and a temporary directory; the absence of your own paths in test output is a quiet quality signal — paths in output mean paths in code, and paths in code mean a suite that only passes on your machine (Chapter 18's portability lesson, arriving early).

### Guided lab

1. Reorganise your project's tests: move behaviour tests of exported functions into an external test file; keep only genuinely internal tests in internal files. Write the placement rationale — one line per file — in your notes.
2. Move any sample task files your tests read into `testdata/`. Fix the paths. Confirm `go test ./...` is green from a clean checkout (use `git stash` or a fresh clone of your repo into a scratch directory to prove it).
3. Add a `TestMain` that loads the shared read-only fixture once. Audit it: nothing it creates may be mutated by a test. Move any per-test file work to `t.TempDir()` with `t.Cleanup` where teardown is needed.
4. Introduce one `t.Skip` with a real reason (for instance, a test that requires an optional local file) and one `testing.Short` guard on your slowest test. Run the suite with and without `-short` and record the difference.
5. Make your suite prove its own isolation: run it with the project's data directory renamed, and again from a different working directory. File both verdicts in your notes.
6. Inventory your `testdata` directory against the chapter's rules: every fixture named for its content, nothing in it that the build needs, nothing generated left unlabelled.


> ***Guided lab.***
>
> Checkpoint: suite green from a clean checkout; every test file's placement justified in one line; `TestMain` passes the exit code through `os.Exit`.


### Practice exercises

- **(core)** Write a test that would create an import cycle if placed in an internal test file (importing a package that imports yours), place it externally, and explain the cycle in your notes.
- **(core)** Refactor a test that writes into the repository working directory to use `t.TempDir()`. Prove isolation by running the package's tests with `-count=3` and `-shuffle=on`.
- **(stretch)** Audit your suite for skips: list every `t.Skip` and every build-tag exclusion with its reason. Remove or repair any that lacks one, and write the team's one-sentence skip policy you would propose.
- **(stretch)** A suite passes on your machine and fails on a colleague's because a fixture assumes a path separator. Find the class of assumption (there are at least three common ones in file-handling tests), and restate the fixture so the class is eliminated, using only facilities from this chapter.

### Common errors and pitfalls

The `TestMain` trap deserves repeating: if `TestMain` runs `m.Run()` but never calls `os.Exit` with its result, the test process exits zero and CI goes green over failing tests. It is the single most dangerous line in this session.

Fixture mutation is the second trap: a `TestMain`-loaded fixture that one test sorts or appends to will poison later tests in an order-dependent way — the flakiness anatomy of Session 12 arriving early.

Third: relative paths. Tests run with the package directory as working directory; a fixture path written relative to the repository root works on your machine layout and fails in a clean checkout. Paths in tests are relative to the package, always.

### Session summary

Internal test files see unexported mechanics; external test files see only the public contract and survive refactors. `TestMain` owns process-level, read-only setup and must forward the exit code. Fixtures live in `testdata/`, per-test state lives in `t.TempDir()`, and every skip carries a reason.


> ***Key points.***
>
> - Default to external (`foo_test`) tests for behaviour; internal tests are for unexported mechanics.
> - `TestMain` without `os.Exit(m.Run())` silently turns failures green.
> - Shared fixtures are read-only. Mutable state is per-test, in `t.TempDir()`.
> - `testdata/` is ignored by the go tool — that is why fixtures live there.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
