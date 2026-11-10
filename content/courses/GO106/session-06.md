## Chapter 6 — First JSON endpoint, and Week 1 consolidation

**Objectives.** By the end of this session you can emit JSON responses with correct headers and statuses via one reusable helper; explain encoder-versus-marshal failure modes and why buffering first is the safe choice; and predict `encoding/json` behaviour for zero values, `omitempty`, and nil versus empty slices.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### Struct tags are your API schema

To `encoding/json`, your struct tags are the wire format: they name the fields clients see, and GO103's grounding in tags applies directly. Two behaviours surprise everyone once:

- **Zero values are values.** Without `omitempty`, a field at its zero value is emitted (`"done":false`, `"priority":0`). With `omitempty`, zero values vanish — including values that are legitimately meaningful. `false` is data in this API; the project's `Task` type carries no `omitempty` on `Done` for exactly that reason.
- *Nil slices encode as `null`, empty slices as `[]`.* They are different states in Go and different values in JSON. A list endpoint that answers `null` when there are no tasks breaks clients that iterate the array — the project's list handler guards explicitly (`if list == nil { list = []Task{} }`, with the comment "the contract is a list") before writing its `{"tasks": [...]}` response, and exercise 2 makes the distinction tangible.

#### Encoder versus Marshal: where the error shows up

`json.NewEncoder(w).Encode(v)` streams the JSON straight onto the response writer. `json.Marshal(v)` builds the bytes in memory first. The difference is invisible until encoding **fails** — a value the encoder cannot represent, such as a channel or a cyclic structure. With streaming, `WriteHeader(200)` and part of the body may already be on the wire when the failure occurs: the client receives a success status with truncated JSON, and no code anywhere can take it back. With marshal-first, the failure happens before anything is written, so the handler can still answer an honest 500.

Worked example 2 demonstrates this with real captured output; it is one of the most instructive failures in the course. The rule that follows: **every JSON response in this API is marshalled to a buffer first, then written** by one helper, `writeJSON`, which sets the content type, writes the status, and only then writes bytes.

#### The helper

```go
func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		// Nothing has been written yet, so an honest 500 is still
		// possible. This is the reason for marshal-before-write.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"code":"internal","message":"internal server error"}}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}
```

It lives in the project's `internal/tasks` package from this session on (in `decode.go`, beside its decoding counterpart from Chapter 10), and no handler in the project marshals JSON by hand again. One helper means one place where the contract lives: content type, trailing newline, failure behaviour.

### Worked example 1: first JSON endpoints

```go
mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
})
mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []Task{
		{ID: 1, Title: "Write the course", Done: false},
		{ID: 2, Title: "Record the demo", Done: true},
	})
})
```

```sh
$ curl -s -i http://localhost:18086/health
HTTP/1.1 200 OK
Content-Type: application/json

{"status":"ok"}

$ curl -s http://localhost:18086/tasks
[{"id":1,"title":"Write the course","done":false},{"id":2,"title":"Record the demo","done":true}]
```

The struct is being built for the real API: `ID int64`, `Title string`, `Done bool`, with tags `json:"id"`, `json:"title"`, `json:"done"`.

### Worked example 2: the failure that decides the rule

Two endpoints encode the same unmarshalable value (a map containing a channel). `/streamed` encodes straight onto the writer; `/buffered` marshals first. Captured result:

```sh
$ curl -s -i http://localhost:18087/streamed; echo "---"; curl -s -i http://localhost:18087/buffered
HTTP/1.1 200 OK
Content-Type: application/json

---
HTTP/1.1 500 Internal Server Error
Content-Type: application/json

{"error":{"code":"internal","message":"internal server error"}}
```

The streamed endpoint returned **200 with an empty body**: the encoder hit the channel value before writing any bytes (map keys are visited in sorted order, so `bad` came first), but the 200 status and headers were already committed — a "successful" response containing no JSON at all. Had the bad value sorted later, the client would have received **partial** JSON under a 200. The buffered endpoint, failing before any write, could still tell the truth: 500, with the API's error body. Same bug, two outcomes; only one of them is detectable by the client.


#### Worked example 2 — full listing

