// GO104 course project specification.
## Course project — Trust, but verify

**A production-grade test and quality harness for the Semester 1 task manager.**

### Link to the running project

This project **is** the GO104 half of the Semester 1 Block 2 milestone in the Master Plan: "idiomatic refactor — interfaces, error handling, full test suite with race detector and lint in CI (GO103/GO104)". GO103 refactors the code in the parallel slot; GO104 surrounds it with the verification harness specified here. The same repository is graded by both courses from different sides. The project is graded at the Week 4 checkpoint (Chapter 24's lab is its submission event).

### Specification

Working in the task-manager repository as it exists after Block 1 (and as GO103 refactors it), deliver:

1. A table-driven, subtest-structured unit suite for every core package (validation, dates, store, task logic, rendering), using project assertion helpers — no bare `if got != want` blocks repeated inline. (Chapters 1–4)
2. All storage and time dependencies exercised through the hand-written `FakeStore` and fixed clock from Chapter 10; the suite must pass with the real data directory unavailable.
3. Golden-file tests for list rendering and example tests for the public package's formatting functions. (Chapters 8–9)
4. Error-path coverage: every exported validation error and the duplicate-ID case asserted with `errors.Is`/`errors.As`, not message comparison alone. (Chapter 12)
5. Benchmarks for search/filter at two scales recorded in `BENCH.md`, including one `benchstat` comparison of two implementations with a written verdict that states its uncertainty. (Chapters 13–14)
6. At least one fuzz target (parser or validator) with a committed seed corpus; any bug found during the course triaged, fixed at its root cause, and pinned as a regression test plus corpus entry. (Chapters 15–16)
7. A full-suite clean run under `go test -race ./...`, with the evidence captured. (Chapter 17)
8. Quality gates: a `Makefile` (`fmt`, `vet`, `check`, `test`, `race`, `cover`, `lint`, `bench` targets), a deliberate `.golangci.yml`, and a findings log with zero unexplained entries. (Chapters 19–20)
9. A GitHub Actions workflow running format check, vet, golangci-lint (pinned version), and `go test -race` on every push, green on the submission commit, with each gate previously forced to fail once and the catch recorded. (Chapter 24)
10. A README quality section: how to run every gate locally, the coverage figure for the core package, and the consciously untested behaviours with reasons (carried forward from Chapter 6, updated).

### Build order

The deliverables arrive in the order the course teaches their techniques; attempting them out of order is the commonest way this project goes wrong.


| **Week** | **Deliverables that land** | **From chapters** |
| --- | --- | --- |
| 1 | Test files restructured as tables with project helpers; fixtures under `testdata`; first coverage profile and gap-analysis draft | 1–6 |
| 2 | `FakeStore` and fixed clock adopted everywhere; store contract test; goldens for rendering; example tests for the public formatters; error paths asserted with `errors.Is`/`errors.As` | 7–12 |
| 3 | Benchmarks and `BENCH.md` with one benchstat verdict; at least one fuzz target with committed corpus and any finding pinned; full suite green under `-race` with evidence filed | 13–18 |
| 4 | `Makefile`, `.golangci.yml` and a findings log with zero unexplained entries; CI workflow transcribing the Makefile, each gate force-failed once and the catch recorded; README quality section | 19–24 |


### Acceptance criteria

A reviewer cloning the repository can run `make check` and the CI pipeline and get green. The suite survives `-count=5 -shuffle=on`. Reverting the Chapter 16 bug fix makes a test fail (demonstrated during grading). The findings log and the gap analysis contain no unexplained entries. Coverage of the core package is reported and discussed — deliberately **not** set to a fixed percentage target, per Chapter 6's teaching.

### Rubric

The project carries 35% of the course grade. Within it: correctness of the harness's claims (gates genuinely bite, evidence genuine) 30%; tests (structure, behaviour focus, doubles used appropriately) 30%; code quality of test and helper code 15%; error handling in tested paths 10%; documentation (`BENCH.md`, findings log, README section) 15%. Design is assessed through the seam choices (where fakes sit, what the interfaces look like) inside the tests dimension. The programme's six rubric dimensions — correctness, code quality, tests, error handling, documentation, design — are the frame; the percentages above are their GO104 weighting.

### Reference solution outline

A passing submission's shape, against which the rubric is applied (behaviour, not file identity, is graded):

- `*_test.go` files organised as external behaviour tests by default, internal tests only for unexported mechanics; helpers in one test-helper file, every helper calling `t.Helper()`.
- `internal/task` (or the project's existing layout) untouched in behaviour; seams `Store` and `Clock` declared by their consumers; `FakeStore` and the fixed clock in a test-visible package, with the store contract test running against the fake.
- `testdata/` carrying fixture files, `list.golden` and `empty.golden`, and `testdata/fuzz/FuzzParseDue/` (or the chosen target) holding the seed corpus plus any filed crash inputs.
- `BENCH.md` with the two-scale baseline, the broken-benchmark dissection, one `benchstat` comparison with an uncertainty-stating verdict, and a `pprof` top listing with the hot spot named in one sentence.
- `Makefile` with the eight targets; `.golangci.yml` enabling `govet`, `staticcheck`, `errcheck`, `gosimple`, `ineffassign`, `unused`; findings log with fix-or-justify on every entry; `.github/workflows/` transcribing the Makefile at pinned versions.
- README quality section that a stranger could execute unaided, ending with the honest gap list.
