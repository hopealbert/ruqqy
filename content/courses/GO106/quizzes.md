## Weekly checkpoint quizzes

Four quizzes, one at each week's end (Sessions 6, 12, 18, 24 in the session flow). Each has 8 questions. Answer before checking the key; the explanations say **why**, and each answer names the chapter to revisit if you missed it. Quizzes are 15% of the course grade in aggregate.

### Quiz 1 — Week 1 (after Session 6)

1. A client opens a connection and sends one header byte per minute. Which server setting bounds this, and what does its zero value mean?
2. Your handler runs while another request is being handled by the same handler function. Is that a bug in the server?
3. A route registered with `http.HandleFunc` in a library you import answers on your server. How, and what is the one-line structural fix in your code?
4. A handler reads `r.Body` fully, then a middleware later tries to read it again for logging. What does the second read return?
5. A handler sets `Content-Type` after calling `fmt.Fprintln(w, …)`. What content type does the client see, and why?
6. An endpoint streams JSON with `json.NewEncoder(w).Encode(v)` and encoding fails halfway. What does the client hold, and what would marshal-first have allowed?
7. A list endpoint returns `{"tasks":null}` for an empty collection. What went wrong in Go terms?
8. Which test instrument proves a handler works over a real connection, and which proves routing-plus-handler contracts fastest?

#### Answers — Quiz 1

1. `ReadHeaderTimeout`; zero means **no limit** — the connection may trickle indefinitely. The default server from `http.ListenAndServe` has it unset, which is why this course builds `http.Server` explicitly. (Chapter 1.)
2. No — one goroutine per connection is the server's design; handlers always run concurrently, which is why shared state needs synchronisation. (Chapters 1, 17.)
3. The package-level functions register on the global `DefaultServeMux`, which your nil-handler server used. Fix: create and pass your own mux with `http.NewServeMux()`. (Chapter 2.)
4. Zero bytes and `io.EOF` — the body is a one-shot stream. Buffer once and share the buffer if two consumers need it. (Chapter 3.)
5. The sniffed type (typically `text/plain; charset=utf-8`): the first `Write` froze the headers and sent an implicit 200. Set headers before any write. (Chapter 4.)
6. A 200 status with truncated (or, depending on key order, empty) JSON — the failure happened after commitment. Marshal-first fails before any write, so a clean 500 is still possible. (Chapter 6.)
7. A nil slice encodes as `null`; an empty slice encodes as `[]`. Normalise nil to an empty slice at the handler or store boundary. (Chapter 6.)
8. `httptest.NewServer` for wire truth; `httptest.ResponseRecorder` through the mux for fast contract tests. (Chapter 5.)

### Quiz 2 — Week 2 (after Session 12)

1. Two patterns `GET /tasks/{id}` and `GET /tasks/{taskID}` are registered. What happens, when, and what is the fix?
2. `GET /tasks/abc` returns which status in this API, and what principle decided it?
3. A client sends `?limit=999999`. Response and reasoning?
4. A create body contains `{"title":"x","admin":true}`. What does the strict decoder answer, and which decoder setting produces it?
5. A body contains two JSON objects back to back. A single `Decode` succeeds — why is the request still rejected?
6. A validation failure and a malformed-JSON failure share status 400. How does a client tell them apart, and why is that mechanism stable while the other field is not?
7. A title of 150 Chinese characters is rejected by a "max 200 characters" rule. What is the bug?
8. Which JSON failure maps to 413 rather than 400, and what mechanism detects it?

#### Answers — Quiz 2

1. The program panics at registration: the patterns match the same requests and neither is more specific. Fix: one canonical parameter name, everywhere. (Chapter 8.)
2. 404 — a path parameter that cannot name a resource is "not found" in this API (a documented, uniform choice). (Chapter 9.)
3. 200 with the limit capped at 200: over-large limits are capped, not errors; non-numeric limits are 400. Cap-versus-error is per-parameter policy, set once in the helper. (Chapter 9.)
4. 400 naming the field (`json: unknown field "admin"`), via `DisallowUnknownFields`. (Chapter 10.)
5. The strict decoder decodes once, then requires the next decode to return `io.EOF`; trailing data means the request was not a single document. (Chapter 10.)
6. The envelope's `code` (`validation_failed` versus `bad_request`) — stable and contractual; `message` is human commentary that may change. (Chapter 11.)
7. The limit counted bytes (`len(s)`), not characters. Count runes: `len([]rune(s))`. (Chapter 12.)
8. An oversized body — 413 `body_too_large`, detected via `http.MaxBytesReader` and `*http.MaxBytesError`. (Chapter 10.)

### Quiz 3 — Week 3 (after Session 18)

1. PUT is sent twice with the same body. State stays as after one send — name the property, and the status pattern when the first PUT creates at a client-chosen URL versus replaces.
2. A client repeats a DELETE and gets 404 after an initial 204. Is DELETE idempotent? Explain in one breath.
3. In the chain RequestID → Logging → Recovery → mux, a handler panics. What does the client get, and what does the request log show? Why does the ordering guarantee it?
4. A status recorder reports status 0 for a handler that only calls `Write`. What is missing?
5. State the four steps of the atomic save protocol and what the `Sync` step buys that `Write` does not.
6. The data file is corrupt at startup. What does `OpenFileStore` do, and why is the alternative worse?
7. A package outside your module tries to import your `internal/tasks`. What happens, and at what stage?
8. `TASKD_ADDR=:9000` is set and `-addr :7000` is passed. Which wins, and where is that decided?

#### Answers — Quiz 3

