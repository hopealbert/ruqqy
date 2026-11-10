## Session 14 — CI Quality Gates: Tests, Race Detector, Lint

**Session 14 of 24 · about 2 hours (35 min theory / 85 min hands-on)**

**Objectives.** By the end of this session your CI is a merge gate a team could trust: full tests, the race detector, project-configured lint, and a coverage summary — enforced by branch protection as required status checks.

### Theory: what belongs in the gate

GO104 built the habits — format, vet, lint, test, race — as local discipline. This session makes them **institutional**: the difference between a habit and a gate is that a gate cannot be skipped on a tired Friday. The design questions are placement and cost.

**What runs on every pull request** is decided by two properties: the check must be **deterministic** (same input, same verdict — flaky gates train teams to click "re-run" and then to click "merge anyway", the two-click death of every quality system) and **fast enough to be a conversation** (a gate that takes forty minutes is a gate whose failures get batched and whose authors context-switch away). This course's set: gofmt check, `go vet`, golangci-lint with the project config, `go test ./...`, `go test -race ./...`, and a coverage summary that **reports** rather than gates (below).

**The race detector earns its runtime.** `-race` roughly doubles test cost and is the only mainstream tool that finds data races — bugs that pass ordinary tests, pass review, and detonate under production load at 3 a.m. GO105 taught race mechanics; the CI position is simpler: concurrent code is a promise, and `go test -race` is how the pipeline collects on it. The worked example shows the receipt.

**Coverage: measure, report, do not worship.** The workflow prints the total coverage line — a number the team watches trend over time. A hard threshold invites gaming (tests written to touch lines, not to check behaviour) and punishes legitimate refactors. This course's stance, carried from the outline: honest thresholds means a **reported** number and a human conversation when it falls, not a red gate at an arbitrary percentage.

**Lint is the project's own contract.** The `.golangci.yaml` GO104 produced for the project (Session 13's workflow already invokes it) is the agreed rulebook — the enabled set below is the programme's standard. Running lint in CI with the same config as locally matters: two linters with two configs is an argument generator, not a gate.

```yaml
# The project's lint contract (from GO104), enforced in CI (Session 14).
version: "2"
linters:
  enable:
    - errcheck
    - govet
    - ineffassign
    - staticcheck
    - unused
    - gosec
    - bodyclose
  settings:
    errcheck:
      check-type-assertions: true
formatters:
  enable:
    - gofmt
    - goimports
```

**Branch protection is the enforcement.** Required status checks on `main`: the quality job must pass before merge is possible; the button is not greyed by courtesy but disabled by rule. Add "require branches to be up to date" once the team is larger than one — for this course's solo-to-small-team scale, required checks alone are the milestone.

**Build matrices: when they earn their cost.** A matrix varying Go versions or operating systems multiplies run time to catch compatibility bugs. For a service that deploys as one pinned-toolchain Linux image, a matrix mostly tests configurations you will never ship — theatre. The honest default for this course is a single configuration matching production exactly; a matrix earns its place the day the project ships a **library** or a cross-platform tool. Knowing when **not** to add machinery is a Week 4 theme arriving early.

### Worked example: the race gate catching a real race

The demonstration pair (executed during pack production): a counter incremented from 200 goroutines with no synchronisation — the deliberate wrong example — and its mutex-guarded twin. Ordinary tests can pass the wrong one by luck; the race detector cannot be lucky. Its real report, trimmed to the frames that matter:

```go
// Package racy is the deliberate WRONG example for Session 14: a counter
// incremented from many goroutines with no synchronisation at all.
package racy

import "sync"

// Count starts n goroutines that each increment a shared int once.
func Count(n int) int {
	var total int
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			total++ // DATA RACE: unsynchronised read-modify-write
		}()
	}
	wg.Wait()
	return total
}
```

```text
$ go test -race ./racy/
==================
WARNING: DATA RACE
Read at 0x00c0000ac168 by goroutine 9:
  codecheck/ch14race/racy.Count.func1()
      .../ch14-race/racy/counter.go:15 +0x7b
Previous write at 0x00c0000ac168 by goroutine 32:
  codecheck/ch14race/racy.Count.func1()
      .../ch14-race/racy/counter.go:15 +0x8d
...
FAIL
```

Read the report like a professional: it names the **address**, both goroutines, and the **exact line** — `counter.go:15`, the `total++` — for a read racing a previous write. The fix is mechanical (a mutex around the increment, `fixed` package) and the same command becomes the receipt:

```text
$ go test -race ./fixed/
ok  	codecheck/ch14race/fixed	1.217s

$ go test -race ./...        # the reference service's suite, as CI runs it
ok  	codecheck/ordersvc	1.096s
```

In CI this is the step that turns the demonstration into a guarantee: when the lab introduces a race on a branch, the check fails, the merge button disables, and the report above is what the author reads. That is the entire value proposition — a class of bug that code review **cannot reliably see**, caught by a machine that never gets tired.

### Deepening: the lint contract, linter by linter

The `.golangci.yaml` enabled set, with each linter's actual job — because a gate whose rules nobody can explain becomes either resented or gamed:


