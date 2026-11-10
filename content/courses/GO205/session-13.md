## Session 13 — CI Fundamentals: GitHub Actions for Go

**Session 13 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can build a GitHub Actions workflow that compiles a Go project and enforces its first quality gates on every push and pull request, with the toolchain pinned in exactly one place.

### Theory: the Actions model in one pass

GitHub Actions is an event-driven job runner attached to your repository. The vocabulary is small and every term earns its place:

- A **workflow** is a YAML file in `.github/workflows/`, declaring when it runs and what it does.
- **Events** trigger it: `push`, `pull_request`, a tag matching `v*`, a schedule, a manual dispatch. The trigger is part of the design — Session 15's release workflow triggers on different events than this session's CI, on purpose.
- A workflow contains **jobs**; jobs run on **runners** (GitHub-hosted virtual machines — `ubuntu-latest` here — or your own). Jobs run in parallel by default and are the unit of pass/fail.
- A job is a sequence of **steps**: either `uses:` (a published **action** — a versioned, reusable step like `actions/checkout@v4`) or `run:` (a shell command on the runner).
- **Status checks** are how job results surface on a pull request — and, in Session 14, how branch protection turns green CI into a merge requirement.

Two disciplines separate a professional workflow from a hopeful one. **Pin everything**: actions by major version tag at minimum (`@v4`, `@v5` — floating enough to receive fixes, fixed enough to be boring), and the Go toolchain by the project's own source of truth. This course pins Go via `go-version-file: go.mod` — `actions/setup-go` reads the `go` directive, so the compiler version lives in exactly one file and CI, the Dockerfile, and your laptop cannot drift apart. (The outline for this course was written when the programme pinned Go 1.25; the mechanism is the point — it pins whatever `go.mod` declares, which is 1.27 in this pack.) **Cache deliberately**: `setup-go` with `cache: true` caches the module and build caches keyed on `go.sum`; the difference is minutes per run, multiplied by every push your team ever makes.

Reading CI logs is a debugging skill in its own right: the failing step, its exact command, and its output are all in the run's page, and the first error in the log — not the last — is almost always the cause. The lab makes you break each gate deliberately so the log shapes become familiar while the stakes are zero.

### Worked example: ci.yaml (quality gates, part 1)

This session builds the format/vet/test spine; Session 14 adds race detection, lint, and branch protection to the same file. The complete workflow, as the course maintains it:

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  quality:
    name: Format, vet, lint, test
    runs-on: ubuntu-latest
    steps:
      - name: Check out the repository
        uses: actions/checkout@v4

      - name: Set up Go (version read from go.mod — one pin, one place)
        uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
          cache: true

      - name: Check formatting (gofmt)
        run: |
          unformatted=$(gofmt -l .)
          if [ -n "$unformatted" ]; then
            echo "These files are not gofmt-clean:"
            echo "$unformatted"
            exit 1
          fi

      - name: Vet
        run: go vet ./...

      - name: "Lint (project config: .golangci.yaml)"
        uses: golangci/golangci-lint-action@v7
        with:
          version: v2.1

      - name: Test
        run: go test ./...

      - name: Test with the race detector
        run: go test -race ./...

      - name: Coverage summary
        run: |
          go test -coverprofile=coverage.out ./...
          go tool cover -func=coverage.out | tail -n 1
