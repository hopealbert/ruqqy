## Chapter 23 — Code review habits

**Session length:** about 2 hours (45 minutes theory, 75 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Review a change against an explicit checklist, in the order: correctness, error handling, API clarity, tests, style.
- Write comments that are specific, reasoned, severity-signalled, and about the code.
- Self-review a full diff before requesting review, and review tests as first-class code.

### Theory

#### Review is a verification technique

Everything in this course so far verifies code mechanically or by execution. Review verifies by reading — the only technique that catches the defect classes the others structurally miss: a requirement misunderstood, an API that will mislead its next caller, a test that asserts nothing while appearing thorough, an error swallowed so politely that no tool flags it because returning it was never attempted. Review is therefore in this course, not in a soft-skills appendix, and it is taught with the same apparatus as every other technique: an explicit procedure, a checklist, and graded artefacts.

The reviewer's order of attack is fixed. **Correctness** first: does the change do what its description claims, at the boundaries, on the error paths? **Error handling** second: what is ignored, what is wrapped, what will the operator see at 3 a.m.? **API clarity** third: names, exported surface, the shape a caller must hold in their head. **Tests** fourth, as first-class code: does each test fail when the behaviour breaks, are golden diffs intentional specification changes (Session 8's discipline, now from the reviewer's chair), are doubles chosen per Session 10–11's taxonomy rather than by habit? **Style** last, and almost never by comment: style belongs to `gofmt` and the linter configuration (Sessions 19–20), and a human spending a comment on what a tool owns is a process defect to fix in the tooling, not in the author.

#### Author discipline and comment craft

Review quality is mostly decided before the reviewer arrives. The author keeps diffs small enough to hold in one reading, self-reviews the complete diff as if it were a stranger's — the single highest-yield habit in this session, because the author reading their own diff with fresh eyes catches the embarrassing third of findings — and writes the description the reviewer needs: what changed, why, how it was verified (the evidence commands of this course belong in that description verbatim).

Comments, when they come, follow a craft: specific (name the line, the case, the consequence), reasoned (the why, not merely the what), severity-signalled (a blocker reads differently from a suggestion — many teams use prefixes; the mechanism matters less than the existence of one), and addressed to the code. A question is often the strongest form: 'what happens to this map if two goroutines reach here?' invites the author to discover the race rather than defend against an accusation — and in the seeded review of the lab, that question is the one that matters most.

### Worked examples

#### Example 23.1 — The seeded change under review

The pull-request-sized change reviewed in the lab, as code: a statistics helper whose defects are the session's curriculum — an ignored write error, a data race on a counter, an unused mutex standing as a decoy, and a test that asserts only that nothing panicked.

File: `pr.go`

```go
package task

import (
	"os"
	"sync"
)

// Code under review in Session 23. It contains, on purpose:
//  1. an unchecked error (the file write can fail silently),
//  2. a data race (Stats.Open is updated from two goroutines),
//  3. a weak test (it asserts only that no panic occurred).
type Stats struct {
	Open int
	mu   sync.Mutex // present but never used - a smell the reviewer should catch
}

func RecordOpen(s *Stats, path string) {
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Open++ // data race
		}()
	}
	wg.Wait()
	os.WriteFile(path, []byte("open"), 0o644) // error ignored
}
```

File: `pr_test.go`

```go
package task

import (
	"path/filepath"
	"testing"
)

func TestRecordOpenDoesNotPanic(t *testing.T) {
	s := &Stats{}
	RecordOpen(s, filepath.Join(t.TempDir(), "stats.txt"))
	// weak on purpose: no assertion about s.Open or the file contents
}
```

The captured run is the race detector examining the 'reviewed' code — the reviewer's ally, not replacement: two of the seeded defects (the race, the weak test's silence about it) are demonstrable mechanically, and a strong review document cites the demonstration. The ignored `os.WriteFile` error is the opposite kind: no tool in the default set indicts it in this shape (the error is not assigned at all, which `errcheck` in the project's configuration **would** catch — run Session 20's configuration over this file in the lab and add the result to your review). The unused mutex is the review-reading test: it signals an author who half-knew about the race, and the comment it deserves asks about intent rather than declaring incompetence.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ go test -race -count=1 .
==================
WARNING: DATA RACE
Read at 0x00c000018200 by goroutine 9:
  codecheck/ex23.RecordOpen.func1()
      deliverables/packs-work/GO104/codecheck/ex23/pr.go:23 +0x7d

Previous write at 0x00c000018200 by goroutine 10:
  codecheck/ex23.RecordOpen.func1()
      deliverables/packs-work/GO104/codecheck/ex23/pr.go:23 +0x8f

Goroutine 9 (running) created at:
  codecheck/ex23.RecordOpen()
      deliverables/packs-work/GO104/codecheck/ex23/pr.go:21 +0x65
  codecheck/ex23.TestRecordOpenDoesNotPanic()
      deliverables/packs-work/GO104/codecheck/ex23/pr_test.go:10 +0xd4
  testing.tRunner()
      src/testing/testing.go:2195 +0x21c
  testing.(*T).Run.gowrap1()
      src/testing/testing.go:2260 +0x38

