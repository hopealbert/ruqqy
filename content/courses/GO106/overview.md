GO106
    HTTP Services with Go
    Go Backend Engineering Curriculum — Semester 1, Block 3
    Course pack: 24 sessions · 48 contact hours · Go 1.27.3
    
    The standard library first: `net/http`, the Go 1.22+ `ServeMux`, JSON discipline, \
    middleware, a crash-safe file store — then Gin, honestly compared. \
    The course project is the Semester 1 task manager, delivered as a REST service.
  


## How to use this pack

This pack is self-contained. Everything you need for GO106 is in these pages: theory, worked examples with real captured output, guided labs, exercises, checkpoint quizzes with answers, the course project specification, a final exam with a marking scheme, and full exercise solutions in the appendices. The only external material is a small number of verified videos, listed at the end of the chapters they support; the pack stands alone without them.

**The study rhythm.** The programme runs 4 hours a day, 6 days a week, two courses a day. GO106 is the second session of the day during Block 3 (programme weeks 9–12), alongside GO105 (Concurrency in Go). Each chapter here is one session of about 2 hours, split roughly 40 minutes of theory and 80 minutes of hands-on work. Do the sessions in order: every chapter builds on the code of the ones before it, and the running project grows chapter by chapter.

**The running project.** You are not building throwaway demos. In Block 1 and 2 you built the task manager as a CLI with a tested core library and a link-shortener module. This course turns it into a REST service — the same code, given an HTTP surface — and the finished service is your Week 13 graded Semester 1 demo. Chapters mark project steps clearly; by Session 24 you freeze exactly what you will demonstrate.

**How each chapter works.** Read the theory, then type the worked examples — do not copy-paste; the typing is where the request lifecycle becomes familiar. Run every example and compare your output with the captured output printed in the chapter (yours should match in substance; ports, dates, and generated IDs will differ). Then do the guided lab, which advances the running project, and check yourself against the checkpoint boxes. Finish with the practice exercises: attempt them before opening the appendix solutions.

**Verification.** Every program in this pack was compiled and run with Go 1.27.3, passed `gofmt` and `go vet`, and the output shown is the output it produced. Servers were started and probed with `curl`; the responses printed are the responses received.

**Tools you need.** Go 1.27.3, your editor from earlier courses, `curl`, and a terminal. No database, no Docker, no cloud account: persistence in this course is files, deliberately — GO201 adds PostgreSQL behind the interface you build in Chapter 16.

**Assessment.** Your grade for GO106 is: session exercises 20%, weekly checkpoint quizzes 15% (four quizzes, in this pack), course project 35% (the task manager REST service, demonstrated in Week 13), and a final exam 30% (theory 40%, practical 60% — the exam is in this pack). The pass mark is 70%. If a component falls short, the "What to review if you are stuck" map in the appendices points at the chapters to revisit.


### Chapter map


| **Session** | **Title** | **Milestone** |
| --- | --- | --- |
| 1 | The net/http server: internals and the request lifecycle | M1 |
| 2 | Handlers, HandlerFunc, and the mux you own | M1 |
| 3 | Requests in depth | M1 |
| 4 | Responses in depth | M1 |
| 5 | Testing handlers with httptest | M1 |
| 6 | First JSON endpoint, and Week 1 consolidation | M1 |
| 7 | ServeMux routing with Go 1.22+ patterns | M2 |
| 8 | Path parameters, wildcards, and pattern conflicts | M2 |
| 9 | Query strings and request parameters | M2 |
| 10 | JSON decoding discipline | M2 |
| 11 | One consistent error format | M2 |
| 12 | Validation basics and the create path | M2 |
| 13 | Completing CRUD: update and delete semantics | M3 |
| 14 | The middleware pattern and request logging | M3 |
| 15 | Recovery, timeouts, and the request context | M3 |
| 16 | File-based persistence I: the JSON store | M3 |
| 17 | File-based persistence II: atomic writes and concurrent access | M3 |
| 18 | Structuring the service | M3 |
| 19 | Graceful shutdown and server lifecycle | M4 |
| 20 | Meet Gin: the same service, a different surface | M4 |
| 21 | Porting the API to Gin | M4 |
| 22 | Stdlib vs frameworks: the honest evaluation | M4 |
| 23 | End-to-end testing and hardening pass | M4 |
| 24 | Project completion, demo preparation, and course review | M4 |