```

Anatomy notes. `permissions: contents: read` is least privilege applied to the workflow itself — the default token gets no write it does not need (Session 15's workflow asks for exactly one more, and says why). The gofmt gate is a **check**, not a formatter: CI must never rewrite code, because rewritten code is untested code wearing the commit's identity — the gate fails and names the files, and the developer formats locally (GO104's habit, made mandatory). `name:` fields are written for the log reader: in six months, a red banner and a step named "Check formatting (gofmt)" is a diagnosis half-made.

A production anecdote from this pack's own making, because it is the most common YAML failure in workflows: the lint step's name originally read `Lint (project config:.golangci.yaml)` — an unquoted colon-space inside a plain scalar, which makes the file **invalid YAML** and the workflow unrunnable, with GitHub's error pointing nowhere near the line. Quoting the name fixed it. YAML's plain scalars cannot contain `: ` — quote step names that carry colons, and validate workflow YAML before pushing (this file passed a YAML parse before it ever reached a chapter).

**Verification status:** the workflow is valid YAML and every `run:` command in it was executed during pack production against the reference service — gofmt clean, `go vet` clean, tests passing, race-enabled tests passing, coverage generated. Executing the workflow itself needs GitHub's runners: your lab.

### Deepening: reading a workflow run like a professional

The run page is a document with a grammar. The **summary** names the triggering event and commit — confirm it is the commit you think you pushed before reading anything else; a surprising fraction of "CI is broken" is "CI is testing a different commit than the one on my screen". The **job graph** shows jobs and their dependencies; in this course's single-job workflow the interest is the **step list**, each with its duration — your first optimisation data (Session 14's costing exercise reads exactly this column). **Annotations** surface warnings (a deprecated action version is the common one) that do not fail the run but predict a future failure; treat them as a maintenance backlog with dates, not noise. In a failed run, open the **first** failed step and read from the command echo downward: Actions prints the exact command, so the log is reproducible locally — the professional move is to copy the failing command onto your machine, reproduce, fix, and only then push. "Push and see" cycles burn runner minutes and, worse, train the habit of treating CI as an oracle rather than a transcript.

One more piece of grammar: **concurrency**. A workflow may declare a concurrency group so that a new push cancels the obsolete run of the same branch — worth adding once the pipeline grows past a few minutes (Session 14, exercise 3, meets the duplicate-run version of this problem). And **re-running** is a diagnostic act, not a fix: a job that passes on re-run without a code change has told you something important (nondeterminism — a flake, a race, an external dependency) that a green checkmark will try to make you forget. Session 14's flakiness triage begins from exactly that observation.

### Guided lab: green on the Capstone repo

(Repository work; core lab 13.)

+ Add the workflow (this session's steps; you may include Session 14's lint step now or add it there) to the Capstone repository at `.github/workflows/ci.yaml`. Push a branch; open a pull request; watch the checks appear.
+ Break each gate **locally on the branch**, one at a time: commit an unformatted file; introduce a `go vet` finding (a malformed `Printf` is the classic); fail a test. For each: push, find the failure in the log, and record how many seconds it took you to locate the cause from the log alone. Fix forward each time.
+ Add the workflow's status badge to the repository README — the badge is not vanity; it is the project's health on its front door, and Session 14's branch protection makes it a promise.
+ Record the run durations cold (first run) and warm. The cache's effect should be visible; if it is not, find out why before proceeding.


> ***Guided lab.***
>
> 
> CI runs on push and PR, all gates green on `main`, and you have personally watched each gate fail with its own signature in the log. A pipeline you have only seen pass is a pipeline you do not yet understand.
> 


### Practice exercises

+ **(Core)** Core lab 13's working workflow, green on the Capstone repository.
+ **(Core)** Explain `go-version-file` versus an explicit `go-version:` string to a teammate whose project keeps breaking "because CI's Go changed". Which file is the pin in each design, and which design can drift?
+ **(Core)** A workflow runs on `push` to every branch **and** on `pull_request`. Describe the duplicated runs this creates and two clean ways to scope triggers so each change is checked exactly once. (There is a one-line `branches:` answer and a concurrency-group answer; give both.)
+ **(Stretch)** Add a `workflow_dispatch` trigger and a manual-only job that runs the Session 8 Compose test profile (stretch exercise 5's shape, arriving early). Document when a human should press it.

### Common errors and pitfalls

- *Unquoted `: ` in YAML scalars.* The anecdote above; it will happen to you once. Quote generously in `name:` fields.
- **CI that fixes instead of checks.** A step running `gofmt -w` and committing the result hides unformatted code's arrival and desynchronises the tested artefact from the reviewed one. Gates fail; humans fix.
- *Secrets in `run:` echoes.* Session 10's law applies to workflows: never print the environment; reference secrets by name and let the platform mask values — and remember masking only covers the literal string.
- **Testing on a different Go than you ship.** If CI floats (`go-version: "1"`) while the Dockerfile pins, CI certifies a compiler production never uses. One pin, in `go.mod`, read by both.

### Session summary


> ***Key points.***
>
> 
> Actions turns "works on my machine" into "proven on a clean machine, on every change": events trigger workflows, jobs run steps, `setup-go` pins the toolchain from `go.mod`, and the first gates — format check, vet, tests — fail loudly in readable logs. Session 14 completes the gate set (race, lint, coverage) and gives it teeth: branch protection.
> 


### Recommended videos

- **CI/CD With GitHub Actions Tutorial: Build, Test and Deploy Automatically** — CodeFlow Daily, about 12 min. Workflow basics at 3:42 and a workflow explained line by line at 4:58 — this session's file, walked through. https://www.youtube.com/watch?v=K4FKwdNMDyI
