## Chapter 11 — One consistent error format

**Objectives.** By the end of this session you can implement a single envelope for every error an API returns; map failure classes to statuses (400, 404, 405, 409, 413, 500) deliberately; and guarantee that internal failures are logged with detail while clients receive a safe, generic message.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### The envelope

Every error this API returns — from handlers, from decoding, and (via wrapping, below) even from the mux itself — has one shape:

```json
{"error": {"code": "not_found", "message": "task not found"}}
```

- `code` — a stable, machine-readable string (`bad_request`, `not_found`, `validation_failed`, `body_too_large`, `method_not_allowed`, `internal`, …). Clients switch on this; it changes only as a deliberate API change.
- `message` — a human sentence for the developer reading the response. It may improve over time; clients must not parse it.
- `details` — optional, present for validation failures: a map from field name to the problem (Chapter 12).

The machinery, verbatim from the project: a wire struct (`apiError`), an internal carrier that couples it to a status (`appError`), and one writer:

```go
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
```

The design point to internalise: helpers and handlers produce `appError` for everything the client caused or may see; any other error reaching `writeError` is converted to the fixed internal envelope, and 5xx causes are logged with the real error attached. There is no third category, and that is what makes the format enforceable. Note also that `writeError` renders through `writeJSON` (Chapter 6) — one writer for successes and errors alike.

#### The status map

| Failure | Status | Code |
| Malformed / undecodable JSON, bad parameters | 400 | `bad_request` |
| Validation rule failed | 400 | `validation_failed` (+ `details`) |
| Body over the limit | 413 | `body_too_large` |
| Resource does not exist | 404 | `not_found` |
| Method not allowed on this path | 405 | `method_not_allowed` |
| State conflict (e.g. duplicate unique value) | 409 | depends on domain |
| Anything internal | 500 | `internal` |

400 versus 422 for validation is a genuine industry split; this API uses 400 with a distinct code, chosen once and applied uniformly — the uniformity, not the specific choice, is the professional quality.

#### Envelope discipline at the edges

Two responses try to escape the envelope. The mux's own 404 and 405 are plain text (you saw them in Chapter 7). The project wraps the mux so both are intercepted and re-rendered as envelopes — a status-capturing wrapper in front of the mux that replaces the default bodies (the pattern is exercise 1). Panics are the second escapee; Chapter 15's recovery middleware renders those through the same writer. By the end of Chapter 15, **no** response from this API is outside the envelope, and the black-box suite (Chapter 23) tests that claim — including the mux's own errors.

### Worked example 1: internal detail, client-safe surface

A handler fails with a realistic internal error. Captured from the standalone demo (same code shape as the project):

```
client sees: {"error":{"code":"internal","message":"internal server error"}}
log holds:   time=... level=ERROR msg="request failed" err="open /srv/data/tasks.json: permission denied"
```

One failure, two records: the operator's log names the file and the OS error — exactly what is needed at 3 a.m.; the client learns only that something internal failed, because the file path of your production server is not API documentation, it is reconnaissance.

End-to-end probes of the project's envelope (from its verification runs):

```sh
$ curl -s http://localhost:18096/tasks/999
{"error":{"code":"not_found","message":"task not found"}}

$ curl -s -X POST http://localhost:18096/tasks -d '{"title":"x","admin":true}'
{"error":{"code":"bad_request","message":"json: unknown field \"admin\""}}

$ curl -s -X POST http://localhost:18096/tasks -d '{"title":""}'
{"error":{"code":"validation_failed","message":"request failed validation","details":{"title":"title is required"}}}
```


#### Worked example 1 — full listing

