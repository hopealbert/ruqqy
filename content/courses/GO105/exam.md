## Final exam

**Weight: 30% of the course grade. Theory 40% of the exam, practical 60%.** Taken in the assessment window after Session 24. Pass mark for the course overall: 70%. This specimen is complete — paper, marking scheme, and the practical's specimen code descriptions — so that the real sitting holds no surprises of format, only of content.

### Part A — Theory (40 marks, 45 minutes)

**A1 (8 marks).** Draw and label the GMP model for a program with 3 Ps and 5 runnable goroutines. Mark where a sixth goroutine, newly created, is queued, and describe what an idle P does next and in what order it looks for work.

**A2 (8 marks).** Two goroutines execute `x++` on a shared `int` with no synchronisation. (a) State the formal name of the defect and its three conditions. (b) The program prints the correct total in 9 runs out of 10. Explain why those 9 runs do not rehabilitate it. (c) Name two different happens-before edges that would each fix it, and the mechanism that builds each.

**A3 (8 marks).** State the closing rules for channels as three laws. For each law, name the runtime behaviour (panic, block, or silent wrongness) that punishes its violation, or the chapter mechanism that replaces the temptation.

**A4 (8 marks).** A function stores its caller's context in a struct field, reads a tenant ID from a context value keyed by the string `"tenant"`, and derives a fresh context from `Background` "to be safe from cancellation". Identify all three violations and correct each in one line.

**A5 (8 marks).** A program hangs: goroutines G1 and G2 are parked acquiring locks L2 and L1 respectively, each already holding the other lock; G3 continues serving health checks. (a) Classify this deadlock and explain the runtime's silence. (b) Which Coffman condition does a global lock-order rule break? (c) Your first diagnostic action, and the two stack states you expect to find.

### Part B — Practical (60 marks, 90 minutes, at a machine)

You are given a working but limited program: a serial log-processing pipeline (generate → parse → count) over generated input, with tests, plus a second program, `legacy`, containing two planted defects.

**B1 (25 marks).** Parallelise the pipeline: fan the parse stage out to a width you choose and defend; add context-based cancellation so a caller can stop the pipeline mid-stream with no goroutine surviving (proved by a leak test you add); preserve exact output equality with the serial version across `-count=20`.

**B2 (20 marks).** In `legacy`: find and fix the planted data race. Your fix must name the happens-before edge it builds. The race detector must be silent at `-race -count=20`.

**B3 (15 marks).** In `legacy`: find and fix the planted goroutine leak. Identify it from a goroutine-count delta and a profile excerpt (include both in your submission), fix it at its design cause, and add the regression test that would have caught it.

### Marking scheme

**Part A.** A1: model complete with run queues (4), new-goroutine placement (2), idle-P search order — global queue, netpoller, steal (2). A2: (a) data race + conditions (3); (b) the model voids guarantees regardless of observed outputs (3); (c) any two of channel send/receive, Lock/Unlock, Done/Wait, Once, atomics (2). A3: sender closes / no send after close / receivers drain-then-zero, each with its consequence (panic on send-after-close and double-close; wedge or spin for the receiver-side violations) (8, proportional). A4: stored lifetime, string key, secession — corrected to per-method parameter, unexported typed key, derive from the passed context (8, proportional). A5: (a) partial deadlock, detector sees total deadlock only (3); (b) circular wait (2); (c) all-goroutine dump, `sem lock` states on the two workers (3).

**Part B.** B1: correct fan-out with WaitGroup-closer (8); cancellation honoured at every send (7); leak test present and passing (5); output equality maintained (5). B2: race correctly localised (6); fix builds a named edge rather than sprinkling locks (8); detector silent under stress (6). B3: count delta demonstrated (4); profile evidence identifies the blocked goroutine and its wait (4); design-level fix (4); regression test effective in both directions (3).

**Grade boundaries within the exam:** the exam contributes 30% at the course weights in the syllabus; the course pass mark is 70% overall with the rubric dimensions of the Project part applied to Part B (correctness and tests weighted heaviest). Below standard: Appendix F maps each exam topic to its chapter for targeted remediation and one re-sit per component.
