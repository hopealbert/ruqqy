## Chapter 13 — Completing CRUD: update and delete semantics

**Objectives.** By the end of this session you can implement replace (PUT), partial update (PATCH), and delete with correct semantics; state the idempotency guarantees of each method and design retries around them; and choose response codes that match the semantics (200 versus 201 on PUT, 204 then 404 on DELETE).

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### PUT is replacement, not "update"

PUT says: **make the resource at this URL exactly this representation.** It is idempotent by definition — sending the same PUT twice leaves the same state as sending it once — and that property decides its status codes:

- If the resource did not exist and PUT creates it at the client-chosen URL: **201**.
- If it existed and was replaced: **200**.
- Same request repeated: same end state (that is the point), with the "it existed" status from then on.

The task API's URLs are server-assigned (`/tasks/{id}` with IDs from the store), so its PUT requires an existing task: PUT to a missing ID is a 404, not an upsert. Both designs are legitimate REST; mixing them accidentally is not. Choose per API, document, and let the Week 13 demo script show the choice working.

Because PUT replaces the **whole** representation, a PUT body missing a field means that field takes its zero value (here: the shared `taskInput`, validated exactly like create's — a PUT without a title fails validation, it does not "keep the old title").

#### PATCH is a partial document

PATCH says: **change only what this document names.** It is not required to be idempotent in general (a PATCH saying "increment by 1" is not), but the common JSON merge style — send only the fields to change — is idempotent, and is what this course implements in exercise 1. The Go technique is pointer fields in the input struct: `*bool` distinguishes "absent" (`nil` — leave it alone) from "explicitly false" (a real instruction to set done=false). That distinction — presence again, as with query parameters in Chapter 9 — is the entire technical content of PATCH, and the reason plain value fields cannot implement it.

#### DELETE: the honest 204, then 404

DELETE removes the resource: **204** on success (Chapter 4: no body, by definition). Repeating the DELETE finds nothing, so the repeat is a **404**. Is DELETE idempotent then? The **state** guarantee holds — after any number of DELETEs, the resource is gone — while the **response** differs between first and later calls. That combination (idempotent effect, non-identical responses) is standard and worth being able to explain without hand-waving, because interviewers and reviewers both probe it.

POST, for contrast, is neither safe nor idempotent: two identical POSTs create two tasks. A client that retries a timed-out POST may duplicate work; production APIs answer with idempotency keys, which GO202's API-design scope owns — here you simply need to know the gap exists and that PUT/DELETE were designed to not have it.

### Worked example 1: semantics, observed

A scratch in-memory resource probed through real requests (via `httptest` in the example program):

```
PUT /items/1 (first)     -> 201
PUT /items/1 (repeat)    -> 200
PUT /items/1 (new value) -> 200
DELETE /items/1 (first)  -> 204
DELETE /items/1 (repeat) -> 404
POST /items/1            -> 405 (no POST route: 405)
```

And against the project itself (verification runs): create → 201; GET → 200; PUT replace → 200 with the new representation; DELETE → 204; GET after delete → 404 `not_found`; DELETE repeated → 404. The project's update handler decodes the same `taskInput` and runs the same validation as create — one input type, one rule set, two methods.


#### Worked example 1 — full listing

```go
// Chapter 13, worked example 1: PUT and DELETE semantics, observed.
// The program runs the operations against an in-memory store through
// httptest and prints the status of each call, including repeats —
// because the semantics of the SECOND identical request are the point.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

type store struct {
	mu    sync.Mutex
	items map[string]string
}

func (s *store) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, 0, 64)
		buf := make([]byte, 64)
		for {
			n, err := r.Body.Read(buf)
			body = append(body, buf[:n]...)
			if err != nil {
				break
			}
		}
		s.mu.Lock()
		_, existed := s.items[r.PathValue("id")]
		s.items[r.PathValue("id")] = string(body)
		s.mu.Unlock()
		if existed {
			w.WriteHeader(http.StatusOK) // replaced an existing resource
		} else {
			w.WriteHeader(http.StatusCreated) // PUT created it: full replacement semantics
		}
	})
	mux.HandleFunc("DELETE /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		_, existed := s.items[r.PathValue("id")]
		delete(s.items, r.PathValue("id"))
		s.mu.Unlock()
		if !existed {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func call(h http.Handler, method, path, body string) int {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func main() {
	h := (&store{items: map[string]string{}}).routes()
	fmt.Println("PUT /items/1 (first)     ->", call(h, "PUT", "/items/1", "v1"))
	fmt.Println("PUT /items/1 (repeat)    ->", call(h, "PUT", "/items/1", "v1"))
	fmt.Println("PUT /items/1 (new value) ->", call(h, "PUT", "/items/1", "v2"))
	fmt.Println("DELETE /items/1 (first)  ->", call(h, "DELETE", "/items/1", ""))
	fmt.Println("DELETE /items/1 (repeat) ->", call(h, "DELETE", "/items/1", ""))
	fmt.Println("POST /items/1            ->", call(h, "POST", "/items/1", "x"), "(no POST route: 405)")
}
```

### Guided lab: complete the CRUD surface

1. Implement the project's `updateTask` (PUT): parse ID (404 policy from Chapter 9), strict-decode `taskInput`, validate, `Store.Update`, answer 200 with the stored task; missing ID → 404 envelope.
2. Implement `deleteTask`: `Store.Delete`; success → 204 with no body; missing → 404 envelope.
3. Probe the full cycle and save it: create → read → replace → read → delete → read (404) → delete again (404). This probe script becomes part of the Week 13 demo rehearsal.


> ***Guided lab.***
>
> Checkpoint: saved cycle shows 201, 200, 200, 204, 404, 404 in order; PUT-without-title returns `validation_failed`, proving replacement semantics rather than merge.


### Practice exercises

1. **(core)** Implement PATCH `/tasks/{id}` with pointer-field input (`*string` title, `*bool` done): absent fields unchanged, present fields set — including explicitly setting `done` back to false. Probe all three cases.
2. **(core)** Demonstrate POST's non-idempotency: a small program (or test) issues the same create twice and shows two resources exist; then issues the same PUT twice and shows one. Record outputs; one sentence on the client-retry consequence of each.
3. **(stretch)** Add ETag support to GET-one: the response carries an `ETag` derived from the task's content; a repeat request with `If-None-Match` returns 304 with no body. Note where the pattern breaks if the ETag is derived from anything non-deterministic.
4. **(core)** Write the status-code table for the whole task API (every route × success, missing, invalid) as a single page in your notes. This table is a Week 13 demo asset — the examiner's questions live in it.

### Common errors and pitfalls

- **PUT as merge.** Accepting partial PUT bodies and "keeping" unmentioned fields quietly converts PUT into PATCH and breaks replacement reasoning — and every client that trusted it. Whole representation, always.
- **200 with a body on DELETE "to confirm".** The contract says 204 and empty. If the client needs the deleted representation, that is a different design — argue it explicitly, do not drift into it.
- **204 on a failed delete.** "Already gone" as silent success hides real 404s and makes the second-delete probe lie. First 204, then 404.
- **Treating POST retries as safe** in client examples. They are not; say so wherever the course's own client snippets retry.

### Session summary

PUT replaces a whole representation (201 when it creates at a client URL, 200 when it replaces, idempotent either way); PATCH changes named fields only, implemented with pointer fields for presence; DELETE answers 204 once and 404 thereafter, idempotent in effect. The task API's PUT requires existence — a documented choice, demonstrated by probes.


> ***Key points.***
>
> 
> - PUT = whole representation; PATCH = named fields only (pointer fields carry presence).
> - Idempotent effect ≠ identical responses: DELETE's 204-then-404 is the canonical example.
> - POST is not idempotent; retries duplicate. Idempotency keys are GO202's topic — knowing the gap is this course's.
>
