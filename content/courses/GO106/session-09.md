## Chapter 9 — Query strings and request parameters

**Objectives.** By the end of this session you can extract and validate path and query parameters to a house standard; implement list filtering and pagination parameters with sane defaults and hard caps; and reject invalid parameters with a consistent client error.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### Two kinds of parameter, two trust levels

**Path parameters** identify the resource itself (`/tasks/{id}`). A path parameter that cannot name a resource is not a client syntax error — from the API's perspective, there is simply no such resource, so the task API answers **404** for `/tasks/abc` exactly as for `/tasks/99999`. That choice (made in the project's `parseID` helper) keeps the contract simple: anything in the ID position that does not resolve is "not found". Other APIs choose 400; what matters is choosing once, documenting it, and applying it everywhere.

**Query parameters** modify the request: filtering (`?done=true`), sorting, and pagination (`?limit=&offset=`). They are optional by nature, so each needs a **default**, a **range**, and a **failure behaviour** for garbage. The house standard in this course:

- Absent parameter → the documented default.
- Present but unparsable, or out of range → 400 with the API's error format (Chapter 11 supplies it; this chapter establishes the policy), naming the offending parameter.
- Numeric parameters are always capped: a `limit` with no maximum is an invitation to ask for ten million rows. The task API defaults `limit` to 50 and caps it at 200.

Repeated parameters (`?tag=a&tag=b`) arrive as a slice via `Values.Get` versus the `Values` map — `URL.Query()` returns `url.Values`, where `Get` yields the first value. Multi-value filters should read the slice deliberately; single-value parameters should not be surprised by repetition (taking the first is the common, documented choice).

#### One helper, not per-handler parsing

Every handler that parses `limit` by hand will parse it slightly differently within a month. The project therefore parses query parameters in one function — `queryParams` in `handlers.go` — which returns typed values or an error the handler converts to a 400. The same shape appears for path IDs (`parseID`). Parsing policy lives in helpers; handlers stay about behaviour.

### Worked example 1: the query-parameter helper

```go
// queryParams holds the list-endpoint parameters after validation.
// Handlers never parse raw query strings themselves.
type queryParams struct {
	doneSet bool
	done    bool
	limit   int
	offset  int
}

func parseQuery(r *http.Request) (queryParams, error) {
	q := r.URL.Query()
	p := queryParams{limit: 50, offset: 0}
	if s := q.Get("done"); s != "" {
		b, err := strconv.ParseBool(s)
		if err != nil {
			return p, fmt.Errorf("done must be true or false")
		}
		p.doneSet, p.done = true, b
	}
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return p, fmt.Errorf("limit must be a positive integer")
		}
		if n > 200 {
			n = 200 // cap, do not error: asking for more is not malice
		}
		p.limit = n
	}
	if s := q.Get("offset"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return p, fmt.Errorf("offset must be a non-negative integer")
		}
		p.offset = n
	}
	return p, nil
}
```

Policy decisions visible in the code: an over-large `limit` is **capped**, not rejected (asking for more than the cap is a reasonable client behaviour); a non-numeric `limit` is a 400 (the client sent something meaningless); `done` distinguishes "not provided" (`doneSet` false) from `done=false` — a distinction `q.Get` alone cannot make, and one the filter semantics depend on.

The project's handler applies the parameters in memory over the store's list: filter by `done` when set, then window by `offset` and `limit`. (Chapter 16's store returns all tasks; Chapter 9's pagination is deliberately a handler concern at file-store scale — GO201 moves it into SQL, where it belongs at database scale.)

Captured probes — this chapter's standalone demo applies the helper to a `GET /tasks` route and echoes the parsed parameters as plain text, so the parsing policy itself is what you see:

```sh
$ curl -s "http://localhost:18090/tasks"
done=any limit=50 offset=0

$ curl -s "http://localhost:18090/tasks?done=true&limit=5&offset=10"
done=true limit=5 offset=10

$ curl -s "http://localhost:18090/tasks?limit=999999"
done=any limit=200 offset=0

$ curl -s -i "http://localhost:18090/tasks?limit=abc"
HTTP/1.1 400 Bad Request

limit must be a positive integer

$ curl -s -i "http://localhost:18090/tasks?done=yes"
HTTP/1.1 400 Bad Request

done must be true or false
```

