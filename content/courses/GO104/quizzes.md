// GO104 weekly checkpoint quizzes with answers and explanations.
## Weekly checkpoint quizzes

Each quiz is closed-book, about 20 minutes, and counts toward the quizzes component (15% of the course grade, shared across the four checkpoints). Answer every question before reading the key; the explanations are the teaching. Sit each quiz at the end of its week, in one sitting, with the pack closed and the terminal closed too — several questions ask what a command **would** print, and answering from the mental model rather than the machine is the skill being measured. Score yourself strictly against the key: for the multi-part questions, a partially right answer that misses the limiting case (the endpoint, the nil case, the assumption) is the specific gap the corresponding chapter's lab repairs, and Appendix F maps each quiz's territory to its chapters. A score below six of eight on any question set is the course's signal to remediate that week before the next one begins, using the review map rather than re-reading at random.

### Quiz 1 — Week 1: Foundations (Chapters 1–6)

1. A test function is named `TestparseDue` and never appears in `-v` output. Why?
2. In one test you check that a file loaded, and in another you check five independent table expectations. Which failure call — `Error` or `Fatal` — belongs in each, and why?
3. Your suite prints `(cached)` after you changed a fixture file on disk. What happened, and what flag makes the run evidence?
4. A subtest name is `leap day in common year`. Write the `-run` pattern that selects exactly it under `TestParseDueSubtests`.
5. `reflect.DeepEqual` reports two slices unequal although both print as `[]`. Give the most likely reason.
6. Your `TestMain` calls `m.Run()` and returns without `os.Exit`. What does CI report when a test fails, and why?
7. A function's coverage is 88.9% yet an entire classification it can return is untested. Reconcile the two facts in one sentence.
8. Where do fixture files belong so the go tool ignores them, and what is that directory called?

#### Quiz 1 — Answers

1. Test discovery requires an upper-case letter (or digit) immediately after `Test`. `TestparseDue` is silently never run — the failure mode Session 1's count-reconciliation habit exists to catch.
2. `Fatal` for the file load: everything after it depends on the fixture, so continuing produces noise. `Error` for the table expectations: each is independent, and you want every broken case reported in one run.
3. The go tool served a cached result; the cache did not observe your fixture change. Use `-count=1` to force real execution.
4. `-run 'TestParseDueSubtests/leap_day_in_common_year'` — spaces are sanitised to underscores, and the pattern's two levels match parent and subtest.
5. One slice is nil and the other is empty but non-nil; `DeepEqual` distinguishes a nil header from a zero-length allocation although `%v` prints both as `[]`.
6. Green. Without `os.Exit(m.Run())`, the process exits with code 0 regardless of the test outcome. It is the most dangerous line in Chapter 5.
7. Coverage counts executed **statements** averaged across the function; one unexecuted branch among many statements can hide an entire untested behaviour — which is why the gap analysis names behaviours, not percentages.
8. `testdata/` — the go tool ignores any directory with that name, making it the standard home for fixtures, goldens, and corpora.

### Quiz 2 — Week 2: Design and doubles (Chapters 7–12)

1. A test breaks when a private helper is renamed, although no behaviour changed. Which principle from Chapter 7 did it violate?
2. Classify: a double that returns canned answers; a double that is a working in-memory implementation; a double that records its calls.
3. When is interaction verification (asserting on calls) justified, and when is it abuse? Give one example of each.
4. In testify, what is the semantic difference between `assert` and `require`, stated in Chapter 1's vocabulary?
5. A golden test fails after you changed nothing but the date. Name the mechanism you should add and the set it must define.
6. A test checks that an error occurred using only `err != nil`. State two stronger assertions available and when each applies.
7. A teammate proposes retrying a flaky test in CI until it passes. Give the professional response in two sentences.
8. Your suite must pass with the project's data directory unreadable. Which two seams make that possible?

#### Quiz 2 — Answers

1. It tested implementation, not behaviour. Behaviour tests state contracts (inputs, observable outcomes) and survive internal rearrangement; this one coupled itself to mechanism.
2. Stub; fake; spy. (A dummy is passed but never used; a mock declares expectations in advance and verifies them itself.)
3. Justified for a pure side effect with no inspectable state — a notifier being called with the right task. Abuse for a stateful collaborator whose state you can inspect — assert on the store's contents, not on `Save` call counts.
4. `assert` has `Error` semantics (record and continue); `require` has `Fatal` semantics (record and abort). Choose per line: abort when continuing is meaningless or would panic.
5. A normaliser that rewrites volatile content (timestamps, paths, ordering) to stable placeholders before comparison. Its volatile set must be explicit and narrow, because everything normalised is an assertion deleted.
6. `errors.Is` against the sentinel, when callers branch on identity through wrapping; `errors.As` against the typed error, when callers need its fields. Message comparison is not the third option — it couples the test to wording.
7. Never: a retry converts a defect signal into a delay and teaches the team to ignore red builds. Diagnose the hidden uncontrolled input and fix it, or quarantine the test with a reason, an owner, and a log entry.
8. The `Store` seam with a hand-written fake, and the `Clock` seam with a fixed stub — no test touches the real disk or the real wall clock.

