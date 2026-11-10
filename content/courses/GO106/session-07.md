## Chapter 7 — `ServeMux` routing with Go 1.22+ patterns

**Objectives.** By the end of this session you can design a complete, conventional route table for a resource; explain what REST's uniform interface asks of you here (and what you deliberately skip); and separate routing concerns from handler logic.

**Time budget.** About 2 hours: 45 minutes theory, 75 minutes hands-on.

### Theory

#### Resources, not verbs

A REST route table names **things** (nouns, plural) and lets the method carry the verb:

```
GET    /tasks          list
POST   /tasks          create
GET    /tasks/{id}     read one
PUT    /tasks/{id}     replace one
DELETE /tasks/{id}     delete
```

The anti-pattern — `POST /createTask`, `GET /getTasks?id=3`, `POST /tasks/delete/3` — buries the operation in the path, where it cannot be reasoned about uniformly: caches, method-based routing (this chapter's mux patterns), and client conventions all key off the method. When a route "needs" a verb in its path, that is usually a sign the resource was named wrongly, or the operation is really a state transition on a resource (which Chapter 13 handles with PUT semantics rather than verb routes).

Design before code: the deliverable of this chapter is a **route table** — method, pattern, success status, error cases — agreed before implementation (Chapter 8 registers it; Chapters 11–13 fill in decoding, errors and semantics). Route tables are cheap to review and expensive to change after clients exist.

#### The uniform interface, pragmatically

REST, as Fielding defined it, asks for more than JSON over HTTP: a uniform interface, statelessness, cacheability, and hypermedia. This course adopts the parts with daily engineering value and is honest about skipping the rest:

- **Adopted:** resource identification by URL; manipulation through representations (the JSON document is the resource's state, transferred whole); self-descriptive messages (status codes and content types carry meaning — Chapters 4 and 11); statelessness (no server-side session; every request carries what it needs).
- **Skipped, knowingly:** hypermedia controls (links inside responses driving the client). Most production JSON APIs skip it too; GO202 revisits API design trade-offs with security in scope. Your decision record habit from this course: skip deliberately, in writing — not by never hearing of it.

#### Verbs on the wire: safe and idempotent

Two properties of methods matter for design (Chapter 13 cashes them in):

- **Safe** methods (GET, HEAD) do not change state; clients, caches and crawlers may retry them freely. A GET that mutates is a bug with good PR.
- **Idempotent** methods (GET, PUT, DELETE) can be repeated with the same end state. POST is neither safe nor idempotent — which is why "retry the create" is a design question and "retry the delete" is not.

### Worked example 1: the task route table, probed live

Patterns registered (Chapter 8 explains them in full):

```go
mux.HandleFunc("GET /health", ...)          // alongside the resource routes
mux.HandleFunc("GET /tasks", listTasks)
mux.HandleFunc("POST /tasks", createTask)
mux.HandleFunc("GET /tasks/{id}", getTask)
mux.HandleFunc("PUT /tasks/{id}", replaceTask)
mux.HandleFunc("DELETE /tasks/{id}", deleteTask)
```

The handlers are placeholders at this stage — each prints its own name — because this chapter's claim is about routing, not logic. Probing the assembled table (real captured output):

```sh
$ curl -s http://localhost:18088/tasks
handler: listTasks

$ curl -s http://localhost:18088/tasks/1
handler: getTask

$ curl -s -i -X PUT http://localhost:18088/tasks
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD, POST
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Content-Length: 19

Method Not Allowed

$ curl -s http://localhost:18088/missing
404 page not found
```

Three observations. First, dispatch is exact: `/tasks` and `/tasks/1` reach different handlers, from patterns alone. Second, the wrong-method probe (`PUT` against the collection, which only declares GET and POST) returns 405 with an `Allow` header computed from the patterns matching that path — GET, POST, and HEAD, which the mux adds wherever GET exists. Probe the item path the same way and you get `Allow: DELETE, GET, HEAD, PUT` — always the methods of the patterns matching **that** path, no more, no less. Third, the 405 and 404 bodies are the mux's own plain text; Chapter 11 replaces them with the API's error format, because clients should never have to parse two dialects from one API.


#### Worked example 1 — full listing

```go
// Chapter 7, worked example 1: the task API route table, registered
// with Go 1.22+ method patterns and probed with curl. Handlers are
// placeholders that name themselves, so the probes prove routing
// alone. Note what the mux does for free: a known path with the
// wrong method gets a 405 with an Allow header.
package main

import (
	"fmt"
	"log"
	"net/http"
)

func placeholder(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "handler: %s\n", name)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", placeholder("health"))
	mux.HandleFunc("GET /tasks", placeholder("listTasks"))
	mux.HandleFunc("POST /tasks", placeholder("createTask"))
	mux.HandleFunc("GET /tasks/{id}", placeholder("getTask"))
	mux.HandleFunc("PUT /tasks/{id}", placeholder("updateTask"))
	mux.HandleFunc("DELETE /tasks/{id}", placeholder("deleteTask"))
	fmt.Println("listening on :18088")
	log.Fatal(http.ListenAndServe(":18088", mux))
}
```

### Guided lab: design the link-shortener table

The Semester 1 project also has a link shortener (from GO102). Design its route table on paper first: shorten (create), resolve (follow a code), inspect (read metadata), remove. Decide the success status for resolving — 200 with a JSON body, or a 302 redirect to the target? Justify from the client's perspective. Then implement the table with stub handlers returning fixed JSON, and probe each route plus one wrong-method case per resource.


> ***Guided lab.***
>
> Checkpoint: a written table exists for the link shortener (method, pattern, success status, errors per route), the stubs run, and the redirect-versus-JSON decision is argued in your notes, not just made.


### Practice exercises

1. **(core)** Add the link-shortener resource to worked example 1's server: `POST /links`, `GET /links/{code}` with stub handlers, and probe both.
2. **(core)** Given the route table `GET /reports`, `POST /reports/{id}/regenerate`, `DELETE /reports/{id}` — criticise the middle route against this chapter's rules and redesign it (hint: what is the resource after regeneration?). Write the redesign and its trade-off.
3. **(core)** A teammate proposes `GET /tasks/delete/{id}` "because the UI uses links". Write the three-sentence refusal a senior would give, grounded in safe methods and one concrete failure scenario.
4. **(stretch)** Probe subtree behaviour: register `/files/` and `/files/{$}` on a scratch mux and map exactly which of `/files`, `/files/`, `/files/a/b` each pattern matches. This previews Chapter 8's wildcard rules.

### Common errors and pitfalls

- **Verbs in paths.** `/deleteTask` forfeits method-based tooling, caching semantics, and dignity. Name the resource; let the method speak.
- **Singular nouns and mixed conventions.** `/task` beside `/tasks`. Pick plural resource names and never deviate; clients pattern-match your table.
- **Designing routes per endpoint whim.** Statuses, error shapes, and ID formats drift endpoint by endpoint. The table is designed once, whole, before implementation.
- **A GET that changes something "just this once"** — a counter, a "mark as read". Retries and prefetchers will change it many times. If it mutates, it is not a GET.

### Session summary

Route tables are designed as a whole, on paper, before code: plural resource nouns, methods carrying the verbs, success and error statuses per route. REST's statelessness and self-descriptive messages are adopted; hypermedia is a conscious, recorded skip. Safe and idempotent method semantics drive design decisions that Chapter 13 makes precise.


> ***Key points.***
>
> 
> - Nouns in paths, verbs in methods. The table precedes the code.
> - GET is safe; PUT and DELETE are idempotent; POST is neither.
> - `Allow` headers and 405s are the mux enforcing your table — predict them from the rules.
> 


### Recommended videos

- **The standard library now has all you need for advanced routing in Go** — Dreams of Code — https://www.youtube.com/watch?v=H7tbjKFSg58 — about 13 minutes (chapters: path params 0:22, method routing 2:09, host routing 3:45, middleware 6:07). Watch the method-routing section alongside this chapter's table, then keep it for Chapter 8.
