## Chapter 5 — Testing handlers with `httptest`

**Objectives.** By the end of this session you can test handlers without a network using `httptest`, choose correctly between `ResponseRecorder` and a real test server, and apply GO104's table-driven discipline to Week 1's endpoints with the race detector and coverage running.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### Two instruments, two kinds of truth

`net/http/httptest` gives you two ways to exercise a handler:

*`httptest.ResponseRecorder`* is an in-memory `ResponseWriter`. You build a request with `httptest.NewRequest`, call your handler's `ServeHTTP(rec, req)` directly, and inspect `rec.Code`, `rec.Header()`, and `rec.Body`. No sockets, no ports, no server goroutines: fast, deterministic, and precise. It is the right instrument for the great majority of handler tests.

*`httptest.NewServer(handler)`* starts a real server on a real (random) port, with the server's own goroutines, timeouts and connection handling. It can catch what the recorder cannot: response details the real server adds or changes (a `Date` header always; content-type sniffing behaviour in odd cases), client-visible behaviour over a connection, and anything involving actual concurrency against the server. It costs more per test and can flake on a loaded machine if written carelessly.

The professional habit: test logic and contracts through the whole mux with the recorder; keep a thin layer of real-server tests (the black-box suite in Chapter 23 is the grown-up version) to prove the assembled thing works over the wire.

Test **through the mux**, not only the bare handler, whenever the routing is part of the behaviour — a handler that works while its pattern is wrong is a production incident the recorder-through-mux would have caught at the "wrong method" row.

#### The table is the test suite

GO104's discipline applies unchanged: one table of cases (name, method, path, body, expected status, expected body fragment), one loop, fresh state per case when cases mutate things. Handler tests assert **behaviour** — status and decoded body — not implementation trivia like "handler called store twice", except where a call pattern is itself the contract (Chapter 23 discusses the boundary).

Coverage is a floor-finder, not a target: run `go test -cover` and read the uncovered handlers as a list of untested behaviour, not as a score to game.

### Worked example 1: recorder tests and one real-server test

The program under test (a two-route server, kept tiny so the tests are the story):

```go
package main

import (
	"fmt"
	"net/http"
	"time"
)

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "pong")
	})
	mux.HandleFunc("GET /teapot", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		fmt.Fprintln(w, "short and stout")
	})
	return mux
}

func main() {
	srv := &http.Server{Addr: ":18085", Handler: routes(), ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("listening on :18085 — run: go test ./... in another terminal")
	if err := srv.ListenAndServe(); err != nil {
		fmt.Println("server error:", err)
	}
}
```

The tests — note the last two cases, which test routing and absence, not handlers:

```go
func TestRoutesWithRecorder(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"ping", "GET", "/ping", 200, "pong"},
		{"teapot", "GET", "/teapot", 418, "short and stout"},
		{"wrong method", "POST", "/ping", 405, ""},
		{"missing route", "GET", "/absent", 404, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			routes().ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

func TestRoutesWithRealServer(t *testing.T) {
	srv := httptest.NewServer(routes())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || strings.TrimSpace(string(body)) != "pong" {
		t.Errorf("got %d %q", resp.StatusCode, body)
	}
}
```

Real captured run:

```sh
$ go test -v ./...
=== RUN   TestRoutesWithRecorder/ping
=== RUN   TestRoutesWithRecorder/teapot
=== RUN   TestRoutesWithRecorder/wrong_method
=== RUN   TestRoutesWithRecorder/missing_route
--- PASS: TestRoutesWithRecorder (0.00s)
--- PASS: TestRoutesWithRealServer (0.01s)
PASS
ok      codecheck/ch05ex1   0.092s
```


#### Worked example 1 — the test file in full

```go
package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Recorder-based, table-driven: the GO104 discipline applied to
// handlers. Each case runs the same handler through the whole mux,
// so routing is tested too, not just the handler function.
func TestRoutesWithRecorder(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"ping", "GET", "/ping", 200, "pong"},
		{"teapot", "GET", "/teapot", 418, "short and stout"},
		{"wrong method", "POST", "/ping", 405, ""},
		{"missing route", "GET", "/absent", 404, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			routes().ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

// Real-server test: what the recorder cannot prove — bytes on an
// actual connection, with the server's own goroutines and timeouts.
func TestRoutesWithRealServer(t *testing.T) {
	srv := httptest.NewServer(routes())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || strings.TrimSpace(string(body)) != "pong" {
		t.Errorf("got %d %q", resp.StatusCode, body)
	}
}
```

### Guided lab: test Week 1's endpoints

1. In the project, add handler tests for the routes you have so far (`/health`, `/version`, plus the scratch contract endpoints from Chapter 4 if you kept them): success, wrong method, malformed request where one exists.
2. Run with the full discipline: `go test -race -cover ./...`. Record the coverage figure for the handler code; the milestone bar is at least 70% on handler code.


> ***Guided lab.***
>
> Checkpoint: `go test -race -cover ./...` is green, and you can name one behaviour the real-server test proves that a recorder test cannot.


3. Answer Weekly Checkpoint Quiz 1 (in the quizzes section of this pack) before the next session.

### Practice exercises

1. **(core)** Add a `GET /sum?a=&b=` endpoint that adds two integers (400 on a missing or non-integer parameter) and table-test it: simple, negative, missing parameter, non-numeric.
2. **(core)** Add a test that asserts a **header** — the JSON content type on a JSON endpoint — through the recorder.
3. **(core)** Write one real-server test asserting something only the wire shows (the `Date` header is the reliable example). In a comment, state the general rule your example illustrates.
4. **(stretch)** Take one existing recorder test and convert it to run against `httptest.NewServer`. Write two sentences on what changed in the test's power and what it cost.

### Common errors and pitfalls

- **Testing the handler, forgetting the mux.** A test that calls the handler function directly passes even when the route pattern is wrong. Serve through the mux.
- **Shared state between table cases.** A case that deletes the resource a later case needs makes the suite order-dependent. Fresh fixture per case (Chapter 23's suite rebuilds per test for the same reason).
- **Asserting on exact full-body strings for JSON.** Key order and whitespace become false failures. Decode the body and assert on fields (Chapter 11's tests do), except where the byte-level contract is genuinely the point.
- *Skipping `-race` because "handlers are simple".* Handlers are where concurrency arrives (Chapter 1). The race detector costs seconds and catches the class of bug that otherwise surfaces at 3 a.m.

### Session summary

Recorder tests give fast, precise contract checks and should run through the mux; real-server tests prove wire behaviour and assembly. The table-driven shape from GO104 carries over unchanged, and `-race` plus `-cover` are part of the definition of "tested" from this week onward.


> ***Key points.***
>
> 
> - Recorder for contracts and logic; real server for wire truth.
> - Test through the mux — routing is behaviour.
> - Assert status + decoded body, not implementation trivia.
> - `go test -race -cover` is the standard run, not a special occasion.
> 


### Recommended videos

- **Testing HTTP Handlers in Go** — Lanre Adelowo — https://www.youtube.com/watch?v=ZkReUK36B8Y — a livestream recording (runtime not exposed on the video page). Watch for the recorder-and-mock approach applied to a task API — the same shape as this chapter's lab, from another practitioner's hand.
