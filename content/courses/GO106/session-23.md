## Chapter 23 — End-to-end testing and hardening pass

**Objectives.** By the end of this session you can write black-box tests that treat the assembled service as a client sees it; run a structured hardening pass over the whole service; and state the project's acceptance criteria as executable checks.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### Testing from outside

Every earlier test knew something about the implementation: handler tests import the package; store tests construct the store. A **black-box** suite knows only what a client knows: an address, HTTP, and the contract. It assembles the real pieces — real store (on a temporary file), real mux, real middleware chain — serves them through `httptest.NewServer`, and speaks only HTTP. Its value is precisely its ignorance: wiring mistakes (a route registered on the wrong mux, a middleware missing, a store pointed at the wrong file) are invisible to unit tests and obvious to a client.

```go
package tasks_test

func newTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	dataFile := filepath.Join(t.TempDir(), "tasks.json")
	store, err := tasks.OpenFileStore(dataFile)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	h := &tasks.Handlers{Store: store}
	mux := http.NewServeMux()
	h.Routes(mux)
	handler := tasks.Chain(mux, tasks.RequestID, tasks.Logging,
		tasks.Recovery, tasks.Timeout(10*time.Second))
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv, dataFile
}
```

The suite's signature test uses the one thing only a black box can prove: **restart persistence**. Create tasks over HTTP, close the server, build a **new** server over the same data file, and read the tasks back over HTTP. If any layer — store, wiring, file format — is wrong, this test fails while every unit test passes. The project's suite (in `internal/tasks/blackbox_test.go`) runs the full CRUD cycle this way plus the restart test, and it passed under `-race` in verification.

