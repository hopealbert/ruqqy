## Chapter 2 — Handlers, `HandlerFunc`, and the mux you own

**Objectives.** By the end of this session you can implement the `Handler` interface directly and via `HandlerFunc`; explain why production code creates its own `ServeMux` instead of using the package-level registration functions; and choose between a handler struct and a closure with a reason, not a habit.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### One interface runs everything

The whole of `net/http` server programming hangs off a single interface:

```go
type Handler interface {
	ServeHTTP(ResponseWriter, *Request)
}
```

Anything with that one method is a handler: your mux is a handler; middleware is a handler that wraps a handler (Chapter 14); the `Server` accepts any handler. When you see a Go web framework's core type, look for this interface — it is almost always there, because `Server.Handler` demands it.

Most handlers are plain functions, and `http.HandlerFunc` is the adapter that gives a function the method it lacks:

```go
type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) {
	f(w, r)
}
```

That is the entire trick — a function type with a method that calls itself. GO103 taught you this pattern (methods on named types); here it is doing real work.

#### Two ways to write a handler

A **closure** handler captures what it needs from its surroundings: configuration, a start time, a small cache. It is the right tool when the state is private to that one handler and created beside it. A **struct** handler carries dependencies in fields — a store, a logger, a configuration struct. It is the right tool when the dependency is shared, substituted in tests, or substantial enough to name. The project's handlers (from Chapter 6 on) are a struct holding the `TaskStore` for exactly those reasons: tests inject a fake store (Chapter 5), and Chapter 16 swaps the store's implementation without touching handler code. When a closure starts capturing four or five values, it is asking to become a struct.

#### Own your mux

The package-level functions `http.Handle` and `http.HandleFunc` register routes on a global variable, `DefaultServeMux`, and `ListenAndServe(addr, nil)` serves from it. Three problems follow. First, **global state**: any package you import can register routes on your server, and two libraries that both claim `/metrics` collide in your process. Second, **testability**: tests in the same package share the registrations and pollute each other. Third, **multiplicity**: you cannot run two different servers (public and admin, say) with different route sets in one process. The fix costs one line — `mux := http.NewServeMux()` — and from then on your routes are a value you own, pass, wrap, and test. Every serious Go service does this; this course does it from Chapter 1.

### Worked example 1: two handler styles on one mux

```go
// Chapter 2, worked example 1: the two handler styles on one owned mux —
// a struct carrying a dependency, and a closure via HandlerFunc.
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// greetHandler is a struct: it needs a dependency (a greeting prefix),
// so a plain function is not enough. It implements http.Handler.
type greetHandler struct {
	prefix string
}

func (g greetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "world"
	}
	fmt.Fprintf(w, "%s, %s!\n", g.prefix, name)
}

func main() {
	mux := http.NewServeMux()

	// Style 1: struct handler, dependency in a field.
	mux.Handle("GET /greet", greetHandler{prefix: "Hello"})

	// Style 2: a function value adapted by http.HandlerFunc. The
	// closure captures `started` — state the handler needs, with no
	// package-level variable.
	started := time.Now()
	mux.HandleFunc("GET /uptime", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "up for %s\n", time.Since(started).Round(time.Second))
	})

	log.Print("listening on :18082")
	log.Fatal(http.ListenAndServe(":18082", mux))
}
```

Note the two registration calls: `mux.Handle` takes a `Handler` (the struct), `mux.HandleFunc` takes a function and adapts it. Real captured output:

```sh
$ curl -s http://localhost:18082/greet
Hello, world!
$ curl -s "http://localhost:18082/greet?name=Ada"
Hello, Ada!
$ curl -s http://localhost:18082/uptime
up for 1s
```

### Guided lab: convert the project skeleton

1. In `cmd/taskd/main.go`, register two routes on your owned mux: a `GET /health` closure answering `ok`, and a struct handler `versionHandler` with a `version` field answering with its version string on `GET /version`.
2. Add a package-level experiment: in a scratch file (not the project), register a route with `http.HandleFunc` and serve with a nil handler. Probe it. Then delete the scratch file — the point is to have **seen** the global mux work so you recognise it in other people's code.


> ***Guided lab.***
>
> Checkpoint: both project routes answer; you can state one concrete risk of the package-level functions (global registration by any imported package).


3. Write the short note your future self needs, as a comment above the mux creation in `main.go`: when this codebase uses struct handlers and when closures. Commit.

### Practice exercises

1. **(core)** Write a struct handler with a mutex-guarded visit counter, plus a second route that reports the count. Explain in a comment why the struct serves this better than two closures.
2. **(core)** Implement the same counter as a closure. Note precisely what becomes awkward when the second route needs the count.
3. **(core)** Take any tutorial-style program using `http.HandleFunc` and a nil handler (write one if needed) and refactor it to an owned mux with no other change. Confirm identical probe results.
4. **(stretch)** Without method patterns, write a handler registered for all methods that itself rejects non-GET requests with 405 and an `Allow` header. This is what pre-1.22 code did everywhere; know its shape so old code is not mysterious.

### Common errors and pitfalls

- **Registering the same pattern twice.** The mux panics at registration. Duplicate registration usually means an `init()` or a shared setup function runs twice — another reason to keep registration in one visible place in `main`.
- **Passing nil as the server's handler "temporarily".** Nil means `DefaultServeMux`, which means whatever state other code registered. If your routes "don't work" but something answers, check what you passed.
- **A handler struct copied by value with a mutex inside.** Mutexes must not be copied (GO103/GO105); if your struct holds one, register a pointer to the struct. `go vet`'s copylocks check will catch the mistake — run it.
- **Package-level handler state "for convenience".** A `var store = ...` at package scope is the global-mux mistake one level down: untestable, unswappable, and racy by default.

### Session summary

Handlers are values: struct handlers carry named dependencies and invite substitution in tests; closures capture small, private state. The mux is also a value — create your own, because the global `DefaultServeMux` collects registrations from every imported package and cannot be tested or duplicated cleanly.


> ***Key points.***
>
> 
> - `http.Handler` is one method; `HandlerFunc` adapts a function to it.
> - Struct handler when dependencies are shared or substituted; closure when state is small and private.
> - Always `http.NewServeMux()`; never the package-level registration functions in a real service.
> 


### Recommended videos

- **Handlers and Routes in Go** — Gary Clarke — https://www.youtube.com/watch?v=uqQbNkK2c5c — a short "Go Byte" lesson (runtime not exposed on the video page). Watch for how routes are registered on the default mux — then contrast it with this chapter's owned mux and name what changes.
