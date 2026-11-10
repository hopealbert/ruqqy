## Chapter 21 — Debugging methodically I: reproduce, minimise, bisect

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Apply the written debugging loop — reproduce, minimise, hypothesise, instrument, fix, lock with a regression test — in order.
- Read panic output and goroutine dumps as maps: find the faulting frame and the path that led there.
- Use `git bisect` with the test suite as oracle to localise a regression to one commit.

### Theory

#### Debugging is a method, not a talent

Watch a strong debugger and the visible difference is not speed of insight; it is refusal to guess. The loop this course teaches, in order, with no step optional: (1) **Reproduce** the failure reliably — a bug you cannot trigger on demand cannot be verified fixed. (2) **Minimise** the failing input and the failing conditions until removing anything makes the failure vanish; the minimal case is the bug with the noise removed, and it frequently names the cause by itself. (3) **Hypothesise** one explanation, stated precisely enough to be wrong. (4) **Instrument** to test that hypothesis — a print, a log line, a debugger breakpoint (Session 22) — placed where the hypothesis says the state diverges. (5) **Fix** the cause the evidence indicts. (6) **Lock it**: a regression test that fails without the fix, so this bug's biography ends today.

The cardinal error is changing code before reproducing: it converts one bug into an unknown number, and if the symptom disappears you have learned nothing except that something, somewhere, changed. Every artefact in this session — the bisect log, the minimal input, the regression test — is evidence produced by the loop's order, and the deliverables grade the evidence, not merely the fix.

#### Reading the wreckage

A Go panic prints a goroutine stack dump: the faulting goroutine's frames from the panic site upward through its callers, then the other goroutines' states. Read it top-down as a path: the top frame is where the invalid operation occurred; the frames below are how execution arrived there, which is where the wrong value was usually born. The dump is long because it is complete; completeness is a feature when the bug is an interaction you did not foresee. Print-based instrumentation follows from the same reading: instrument surgically at the divergence point the hypothesis names, and remove the prints when the loop closes — scaffolding left in the building becomes next month's misleading log line.

#### Bisect: the suite as oracle

`git bisect` binary-searches history for the commit that introduced a regression. You mark a known-bad commit (usually HEAD) and a known-good one, and Git checks out midpoints; at each, you deliver the verdict — and the professional move is to let the test suite deliver it: `git bisect run go test ./...` automates the whole search, unattended, and names the first bad commit. This is only possible because the suite exists and is trustworthy, which is why bisect sits in Week 4 of a testing course rather than in a Git course: the oracle is the asset; bisect merely consults it. The regression test you then write at the bad commit is step 6 of the loop, closing it.

### Worked examples

#### Example 21.1 — Bisecting a planted regression

A prepared repository of seven commits: a correct `Add`, four comment-only changes, one 'tidy' commit in which the addition became a subtraction, and one more comment. The test suite is the oracle; `git bisect run` does the search.

File: `setup.sh`

```sh
#!/bin/bash
set -e
cd "$(dirname "$0")"
rm -rf repo
mkdir repo
cd repo
git init -q -b main
git config user.email "learner@example.com"
git config user.name "Learner"
cat > go.mod <<'EOF'
module codecheck/ex21

go 1.27
EOF
cat > add.go <<'EOF'
package calc

// Add returns a+b. (Commit 1 version: correct.)
func Add(a, b int) int { return a + b }
EOF
cat > add_test.go <<'EOF'
package calc

import "testing"

func TestAdd(t *testing.T) {
    if got := Add(2, 3); got != 5 {
        t.Errorf("Add(2,3) = %d, want 5", got)
    }
}
EOF
git add -A && git commit -qm "c1: correct Add"
for i in 2 3 4 5; do
  echo "// harmless comment $i" >> add.go
  git add -A && git commit -qm "c$i: comment"
done
# commit 6: the regression - subtraction sneaks in during an innocent-looking tidy
cat > add.go <<'EOF'
package calc

// harmless comment 2
// harmless comment 3
// harmless comment 4
// harmless comment 5

// Add returns a+b.
func Add(a, b int) int { return a - b }
EOF
git add -A && git commit -qm "c6: tidy comments"
echo "// harmless comment 7" >> add.go
git add -A && git commit -qm "c7: comment"
git log --oneline
```

Read the captured session for its shape: the manual `bisect start` names the bad and good endpoints, then `bisect run` checks out midpoints and consults the suite until the interval collapses onto the guilty commit — the tidy that changed an operator while claiming to touch only comments, which is why commit messages are evidence and not decoration. On a real history of hundreds of commits the same procedure costs about eight test runs, which is the entire argument for keeping the suite fast and green: bisect's price is logarithmic in history and linear in suite runtime.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ cd repo && git bisect start HEAD HEAD~6
Bisecting: 2 revisions left to test after this (roughly 2 steps)
[d29d30f6ad86fb17a2d92d383792ad9c1b67c87a] c4: comment
[exit 0]
$ cd repo && git bisect run ~/workspace/tools/go/bin/go test ./... ; git bisect reset
running 'go' 'test' './...'
ok  	codecheck/ex21	0.003s
Bisecting: 0 revisions left to test after this (roughly 1 step)
[b95dae7f05fc9856446c7562aec6b2a374add666] c6: tidy comments
running 'go' 'test' './...'
--- FAIL: TestAdd (0.00s)
    add_test.go:7: Add(2,3) = -1, want 5
