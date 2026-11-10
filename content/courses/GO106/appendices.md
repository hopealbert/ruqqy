## Appendices

### Appendix A — Exercise solutions

Every code solution below is a complete program from the pack's verification workspace: compiled with Go 1.27.3, `gofmt`- and `go vet`-clean, and run, with the outputs shown. Where a solution is long, the decisive part is printed; the reasoning is always complete.

#### Chapter 1

**Ex 1.** Add the route and the timeout exactly as Chapter 4 of the worked example does for headers — registration is `mux.HandleFunc("GET /version", …)`; `IdleTimeout: 30 * time.Second` joins the `Server` literal. Justification shape: a development service's clients are local tools; 30 s reaps idle connections sooner, freeing file descriptors during repeated test runs.

**Ex 2.** The connection opens at curl's `Trying … Connected` lines; the request line is `GET /hello HTTP/1.1`; curl leaves the connection open (keep-alive) — the reuse window is governed by the server's `IdleTimeout`.

**Ex 3.** Second instance prints `listen tcp :18081: bind: address already in use` via `log.Fatal`, which exits with code 1 (`echo $?` → 1).

**Ex 4 (stretch).** Two `http.Server` values with separate muxes, the second served from a goroutine (`go admin.ListenAndServe()`), the first blocking in `main`. Both answer independently; stopping the process stops both.

#### Chapter 2

**Ex 1.** Struct with `mu sync.Mutex; count int` guarding increments in `ServeHTTP`; a `/stats` handler closing over the same struct value (registered as a pointer, so the mutex is never copied). The struct wins because the shared state has one obvious owner both handlers reference.

**Ex 2.** The closure version captures `count` in one closure; the reporting route needs a **second** closure over the same variable — workable for one variable, but the pair must be constructed together in one scope and cannot be reused or tested separately; with two or three state values the construction becomes a knot. That awkwardness is the signal.

**Ex 3.** Mechanical: `mux := http.NewServeMux()`, replace `http.HandleFunc` with `mux.HandleFunc`, pass `mux` instead of nil. Probe outputs identical.

**Ex 4 (stretch).** A catch-all handler switching on `r.Method`: non-GET → `w.Header().Set("Allow", "GET")` + `WriteHeader(405)`. Works, and demonstrates why method patterns were worth adding to the language's mux.

#### Chapter 3

**Ex 1.** Iterate `r.URL.Query()` (a `url.Values`): for each key print the key and range over its value slice in order — repeated keys keep all values, in arrival order.

**Ex 2.** Model answer: with chunked transfer the client sends the body in pieces without declaring a total, so the server cannot know a length; `ContentLength` is therefore −1 ("unknown"), and any code needing a size must count what it actually read — under a bound.

**Ex 3.** First read returns the body; second returns 0 bytes and `io.EOF`, i.e. **no error** — code that treats "no error" as "read succeeded" will silently process an empty body. Verdicts must check byte counts or use one read only.

**Ex 4 (stretch).** Read `N+1` bytes with `io.LimitReader`: if you got `N+1`, the input was truncated at N (report the flag); if fewer, it fit. Returned values: the first N bytes + `truncated bool`.

#### Chapter 4

**Ex 1.** As the lab's JSON 404, with the ID echoed: parse the final path segment (or use `r.PathValue` on the Chapter 8 pattern) and write `{"error":"no thing 7"}`-shaped JSON with the explicit content type set **before** `WriteHeader(404)`.

