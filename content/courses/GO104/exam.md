// GO104 final exam with marking scheme.
## Final exam

The exam carries 30% of the course grade: theory 40% of the exam, practical 60%. Time: one session (about 2 hours) for the practical, 45 minutes for the theory. All tools from the course are permitted in the practical. Pass mark for the course overall is 70%.

### Part A — Theory (40% of the exam)

Answer all five. Each is marked out of 8.

**A1. Test design.** A colleague proposes testing a pricing function by mocking its two collaborators and asserting the exact sequence of calls. Set out the case for and against, name the alternative you would implement first, and state the condition under which the colleague's approach becomes the right one.

**A2. The race detector.** State precisely what a clean `go test -race` run establishes. Then describe a program that passes `-race` and is still wrong in two different ways, one concurrency-related and one not.

**A3. Reading benchstat.** You are given a `benchstat` comparison in which the time delta is −12% ± 9% (significant) and the allocation delta is 0%. Write the verdict you would place in `BENCH.md`, including what decision the data does and does not support.

**A4. Tool limits.** For each of `go vet`, `errcheck`, and coverage, state one defect class it catches and one it structurally cannot. Conclude with the implication for a quality gate that consists of only these three.

**A5. A debugging narrative.** A service intermittently returns the wrong customer's data under load, never in development. Walk the debugging loop of Chapter 21 over this symptom: what you would reproduce and how, what you would minimise, two hypotheses in order, and the instrumentation each demands. End by naming the chapter in this course whose tools you expect to deliver the verdict, and why.

#### Model outline — Question A2 (for post-exam review)

A full-marks A2 reads approximately thus. **What a clean run establishes:** in every execution the suite actually performed, the detector observed no pair of concurrent, unsynchronised accesses to the same location with at least one write — a statement about executions, paths and interleavings that occurred, not about the program in general. **Still wrong, concurrency:** a logic race — two goroutines performing individually-locked check-then-act sequences on a shared account, so both checks pass against one balance (Chapter 17's worked example); memory-safe, detector-clean, wrong. Or a race on a path the suite never drives concurrently, or a deadlock, which the detector does not address at all. **Still wrong, not concurrency:** any ordinary logic error — a boundary mistake in the parser — which `-race` is silent about by construction, since the detector inspects memory ordering, not meaning. The outline's discipline is the marking scheme's: principle stated precisely, limiting cases named, no claim stronger than the instrument.

### Part B — Practical (60% of the exam)

You are given a small, unfamiliar package, `examkit`, containing a log-line parser and a concurrent line counter, with two latent bugs: one logic bug (a boundary error in the parser) and one concurrency bug (an unsynchronised counter). The package compiles; its existing tests are happy-path only.

1. Write tests that expose **both** bugs — behaviour tests for the parser's contract at its boundaries, and a test that drives the counter concurrently. The race must be demonstrated with the race detector. (15 marks)
2. Debug the logic bug with delve: produce the inspection trail (breakpoints, values) that locates the divergence. (10 marks)
3. Fix both bugs at their root causes. (10 marks)
4. Add a fuzz target for the parser expressing at least two specification properties, run it for the allotted time, and pin any finding as a regression (or record a clean run with its statistics). (10 marks)
5. Leave the suite green under `go test -race -count=3 -shuffle=on ./...`, with `gofmt` and `go vet` clean, and write a half-page report: what each bug was, what exposed it, and what in the original test suite let both survive. (15 marks)

### Marking scheme

**Theory.** Each question: 3 marks for the precise statement of the governing principle from the course; 3 for correct application to the scenario (including the limiting case or counter-example where the question asks for one); 2 for the conclusion a practitioner could act on. Answers that recite without applying score at most 3 of 8.

**Practical.** Marks as itemised. Bug exposure is marked on the tests' discriminating power (would they fail on the buggy code and pass on a correct one?) — a test that passes on both earns nothing for that item. The delve item requires the trail artefact, not merely a fixed bug. The fuzz item requires properties derived from the specification; a target asserting only 'does not panic' earns at most half the item. The report is marked for accuracy of causal claims.

**Grade boundaries and remediation.** The exam's contribution follows the programme weights. A learner whose course total falls below 70% remediates the weakest rubric dimension using Appendix F's review map, then resubmits the project or resits the practical component that failed; quiz shortfalls are remediated by the corresponding week's exercises, not by re-sitting quizzes alone.