```go
// Chapter 6, worked example 2: the failure mode that separates
// Encoder-on-the-writer from Marshal-into-a-buffer. The value below
// cannot be marshalled (a channel). Watch what the client receives
// in each case: with the Encoder, a 200 status and a partial body;
// with buffering, a clean 500 and an error body.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

var unmarshalable = map[string]any{"ok": true, "bad": make(chan int)}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /streamed", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Encode writes as it goes. It emits {"bad": before it reaches
		// the channel value, fails, and by then the 200 status and a
		// partial body are already on the wire. Nothing can fix it.
		_ = json.NewEncoder(w).Encode(unmarshalable)
	})

	mux.HandleFunc("GET /buffered", func(w http.ResponseWriter, r *http.Request) {
		data, err := json.Marshal(unmarshalable)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"encode failed"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	})

	fmt.Println("listening on :18087")
	log.Fatal(http.ListenAndServe(":18087", mux))
}
```


#### Worked example 1 — full listing

```go
// Chapter 6, worked example 1: serving JSON correctly — marshal into
// a buffer, set the Content-Type yourself, then write. The struct
// tags are the wire contract.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var fixed = []task{
	{ID: 1, Title: "Learn the request lifecycle", Done: true},
	{ID: 2, Title: "Serve JSON by hand", Done: false},
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil { // nothing written yet, so a clean 500 is possible
		http.Error(w, `{"error":"encode"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, fixed)
	})
	fmt.Println("listening on :18086")
	log.Fatal(http.ListenAndServe(":18086", mux))
}
```

### Guided lab: the helper joins the project

1. Add `writeJSON` to the project's `internal/tasks` package (file `decode.go`), and convert `/health` to use it.
2. Add a temporary `GET /tasks` returning a fixed two-task slice through `writeJSON`, matching worked example 1's output byte-for-byte in shape.
3. Add the regression test from exercise 2's spirit now: a handler returning a nil slice must not ship `null` from a list endpoint — normalise in the handler and pin it with a recorder test.


> ***Guided lab.***
>
> Checkpoint: `/health` and `/tasks` answer through `writeJSON`; a test proves the empty-list response is `[]`, never `null`.


### Practice exercises

1. **(core)** Add `GET /tasks/{id}`-style behaviour to a scratch server using a hand-rolled path parse (routing arrives properly next week — for now, a fixed `/task` path read a query `?id=`) returning one task as JSON.
2. **(core)** Demonstrate nil versus empty slice in a test: encode both, record the outputs (`null` vs `[]`), and write the client-visible consequence in one sentence.
3. **(core)** Add a field with `omitempty` to a struct, set it to its zero value in one case and a non-zero value in another, and record both encodings. State one API situation where `omitempty` would be a bug, not a feature.
4. **(stretch)** Implement a custom `MarshalJSON` on a small type (for instance, a duration rendered as a human string) using the alias-type trick to avoid infinite recursion, and test both directions if you also implement `UnmarshalJSON`.

### Common errors and pitfalls

- **Streaming encodes to the client "for performance".** The performance difference is negligible at API scale; the failure mode is a corrupt 200. Buffer first.
- *`null` in production lists.* The nil-slice trap, shipped. Normalise at the handler or the store boundary.
- **Untagged exported fields.** Without tags, JSON keys are your Go field names (`"Title"`). Clients then depend on your naming style — and a rename becomes a breaking API change.
- **Forgetting the newline or the content type inconsistently** across endpoints. Not malice — just no helper. The helper is the fix.

### Session summary

JSON responses flow through one helper that marshals to a buffer before writing anything, because encoding failures must surface as honest 500s rather than corrupt 200s. Struct tags are the schema; zero-value emission and the nil-versus-empty slice distinction are behaviours to choose deliberately, not discover in a bug report.


> ***Key points.***
>
> 
> - Marshal first, then write: encoding errors must happen before the status line.
> - `writeJSON` owns content type, status, and failure behaviour for the whole API.
> - Nil slice → `null`; empty slice → `[]`. List endpoints always say `[]`.
> - Tags are the wire format; `omitempty` deletes meaningful zero values too.
>