| `errcheck` | Unchecked error returns — the Go-specific sin this programme has targeted since GO101; the config's `check-type-assertions` extends it to unchecked type assertions. |
| --- | --- |
| `govet` | The standard `go vet` analysers as part of the same run: suspicious `Printf` verbs, shadowed variables (with the shadow check), struct tag errors. |
| `ineffassign` | Assignments whose value is never read — frequently the fingerprint of a forgotten error path or a half-finished refactor. |
| `staticcheck` | The broad static-analysis suite: deprecated calls, impossible conditions, suspicious simplifications, unused-but-exported patterns beyond the compiler's reach. |
| `unused` | Unexported code that nothing references — dead weight that misleads readers about what the program does. |
| `gosec` | Security patterns: weak randomness in sensitive places, unsafe file permissions, SQL string concatenation, hardcoded credentials — Session 10's themes, mechanised. |
| `bodyclose` | HTTP response bodies not closed — a resource leak that only manifests under load, exactly the class CI exists to catch early. |


Two governance rules keep the contract healthy. **The config changes by pull request, like code** — disabling a linter to land a change is a design decision and is reviewed as one, with the reason in the commit. And **generated findings are triaged, not blanket-suppressed**: a `//nolint` with a reason is a professional act; a `//nolint` without one is a smell the reviewer should bounce. The formatters section (gofmt + goimports) closes the loop with Session 13: the same tools that gate in CI are the ones developers run locally, so the gate should almost never fire — and when it does, the fix is mechanical and unarguable, which is exactly what a good gate feels like.

### Guided lab: make the gate bite

(Repository work; core lab 14.)

+ Extend the workflow with the race step and coverage summary if not already present (Session 13's worked example shows the final shape); confirm `.golangci.yaml` is the project's own config from GO104, committed, and referenced by the lint step.
+ In the repository settings, protect `main`: require the quality job's status check, and require a pull request before merging.
+ On a branch, transplant the `racy` counter into a scratch package with its test (or write an equivalent race in your Capstone's style). Push, open the PR, and capture the evidence: red check, disabled merge, the race report in the log.
+ Fix the race properly (synchronise — do not delete the concurrency; the gate exists to make concurrent code safe, not rare). Watch the check go green and the merge unblock.


> ***Guided lab.***
>
> 
> branch protection is on, the race-injection PR was stopped by the gate (evidence captured), and the same branch merges once the race is genuinely fixed. Week 3's milestone will ask for this evidence; screenshots of a red check have never been easier to earn honestly.
> 


### Practice exercises

+ **(Core)** Core lab 14: complete CI quality pipeline with required-checks branch protection on the Capstone repository.
+ **(Core)** Flakiness triage: a race-enabled test fails one run in twenty **without** a WARNING in the log. Give three plausible mechanisms and the first investigation step for each. (One involves timing assumptions in the test itself; one involves a shared fixture; one is a real race the detector's scheduling did not happen to expose.)
+ **(Core)** Cost the gate: from your workflow's run history, tabulate each step's duration. The race step doubles — what, exactly? Make the keep/drop argument for `-race` on **every PR** versus **nightly**, for a two-person team, in ten lines. (There is a defensible answer each way; the course's milestone expects the argument, then the on-every-PR default unless your numbers truly forbid it.)
+ **(Stretch)** Stretch exercise 5 (outline): add a second job running the Session 8 Compose test profile on pull requests — integration tests against the real stack. Gate merges on it, and record what it catches that the unit gate cannot. (Its failures will be slower and occasionally environmental; write the re-run policy **before** the first flake.)

### Common errors and pitfalls

- **Making a flaky check required.** One flaky required check teaches the whole team that red means "try again", and every real failure thereafter gets retried instead of read. Quarantine or fix flakes before requiring the job.
- *`go test` without `-count=1` surprises in CI debugging.* Test caching can mask order-dependence locally. When a failure "cannot reproduce", run with `-count=1` and suspect shared state before suspecting the platform.
- **Lint configuration drift between local and CI.** The action's default config is not your project's config; pin `version` and point at the committed `.golangci.yaml`, or the gate enforces rules nobody agreed to.
- **Coverage theatre.** A step that fails the build at 79.9% but passes at 80% has optimised for the number, not the testing. Report it; review the trend in the milestone; keep the gate for correctness checks.

### Session summary


> ***Key points.***
>
> 
> The gate set is format, vet, lint (project config), tests, tests under the race detector, and a reported coverage number — deterministic, fast, and enforced by required status checks, because a gate that can be skipped is a suggestion. The race detector is the centrepiece: it converts an invisible bug class into a red check with line numbers. Session 15 points this proven pipeline at the artefact: building and publishing the image.
> 


### Recommended videos

- **CI/CD With GitHub Actions Tutorial: Build, Test and Deploy Automatically** — CodeFlow Daily, about 12 min. Running tests on every PR at 6:18 is this session's gate in its simplest form — compare its setup with your protected branch. https://www.youtube.com/watch?v=K4FKwdNMDyI
