## Course project — the task manager REST service

**Weight:** 35% of the GO106 grade. **Deliverable:** the service, demonstrated live at the Week 13 graded Semester 1 demo. The project grows chapter by chapter from Session 1; this section is its specification and contract.

### Brief

Convert the Semester 1 running project — the task manager built as a CLI with a tested core in GO101–GO105 — into a REST service with the standard library, then port its HTTP surface to Gin for comparison. The service manages tasks: a task has an ID, a title, a done flag, and a creation timestamp. Data persists to a single JSON file. There is no database and no authentication (GO201 and GO202 extend this same service later).

### Functional requirements

1. Endpoints, exactly: `GET /health`; `GET /tasks` (with `done` filter and `limit`/`offset` pagination per Chapter 9's policy: default limit 50, cap 200, invalid values 400); `POST /tasks`; `GET /tasks/{id}`; `PUT /tasks/{id}` (whole-representation replace; missing ID is 404); `DELETE /tasks/{id}` (204, then 404 on repeat).
2. Create answers 201 with a `Location` header and the stored task; a task is always created not-done regardless of any `done` value sent (documented decision, Chapter 12).
3. All request bodies are decoded strictly: 1 MiB bound (413), unknown fields rejected, exactly one JSON value, type errors named (Chapter 10).
4. Validation: title required (after trimming) and at most 200 characters counted in runes; all problems returned at once in `details` (Chapter 12).
5. Every error — handler, decoder, mux 404/405, panic — is the single envelope `{"error":{"code","message","details?"}}` with the Chapter 11 status map.
6. Persistence: JSON file store with atomic writes (temp + fsync + rename); a corrupt data file is a startup error; IDs are never reused, including across restarts (Chapters 16–17).

### Non-functional requirements

1. Explicit `http.Server` with `ReadHeaderTimeout` set and the other timeouts chosen and justified in comments (Chapters 1, 19).
2. Middleware chain: request ID, logging (with status), recovery, per-request timeout — in the Chapter 14 order, wrapping the whole mux.
3. Graceful shutdown on SIGINT/SIGTERM: drain in-flight requests under a 10-second deadline, escalate to close on expiry or second signal, exit 0 (Chapter 19).
4. Configuration by flags over environment (`TASKD_ADDR`, `TASKD_DATA`) over defaults, announced at startup (Chapter 18).
5. Structure: binaries under `cmd/`, domain under `internal/`, dependencies wired in `main`, no package-level mutable state (Chapter 18).
6. Tests: handler contract tests through the mux, store tests including concurrent access, and a black-box suite including restart persistence; `go test -race ./...` passes; handler coverage at least 70% (Chapters 5, 17, 23).
7. The Gin port (`cmd/taskd-gin`) serves the same contract against the same store; a findings list records every behavioural divergence found and its disposition (Chapters 20–21).
8. An architecture decision record chooses the framework for this service on evidence (Chapter 22).

### Acceptance criteria

The project is accepted when every one of these is demonstrably true:

- The service starts with a single command (`go run ./cmd/taskd`) and logs its effective configuration.
- The full CRUD probe cycle returns the specified statuses, headers, and envelope codes, in order.
- Tasks survive a SIGKILL-and-restart with IDs intact and continuing.
- SIGTERM during an in-flight request lets that request complete; the process then exits 0.
- The black-box suite passes against a fresh data file; `go test -race ./...` is clean; `gofmt` and `go vet` are clean.
- No reachable response — including 404, 405, panic, and internal-error paths — is outside the error envelope.
- The Gin port passes the same probe cycle; the divergence findings list and the ADR are present in the repository.

### Weekly milestones

- **M1 (end of Week 1, Session 6):** explicit server, owned mux, handler tests green under `-race -cover` (≥70% on handler code), first JSON endpoints live, `writeJSON` in place.
- **M2 (end of Week 2, Session 12):** full route table, strict decoder passing the attack battery, envelope uniform across handlers, validated create path.
- **M3 (end of Week 3, Session 18):** middleware chain complete; file store crash-safe and race-clean; `cmd/` + `internal/` layout; configuration precedence working.
- **M4 (end of Week 4, Session 24):** graceful shutdown drill passing; Gin port contract-complete; ADR written; black-box suite green; project frozen for the demo.

### Marking rubric (35 marks)

| Component | Marks | Full-marks standard |
| Route table and status discipline | 6 | All endpoints, statuses, `Location`, 204/404 pair exactly per spec |
| Decoding and validation | 6 | Attack battery fully handled; validation complete, rune-correct, all-problems |
| Error envelope | 4 | Uniform everywhere including mux edges and panics; internals never leak |
| Persistence | 6 | Atomic protocol correct; corrupt-file policy; race-clean under load; restart-proof |
| Middleware, structure, shutdown | 5 | Chain order argued; layout conventional; drain drill passes |
| Tests and black-box suite | 4 | Contract tests + restart test green under `-race`; coverage bar met |
| Gin port, findings, ADR | 4 | Port contract-complete; divergences tabled; ADR evidence-based |

### The Week 13 demo script (10 minutes)

1. Start the service on a fresh data file; show the configuration log line. (Ch. 18)
2. Health, create ×3, list, filter `?done=`, paginate. (Ch. 6–9)
3. Break it politely: unknown field (400 naming it), empty title (400 + details), oversized body (413), missing task (404), wrong method (405) — every one in the envelope. (Ch. 10–11)
4. Replace with PUT; delete; delete again (204 then 404). (Ch. 13)
5. SIGKILL the process; restart; list — everything present, next ID continues. (Ch. 17)
6. Start a slow request; SIGTERM; watch it complete, the drain log, exit 0. (Ch. 19)
7. Show the Gin port answering the same create probe; name one divergence and its disposition. (Ch. 20–21)
8. Close with the ADR's decision sentence and its top two evidence points. (Ch. 22)

Contingency: if the demo machine fails, the saved probe outputs and test-battery results from Chapters 13, 19 and 23 stand in, narrated step for step.

### Reference solution outline

The reference implementation lives in the pack's verification workspace and was exercised end-to-end (test suite under `-race`, live probe battery, 40-way parallel create with zero losses, restart persistence, shutdown drill). Its shape: `cmd/taskd/main.go` (configuration, wiring, signal-driven shutdown); `internal/tasks` with `task.go` (type, sentinel, `TaskStore` interface), `filestore.go` (atomic JSON store), `handlers.go` (routes, CRUD, query policy), `decode.go` (`writeJSON`, `writeError`, strict decoder, envelope types), `validate.go` (input rules), `middleware.go` (chain, request ID, logging with status recorder, recovery, timeout); `cmd/taskd-gin` for the port reusing the same package. Candidates are not expected to match it file-for-file; they are expected to satisfy the same acceptance criteria.
