## Chapter 2 — Table-driven tests

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Convert repetitive single-case tests into one table-driven test with named cases.
- Select boundary and degenerate cases by reading the function under test, not its existing tests.
- State when a table is the wrong shape and a case deserves its own test function.

### Theory

#### The idiom and why Go converged on it

A table-driven test declares its cases as data — a slice of anonymous structs, one row per case — and runs one shared assertion path over every row. The idiom is so widespread in Go that reviewers read it fluently and its absence in a suite of near-identical tests reads as unfinished work. The reason is not fashion. A table separates the two things a test contains: the **cases**, which are specification, from the **checking machinery**, which is plumbing. When the machinery is written once, a new case costs one line, and the reviewer's eye goes to the rows — to the specification — which is where bugs in tests usually live.

The conventions are stable across the ecosystem. The slice is usually named `tests` or `cases`. Input fields come first, then `want` for the expected value and `wantErr` (or a specific expected error) for the failure expectation. The loop variable is conventionally `tt`. Assertions compare `got` against `tt.want`, and every failure message includes the case name or the input, so a failure is self-locating: you never need to add a temporary print to learn which row broke.

#### Choosing cases: boundaries, not examples

A table filled with three ordinary inputs proves almost nothing. The value of the form is that adding the rows that matter is cheap, so there is no excuse for omitting them. Read the function under test and hunt its decision points. For a length limit of 80 runes, the rows are 79, 80, and 81. For a date parser, the rows are the leap day in a leap year and in a common year, the thirteenth month, day zero, the empty string, and free text. For anything that trims space, the row is a string of spaces. This discipline — equivalence classes plus the values on both sides of every boundary — is developed formally in Session 7; the habit starts now.

Two warnings. First, a map-based table (`map[string]struct{...}`) ranges in random order; a failure that depends on order will come and go, and the case name cannot be attached as cleanly. Use a slice; order is documentation. Second, table-driving is a compression technique, and compression has a cost: when cases need genuinely different setup or different assertions, forcing them into one table produces a struct full of optional fields and a loop full of conditionals — a small, buggy program that tests nothing well. The tell is a row whose fields are mostly empty. Give that case its own test function and keep the table honest.

### Worked examples

#### Example 2.1 — The task package, table-driven

Session 1's single-case tests, converted. Two tables: one for title validation (asserting on the specific sentinel error with `errors.Is`), one for due-date parsing (asserting on success values and on failure as a boolean, because parse errors are wrapped values whose identity is the wrapped standard-library error). `errors.Is(err, target)` reports whether `err` or anything it wraps is the target sentinel (wrapping: GO103 Session 8; assertion discipline: Chapter 12 here).

File: `task_test.go`

```go
package task

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateTitle(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		wantErr error
	}{
		{"simple title", "Write the report", nil},
		{"title with padding", "  padded  ", nil},
		{"exactly eighty runes", strings.Repeat("a", 80), nil},
		{"empty string", "", ErrEmptyTitle},
		{"only spaces", "     ", ErrEmptyTitle},
		{"eighty-one runes", strings.Repeat("a", 81), ErrTitleTooLong},
	}
	for _, tt := range tests {
		err := ValidateTitle(tt.title)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("case %q: ValidateTitle() error = %v, want %v", tt.name, err, tt.wantErr)
		}
	}
}

func TestParseDue(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"ordinary date", "2026-03-01", "2026-03-01", false},
		{"leap day in leap year", "2028-02-29", "2028-02-29", false},
		{"leap day in common year", "2026-02-29", "", true},
		{"month thirteen", "2026-13-01", "", true},
		{"day zero", "2026-01-00", "", true},
		{"empty input", "", "", true},
		{"free text", "next Friday", "", true},
	}
	for _, tt := range tests {
		got, err := ParseDue(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("case %q: ParseDue(%q) succeeded, want error", tt.name, tt.input)
			}
			continue
		}
		if err != nil {
			t.Errorf("case %q: ParseDue(%q) error = %v, want nil", tt.name, tt.input, err)
			continue
		}
		if FormatDue(got) != tt.want {
			t.Errorf("case %q: ParseDue(%q) = %s, want %s", tt.name, tt.input, FormatDue(got), tt.want)
		}
	}
}
```

