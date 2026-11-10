## Chapter 24 — Quality gates in CI and course consolidation

**Session length:** about 2 hours (30 minutes theory, 90 minutes hands-on). **Running project:** the Semester 1 task manager with a link-shortener module, as refactored in parallel by GO103.

### Objectives

- Compose the full quality gate as a CI workflow: format, vet, lint, tests under `-race` with coverage, ordered for fast failure.
- Verify every gate actually bites by forcing each to fail in turn.
- Document how to run every gate locally, and map the course's skills to the courses that consume them next.

### Theory

#### The gate is the course, automated

Look at what the project now runs: `gofmt -l` as a format check (Session 19), `go vet` (Session 19), golangci-lint at a pinned version with a deliberate configuration (Session 20), and `go test -race` with a coverage profile (Sessions 6 and 17), the whole suite having been built to survive `-count=5 -shuffle=on` (Session 12) with fakes at its seams (Session 10) and benchmarks recorded rather than gated (Sessions 13–14, whose numbers no honest engineer would wire to a threshold on shared infrastructure). A CI workflow adds exactly three things to that local reality: it runs the same commands on a clean machine, on every push, where nobody can forget; it orders them for fast failure — cheapest and fastest checks first, so a formatting slip fails in seconds rather than after the race suite; and it preserves the artefacts (the coverage profile) that later humans will want. Everything else about CI is commentary. If the pipeline runs commands that differ from the local ones, the pipeline is a second, divergent oracle, and the first time it disagrees with a laptop the team's trust in both collapses — so the workflow in Example 24.1 is deliberately a transcription of the `Makefile`, and the `Makefile` remains the single definition a developer runs.

Required status checks — making the green gate a merge precondition — are the enforcement concept; the full branch-protection and deployment practice belongs to GO205, which will take this workflow as its starting artefact exactly as GO104 took GO101's project as its own.

#### Consolidation

The retrospective is part of the deliverable because the dependencies are the curriculum's design: GO105's concurrency designs will be tested with Session 17–18's detector discipline from their first day; GO106's services will be credible because their handlers meet a suite built to Sessions 7–12's standards; GO205 inherits this workflow wholesale and adds deployment to it; GO206's profiling begins where Session 14 stopped, with `benchstat` verdicts already an established habit. The Block 2 milestone — the Semester 1 task manager refactored by GO103 and verified by this course — is graded as one repository seen from both sides, and the Week 4 checkpoint is that grading event.

### Worked examples

#### Example 24.1 — Makefile and workflow, one definition

The gate in its two homes: the `Makefile` targets a developer runs, and the GitHub Actions workflow that transcribes them onto a clean runner with the pinned Go version and the coverage artefact uploaded. The captured run executes the Makefile targets locally — the workflow's steps are the same commands.

File: `Makefile`

```go
.PHONY: fmt vet check test race cover bench lint

fmt:
	@if [ -n "$$(gofmt -l .)" ]; then echo "unformatted files:"; gofmt -l .; exit 1; fi

vet:
	go vet ./...

test:
	go test ./...

race:
	go test -race ./...

cover:
	go test -coverprofile=cover.out ./...
	go tool cover -func=cover.out

bench:
	go test -run '^$$' -bench . -benchmem ./...

lint:
	golangci-lint run ./...

check: fmt vet test
```

File: `ci.yml`

```yaml
name: CI
on:
  push:
  pull_request:
jobs:
  quality:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.27.3"
      - name: Format check
        run: |
          files=$(gofmt -l .)
          if [ -n "$files" ]; then echo "unformatted: $files"; exit 1; fi
      - name: Vet
        run: go vet ./...
      - name: Lint
        uses: golangci/golangci-lint-action@v7
        with:
          version: v2.15.0
      - name: Test with race detector
        run: go test -race -coverprofile=cover.out ./...
      - name: Upload coverage
        uses: actions/upload-artifact@v4
        with:
          name: coverage
          path: cover.out
```

Study the correspondence, because it is the lesson: format check, vet, then tests, then the race run, coverage produced by the race run and uploaded as an artefact. The workflow pins `go-version` to the pack's toolchain (1.27.3) rather than floating, for the same reason Session 20 pins the linter: the oracle must not drift silently. `make check` passing in the captured output is the local half of the evidence; the lab produces the CI half, including the five forced failures, because a gate's value is entirely in its demonstrated willingness to say no.

Real output, captured when this pack was produced (Go 1.27.3):

```sh
$ python3 -c "import yaml,sys; yaml.safe_load(open('ci.yml')); print('ci.yml: valid YAML')"
ci.yml: valid YAML
[exit 0]
$ make check
go vet ./...
go test ./...
ok  	codecheck/ex24	0.003s
[exit 0]
$ make race
go test -race ./...
ok  	codecheck/ex24	1.014s
[exit 0]
$ make cover
go test -coverprofile=cover.out ./...
ok  	codecheck/ex24	0.004s	coverage: 100.0% of statements
go tool cover -func=cover.out
codecheck/ex24/task.go:3:	Greet		100.0%
total:				(statements)	100.0%
[exit 0]
```

