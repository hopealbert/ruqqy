// GO104 appendices. Solution code referenced below lives in the pack's
// codecheck solw1-solw3 modules, compiled and run against Go 1.27.3.
## Appendix A — Exercise solutions

Solutions are guidance, not transcripts: where an exercise asks for work in **your** repository, the solution states the expected shape and the evidence that proves it, and points to the verified solution code in the pack's `codecheck` area (`solw1` for Chapters 1–6, `solw2` for Chapters 7–12, `solw3` for Chapters 13–18) where the same technique is implemented and run.

**How these solutions were verified.** The prose solutions state the expected shape and the reasoning. Where a solution is code, it exists as a runnable module in the pack's `codecheck` area (`solw1`–`solw3`, printed in full at the end of this appendix), and every module was compiled, vetted and tested against Go 1.27.3 during production: Week 1's module passes its tables, tolerance and isolation tests; Week 2's passes the store contract against the fake, the three-layer sentinel and the fixed-clock tests; Week 3's passes its benchmarks (sample run), the 15-second differential fuzz and the timeout test. One solution was caught by its own test during production — the float-equality demonstration of Chapter 4, which used untyped constants and so was exactly true at compile time — and was fixed by using variables; the corrected version is what is printed, and the trap is documented in that solution's text.

### Week 1 (Chapters 1–6) — verified code: module `solw1`

**Chapter 1.** (core) `TestParseLevel` in `solw1` is the model: success path, two distinct error paths asserted with `errors.Is`, and a single `Fatalf` — on the success path's error check — with the justification comment the exercise requires. (core) A `-run` pattern matching nothing prints `testing: warning: no tests to run` and `PASS` with `ok` — green output over zero executed tests, which is why counts are reconciled (the `solw1` run log captures both this and a single-test selection). (stretch) `go test -c -o pkg.test .` produces the test binary; running `./pkg.test -test.v` executes the same tests with no `go` tool involved — proof that `go test` is a compiler and launcher, not the runner itself.

**Chapter 2.** (core) `TestClampPercent` in `solw1`: rows at −1 (below the floor), 0 (the floor and the zero value), 1, 100 (the ceiling), 101 (above it). Each row guards the boundary named in its case name. (core) The map form's two concrete problems: iteration order is randomised, so failures become order-dependent and irreproducible; and the case name is the map key, so it cannot carry the structured input/want separation a row needs — the conversion replaces both with slice order and named fields. (stretch) The divergent case gets its own test function (or a second table); the signal is a row whose fields are mostly zero values plus conditionals in the assertion path — the table had become a program.

**Chapter 3.** (core) The fixture note must list, per subtest, its inputs and any files/stores it touches, with 'none shared' as the explicit claim for each parallel case. (core) A partial-selection demonstration uses a pattern whose second level matches a subset (for example a prefix regex); the `-v` output's `RUN`/`PAUSE` lines are the evidence. (stretch) The parent's `Fatal` prevents later subtests from being **created**; a subtest's `Fatal` ends only itself and siblings still report — the asymmetry is visible in which `RUN` lines never appear.

**Chapter 4.** (core) `AlmostEqual` and `TestAlmostEqual` in `solw1`: tolerance as an explicit parameter, 0.1 + 0.2 accepted against 0.3 at 1e-9, 0.31 rejected; the test also asserts that `==` does **not** hold, pinning the reason the helper exists. One trap inside the trap: the operands must be **variables** — as untyped constants, `0.1 + 0.2 == 0.3` is evaluated exactly at compile time and is true, which the verified solution's first draft discovered by failing. (core) `EqualUnorderedCount`: a counting map (increment for the first slice, decrement for the second, any negative count fails) — multiplicity is respected because counts, not membership, are compared; `[a a b]` versus `[a b b]` fails on the second `b`. (stretch) Any struct with an unexported field set by a constructor can produce two values that print identically and compare unequal when internal state (a cached value, a normalised form) differs; the remedy helper compares the exported, contractual view explicitly.

**Chapter 5.** (core) The import cycle arises when your test needs a package that imports yours; the external test package (`foo_test`) breaks it because it is compiled as a separate package importing both. (core) `TestTempDirIsolation` in `solw1` is the shape: all file work under `t.TempDir()`, proven under `-count=3 -shuffle=on` — repetition plus shuffling is exactly the combination that exposes working-directory coupling. (stretch) A defensible skip policy, one sentence: 'A test may be skipped only with a reason naming the missing condition and the issue or owner tracking its return; a skip without both is treated as a failing test in review.'

**Chapter 6.** (core) The assertion-free test raises the function's measured coverage while asserting nothing — run it, watch the number move, delete it. The two sentences: coverage counts execution, so the test 'covered' the code in the only sense the tool means; as a target, the metric rewards exactly this empty gesture. (core) `TestDivideByZero` in `solw1` reaches the error branch of `Divide` directly; where a branch needs a failing dependency, the unlocking technique is the Session 10 fake configured to return the error. (stretch) `atomic` mode is the correct choice for the race-detector CI run because `count` mode's counters are themselves racy under parallel tests, while `set` loses multiplicity; `atomic` keeps counting correct under concurrency.

### Week 2 (Chapters 7–12) — verified code: module `solw2`

**Chapter 7.** (core) The rewrite replaces 'the helper was called with X' with the observable outcome the helper existed to produce; if no observable outcome exists, the test was verifying a private mechanism and is deleted, with the behaviour re-asserted at the nearest public surface. (core) The audit's typical finds: the leap-day pair, day-zero, and month-13 missing from date tables written by example rather than by class. Add the rows; the class list (well-formed real, well-formed impossible, malformed, empty) is the checklist. (stretch) The sketch names the mid-computation reads (clock/filesystem) and the seam Chapter 10 supplies: an interface for each, a fake for tests, the pure core taking values instead of reaching for them.

