// GO102 — Final exam (theory + practical) with marking scheme.
// Exam weight: 30% of the course grade. Theory 40% of the exam mark;
// practical 60%. Pass mark for the course overall: 70%.

## Final exam

**Weight: 30% of the course grade — theory 40% of the exam mark, practical 60%. Time: theory 60 minutes (closed book); practical 120 minutes (supervised, your own machine, handbook permitted — it is a project deliverable, and using it well is a skill being examined). Unseen material throughout: the practical uses fresh faults, a fresh log and a fresh payload.**

### Part 1 — Theory (40 marks)

Answer all questions. Marks per question in brackets.

+ (3) Draw the four-layer Internet model. For each layer give: its unit of data, its addressing scheme, and one protocol. Then state which layer owns each of these failures: (i) `NXDOMAIN`; (ii) `Connection refused`; (iii) a `500` response. [Sessions 14, 16, 18]
+ (3) A commit's hash changed although only its message was edited. Explain, from the object model, why the hash **had** to change, and name two downstream consequences for collaborators if that commit was already shared. [Session 7]
+ (4) Define **safe** and **idempotent**. A payments API exposes `POST /charge` and a client library auto-retries on timeout. Explain the hazard in terms of the definitions, and name the industry mechanism that mitigates it without changing the method. [Session 19]
+ (4) `Cache-Control` triage. For each response, state what a shared cache may do: (a) `public, max-age=300`; (b) `no-cache` with an ETag; (c) `no-store`; (d) `private, max-age=300` on an account page. Which of the four is dangerous if misapplied to personalised content, and why? [Session 21]
+ (4) A colleague says: "We moved the API to a new IP yesterday; DNS is still propagating for some users." Correct the explanation (no marks for the word "propagation" used approvingly): what are those users actually waiting for, what should the team have done 24 hours earlier, and which `dig` observation would prove your account? [Session 16]
+ (4) TLS verification fails with "no alternative certificate subject name matches target host name" for `www.example.com` while `example.com` works. Give the two likely certificate configurations behind the split, the inspection command that distinguishes them, and what part of the certificate you read to decide (not the CN — name the field). [Session 17]
+ (4) TCP delivers `abcdef` to a server that was sent `abc` and `def` in two writes. Explain why this is correct behaviour, what property of TCP it demonstrates, and what every application protocol must therefore do for itself. Name the transport that behaves differently and the property it preserves. [Session 15]
+ (4) A JSON document carries `{"id": 9007199254740993, "due": null}`; a second carries `{"id": "9007199254740993"}` with no `due`. List three distinct information differences between the two documents, naming the mechanism or operator relevant to each. [Session 23]
+ (5) Fetch vs pull. A teammate's `git pull` created an unexpected merge commit mid-feature. Reconstruct what pull did, step by step, and give the fetch-first sequence that would have produced the same integration deliberately. Include the name of the labels fetch updates. [Sessions 8, 10]
+ (5) The debugging method. A service "cannot be reached" from one office. Write the ordered diagnostic plan you would follow before touching any configuration: the stages in order, the one question and one tool per stage, and the two error surfaces whose difference prunes the search space most. [Sessions 13, 18]

### Part 2 — Practical (60 marks)

A supervised circuit on unseen material. Log every step in runbook format; the log is marked alongside the outcomes.

**Station 1 — Shell (12 marks).** Against an unseen access log (same format family as Session 3's): (a) requests per status code, totals reconciled (4); (b) the three slowest requests with paths (4); (c) one aggregation of your choosing (average or per-class bytes) computed with `awk` (4).

**Station 2 — Git recovery (14 marks).** In a seeded repository: (a) a commit was lost to a hard reset — recover it to a branch and prove its identity (7); (b) a pushed commit must be undone — perform the shared-history-safe operation and show the resulting graph (7).

**Station 3 — Network diagnosis (16 marks).** Two seeded faults from the Session 18 families (candidates: forgotten hosts override; wrong-interface bind; IPv6-only listener; expired certificate; dropped port). For each: symptom given; diagnose by the method; root cause and evidence (8 each). The original client command must succeed at the end, or the evidence log must prove the fault's exact location if the fix is outside your control.

**Station 4 — HTTP investigation (18 marks).** Against the field-kit server (fresh instance) and a supplied captured transcript: (a) perform a manual conditional request and produce a 304, explaining each header's role (6); (b) run the negotiation matrix for a supplied endpoint and explain the 406 case (5); (c) from the supplied transcript alone, identify the method-contract violation and the caching danger, citing the exact lines (7).

### Marking scheme

**Theory (40).** Per question: full marks require the mechanism, not just the term — e.g. Q1's failures must be assigned to the correct layers **with the reason the layer owns them**. Half marks for correct facts without mechanism. Q9/Q10 are marked for sequence correctness and completeness of the label/command names. Accept equivalent correct formulations; the quizzes' answers are the calibration standard for depth.

**Practical (60).** Station 1: marks for correct pipelines whose totals reconcile; a wrong field map forfeits the affected sub-part even if the output format is perfect. Station 2: the recovery must use the reflog (a) and revert (b); substitute methods that rewrite shared history score zero for (b) and trigger a viva. Station 3: per fault — layer localisation from the error surface (2), cause named from server-side evidence (3), fix or proof of location (2), verification with the original client (1). Fixing by trial-and-error without the evidence trail caps the fault at 3/8. Station 4: (a) requires the actual 304 exchange, not a description; (c) requires line citations from the transcript.

**Standards.** Exam marks feed the course total (30% weight) against the 70% pass mark. A practical score below 24/60 triggers the remediation path for the affected sessions (see the stuck map) and a targeted re-sit before Block 2 ends, regardless of the theory score: the course certifies operational competence, and the practical is where it lives.
