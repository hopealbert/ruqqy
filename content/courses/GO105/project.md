## Course project: taskcore — the concurrency core

**Weight: 35% of the course grade.** Studios: Sessions 23–24. The Semester 1 running project is the task manager with a link-shortener module; its Block 3 milestone, delivered jointly with GO106, is a REST service with concurrent request handling. GO106 owns the HTTP layer. You own everything concurrent underneath it.

### What you build

A standalone Go module named `taskcore` — no HTTP anywhere in it; that boundary is deliberate and is itself assessed — providing:

+ **A concurrent store** for tasks and short links, safe for simultaneous use by many goroutines. You choose the protection design — mutex-guarded, channel-owned, or a justified hybrid — and defend the choice in writing against Chapter 10's framework, including the measurement that would change your mind.
+ **A background bulk importer** on a bounded worker pool: it reads task/link files, validates and checksums each record in parallel, and reports per-record results — with fail-fast semantics (Chapter 18): the first invalid file aborts the import, cancels all in-flight work via context, and reports the cause with file and line.
+ **A clean lifecycle**: any long-lived component you create offers start/stop semantics where stop provably leaves zero goroutines running, demonstrated by an automated leak test in the suite.
+ **An evidence pack**: the full test suite passing `go test -race -count=10`; benchmarks of the store under read-heavy and write-heavy contention, machine named; a README containing the ownership audit (every channel, its owner; every shared variable, its guard), the shutdown design (every goroutine, its exit), and the design rationale.

### Acceptance criteria

- All four components present and working; the module builds with `go build ./...` and is `gofmt`- and `go vet`-clean.
- Zero race-detector findings across the suite at `-count=10`.
- The leak test passes on the submission **and fails when a leak is deliberately reintroduced** — both runs demonstrated in the evidence pack.
- Import of a 10,000-record file completes through the pool with correct per-record accounting (imported + rejected = 10,000, no silent loss).
- No `time.Sleep` used as synchronisation anywhere in the submission (`grep`-checked; simulated work and settle polls inside leak checks must be commented as such).
- No `net/http` import anywhere in the module.

### Reference solution outline

The pack's verified reference implementation is reproduced in Chapters 23–24: an `RWMutex`-guarded store (design argued in its own doc comment), a bounded `errgroup` importer with `SetLimit`, checksums via SHA-256, and a suite containing a concurrent-access test, an exact-accounting test, a fail-fast test and a goroutine-delta leak test, plus read/write benchmarks. Your submission is **not** marked for resemblance to it: a channel-owned store or a hand-rolled importer earns full marks when its audits, evidence and rationale meet the same standard. It is marked against the criteria above and the rubric below.

### Rubric (project, 35%)


| **Correctness** | Behaviour matches the brief under repeated and stressed runs — accounting reconciles at 10,000 records; fail-fast aborts with the true first cause. |
| --- | --- |
| **Code quality** | Idiomatic structure; ownership visible in signatures; no unused machinery; the HTTP boundary uncrossed. |
| **Tests** | Deterministic, channel-synchronised, run under `-race -count`; leak test present and demonstrated in both directions. |
| **Error handling** | First error propagates and cancels the group; causes preserved (`WithCancelCause` where apt); no swallowed failures in summaries. |
| **Documentation** | Ownership audit and shutdown design complete and accurate; rationale argues choices against the framework; benchmarks name their machine. |
| **Design** | Channels-versus-mutex choices justified by the framework and the measurements, not by habit; pool width defended from a sweep. |


Below 70% overall: remediation via Appendix F against the failed criteria, with one re-submission.