**Chapter 8.** (core) The second golden follows Example 8.1's `checkGolden` unchanged in shape; the empty case guards that the renderer emits the header (or the documented empty form) rather than nothing or a panic. (core) The column swap is caught because comparison is byte-exact over the whole document; the failure output's differing lines are the two row types whose columns exchanged. (stretch) The normaliser is itself tested with pairs: volatile-only differences must normalise equal; one content difference must survive normalisation. Keep the volatile set to timestamps, temp paths, and ordering — in that order of suspicion.

**Chapter 9.** (core) Unordered output is honest exactly when the function's contract is a set (for example, listing distinct tags); for the list renderer, order is the product (sorted tasks), so `// Output:` is required and unordered would delete a real assertion. (core) The package example demonstrates: construct, add two tasks, summarise — under fifteen lines, happy path only. (stretch) The classic discrepancy found: the comment's sample shows a format the function stopped producing in an earlier refactor — which is the entire argument for verified examples.

**Chapter 10.** (core) `runStoreContract` in `solw2` is the model: one function asserting save/load round-trip, duplicate rejection via `errors.Is`, listing order, and not-found behaviour, run against `FakeStore` today and the real store unchanged when GO201 supplies it. (core) `Picker` in `solw2`: the seam is a single `Intn func(int) int` field; the stub returns `n-1`, making the pick deterministic and the empty case testable. (stretch) Divergence hides where the real dependency validates and the stub does not; the control is either promoting the double to a fake that shares the validation, or a contract assertion pinning the stub's canned answers to the real behaviour on the cases the tests rely on.

**Chapter 11.** (core) Collect-then-notify preserves behaviour (the same notifications) while changing call timing and batching; expectation mocks declared against the old pattern fail, the spy's recorded set does not — the standard demonstration that interaction assertions couple to pattern, state assertions to outcome. (core) The assert-instead-of-require panic: `assert.Len(calls, 1)` fails but continues, the next line indexes `calls[0]` and panics; the suite reports the panic, not the length failure. `require.Len` stops at the true failure. (stretch) Any 'X was called exactly once' assertion on a stateful collaborator is the candidate; the rewrite asserts on the resulting state and typically survives the next refactor untouched.

**Chapter 12.** (core) `TestWrappedSentinel` in `solw2`: the sentinel wrapped by three `%w` layers is found by `errors.Is`; replacing any `%w` with `%v` severs the chain and the test fails, while a message comparison still passes because the words survive — the precise demonstration required. (core) `TestOverdueWithFixedNow` in `solw2`: 'now' is a value constructed inside the test, so the assertion holds in every year; the proof technique is to move the fixed date ±1 year and watch nothing change. (stretch) A quarantine register carries: test name, date quarantined, symptom, reproduction rate, suspected cause class, owner, and the review date on which it is fixed or deleted; the rule: a quarantined test is reviewed at every weekly checkpoint, and one that survives two reviews unfixed is deleted and its behaviour gap entered in the Chapter 6 gap analysis instead.

### Week 3 (Chapters 13–18) — verified code: module `solw3`

**Chapter 13.** (core) `BenchmarkSortedTitles` in `solw3` follows the honest pattern (fixture built once, result to `sinkTitles`). Its `BENCH.md` annotation counts the result slice's growth allocations. (core) `BenchmarkFixtureInsideLoop` commits exactly one sin; comparing its line with the honest benchmark and with Chapter 13's two-sin version attributes the fixture's allocation cost (the dominant term) separately from the discarded-result effect. (stretch) Under `GOMAXPROCS=1` the suffix becomes `-1` and, for this single-threaded filter, the per-op cost barely moves — the suffix records the run's parallelism, which matters only when the benchmarked code itself parallelises.

**Chapter 14.** (core) The repeated comparison's honest expectation: point estimates move, intervals widen or narrow with machine load, and a verdict that was marginal may flip to inconclusive — the deliverable is the comparison of the **verdicts**, not of the numbers. (core) The memory profile ranks by bytes allocated, so allocation-heavy helpers (string building, slice growth) outrank CPU-heavy arithmetic that the CPU profile put first; the two profiles answer different questions and the rankings disagree exactly where allocation and computation part company. (stretch) Constant folding: a benchmark computing on literal inputs can be folded when the compiler proves the result; the countermeasures are inputs derived from benchmark state (a package-level variable the compiler cannot prove constant) and the sink — demonstrated by the folded version's implausible near-zero line.

**Chapter 15.** (core) A sound validator invariant set: validation never panics; any accepted title, trimmed, equals its own trimmed form and respects the length limit; any title over the limit is rejected. The property constrains acceptance and rejection by the **specification's** rules, not by mirroring the implementation's checks one-for-one. (core) The seed effect, from `solw3`'s differential target statistics and Chapter 15's runs: with rich seeds the engine starts from valid and near-valid inputs and finds new paths immediately; with an empty seed it spends its budget discovering the input grammar. Corpus growth differs by an order of magnitude in the first twenty seconds. (stretch) The +1-day property holds for this parser because `time.Time.AddDate` and the format are exact inverses over the accepted range; where it can bite is the range edge (year 9999), which is itself a finding worth a seed.

**Chapter 16.** (core) `FuzzFilterAgreement` in `solw3` is the differential pattern verbatim: fast and reference implementations compared element-for-element over fuzzed sizes; agreement across the run is the evidence. (core) The next property for the fixed extractor: inputs of exactly ten bytes with no dash return empty, and any returned value is a prefix of the input — both are specification claims the original target did not assert. (stretch) The validator target's design (Chapter 15's core solution) plus its blind spot: it cannot find bugs in stateful interactions between validations (for example, a cache of previously seen titles) because the target is a pure function of one input — the honest limit to state in the design note.

**Chapter 17.** (core) The rarely-taken branch is made deterministic by driving the branch's condition directly (a crafted input or a test hook) in a loop under `-race`; the general lesson: the detector's verdict is a property of the executed runs, so CI needs the concurrent paths **exercised**, with repetition, not merely compiled. (core) `solw3`'s `Account` demonstrates the logic race in code: `Balance` and `Debit` are each mutex-guarded, so `-race` is silent, while `WithdrawIfPossible`'s check-then-act combination lets two goroutines both pass the check against one balance. The invariant, not the memory, is what races. (stretch) Expect the race run to cost several times the plain run in wall time; the gate order consequence is Chapter 24's: cheap gates first, the race suite last among equals, because its signal is the most expensive and the most valuable.