Each row is one line of specification. The validation table asserts with `errors.Is(err, tt.wantErr)`, so a row expecting success uses `nil` and a row expecting failure names the sentinel the caller would check — this is exactly the assertion style GO103's error discipline makes possible. The date table includes the leap-day pair (2028 accepts, 2026 rejects) that began as Session 1's deliberately wrong test; as table rows, both claims sit side by side and the calendar rule is unmistakable. Note the failure messages: each includes the case name and the input, so the output you saw in the run identifies the broken row without further work.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestValidateTitle
--- PASS: TestValidateTitle (0.00s)
=== RUN   TestParseDue
--- PASS: TestParseDue (0.00s)
PASS
ok  	codecheck/ex02	0.090s
[exit 0]
```

#### Example 2.2 — One run, two failures: why the loop uses Errorf

The same validation table with two expectations deliberately wrong: padding is claimed to be an error (it is not), and an 81-rune title is claimed acceptable (it is not). Nothing else changes.

File: `task_test.go`

```go
package task

import (
	"errors"
	"strings"
	"testing"
)

// Two expectations in this table are WRONG on purpose (Chapter 2,
// Example 2.2): "title with padding" claims padding is rejected, and
// "eighty-one runes" claims the over-long title is accepted. Because
// the loop asserts with Errorf, one run reports BOTH failures.
func TestValidateTitleWrongRows(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		wantErr error
	}{
		{"simple title", "Write the report", nil},
		{"title with padding", "  padded  ", ErrEmptyTitle},       // WRONG: padding is fine
		{"exactly eighty runes", strings.Repeat("a", 80), nil},
		{"empty string", "", ErrEmptyTitle},
		{"eighty-one runes", strings.Repeat("a", 81), nil},        // WRONG: 81 runes is too long
	}
	for _, tt := range tests {
		err := ValidateTitle(tt.title)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("case %q: ValidateTitle() error = %v, want %v", tt.name, err, tt.wantErr)
		}
	}
}
```

One run, both failures reported — the `Errorf` contract paying rent. Because the loop records and continues, the second wrong row is judged in the same run as the first; had the loop used `Fatalf`, the run would have stopped at padding and the 81-rune defect would have survived to a later, more expensive discovery. Now read the failure lines closely: both cite `task_test.go:28`, the single assertion line, and only the **case name inside the message** tells you which rows broke. That is this chapter's honest limitation, and it is Chapter 3's entire motivation: give each row its own test identity — a subtest — and the runner itself will name the failing case, select it with `-run`, and let it run in parallel. Tables organise the data; subtests organise the evidence.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -v -count=1 ./...
=== RUN   TestValidateTitleWrongRows
    task_test.go:28: case "title with padding": ValidateTitle() error = <nil>, want title must not be empty
    task_test.go:28: case "eighty-one runes": ValidateTitle() error = title exceeds 80 characters, want <nil>
--- FAIL: TestValidateTitleWrongRows (0.00s)
FAIL
FAIL	codecheck/ex02fail	0.040s
FAIL
[exit 1]
```

### Reading the evidence

Example 2.2's output is the table chapter's graduation exercise. Two failure lines, one test, one assertion line — everything Chapter 1 taught about failure blocks is present, plus the new information only a table provides: the failures are **independent**. Read them as the runner presents them: same file, same line (`task_test.go:28`), different case names, different directions of wrongness — one row expected an error that never came, the other expected success and got an error. Between them, the three passing rows are invisible in the failure output (they exist only as the absence of further lines), which is why the chapter insists case names describe **conditions**: in a failing run, the names are your table of contents for what is broken, and in a passing run they are the specification a reader audits. The last reading point is the verdict's granularity: `--- FAIL` attaches to the whole test function, not to rows. One broken row reddens five good ones in every summary a CI system renders — the precise, measurable cost that Chapter 3's subtests repay by giving each row a verdict of its own.

