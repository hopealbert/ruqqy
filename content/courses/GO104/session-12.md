## Chapter 12 — Error paths, panics, and flaky tests

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Assert on errors with `errors.Is` and `errors.As`, and test panic behaviour deliberately — including questioning it.
- Name the standard causes of flakiness and reproduce one from map iteration order.
- Use `-count` and `-shuffle=on` as flakiness detectors, and apply quarantine discipline correctly.

### Theory

#### Asserting on errors is asserting on contract

A test that checks `err != nil` has asserted the weakest claim available: something went wrong, somehow. Callers do not branch on `err != nil` in the abstract; they branch on which error it is — retry the transient one, report the validation one, treat the duplicate as a conflict. Error-path tests must therefore assert at the caller's level of discrimination: `errors.Is` against the sentinel for identity through wrapping, `errors.As` against the typed error when the caller needs its fields. This is GO103's error discipline arriving at its testing consequence, and it is scheduled now, in Week 2's end, precisely because GO103's Sessions 7–9 have landed in the parallel slot.

Testing panics is the mirror discipline. Some APIs panic by contract (`Must`-style helpers, template compilation). The test uses `defer`/`recover` and asserts the panic occurred — and the act of writing it should trigger the design question the chapter insists on: should this panic at all, in a backend, where a panic is a crashed request? Often the honest outcome of a panic test is a refactor to an error return, with the test rewritten to match.

#### The anatomy of a flaky test

A flaky test passes and fails on the same code. Its causes, in the order you will meet them in your career: dependence on real time (a deadline computed from the wall clock), map iteration order (Go randomises it deliberately, precisely so you cannot depend on it), shared mutable state between tests, test-order dependence, uncontrolled randomness, and the real filesystem. Every cause is a hidden input the test does not control. The cure is never retry-until-green; it is to find the hidden input and control it — seam the clock (Session 10), sort the keys, isolate the state, seed the randomness.

Detection uses tools you already own: `-count=20` repeats a test within one process, and `-shuffle=on` randomises test order, exposing coupling that a fixed order conceals. Example 12.1's second module fails almost every run for the purest of reasons — it asserts that a map's first-iterated key is stable. When a flake is found and cannot be fixed immediately, quarantine is a debt instrument, not a bin: the test is skipped with a reason, an owner, and a note in the project log, and the debt is visible in every subsequent run.

### Worked examples

#### Example 12.1 — Error assertions, a panic test, and a deterministic fix

Three disciplines in one module: sentinel and typed error assertions, a `recover`-based panic test for a `Must` helper, and the sorted-keys fix for map-order dependence — verified under `-count=5 -shuffle=on`.

File: `task_test.go`

```go
package task

import (
	"errors"
	"testing"
)

func TestErrorAssertions(t *testing.T) {
	if err := ValidateTitle(""); !errors.Is(err, ErrEmptyTitle) {
		t.Errorf("ValidateTitle empty: %v, want ErrEmptyTitle", err)
	}
	_, err := ParseDue("")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("ParseDue empty error type = %T, want *ValidationError", err)
	}
	if ve.Field != "due" {
		t.Errorf("ValidationError.Field = %q, want due", ve.Field)
	}
	_, err = ParseDue("not-a-date")
	if err == nil || errors.Is(err, ErrEmptyTitle) {
		t.Errorf("ParseDue garbage error = %v, want a wrapped parse error", err)
	}
}

func TestMustParseDuePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustParseDue(bad) did not panic")
		}
	}()
	MustParseDue("not-a-date")
}

func TestFirstSortedKeyDeterministic(t *testing.T) {
	m := map[string]int{"charlie": 3, "alpha": 1, "bravo": 2}
	for i := 0; i < 50; i++ {
		if got := FirstSortedKey(m); got != "alpha" {
			t.Fatalf("iteration %d: FirstSortedKey = %q, want alpha", i, got)
		}
	}
}
```