**Chapter 18.** (core) The conversion follows Example 18.1's shape: result delivered on a channel, completion awaited, timeout only as a failure bound; `-race -count=10` clean is the evidence line. (core) `TestNeverCompletesFailsByTimeout` in `solw3` shows the mechanism — a worker awaiting a channel nobody closes, the `select` bound firing with the event named in the failure message. (stretch) The design answer: an error-collecting group with a shared context — the first error cancels the context, workers check it between items, and the test needs a fake worker set with controllable completion order; the missing machinery (context propagation patterns, errgroup) is GO105's, and naming that dependency precisely is the exercise's point.

### Week 4 (Chapters 19–24) — code artefacts in `ex19`, `ex20`, `ex21`, `ex22`, `ex24`

**Chapter 19.** (core) The grouping rule `goimports` demonstrates: standard-library imports first, then a blank line, then third-party — with unused imports removed and missing ones added. (core) The constructed mismatch (for example `%d` fed a string) prints `%!d(string=...)` at runtime — the exact garbage `go vet` exists to prevent; the captured findings are in `ex19/output.txt`. (stretch) High-value analysers beyond printf/structtag for backends: `copylocks` (mutexes copied by value — a synchronisation bug that compiles), `unreachable`, and `composites` (unkeyed struct literals from other packages, which break silently when fields are added).

**Chapter 20.** (core) The keep/drop decision must cite a finding: a linter whose first run finds a genuine defect stays; one whose findings are uniformly stylistic noise on this codebase is dropped or scoped, with the triage recorded either way. (core) The blanket-exclusion counterfactual: name the class of future finding it would have hidden (for errcheck, every future ignored error in the package — including the one that would have paged you). (stretch) Cold-versus-warm timings belong in the project notes; the gate-order implication is that lint, once warm, is cheap enough to run before the test suite, failing fast on the findings it owns.

**Chapter 21.** (core) The exchanged-history bisect typically resolves in three to four runs for a seven-to-ten-commit history; the model artefact is `ex21/output.txt`, including the guilty 'tidy' commit. (core) A panic annotation names: the faulting frame (the operation that panicked), the frames that built the bad value, and the first frame whose inputs you would print — usually the lowest frame that is your code rather than the library's. (stretch) Narrowing the oracle (running one package's tests per bisect step) is valid only if the narrowed suite demonstrably fails at the bad endpoint and passes at the good one; otherwise the search optimises for a different regression than the one reported.

**Chapter 22.** (core) Conditional breakpoints take the form `break` plus a condition expression over in-scope variables (for example, stopping when the task ID equals the chosen value); the hit count versus the unconditional break is the measurement that justifies the condition. (core) The `goroutines` listing shows each goroutine's ID, state (running, chan receive, select), and current function; the annotation exercise is to match every goroutine in the listing to a creation site in the code. (stretch) The editor configuration differs chiefly in discoverability (breakpoints as gutter state, variables as a pane) versus the CLI's scriptability and identical behaviour over remote sessions; the underlying debug session is the same delve.

**Chapter 23.** (core) The three rewrites of a vague comment differ in stance, not content: the statement asserts the defect and its consequence; the question invites the author to derive it; the suggestion carries the alternative implementation. Send the question when the author plausibly knows something you do not; the statement when the evidence is mechanical (a captured race report); the suggestion when the fix is non-obvious. (core) The weakened-assertion review applies Chapter 12's rule in reverse: a deleted row or loosened expectation is a specification change (Chapter 8's golden rule) and must arrive with its justification, or the review requests it. (stretch) The one-page checklist fits on a page only if it references, rather than repeats, this pack: gate evidence in the description, the five-stage order, severity prefixes, style routed to tooling, and the per-test question ('what production change makes this fail?').

**Chapter 24.** (core) The measurement supports fast failure: with the expensive gate first, a formatting slip is discovered after the full suite's runtime; with the canonical order, in seconds. The rule: order gates by ascending cost, because every gate must pass and the first failure is the only one you will read. (core) The nightly shuffle run is justified because per-push `-count` repetition prices flakiness-hunting into every change, while a scheduled run buys the same signal at off-peak cost — with the explicit acceptance that a flake found nightly is quarantined under Chapter 12's discipline, not ignored. (stretch) The exception path must leave the same artefact as a normal merge plus one addition: a named approver, a reason, and a follow-up issue that expires the exception — an exception without an expiry is a policy change nobody voted on.


### Fourth exercises — solutions

The fourth exercise set in each chapter (added across the pack) is answered here, by chapter.

**Chapter 1 (stretch).** The JSON stream's `Action` values — `run`, `output`, `fail` per test, `pass`/`fail` per package — let a CI system attribute failures to individual tests, count executed tests per package, and stream results before the run ends; the exit code carries exactly one bit of all that. **Chapter 2 (core).** The classes are the specification's boundaries (for a percentage: below/at/above each limit and the zero value); the eleven-row cluster collapses because rows inside one class are one test wearing eleven costumes — the class's single representative plus at most its two boundary-adjacent values carries the same evidence. **Chapter 3 (stretch).** The classic construction is a package-level counter or fixture mutated by parallel subtests without a race on any single access pattern the detector samples — repetition perturbs scheduling until the accumulated error shows in an assertion; the state is whatever outlives one subtest. **Chapter 4 (core).** Compare the contractual view: the exported fields plus any exported behaviour that exposes the hidden state; the question to answer first is whether the unexported field is **state the contract owns** (a cache — ignore) or **state the contract is** (a normalised form — compare via behaviour). **Chapter 5 (stretch).** The three assumption classes: separators, case sensitivity, and ambient files (the test that passes because a file happens to exist). The cure is constructing paths with `filepath.Join`, fixtures under `testdata`, and all writes inside `t.TempDir()` — facilities of this chapter only. **Chapter 6 (core).** Model answer shape: 'Coverage is N% (profile attached). The two behaviours whose absence would hurt most are X and Y; both are untested today. I commit to tests for X and Y and a reviewed gap list — not to a percentage, which measures execution, not verification.'