### Guided lab

1. Take your Session 1 test files and convert each group of single-case tests into a table. Name every case; the name should state the condition, not repeat the input (`leap day in common year`, not `2026-02-29`).
2. Re-read each function under test and list its decision points: limits, emptiness, trimming, ranges. Add one row on each side of every boundary you find. Keep a written list of the boundaries and the rows that cover them.
3. Run the suite. Every row must pass. If a new boundary row fails, determine whether the function or your expectation is wrong, using the function's contract — and write down which it was.
4. Find one case in your suite (or invent one for a project function) whose setup genuinely differs from the others. Keep it as its own test function and note why the table would have been the wrong shape.
5. Rewrite one existing example-based test in your project as a table; record (honestly, in your notes) how many lines the test lost and whether any assertion changed meaning in translation.
6. For one table, delete each row in turn and re-run: any row whose deletion keeps the suite green was asserting nothing — find out why before restoring it.


> ***Guided lab.***
>
> Checkpoint: your tables' failure messages name the case; deliberately breaking one row's expectation produces output that identifies that row with no other debugging.


### Practice exercises

- **(core)** For a numeric function in your project (or a clamp/limit helper you write for the purpose), build a table with rows at the limit, one below, one above, and the zero value. State, in one sentence per row, which boundary it guards.
- **(core)** Convert a map-based table (write one if none exists) to a slice-based table and explain, in the commit message or notes, the two concrete problems the map form caused or would cause.
- **(stretch)** Write a table where one row needs a different assertion from the rest. Refactor honestly — either a second table or a separate test — and write three sentences on the signal that told you the single table had become the wrong shape.
- **(core)** A colleague's table has fourteen rows, of which eleven are variations of one boundary and three boundaries have no row at all. Rewrite the table's **plan** (not the code): name the equivalence classes, assign the rows, and state which eleven-row cluster collapses to at most three rows and why the freed effort belongs to the missing boundaries.

### Common errors and pitfalls

The most common table bug is asserting inside the row literal's construction or comparing a value to itself — the loop compares `got` to `tt.want`, and a row where `want` was derived by calling the function under test proves nothing. Expected values are written by hand, from the contract.

Second: forgetting that `errors.Is(err, nil)` is true exactly when `err` is nil. The validation table relies on this; the same trick with a non-nil target and a wrapped chain is Session 12's material.

Third: unnamed cases. A failure message that says `case 4 failed` forces a counting exercise at the worst moment. The name field is not decoration.

A real failure from a badly formed table looks like this — note how little it tells you, and compare it with Example 2.1's messages:

```text
--- FAIL: TestParseDue (0.00s)
    task_test.go:41: ParseDue() = 2026-02-29, want error
```

### Session summary

Table-driven tests separate cases (specification) from checking machinery (plumbing). Rows are chosen at boundaries read from the function under test. One assertion path serves all rows, every failure names its case, and a case that needs different machinery gets its own test instead of bending the table.


> ***Key points.***
>
> - Cases are data; the checking loop is written once.
> - Choose rows at boundaries: both sides of every limit, empty, degenerate, leap cases.
> - Slice tables, never map tables — order and names are documentation.
> - Every failure message carries the case name and the input.


### Recommended videos

- **Intro to Unit Testing in Golang** — Utkarsh Mani Tripathi (Go Singapore) (≈43 min).  https://www.youtube.com/watch?v=SzFsEmt9lhA
- **Learn Go #2: values, structs, methods, errors as values** — Zero to Hero series (≈10 min). Watch the table test that covers every failure path of a small parser — the direct model for this session's date table. https://www.youtube.com/watch?v=e2EgWQjF1mQ
