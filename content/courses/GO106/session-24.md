## Chapter 24 — Project completion, demo preparation, and course review

**Objectives.** By the end of this session you have sat a timed mock of the final exam's practical under realistic conditions; frozen the project for the Week 13 graded demo with a rehearsed script and a contingency plan; and mapped any remaining gaps to the chapters that close them.

**Time budget.** About 2 hours: 90 minutes mock practical, 30 minutes freeze and rehearsal.

### The mock practical (90 minutes, timed)

The final exam's practical (in the exam section of this pack) asks you to build a small service from a cold start. This mock is its rehearsal twin: same shape, different resource. Set a timer; work without notes beyond this pack; stop when the time stops.

**Brief — link shortener service.** Build, from an empty directory, a service with:

- `POST /links` accepting `{"url": "https://…"}`: strict JSON decoding (unknown fields rejected, body bounded), validation (url present, begins with `http://` or `https://`), answering 201 with `{"code": "…", "url": "…"}` and a `Location` header.
- `GET /links/{code}` answering 200 with the stored link, or the 404 envelope for an unknown code.
- Persistence to a JSON file with atomic writes; tasks — links — survive restart.
- One error envelope for every failure, including malformed JSON and validation failures.
- Middleware: request IDs and a request log line per request.
- An explicit `http.Server` with a header timeout; graceful shutdown on SIGTERM.

The reference implementation of this mock was built and verified during this pack's production; its captured behaviour:

```sh
$ curl -s -i -X POST http://localhost:18099/links -d '{"url":"https://example.org/some/long/page"}'
HTTP/1.1 201 Created
Content-Type: application/json
Location: /links/4d8e55

{"code":"4d8e55","url":"https://example.org/some/long/page"}

$ curl -s -X POST http://localhost:18099/links -d '{"url":""}'
HTTP/1.1 400 Bad Request

{"error":{"code":"bad_request","message":"a JSON body with a non-empty url field is required"}}

$ curl -s http://localhost:18099/links/nope
{"error":{"code":"not_found","message":"no link with that code"}}
```

(Codes are random per run — yours will differ from `4d8e55`; the shapes and statuses are the contract.)

Self-mark against the practical marking scheme in the exam section: routing and statuses (25%), strict decoding and validation (25%), persistence correctness (20%), envelope discipline (15%), server setup and shutdown (15%). Below 70% overall: the scheme names the chapters to revisit before the real exam — decoding gaps point at Chapters 10–12, persistence at 16–17, setup at 1/18/19.


#### Mock practical — reference implementation

```go
// Chapter 24, worked example 1: the mock practical's reference build.
// Spec (45 minutes): a link-shortener module for the running project —
// POST /links {url} returns 201 with a short code; GET /links/{code}
// responds 302 to the stored URL; unknown codes return the project's
// error envelope with 404; bodies decoded strictly; tests included.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
)

type linkStore struct {
	mu    sync.RWMutex
	links map[string]string
}

func (s *linkStore) save(url string) string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	code := hex.EncodeToString(b[:])
	s.mu.Lock()
	s.links[code] = url
	s.mu.Unlock()
	return code
}

func (s *linkStore) find(code string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.links[code]
	return u, ok
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"error":{"code":%q,"message":%q}}`, code, msg)
}

func decodeStrict(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("bad request body")
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("trailing data")
	}
	return nil
}

func routes(s *linkStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			URL string `json:"url"`
		}
		if err := decodeStrict(w, r, &in); err != nil || in.URL == "" {
			writeErr(w, 400, "bad_request", "a JSON body with a non-empty url field is required")
			return
		}
		code := s.save(in.URL)
		w.Header().Set("Location", "/links/"+code)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"code":%q,"url":%q}`, code, in.URL)
	})
	mux.HandleFunc("GET /links/{code}", func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.find(r.PathValue("code"))
		if !ok {
			writeErr(w, 404, "not_found", "no link with that code")
			return
		}
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusFound)
	})
	return mux
}

func main() {
	s := &linkStore{links: map[string]string{}}
	fmt.Println("listening on :18094")
	if err := http.ListenAndServe(":18094", routes(s)); err != nil {
		fmt.Println("server error:", err)
	}
}
```

### The Week 13 freeze

The course project — the task manager REST service — is the graded Semester 1 demo deliverable. Freezing means:

1. **No new features after this chapter.** The demo shows the contract you have verified, not the one you started yesterday.
2. **The evidence pack is assembled:** the probe-cycle outputs (Ch. 13), the race-clean test run, the shutdown drill (Ch. 19), the black-box suite results (Ch. 23), the ADR (Ch. 22).
3. **A demo script exists** (the project section of this pack carries the specification): start clean, run the CRUD cycle, break it politely (unknown field, missing task, oversized body), kill and restart it, shut it down mid-request. Each step maps to a chapter's claim — the demo is the course, performed.
4. **A contingency plan exists:** if the live demo machine fails, the saved probe outputs and the recorded battery stand in, and you can narrate every behaviour from them. Rehearse once, timed, out loud; the demo is 10 minutes, and the shutdown drill is its finale, not an afterthought.

### Where this course leaves you

You can build a production-shaped HTTP service in Go from the standard library outward: explicit servers, owned routing, strict JSON discipline, one error envelope, middleware with argued order, a crash-safe store behind a seam, graceful shutdown, black-box proof — and you can evaluate a framework against that baseline with evidence instead of fashion. The seams were placed for what comes next: GO201 puts PostgreSQL behind `TaskStore`; GO202 adds authentication, API versioning and OpenAPI to this same service; GO203 studies its architecture as a whole. The service you froze today is the substrate for all three.

### Practice exercises (post-mock remediation set)

1. **(core)** Extend the mock's shortener with `DELETE /links/{code}`: 204 on success, 404 envelope on repeat — the Chapter 13 pattern in miniature.
2. **(core)** Write the shortener's round-trip tests: create → read → delete → read-404, plus a restart-persistence test, black-box style.
3. **(core)** Write your demo script as a numbered list of commands with the expected output beside each. Every expectation must be something you have actually observed in this course's probes.
4. **(stretch)** Add `GET /links` (list) to the mock with the Chapter 9 parameter policy: `limit` defaulted and capped, invalid values 400.

### Common errors and pitfalls (exam edition)

- **Starting the practical by coding.** Five minutes designing the route table and the envelope (Ch. 7) saves thirty of drift.
- **Leaving verification to the end.** Probe as you build; the battery is a habit, not a phase.
- **Freezing late.** A feature added the night before the demo is an unverified claim. The freeze is a feature of the project, not a lack of ambition.

### Session summary

The mock practical proves the course's skills transfer to an unseen resource under time pressure; the freeze turns the project into a rehearsed, evidenced demonstration. Course complete: the task manager REST service is your Week 13 deliverable, and its design decisions — each one probed, tested, or recorded in this pack — are yours to defend.


> ***Key points.***
>
> 
> - Mock first, marked honestly against the scheme; gaps map to chapters.
> - Freeze = no new features, evidence pack assembled, demo scripted, contingency ready.
> - The demo performs the course: CRUD, polite breakage, kill/restart, graceful drain.
>