Design rules for black-box suites: assert on the **contract** (statuses, envelope codes, decoded fields) — never on log text or file bytes, which are implementation details a refactor may legitimately change; give every test a fresh server and data file (Chapter 5's independence rule at suite scale); keep the suite fast enough to run on every commit — this one is milliseconds of HTTP on localhost.

#### The hardening pass

Before a service is a deliverable, walk it once with hostile and operational eyes — a checklist, executed, with findings fixed or recorded:

- **Timeouts:** server timeouts set (Ch. 1/19); request deadline middleware on (Ch. 15); drain deadline chosen (Ch. 19).
- **Bodies:** every decode bounded and strict (Ch. 10); no unbounded `ReadAll` anywhere (`grep` proves it).
- **Errors:** every error response in the envelope, including mux 404/405 and panics (Ch. 11/15); no internal text in any client response (probe the internal-error path once more).
- **Concurrency:** `go test -race ./...` clean; parallel create probe loses nothing (Ch. 17).
- **Persistence:** corrupt file refuses startup; kill test passes; no temp litter after saves (Ch. 17).
- **Shutdown:** SIGTERM drill passes — drain, refuse, exit 0 (Ch. 19).
- **Configuration:** defaults sane; effective config logged; no secrets in code or logs (Ch. 18).
- **Observability:** every request logged once with ID and status; panics visible as 500s (Ch. 14).

Each unchecked box is either fixed now or written into the project record as a known limitation with a reason. "We never looked" is the only unacceptable entry.


#### The black-box suite, in full (`internal/tasks/blackbox_test.go`)

```go
// Black-box tests: these boot the real service (real FileStore, real
// mux, real middleware chain) on a real port via httptest.NewServer
// and talk to it with a real HTTP client — the same view a client of
// the API has. Chapter 23 builds this suite.
package tasks_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"taskmanager/internal/tasks"
)

func boot(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	dataFile := filepath.Join(t.TempDir(), "tasks.json")
	store, err := tasks.OpenFileStore(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	h := &tasks.Handlers{Store: store}
	mux := http.NewServeMux()
	h.Routes(mux)
	handler := tasks.Chain(mux,
		tasks.RequestID,
		tasks.Logging,
		tasks.Recovery,
		tasks.Timeout(10*time.Second),
	)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv, dataFile
}

func call(t *testing.T, method, url, body string) (int, http.Header, []byte) {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = bytes.NewReader([]byte(body))
	}
	req, err := http.NewRequest(method, url, rd)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, data
}

func TestBlackBoxFullCRUDCycle(t *testing.T) {
	srv, _ := boot(t)

	code, hdr, body := call(t, "POST", srv.URL+"/tasks", `{"title":"Black box task"}`)
	if code != 201 {
		t.Fatalf("create = %d (%s)", code, body)
	}
	if hdr.Get("X-Request-Id") == "" {
		t.Error("middleware chain: no X-Request-Id on response")
	}
	var created tasks.Task
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatal(err)
	}

	code, _, body = call(t, "GET", srv.URL+"/tasks/"+itoa(created.ID), "")
	if code != 200 {
		t.Fatalf("get = %d (%s)", code, body)
	}

	code, _, _ = call(t, "PUT", srv.URL+"/tasks/"+itoa(created.ID), `{"title":"Done task","done":true}`)
	if code != 200 {
		t.Fatalf("update = %d", code)
	}

	code, _, body = call(t, "DELETE", srv.URL+"/tasks/"+itoa(created.ID), "")
	if code != 204 || len(body) != 0 {
		t.Fatalf("delete = %d body %q, want 204 with empty body", code, body)
	}

	code, _, body = call(t, "GET", srv.URL+"/tasks/"+itoa(created.ID), "")
	if code != 404 {
		t.Fatalf("get after delete = %d", code)
	}
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil || env.Error.Code != "not_found" {
		t.Errorf("404 body is not the envelope: %s", body)
	}
}

func TestBlackBoxRestartPersistence(t *testing.T) {
	srv, dataFile := boot(t)
	code, _, _ := call(t, "POST", srv.URL+"/tasks", `{"title":"Persisted"}`)
	if code != 201 {
		t.Fatalf("create = %d", code)
	}
	srv.Close() // simulate process stop

	// Reboot against the same data file.
	store, err := tasks.OpenFileStore(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	h := &tasks.Handlers{Store: store}
	mux := http.NewServeMux()
	h.Routes(mux)
	srv2 := httptest.NewServer(mux)
	defer srv2.Close()

	code, _, body := call(t, "GET", srv2.URL+"/tasks", "")
	if code != 200 || !bytes.Contains(body, []byte("Persisted")) {
		t.Fatalf("after restart: %d %s", code, body)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
```

### Guided lab: suite and pass

1. Write (or complete) the black-box suite: full CRUD cycle + restart-persistence test, running through the real chain.
2. Execute the hardening checklist against the project, line by line, recording pass/fix/known-limitation per item. Fix what is cheap; record the rest in the project file.
3. Run the complete verification battery one final time: `gofmt -l .` (empty), `go vet ./...`, `go test -race -cover ./...`, the live probe cycle, the shutdown drill.


> ***Guided lab.***
>
> Checkpoint: black-box suite green under `-race`; hardening checklist fully dispositioned; the full battery's outputs saved — these become the Week 13 demo's evidence pack.


### Practice exercises

1. **(core)** Add a black-box test asserting the **envelope shape** of every error class: for each of 400/404/405/413/500, trigger it over HTTP and decode the body into the envelope struct, asserting `code` is non-empty and stable.
2. **(core)** Write the restart-persistence test variant that kills between **every** pair of operations (create → restart → create → restart → list), proving ID continuity across two restarts.
3. **(core)** Draft the project's acceptance criteria as a one-page checklist mapped to tests or probes (starts with one command; tasks survive restart; SIGTERM during a slow request completes it; black-box suite green on a fresh data file; no non-envelope error reachable). Mark each with the evidence that proves it.
4. **(stretch)** Add a black-box graceful-shutdown test: start a real (non-`httptest`) server subprocess, begin a slow request, send SIGTERM, assert the response completes and the exit code is 0.

### Common errors and pitfalls

- **Black-box tests asserting internals.** The moment the suite reads the data file directly, it stops being black-box and starts freezing implementation details. Speak HTTP; the one sanctioned exception is **seeding** a corrupt file to test startup refusal.
- **Shared servers across tests** "for speed". Order dependence and cross-test pollution, at suite scale. Fresh server per test is still fast.
- **A hardening pass that only fixes.** Recording a known limitation with a reason is a pass outcome; silently skipping the item is not.
- **Coverage theatre at the finish line.** The suite's worth is the contract it pins, not a percentage. Report the percentage (M1's bar was 70% on handler code) and move on.

### Session summary

The black-box suite proves the assembled service honours its contract over the wire — above all, restart persistence, which no unit test can see. The hardening pass then walks the whole course's checklist once, with every item fixed or honestly recorded. After this chapter, the service is done; Chapter 24 rehearses proving it under examination conditions.


> ***Key points.***
>
> 
> - Black-box: real assembly, HTTP only, contract assertions, fresh state per test.
> - Restart persistence is the signature black-box test.
> - Hardening = a checklist executed, with dispositions recorded — not a vibe.
>