Read the third probe twice: `limit=999999` returned 200 with the limit silently capped at 200, while `limit=abc` failed with 400. Cap-versus-error is a per-parameter policy decision, made once in the helper. (The demo's error bodies are plain text via `http.Error`; the project replaces them with the Chapter 11 envelope, keeping statuses and messages identical.)


#### Worked example 1 — full listing

```go
// Chapter 9, worked example 1: query parameters with defaults and an
// error policy, factored into one helper. Absent, empty, and repeated
// parameters are three different situations — the helper has a stated
// answer for each, and handlers never parse ad hoc.
package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

// listParams is the list endpoint's parameter contract.
type listParams struct {
	Done   *bool // nil means "no filter" — absent is not false
	Limit  int   // default 50, capped at 200
	Offset int   // default 0
}

func parseListParams(r *http.Request) (listParams, error) {
	q := r.URL.Query()
	p := listParams{Limit: 50}
	if s := q.Get("done"); s != "" { // absent and empty are both "no filter"
		b, err := strconv.ParseBool(s)
		if err != nil {
			return p, fmt.Errorf("done must be true or false")
		}
		p.Done = &b
	}
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return p, fmt.Errorf("limit must be a positive integer")
		}
		if n > 200 {
			n = 200
		}
		p.Limit = n
	}
	if s := q.Get("offset"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return p, fmt.Errorf("offset must be a non-negative integer")
		}
		p.Offset = n
	}
	return p, nil
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		p, err := parseListParams(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		done := "any"
		if p.Done != nil {
			done = strconv.FormatBool(*p.Done)
		}
		fmt.Fprintf(w, "done=%s limit=%d offset=%d\n", done, p.Limit, p.Offset)
	})
	fmt.Println("listening on :18090")
	log.Fatal(http.ListenAndServe(":18090", mux))
}
```

### Guided lab: pagination and filtering on the project

1. Add `parseQuery` (above) to the project's `handlers.go`, and apply it in the list handler: filter by `done` when set; then apply offset/limit to the filtered slice.
2. Probe five cases against a store seeded with several tasks in both states: no parameters; `?done=true`; `?limit=1&offset=1`; `?limit=abc` (400); `?limit=100000` (capped at 200 — verify indirectly: all results returned, no error).
3. Table-test `parseQuery` directly (it is a pure function of the request): defaults, each parameter valid, each parameter invalid.


> ***Guided lab.***
>
> Checkpoint: probes saved; `parseQuery` tests pass; you can state the cap-not-error decision and its reason in one sentence.


### Practice exercises

1. **(core)** Add a `?q=` filter: case-insensitive substring match on title, composed with `done` and pagination. Probe all three parameters together.
2. **(core)** Add a repeated-parameter filter `?tag=` over a scratch data set with tags, reading all values (not just `Get`'s first). Record the difference in behaviour versus `Get`.
3. **(core)** A client reports `?done=1` "should work". Check what `strconv.ParseBool` accepts, state the API's behaviour for `done=1`, `done=TRUE`, and `done=yes`, and decide — with a reason — whether to widen acceptance.
4. **(stretch)** Add a `?since=` date parameter accepting exactly one date layout; reject all others with 400. In your notes, explain why accepting "any parseable date" is a contract smell.

### Common errors and pitfalls

- *Uncapped `limit`.* The default that takes the service down during a demo. Cap always; default always.
- **Confusing "absent" with "false"/zero.** `?done=` absent and `?done=false` are different requests. Track presence explicitly (`doneSet`, or `_, ok := q["done"]`).
- **400 versus 404 inconsistency for bad IDs** across endpoints. It does not matter much which you choose; it matters that every endpoint chooses the same.
- **Parsing in each handler.** Policy drift within weeks. Helpers own parsing; handlers own behaviour.

### Session summary

Path parameters name resources — an unresolvable one is a 404 in this API. Query parameters tune list requests and each carries a default, a range or cap, and a defined failure. Presence is tracked separately from value, limits cap rather than error, and one helper per parameter family keeps the policy uniform.


> ***Key points.***
>
> 
> - Bad path ID → 404 (this API's documented choice). Bad query value → 400, naming the parameter.
> - `limit` defaults to 50, caps at 200, never unbounded.
> - Absent ≠ zero value: track presence explicitly.
> - Parse in helpers (`parseQuery`, `parseID`), never ad hoc in handlers.
>