### Quiz 3 — Week 3: Measurement and robustness (Chapters 13–18)

1. A benchmark reports 3 ns/op for a function you know allocates a slice. What almost certainly happened, and what is the countermeasure's name?
2. Which two columns of a benchmark line are near-exact counts, and why does that make them the most trustworthy?
3. `benchstat` reports a difference as not significant. State two legitimate conclusions you may write in `BENCH.md` — and one you may not.
4. A fuzz target asserts that every input the parser accepts must round-trip, and that every input matching a pattern must be accepted. The run fails instantly on a seed. Which half of the property is suspect, and why?
5. The fuzzer writes a file under `testdata/fuzz`. What is that file, and what two artefacts together pin the regression permanently?
6. A program passes `go test -race`. State precisely what has been established, and name two defect classes not excluded.
7. A test launches work, sleeps 100 ms, then asserts on the result. It fails one run in twenty. Diagnose it in one sentence and name the fix's shape.
8. Why does `t.Parallel` in a subtest not begin executing until the parent test function returns?

#### Quiz 3 — Answers

1. The compiler optimised the measured work away because its result was unused. Assign results to a package-level sink variable.
2. `B/op` and `allocs/op`: allocations are discrete events counted exactly, insensitive to the CPU noise that makes `ns/op` wander between runs.
3. Legitimate: 'no measurable difference under these conditions', and 'the allocation delta is real although the time delta is inconclusive'. Illegitimate: 'the implementations are equally fast' — absence of evidence stated as evidence of equality, without the uncertainty.
4. The acceptance half. Rejection is always acceptable to a parser; a property may constrain accepted inputs (round-trip), but demanding acceptance of a class the specification may refuse makes the target fail on legal behaviour.
5. It is the failing input, filed as a deterministic regression case that plain `go test` replays. Together with a named unit test for the input family — corpus entry for the machine, unit test for the humans — it pins the regression.
6. Established: the executions that ran contained no data race on the paths they exercised. Not excluded: races on unexecuted interleavings or inputs, and logic-level races (plus deadlocks, which the detector does not address).
7. It synchronises on a duration instead of an event, so it asserts something about machine speed rather than about the code. Fix: deliver the result on a channel (or complete a WaitGroup) and await the event, with a generous timeout used only as a failure bound.
8. That pause is `t.Parallel`'s defined semantics for subtests: parallel subtests resume together after the parent returns, which is what makes loop-created subtests safe to construct.

### Quiz 4 — Week 4: Gates, debugging, review (Chapters 19–24)

1. `gofmt -l .` prints one filename in CI. State the verdict and the only acceptable fix.
2. A struct tag reads `json:due` without quotes. What does `go vet` call it, and what is the production consequence if it ships?
3. Your project's `.golangci.yml` disables `errcheck` entirely after it reports 40 findings. Which rule of Chapter 20 does this break, and what is the compliant alternative?
4. State the debugging loop's six steps in order. Which step is violated by changing code when a bug is first reported?
5. `git bisect run go test ./...` converges on a commit, but the suite also failed at the 'good' endpoint for an unrelated reason. What has the search actually established?
6. Under `dlv exec`, a local variable reports as unavailable. Name the build flags that address it and explain why they are needed.
7. A review comment says: 'nit: rename this variable'. The same comment has appeared on three consecutive reviews. What does Chapter 23 say the third occurrence actually is?
8. The CI workflow and the `Makefile` disagree about how tests are run. Name the defect and its remedy in one sentence.

#### Quiz 4 — Answers

1. The format gate fails. The only fix is to run the formatter (`gofmt`/`goimports`) — never to debate or hand-match the style.
2. A malformed (unparseable) struct tag. The field serialises under its default name instead of `due`, so the API quietly emits the wrong field name across every consumer.
3. The exclusion discipline: blanket disables are forbidden. Compliant form: fix the genuine findings, and record any remaining exclusions scoped (one linter, one path or line) with a written reason.
4. Reproduce, minimise, hypothesise, instrument, fix, lock with a regression test. Changing code on first report violates step 1 — without a reliable reproduction, no later fix can be verified.
5. Nothing trustworthy: bisect assumes the oracle is green at the good endpoint. With that assumption broken, the search converges confidently onto a meaningless commit; verify both endpoints first.
6. `-gcflags='all=-N -l'` — disable optimisation and inlining — because an optimised build may eliminate or relocate the variables the debugger is asked to show.
7. A tooling change request, not a comment: recurring style findings belong in the formatter/linter configuration, and human review comments should be spent where tools cannot go.
8. A divergent oracle — two definitions of the gate that can disagree and destroy trust in both. Remedy: one definition (the Makefile) which the workflow transcribes exactly.