File: `extra.go`

```go
package task

import (
	"sort"
	"time"
)

// FirstSortedKey is the deterministic version of the map helper.
func FirstSortedKey(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return ""
	}
	return keys[0]
}

func MustParseDue(s string) time.Time {
	t, err := ParseDue(s)
	if err != nil {
		panic(err)
	}
	return t
}
```

`TestErrorAssertions` discriminates the way a caller does: `ErrEmptyTitle` by identity, `ValidationError` by type with its `Field` inspected, and a wrapped parse error asserted **not** to be the empty-title sentinel — negative assertions on errors are as contractual as positive ones. `TestMustParseDuePanics` shows the whole panic-assertion pattern in six lines. The deterministic helper sorts keys before choosing, converting an order-dependent notion ('first') into a defined one ('smallest').

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 -run 'TestErrorAssertions|TestMustParseDuePanics|TestFirstSortedKeyDeterministic' ./...
=== RUN   TestErrorAssertions
--- PASS: TestErrorAssertions (0.00s)
=== RUN   TestMustParseDuePanics
--- PASS: TestMustParseDuePanics (0.00s)
=== RUN   TestFirstSortedKeyDeterministic
--- PASS: TestFirstSortedKeyDeterministic (0.00s)
PASS
ok  	codecheck/ex12	0.086s
[exit 0]
$ go test -count=5 -shuffle=on -run 'TestErrorAssertions|TestMustParseDuePanics|TestFirstSortedKeyDeterministic' ./...
ok  	codecheck/ex12	0.039s
[exit 0]
```

#### Example 12.2 — The flaky test, failing on cue

The planted flake: a test that records a map's first-iterated key and asserts it never changes across fifty further iterations. It fails almost every run, with a message that names the mechanism.

File: `flaky_test.go`

```go
package task

import "testing"

// FLAKY ON PURPOSE: ranging a map visits keys in a random order, so the
// "first" key differs between iterations. This test fails almost every run.
func TestFirstKeyFlaky(t *testing.T) {
	m := map[string]int{"charlie": 3, "alpha": 1, "bravo": 2, "delta": 4}
	first := ""
	for k := range m {
		first = k
		break
	}
	for i := 0; i < 50; i++ {
		for k := range m {
			if k != first {
				t.Fatalf("first key changed: was %q, saw %q (map iteration order is random)", first, k)
			}
			break
		}
	}
}
```

Read the captured failure: `first key changed: was alpha, saw charlie`. There is no bug in any function here — the bug is the test's assumption, and the failure message was written to say so. Your lab plants this same shape in the provided exercise package and grades the post-mortem: symptom, reproduction evidence (how many runs, what failure rate), root cause, fix. A flake you cannot reproduce on demand is not yet diagnosed; repetition counts are evidence, and this test's near-100 percent failure rate under iteration is what a proven diagnosis looks like.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -count=1 -run TestFirstKeyFlaky ./...
--- FAIL: TestFirstKeyFlaky (0.00s)
    flaky_test.go:17: first key changed: was "alpha", saw "charlie" (map iteration order is random)
FAIL
FAIL	codecheck/ex12	0.078s
FAIL
[exit 1]
```

### Reading the evidence

Example 12.1's two runs — the same suite failing, then passing — frame the chapter's evidence standard. The failing run comes from the map-order test: its failure line ('first key changed') is maddening in a specific way the chapter teaches you to recognise — it accuses no line of production code, it depends on nothing you changed, and re-running it flips its verdict. Those three properties are the flake signature, and the professional response is observation, not prayer: the chapter's log records rate, pattern and environment before a single line is edited. The passing run that follows is earned differently from ordinary green: `-count=5 -shuffle=on` means the suite survived repetition and reordering — the two cheapest determinism probes there are — and its output's unremarkable column of PASS lines is what a **deterministic** suite looks like from outside. Note, finally, what neither run shows: the sorted-key fix itself. Evidence runs demonstrate; only the diff explains. A flake report that contains runs but no named root cause (here: map iteration order leaking into a contract) is a story without an ending, and Chapter 23's review discipline will send it back.

