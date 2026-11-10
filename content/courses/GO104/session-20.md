## Chapter 20 — golangci-lint: configuration and triage

**Session length:** about 2 hours (40 minutes theory, 80 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Explain the aggregator model: many linters, one runner, shared caching and configuration.
- Author a deliberate `.golangci.yml` enabling the course's high-value set, with the linter version pinned.
- Triage a full findings list into fixes and justified, scoped exclusions — with zero unexplained entries.

### Theory

#### One runner, many linters

golangci-lint is an aggregator: it runs dozens of individual linters — including `go vet`'s analysers and the `staticcheck` suite — in parallel over a package set, with shared build caching and one configuration file, and merges their findings into a single report. The aggregation is the value: instead of six tools with six invocation styles and six output formats in your `Makefile`, one command enforces the union, fast enough to run on every change.

Configuration is an act of engineering judgement, recorded in `.golangci.yml`. The course's high-value starting set: `govet` (Session 19's analysers), `staticcheck` (its SA family finds real bugs — unused results of pure functions, incorrect conversions, suspicious constructs; its S family — the checks once shipped separately as `gosimple` — and its QF family simplify and modernise; under golangci-lint v2 they are a single linter), `errcheck` (the unchecked error — the single most productive linter finding in Go backends, since an ignored error is a failure the code chose not to know about), `ineffassign` (assignments whose value is never read — often the scar of a half-finished edit), and `unused`. Enabling everything is not rigour; it is noise, and noise teaches teams to ignore the tool. Enabling the set whose findings you will always act on, and expanding deliberately, is rigour.

#### Exclusion discipline

Every linter programme eventually meets a true positive-shaped false alarm: a generated file, a deliberate pattern, a check that does not fit one package. Exclusions exist for this, and the discipline is absolute: an exclusion is scoped (one linter, one path or one line), written with its reason beside it (`//nolint:errcheck // test helper: the close error cannot affect the assertion`), and reviewable as a decision. Blanket disables — a linter turned off project-wide because it found something, a package excluded wholesale — are forbidden by this course's project rules, because they convert a finding into amnesia. Version pinning completes the professionalism: the linter version is recorded in the project (in CI configuration and in the development notes), so the laptop and the pipeline run the same judgement, and an upgrade is a deliberate, reviewable event whose new findings are triaged like any other change.

### Worked examples

#### Example 20.1 — The course's starter configuration and a target sample

The starter `.golangci.yml` used by the project, and the small sample package it is first run against: an ignored read error for `errcheck`, a never-called helper for `unused`, and code written to attract discussion about what the broader `staticcheck` families add.

File: `.golangci.yml`

```go
version: "2"
linters:
  default: none
  enable:
    - govet
    - staticcheck
    - errcheck
    - ineffassign
    - unused
  settings:
    errcheck:
      check-blank: true
```

File: `sample.go`

```go
package sample

import (
	"os"
)

// ReadFirst reads a file and returns its size. It ignores the read error
// on purpose: errcheck must find it.
func ReadFirst(path string) int {
	data, _ := os.ReadFile(path)
	return len(data)
}

// Unused helper: the unused linter must find it.
func neverCalled() int { return 42 }

func Sum(xs []int) int {
	total := 0
	for _, x := range xs {
		total = total + x // style note only; kept simple
	}
	if total > 100 {
		return 100
	} else {
		return total // staticcheck QF/ineffassign class findings are discussed in the chapter
	}
}
```

Two findings, both planted, both caught — and the road to this run is itself the session's most transferable lesson, so it is recorded honestly. Installing with `go install` from the original module path yields the v1 line (v1.64.8): the v2 release lives on a **different module path** (the same path with `/v2` inserted), and v1 cannot read Go 1.27's export data — it fails with an 'export data version' error before linting anything. Tool and toolchain versions are a compatibility matrix, not a formality; Session 24's pinning rule exists because of afternoons like this one. On v2.15.0, three configuration facts matter. `default: none` starts from silence, so the enable list is the whole policy. `gosimple` no longer exists as a name — its checks are `staticcheck`'s S family. And `errcheck` needed a deliberate setting: by default it respects an explicitly blanked error (`data, _ := ...`) as a decision, so the course configuration sets `check-blank: true`, converting silent discards into findings — with that setting, `sample.go:10` is caught, and `unused` takes `neverCalled` at `sample.go:15`. Exit status 1: the gate bites.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ golangci-lint run ./...
sample.go:10:8: Error return value of `os.ReadFile` is not checked (errcheck)
	data, _ := os.ReadFile(path)
	      ^