### Reading the evidence

Example 24.1's three `make` runs are the course in miniature, and their outputs should be read as one document. `make check` composes the gates in cost order — format, vet, tests — and its green is the local definition of done; note that each gate's own silence or brevity (an empty `gofmt -l`, a quiet `go vet`) is itself information, the sound of a gate with nothing to report. `make race` replays the suite under the detector: same tests, different instrument, and the only run whose verdict Chapter 17 taught you to phrase precisely. `make cover` ends with the number the course refuses to worship — reported, discussed, targetless. The workflow file beside them is the discipline's other half: it does not **define** anything, it **transcribes** — same commands, pinned tool versions, on a machine that has never seen your laptop's environment. Reading the pair together exposes the failure mode the chapter exists to prevent: any drift between the two texts is a second, divergent definition of 'working', and divergent oracles destroy trust faster than no oracle at all, because each side's green becomes evidence against the other's red. When you write your project's versions in this session's lab, diff them the way you would diff two implementations of one contract — because that is what they are.

### Guided lab

1. Write your project's CI workflow transcribing the Makefile gates: format check, vet, golangci-lint at the pinned version, `go test -race` with coverage upload.
2. Force each gate to fail in turn — an unformatted file, a vet finding, a lint finding, a failing test, a planted race on a scratch commit — and confirm the pipeline catches all five. Record each catch.
3. Restore green on the milestone commit: the full workflow passing, the coverage artefact present.
4. Complete the README quality section: every gate, its local command, the coverage figure for the core package, and the consciously untested behaviours with their reasons (carried forward from Session 6, updated).
5. Write the course retrospective paragraph for your notes: which session's technique you expect to use first in GO105 or GO106, and the one habit from this course you judge most likely to decay without the gate — and how the gate prevents it.
6. Force each gate to fail once in turn (a format slip, a vet finding, a failing test, a lint finding) and record the CI artefact that caught it; a gate you have never seen fail is a gate you cannot yet trust.
7. Diff your workflow against your Makefile command by command; resolve every divergence in the Makefile's favour and note, in the commit message, that the workflow is a transcription — the sentence that keeps the next editor honest.


> ***Guided lab.***
>
> Checkpoint: the milestone commit is green under the full workflow; five forced failures are on record as caught; the README quality section would let a stranger run every gate. This is the Week 4 checkpoint and the course project's grading event.


### Practice exercises

- **(core)** Reorder the workflow so the most expensive gate runs first. Measure the time-to-first-failure for a formatting slip in both orders and state the gate-ordering rule the measurement supports.
- **(core)** Add a workflow step that runs the suite with `-shuffle=on -count=2` on a schedule (nightly) rather than per push. Justify the placement in terms of cost and signal, in your notes.
- **(stretch)** Design the required-status-check policy for the project's repository: which checks are required, on which branches, with what exception path for emergencies — and the audit trail an exception leaves.
- **(core)** Your CI takes 11 minutes; the team proposes deleting the race job 'because it never finds anything'. Write the counter-proposal: what you measure first, the scheduling change that preserves the signal at lower cost, and the one sentence that states what a clean race run does and does not prove.

### Common errors and pitfalls

The divergent oracle is this session's cardinal sin: CI commands edited independently of the Makefile until the two disagree, at which point every red build becomes an argument about which oracle lied. One definition, transcribed.

Pinning is the second: `go-version: latest`, `golangci-lint` at `latest`, actions at floating tags — each is a silent future change to the gate's judgement. Pin versions; upgrade deliberately, with the findings triaged (Session 20's discipline applied to the gate itself).

Finally, artefact amnesia: a coverage profile computed and discarded teaches nothing. Upload it, link it from the README section, and let the gap analysis cite the run it came from.

### Session summary

CI adds three things to the local gate — a clean machine, every push, fast-failure ordering with preserved artefacts — and must add nothing else: the workflow transcribes the Makefile so there is one oracle, at pinned versions. The course closes where the curriculum continues: GO105, GO106, GO205, and GO206 each consume one of this course's disciplines as a starting assumption.


> ***Key points.***
>
> - One definition of the gate: the Makefile. CI transcribes it, never forks it.
> - Order for fast failure: format, vet, lint, then the race suite.
> - Pin every version in the pipeline; a drifting oracle is a lying oracle.
> - A gate that has never been forced to fail is a hope, not a gate.


### Recommended videos

No video is recommended for this session: no recording on this exact topic met this pack's verification standard (found by search, page opened, title and creator confirmed). The chapter is complete without one.
