## Chapter 6 — Coverage: measuring it and knowing its limits

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Produce statement coverage with `-coverprofile` and read it with `go tool cover -func` and `-html`.
- Distinguish code that executed from behaviour that is verified, with examples of each.
- Write a coverage gap analysis that names unverified behaviours and justifies deliberate exclusions.

### Theory

#### What the counter actually counts

Go's coverage instrumentation rewrites the package's basic blocks at test-build time, inserting a counter increment in each block. `-coverprofile` writes those counters out; `go tool cover -func` aggregates them into per-function percentages, and `-html` paints each line green, red, or grey. That mechanism defines both the tool's value and its limit with precision: coverage measures **execution** — which blocks ran at least once during the suite — and says nothing whatsoever about **assertion**. A test that calls a function and checks nothing raises its coverage exactly as much as a test that pins its contract.

This is not a counsel of despair; it is a job description. Coverage has one legitimate primary use, and it is genuinely valuable: finding code that no test executes at all. Untested code in a backend is either dead code waiting to be deleted or live behaviour nobody has specified — both findings are worth a report. The moment coverage is used as a target, it inverts: teams write assertion-free tests to move the number, and the number rises while verification does not. This course's project therefore reports coverage and discusses it, and sets no percentage target — a deliberate position you should be able to defend in a review.

#### Reading a report like an engineer

The useful workflow is not the headline percentage. It is: generate the HTML view, find the red blocks, and for each one ask which **behaviour** it implements. Error branches and early returns are where red concentrates, because happy-path tests execute the main flow and skip the exits. Some red blocks are trivial (a defensive branch that cannot be reached through the public API — a candidate for a justified exclusion, or for an internal test). Some are the most important lines in the package: the overdue boundary, the duplicate-ID rejection. Example 6.1 shows a function at 88.9 percent whose missing block is an entire classification — `later` — that no test ever produced. The percentage looks healthy; the behaviour gap is total. That contrast is the session in one artefact.

### Worked examples

#### Example 6.1 — 88.9 percent covered, one behaviour missing

A priority classifier with five branches and a test suite covering four. The coverage run reports 88.9 percent of statements — and the gap analysis, not the number, is the deliverable.

File: `classify.go`

```go
package task

import "time"

// Priority classifies a task for the list view.
func Priority(t Task, now time.Time) string {
	if t.Done {
		return "done"
	}
	if t.Due.IsZero() {
		return "no-date"
	}
	if t.Due.Before(now) {
		return "overdue"
	}
	if t.Due.Sub(now) <= 24*time.Hour {
		return "due-soon"
	}
	return "later"
}

type Task struct {
	ID    int
	Title string
	Due   time.Time
	Done  bool
}
```

File: `classify_test.go`

```go
package task

import (
	"testing"
	"time"
)

func TestPriority(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		task Task
		want string
	}{
		{"done beats overdue", Task{Done: true, Due: now.Add(-time.Hour)}, "done"},
		{"no date", Task{}, "no-date"},
		{"overdue", Task{Due: now.Add(-time.Minute)}, "overdue"},
		{"due soon", Task{Due: now.Add(2 * time.Hour)}, "due-soon"},
		// deliberately missing: the "later" branch - the coverage report shows it.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Priority(tt.task, now); got != tt.want {
				t.Errorf("Priority = %q, want %q", got, tt.want)
			}
		})
	}
}
```