1. Idempotency. Creating PUT: 201 first, then 200 on repeats (the resource now exists). (Chapter 13.)
2. Yes in effect — after any number of DELETEs the resource is gone; the **responses** differ (204, then 404), which is normal: idempotency constrains state, not response bytes. (Chapter 13.)
3. The 500 envelope; the log records the request with status 500. Logging wraps Recovery, so the 500 Recovery writes passes through Logging's recorder; reversed, the panic would unwind past Logging and leave no line. (Chapters 14–15.)
4. The implicit-200 case: `Write` must set the recorded status to 200 when no `WriteHeader` preceded it. (Chapter 14.)
5. Write temp file in the same directory → write → `Sync()` (fsync: durability against OS/power loss, not just buffer flush) → close → atomic `Rename` over the target. (Chapter 17.)
6. Startup fails with a clear error. Starting empty would silently overwrite the collection — data loss as a default. (Chapter 17.)
7. The build fails: "use of internal package … not allowed" — a compile-time rule, not a convention. (Chapter 18.)
8. The flag (`:7000`): precedence is flags > environment > defaults, implemented where `main` computes the flag's default from the environment. (Chapter 18.)

### Quiz 4 — Week 4 (after Session 24)

1. During a deploy, SIGTERM arrives while a request is in flight. Describe the graceful sequence and the exit code.
2. `ListenAndServe` returns `http.ErrServerClosed` after your shutdown code runs. Your `main` does what with it?
3. A handler ignores its request context and runs for 30 s. The Timeout middleware is set to 10 s. When does the client get a response, and what does that teach?
4. The Gin port accepts an unknown field that the stdlib server rejects. Which Gin mechanism causes this, and name one more default divergence of the same kind.
5. A benchmark shows Gin at 442 µs and stdlib at 524 µs on a shared machine at low benchtime. State the defensible conclusion.
6. What single test proves restart persistence, and why can no unit test replace it?
7. Your ADR chooses the stdlib for this service. Name four evidence-backed criteria such a record should contain.
8. A second SIGTERM arrives mid-drain. What should happen, and which server method implements it?

#### Answers — Quiz 4

1. Listener closes (new connections refused), in-flight requests drain within the shutdown deadline, idle connections close, process exits 0. (Chapter 19.)
2. Treats it as success: it is excluded from the error path (only genuinely unexpected serve errors exit non-zero). `log.Fatal` on it is the classic bug. (Chapter 19.)
3. After ~30 s, when the handler finishes — the middleware broadcasts a deadline via context; it cannot preempt uncooperative code. (Chapter 15.)
4. Binding (`ShouldBindJSON`) ignoring undeclared fields without `DisallowUnknownFields`; also: no body size bound (413 lost), validator-shaped messages, or the charset-suffixed JSON content type. (Chapter 21.)
5. Only that the two are the same order of magnitude **under these conditions**; the gap is within shared-machine noise, allocations are identical, and performance does not decide the choice at this scale. (Chapter 22.)
6. The black-box restart test: create over HTTP, rebuild the server over the same data file, read back over HTTP. Unit tests each assume the other layers work; only the assembled system can prove the composition. (Chapter 23.)
7. Any four of: behavioural fit (divergence table), measured performance with conditions, dependency/binary weight counted, ecosystem needs actually present, team fluency, operational constraints, exit cost. (Chapter 22.)
8. Escalate: abandon the drain and `Close()` the server immediately — the second signal means the operator's patience is spent. (Chapter 19, exercise 1.)


### Revision quiz — mixed (before the final exam)

Ten questions drawn from all four weeks. Answers follow; treat any miss as a pointer to the "What to review if you are stuck" map in the appendices.

1. Which `http.Server` field bounds a slow header trickle, and which bounds a slow response write?
2. A handler must add a header **and** return 404. Write the three calls in the only correct order.
3. Name the pattern syntax for a multi-segment wildcard and the method that reads a path parameter.
4. A request body is valid JSON followed by `{}`. Status? Which decoder step catches it?
5. Why does the list handler guard `if list == nil`, and where else in the stack could the same guarantee live?
6. PUT to a missing ID in this API: status and reason in one sentence.
7. Middleware order: which two layers swap to make panics invisible in request logs?
8. The rename step of the atomic save must target the same directory as the temp file — why?
9. Configuration: env sets the address, no flag is passed, and the log line shows the default. What went wrong, most likely?
10. Your ADR cites a benchmark. List three conditions that must accompany the number for it to count as evidence.

#### Answers — Revision quiz

1. `ReadHeaderTimeout`; `WriteTimeout`. (Ch. 1.)
2. `Header().Set(...)`, then `WriteHeader(404)`, then `Write(...)` — headers before status before body. (Ch. 4.)
3. `{name...}` as the final segment; `r.PathValue("name")`. (Ch. 8.)
4. 400 — the single-value check (second `Decode` must return `io.EOF`). (Ch. 10.)
5. So the wire shows `[]`, never `null`; the store could equally guarantee a non-nil slice — one owner for the guarantee, documented. (Ch. 6/16.)
6. 404: this API's PUT replaces an existing resource; it does not upsert at server-assigned IDs. (Ch. 13.)
7. Logging and Recovery — recovery outside logging lets the panic unwind past the logger. (Ch. 14.)
8. Rename is atomic only within one filesystem; a temp file elsewhere turns it into a copy (or a failure), destroying the guarantee. (Ch. 17.)
9. The environment variable was never read into the flag default (or was read after `flag.Parse`): precedence is implemented by computing defaults from the environment before parsing. (Ch. 18.)
10. Any three of: machine/hardware, load conditions, benchtime/repetitions (`-count`), what exactly was benchmarked (same work both sides), memory figures (`-benchmem`) alongside time. (Ch. 22.)