**Ex 2.** Diagnosis: an earlier error path already wrote to the response, freezing headers (Chapter 4's law), so the later `Set` never reaches the wire. Fix: decide the content type before any write on every path — in practice, route errors through one writer (Chapter 11).

**Ex 3.** Move the two late calls above the `Fprintln`: set `X-Too-Late`, `WriteHeader(http.StatusTeapot)`, then write the body. Nothing else changes; the probe now shows 418 and the header.

**Ex 4 (stretch).** Assert `flusher, ok := w.(http.Flusher)`; write a line, `flusher.Flush()`, sleep, repeat. With `curl -N` lines arrive one per second; without flushes the client receives all three at once at handler end (server buffering) — same bytes, different liveness.

#### Chapter 5

**Ex 1.** Handler parses `a` and `b` with `strconv.Atoi`, 400 on error; table rows: (2,3)→5, (−1,1)→0, missing `b`→400, `a=x`→400. Assert status and body.

**Ex 2.** Recorder test asserting `rec.Header().Get("Content-Type") == "application/json"` on a JSON endpoint — headers are first-class assertions, not bycatch.

**Ex 3.** Real-server test asserting the `Date` header is present on the response — the recorder never invents one; only the actual server adds it. Rule: anything the **server machinery** contributes needs a server test.

**Ex 4 (stretch).** Conversion replaces recorder calls with `http.Get(srv.URL+…)`. Power gained: wire truth (server-added headers, real status line). Cost: slower, a port, real concurrency — and assertions must read a body stream instead of a buffer.

#### Chapter 6

**Ex 1.** Scratch handler reading `?id=` and returning the matching fixed task via `writeJSON`; unknown ID → JSON 404 through the same helper.

**Ex 2.** Verified output from the reference solution:

```
nil slice:   {"tasks":null}
empty slice: {"tasks":[]}
after fix:   {"tasks":[]}
```

Consequence: clients iterating the field need no null check once the API guarantees `[]`.

**Ex 3.** With `json:"note,omitempty"`, the zero-value case omits `note` entirely; set, it appears. Bug case: a boolean like `done` — `omitempty` makes "explicitly false" indistinguishable from "absent" on the wire.

**Ex 4 (stretch).** Alias trick:

```go
type Duration struct{ time.Duration }
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}
```

For richer types: `type alias Duration` inside the method to marshal fields without recursion. The reference solution demonstrates a `Spent` type rendering `took` as a human string; round-trip tests pin both directions.

#### Chapter 7

**Ex 1.** `POST /links` and `GET /links/{code}` stubs beside the task routes; probes confirm dispatch and one 405.

**Ex 2.** `POST /reports/{id}/regenerate` treats the report as an action target. Redesign: `PUT /reports/{id}` with the desired inputs (replacement = regenerate with these parameters), or a sub-resource `POST /reports/{id}/generations` if each regeneration is itself a kept artefact. Trade-off: the PUT form is simpler and idempotent; the sub-resource form keeps history — choose by whether regenerations must be auditable.

**Ex 3.** Model refusal: GET is defined as safe — browsers prefetch it, crawlers follow it, clients retry it automatically; a deleting GET will eventually be triggered by something that meant no harm, and the first incident will be a search crawler. The UI can issue a DELETE from a button handler; links are not the only clickable thing.

**Ex 4 (stretch).** `/files/` matches `/files/` and everything beneath (not bare `/files`, which redirects); `/files/{$}` matches exactly `/files/`. Recorded probes are the expected deliverable.

#### Chapter 8

**Ex 1.** `{pid}` and `{projectID}` on the same shape conflict; `{pid}/tasks` is a different, longer pattern and coexists. Fix: rename `{projectID}` to `{pid}`.

**Ex 2.** Verified reference behaviour: for `/a/b` the single-segment parameter (or literal, if registered) wins over `{rest...}`; the wildcard takes `/a/b/c`, which nothing else matches. Principle: most specific match wins; the wildcard is the fallback, not a competitor.

**Ex 3.** `/files/recent` is strictly more specific than `{path...}` (a literal beats a wildcard where they overlap, and the wildcard covers the rest) — a valid subset relationship. `{name}` versus `{path}` overlap exactly with neither more specific → conflict panic.

**Ex 4 (stretch).** Host patterns match on the request's `Host`; probe with `curl -H "Host: api.example.test"`. Multi-tenant and multi-domain services use them; a single-host API gains nothing and pays routing opacity.

#### Chapter 9

**Ex 1.** `?q=` lowercases both sides (`strings.Contains(strings.ToLower(title), strings.ToLower(q))`), applied before pagination, composed with `done` — probe matrix of the three parameters is the deliverable.

**Ex 2.** Read `q["tag"]` (the slice) rather than `q.Get("tag")`: `?tag=a&tag=b` filters by both values; `Get` would silently use only `a`.

**Ex 3.** `strconv.ParseBool` accepts `1, t, T, TRUE, true, True, 0, f, F, FALSE, false, False`. So `done=1` and `done=TRUE` parse fine; `done=yes` → 400. Decision (either defensible if documented): keep `ParseBool`'s set as the contract, since it is the stdlib's canonical boolean grammar.

**Ex 4 (stretch).** Parse with exactly `time.Parse("2006-01-02", s)`; anything else → 400 naming the parameter. Accepting "any parseable date" makes the accepted grammar un-documentable — clients cannot know what will work tomorrow.

#### Chapter 10

**Ex 1.** Whitespace-only trailing content is accepted: the second `Decode` skips whitespace and hits EOF, correctly — JSON values may be surrounded by insignificant whitespace; "trailing data" means another **value** or garbage, not spaces.

**Ex 2.** The lenient decoder mishandles: unknown fields (silently dropped), trailing data (ignored), oversized bodies (read unbounded), and empty body (returns `io.EOF` which naive handlers turn into a 500 or ignore). Probes for each are the deliverable.

**Ex 3.** Into a map: unknown fields become undetectable (every key is "expected"), wrong types surface later as failed assertions far from the input, and handlers inherit untyped `any` plumbing. Struct decoding fails at the boundary, where errors belong.

**Ex 4 (stretch).** Reference fuzz target asserts: no panic, and decoding the same input twice yields the same verdict class. Verified run during pack production: **45,534 executions in 12 s, zero failures.**

#### Chapter 11

**Ex 1.** Wrapper: a `ResponseWriter` capturing the status; when the mux writes 405, replace the body with the envelope (`code: "method_not_allowed"`) while forwarding the original `Allow` header. The test asserts body shape + preserved header.

**Ex 2.** 409 when the request is well-formed and valid but conflicts with current **state** (a unique value already taken); 400 when the request itself is malformed or invalid regardless of state. State-dependence is the dividing line.

**Ex 3.** Test captures the log via `slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))`: client body must equal the generic envelope and must not contain `hunter2`; the buffer must contain it. Both assertions or the test proves nothing.

**Ex 4 (stretch).** Add `"request_id"` from the context (Chapter 14's accessor) to the envelope writer's body for errors only, or all responses — decide and document; support quotes the ID, the log line carries it, the search becomes one step.

#### Chapter 12

**Ex 1.** Verified reference behaviour:

```
{Title:ok Priority:3} -> problems: map[]
{Title: Priority:0} -> problems: map[priority:priority must be between 1 and 5 title:title is required]
{Title:ok Priority:9} -> problems: map[priority:priority must be between 1 and 5]
```

Both problems appear in one response — the collect-all property, demonstrated.

**Ex 2.** Cross-field problems key to the field most at fault (or a documented pseudo-key); the map shape survives because the rule can be phrased as a problem **about** a field in context. Verified reference output shows `done`-with-empty-note reported under `note`.

**Ex 3.** Marking points: names the body fields and types; states the `done`-on-create decision; gives the 201 + `Location` success shape; lists `bad_request`, `validation_failed`, `body_too_large`, `internal` with their meanings.

**Ex 4 (stretch).** Observable changes: create responses echo the trimmed title; list output shows trimmed values; any test or fixture that stored padded titles changes; clients sending padded titles see different stored data — a behaviour change requiring the documentation paragraph of Ex 3 to be updated.

#### Chapter 13

**Ex 1.** Pointer-field PATCH, verified reference behaviour:

```
PATCH {"done":false} -> {"title":"Original","done":false}
PATCH {"title":"Renamed"} -> {"title":"Renamed","done":false}
PATCH {} -> {"title":"Renamed","done":false}
```

The first line is the whole point: `done:false` was **applied** (it had been true), which value fields cannot express.

**Ex 2.** Two identical POSTs → two IDs exist; two identical PUTs → one resource, same state. Retry consequence: a client may safely retry PUT after a timeout; retrying POST after a timeout may duplicate the resource.

**Ex 3 (stretch).** ETag from a hash of the canonical representation; `If-None-Match` equal → 304, empty body. Breaks if the ETag derives from anything unstable (map iteration order, timestamps not in the representation) — the hash input must be a deterministic function of the representation bytes.

**Ex 4.** The table: health 200; list 200 / 400 (bad params); create 201 / 400 / 413; get 200 / 404; PUT 200 / 400 / 404 / 413; DELETE 204 / 404; any route 405 (wrong method), 500 (internal, envelope).

#### Chapter 14

**Ex 1.** Key check before `next`: missing/wrong key → `writeError` 401 envelope and **return without calling next**. Placement argument: inside Logging (rejections get logged with the ID) but outside Recovery is also defensible — the non-negotiable part is that the decision is stated; the reference places it inside Logging so rejected requests appear in the request log.

**Ex 2.** Table tests over the recorder: explicit 404 recorded as 404; write-only handler recorded as 200 (the implicit case); 204 recorded as 204 with no body assumptions.

**Ex 3.** `duration_ms` measured around `next.ServeHTTP` inside Logging; appears exactly once per request including the panic case, because Logging wraps Recovery (Chapter 14's ordering).

**Ex 4 (stretch).** Recorder gains `Flush()` forwarding when the underlying writer is an `http.Flusher`; the Chapter 4 streaming endpoint behind the full chain still delivers line-by-line under `curl -N`.

#### Chapter 15

**Ex 1.** `/work` selects on `ctx.Done()` versus `time.After(300ms)`: under a 1 s deadline it completes (200); under 100 ms the context branch wins and the handler writes the deadline response.

**Ex 2.** The server log shows the handler's `ctx.Err()` as `context canceled` after curl is aborted — the handler learned of the disconnect **only** through the context; nothing else in `net/http` announces it.

**Ex 3.** The client keeps its 200 and partial body; recovery can only log (the response is already committed — Chapter 4's law). Prevention: Chapter 6's marshal-before-write, which moves the failure-prone work ahead of the first write.

**Ex 4 (stretch).** Route-specific chain: wrap only the expensive route's handler with a tighter `Timeout`. Rule: routes with known-expensive downstream work get deadlines sized to that work; the server-wide default remains the backstop for everything else.

#### Chapter 16

**Ex 1.** Same shape, smaller: a `NoteStore` interface with `Get`/`Put` over an in-memory map, one handler, one fake in tests. The pattern transfers because it was never about tasks.

**Ex 2.** Properties: acknowledged writes are durable before the response returns; load reconstructs exactly the acknowledged state; IDs continue without reuse; partial/corrupt state is detected, never silently extended. Chapter 17 implements all four.

**Ex 3.** Verified reference behaviour:

```
caller holds: [VANDALISED beta extra]
store holds:  [alpha beta]
```

Mutating the returned slice (including appending) leaves stored state untouched — because `List` returned a copy. Removing the copy makes the caller's vandalism the store's content.

**Ex 4 (stretch).** The cost is real: interface, both stores, and every fake grow the method, and most implementers stub it meaninglessly. Worth it when a real consumer (the load balancer's health check, Chapter 18's richer `/health`) exists — which is why the project implements health in the handler against the concrete store's stats instead of widening the seam.

#### Chapter 17

**Ex 1.** Truncated JSON → startup error (parse failure). `[]` → loads cleanly as an empty collection (valid shape, zero tasks). Valid JSON of the wrong shape (an object) → startup error (unmarshal type failure). Verdicts: correct — the policy is "parse or refuse", shape-agnostic beyond decodability.

**Ex 2.** 16 goroutines × 25 creates; assertions: 400 tasks, IDs exactly 1..400 each once. Verified pattern in the reference suite under `-race`.

**Ex 3.** Verified reference behaviour: after 100 saves the directory holds exactly 1 file — the deferred temp cleanup works on every path.

**Ex 4 (stretch).** Naive version: the reader observes parse failures whenever it lands mid-write (expect a clearly non-zero count over any sustained run). Atomic version: 0 — readers see old or new, never partial. The contrast is the protocol's entire justification in two numbers.

#### Chapter 18

**Ex 1.** The second module's build fails with `use of internal package … not allowed` — compile time, not runtime, not a linter.

**Ex 2.** `resolve`: flag if non-empty, else env if non-empty, else default; table covers all 8 combinations (including empty-string env, which must fall through).

**Ex 3.** Defensible `/health`: status, data file **name** (not absolute path), task count, uptime. Never: absolute paths, store internals, anything that helps map the host. The reference solution's health handler reports the file's size and task count via the concrete store, keeping `TaskStore` narrow per Chapter 16's exercise 4.

**Ex 4 (stretch).** Under `go run`, build info lacks a module version (prints `(devel)` or empty); a built binary reports its version stamp. Difference: `go run` compiles a temporary binary without release build metadata.

#### Chapter 19

**Ex 1.** Second signal: the drain goroutine also selects on a second signal notification; on receipt it calls `srv.Close()` and the slow client sees a severed response — the operator's impatience, implemented honestly.

**Ex 2.** Expected table: Shutdown → client completes, exit 0, time-to-exit ≈ remaining request time (bounded by the deadline); Close → client severed immediately, exit 0 (if coded so), time-to-exit ≈ 0. The comparison makes the deploy-time value of the drain tangible.

**Ex 3.** The snapshot is written after `Shutdown` returns (which is after in-flight completion by definition); `final.json` contains the last task created by the in-flight request — ordering proven by construction, then verified by contents.

**Ex 4 (stretch).** In-code ECDSA self-signed certificate (generate key, template with SANs, `tls.X509KeyPair`), served via `ListenAndServeTLS` on the same `Server`; the drill behaves identically because shutdown lives below TLS in the same `Server`.

#### Chapter 20

**Ex 1.** `v1 := r.Group("/api/v1"); v1.Use(…)`; routes registered on `v1`. Group middleware applies to group routes only — contrast: the stdlib chain wraps the whole mux, and per-route chains in stdlib are explicit wrapping at registration (Chapter 15, exercise 4).

**Ex 2.** Gin way: middleware does `c.Set("requestID", id)` and `c.Header("X-Request-Id", id)`; handlers read `c.GetString("requestID")`. Contrast: the stdlib version stores the ID in `r.Context()` (survives into anything taking a context) versus Gin's context (dies with the handler, but is closer to hand inside Gin handlers).

**Ex 3.** Delete port verified against the same probes: 204 with empty body; repeat → 404 envelope byte-identical in shape.

**Ex 4 (stretch).** `http.Server{Handler: r}` + `ListenAndServe` on your struct: you regain Chapter 1's explicit timeouts, which `r.Run` sets to its own defaults behind your back.

#### Chapter 21

**Ex 1.** Strict decode inside the Gin handler: replace `ShouldBindJSON` with the Chapter 10 decoder writing into the same input struct; the unknown-field probe flips 201 → 400. Given up: binding's one-call convenience and its validator integration.

**Ex 2.** Map validator failures by parsing the field name from `validator.ValidationErrors`, converting to the JSON tag name, and emitting the project's own messages into `details`; byte-identical output on the empty-title probe is the acceptance test.

**Ex 3.** Gin recovery middleware with `defer`/`recover` rendering the envelope, logging middleware recording status after `c.Next()`; the panic probe logs a 500 with the request ID — arrangement parity with Chapter 14 confirmed.

**Ex 4 (stretch).** Full credit requires: lines changed counted, tests touched listed, and a kept/dropped decision with a reason. The reference position (either acceptable if argued): keep explicit `writeError` — the envelope has one writer already, and a second pipeline is a second place for dialect drift (Chapter 11).

#### Chapter 22

**Ex 1.** Create benchmarks must include strict decoding on both sides post-restoration; expect parity within noise, since JSON decode + store dominate routing. Report machine, load, benchtime, `-count`.

**Ex 2.** Graded on use of the evidence table, not on the side argued: a strong Gin case cites ecosystem and team fluency and concedes the strictness restoration cost; a strong stdlib case cites weight and defaults and concedes ecosystem.

**Ex 3.** Pack-verified figures for this project: stdlib binary 10,183,405 bytes / 205 transitive packages; Gin binary 31,669,236 bytes / 323 packages; module graph 56 modules. Your builds should match in kind (exact bytes vary by platform and patch version).

**Ex 4 (stretch).** Under CPU contention both numbers inflate and the **gap** wanders between runs — the lesson: benchmark conclusions are conditional statements about an environment, and must be quoted with it.

#### Chapter 23

**Ex 1.** Envelope-shape test: decode every error body into `struct{ Error struct{ Code string } }`, trigger each class over HTTP (malformed JSON 400, missing task 404, wrong method 405, oversized 413, forced store error 500), assert status + non-empty stable `code`.

**Ex 2.** The two-restart variant asserts IDs 1, 2 created across restarts and list order/content intact — ID continuity is the property restart bugs break first.

**Ex 3.** Each acceptance criterion paired with its evidence: command (start), probe script (CRUD), kill test (persistence), drill (shutdown), suite run (black-box), grep/probe (envelope-only). Unpaired criteria are wishes, not criteria.

**Ex 4 (stretch).** Subprocess test: `exec.Command` the built binary with a temp data file and port, begin a slow request, `cmd.Process.Signal(syscall.SIGTERM)`, assert the response body completes and `cmd.Wait()` reports exit 0.

#### Chapter 24

**Ex 1.** `DELETE /links/{code}`: store delete → 204; repeat → 404 envelope with code `not_found`.

**Ex 2.** Round-trip tests mirror the project's black-box suite: fresh server per test, HTTP only, restart test over the same data file.

**Ex 3.** Script steps must cite observed outputs from your own probes (Chapters 13/17/19 captures), not hoped-for ones.

**Ex 4 (stretch).** List endpoint reuses `parseQuery` unchanged — the policy helper was never task-specific; that reusability is the Chapter 9 design paying off.


#### Selected exercise solutions — full code

Complete verified programs for the code-heaviest exercises, referenced from the per-chapter solutions above.

#### Chapter 14, exercise 4 — the Flusher-preserving recorder

```go
// Solution, Ch14 Ex4 (stretch): a recorder that also implements
// Flush by delegating when the underlying writer can. The general
// lesson: every optional interface (Flusher, Hijacker, Pusher,
// ReaderFrom) is a separate promise a wrapper must re-make — which
// is why production code reaches for established combinators or
// checks what its handlers actually need before wrapping.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type recorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *recorder) WriteHeader(code int) {
	if s.wrote {
		return
	}
	s.status, s.wrote = code, true
	s.ResponseWriter.WriteHeader(code)
}

func (s *recorder) Write(b []byte) (int, error) {
	if !s.wrote {
		s.WriteHeader(http.StatusOK)
	}
	return s.ResponseWriter.Write(b)
}

// Flush implements http.Flusher by delegation; if the underlying
// writer cannot flush, this is a safe no-op — the handler's own
// assertion decides whether that matters.
func (s *recorder) Flush() {
	if !s.wrote {
		s.WriteHeader(http.StatusOK)
	}
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func main() {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		fmt.Fprintf(w, "handler sees Flusher: %v\n", ok)
		if ok {
			f.Flush()
		}
	})
	rec := &recorder{ResponseWriter: httptest.NewRecorder(), status: 200}
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	fmt.Printf("recorded status %d, body: %s", rec.status, rec.ResponseWriter.(*httptest.ResponseRecorder).Body.String())
}
```

#### Chapter 17, exercise 2 — concurrent atomic-save test

```go
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func saveAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	return os.Rename(name, path)
}

func TestConcurrentAtomicSaves(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 25; i++ {
				if err := saveAtomic(path, []byte(`["task"]`)); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var v []string
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("final file does not parse: %v", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("directory holds %d files, want exactly the data file (temp litter!)", len(entries))
	}
}
```

#### Chapter 18, exercise 2 — configuration precedence, with tests

```go
// Solution, Ch18 Ex2 (core): configuration precedence — explicit
// value (flag) beats environment beats default — as one function
// with one responsibility. main_test.go proves all three tiers.
package main

import "fmt"

// resolve returns flagVal if set, else envVal if set, else def.
func resolve(flagVal, envVal, def string) string {
	if flagVal != "" {
		return flagVal
	}
	if envVal != "" {
		return envVal
	}
	return def
}

func main() { fmt.Println("run: go test ./...") }
```

#### Chapter 21, exercise 1 — strict decoding inside Gin

```go
// Solution, Ch21 Ex1 (core): the port grows up — Gin's binding is
// replaced for the create endpoint by the project's own strict
// decoder (the body is just c.Request.Body; nothing about Gin
// prevents stdlib discipline). The unknown-field probe now gets
// the same 400 the stdlib service gives.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

func decodeStrict(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("trailing data")
	}
	return nil
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.POST("/tasks", func(c *gin.Context) {
		var in struct {
			Title string `json:"title"`
		}
		if err := decodeStrict(c, &in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "bad_request", "message": "invalid request body"}})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"title": in.Title})
	})
	_ = r.Run(":18095")
}
```

#### Chapter 22, exercise 1 — create benchmarks, both stacks

```go
package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
)

type store struct {
	mu sync.Mutex
	n  int
}

func stdlibHandler(s *store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.n++
		s.mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	})
	return mux
}

func ginHandler(s *store) http.Handler {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/tasks", func(c *gin.Context) {
		s.mu.Lock()
		s.n++
		s.mu.Unlock()
		c.Status(http.StatusCreated)
	})
	return r
}

func benchCreate(b *testing.B, h http.Handler) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/tasks", strings.NewReader(`{"title":"x"}`))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 201 {
			b.Fatalf("status %d", rec.Code)
		}
	}
}

func BenchmarkStdlibCreate(b *testing.B) { benchCreate(b, stdlibHandler(&store{})) }
func BenchmarkGinCreate(b *testing.B)    { benchCreate(b, ginHandler(&store{})) }
```

#### Chapter 23, exercise 1 — black-box envelope-shape test

```go
package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBlackBoxErrorEnvelope(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"task not found"}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/tasks/9")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("body is not the envelope: %v", err)
	}
	if env.Error.Code != "not_found" || env.Error.Message == "" {
		t.Errorf("envelope = %+v", env.Error)
	}
}
```

#### Chapter 24, exercise 2 — shortener round-trip tests

```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type shortener struct {
	mu    sync.RWMutex
	links map[string]string
	seq   int
}

func (s *shortener) create(url string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	code := fmt.Sprintf("c%d", s.seq)
	s.links[code] = url
	return code
}

func (s *shortener) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.URL == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		code := s.create(in.URL)
		w.Header().Set("Location", "/links/"+code)
		w.WriteHeader(http.StatusCreated)
	})
	mux.HandleFunc("GET /links/{code}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		target, ok := s.links[r.PathValue("code")]
		s.mu.RUnlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusFound)
	})
	return mux
}

func TestShortenerRoundTrip(t *testing.T) {
	s := &shortener{links: map[string]string{}}
	h := s.routes()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/links", strings.NewReader(`{"url":"https://example.org"}`)))
	if rec.Code != 201 {
		t.Fatalf("create = %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", loc, nil))
	if rec.Code != 302 || rec.Header().Get("Location") != "https://example.org" {
		t.Errorf("follow = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/links/nope", nil))
	if rec.Code != 404 {
		t.Errorf("unknown code = %d, want 404", rec.Code)
	}
}
```


#### Chapter 5, exercise 1 — `/sum` with table tests

```go
package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSum(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"simple", "/sum?a=2&b=3", 200, "5"},
		{"negative", "/sum?a=-4&b=1", 200, "-3"},
		{"missing b", "/sum?a=2", 400, ""},
		{"not numbers", "/sum?a=x&b=1", 400, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			routes().ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantBody != "" && strings.TrimSpace(rec.Body.String()) != tc.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}
```

#### Chapter 13, exercise 3 — ETag / If-None-Match

```go
// Solution, Ch13 Ex3 (stretch): conditional requests. The ETag is a
// version stamp for the representation; a client that already holds
// it sends If-None-Match and receives 304 with no body, saving the
// transfer. The stamp here is the task's version counter.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	version := 3
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		etag := fmt.Sprintf(`"v%d"`, version)
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		fmt.Fprintln(w, "the full task representation")
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/tasks/1", nil))
	fmt.Printf("first GET:  %d ETag %s body %q\n", rec.Code, rec.Header().Get("ETag"), rec.Body.String())
	req := httptest.NewRequest("GET", "/tasks/1", nil)
	req.Header.Set("If-None-Match", `"v3"`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	fmt.Printf("second GET: %d body %q (empty: nothing to transfer)\n", rec.Code, rec.Body.String())
}
```

#### Chapter 19, exercise 2 — Shutdown versus Close comparison

```go
// Solution, Ch19 Ex2 (core): the contrast, runnable with an
// argument. `shutdown`: the slow request completes. `close`: the
// connection is cut mid-request and the client sees it. Run each
// while a curl /slow is in flight and compare curl's exit.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	mode := "shutdown"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second)
		fmt.Fprintln(w, "slow response complete")
	})
	srv := &http.Server{Addr: ":18093", Handler: mux}
	go func() {
		time.Sleep(1 * time.Second)
		if mode == "close" {
			log.Print("Close(): severing everything now")
			_ = srv.Close()
		} else {
			log.Print("Shutdown(): waiting for the slow request")
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_ = srv.Shutdown(ctx)
			log.Print("Shutdown returned: in-flight work finished")
		}
	}()
	log.Printf("mode=%s listening on :18093 — curl /slow now", mode)
	_ = srv.ListenAndServe()
}
```

#### Chapter 10, exercise 4 — the decoder fuzz target

```go
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// strictDecode mirrors the chapter's decodeJSON helper against raw
// bytes, so the fuzz target can drive it directly.
func strictDecode(body []byte, dst any) error {
	rec := httptest.NewRecorder()
	rc := http.MaxBytesReader(rec, io.NopCloser(bytes.NewReader(body)), 1<<20)
	dec := json.NewDecoder(rc)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("trailing data")
	}
	return nil
}

// The invariant under fuzz: strictDecode must NEVER panic, whatever
// bytes it is fed, and its verdict must be deterministic — decoding
// the same body twice gives the same accept/reject and the same value.
func FuzzDecode(f *testing.F) {
	f.Add(`{"title":"ok"}`)
	f.Add(``)
	f.Add(`{"title":42}`)
	f.Add(`{"title":"a"} {"title":"b"}`)
	f.Add(`{"unknown":1}`)
	f.Fuzz(func(t *testing.T, body string) {
		var a, b struct {
			Title string `json:"title"`
		}
		errA := strictDecode([]byte(body), &a)
		errB := strictDecode([]byte(body), &b)
		if (errA == nil) != (errB == nil) {
			t.Fatalf("nondeterministic verdict for %q: %v vs %v", body, errA, errB)
		}
		if errA == nil && a != b {
			t.Fatalf("nondeterministic decode for %q", body)
		}
	})
}
```

### Appendix B — Sample architecture decision record

**ADR-001: HTTP framework for the task manager service. Status: accepted (Session 22).**

**Context.** The service is one resource family with a strict public contract (unknown fields rejected, bounded bodies, one error envelope). The team is learning Go itself during this programme. The HTTP surface is isolated behind the Chapter 16/18 structure, so the decision is reversible at the cost of re-implementing the surface only.

**Options.** (A) Standard library only. (B) Gin for the surface.

**Evidence.** Behaviour: Gin's defaults diverge from the contract in three probed ways (unknown fields accepted, body bound absent, validator-shaped messages), each requiring override work (Chapter 21's table). Performance: measured parity within noise on identical handler logic (524 µs vs 442 µs per list call, shared machine, allocations identical) — not a deciding factor at this scale. Weight: 10.2 MB / 205 packages (stdlib) versus 31.7 MB / 323 packages (Gin); 56 modules enter the supply chain with Gin. Ecosystem: Gin's middleware ecosystem is large but this service needs none of it beyond what Chapter 14 built in ~150 lines. Team: no prior Gin fluency; stdlib knowledge transfers to every future Go codebase.

**Decision.** Option A — standard library for this service.

**Consequences accepted.** We hand-maintain routing-adjacent conveniences Gin would provide; if the API grows to many resource families or needs the ecosystem (websockets tooling, contributed middleware), this ADR should be revisited with the port evidence from Chapters 20–21 as the starting point. The port remains in the tree as the comparison baseline.

### Appendix C — Glossary

- **Atomic write** — replacing a file by writing a complete temporary file and renaming it over the target, so readers never observe partial content.
- **Black-box test** — a test that exercises the assembled system only through its public interface (here, HTTP).
- **Body (request/response)** — the payload bytes of an HTTP message; on the request side, a one-shot stream.
- **Envelope** — this API's single error shape: `{"error":{"code","message","details?"}}`.
- **Handler** — anything implementing `http.Handler` (`ServeHTTP`); the unit that answers a request.
- **Idempotent** — repeatable with the same end state as a single application (PUT, DELETE; not POST).
- **Middleware** — a function wrapping a handler to add behaviour before/after/around it.
- **Mux (ServeMux)** — the standard library's request router; matches method+path patterns to handlers.
- **Pattern** — a route declaration: optional method and host plus a segmented path with literals, `{param}`, `{rest...}`, `{$}`.
- **Race detector** — Go's runtime data-race instrumentation, enabled with `-race`.
- **Safe method** — a method that does not change state (GET, HEAD); freely retryable and prefetchable.
- **Sentinel error** — a package-level error value (e.g. `ErrNotFound`) compared with `errors.Is`.
- **Slow-loris** — an attack trickling request bytes to hold connections open; bounded by `ReadHeaderTimeout`.
- **Strict decoding** — bounded body, unknown fields rejected, exactly one JSON value, typed error classification.

### Appendix D — Cheat sheet

```
Server:      srv := &http.Server{Addr, Handler: mux,
               ReadHeaderTimeout: 5s, WriteTimeout: 15s, IdleTimeout: 60s}
Routes:      mux.HandleFunc("GET /tasks/{id}", h.get)   // {id}=1 segment
             mux.HandleFunc("GET /files/{p...}", h.f)  // {p...}=rest
             r.PathValue("id")
Write JSON:  marshal to buffer FIRST, then Header().Set("Content-Type",
             "application/json"), WriteHeader(status), Write(bytes)
Strict read: MaxBytesReader(1MiB) + DisallowUnknownFields + Decode
             + second Decode must be io.EOF
Envelope:    {"error":{"code":"not_found","message":"task not found"}}
Statuses:    create 201+Location · replace 200 · delete 204 then 404
             bad body/params 400 · validation 400+details · huge 413
Middleware:  RequestID → Logging → Recovery → Timeout → mux
             (logging OUTSIDE recovery, or panics vanish from logs)
Atomic save: temp in SAME dir → Write → Sync → Close → Rename
Shutdown:    signal.NotifyContext → srv.Shutdown(10s ctx) →
             ErrServerClosed is SUCCESS
Config:      flags > env (TASKD_*) > defaults; log the result
Tests:       go test -race -cover ./... · recorder for contracts,
             httptest.NewServer for wire truth, black-box for assembly
```

### Appendix E — Command reference

```sh
go run ./cmd/taskd [-addr :8080] [-data tasks.json]
TASKD_ADDR=:9000 TASKD_DATA=/tmp/t.json go run ./cmd/taskd
go build ./...                     # compile everything
gofmt -l .                         # list unformatted files (want: none)
go vet ./...                       # static checks
go test ./...                      # unit + handler tests
go test -race -cover ./...         # the standard gate
go test -run TestBlackBox ./internal/tasks/
go test -bench . -benchmem ./cmd/taskd-gin/
go list -m all                     # module graph
go list -deps ./cmd/taskd | wc -l  # transitive package count
curl -s -i http://localhost:8080/tasks
curl -s -X POST localhost:8080/tasks -d '{"title":"x"}'
curl -s -X POST localhost:8080/tasks -d '{"title":"x","admin":true}'  # 400
kill -TERM <pid>                   # graceful shutdown drill
kill -KILL <pid>                   # crash test for the store
```

### Appendix F — Troubleshooting guide

- *`address already in use` on startup.* An earlier server still holds the port. Find it (`ss -ltnp | grep 8080` or `lsof -i :8080`), stop it, retry. Do not "fix" by changing ports habitually — you will end up probing the wrong server.
- **Route answers 404 but the handler exists.** The pattern and the request differ: check the method in the pattern, trailing slashes, and that you registered on the mux actually being served (not a second mux, not the global one). Probe with a wrong method: a 405 proves the path exists.
- **405 where you expected the handler.** The path matched a pattern with other methods. The `Allow` header lists exactly which — compare it with your route table.
- **Registration panic naming two patterns.** They overlap with equal specificity (often `{id}` versus `{taskID}`). One canonical name; see Chapter 8.
- **Client sees 200 but the handler "set" 201/404.** Something wrote before `WriteHeader` — an early `Fprintln`, a stray log-to-writer, a middleware. Chapter 4's law; find the first write.
- **Header set but absent on the wire.** Same cause as above: set after the first write. Or the recorder-wrapper hid it — check middleware order.
- **JSON body decodes to zero values with no error.** The body was empty, already consumed (double read, Chapter 3), or field names/tags mismatch silently without strict decoding. Log the raw body length in development; use the strict decoder.
- *`null` instead of `[]` in list responses.* Nil slice. Normalise at the handler (Chapter 6 guard).
- **Data "disappears" after restart.** Save errors swallowed, the data file path differs between runs (relative path + different working directory — print the absolute path at startup), or the process was killed during a naive write. Chapters 17–18.
- **Server hangs on shutdown.** A connection is wedged and `Shutdown` has no deadline, or a handler ignores its context (Chapter 15). Bound the drain; escalate to `Close`.
- **Tests pass individually, fail together.** Shared state: a global mux, a shared data file, or package-level store. Fresh fixtures per test (Chapter 5/23).
- **Race detector fires in the store.** A method path missing the lock — usually `List` reading the map while `Create` writes. Every method takes the lock; reads take `RLock` (Chapter 17).

### Appendix G — What to review if you are stuck

| Symptom in your work | Revisit |
| Server "works" but behaves oddly under slow clients; timeouts unclear | Chapter 1 |
| Routes colliding, or handlers hard to test | Chapter 2 (owned mux, handler styles) |
| Bodies empty, truncated, or read twice | Chapter 3 |
| Wrong statuses, missing headers, sniffed content types | Chapter 4 |
| Tests flaky, or passing while the service is broken | Chapters 5, 23 |
| `null` lists; corrupt 200s on encode failure | Chapter 6 |
| Route table arguments; verbs in paths | Chapter 7 |
| Pattern panics; precedence surprises | Chapter 8 |
| Pagination/filter bugs; absent-versus-false confusion | Chapter 9 |
| Any battery case mishandled | Chapter 10 |
| Clients parsing prose; two error dialects; leaks | Chapter 11 |
| Validation loops (one problem per round trip); byte-count limits | Chapter 12 |
| PUT behaving like PATCH; delete semantics argued | Chapter 13 |
| Panics invisible in logs; status recorded as 0 | Chapter 14 |
| Timeouts "not working"; context stored or ignored | Chapter 15 |
| Handlers welded to a store; fakes impossible | Chapter 16 |
| Data loss on crash/restart; race warnings | Chapter 17 |
| Imports of internal refused; config mysteries | Chapter 18 |
| Deploys severing requests; exit code 1 on clean stops | Chapter 19 |
| Gin port drifting from the contract | Chapters 20–21 |
| Framework debate going in circles | Chapter 22 (write the ADR) |
| Mock practical below the pass line | The scheme's per-area chapters, then re-sit Chapter 24 |

### Appendix H — The complete reference implementation

The project's full source, as verified (Go 1.27.3; `go test -race ./...` passing; statement coverage 77.7% on `internal/tasks`). Read it after Chapter 23 as the assembled answer to the course project specification.

#### `cmd/taskd/main.go`

```go
// Command taskd is the task manager REST service: the Semester 1
// running project delivered as an HTTP service (GO106 project).
//
// Run:
//
//	go run ./cmd/taskd -addr :8080 -data tasks.json
//
// Configuration precedence: flags override environment variables
// (TASKD_ADDR, TASKD_DATA), which override the built-in defaults.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"taskmanager/internal/tasks"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	addr := flag.String("addr", envOr("TASKD_ADDR", ":8080"), "listen address")
	dataFile := flag.String("data", envOr("TASKD_DATA", "tasks.json"), "task data file (JSON)")
	flag.Parse()

	store, err := tasks.OpenFileStore(*dataFile)
	if err != nil {
		slog.Error("open store", "err", err)
		os.Exit(1)
	}

	h := &tasks.Handlers{Store: store}
	mux := http.NewServeMux()
	h.Routes(mux)

	// Chain order (outermost first): RequestID → Logging → Recovery →
	// Timeout → mux. RequestID is outermost so the ID exists before
	// anything logs. Logging wraps Recovery — not the other way round —
	// so when Recovery converts a panic into a 500, the write passes
	// through Logging's status recorder and the request is logged with
	// status 500. (Chapter 14 demonstrates the broken arrangement.)
	handler := tasks.Chain(mux,
		tasks.RequestID,
		tasks.Logging,
		tasks.Recovery,
		tasks.Timeout(10*time.Second),
	)

	srv := &http.Server{
		Addr:    *addr,
		Handler: handler,
		// No ReadTimeout: it would kill slow uploads wholesale.
		// ReadHeaderTimeout bounds header trickling (Slowloris),
		// WriteTimeout bounds the whole response, IdleTimeout reaps
		// keep-alive connections nobody is using.
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Shutdown is driven by signal context: SIGINT (Ctrl+C) or
	// SIGTERM (orchestrators, systemd). Shutdown stops the listener,
	// lets in-flight requests finish, and closes idle connections.
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("taskd listening", "addr", *addr, "data", *dataFile)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("serve", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutdown signal received; draining in-flight requests")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed; forcing close", "err", err)
		_ = srv.Close()
	}
	slog.Info("taskd stopped cleanly")
}
```

#### `internal/tasks/task.go`

```go
// Package tasks implements the task manager's domain type, storage seam,
// HTTP handlers, and middleware. Handlers depend only on the TaskStore
// interface, never on a concrete store.
package tasks

import (
	"errors"
	"time"
)

// Task is the domain type and the JSON wire contract in one. The struct
// tags are the API: renaming a tag renames the field for every client.
type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// ErrNotFound is the sentinel a store returns when an ID does not exist.
// Handlers translate it to a 404 with errors.Is, never by string matching.
var ErrNotFound = errors.New("task not found")

// TaskStore is the seam between the HTTP layer and persistence.
// GO201 replaces the file implementation behind this interface with
// PostgreSQL; no handler changes.
type TaskStore interface {
	List(done *bool, limit, offset int) []Task
	Get(id int64) (Task, error)
	Create(title string) (Task, error)
	Update(id int64, title string, done bool) (Task, error)
	Delete(id int64) error
}
```

#### `internal/tasks/filestore.go`

```go
package tasks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// FileStore persists the whole task collection in one JSON file.
// A sync.RWMutex guards all state: HTTP handlers run concurrently
// (one goroutine per connection), so the store must be safe by design.
type FileStore struct {
	mu     sync.RWMutex
	path   string
	nextID int64
	tasks  map[int64]Task
}

// OpenFileStore loads the collection from path, or starts empty if the
// file does not exist yet. A corrupt file is a startup error, never a
// silently emptied collection.
func OpenFileStore(path string) (*FileStore, error) {
	s := &FileStore{path: path, nextID: 1, tasks: make(map[int64]Task)}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read data file: %w", err)
	}
	var loaded []Task
	if err := json.Unmarshal(data, &loaded); err != nil {
		return nil, fmt.Errorf("parse data file %s: %w", path, err)
	}
	for _, t := range loaded {
		s.tasks[t.ID] = t
		if t.ID >= s.nextID {
			s.nextID = t.ID + 1
		}
	}
	return s, nil
}

// saveLocked writes the collection atomically: write a temp file in the
// same directory, fsync it, then rename over the target. Rename within
// one filesystem is atomic, so a crash leaves either the old file or
// the new file — never a torn one. Caller must hold s.mu (write lock).
func (s *FileStore) saveLocked() error {
	list := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		list = append(list, t)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("encode tasks: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}

func (s *FileStore) List(done *bool, limit, offset int) []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		if done != nil && t.Done != *done {
			continue
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if offset > len(out) {
		offset = len(out)
	}
	out = out[offset:]
	if limit >= 0 && limit < len(out) {
		out = out[:limit]
	}
	return out
}

func (s *FileStore) Get(id int64) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return t, nil
}

func (s *FileStore) Create(title string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Task{ID: s.nextID, Title: title, CreatedAt: time.Now().UTC()}
	s.tasks[t.ID] = t
	if err := s.saveLocked(); err != nil {
		delete(s.tasks, t.ID) // roll back: memory must not claim what disk refused
		return Task{}, err
	}
	s.nextID++
	return t, nil
}

func (s *FileStore) Update(id int64, title string, done bool) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	t.Title = title
	t.Done = done
	s.tasks[id] = t
	if err := s.saveLocked(); err != nil {
		return Task{}, err
	}
	return t, nil
}

func (s *FileStore) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.tasks, id)
	if err := s.saveLocked(); err != nil {
		return err
	}
	return nil
}
```

#### `internal/tasks/handlers.go`

```go
package tasks

import (
	"errors"
	"net/http"
	"strconv"
)

// Handlers is a struct carrying its dependencies — the store and
// nothing global. That is what makes the handlers testable with a
// fake store and an httptest recorder.
type Handlers struct {
	Store TaskStore
}

// Routes registers the full API route table on mux using Go 1.22+
// method patterns and path parameters.
func (h *Handlers) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /tasks", h.listTasks)
	mux.HandleFunc("POST /tasks", h.createTask)
	mux.HandleFunc("GET /tasks/{id}", h.getTask)
	mux.HandleFunc("PUT /tasks/{id}", h.updateTask)
	mux.HandleFunc("DELETE /tasks/{id}", h.deleteTask)
}

func (h *Handlers) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// parseID extracts and validates the {id} path value. A non-numeric
// ID can never exist, so it is a 404, not a 400: the resource named
// by the URL is simply not there.
func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, notFound()
	}
	return id, nil
}

// queryParams parses the list endpoint's query parameters with
// documented defaults: done (absent = no filter), limit (default 50,
// max 200), offset (default 0). Unparsable values are a 400.
func queryParams(r *http.Request) (done *bool, limit, offset int, err error) {
	q := r.URL.Query()
	limit, offset = 50, 0
	if s := q.Get("done"); s != "" {
		b, e := strconv.ParseBool(s)
		if e != nil {
			return nil, 0, 0, badRequest("query parameter done must be true or false")
		}
		done = &b
	}
	if s := q.Get("limit"); s != "" {
		n, e := strconv.Atoi(s)
		if e != nil || n < 1 {
			return nil, 0, 0, badRequest("query parameter limit must be a positive integer")
		}
		if n > 200 {
			n = 200
		}
		limit = n
	}
	if s := q.Get("offset"); s != "" {
		n, e := strconv.Atoi(s)
		if e != nil || n < 0 {
			return nil, 0, 0, badRequest("query parameter offset must be a non-negative integer")
		}
		offset = n
	}
	return done, limit, offset, nil
}

func (h *Handlers) listTasks(w http.ResponseWriter, r *http.Request) {
	done, limit, offset, err := queryParams(r)
	if err != nil {
		writeError(w, err)
		return
	}
	list := h.Store.List(done, limit, offset)
	if list == nil {
		list = []Task{} // JSON [] rather than null: the contract is a list
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": list})
}

func (h *Handlers) createTask(w http.ResponseWriter, r *http.Request) {
	var in taskInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, err)
		return
	}
	if problems := in.validate(); len(problems) > 0 {
		writeError(w, validationError(problems))
		return
	}
	t, err := h.Store.Create(in.Title)
	if err != nil {
		writeError(w, internal(err))
		return
	}
	w.Header().Set("Location", "/tasks/"+strconv.FormatInt(t.ID, 10))
	writeJSON(w, http.StatusCreated, t)
}

func (h *Handlers) getTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	t, err := h.Store.Get(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, notFound())
		return
	}
	if err != nil {
		writeError(w, internal(err))
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handlers) updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var in taskInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, err)
		return
	}
	if problems := in.validate(); len(problems) > 0 {
		writeError(w, validationError(problems))
		return
	}
	// PUT is a full replacement: both fields come from the body.
	t, err := h.Store.Update(id, in.Title, in.Done)
	if errors.Is(err, ErrNotFound) {
		writeError(w, notFound())
		return
	}
	if err != nil {
		writeError(w, internal(err))
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handlers) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	err = h.Store.Delete(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, notFound())
		return
	}
	if err != nil {
		writeError(w, internal(err))
		return
	}
	// 204: success with deliberately no body. Repeated DELETEs return
	// 404 — the resource is gone, and the envelope says so.
	w.WriteHeader(http.StatusNoContent)
}
```

#### `internal/tasks/decode.go`

```go
package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

// apiError is the single error envelope every error response in this
// API uses. Clients program against Code; Message is for humans;
// Details carries field-level validation messages when present.
type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

// appError couples an HTTP status with an envelope. Handlers return
// these from helpers; writeError performs the actual write, once.
type appError struct {
	status int
	code   string
	msg    string
	detail map[string]string
}

func (e *appError) Error() string { return e.msg }

func badRequest(msg string) *appError {
	return &appError{status: http.StatusBadRequest, code: "bad_request", msg: msg}
}

func notFound() *appError {
	return &appError{status: http.StatusNotFound, code: "not_found", msg: "task not found"}
}

func internal(err error) *appError {
	return &appError{status: http.StatusInternalServerError, code: "internal", msg: "internal server error"}
}

// writeJSON marshals into a buffer first, then writes header and body.
// If marshaling fails, nothing has been written yet, so a clean 500
// envelope is still possible. Streaming with json.Encoder directly to
// the ResponseWriter cannot make that promise.
func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		slog.Error("marshal response", "err", err)
		data = []byte(`{"error":{"code":"internal","message":"internal server error"}}`)
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

// writeError logs the real cause for 5xx and answers every error in
// the envelope. The internal error text never reaches the client.
func writeError(w http.ResponseWriter, err error) {
	var ae *appError
	if !errors.As(err, &ae) {
		ae = internal(err)
	}
	if ae.status >= 500 {
		slog.Error("request failed", "err", err)
	}
	writeJSON(w, ae.status, errorResponse{Error: apiError{
		Code: ae.code, Message: ae.msg, Details: ae.detail,
	}})
}

// maxBodyBytes caps every JSON request body this API accepts.
const maxBodyBytes = 1 << 20 // 1 MiB

// decodeJSON strictly decodes exactly one JSON value from the request
// body into dst. Every failure mode is a distinct 400: empty body,
// malformed JSON, wrong types, unknown fields, oversized body, and
// trailing data after the first value are not the same mistake and
// the client deserves to know which one it made.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return badRequest("request body is empty")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &maxErr):
			return &appError{status: http.StatusRequestEntityTooLarge,
				code: "body_too_large", msg: "request body exceeds 1 MiB"}
		case errors.As(err, &typeErr):
			if typeErr.Field == "" {
				return badRequest("request body has the wrong shape")
			}
			return badRequest(fmt.Sprintf("field %q has the wrong type", typeErr.Field))
		case errors.Is(err, io.EOF):
			return badRequest("request body is empty")
		case strings.HasPrefix(err.Error(), "json: unknown field"):
			// The stdlib reports unknown fields as an untyped error;
			// its message names only the offending field, which is
			// safe — and useful — to show the client.
			return badRequest(err.Error())
		default:
			return badRequest("request body is not valid JSON")
		}
	}
	// Exactly one JSON value: a second Decode must hit EOF.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return badRequest("request body must contain a single JSON value")
	}
	return nil
}
```

#### `internal/tasks/validate.go`

```go
package tasks

import "strings"

// Validation rules for task input live in one place, separate from
// decoding: decoding checks the SHAPE of the JSON (types, unknown
// fields), validation checks its MEANING (a title exists and is a
// sane length). Field keys in the returned map are JSON field names.
const (
	maxTitleLen = 200
)

type taskInput struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func (in taskInput) validate() map[string]string {
	problems := make(map[string]string)
	title := strings.TrimSpace(in.Title)
	if title == "" {
		problems["title"] = "title is required"
	} else if len([]rune(title)) > maxTitleLen {
		problems["title"] = "title must be at most 200 characters"
	}
	return problems
}

func validationError(problems map[string]string) *appError {
	return &appError{
		status: 400,
		code:   "validation_failed",
		msg:    "request failed validation",
		detail: problems,
	}
}
```

#### `cmd/taskd-gin/main.go` — the Gin port

```go
// Command taskd-gin is the Gin port of the task manager service
// (chapters 20–21). It lives in the same module as cmd/taskd — which
// is also why it may import internal/tasks: an internal package is
// importable only inside its own module tree (chapter 18).
//
// The Gin port of the task manager service.
// The store, the validation rules, and the error envelope are the
// project's own — only the HTTP surface changes. A client cannot
// tell which implementation answered: that is the acceptance test.
package main

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"taskmanager/internal/tasks"
)

// envelope writes the project's error shape from a Gin handler.
// Gin's own default error JSON looks different; keeping the contract
// identical across implementations is deliberate extra work, and
// chapter 21 prices it honestly.
func envelope(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}

type server struct {
	store tasks.TaskStore
}

func (s *server) routes() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery()) // Gin's recovery: a 500 with an empty body, not our envelope

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/tasks", s.list)
	r.POST("/tasks", s.create)
	r.GET("/tasks/:id", s.get)
	r.PUT("/tasks/:id", s.update)
	r.DELETE("/tasks/:id", s.remove)
	return r
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		envelope(c, http.StatusNotFound, "not_found", "task not found")
		return 0, false
	}
	return id, true
}

func (s *server) list(c *gin.Context) {
	var done *bool
	if raw := c.Query("done"); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			envelope(c, http.StatusBadRequest, "bad_request", "query parameter done must be true or false")
			return
		}
		done = &b
	}
	list := s.store.List(done, 50, 0)
	if list == nil {
		list = []tasks.Task{}
	}
	c.JSON(http.StatusOK, gin.H{"tasks": list})
}

type taskInput struct {
	Title string `json:"title" binding:"required"`
	Done  bool   `json:"done"`
}

func (s *server) create(c *gin.Context) {
	var in taskInput
	// ShouldBindJSON is convenient and dangerous in equal measure:
	// it does not reject unknown fields, and its error text is
	// framework-shaped. Chapter 21 compares it with the project's
	// strict decoder; here we keep Gin's way to feel the difference.
	if err := c.ShouldBindJSON(&in); err != nil {
		envelope(c, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	t, err := s.store.Create(in.Title)
	if err != nil {
		envelope(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.Header("Location", "/tasks/"+strconv.FormatInt(t.ID, 10))
	c.JSON(http.StatusCreated, t)
}

func (s *server) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	t, err := s.store.Get(id)
	if errors.Is(err, tasks.ErrNotFound) {
		envelope(c, http.StatusNotFound, "not_found", "task not found")
		return
	}
	if err != nil {
		envelope(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.JSON(http.StatusOK, t)
}

func (s *server) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in taskInput
	if err := c.ShouldBindJSON(&in); err != nil {
		envelope(c, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	t, err := s.store.Update(id, in.Title, in.Done)
	if errors.Is(err, tasks.ErrNotFound) {
		envelope(c, http.StatusNotFound, "not_found", "task not found")
		return
	}
	if err != nil {
		envelope(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.JSON(http.StatusOK, t)
}

func (s *server) remove(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := s.store.Delete(id); err != nil {
		if errors.Is(err, tasks.ErrNotFound) {
			envelope(c, http.StatusNotFound, "not_found", "task not found")
			return
		}
		envelope(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.Status(http.StatusNoContent)
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	store, err := tasks.OpenFileStore("tasks-gin.json")
	if err != nil {
		log.Fatal(err)
	}
	s := &server{store: store}
	log.Print("gin port listening on :18095")
	log.Fatal(http.ListenAndServe(":18095", s.routes()))
}
```

#### The reference implementation's tests

#### `internal/tasks/handlers_test.go`

```go
package tasks

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeStore is a hand-written fake implementing TaskStore with a fixed
// data set. GO104's rule applies: prefer a fake you can read over a
// mock you must configure.
type fakeStore struct {
	tasks map[int64]Task
	next  int64
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		tasks: map[int64]Task{
			1: {ID: 1, Title: "Write the outline", Done: true},
			2: {ID: 2, Title: "Build the service"},
		},
		next: 3,
	}
}

func (f *fakeStore) List(done *bool, limit, offset int) []Task {
	out := []Task{}
	for _, t := range f.tasks {
		if done != nil && t.Done != *done {
			continue
		}
		out = append(out, t)
	}
	if offset > len(out) {
		return []Task{}
	}
	out = out[offset:]
	if limit >= 0 && limit < len(out) {
		out = out[:limit]
	}
	return out
}

func (f *fakeStore) Get(id int64) (Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return t, nil
}

func (f *fakeStore) Create(title string) (Task, error) {
	t := Task{ID: f.next, Title: title}
	f.next++
	f.tasks[t.ID] = t
	return t, nil
}

func (f *fakeStore) Update(id int64, title string, done bool) (Task, error) {
	if _, ok := f.tasks[id]; !ok {
		return Task{}, ErrNotFound
	}
	t := Task{ID: id, Title: title, Done: done}
	f.tasks[id] = t
	return t, nil
}

func (f *fakeStore) Delete(id int64) error {
	if _, ok := f.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(f.tasks, id)
	return nil
}

func testServer(t *testing.T) http.Handler {
	t.Helper()
	h := &Handlers{Store: newFakeStore()}
	mux := http.NewServeMux()
	h.Routes(mux)
	return mux
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHandlerContracts(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantCode   string // error envelope code; "" means success body
	}{
		{"health", "GET", "/health", "", 200, ""},
		{"list", "GET", "/tasks", "", 200, ""},
		{"list filter done", "GET", "/tasks?done=true", "", 200, ""},
		{"list bad done", "GET", "/tasks?done=banana", "", 400, "bad_request"},
		{"list bad limit", "GET", "/tasks?limit=-1", "", 400, "bad_request"},
		{"get one", "GET", "/tasks/1", "", 200, ""},
		{"get missing", "GET", "/tasks/99", "", 404, "not_found"},
		{"get non-numeric", "GET", "/tasks/abc", "", 404, "not_found"},
		{"create", "POST", "/tasks", `{"title":"New task"}`, 201, ""},
		{"create empty title", "POST", "/tasks", `{"title":"  "}`, 400, "validation_failed"},
		{"create malformed", "POST", "/tasks", `{"title":`, 400, "bad_request"},
		{"create unknown field", "POST", "/tasks", `{"title":"x","bogus":1}`, 400, "bad_request"},
		{"create trailing data", "POST", "/tasks", `{"title":"x"} {"title":"y"}`, 400, "bad_request"},
		{"create wrong type", "POST", "/tasks", `{"title":42}`, 400, "bad_request"},
		{"create empty body", "POST", "/tasks", "", 400, "bad_request"},
		{"update", "PUT", "/tasks/2", `{"title":"Updated","done":true}`, 200, ""},
		{"update missing", "PUT", "/tasks/99", `{"title":"x"}`, 404, "not_found"},
		{"delete", "DELETE", "/tasks/2", "", 204, ""},
		{"delete missing", "DELETE", "/tasks/99", "", 404, "not_found"},
		{"wrong method on item", "PATCH", "/tasks/1", "", 405, ""},
		{"unknown route", "GET", "/nope", "", 404, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := testServer(t) // fresh state per case: DELETE must not poison later cases
			rec := do(t, h, tc.method, tc.path, tc.body)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.wantCode != "" {
				var env errorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
					t.Fatalf("error body is not the envelope: %v (%s)", err, rec.Body)
				}
				if env.Error.Code != tc.wantCode {
					t.Errorf("envelope code = %q, want %q", env.Error.Code, tc.wantCode)
				}
			}
		})
	}
}

func TestCreateSetsLocationAndRoundTrips(t *testing.T) {
	h := testServer(t)
	rec := do(t, h, "POST", "/tasks", `{"title":"Round trip"}`)
	if rec.Code != 201 {
		t.Fatalf("create status = %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if loc != "/tasks/3" {
		t.Fatalf("Location = %q, want /tasks/3", loc)
	}
	rec = do(t, h, "GET", loc, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Round trip") {
		t.Errorf("GET %s = %d %s", loc, rec.Code, rec.Body)
	}
}

func TestDeleteIsIdempotentInEffect(t *testing.T) {
	h := testServer(t)
	if rec := do(t, h, "DELETE", "/tasks/1", ""); rec.Code != 204 {
		t.Fatalf("first delete = %d", rec.Code)
	}
	// Second delete: the effect (resource gone) is identical, the
	// status is 404 — the API's documented choice.
	if rec := do(t, h, "DELETE", "/tasks/1", ""); rec.Code != 404 {
		t.Fatalf("second delete = %d, want 404", rec.Code)
	}
	if rec := do(t, h, "GET", "/tasks/1", ""); rec.Code != 404 {
		t.Fatalf("get after delete = %d, want 404", rec.Code)
	}
}
```

#### `internal/tasks/filestore_test.go`

```go
package tasks

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestFileStoreRestartPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")

	s1, err := OpenFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	created, err := s1.Create("Survive the restart")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s1.Update(created.ID, "Survive the restart", true); err != nil {
		t.Fatal(err)
	}

	// A second store over the same file simulates a process restart.
	s2, err := OpenFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s2.Get(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Survive the restart" || !got.Done {
		t.Errorf("after restart: %+v", got)
	}
	// IDs must not be reused after restart (nextID restored from data).
	next, err := s2.Create("Second generation")
	if err != nil {
		t.Fatal(err)
	}
	if next.ID == created.ID {
		t.Errorf("ID %d reused after restart", next.ID)
	}
}

func TestFileStoreNotFound(t *testing.T) {
	s, err := OpenFileStore(filepath.Join(t.TempDir(), "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get missing: err = %v, want ErrNotFound", err)
	}
	if err := s.Delete(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete missing: err = %v, want ErrNotFound", err)
	}
}

func TestFileStoreCorruptFileIsAStartupError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("{torn json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenFileStore(path); err == nil {
		t.Error("corrupt data file must fail startup, not start empty")
	}
}

// TestFileStoreConcurrentAccess hammers the store from many goroutines
// exactly as concurrent HTTP handlers do. Run with -race: any finding
// fails the test run. It also proves no task is lost under contention.
func TestFileStoreConcurrentAccess(t *testing.T) {
	s, err := OpenFileStore(filepath.Join(t.TempDir(), "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	const workers = 16
	const perWorker = 25
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				created, err := s.Create("concurrent task")
				if err != nil {
					t.Error(err)
					return
				}
				if _, err := s.Get(created.ID); err != nil {
					t.Error(err)
					return
				}
				_ = s.List(nil, 10, 0)
			}
		}()
	}
	wg.Wait()
	if got := len(s.List(nil, -1, 0)); got != workers*perWorker {
		t.Errorf("stored %d tasks, want %d (lost writes under concurrency)", got, workers*perWorker)
	}
}
```
