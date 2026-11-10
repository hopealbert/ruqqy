## Chapter 8 — Path parameters, wildcards, and pattern conflicts

**Objectives.** By the end of this session you can use method patterns, path parameters, and multi-segment wildcards precisely; retrieve parameter values with `PathValue`; predict pattern precedence; and read a registration-conflict panic as the design error it is.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### Anatomy of a pattern

A pattern is `[METHOD ][HOST]/[PATH]`; in this course, method + path. The path is a sequence of segments, and each segment is one of:

- a **literal** (`tasks`) — matches exactly that segment;
- a **single-segment parameter** (`{id}`) — matches any one non-empty segment and captures it;
- a **multi-segment wildcard** (`{rest...}`) — must be the final segment; matches everything remaining, including slashes;
- the **end marker** (`{$}`) — matches only the end of the path, so `/exact/{$}` matches `/exact/` and nothing deeper.

A pattern without a method matches all methods. A pattern whose path ends in `/` is a subtree pattern (it matches that path and everything under it) — powerful for file servers, wrong for API resources, where `{$}` states the exact intent.

Retrieval is `r.PathValue("id")` — by name, from the request, with no positional guessing. `PathValue` returns `""` for a name the matched pattern does not declare, so a typo'd name fails as an empty value, not a crash; handler tests (Chapter 5) that exercise the real pattern are what catch it.

#### Precedence, and conflicts caught at startup

When several patterns could match a request, the mux chooses the **most specific** — roughly: literal beats parameter, parameter beats wildcard, longer literal prefixes beat shorter. You rarely need the full formal rule if you design tables without overlaps beyond the `{id}`-style cases, but you do need the second half of the design: **patterns that overlap without either being more specific are a registration-time panic.** The mux refuses to guess. This is a feature masquerading as an annoyance: ambiguity that pre-1.22 muxes resolved by registration order (silent, order-dependent behaviour) now stops the program at startup, in development, with a message naming both patterns.

Method patterns interact with precedence in one way worth memorising: `GET` patterns also match `HEAD` requests (hence HEAD appearing in `Allow` headers in Chapter 7).

### Worked example 1: the conflict panic, verbatim

Two patterns for the same route, differing only in the parameter's name:

```go
mux.HandleFunc("GET /tasks/{name}", ...) // from one PR
mux.HandleFunc("GET /tasks/{id}", ...)   // from another
```

Real captured output — the program never starts serving:

```
panic: pattern "GET /tasks/{name}" (registered at /home/you/.../main.go:15)
conflicts with pattern "GET /tasks/{id}" (registered at /home/you/.../main.go:14):
GET /tasks/{name} matches the same requests as GET /tasks/{id}

goroutine 1 [main.main()]
	...stack trace...
exit status 2
```

Neither name is "wrong"; the pair is. They match exactly the same requests, so precedence cannot separate them. The fix is a decision — one canonical name for the parameter (`{id}` in this API, forever) — not a workaround. In team code this panic is the mux enforcing a style guide at startup, for free.

### Worked example 2: parameters, wildcards, and the exact marker

```go
mux.HandleFunc("GET /users/{name}", ...)      // PathValue("name")
mux.HandleFunc("GET /files/{path...}", ...)   // PathValue("path"), slashes included
mux.HandleFunc("GET /exact/{$}", ...)         // matches /exact/ only
```

Captured probes:

```sh
$ curl -s http://localhost:18089/users/ada
name=ada

$ curl -s http://localhost:18089/files/a/b/c.txt
path=a/b/c.txt

$ curl -s -i http://localhost:18089/exact
HTTP/1.1 307 Temporary Redirect
Location: /exact/

$ curl -s http://localhost:18089/exact/
exact-end
```

Study the third probe: requesting `/exact` (no trailing slash) yields a 307 redirect to `/exact/` — the mux's canonicalisation for patterns rooted at a subtree-style path. It is correct behaviour, but it means a pattern like `/exact/{$}` still "occupies" `/exact`; design knowing the redirect exists, and do not be surprised by it in access logs.


#### Worked example 2 — full listing

