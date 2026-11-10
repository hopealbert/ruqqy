## Final exam

**Weight:** 30% of the GO106 grade — theory 40% of the exam, practical 60%. **Pass mark for the course:** 70% overall. **Time:** theory 45 minutes, practical 2 hours, in one sitting with a short break between. Closed notes except this pack's appendices (cheat sheet permitted in the practical only).

### Part A — Theory (40 marks)

Answer all questions. Each is worth 4 marks unless stated.

1. A service built on `http.ListenAndServe(addr, nil)` is deployed. List three distinct risks in that one line and the fix for each. (6 marks)
2. Explain the write-order law for `ResponseWriter`, and describe the client-visible symptom when a handler violates it by setting a header after writing the body.
3. `GET /tasks/{id}` and `GET /tasks/{name}` are both registered. What happens and why is it better than the alternative behaviour?
4. A decoder uses a single `json.Decoder.Decode` with no further checks and no bound. Enumerate four classes of bad input it mishandles, with the correct response for each.
5. Why does this course's API count title length in runes, and what user population does a byte count silently discriminate against?
6. State the difference between `Shutdown` and `Close`, and the shutdown sequence you would implement for a deploy. Include the role of `ErrServerClosed`.
7. Logging middleware is placed **inside** recovery middleware. A handler panics. What is missing from the logs, and what ordering rule does this illustrate?
8. Your store swallows a save error and still returns the created task. Trace the failure this creates over a restart, in three steps.
9. Gin's binding accepts a request your stdlib service rejects. Give two concrete examples and the mechanism behind each.
10. A colleague proposes choosing the framework by a routing benchmark alone. Write the four-sentence rebuttal, naming at least two other evidence classes. (6 marks)

#### Marking scheme — Part A (summary)

1. No timeouts (slow-loris; set `ReadHeaderTimeout` etc.); nil handler → global `DefaultServeMux` (foreign registrations; own a mux); package-level registration/global state (testability, collisions). 2 marks each.
2. Headers/status freeze at first write or `WriteHeader`; late headers silently absent and status stuck at 200 — symptom: client sees 200 and/or missing header with no error anywhere except a possible superfluous-`WriteHeader` server log.
3. Registration-time panic, because the patterns match identical request sets and neither is more specific; better than order-dependent silent precedence because the ambiguity surfaces at startup in development, naming both patterns.
4. Any four: oversized body (bound it → 413); unknown fields (disallow → 400); trailing/second JSON value (EOF check → 400); empty body (→ 400, distinct); wrong types (typed error → 400 naming the field); malformed JSON (→ 400).
5. "Characters" means user-perceived characters; byte counts reject legitimate shorter-in-characters text in multibyte scripts (CJK, Arabic, emoji) — an English-only demo never reveals it.
6. `Shutdown` closes the listener and drains in-flight work until done or context expiry; `Close` severs everything immediately. Sequence: signal → Shutdown with deadline → escalate to Close on expiry → exit 0; `ErrServerClosed` from `ListenAndServe` is the success signal and must not be treated as a crash.
7. The request's log line (the panic unwinds past logging before it records; the client still gets a 500 from recovery). Rule: layers that must observe failures must wrap the layers that convert them — logging outside recovery.
8. (1) Create returns 201 and the task exists in memory; (2) the process restarts and reloads from the file, where the task was never durably written; (3) the task is gone while the client holds a 201 and a `Location` — acknowledged data lost silently.
9. Unknown fields accepted (no `DisallowUnknownFields` in binding) → 201 vs 400; unbounded body (no `MaxBytesReader`) → accepted vs 413. (Validator-message shape or content-type charset also acceptable.)
10. Must name: behavioural/defaults evidence (failure-path divergences), dependency/binary/supply-chain weight, ecosystem needs/team fluency or exit cost — plus the point that routing cost is a negligible share of real request work at API scale. 6 marks: 2 per evidence class named with a reason, minus nothing for style.

### Part B — Practical (60 marks)

**Task.** From an empty directory, build a **reading-list service**:

- `POST /books` with body `{"title": "…", "author": "…"}`: strict decoding (bounded at 1 MiB, unknown fields rejected, single value); validation — both fields required after trimming, title at most 120 runes. Success: 201, `Location`, the stored book as JSON including its server-assigned `id`.
- `GET /books` with optional `?author=` substring filter (case-insensitive) and `limit`/`offset` per the course policy (default 50, cap 200, invalid → 400).
- `GET /books/{id}`: 200 or the 404 envelope; non-numeric IDs follow the course's documented policy.
- `DELETE /books/{id}`: 204, then 404 on repeat.
- Persistence to a JSON file with atomic writes; books survive restart; corrupt file fails startup.
- Every error in the course envelope; request-ID + logging middleware; explicit server with `ReadHeaderTimeout`; graceful shutdown on SIGTERM with a drain deadline.
- Tests: at least the create/read/delete contract tests through the mux, and one restart-persistence test (black-box style).

**Time discipline:** route table and envelope first (15 min), handlers and store next (60 min), middleware/server/shutdown (25 min), tests and probes (20 min).

#### Marking scheme — Part B (60 marks)

| Area | Marks | Awarded for |
| Routing and statuses | 12 | All five routes; 201 + `Location`; 204/404 delete pair; 404 policy consistent |
| Strict decoding | 10 | Bound + 413; unknown fields 400; single-value enforced; type errors handled |
| Validation | 8 | Required-after-trim; rune-counted limit; all problems reported together |
| Envelope discipline | 8 | Every error enveloped including 404/405; no internals leaked |
| Persistence | 10 | Atomic protocol complete (same-dir temp, fsync, rename); restart test passes; corrupt-file refusal |
| Server, middleware, shutdown | 7 | Explicit server + header timeout; ID/logging middleware; SIGTERM drain works |
| Tests | 5 | Contract tests through the mux; restart persistence test; suite green |

Partial credit: a working subset with correct semantics scores above a broad attempt with wrong statuses or lenient decoding. Unbounded or lenient decoding caps the decoding area at 3/10 regardless of other polish.


### Practice theory paper (ungraded, with marking points)

Sit this before the real exam; 30 minutes, six questions, 4 marks each.

1. Explain why `http.HandleFunc` plus a nil handler is unsuitable for a service you must test and run beside an admin server. **Marking points:** global mux; foreign registrations; shared state across tests; one route set per process — owned mux answers all four.
2. A response must be 201 with a `Location` and a JSON body. A junior writes the body first "to keep the handler short". Consequences? **Marking points:** implicit 200 freezes status and headers; `Location` lost; nothing errors — clients see a wrong contract.
3. Distinguish 400 `bad_request` from 400 `validation_failed` in this API, with one example each. **Marking points:** shape versus meaning; unknown field/malformed JSON versus title-empty/details map; both share the envelope and status, differ in `code`.
4. Why is a store's save error never safe to ignore? Answer with the restart trace. **Marking points:** 201 acknowledged; not durable; restart reloads older file; acknowledged data silently lost.
5. `Shutdown` returns an error saying the context expired during a deploy. What happened, and what is the correct next step in code? **Marking points:** in-flight work outlived the drain deadline; escalate to `Close()`; log the escalation; do not retry `Shutdown` in a loop.
6. State this API's policy for `?limit=100000`, `?limit=abc`, and a missing `limit`, and the design principle behind treating them differently. **Marking points:** capped at 200 (200 OK); 400; default 50; cap-versus-error as per-parameter policy — unreasonable-but-harmless input is normalised, meaningless input is rejected.
