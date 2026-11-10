## Final examination

**Weight: 30% of the course grade (theory 40% / practical 60% within the exam). Time: 3 hours. Pass: 70% overall with at least half marks in each part.**

#### Part A — Theory (40 marks; 8 questions × 5)

A1. JWTs are routinely described as "encrypted tokens". Correct the claim precisely, and state what an attacker who steals a token can and cannot learn/do with it.
A2. Draw (in words or boxes) the authorisation-code + PKCE flow with all six protocol values labelled (`code`, `state`, verifier, challenge, access token, ID token if OIDC). Mark the two checks the client performs on the callback.
A3. Your API answers 403 when a customer requests another customer's order. Explain the information leak and the two-line design change.
A4. CORS: a colleague says "CORS is misconfigured, so our API is insecure; also curl stopped working." Untangle both halves.
A5. Compare session-based and token-based authentication on revocation, scaling and mobile fit; conclude with a recommendation for a hospital patient portal and defend it in three sentences.
A6. A committed-then-deleted API key is found in git history during a review. Write the incident steps in order.
A7. Explain DNS rebinding against a resolve-then-check SSRF guard, and the pinning fix, including one thing pinning breaks.
A8. An endpoint is missing from the route-permission matrix because it was never registered. Under deny-by-default, what does the system do at runtime and what does CI do — and which of the two matters more, and why?

#### Part B — Practical (60 marks)

**Setup (provided):** a Go service ("exam build") implementing the capstone API with the course's stack, seeded with two customers, one staff account, orders and products. It contains deliberate defects drawn from the course.

B1 (15). **Find and fix the BOLA.** A customer can read and cancel another customer's order through two different routes (one is the batch status endpoint). Locate both, fix at the correct layer, and add regression tests.
B2 (10). **Token attacks.** The JWT verifier accepts a token with a tampered payload under one condition provided in the test harness. Identify the verification flaw, fix it, and show the attack failing.
B3 (10). **Mass assignment.** Profile update promotes a customer to admin. Fix with the course's DTO pattern and demonstrate the same payload changing only permitted fields.
B4 (10). **Abuse controls.** The login endpoint has no effective protection (a provided stuffing script succeeds 50 times). Add the layered controls from Chapters 21–22 and show the script's success rate collapse, with timings.
B5 (10). **Contract & inventory.** One live route is absent from the OpenAPI document; one documented response is never produced. Reconcile the two and add the CI check that keeps them reconciled.
B6 (5). **Audit.** Add the missing audit event for the refund action per the Chapter 22 schema and answer, from the logs alone, the provided incident question.

#### Marking scheme (summary)

Part A: each question — 3 marks for the precise mechanism, 1 for the correct terminology, 1 for the consequence/trade-off. Answers that repeat the misconception the question tests (A1, A4) score zero on the mechanism marks regardless of fluency.
Part B: marks per task split evenly between **diagnosis** (evidence the defect was located and understood, shown in the commit/notes), **fix at the correct layer** (service layer for B1, verifier for B2, DTO for B3 — handler-level patches earn at most half the fix marks), and **demonstration** (tests/transcripts that fail before and pass after).
Borderline rule: a submission at 65–69% with all of B1 and B2 fully correct is referred for oral defence of the remaining tasks rather than failed outright.