FAIL
FAIL	codecheck/ex21	0.003s
FAIL
Bisecting: 0 revisions left to test after this (roughly 0 steps)
[133e1d134aa2991d0e9148c1fe51af74ab374620] c5: comment
running 'go' 'test' './...'
ok  	codecheck/ex21	(cached)
b95dae7f05fc9856446c7562aec6b2a374add666 is the first bad commit
commit b95dae7f05fc9856446c7562aec6b2a374add666
Author: Learner <learner@example.com>
Date:   Mon Nov 9 22:12:26 2026 +0000

    c6: tidy comments

 add.go | 5 +++--
 1 file changed, 3 insertions(+), 2 deletions(-)
bisect found first bad commit
Previous HEAD position was 133e1d1 c5: comment
Switched to branch 'main'
[exit 0]
```

### Reading the evidence

Example 21.1's bisect log is a study in logarithmic honesty. Seven commits; the log's `Bisecting: N revisions left` lines halve the suspect set each round — two steps, then one, then none — and each round's cost is one full test run, which is why the oracle's speed (Chapter 24's gate-order lesson) is the search's speed. The verdict line names the commit, and the follow-on `git show` delivers the chapter's punchline: the guilty diff is a 'tidy' that changed one operator inside an expression its author believed was a comment-adjacent cleanup. Read the log once more for what it assumes rather than shows: the endpoints were verified before the search began — the suite green at the good commit, red at the bad one — and nowhere in the log is that verification visible, because bisect takes it on faith. Every experienced engineer's first bisect horror story is a violated endpoint: an unrelated failure at the 'good' commit, or a suite that fails everywhere for an environmental reason, producing a confident, precise, meaningless verdict. The log's shape — converging counts, a single named commit — looks identical in the honest and the corrupted cases. The endpoint checks are not ceremony; they are the difference between the tool's two possible outputs: a culprit, and a random commit wearing a culprit's confidence.

### Guided lab

1. In the prepared exercise history, bisect the planted regression using the test suite as the bisect oracle. Keep the complete bisect log.
2. Hand-minimise a long failing input for the date parser (a realistic log line that crashes or misparses): delete parts while the failure survives, until the smallest reproducing form remains. Record it beside the original.
3. Write the regression test for the bisected bug and demonstrate it failing at the guilty commit and passing after the fix (or at HEAD with the fix applied).
4. For one bug, state the hypothesis you instrumented **before** instrumenting, in writing, and whether the evidence confirmed or refuted it. A refuted hypothesis, documented, is full marks: it is the loop working.
5. Reproduce the chapter's bisect on the provided repository until the 'tidy' commit is named; then verify both endpoints by hand and write, in your notes, what the search assumed and what you checked.
6. Write the one-paragraph incident summary for the chapter's regression as if for a team changelog: symptom, culprit commit, mechanism in one sentence, and the test that now stands guard.


> ***Guided lab.***
>
> Checkpoint: the bisect log names the offending commit; the minimal input is recorded; the regression test demonstrably separates guilty from fixed states.


### Practice exercises

- **(core)** Introduce a regression into your own project on a scratch branch across several commits (mixing innocuous changes with the fault), exchange repositories or branches with your own past self after a day, and bisect it blind. Record the run count.
- **(core)** Take a panic stack dump (from the exercise package or a constructed one) and annotate it: faulting frame, the three frames that explain arrival, and the first frame whose input values you would inspect.
- **(stretch)** Write the `git bisect run` script variant for a suite that needs a build step or a narrowed test selection per step, and state the condition under which narrowing the oracle invalidates the search.
- **(stretch)** A regression is reported but the suite is green at every commit you test, including the release. List three explanations consistent with that evidence, in the order you would investigate them, and the bisect-adjacent technique for the explanation that involves environment rather than history.

### Common errors and pitfalls

Bisect's silent assumption is that the oracle was green at the good endpoint: if the suite already failed there for unrelated reasons, the search converges confidently onto nonsense. Verify both endpoints before starting — the loop's reproduce step applied to history.

A regression test written at HEAD that also passes at the guilty commit is not a regression test for this bug; the lab's demonstrate-it-failing step exists because this mistake is invisible otherwise.

And minimisation can overshoot: an input reduced past the failure's actual trigger may exercise a different bug entirely. Re-verify the minimal case against the original symptom — same failure signature, not merely a failure.

### Session summary

The debugging loop — reproduce, minimise, hypothesise, instrument, fix, lock with a regression test — converts debugging from divination into procedure. Stack dumps are read as paths, minimal inputs name their own causes, and `git bisect run` turns a trustworthy suite into an oracle that searches history logarithmically. Every step produces evidence; the evidence is what is graded.


> ***Key points.***
>
> - Never change code before the failure reproduces on demand.
> - The minimal failing input is the bug with noise removed.
> - One hypothesis, instrumented where it says the state diverges.
> - `git bisect run` plus a trustworthy suite equals a named guilty commit.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
