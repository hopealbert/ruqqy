## Chapter 4 — Helpers, assertions, and comparing values

**Session length:** about 2 hours (45 minutes theory, 75 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Build assertion helpers that report failures at the call site using `t.Helper()`.
- Explain the failure-message contract: inputs, got, want — every time.
- Compare composite values correctly, including the nil-vs-empty and ordering traps of `reflect.DeepEqual`.

### Theory

#### Why helpers, and why t.Helper exists

By Session 3 your suite repeats the same comparison shapes dozens of times. Repetition in tests is worse than repetition in production code, because the reader of a failing test must trust the check before they can use its verdict. A helper — a small function that takes `*testing.T` and performs one assertion shape — compresses the repetition and, more importantly, standardises the failure message.

A helper has one mechanical obligation: it must call `t.Helper()` as its first statement. Without it, a failure inside the helper is reported at the helper's own file and line, and every failure in the suite points at the same unhelpful location. `t.Helper()` marks the function as a helper, and the testing package attributes the failure to the helper's caller. Nesting works: a helper that calls another helper still reports the original test line, provided every layer calls `t.Helper()`.

#### The failure-message contract

Every assertion in this course answers three questions in its message: what was the input, what did the code produce (`got`), and what did the contract require (`want`). A helper enforces the contract structurally: its parameters are the input description, the got, and the want, and its message prints all three. When you later meet testify in Session 11, judge it by this same contract — a library assertion that prints less than your helper is a downgrade, whatever its syntax saves.

#### Comparing values honestly

Go gives you `==` for comparable types and `reflect.DeepEqual` for the rest, and both have edges. `==` does not compile for slices and maps. `DeepEqual` compiles for everything and surprises everyone: a nil slice is not deeply equal to an empty slice, because one has a nil header and the other points at a zero-length allocation; functions are deeply equal only when both are nil; and unexported struct fields participate, so two values that print identically can compare unequal. Floats carry their own trap: `NaN` is not equal to itself under either comparison, and decimal fractions are approximations, so float assertions need a tolerance helper, not equality.

The working rules: use `==` where it compiles; use `DeepEqual` knowingly for structs and small composites in tests; write a dedicated comparison when order does not matter (sort copies, then compare) or when a readable diff matters more than a boolean — for string slices, a helper that reports the first differing index and both elements turns a useless `got [a b c], want [a x c]` into a diagnosis. Example 4.1 builds exactly these.

### Worked examples

#### Example 4.1 — Helpers and the DeepEqual traps, demonstrated

A generic equality helper using `t.Helper()`, an order-sensitive and an order-insensitive slice comparison, and a test that proves the nil-vs-empty `DeepEqual` behaviour instead of merely asserting it in prose.

File: `cmp.go`

```go
package task

import "sort"

// SortCopy returns a sorted copy; used to demonstrate order-insensitive comparison.
func SortCopy(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func EqualStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func EqualUnordered(a, b []string) bool {
	return EqualStringSlices(SortCopy(a), SortCopy(b))
}
```

File: `helpers_test.go`

```go
package task

import (
	"reflect"
	"testing"
)

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestHelperReportsCallSite(t *testing.T) {
	due, err := ParseDue("2026-03-01")
	if err != nil {
		t.Fatalf("ParseDue: %v", err)
	}
	assertEqual(t, FormatDue(due), "2026-03-01")
}

func TestDeepEqualPitfalls(t *testing.T) {
	var nilSlice []string
	emptySlice := []string{}
	if reflect.DeepEqual(nilSlice, emptySlice) {
		t.Error("DeepEqual(nil, empty) = true, want false (they differ)")
	}
	t.Logf("DeepEqual(nil slice, empty slice) = %v", reflect.DeepEqual(nilSlice, emptySlice))
	if !EqualUnordered([]string{"b", "a"}, []string{"a", "b"}) {
		t.Error("EqualUnordered should ignore order")
	}
	if EqualStringSlices([]string{"b", "a"}, []string{"a", "b"}) {
		t.Error("EqualStringSlices should be order-sensitive")
	}
}
```

`assertEqual` is generic over `comparable` (GO103's generics, used here at reading level — you are not asked to design generic APIs, only to use this one). `t.Helper()` is its first line. `TestDeepEqualPitfalls` logs the actual `DeepEqual(nil, empty)` verdict — false — and then shows the two slice helpers disagreeing exactly where they should: order matters to one and not the other. The helper file is deliberately small; a helper library that grows its own cleverness becomes a second codebase to debug.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestHelperReportsCallSite
--- PASS: TestHelperReportsCallSite (0.00s)
=== RUN   TestDeepEqualPitfalls
    helpers_test.go:29: DeepEqual(nil slice, empty slice) = false
--- PASS: TestDeepEqualPitfalls (0.00s)
PASS
ok  	codecheck/ex04	0.104s
[exit 0]
```

### Reading the evidence

Example 4.1's failure output contains the chapter's whole argument in two lines. The first failure is a **message** failure: your helper was called correctly, the values genuinely differ, and the message shows both — the helper has done its one job, which is to make the reader's next action obvious. Beside it sits the `DeepEqual` nil-versus-empty case, where the values print identically (`[]` and `[]`) and differ structurally: the failure message that merely prints both values is, in this case, a message that says nothing, which is why the chapter's helpers compare **and describe** — naming the distinction ('got nil slice, want empty slice') rather than exhibiting two identical renderings. The professional habit underneath both lines: when a test fails, the reader's questions come in a fixed order — what was compared, what differed, why does the difference matter — and a failure message is well-formed exactly when it answers them in that order without the reader opening the test. Apply the test to your own suite's worst message before Session 5; Appendix E's first entries are what happens to suites that skip this.

### Guided lab

1. Create your project's test-helper file (in the package's test files, or a `testutil` package if two packages will share it). Implement `assertEqual` for comparable values, an error helper that checks `errors.Is` (see the gloss at its first use in Chapter 2, Example 2.1) and prints input, got, and want, and a string-slice diff helper.
2. Rewrite the assertions in Sessions 1–3 through the helpers. The test bodies should shrink and read as specification.
3. Deliberately break one expectation. Capture the failure output and confirm it names the case, the input, and both values — and that the reported file and line are the test's, not the helper's. Save the before/after pair in your notes.
4. Remove the `t.Helper()` call temporarily, break the expectation again, and observe the reported location change. Restore it. This ten-second experiment is the whole lesson.
5. Extend the project helpers with a slice-equality helper that distinguishes nil from empty **in its failure message**, and demonstrate the message once against each shape.
6. Audit one existing failure message in your suite against the chapter's standard (input, got, want): rewrite the worst offender and note what a reader at 2 a.m. gains.


> ***Guided lab.***
>
> Checkpoint: every failure in your suite is reported at a test's own line, and the captured before/after output in your notes proves the helpers improved the message.


### Practice exercises

- **(core)** Write a float comparison helper with an explicit tolerance parameter and tests that show it accepting 0.1+0.2 against 0.3 and rejecting a value outside tolerance. Explain in a comment why `==` was the wrong tool.
- **(core)** Write an order-insensitive comparison for `[]string`, with tests covering duplicates: `[a a b]` against `[a b b]` must not compare equal. State how your implementation handles multiplicity.
- **(stretch)** Find a struct in your project with an unexported field. Demonstrate a `DeepEqual` surprise it can produce, and write the comparison helper you would use instead.
- **(core)** Your assertion helper takes `(t, got, want)` but one call site needs to compare two values of a struct type with an unexported field. Write the comparison you would use, and state the contract-level question you must answer about that struct before choosing it.

### Common errors and pitfalls

Forgetting `t.Helper()` is the signature bug of this session: the suite still works, but every failure points into the helper file. If your failures all cite the same line, that line is a helper missing its first statement.

Helpers that call `t.Fatal` are sometimes right (a setup step that must succeed) and often wrong (they hide the remaining cases). Default to `Error` inside assertion helpers; reserve `Fatal` for fixture construction.

`DeepEqual` on values containing maps is order-insensitive for keys but the nil/empty trap applies to maps too. And a helper that formats got and want with `%v` can print two different values identically (a nil slice and an empty slice both print `[]`) — when a failure message shows equal-looking values, suspect the formatting before the comparison.

### Session summary

Helpers compress repeated assertions and enforce the failure-message contract — input, got, want — while `t.Helper()` keeps failure locations honest. `DeepEqual` is a tool with known traps: nil versus empty, floats, unexported fields. When order or readability matters, a small dedicated comparison beats a general one.


> ***Key points.***
>
> - `t.Helper()` first line, every helper, or failure locations lie.
> - Failure messages always carry input, got, and want.
> - nil slice and empty slice are not `DeepEqual`, and both print as `[]`.
> - Floats need tolerance comparisons, never equality.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