## Course syllabus

**Course:** GO106 — HTTP Services with Go. Semester 1, Block 3 (programme weeks 9–12), session slot B. 48 contact hours (24 sessions of about 2 hours).

**Prerequisites:** GO102 (Backend Engineering Foundations) and GO103 (Idiomatic Go). Working fluency from GO104 (testing habits) and concurrent enrolment in GO105 (concurrency) are assumed where noted; neither is a formal prerequisite.

**Description.** This course teaches you to design and build production-shaped HTTP services in Go, beginning from first principles in the standard library. It starts inside `net/http` — how a server accepts connections, dispatches requests, and what the `Handler` contract really guarantees — then builds routing with the Go 1.22+ `ServeMux` (method patterns and path parameters), disciplined JSON encoding and decoding, one consistent error-response format, composable middleware, and a concurrency-safe file-backed store with atomic writes. Only after the standard-library approach is fully understood and its limits are felt does the course introduce Gin, by porting your own working service and comparing the two implementations honestly. The course project converts the Semester 1 running project — the task manager — into a REST service, and that service is the deliverable demonstrated at the Week 13 graded semester demo.

**Learning outcomes.** On completing this course, you can:

1. Implement HTTP servers with `net/http`, configuring the `http.Server` timeouts that matter and justifying each value. (EO3)
2. Design a complete route table using Go 1.22+ `ServeMux` method patterns, path parameters and wildcards, and predict pattern precedence and registration-time conflicts. (EO3)
3. Implement JSON request and response handling with strict decoding discipline, so no malformed request produces a panic, a partial write, or a misleading success. (EO3)
4. Design and apply one consistent error-response format for an entire API, mapping failure classes to correct HTTP status codes without leaking internals. (EO3)
5. Implement composable middleware — request logging, panic recovery, timeout enforcement — and reason correctly about chain ordering. (EO3)
6. Implement a concurrency-safe, file-backed data store using atomic writes behind a small interface, and verify its safety under parallel load with the race detector. (EO3, EO6)
7. Structure a small service into `cmd/` and `internal/` packages with explicit dependency wiring in `main`, configuration from environment and flags, and no package-level mutable state. (EO6)
8. Evaluate the standard library against Gin for a concrete service by porting working endpoints between them and measuring the differences, then defend a choice in writing. (EO3)
9. Deliver a complete, tested REST service with graceful shutdown, ready to demonstrate live. (EO3, EO10)

**Tools and environment.** Go 1.27.3 (pinned in every `go.mod` as `go 1.27`); standard library for Sessions 1–19 and 23–24; Gin for Sessions 20–22 only; `curl` as the probe tool; `go test` with `-race` and `-cover`; `net/http/httptest`.

**Weekly milestones.** Week 1 (Sessions 1–6): M1 — a server you understand: explicit server, owned mux, handler tests green, first JSON endpoint live. Week 2 (Sessions 7–12): M2 — a disciplined JSON API: full route table, strict decoding, one error envelope, validated create path. Week 3 (Sessions 13–18): M3 — a persistent, structured service: middleware chain, crash-safe race-clean file store, `cmd/` + `internal/` layout. Week 4 (Sessions 19–24): M4 — a deliverable: graceful shutdown, Gin port, framework decision recorded, black-box suite green, project frozen for the Week 13 demo.

**Explicitly out of scope** (owned by later courses): databases and SQL (GO201); authentication, JWT, OpenAPI, API versioning (GO202); clean/hexagonal architecture as a full discipline (GO203); deep observability and reliability patterns (GO206).
