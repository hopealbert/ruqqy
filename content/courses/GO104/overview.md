// GO104 front matter: cover, contents, how to use, syllabus.

    GO BACKEND ENGINEERING CURRICULUM
    GO104
    Testing, Debugging and Code Quality
    Semester 1 · Block 2 · Course B — 24 sessions · 48 contact hours
    Go 1.27.3 · Standard library first · All code in this pack was compiled and run
    The running project is the Semester 1 task manager with a link-shortener module.This course builds its production-grade test and quality harness.


## Contents

## How to use this pack

This pack is self-contained: everything you need for GO104 is in these pages. The only external material is the recommended videos at the end of some chapters, each one verified (found by search, its page opened, its title and creator confirmed) when the pack was produced; the pack stands complete if a video is unavailable.

**The study rhythm.** Each chapter is one session of about two hours, split roughly 40 minutes of theory and 80 minutes of hands-on work, matching the programme's two-courses-a-day pattern: GO103 in the morning slot, this course in the second slot, six days a week for four weeks. Read the theory, study the worked examples (every one was compiled and executed against Go 1.27.3, and the output printed is the output it produced), then do the guided lab in your own task-manager repository before attempting the exercises. Solutions to all exercises are in Appendix A — consult them after your attempt, not before; the checkpoints inside each lab tell you what "done" looks like.

**The project.** The course project, **Trust, but verify**, is specified in full after Chapter 24, and it is the GO104 half of the Block 2 milestone: GO103 refactors the task manager in the parallel slot while you surround it with the verification harness. Most labs work directly on that repository, so the project is assembled incrementally, session by session, rather than in a final rush.

**Assessment.** Four weekly checkpoint quizzes (with answers and explanations) follow the chapters. The final exam — theory and a practical debugging-and-testing task — closes the pack. Course grading follows the programme's fixed weights: session exercises 20%, weekly quizzes 15%, course project 35%, final exam 30% (theory 40 / practical 60 within the exam). The pass mark is 70%. Appendix F maps each topic to the chapters to revisit if you fall below it.

**Conventions.** Code is shown in `monospace blocks` exactly as it was run, formatted with `gofmt`. Commands begin with the tool name as you would type them. Callout boxes mark key takeaways, warnings, and lab checkpoints. Where a chapter deliberately shows broken code — a racy program, a flaky test, a benchmark that lies — it says so in its heading and in the text, and the captured output shows the failure.

**Tools you need.** The Go 1.27.3 toolchain; an editor (VS Code with the Go extension is assumed; GoLand is equivalent); Git; `make`; and, installed during the course itself, testify (Session 11), benchstat (Session 14), golangci-lint (Session 20), and delve (Session 22) — each introduced at the session that needs it, after the standard-library way has been mastered. No database, server, or network dependency is required by any session.

### Tools and versions

Everything in this pack was produced and verified with the following, and the chapters name the session where each tool is introduced. Install commands are the module-proxy routes the chapters use; version pinning is itself a course topic (Sessions 20 and 24).


| **Tool** | **Version here** | **Introduced** |
| --- | --- | --- |
| Go toolchain | 1.27.3 | Session 1 (packs pin Go 1.27.3 throughout) |
| `testify` (assert/require/mock) | module proxy, latest at production | Session 11 — after stdlib testing is mastered |
| `benchstat` (golang.org/x/perf) | latest at production | Session 14 |
| `golangci-lint` | v2.15.0 (the `/v2` module path) | Session 20 |
| Delve (`dlv`) | v1.27.2 | Session 22 |
| Git | system | Session 21 |


Two environment warnings, both earned during this pack's own production and both relevant on shared or CI machines: the Go build cache and temp directory must be writable and roomy — the golangci-lint build is large, and a full or evicted cache fails builds in ways that look like code errors; and tool/toolchain compatibility is a matrix (golangci-lint v1 cannot read Go 1.27 export data), so the version column above is a requirement, not a courtesy.

### Assessment map

