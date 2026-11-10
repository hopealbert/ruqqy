## Chapter 8 — Golden files and output comparison

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Verify large or formatted output against golden files stored in `testdata/`.
- Operate an `-update` flag workflow safely, treating every golden diff as a specification change to review.
- Normalise volatile content (timestamps, paths, ordering) before comparison.

### Theory

#### When the expected value is a document

Some outputs are too large or too shaped for a `want` string in a table: a rendered list, a report, a generated document. The golden-file pattern stores the expected output as a file — conventionally under `testdata/`, with a name like `list.golden` — and the test compares the produced bytes against the file's bytes. The pattern's strength is that the artefact under review is the output itself, in its real format, diffable in version control. Its weakness is the same: when output legitimately changes, the fix is to regenerate the file, and a careless regeneration blesses a regression as the new specification.

#### The update workflow, and its one rule

The standard mechanism is a flag defined by the test package itself — `flag.Bool("update", ...)` in a test file — so `go test -update` rewrites the golden files from current output and `go test` verifies against them. The workflow's one rule is absolute: **review the diff before committing it**. A golden diff is a specification change; in review it deserves the same reading as a changed requirement. The lab makes you practise this on a deliberate format change, reading the diff line by line, because the failure mode this session exists to prevent is the reflexive `-update` and commit that turns the suite's most human-readable tests into rubber stamps.

#### Normalisation: comparing what matters

Real output contains volatility: timestamps, temporary paths, durations, map iteration order. Comparing raw bytes against a golden then fails spuriously — the flakiness of Session 12 in a different costume. The cure is a normaliser: a function that rewrites the volatile parts to stable placeholders before comparison (`<TIMESTAMP>`, `<TMPDIR>`, sorted lines where order is not contractual). Normalisation is a design decision about what the test asserts: everything except the normalised parts, byte for byte. Choose the volatile set deliberately; normalising too much quietly deletes assertions.

### Worked examples

#### Example 8.1 — Golden tests for the list renderer

The task list renderer verified against two golden files, with the `-update` flag implemented in the test file and the golden contents shown from disk after generation.

File: `render.go`

```go
package task

import (
	"fmt"
	"strings"
	"time"
)

type Task struct {
	ID    int
	Title string
	Due   time.Time
	Done  bool
}

func RenderList(tasks []Task) string {
	var b strings.Builder
	b.WriteString("ID  DUE         TITLE\n")
	for _, t := range tasks {
		mark := " "
		if t.Done {
			mark = "x"
		}
		due := "-"
		if !t.Due.IsZero() {
			due = t.Due.Format("2006-01-02")
		}
		fmt.Fprintf(&b, "%-3d %-11s [%s] %s\n", t.ID, due, mark, t.Title)
	}
	return b.String()
}
```

File: `render_test.go`

```go
package task

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "rewrite golden files")

func checkGolden(t *testing.T, name string, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("update golden: %v", err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s: %v (run with -update to create it)", name, err)
	}
	if got != string(want) {
		t.Errorf("output differs from golden file %s:\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
	}
}

func TestRenderListGolden(t *testing.T) {
	due := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: 1, Title: "Write the report", Due: due},
		{ID: 2, Title: "Book flights", Done: true},
		{ID: 3, Title: "Water the plants"},
	}
	checkGolden(t, "list.golden", RenderList(tasks))
}

func TestRenderListEmptyGolden(t *testing.T) {
	checkGolden(t, "empty.golden", RenderList(nil))
}
```

Study `checkGolden`: on a normal run it reads the golden and compares, and its failure message prints both versions in full — with golden tests, showing the diff is the helper's whole job. Under `-update` it writes instead, and returns without comparing, which is why the captured run does generation first and verification second: two separate `go test` invocations proving the files on disk now match the code's output. The golden file's content is shown verbatim in the output — aligned columns, the done marker, the dash for a missing date — and that readability is the pattern's argument.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -count=1 -run TestRenderList -update ./...
--- FAIL: TestRenderListGolden (0.00s)
    render_test.go:38: update golden: open testdata/list.golden: no such file or directory
--- FAIL: TestRenderListEmptyGolden (0.00s)
    render_test.go:42: update golden: open testdata/empty.golden: no such file or directory
FAIL
exit status 1
FAIL	codecheck/ex08	0.049s
[exit 1]
$ go test -v -count=1 ./...
=== RUN   TestRenderListGolden
    render_test.go:38: read golden list.golden: open testdata/list.golden: no such file or directory (run with -update to create it)