Goroutine 10 (finished) created at:
  codecheck/ex23.RecordOpen()
      deliverables/packs-work/GO104/codecheck/ex23/pr.go:21 +0x65
  codecheck/ex23.TestRecordOpenDoesNotPanic()
      deliverables/packs-work/GO104/codecheck/ex23/pr_test.go:10 +0xd4
  testing.tRunner()
      src/testing/testing.go:2195 +0x21c
  testing.(*T).Run.gowrap1()
      src/testing/testing.go:2260 +0x38
==================
--- FAIL: TestRecordOpenDoesNotPanic (0.00s)
    testing.go:1867: race detected during execution of test
FAIL
FAIL	codecheck/ex23	0.021s
FAIL
[exit 1]
```

### Reading the evidence

Example 23.1's seeded pull request is reviewed here the way the chapter teaches: stages in order, findings stated as defects with consequences. **Correctness.** The shared counter is incremented from goroutines without synchronisation — not a style point: Chapter 17's detector report on this code is in the pack's evidence, and the fix is a mutex or an atomic, with the test that proves it. **Error handling.** The ignored `os.ReadFile` error converts a missing file into an empty result indistinguishable from success; per Chapter 19, this exact shape is what `errcheck` exists to catch, and its presence means the contributor's gate did not run — a process finding about the change, not only a code finding. **API and naming.** The helper's name promises a pure query while the function mutates package state; the name is the contract other programmers will trust, so the lie is a defect, not a nit. **Tests.** The added test asserts only that nothing panics — it passes on the buggy code (until scheduling turns against it) and would pass on several wrong fixes; the review asks for the assertion that discriminates: the exact final count, under `-race`. **Style.** What remains — formatting, a long line — is tooling's business and is mentioned only to note the formatter will take it. Five findings, four of them invisible to a reviewer who reads for style first: the stage order is the whole technique.

### Guided lab

1. Review the seeded change formally: produce a review document with at least six substantive comments, each tied to a named checklist item (correctness, error handling, API clarity, tests), each specific and reasoned, blockers distinguished from suggestions.
2. Support the two mechanical findings with evidence: run the race detector and the project's golangci-lint configuration over the code and cite their output in the relevant comments.
3. Self-review your own course-project diff with the same checklist, in a separate pass. Commit the changes that pass produces separately from the project work itself, so the self-review is visible as an event in the history.
4. Rewrite your weakest comment from the seeded review to the craft standard: specific, reasoned, severity-signalled. Keep both versions in the document.
5. Review a peer's recent change (or the seeded PR again, blind) using the five-stage order, timing each stage; afterwards, compare your findings list against your instinctive first read and note what the order caught that instinct missed.
6. Take three comments you have previously written (any project) and classify each by the chapter's taxonomy; rewrite the weakest as its correct form and record what changed beyond tone.


> ***Guided lab.***
>
> Checkpoint: the review document's comments would let the author act without a meeting; the self-review produced at least one real change, committed separately.


### Practice exercises

- **(core)** Take a review comment you have received or written in the past (or construct one) that is vague ('this is wrong', 'fix this'). Rewrite it to the craft standard three ways: as a statement, as a question, and as a suggestion with the alternative sketched. Note which you would send and why.
- **(core)** Review a test-only change: a diff that weakens an assertion (a table row deleted, an expectation loosened). Write the review you would give, applying Session 8's and Session 12's disciplines to the diff's intent.
- **(stretch)** Draft the one-page review checklist for a backend team, synthesising this course: gate evidence required in the description, the five-stage order, severity prefixes, and the rule that style comments route to tooling changes. Keep it to one page.
- **(stretch)** Rewrite this review comment three ways — statement, question, suggestion: 'This is wrong.' The comment is about a missing error check on a path that runs once at startup. Choose the form you would actually send and defend the choice using the chapter's stakes-and-knowledge test.

### Common errors and pitfalls

Reviewing style by hand is the universal beginner failure: it spends the review's authority on what `gofmt` owns, and trains authors to brace for trivia while the correctness question goes unasked. If you write a style comment twice, the third occurrence is a tooling change request, not a comment.

Approving on the description rather than the diff is the second: the description is the author's claim, and verifying claims against artefacts is this course's entire thesis. Read the diff; run the evidence commands when they are cheap.

Finally, tests reviewed as an afterthought — a green tick because tests exist — miss the seeded review's central defect: a test that cannot fail. For each test in a diff, the reviewer's question is mechanical and merciless: what change to the production code would make this test go red? If the answer is 'none', the test is decoration, whatever its coverage says.

### Session summary

Review catches what execution cannot: misunderstood requirements, misleading APIs, tests that cannot fail. Work the checklist in order — correctness, error handling, API clarity, tests, and style last because tools own it. Authors earn good reviews with small diffs, honest descriptions carrying the evidence commands, and a self-review pass before anyone else is asked to look.


> ***Key points.***
>
> - Review order: correctness, errors, API, tests, style — style last, tools own it.
> - For every test in the diff: what production change would make it fail?
> - Self-review the whole diff before requesting anyone else's eyes.
> - Comments are specific, reasoned, severity-signalled, and about the code.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