The course grade is assembled from four components, and this pack supports each of them directly. **Quizzes (15%)**: the four weekly checkpoint quizzes printed after Chapter 24, with full answer keys — sit each one at the end of its week, closed-book, before reading the key. **Project (35%)**: "Trust, but verify", specified in full after the quizzes — the test and quality harness for the task manager, built incrementally by the labs of Chapters 5, 6, 10, 14, 16, 20 and 24 and submitted at the Week 4 checkpoint. **Exam (30%)**: theory 40% and practical 60%, printed after the project specification with its marking scheme; the practical's shape (expose two planted bugs, debug with delve, fuzz, leave the suite green under `-race`) is the course's skills in one sitting. **Continuous assessment (20%)**: evidenced by the artefacts the labs tell you to file — failure anatomies, gap analyses, findings logs, `BENCH.md`, inspection trails. The course pass mark is 70%, and the project's coverage is reported and discussed but never set a fixed percentage target: a rule stated in Chapter 6 and enforced by the project's own acceptance criteria.

One rhythm note, because the parallel course depends on it: GO103 (Idiomatic Go) runs in the other daily slot and refactors the same task manager this course verifies. When GO103 changes an interface or an error contract, this course's suite is the safety net that prices the change — which is why several labs here ask you to re-run evidence commands after the parallel slot's work. Neither course's project can be completed well without the other, by design.

## Course syllabus

**Course:** GO104 — Testing, Debugging and Code Quality. Semester 1 (Foundations and Core Backend), Block 2 (programme weeks 5–8), session slot B, running in parallel with GO103 Idiomatic Go. 24 sessions, 48 contact hours. Prerequisite: GO101. Primary exit outcome: EO1 (idiomatic, tested, structured Go); supporting: EO2 (concurrency without races) and EO9 (logging, metrics, tracing, profiling — first steps).

**Description.** This course treats verification as an engineering discipline rather than an afterthought. Starting from the standard library's `testing` package, you build the full unit-testing idiom of Go — table-driven tests, subtests, helpers, disciplined assertions — then progress through test design (behaviour over implementation, boundary analysis), the taxonomy and construction of test doubles (stubs, fakes, spies, mocks), and the standard library's measurement and robustness tools: benchmarks, fuzzing, and the race detector. The final week converts individual skill into team-grade practice: `gofmt`/`go vet` discipline, a configured golangci-lint gate, methodical debugging including the delve debugger, structured code-review habits, and a CI pipeline that enforces all of it. Every technique is practised on the Semester 1 running project.

**Learning outcomes.** On completing this course you can: (1) design and write table-driven unit tests with subtests, parallel cases, and reusable helpers using only the standard library (EO1); (2) evaluate a test suite from its coverage profile, distinguishing executed code from verified behaviour (EO1); (3) construct stubs, fakes, and spies by hand against small interfaces and defend the choice against over-mocking (EO1); (4) write example tests and golden-file tests that keep documented behaviour and formatted output under continuous verification (EO1); (5) create benchmarks, interpret ns/op, B/op and allocs/op, and compare implementations with benchstat, stating conclusions with their uncertainty (EO9); (6) implement fuzz targets with seed corpora, reproduce fuzz-discovered failures, and pin them as regression tests (EO1); (7) detect data races with the race detector, read and annotate its reports, and explain which bug classes it cannot find (EO2); (8) debug failing programs methodically — reproduce, minimise, hypothesise, bisect — and operate delve to inspect live program state (EO1); (9) take first profiling steps: capture a CPU profile from a benchmark and read the pprof top view (EO9); (10) configure golangci-lint and a CI quality gate, and conduct a structured code review against an explicit checklist (EO1).

**Exit-outcome coverage.** Numbering the outcomes above LO1–LO10 in order, they map to the programme's exit outcomes as follows.


| **Exit outcome** | **Role in this course** | **Course learning outcomes** |
| --- | --- | --- |
| EO1 | Primary | LO1, LO2, LO3, LO4, LO6, LO8, LO10 |
| EO2 | Supporting | LO7 |
| EO9 | Supporting | LO5, LO9 |