The test file confesses in a comment: the `later` branch is deliberately untested. `-func` reports the function-level figure only; the HTML view (generated in the lab) shows exactly which block never ran. Two lessons: the percentage is an average that hides distribution — one dead branch in five reads as a healthy score — and a behaviour-level gap analysis (`later` tasks are never classified in any test) says what the number cannot. Your project work copies this pattern: find three unverified behaviours, test two, justify one exclusion in writing.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -count=1 -coverprofile=cover.out ./...
ok  	codecheck/ex06	0.055s	coverage: 88.9% of statements
[exit 0]
$ go tool cover -func=cover.out
codecheck/ex06/classify.go:6:	Priority	88.9%
total:				(statements)	88.9%
[exit 0]
```

### Reading the evidence

Example 6.1's `-func` table is the coverage artefact you will actually use, and its reading has a method. Each row is one function: file, line, name, and the percentage of its **statements** executed. Read the table by sorting mentally for the two shapes that matter. The first shape is the honest zero or low row — `Priority`'s row in this pack sits at the chapter's headline number with one branch dark; the row does not tell you **which** branch, which is why the table is an index into the HTML view, not a verdict. The second shape is the 100% row on a function whose behaviour you know is under-asserted — it will exist in your project, and it is the standing refutation of coverage-as-target: execution complete, verification absent. The method the chapter teaches, applied to this table: pick the lowest three rows; for each, open the HTML view, name the **behaviour** the dark statements implement (not 'the else branch' — 'the rejected-title path'), and write that name into the gap analysis with its disposition: test now, test via a later seam, or consciously untested with a reason. A gap analysis in behaviour names can be reviewed by a human; a percentage cannot. That is the whole argument of the chapter, compressed into a reading habit.

### Guided lab

1. Generate coverage for your task manager's core package: `go test -coverprofile=cover.out ./...` then `go tool cover -html=cover.out` and `go tool cover -func=cover.out`. Save the `-func` output.
2. In the HTML view, find every red block in the core package. For each, write down the behaviour it implements, in words — not the line number.
3. Choose the three most significant unverified behaviours. Write real tests for two of them; watch the blocks turn green and, more importantly, watch the tests fail when you deliberately break those behaviours.
4. For the third, write a justification: why it is excluded (unreachable through the API, scheduled for a later course's technique, or accepted risk), specific enough that a reviewer could disagree with it.
5. Commit the coverage profile (or note its CI artefact path) and the gap analysis to your project notes.
6. Produce your project's coverage profile and `-func` table; file them — Session 6's gap analysis starts from these exact artefacts, not from a re-run.
7. Choose the three lowest-coverage functions and, for each, write the behaviour sentence (not the branch sentence) that the uncovered code implements. Bring the sentences to the gap analysis.


> ***Guided lab.***
>
> Checkpoint: your gap analysis names behaviours, your two new tests demonstrably fail when their behaviour is broken, and your exclusion would survive a sceptical reviewer's questions.


### Practice exercises

- **(core)** Write a test that raises a function's coverage without asserting anything about its result. Measure the coverage change, then delete the test and write two sentences on what this proves about coverage as a target.
- **(core)** Find an error branch in your project that no test executes. Write the test that reaches it, using a fake or a fixture as needed, and record which technique unlocked it.
- **(stretch)** Compare `-covermode` settings (`set`, `count`, `atomic`) on your package: run each, and state in your notes which mode the race-detector CI run in Session 24 should use, and why.
- **(core)** Management asks for '90% coverage by Friday'. Write the three-sentence reply that (a) reports the current figure and its source, (b) names the two highest-risk untested behaviours from your gap analysis, and (c) proposes the measurable commitment you **will** sign. No metric may be promised.

### Common errors and pitfalls

Chasing 100 percent produces the assertion-free test — the suite's most corrosive artefact, because it looks like diligence. If a test's only purpose is a number, delete it and write the gap down instead; an honest gap list is worth more than a dishonest percentage.

Coverage of generated code and of trivial getters inflates the denominator discussion in both directions; exclude generated files from your reading of the report, and say so in the analysis.

Finally, the profile is per test run and per package set: running `./...` with one profile merges packages into a single file, which is convenient and can mask a weak package behind strong neighbours. Read `-func` output per package when the numbers matter.

### Session summary

Coverage counts executed blocks, not verified behaviour. Its honest use is as a gap finder: read the red blocks, name the behaviours they implement, test the ones that matter, and justify the rest in writing. A suite can be 88.9 percent covered and missing an entire classification — which is why this course sets no percentage target.


> ***Key points.***
>
> - Coverage = execution, never verification.
> - Use it to find untested behaviour, not to grade a suite.
> - Error branches hide first; read the HTML view, not the headline.
> - Every exclusion gets a written, arguable justification.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