sample.go:15:6: func neverCalled is unused (unused)
func neverCalled() int { return 42 }
     ^
2 issues:
* errcheck: 1
* unused: 1
[exit 1]
```

### Reading the evidence

Example 20.1's run output is four lines of findings and a summary, and its anatomy generalises to every lint report you will ever triage. Each finding carries the same three-part structure as `go vet`'s — position, source excerpt with a caret under the offending token, and the linter's name in parentheses — plus one thing vet never gives you: the closing census ('2 issues: errcheck: 1, unused: 1'), which converts a scroll of text into a worklist with counts, the form a findings log is born from. Read the two findings for their different **relationships to intent**. The `errcheck` line accuses a decision the code made silently — the blanked error — and exists only because the configuration's `check-blank` setting refused to accept the silence as consent; a default-configured run of the same code reports one issue, and the difference between those two runs is a policy, written by you, in the config file. The `unused` line accuses no decision at all — dead code is usually an accident of editing — which is why triage order is by consequence, not by position in the report. Finally, the exit status: 1, like vet's, because a lint gate that exits zero is a newsletter.

### Guided lab

1. Adopt the starter `.golangci.yml` into your project (adjust nothing yet). Run the linter over the task manager.
2. Triage the complete findings list: for each entry, fix the code, or record an exclusion with scope and reason inline. The deliverable is the findings log in your project notes with zero unexplained entries — expect at least one unchecked error to be a genuine defect, and treat finding it as the session's payoff.
3. Pin the linter version: record the exact version you installed in the project notes and in the CI workflow you will write in Session 24.
4. Deliberately introduce an unchecked error in a scratch branch, confirm the gate catches it, and remove it. The gate that has never bitten is a gate you are merely hoping works.
5. Run the linter over your project with the starter set and produce the findings log: every entry fixed, or excluded with scope and reason, zero unexplained — this log is a project deliverable.
6. Deliberately introduce one finding of each enabled linter's favourite class into a scratch file, and confirm each is caught; a linter that catches nothing you plant is a linter you have not actually enabled.


> ***Guided lab.***
>
> Checkpoint: `.golangci.yml` committed; findings log complete with fix-or-justify on every entry; the linter version is pinned in two places that agree.


### Practice exercises

- **(core)** Enable one additional linter beyond the course set (for example `gocritic` or `unparam`). Run it, triage everything it finds, and write the keep/drop decision with the finding that decided it.
- **(core)** Write the exclusion you are proudest of from the lab — scoped, reasoned, reviewable — and the blanket version of the same exclusion. State precisely what future finding the blanket version would have hidden.
- **(stretch)** Time the linter cold and warm (`golangci-lint run` twice; use its cache) and record both in your notes with the implication for where lint belongs in the Session 24 gate order.
- **(core)** Your project's findings log has an entry suppressed with `//nolint` and no reason. Write the review conversation: the question you ask, the two acceptable answers (with the artefact each produces), and the one answer that requires the suppression to be removed regardless of seniority.

### Common errors and pitfalls

Installing `latest` forever is the quiet failure: the same code passes on Monday and fails on Friday because a linter release added a check. Pin the version; upgrade on purpose.

Findings fatigue is managed by scope, not by surrender: if a check fires constantly on generated code, exclude the generated paths for that check and keep it everywhere else.

`errcheck` deserves a specific warning in the other direction: not every ignored error deserves a code change — closing a file in a test helper is the standard example — and those are exactly what reasoned `//nolint` lines are for. The sin is the **unconsidered** ignore, in either direction.

### Session summary

golangci-lint aggregates the linter ecosystem behind one fast runner and one configuration file, which is a recorded act of judgement: a high-value set enabled, every exclusion scoped and reasoned, the version pinned identically everywhere. Triage — fix or justify, entry by entry, nothing unexplained — is the skill; the tool merely supplies the list.


> ***Key points.***
>
> - One runner, many linters: `govet`, `staticcheck`, `errcheck`, `ineffassign`, `unused` is the course set (under golangci-lint v2; the old `gosimple` lives inside `staticcheck`).
> - Every exclusion is scoped, reasoned, and reviewable. Blanket disables are forbidden.
> - Pin the linter version in laptop and CI alike.
> - The unchecked error `errcheck` finds in your project this week is real. Fix it.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
