## Chapter 7 — Designing tests: behaviour, boundaries, testable code

**Session length:** about 2 hours (45 minutes theory, 75 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Specify tests from behaviour — inputs and observable outcomes — rather than from implementation steps.
- Apply equivalence partitioning and boundary analysis systematically to a real validator.
- Refactor a tangled function into a pure core plus a thin shell, keeping its behaviour tests green throughout.

### Theory

#### Behaviour tests versus implementation tests

A behaviour test states a contract: given these tasks, the open list contains these titles, sorted. An implementation test states a mechanism: the function calls the sorter, then the filter, then writes the header. The difference decides what your suite costs you over the next six months. Behaviour tests fail when the contract breaks — which is the only failure you are paying for — and survive every internal rearrangement, which matters immediately: GO103 is refactoring this same codebase in the parallel slot, every week of this block. A suite coupled to implementation turns your classmate-course's refactor into your red build, and teaches the worst available lesson, that tests are an obstacle to improving code.

The test pyramid, applied to this programme's shape rather than recited: many small, fast unit tests around pure logic; fewer tests around integrated pieces; very few end-to-end runs. For a CLI and, later, a service, the pyramid's practical content is that the cheapest place to pin a behaviour is the smallest scope that exhibits it.

#### Equivalence classes and boundaries, as a method

For each input, partition its domain into classes the code treats identically, then test one member per class plus every boundary between classes. The title validator's classes: empty after trimming, non-empty within the limit, beyond the limit. Its boundaries: zero runes, one rune, 80, 81. The date parser's classes: well-formed real dates, well-formed impossible dates, malformed strings, empty. Its boundaries: leap days, month and day rollovers, the ends of the accepted range. Writing the classes down before writing rows is what separates a designed table (Session 2's craft, systematised) from a pile of examples.

#### Testable design, with stdlib tools only

Code resists testing in recognisable ways: it reads the clock directly, writes to a global, mixes parsing with printing, reaches for the filesystem mid-computation. The refactor this session teaches is deliberately small — no architecture, that is GO203's semester — just the split into a pure core (data in, data out, no I/O, no clock, no globals) and a thin shell that gathers inputs and presents outputs. The core becomes trivially testable; the shell becomes so thin that its correctness is reviewable by eye. When a test is hard to write, the difficulty is information about the code's shape. Listen to it before reaching for a bigger testing tool.

### Worked examples

#### Example 7.1 — Pure core, thin shell, one contract

The open-tasks report after refactoring: `OpenTitles` is the pure core (filter and sort, nothing else), `RenderOpen` is the shell that formats the core's decision. The tests pin the behaviour of both, at the smallest scope that exhibits each behaviour.

File: `report.go`

```go
package task

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Task struct {
	ID    int
	Title string
	Due   time.Time
	Done  bool
}

// OpenTitles is the pure core: data in, data out, no I/O, no clock reads.
func OpenTitles(tasks []Task) []string {
	var titles []string
	for _, t := range tasks {
		if !t.Done {
			titles = append(titles, t.Title)
		}
	}
	sort.Strings(titles)
	return titles
}

// RenderOpen is the thin shell: it formats what the core decided.
func RenderOpen(tasks []Task) string {
	titles := OpenTitles(tasks)
	if len(titles) == 0 {
		return "Nothing open. Enjoy the quiet."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Open tasks (%d):\n", len(titles))
	for _, title := range titles {
		fmt.Fprintf(&b, "- %s\n", title)
	}
	return b.String()
}
```

File: `report_test.go`

```go
package task

import (
	"reflect"
	"testing"
)

func TestOpenTitlesFiltersAndSorts(t *testing.T) {
	tasks := []Task{
		{ID: 1, Title: "Write the report"},
		{ID: 2, Title: "Book flights", Done: true},
		{ID: 3, Title: "Approve budget"},
	}
	got := OpenTitles(tasks)
	want := []string{"Approve budget", "Write the report"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("OpenTitles = %v, want %v", got, want)
	}
}

func TestRenderOpenEmpty(t *testing.T) {
	if got := RenderOpen(nil); got != "Nothing open. Enjoy the quiet." {
		t.Errorf("RenderOpen(nil) = %q", got)
	}
}

func TestRenderOpenListsTitles(t *testing.T) {
	got := RenderOpen([]Task{{ID: 1, Title: "Write the report"}})
	want := "Open tasks (1):\n- Write the report\n"
	if got != want {
		t.Errorf("RenderOpen = %q, want %q", got, want)
	}
}
```

Notice what the tests never do: they never observe an intermediate step, never count calls, never reach inside. `TestOpenTitlesFiltersAndSorts` would pass against any correct reimplementation of the core — including the tangled original's logic, which is the point of pinning behaviour before refactoring. The empty-list message is tested at the shell, because that is where the behaviour lives. This split is the seam every later technique in the course exploits: fakes replace shells' dependencies, goldens pin shells' output, benchmarks measure cores.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestOpenTitlesFiltersAndSorts
--- PASS: TestOpenTitlesFiltersAndSorts (0.00s)
=== RUN   TestRenderOpenEmpty
--- PASS: TestRenderOpenEmpty (0.00s)
=== RUN   TestRenderOpenListsTitles
--- PASS: TestRenderOpenListsTitles (0.00s)
PASS
ok  	codecheck/ex07	0.060s
[exit 0]
```

### Reading the evidence

Example 7.1 prints the same suite twice — before the refactor and after — and the two outputs' **identity** is the result. Every test name matches, every verdict matches, and the durations wobble within noise: the refactor changed the code's shape while the suite certified the behaviour untouched. Read such a pair the way Chapter 14 will teach you to read benchstat: the verdict you may write is narrow ('no behaviour the suite covers has changed') and its boundary is the suite's coverage, which is why this chapter orders the work as it does — characterise first, refactor second, and treat the pre-refactor run as the baseline sample without which 'after' means nothing. The one asymmetry worth staring at: the after-output contains tests the before-output could not have had — the pure core's units, testable only once the shell stopped swallowing the logic. A refactor that merely preserves is housekeeping; this one also **admits** new evidence, and the new test names in the second run are where you see it.

### Guided lab

1. You are given (in the pack's exercise materials, and mirrored in your own project) a tangled function that parses, stores, and prints in one body. Before changing it, write behaviour tests that pin its current contract — including its quirks. Note explicitly which behaviours you are pinning as contract and which you believe are bugs; for bugs, write the test for the correct behaviour and mark it as the change you are making.
2. Refactor into a pure core plus a thin shell, in small steps, running the behaviour tests after each step.
3. On completion, compare: which tests survived unchanged, which had to move (from core scope to shell scope, or the reverse), and what that movement revealed about where behaviours actually lived. Write the one-paragraph note the outline requires.
4. Apply equivalence partitioning formally to one project validator: write the class list and boundary list first, then the table rows. Any row not traceable to a class or boundary needs a written reason.
5. Pick one test in your suite that would survive a behaviour change it should catch; rewrite it at the contract surface and record the mutation that now kills it.
6. Write the seam inventory for one production function: every external read listed, each marked 'seam now', 'seam at Session 10' or 'stays in the shell', with a reason.


> ***Guided lab.***
>
> Checkpoint: behaviour tests written before the refactor still pass after it (except any deliberately re-scoped, with the reason recorded), and your class/boundary lists exist as documents, not just as rows.


### Practice exercises

- **(core)** Take one implementation-coupled test from your suite (one that would break if a private helper were renamed or inlined) and rewrite it as a behaviour test. Record what observable outcome replaced the internal assertion.
- **(core)** For the due-date parser, write the full equivalence-class and boundary list, then audit your Session 2–3 tables against it. Add any missing rows and list what you found.
- **(stretch)** Identify a function in your project that reads the clock or the filesystem mid-computation. Sketch (in notes, not code) its pure-core/thin-shell split and the tests the split would make possible; name the session later in this course that provides the remaining technique.
- **(stretch)** Take one production function in the task manager and produce its before/after shape for the pure-core/thin-shell split on paper: list every external read it performs today, the value each becomes, and the single line of the shell that performs the real read. No code is written; the deliverable is the inventory.

### Common errors and pitfalls

Pinning quirks as contract is sometimes necessary and always dangerous: a behaviour test written against a bug defends the bug. The lab's discipline — labelling pinned behaviours as contract or bug before refactoring — exists because the worst version of this session's lab is a perfect refactor that preserves a defect forever, now with excellent tests.

The opposite failure is refactoring and testing in the same step, so that when a test fails you cannot tell whether the refactor or the new test is wrong. Small steps, suite green between them.

And a design warning: the pure-core split can be over-applied. A one-line shell around a one-line core is ceremony. The split earns its keep when the core holds decisions — filtering, classifying, validating — not when it holds a single addition.

### Session summary

Tests should state contracts, not mechanisms, so they fail for broken behaviour and survive refactors — including the refactor your parallel course performs weekly. Equivalence classes and boundaries generate cases by method rather than by imagination. When code resists testing, split it into a pure core and a thin shell before reaching for heavier tools.


> ***Key points.***
>
> - Behaviour tests fail when contracts break and survive internal change.
> - Write the equivalence classes and boundaries down before the rows.
> - Hard-to-test is design feedback: pure core, thin shell.
> - Label pinned quirks as contract or bug before you refactor.


### Recommended videos

- **Intro to Unit Testing in Golang** — Utkarsh Mani Tripathi (Go Singapore) (≈43 min). The talk's framing of what unit tests are not (from 04:37) is the clearest short statement of the behaviour-versus-implementation line. https://www.youtube.com/watch?v=SzFsEmt9lhA
- **How I Test Production Go Code (And Why Most Tutorials Are Wrong)** — BackendCraftHQ (see video page). Compare its production test organisation with your own suite's current shape; note one coupling you now intend to remove. https://www.youtube.com/watch?v=L2nFD6ve4Qc