**Weekly milestones.** Week 1 checkpoint — the core package converted to table-driven tests with helpers, plus the coverage gap analysis. Week 2 checkpoint — storage and clock faked, the notifier verified by a spy, the suite green under `-count=5 -shuffle=on`. Week 3 checkpoint — the measurement pack: `BENCH.md` with a benchstat verdict, a fuzz target with corpus and one triaged fuzz bug, an annotated race report and a clean project race run. Week 4 checkpoint — the course project submitted in full: quality harness complete, CI green on the milestone commit, findings log and review document included.

**Sessions.** Week 1: Meet the testing package · Table-driven tests · Subtests and parallel subtests · Helpers, assertions, and comparing values · Organising tests: packages, TestMain, fixtures · Coverage: measuring it and knowing its limits. Week 2: Designing tests: behaviour, boundaries, testable code · Golden files and output comparison · Example tests: documentation that runs · Stubs and fakes: hand-written test doubles · Mocks, spies, and testify · Error paths, panics, and flaky tests. Week 3: Benchmarks I: writing and reading them · Benchmarks II: honest measurement and first profiling steps · Fuzzing I: targets and seed corpora · Fuzzing II: hunting a real bug and keeping the corpus · The race detector · Testing concurrent code without flakiness. Week 4: Format and vet discipline · golangci-lint: configuration and triage · Debugging methodically I: reproduce, minimise, bisect · Debugging with delve · Code review habits · Quality gates in CI and course consolidation.

### The 24 sessions at a glance


| **Session** | **Theme** | **Key artefact you produce** |
| --- | --- | --- |
| 1 | Meet the testing package | First suite, deliberately failed and fixed |
| 2 | Table-driven tests | Boundary-mapped tables for validation and dates |
| 3 | Subtests and parallel subtests | Named, selectable, race-free parallel cases |
| 4 | Helpers, assertions, and comparing values | A project assertion-helper file |
| 5 | Organising tests: packages, TestMain, fixtures | A suite that passes from any directory |
| 6 | Coverage: measuring it and knowing its limits | Coverage profile plus a behaviour-named gap analysis |
| 7 | Designing tests: behaviour, boundaries, testable code | A pure-core/thin-shell refactor under a characterisation net |
| 8 | Golden files and output comparison | Golden tests with a deliberate-break drill |
| 9 | Example tests: documentation that runs | Verified examples on the public package |
| 10 | Stubs and fakes: hand-written test doubles | `FakeStore`, fixed clock, store contract test |
| 11 | Mocks, spies, and testify | A justified assert/require and double-style policy |
| 12 | Error paths, panics, and flaky tests | A suite green under `-count=5 -shuffle=on`; a flake register |
| 13 | Benchmarks I: writing and reading them | Honest benchmarks plus a dissected broken one |
| 14 | Benchmarks II: honest measurement and first profiling steps | `BENCH.md` with a statistical verdict and a pprof reading |
| 15 | Fuzzing I: targets and seed corpora | A property-true fuzz target with rich seeds |
| 16 | Fuzzing II: hunting a real bug and keeping the corpus | A filed crash, a root-cause fix, a regression pin |
| 17 | The race detector | A race reproduced, read and fixed; the suite green under `-race` |
| 18 | Testing concurrent code without flakiness | Event-synchronised tests, stable under repetition |
| 19 | Format and vet discipline | A findings catalogue with production symptoms |
| 20 | golangci-lint: configuration and triage | A starter config and a zero-unexplained findings log |
| 21 | Debugging methodically I: reproduce, minimise, bisect | A bisect verdict with verified endpoints |
| 22 | Debugging with delve | A replayable inspection trail for a state bug |
| 23 | Code review habits | A five-stage review of a seeded change |
| 24 | Quality gates in CI and course consolidation | Makefile, pinned CI, every gate force-failed once |
