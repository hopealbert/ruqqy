## Chapter 9 — Example tests: documentation that runs

**Session length:** about 2 hours (35 minutes theory, 85 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Write example tests whose output is verified by `go test` and displayed by `go doc` and pkg.go.dev.
- Use the `Example`, `ExampleF`, and `ExampleT_M` naming forms correctly.
- Choose between an example and a unit test for a given piece of behaviour, and defend the choice.

### Theory

#### Documentation that cannot silently rot

Every other kind of documentation drifts: the README shows a function that was renamed, the wiki shows output from two versions ago. An example test is a function in a `_test.go` file whose name begins with `Example`, whose body demonstrates one use of the API, and whose trailing comment — `// Output:` followed by the expected lines — is an assertion the test runner checks. Because the example is compiled and executed like any test, the moment the documented behaviour changes, the suite fails. The documentation and the verification are the same artefact; that identity is the entire idea.

The naming forms bind examples to the identifiers they document. `ExampleFormatDue` documents the function `FormatDue`. `ExampleTask_Summarise`, with the underscore, documents the method `Summarise` on `Task` — the suffix after the underscore, capitalised, is the method name. `Example` with no suffix documents the package as a whole. The binding is not decorative: `go doc` and pkg.go.dev place each example under the identifier it names, which is where a reader of that identifier will find it. An example named for nothing in particular documents nothing in particular and is filed nowhere useful.

#### The assertion in the comment

The `// Output:` comment must match the example's standard output exactly, line for line, including the final newline conventions the runner applies. `// Unordered output:` relaxes the comparison to a set of lines, for examples whose order is genuinely not contractual — map-derived output, for instance — and using it where order is contractual deletes an assertion you wanted. Output is compared after the example runs to completion; prints are captured, not interleaved. An example with no output comment is still compiled but not run: the right form for demonstrating usage that cannot be asserted (opening a network connection, say), and a form to reach for rarely, because unrun documentation can rot in the one way that matters — it compiles, but nobody knows whether it still behaves as shown.

#### Example or unit test?

Examples communicate; unit tests interrogate. An example shows one canonical, happy-path use, written for a human reader meeting the API for the first time. It is the wrong vehicle for boundary cases, error tables, or anything needing setup the reader should not have to parse. The working rule: if the primary audience is a future user of the function, write an example; if the primary audience is the function's maintainer hunting regressions, write a test. Mature packages carry both, and this session's lab converts one overgrown unit test into an example where the example plainly communicates better — the judgement, practised once, is the skill.

### Worked examples

#### Example 9.1 — Examples for the task package's public surface

Three examples in an external test file: one for a function, one for the `Summarise` behaviour, and one that documents an error return — proof that examples can teach failure paths, not just successes.

File: `example_test.go`

```go
package task_test

import (
	"fmt"
	"time"

	"codecheck/ex09"
)

func ExampleFormatDue() {
	due := time.Date(2026, 3, 1, 9, 30, 0, 0, time.UTC)
	fmt.Println(task.FormatDue(due))
	// Output: 2026-03-01
}

func ExampleSummarise() {
	tasks := []task.Task{
		{ID: 1, Title: "Write the report", Done: true},
		{ID: 2, Title: "Book flights"},
		{ID: 3, Title: "Water the plants"},
	}
	fmt.Println(task.Summarise(tasks))
	// Output: 3 tasks, 1 done
}

func ExampleValidateTitle() {
	fmt.Println(task.ValidateTitle(""))
	fmt.Println(task.ValidateTitle("Write the report"))
	// Output:
	// title must not be empty
	// <nil>
}
```

Note the package is `task_test`: examples are consumer documentation, so they are written from the consumer's side of the API, using only exported identifiers. The `go doc` output in the captured run shows where the examples attach. `ExampleValidateTitle` prints an error value and `<nil>` — the angle brackets are literal output of printing a nil error's absence, and they teach the reader exactly what the function returns in each case. Perturbing any function's output breaks the corresponding example, which the lab has you demonstrate.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   ExampleFormatDue
--- PASS: ExampleFormatDue (0.00s)
=== RUN   ExampleSummarise
--- PASS: ExampleSummarise (0.00s)
=== RUN   ExampleValidateTitle
--- PASS: ExampleValidateTitle (0.00s)
PASS
ok  	codecheck/ex09	0.196s
[exit 0]
$ go doc .
package task // import "codecheck/ex09"

var ErrDuplicateID = errors.New("duplicate task ID")
var ErrEmptyTitle = errors.New("title must not be empty")
var ErrTitleTooLong = errors.New("title exceeds 80 characters")
func FormatDue(t time.Time) string
func ParseDue(s string) (time.Time, error)
func Summarise(tasks []Task) string
func ValidateTitle(title string) error
type Task struct{ ... }
type ValidationError struct{ ... }
[exit 0]
```

### Reading the evidence

Example 9.1's second artefact — the `go doc` output — is read too rarely, and this chapter reads it as the example tests' audience sees it. The doc page renders the package the way a stranger meets it: synopsis, the exported identifiers in order, and under each function its example, **as executed code**, because the example lives in the test files and the doc tool lifts it from there. Two reading checks follow. First, the example's output comment is not visible as a comment at all — it has been **consumed** by verification, so what the reader sees is a demonstration the toolchain re-proves on every test run; documentation with a build step. Second, compare the doc's ordering with the source files': the doc is organised for lookup, not for narrative, which is why package comments and example choice carry the teaching load. If your own package's doc page, read cold, leaves a stranger unable to perform the package's main task, the fix is rarely more prose — it is a better first example, which is a testing decision as much as a writing one.

### Guided lab

1. Write examples for your project's public formatting and summary functions — at least three, covering one function, one method (underscore form), and one error-returning call.
2. Run `go doc` for one documented function and confirm the example appears under it. Paste that output into your notes.
3. Perturb one function's output slightly (a changed word in a summary). Run the suite and observe the example fail. Restore the function.
4. Find one unit test in your suite whose real purpose is communication — a single happy-path case wrapped in table machinery. Convert it to an example. Note what was gained and what coverage of edge cases, if any, had to move to a remaining test.
5. Run `go doc` on your public package and read it as a stranger: list every place the rendered documentation and the code's actual behaviour could diverge, and fix the worst by example or by edit.
6. Convert one README code snippet for your project into a runnable example, or certify in your notes that the snippet is illustrative-only and labelled as such.


> ***Guided lab.***
>
> Checkpoint: your examples render under `go doc`, each is bound to a real identifier by its name, and at least one fails when you perturb the documented output.


### Practice exercises

- **(core)** Write an example with `// Unordered output:` for a function whose output order is not contractual, and one paragraph in your notes on why unordered is honest here and would be dishonest for the list renderer.
- **(core)** Write a package-level example (`Example` with no suffix) that demonstrates the smallest useful workflow of your core package in under fifteen lines.
- **(stretch)** Find a function in your project whose documentation comment shows sample output. Replace the comment's sample with a verified example and delete the unverified sample; note what discrepancy, if any, the example exposed.
- **(stretch)** Find a piece of documentation in the task manager (README or comment) that makes a checkable claim about behaviour. Convert it into an example test that verifies the claim, and report whether the claim survived — if it did not, the deliverable is the corrected documentation plus the example that now guards it.

### Common errors and pitfalls

The naming traps are silent: `ExampleformatDue` (lowercase suffix) is not associated with `FormatDue`, and `ExampleFormatdue` associates with nothing. The example still runs — association failures do not fail tests; they fail discoverability, which you only notice in `go doc`. Check the doc output, as the lab insists.

Exact-match output is brittle against irrelevant change: an example that prints a whole struct inherits every future field addition as a documentation failure. Print the fields that constitute the lesson.

Finally, an example is not a place for `t` — there is no `*testing.T`. All assertion is the output comment; anything the output cannot express belongs in a test.

### Session summary

Example tests bind verified output to the identifiers they document, so documentation appears where readers look and fails when behaviour changes. Name them for their identifier, assert with the output comment, reserve unordered output for genuinely unordered behaviour, and let unit tests keep the edge cases.


> ***Key points.***
>
> - An example is documentation that `go test` executes and `go doc` files under its identifier.
> - `// Output:` is an exact assertion; `// Unordered output:` deletes the ordering claim — use it only when order is not contractual.
> - Examples communicate one canonical use; interrogation belongs to unit tests.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