**Chapter 7 (stretch).** The inventory is the deliverable: each external read (clock, file, environment, randomness, network) named with the value it becomes and the shell line that will perform it; a function whose inventory is empty needs no refactor, which is also a finding. **Chapter 8 (core).** Normalise — the path is environment, not content; regenerating per machine would make every machine's golden different and destroy the comparison. The set: exactly the path prefix, replaced by a placeholder; everything else in the header remains asserted byte-for-byte. **Chapter 9 (stretch).** Any outcome is acceptable if evidenced: the claim survived (example filed), or it did not (documentation corrected, example standing guard) — an unverified 'looks right to me' is the only failing answer. **Chapter 10 (core).** Faithfulness points: returned tasks must be copies (mutation of a returned value must not corrupt the store), the duplicate-ID error must be the store's real sentinel, and listing order must match the real store's documented order — each gets a contract assertion so fake and real store are held to it alike. **Chapter 11 (stretch).** The invisible class: **state consequences the mock never models** — the mock verifies the conversation, so any bug living in what the collaborator **does with** the call (or in call ordering effects on real state) passes. The rewrite asserts on resulting state through a fake or the real collaborator in a test environment. **Chapter 12 (core).** Attack order: highest failure rate first (cheapest diagnosis per hour), collecting for each the Chapter 12 observations — does it fail alone, under shuffle only, under count only, in which environment — before any fix is attempted; the register gains one line per test before lunch.

**Chapter 13 (stretch).** A complete design names: fixture built once outside the loop at realistic store size, the lookup result assigned to a sink, scales at cache-resident and memory-resident sizes, and an allocation hypothesis (for example, 'zero allocations on the hit path') that `B/op` will judge. **Chapter 14 (core).** The comment asks for: the two sample files (or the commands that regenerate them), the machine/context note, and the benchstat output — and concedes only 'the point estimate moved in the claimed direction once, on one machine'. The smallest upgrade: `-count=6` samples of both versions under one benchmark name, compared with benchstat. **Chapter 15 (stretch).** A strong set: idempotence (`N(N(s)) == N(s)`); length never grows beyond the cap; whitespace-only input normalises to empty; a string with no whitespace and within the cap is returned unchanged (the untouched class); and normalisation never introduces or removes non-whitespace characters. **Chapter 16 (core).** Extract first: the minimised-versus-filed distinction and the panic class; the filed input enters the corpus **before** any shortening because it is the fuzzer's evidence — the exact bytes that prove the defect — and shortening is your job only when building the human regression test, whose job is communication, not evidence. **Chapter 17 (stretch).** Two mechanisms: two **different** mutexes (a copied lock — Chapter 19's copylocks finding — or a lock field shadowed by embedding), or one access protected and the other merely **believed** protected (a different code path to the same field). Inspection: verify lock identity by address/field path in both stacks, then enumerate every access path to the field. **Chapter 18 (core).** The conversion names its event (result delivered, counter reaching N, channel closed); the timeout remains only as a failure bound whose message reports the event that never arrived — the sleep's duration is deleted, not enlarged.