```go
// Chapter 11, worked example 1: one error envelope for the whole API.
// Every failure — validation, missing resource, internal fault —
// leaves through writeError in exactly the same shape, and internal
// details are logged, never answered.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
)

type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

type envelope struct {
	Error apiError `json:"error"`
}

// appError carries the HTTP answer. Anything that is not an appError
// becomes a generic 500: the client learns nothing about internals.
type appError struct {
	status  int
	code    string
	message string
	details map[string]string
}

func (e *appError) Error() string { return e.message }

var errNotFound = errors.New("task not found")

func writeError(w http.ResponseWriter, err error) {
	var ae *appError
	if !errors.As(err, &ae) {
		log.Printf("internal error (hidden from client): %v", err)
		ae = &appError{status: 500, code: "internal", message: "internal server error"}
	}
	data, _ := json.Marshal(envelope{Error: apiError{ae.code, ae.message, ae.details}})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(ae.status)
	_, _ = w.Write(data)
}

func handler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Query().Get("case") {
	case "validation":
		writeError(w, &appError{400, "validation_failed", "request failed validation",
			map[string]string{"title": "title is required"}})
	case "missing":
		writeError(w, &appError{404, "not_found", errNotFound.Error(), nil})
	default: // an internal fault with secrets in the error text
		writeError(w, fmt.Errorf("open /srv/data/tasks.json: permission denied"))
	}
}

func main() {
	for _, c := range []string{"validation", "missing", "internal"} {
		req := httptest.NewRequest("GET", "/tasks/1?case="+c, nil)
		rec := httptest.NewRecorder()
		handler(rec, req)
		fmt.Printf("%-10s -> %d %s\n", c, rec.Code, rec.Body.String())
	}
}
```

### Guided lab: retrofit the envelope

1. Add `appError` and `writeError` to the project's `decode.go`; route the strict decoder's failures through it (status + `bad_request` / `body_too_large` codes).
2. Convert every handler error path to `writeError`. Grep the package for `http.Error` and bare `WriteHeader(http.Status...` error writes: the count must reach zero.
3. Probe the six rows of the status table against the running server and save the outputs.


> ***Guided lab.***
>
> Checkpoint: every probed error is the same JSON shape; a forced internal error (make the data file unreadable, restart, create a task) shows the generic client message while the server log carries the real cause.


### Practice exercises

1. **(core)** Wrap the mux so its 405 responses are rendered in the envelope (capture the status with a small wrapper `ResponseWriter`, replace the body). Test: a wrong-method request returns `{"error":{"code":"method_not_allowed",...}}` with the `Allow` header preserved.
2. **(core)** Add a 409 class to a scratch resource: creating a link with an already-taken custom code returns 409 with a domain code. Write the one-sentence rule for when 409 beats 400.
3. **(core)** Prove the internal-error split with a test: a handler returning a raw `errors.New("db password is hunter2")` must produce a client body that does **not** contain the error text, while a log buffer captured in the test does.
4. **(stretch)** Add a `request_id` field to every error body, sourced from the request context (Chapter 14 builds the middleware that puts it there). Note how support conversations change when a user can quote an ID.

### Common errors and pitfalls

- **Two error dialects.** Some endpoints in the envelope, some in plain text, some in a framework default. Clients write three parsers and trust none of them. The wrapper work at the edges is not optional polish.
- **Leaking internals "temporarily" for debugging.** File paths, SQL text, and stack fragments in client responses have a way of becoming permanent. Log richly; respond plainly.
- *Parsing-meaning in `message`.* The moment a client string-matches your message, your wording is frozen. Stable `code` for machines; `message` free to improve.
- **500 for client mistakes.** It destroys your alerting: real server faults drown in client noise. The status map is also an observability tool.

### Session summary

One envelope, everywhere, enforced at the edges as well as in handlers: a typed error carries status and stable code to a single writer; internal errors split into a detailed log line and a generic client message; the status map assigns each failure class its code deliberately and uniformly.


> ***Key points.***
>
> 
> - Envelope: `{"error":{"code","message","details?"}}` — `code` is contract, `message` is commentary.
> - Handlers produce `apiError` or it did not happen; anything else reaching the writer is a 500 `internal`.
> - Mux 404/405s and panics must be pulled inside the envelope too.
> - Log the cause, show the category.
> 


GO202 re-specifies this envelope as RFC 9457 problem details.

### Recommended videos

No verified video is assigned to this session; the chapter stands alone.