### Guided lab

1. Add error-path tests for your project's validation and duplicate-ID cases: sentinels via `errors.Is`, typed errors via `errors.As` with field assertions, and at least one negative assertion (this error is not that sentinel).
2. In the provided exercise package, hunt the planted flaky test. Prove the diagnosis by repetition: run it with `-count=20` and record the failure pattern before changing anything.
3. Fix the root cause in the code or the test — decide which side owns the defect, and say why. Then demonstrate the fix under `-count=20`.
4. Run your full project suite under `-count=5 -shuffle=on`. Any failure is a finding: diagnose it the same way, or quarantine it properly (skip, reason, owner, log entry) with the diagnosis scheduled.
5. Write the flake post-mortem paragraph in your project notes: symptom, reproduction evidence, root cause, fix.
6. Run your suite under `-count=5 -shuffle=on` and file the result; any failure is worked through the chapter's observation protocol before any code changes.
7. Write your team's flake policy (five lines maximum) from the chapter's elements and pin it in the project README where a new contributor will meet it.


> ***Guided lab.***
>
> Checkpoint: Week 2 closes here — the suite is green under `-count=5 -shuffle=on`, storage and clock are faked, and the post-mortem paragraph exists with reproduction numbers in it.


### Practice exercises

- **(core)** Write a test for a function returning a wrapped sentinel three layers deep (`%w` twice). Assert with `errors.Is`, then break one layer of wrapping (replace `%w` with `%v`) and show the test catching what a message comparison would have missed.
- **(core)** Take a test in your suite that depends on the current date (search for `time.Now` in tests and in code paths they exercise). Make it deterministic with the clock seam and prove it by running it with the system clock faked or the fixed date moved a year in each direction.
- **(stretch)** Design the quarantine register for a team: the fields an entry carries, where it lives, and the rule for when a quarantined test must be deleted rather than kept. Apply it to one real or constructed case.
- **(core)** Triage drill: you inherit a suite with three flaky tests and one afternoon. Produce the order in which you attack them and the evidence you collect for each **before** changing anything, using the chapter's named observations (rate, pattern, environment) as your checklist.

### Common errors and pitfalls

Comparing error messages as strings is the fragile cousin of `errors.Is`: it couples the test to wording, breaks under wrapping, and passes when the wrong error carries the right words. Assert identity and type; let messages be for humans.

Retrying a flaky test in CI until it passes is the one unforgivable response — it converts a defect signal into a delay and teaches the team to ignore red builds. Diagnose, fix, or quarantine with a paper trail.

And `recover` in a test can swallow a panic from the wrong place: scope the deferred recover tightly around the call you expect to panic, and assert something about the recovered value, not merely that something was recovered.

### Session summary

Error paths deserve assertions at the caller's discrimination level — `errors.Is` for identity, `errors.As` for typed detail. Panics are tested with `defer`/`recover` and questioned as design. Flakiness is a hidden uncontrolled input; `-count` and `-shuffle` expose it, root-cause fixes cure it, and quarantine — reasoned, owned, logged — is the only acceptable deferral.


> ***Key points.***
>
> - `err != nil` is the weakest assertion in the language. Assert which error.
> - Every flake is an input the test does not control. Find it; do not retry around it.
> - `-count` and `-shuffle=on` are detectors, and their failures are findings.
> - A skip without a reason and an owner is a deleted test with extra steps.


### Recommended videos

- **Learn Go #2: values, structs, methods, errors as values** — Zero to Hero series (≈10 min). The held-out checks segment shows error-path assertions carrying real grading weight — the standard your own error tests should meet. https://www.youtube.com/watch?v=e2EgWQjF1mQ