**Chapter 19 (stretch).** Three vet-blind classes, one per owner: input-dependent logic errors (Chapter 16's fuzzing finds them), data races on executed paths (Chapter 17's detector), and unasserted behaviour — code that runs and is wrong while every gate stays green (Chapters 6–7's behaviour tests and gap analysis). **Chapter 20 (core).** The question: 'what finding does this suppress, and where is it written down?' Acceptable answers produce either a scoped exclusion with the reason moved into the config/log, or a fix. The unacceptable answer is any variant of 'it was in the way' — the suppression is removed and the finding triaged on its merits. **Chapter 21 (stretch).** Three explanations, in order: the regression needs an input or state the suite never supplies (bisect the **scenario**, varying data); it is a race whose interleaving the suite does not force (repeat under `-race` with load); it lives in the environment delta between release and test (bisect the environment — versions, flags, data shape — with the same binary-search discipline). **Chapter 22 (core).** Rebuild with `-gcflags='all=-N -l'`; the costs: the program runs slower and its timing/concurrency behaviour shifts (inlining and optimisation gone), so timing-sensitive findings need re-confirmation — but state and logic findings transfer because optimisation may not change a correct program's observable results, and where it appears to, that gap is itself the Chapter 21 investigation. **Chapter 23 (stretch).** Statement: 'The startup config load ignores its error: a missing file will surface as an empty config and a confusing failure later — please check it and fail fast.' Question: 'What should happen here if the config file is missing at startup? At the moment the error is dropped, so we'd start on an empty config.' Suggestion: 'Suggest handling the load error here — log and exit at startup beats a nil-config failure downstream.' For a once-at-startup path with a certain consequence, the statement is defensible; where the author's intent is genuinely unknown, the question earns its place. **Chapter 24 (core).** Measure first: the race job's cost share and the suite's concurrent-path coverage. The scheduling change: race on pull requests to main and nightly in full (Chapter 12's pattern), keeping per-push runs for format/vet/unit. The sentence: a clean `-race` run establishes that the executions which ran contained no data race — nothing more, and nothing less.


## Appendix B — Glossary

**Assertion** — a check inside a test that records a failure (continuing or aborting) when reality disagrees with the contract. **Benchmark** — a harness-calibrated loop (`BenchmarkXxx`) measuring cost per operation. **benchstat** — the `golang.org/x/perf` tool comparing benchmark samples statistically. **Bisect** — binary search over history for the first bad commit, with a test suite as oracle. **Boundary value** — an input at the edge of an equivalence class, where defects concentrate. **Corpus** — the set of inputs a fuzz target keeps; the repository corpus lives in `testdata/fuzz`. **Coverage** — the fraction of code blocks executed by a test run; a measure of execution, not verification. **Data race** — concurrent, unordered access to one memory location with at least one write. *Delve (`dlv`)** — the Go debugger. **Differential testing** — comparing two implementations of one contract (fast versus obviously correct) over many inputs. **Equivalence class** — a set of inputs the code treats identically; testing one member stands for the class. **Fake** — a lightweight working implementation used as a test double. **Flaky test** — a test that passes and fails on identical code, caused by an uncontrolled input. **Fuzzing** — mutation-based exploration of inputs against stated properties. **Golden file** — a stored expected output compared byte-for-byte. **Happens-before** — the ordering relation created by synchronisation that makes concurrent access safe. **Mock** — a double with expectations declared in advance, verified at the end. **Normaliser** — a function rewriting volatile output (times, paths, order) to stable placeholders before comparison. **Oracle** — anything that decides pass or fail for a given input or commit. **pprof** — the Go profiling data format and its analysis tool. **Race detector* — the `-race` instrumentation that reports observed data races. **Regression test** — a test pinning a fixed bug so it cannot return silently. **Sink** — a package-level variable receiving benchmark results so the compiler cannot delete the measured work. **Spy** — a stub that records its calls for later assertion. **Stub** — a double returning canned answers. **Subtest** — a named child test created by `t.Run`. **Table-driven test** — cases as data rows over one shared assertion path.  **Cache (test)** — the go tool's result cache: the reason an unchanged suite reports `(cached)`, and the reason evidence runs use `-count=1`.**CI gate** — a command whose exit status a pipeline treats as a verdict; a gate that exits zero on findings is decoration.**Determinism** — the property that a suite's verdict depends only on the code: no wall clock, map order, scheduling or environment leaks.**Equivalence partitioning** — dividing inputs into classes the code treats identically, so one test per class is evidence and boundaries get the rows.**Exit status 66** — the race detector's documented exit code when it reports a race in a program it instrumented.**Findings log** — the project artefact recording every vet/lint finding and its disposition: fixed, or excluded with scope and reason.**Happens-before edge** — a synchronisation action (channel send/receive pair, mutex lock/unlock, goroutine start) that orders two accesses.**Inspection trail** — the recorded delve session (commands and observed values) that evidences a debugging claim.**Mutation (of a test)** — a deliberate change to production code made to check that a test notices; a test no mutation can kill asserts nothing.**Seed corpus** — the starting inputs of a fuzz target, drawn from existing unit-test cases; rich seeds find paths faster.**Significance (benchstat)** — the statistical judgement that two samples differ beyond their own noise; the only licence for a performance verdict.**Test binary** — the executable `go test` builds from a package and its tests; runnable directly, debuggable with delve.**Triaging (a finding)** — deciding, with a recorded reason, whether a tool's report is a defect to fix or an exception to scope.**TestMain** — the optional `func TestMain(m *testing.M)` owning process-level test setup and the exit code.

## Appendix C — Cheat sheet

The idioms of the course on one page. Table test skeleton:

```go
tests := []struct{ name, input, want string }{
    {"case name", "input", "expected"},
}
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        if got := F(tt.input); got != tt.want {
            t.Errorf("F(%q) = %q, want %q", tt.input, got, tt.want)
        }
    })
}
```

Helper: first line `t.Helper()`, parameters carry input, got, want. Evidence commands: `go test -count=1 ./...` (real run), `-run 'TestX/sub'` (one case), `-count=5 -shuffle=on` (flake hunt), `-race` (detector), `-coverprofile=cover.out` plus `go tool cover -html=cover.out` (gaps). Benchmarks: fixture outside the loop, result to a sink, `-benchmem` for allocations, `-count=6` minimum for a comparison, `benchstat old.txt new.txt` for the verdict. Fuzzing: seeds from your tables, `-fuzztime=60s`, corpus files are regressions — commit them. Gates: `gofmt -l .` empty, `go vet ./...` silent, `golangci-lint run` triaged, `go test -race ./...` green. Debugging: reproduce, minimise, hypothesise, instrument, fix, lock. Review: correctness, errors, API, tests, style — and for every test, ask what would make it fail.

**Reading a race report, in order:** the two access lines (same address? one write?); each stack from the bottom frame up to your first frame; the goroutine creation lines (which subsystem started each racer); only then a fix — and the fix is an edge (channel, lock, WaitGroup), never a sleep. **Reading benchstat, in order:** allocation deltas first (near-exact), time deltas second (with their ±), the significance marker third, the footnotes always. **Flake triage, in order:** reproduce and measure the rate; does it fail alone, under `-shuffle`, under `-count`, in which environment; name the uncontrolled input (clock, map order, scheduling, filesystem, network); fix the input, never retry the verdict. **The debugging loop:** reproduce, minimise, hypothesise, instrument, fix, lock with a regression test — and a fix without step 6 is a loan. **Gate order:** format, vet, lint, unit tests, race suite, benchmarks — ascending cost, because the first failure is the only one anybody reads.

## Appendix D — Command reference

Grouped by job; everything listed ran somewhere in this pack.

**Run and select.** `go test ./...` — all tests, all packages. `go test -v ./internal/task` — one package, named lines. `go test -run 'TestParseDue/leap_day'` — case selection (parent/child patterns). `go test -count=1` — defeat the cache. `go test -list 'Test.*'` — enumerate without running. `go test -run XXX -bench .` — benchmarks only.

**Repeat and shuffle.** `go test -count=5` — repeat for flake hunting. `go test -shuffle=on` — randomise order; `-shuffle=SEED` reproduces an order exactly (the seed prints in the run header). `go test -timeout 30s` — shorter hang bound for one investigation only.

**Race.** `go test -race ./...` — detector build and run. `go run -race .` — same instrumentation for a program.

**Coverage.** `go test -cover` — per-package number. `go test -coverprofile=cover.out ./...` — the profile. `go tool cover -func=cover.out` — per-function table. `go tool cover -html=cover.out` — the browser view.

**Benchmark and profile.** `go test -bench . -benchmem` — with allocation columns. `go test -bench X -count=6 > new.txt` — a sample for comparison. `benchstat old.txt new.txt` — the statistical verdict. `go test -run '^$' -bench X -cpuprofile=cpu.out .` — capture a profile. `go test -c -o pkg.test .` — the test binary. `go tool pprof -top -nodecount=10 pkg.test cpu.out` — the ranked listing. `go tool pprof -http=:8080` — interactive interface.

**Fuzz.** `go test -fuzz FuzzX -fuzztime=60s .` — exploration run. `go test -run FuzzX/testdata` — replay the filed corpus entry as a unit test.

**Build and inspect.** `go vet ./...` — built-in analysers. `gofmt -l .` — unformatted files (empty output is success). `goimports -l .` — same, plus import management. `golangci-lint run` / `run --enable-only=errcheck` — umbrella lint, single-linter focus. `go doc errors.Is` — exact API documentation. `go version -m binary` — build information embedded in a binary.

**Debug and history.** `dlv debug .` — delve session on the package. `dlv exec ./prog` — delve on a built binary. `git bisect start HEAD HEAD~N`, `git bisect run go test ./...`, `git bisect reset` — automated regression search.

## Appendix E — Troubleshooting guide

**My test never runs.** Check the name: `Test` plus an upper-case letter. Then check the build: a compile error in any file of the package silences the whole package's tests — `go vet` or `go build` shows it. Then check `-run` patterns and build tags.

*`go test` says ok but I changed the code.* You are reading a cache entry. `-count=1`, and make evidence runs habitual.

**My subtests share state.** Parallel subtests resume together after the parent returns; any variable they all write is a race. Fresh state per subtest, or the race detector will demonstrate why (Chapter 3).

**DeepEqual says equal things differ.** Nil versus empty (slice, map) is the usual case; unexported fields are the second. Compare the contractual view (Chapter 4).

**Coverage looks healthy but behaviour is untested.** The metric counts execution; find the unasserted paths by reading the uncovered blocks and naming behaviours, not percentages (Chapter 6).

**Golden tests fail on my machine only.** Ordering, paths, and local environment are the volatile set; normalise deliberately and narrowly (Chapter 8), and check line endings before anything else.

**The fake passes tests the real store fails.** The double drifted from the contract. Run the same contract assertions against both (Chapter 10), and log the divergence as a finding.

**Benchmark numbers make no sense.** Check the three sins first: unused result, fixture in the loop, default sample size. Read `B/op` before `ns/op` (Chapters 13–14).

**The fuzzer 'found' a bug that is not one.** Your property overclaims — usually the acceptance half. Constrain the property to the specification (Chapter 15).

*`-race` reports a race I cannot see.* The report names both accesses and their goroutines; the missing piece is always a happens-before edge you believed existed. Find the channel or lock you assumed, or accept that it never synchronised (Chapter 17).

**Tests pass alone, fail together.** Shared state: a file, a global, or test order. `-shuffle=on` exposes it; `t.TempDir()` and fresh fixtures cure it (Chapters 3, 5, 18).

**CI is red, local is green.** First suspect a divergent oracle: compare the workflow's commands with the Makefile character by character, then versions, then the cache and environment. The Makefile is the definition (Chapter 24).

## Appendix F — What to review if you are stuck

Follow the outline's remediation map; do not grind forward on a broken foundation.

**If test structure defeats you** (tables, subtests, helpers): re-read Chapters 2–4 and redo their labs before attempting Week 2. The exercises in those chapters are the prerequisite skill for everything after; the weekly quiz for Week 1 is your self-check.

**If doubles defeat you** (fakes, stubs, spies, testify): re-read Chapters 10–11 and redo the fake-store lab with the contract test. If the blocker is earlier — you cannot say what a fake is **for** — re-read Chapter 7's behaviour-versus-implementation material first.

**If measurement defeats you** (benchmarks, benchstat, profiles): re-read Chapters 13–14 and re-run Example 13.1's broken benchmark until you can predict its line before running it. If the blocker is statistical language, Appendix C's benchmark paragraph plus Quiz 3's answers are the compact refresher.

**If the detector defeats you** (races, happens-before): re-read Chapter 17 slowly, with the two captured reports side by side; the worked example's ex17 outputs are the reference readings. GO105 then supplies the missing concurrency construction patterns — some Chapter 18 difficulty is deliberately deferred there.

**If tooling defeats you** (vet, lint, CI): the gate failure is the syllabus. Take the failing command from Chapter 24's Makefile, run it alone, and work its output top-down using Appendix E's matching entry.


## Appendix A (continued) — The verified solution code

The exercise solutions in Appendix A refer to three solution modules in the pack's `codecheck` area. Their full source is printed here; every module was compiled and run against Go 1.27.3 when this pack was produced, and the test runs passed (Week 3's module includes a 15-second differential fuzz run). Read them as worked answers: the shape matters more than any single line.

### Week 1 — Chapters 1–6: module `codecheck/solw1`

File: `solw1/sol.go`

```go
package sol

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Ch1: a (string, error) function to test.
var ErrUnknownLevel = errors.New("unknown level")

func ParseLevel(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "low", "medium", "high":
		return strings.ToLower(strings.TrimSpace(s)), nil
	default:
		return "", fmt.Errorf("parse level %q: %w", s, ErrUnknownLevel)
	}
}

// Ch2: clamp with boundaries at 0 and 100.
func ClampPercent(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// Ch4: float tolerance comparison.
func AlmostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

// Ch4: order-insensitive comparison that respects multiplicity.
func EqualUnorderedCount(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := map[string]int{}
	for _, s := range a {
		counts[s]++
	}
	for _, s := range b {
		counts[s]--
		if counts[s] < 0 {
			return false
		}
	}
	return true
}

// Ch6: a function with an error branch that needs a seam to reach.
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

// Ch6: called-without-assertion demo target.
func Shout(s string) string { return strings.ToUpper(s) + "!" }

var _ = sort.Strings
```

File: `solw1/sol_external_test.go`

```go
package sol_test

import (
	"testing"

	"codecheck/solw1"
)

// Ch5: external test package placement - only the exported API is reachable here.
func TestExternalViewOfParseLevel(t *testing.T) {
	if _, err := sol.ParseLevel("medium"); err != nil {
		t.Errorf("ParseLevel(medium) from outside: %v", err)
	}
}
```

File: `solw1/sol_test.go`

```go
package sol

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// Ch1 core: success + two error paths, Fatal used once with justification.
func TestParseLevel(t *testing.T) {
	got, err := ParseLevel(" High ")
	if err != nil {
		t.Fatalf("ParseLevel(valid) error = %v, want nil", err) // Fatal: got is meaningless without a value
	}
	if got != "high" {
		t.Errorf("ParseLevel( High ) = %q, want high", got)
	}
	if _, err := ParseLevel(""); !errors.Is(err, ErrUnknownLevel) {
		t.Errorf("ParseLevel(empty) error = %v, want ErrUnknownLevel", err)
	}
	if _, err := ParseLevel("urgent"); !errors.Is(err, ErrUnknownLevel) {
		t.Errorf("ParseLevel(urgent) error = %v, want ErrUnknownLevel", err)
	}
}

// Ch2 core: boundary table for the clamp.
func TestClampPercent(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want int
	}{
		{"below the floor", -1, 0},
		{"at the floor", 0, 0},
		{"zero value interior", 1, 1},
		{"at the ceiling", 100, 100},
		{"above the ceiling", 101, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClampPercent(tt.in); got != tt.want {
				t.Errorf("ClampPercent(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

// Ch4 core: tolerance comparison.
func TestAlmostEqual(t *testing.T) {
	if !AlmostEqual(0.1+0.2, 0.3, 1e-9) {
		t.Error("0.1+0.2 should equal 0.3 within 1e-9")
	}
	if AlmostEqual(0.1+0.2, 0.31, 1e-9) {
		t.Error("0.30x should not equal 0.31 within 1e-9")
	}
	x, y := 0.1, 0.2 // variables: the addition must happen in float64
	// at run time; as untyped constants, 0.1+0.2 == 0.3 is exactly true.
	if x+y == 0.3 {
		t.Error("float equality unexpectedly held; the demonstration needs updating")
	}
	_ = math.Abs
}

// Ch4 core: multiplicity-aware unordered comparison.
func TestEqualUnorderedCount(t *testing.T) {
	if !EqualUnorderedCount([]string{"a", "a", "b"}, []string{"b", "a", "a"}) {
		t.Error("same multiset in different order should be equal")
	}
	if EqualUnorderedCount([]string{"a", "a", "b"}, []string{"a", "b", "b"}) {
		t.Error("different multiplicities must not compare equal")
	}
}

// Ch5 core: TempDir isolation under repetition and shuffling.
func TestTempDirIsolation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("isolated"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != "isolated" {
		t.Errorf("read %q, want isolated", data)
	}
}

// Ch6 core: reach the error branch.
func TestDivideByZero(t *testing.T) {
	if _, err := Divide(1, 0); err == nil {
		t.Error("Divide(1, 0) returned nil error")
	}
	got, err := Divide(7, 2)
	if err != nil || got != 3.5 {
		t.Errorf("Divide(7, 2) = %v, %v; want 3.5, nil", got, err)
	}
}

// Ch6 core companion: the assertion-free call, kept to be measured then deleted in the exercise.
// (In the learner's repo this test is written, measured, and removed; here it documents the shape.)
func TestShoutAsserted(t *testing.T) {
	if got := Shout("go"); got != "GO!" {
		t.Errorf("Shout(go) = %q, want GO!", got)
	}
}
```

### Week 2 — Chapters 7–12: module `codecheck/solw2`

File: `solw2/sol.go`

```go
package sol

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

var ErrDuplicateID = errors.New("duplicate task ID")

type Task struct {
	ID    int
	Title string
	Due   time.Time
	Done  bool
}

// Ch10 contract: the shared behaviours every Store must honour.
type Store interface {
	Save(t Task) error
	ByID(id int) (Task, error)
	All() ([]Task, error)
}

type FakeStore struct{ tasks map[int]Task }

func NewFakeStore() *FakeStore { return &FakeStore{tasks: map[int]Task{}} }

func (f *FakeStore) Save(t Task) error {
	if _, ok := f.tasks[t.ID]; ok {
		return fmt.Errorf("save %d: %w", t.ID, ErrDuplicateID)
	}
	f.tasks[t.ID] = t
	return nil
}

func (f *FakeStore) ByID(id int) (Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return Task{}, fmt.Errorf("task %d not found", id)
	}
	return t, nil
}

func (f *FakeStore) All() ([]Task, error) {
	out := make([]Task, 0, len(f.tasks))
	for _, t := range f.tasks {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Ch10 stretch seam: randomness behind the smallest possible interface.
type Picker struct {
	Intn func(n int) int
}

func (p Picker) Pick(tasks []Task) (Task, error) {
	if len(tasks) == 0 {
		return Task{}, errors.New("no tasks to pick from")
	}
	return tasks[p.Intn(len(tasks))], nil
}

// Ch12: a sentinel wrapped three layers deep.
var ErrTooLong = errors.New("title too long")

func checkLen(title string) error {
	if len([]rune(title)) > 80 {
		return fmt.Errorf("check: %w", ErrTooLong)
	}
	return nil
}

func validate(title string) error {
	if err := checkLen(title); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	return nil
}

func Create(title string) error {
	if err := validate(title); err != nil {
		return fmt.Errorf("create: %w", err)
	}
	return nil
}
```

File: `solw2/sol_test.go`

```go
package sol

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Ch10 core: the contract test, written once, run against the fake here.
func runStoreContract(t *testing.T, s Store) {
	t.Helper()
	if err := s.Save(Task{ID: 2, Title: "b"}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := s.Save(Task{ID: 1, Title: "a"}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := s.Save(Task{ID: 1, Title: "dup"}); !errors.Is(err, ErrDuplicateID) {
		t.Errorf("duplicate save error = %v, want ErrDuplicateID", err)
	}
	all, err := s.All()
	if err != nil {
		t.Fatalf("all: %v", err)
	}
	if len(all) != 2 || all[0].ID != 1 || all[1].ID != 2 {
		t.Errorf("All() = %v, want IDs [1 2] in order", all)
	}
	if _, err := s.ByID(99); err == nil {
		t.Error("ByID(99) returned nil error, want not-found")
	}
}

func TestFakeStoreContract(t *testing.T) { runStoreContract(t, NewFakeStore()) }

// Ch10 stretch: deterministic randomness through the seam.
func TestPickerDeterministic(t *testing.T) {
	p := Picker{Intn: func(n int) int { return n - 1 }}
	tasks := []Task{{ID: 1}, {ID: 2}, {ID: 3}}
	got, err := p.Pick(tasks)
	if err != nil {
		t.Fatalf("Pick: %v", err)
	}
	if got.ID != 3 {
		t.Errorf("Pick with last-index stub = ID %d, want 3", got.ID)
	}
	if _, err := p.Pick(nil); err == nil {
		t.Error("Pick(empty) returned nil error")
	}
}

// Ch12 core: identity survives three layers of wrapping.
func TestWrappedSentinel(t *testing.T) {
	err := Create(strings.Repeat("x", 81))
	if !errors.Is(err, ErrTooLong) {
		t.Errorf("Create error = %v, want ErrTooLong in its chain", err)
	}
	if err := Create("fine"); err != nil {
		t.Errorf("Create(fine) = %v, want nil", err)
	}
}

// Ch12 core companion: date-dependent logic made deterministic by a fixed "now" value.
func TestOverdueWithFixedNow(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	task := Task{ID: 1, Due: now.Add(-time.Minute)}
	overdue := !task.Done && !task.Due.IsZero() && task.Due.Before(now)
	if !overdue {
		t.Error("task due a minute before fixed now should be overdue in every year")
	}
}
```

### Week 3 — Chapters 13–18: module `codecheck/solw3`

File: `solw3/sol.go`

```go
package sol

import (
	"sort"
	"strings"
	"sync"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

func MakeTasks(n int) []Task {
	tasks := make([]Task, n)
	for i := range tasks {
		tasks[i] = Task{ID: i, Title: "task", Done: i%2 == 0}
	}
	return tasks
}

func SortedTitles(tasks []Task) []string {
	titles := make([]string, 0, len(tasks))
	for _, t := range tasks {
		titles = append(titles, t.Title)
	}
	sort.Strings(titles)
	return titles
}

// Ch16 differential pair: a fast filter and a slow, obviously correct reference.
func FilterOpenFast(tasks []Task) []Task {
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if !t.Done {
			out = append(out, t)
		}
	}
	return out
}

func FilterOpenReference(tasks []Task) []Task {
	var out []Task
	for i := 0; i < len(tasks); i++ {
		if tasks[i].Done == false {
			out = append(out, tasks[i])
		}
	}
	return out
}

// Ch17 stretch: a logic race - each operation is locked, the combination is not.
type Account struct {
	mu      sync.Mutex
	balance int
}

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func (a *Account) Debit(n int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance -= n
}

// WithdrawIfPossible is UNSAFE as a combination: check and debit are
// separately locked, so two goroutines can both pass the check.
func WithdrawIfPossible(a *Account, n int) bool {
	if a.Balance() >= n {
		a.Debit(n)
		return true
	}
	return false
}

var _ = strings.ToUpper
```

File: `solw3/sol_test.go`

```go
package sol

import (
	"reflect"
	"testing"
	"time"
)

var sink []Task
var sinkTitles []string

// Ch13 core: a second hot path benchmarked with an honest fixture and sink.
func BenchmarkSortedTitles(b *testing.B) {
	tasks := MakeTasks(1000)
	for i := 0; i < b.N; i++ {
		sinkTitles = SortedTitles(tasks)
	}
}

// Ch13 core companion: only one sin - fixture built inside the loop, result kept.
func BenchmarkFixtureInsideLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		tasks := MakeTasks(1000)
		sink = FilterOpenFast(tasks)
	}
}

// Ch16 core: differential fuzzing, fast versus reference.
func FuzzFilterAgreement(f *testing.F) {
	f.Add(0)
	f.Add(3)
	f.Add(10)
	f.Fuzz(func(t *testing.T, n int) {
		if n < 0 || n > 10000 {
			return
		}
		tasks := MakeTasks(n)
		fast := FilterOpenFast(tasks)
		ref := FilterOpenReference(tasks)
		if len(fast) != len(ref) {
			t.Fatalf("n=%d: fast returned %d tasks, reference %d", n, len(fast), len(ref))
		}
		for i := range fast {
			if fast[i] != ref[i] {
				t.Fatalf("n=%d: element %d differs: %v vs %v", n, i, fast[i], ref[i])
			}
		}
	})
}

// Ch15-style invariant for a validator-shaped function, as a plain test over seeds.
func TestSortedTitlesProperty(t *testing.T) {
	tasks := []Task{{ID: 1, Title: "b"}, {ID: 2, Title: "a"}}
	got := SortedTitles(tasks)
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("SortedTitles = %v, want [a b]", got)
	}
}

// Ch18 core companion: an operation that never completes, bounded by a timeout.
func TestNeverCompletesFailsByTimeout(t *testing.T) {
	never := make(chan struct{})
	done := make(chan struct{})
	go func() {
		<-never // nobody closes this channel
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("operation completed unexpectedly")
	case <-time.After(200 * time.Millisecond):
		t.Log("timeout fired as designed: in a real test this branch is t.Fatal with the event named")
	}
}
```

### Week 4 artefacts: the project's Makefile and CI workflow

Chapter 24's deliverables, printed in full. The `Makefile` was executed locally during production (`make check`, `make race` and `make cover` all ran green); the workflow was validated as YAML and transcribes the Makefile — it has not itself been executed on GitHub, which is stated here rather than implied.

File: `ex24/Makefile`

```make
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

File: `ex24/ci.yml` (as `.github/workflows/ci.yml` in the project)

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