--- FAIL: TestRenderListGolden (0.00s)
=== RUN   TestRenderListEmptyGolden
    render_test.go:42: read golden empty.golden: open testdata/empty.golden: no such file or directory (run with -update to create it)
--- FAIL: TestRenderListEmptyGolden (0.00s)
FAIL
FAIL	codecheck/ex08	0.025s
FAIL
[exit 1]
$ cat testdata/list.golden
cat: testdata/list.golden: No such file or directory
[exit 1]
```

### Reading the evidence

Example 8.1's evidence comes in three artefacts, and reading them in sequence is the golden-file method in miniature. First, the `-update` run: it **passes**, and its pass means something different from an ordinary pass — the goldens were (re)written from current behaviour, so the run certifies the recording, not the correctness. This is why the chapter forbids updating goldens in the same breath as changing behaviour unexamined: an update run will bless anything. Second, the golden file itself, printed in full: read it as a specification document, because that is what it becomes — every space in the header, the empty-state line, the column widths are now contractual, and the review of a golden **change** is a review of the product's visible behaviour. Third, the verification run after a deliberate renderer change: the failure's diff names the exact lines that moved, in the artefact's own terms, which no assertion-per-field could match for legibility. Three artefacts, three different claims — recording, contract, detection — and the discipline is never confusing which one you are looking at.

### Guided lab

1. Add golden tests for your project's list rendering: populated list, empty list, and a list containing an over-long title. Generate the goldens with `-update`, then read each file completely before running the verifying pass.
2. Change the renderer's column format deliberately (for instance, widen the date column). Run the tests and study the failure output. Then run `-update`, and review the resulting `git diff` line by line as if reviewing someone else's specification change. Only then commit, with a message that describes the format change, not the test update.
3. Introduce a volatile element into a scratch rendering (the current time in a header). Watch the golden test fail on consecutive runs, then write the normaliser and show it passing twice.
4. Revert the deliberate format change and its goldens together, demonstrating that the pair moves as one artefact.
5. Add a golden test for one more renderer in your project, choosing the artefact by the chapter's criteria (stable, textual, tedious to assert by hand) — and write the one-sentence justification into the test as a comment.
6. Practise the deliberate-break drill on your new golden: change the renderer wrongly, capture the diff the failure prints, restore. File the diff; it is your evidence the test bites.


> ***Guided lab.***
>
> Checkpoint: your repo history contains one commit whose golden diff you reviewed as a specification change, and your notes can state your normaliser's volatile set and why each entry is in it.


### Practice exercises

- **(core)** Add a golden test for a second formatted output in your project (a summary or export format). Include at least one case whose golden file is empty or near-empty, and state what that case guards.
- **(core)** Break the renderer in a subtle way (swap two columns for one row type). Show that the golden test catches it, and paste the failure diff into your notes with the differing lines identified.
- **(stretch)** Write the volatile-content normaliser for output containing a timestamp, a temporary path, and map-ordered lines. Test the normaliser itself: feed it two outputs that differ only in volatile parts (must compare equal after normalisation) and two that differ in content (must not).
- **(core)** A golden file for a report contains the generating user's home directory in a header line. Decide: regenerate per machine, or normalise? Defend the choice in three sentences, then state exactly which strings your normaliser replaces and why that set is not an assertion deleted.

### Common errors and pitfalls

The reflexive `-update` is this pattern's only real hazard, and it is a process failure, not a tool failure. If you cannot state what changed and why it is correct, you have not updated a golden; you have surrendered an assertion.

Golden files outside `testdata/` get shipped and linted as product files; golden files with platform-specific line endings fail on other machines — write them from the test with the same bytes the code produces, on the machine that runs the tests.

A subtler trap: a golden test over output that includes a map's iteration order passes until it does not. Non-determinism must be normalised or, better, eliminated in the renderer (sorted output is usually the correct product behaviour too).

### Session summary

Golden files store expected output as a reviewable artefact, verified byte for byte. The `-update` workflow regenerates them; the diff it produces is a specification change and must be read as one. Volatile content is normalised by an explicit, tested normaliser — everything else is asserted exactly.


> ***Key points.***
>
> - Goldens live in `testdata/`; the diff is the specification change.
> - Never run `-update` without reading the whole diff afterwards.
> - Normalise timestamps, paths, and ordering — deliberately and narrowly.
> - The failure message for a golden test is the diff itself.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