```go
// Chapter 8, worked example 2: path values and wildcards.
// {id} takes exactly one segment; {path...} takes the rest of the
// path. r.PathValue is the only correct way to read them — parsing
// r.URL.Path by hand breaks on encoding and trailing slashes.
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "single segment id = %q\n", r.PathValue("id"))
	})
	mux.HandleFunc("GET /files/{path...}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "wildcard path = %q\n", r.PathValue("path"))
	})
	// {$} matches the exact end: /exact/ is NOT this route.
	mux.HandleFunc("GET /exact/{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "the exact /exact endpoint")
	})
	fmt.Println("listening on :18089")
	log.Fatal(http.ListenAndServe(":18089", mux))
}
```

### Guided lab: register the real table

1. In the project, register the Chapter 7 route table on your mux in `main` (or a `routes` function returning the mux, Chapter 5-style), with placeholder-free handlers from Chapter 6 where they exist (`/health`, stub task endpoints are fine for the rest).
2. Probe every route, plus: `PUT /tasks` (405 with `Allow: GET, HEAD, POST`) and `POST /tasks/1` (405 with `Allow: DELETE, GET, HEAD, PUT`). Save the outputs.
3. Deliberately add a conflicting pattern (`{taskID}` beside `{id}`), run, and save the panic. Remove it, and write the one-name rule into a comment at the top of the routes function.


> ***Guided lab.***
>
> Checkpoint: saved probes match the predicted `Allow` headers exactly, and the conflict panic text is in your lab notes with its fix stated in one sentence.


4. Answer Weekly Checkpoint Quiz 2 before the next session.

### Practice exercises

1. **(core)** Two registrations panic together. Identify which, and fix them by renaming to one parameter name: `GET /projects/{pid}`, `GET /projects/{projectID}`, `GET /projects/{pid}/tasks`.
2. **(core)** Build a precedence experiment: register a literal, a `{param}`, and a `{rest...}` pattern that can all match `/a/b` and `/a/b/c`; probe both paths and record which handler wins each time.
3. **(core)** Explain, in your own words and with one example, why `GET /files/{path...}` and `GET /files/recent` can coexist but `GET /files/{name}` and `GET /files/{path}` cannot.
4. **(stretch)** Register host patterns (`api.example.test` versus a bare path) on one mux and probe with `curl -H "Host: ..."`. Note where host patterns would matter (multi-tenant services) and why this course's API does not use them.

### Common errors and pitfalls

- **Two names for one parameter** across files or PRs (`{id}`, `{taskID}`). The panic is the mux asking you to pick. Pick once, document, move on.
- *Expecting `{id}` to match an empty segment.* It does not; `/tasks/` is not `/tasks/{id}` with an empty ID. Trailing-slash behaviour is its own design decision — make it consciously.
- *Reaching for a subtree pattern (`/tasks/`) for a resource.* It swallows paths you never designed (`/tasks/anything/at/all`). Exact patterns plus `{$}` keep the table honest.
- **Testing handlers without the mux** and shipping a `PathValue` name typo as an empty-string bug. Chapter 5's rule exists for this.

### Session summary

Patterns are method + segmented path; parameters capture one segment, `{name...}` captures the rest, `{$}` pins the end. Overlapping patterns that precedence cannot separate panic at registration with both patterns named — a design review delivered by the runtime. `PathValue` reads what the pattern declared.


> ***Key points.***
>
> 
> - Literal > parameter > wildcard in specificity; equal-specificity overlaps panic at startup.
> - `{id}` matches one non-empty segment; `{path...}` matches the remainder; `{$}` matches only the end.
> - GET patterns serve HEAD too — that is why `Allow` lists HEAD.
> - One parameter name per route, everywhere, forever.
> 


### Recommended videos

- **The standard library now has all you need for advanced routing in Go** — Dreams of Code — https://www.youtube.com/watch?v=H7tbjKFSg58 — about 13 minutes (chapters: path params 0:22, method routing 2:09, middleware 6:07, chaining 8:56, subrouting 10:04, context 11:24). The path-params and subrouting sections are this chapter from the screen; compare its precedence examples with your lab results.
