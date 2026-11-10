## Chapter 20 — Meet Gin: the same service, a different surface

**Objectives.** By the end of this session you can build the same routes in Gin — router, route groups, `gin.Context`, JSON rendering; and you have begun the port of your own service, endpoint by endpoint, against the contract your stdlib version already satisfies.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### What Gin is — and is not

Gin is a framework built **on top of** `net/http`: a `gin.Engine` is itself an `http.Handler`, so everything underneath this chapter is the server you built in Chapters 1–19, unchanged. What Gin adds:

- A radix-tree router with `:param` segments (its own syntax — not the mux's `{param}`), route groups with shared prefixes and middleware, and method helpers (`r.GET(...)`, `r.POST(...)`).
- `gin.Context`: a per-request object bundling the `ResponseWriter`, the request, path parameters, and helpers — `c.JSON(status, v)`, `c.Param("id")`, `c.Query("done")`, `c.BindJSON(&v)`.
- A middleware ecosystem and conventions (`gin.HandlerFunc`, `c.Next()`, `c.Abort()`).

What it deliberately does not change: the server, the lifecycle, the concurrency model, the store, your envelope discipline — all of which is why this course ports an existing service instead of starting over: the comparison stays honest because almost everything except the HTTP surface is held constant.

Two Gin facts to hold from the start. First, `gin.Context` is pooled and recycled between requests; like `r.Context()` (Chapter 15), it must not be kept or passed to goroutines that outlive the handler without copying what you need. Second, Gin's defaults are louder than the stdlib's: a fresh engine logs its route table and a debug-mode warning at startup, and defaults like its JSON content type include a charset (`application/json; charset=utf-8`) — a small, real contract difference from your stdlib version's exact `application/json`, which clients doing strict header comparison would notice. Frameworks have opinions; the port's job is to inventory them.

#### The port's ground rule

The port reuses the domain wholesale: `cmd/taskd-gin` imports the same `internal/tasks` — the store, the types, the validation, the envelope (this is Chapter 18's layout paying off, and the reason the port lives inside the module). Only the HTTP surface is rewritten in Gin idiom: routing, parameter extraction, body binding, response rendering. Same data file format, same statuses, same envelope bodies. Any difference that survives is a **finding**, recorded for Chapter 22 — not quietly normalised away.

### Worked example 1: the Gin surface

```go
type server struct{ store tasks.TaskStore }

func (s *server) routes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(requestIDMiddleware())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/tasks", s.list)
	r.POST("/tasks", s.create)
	r.GET("/tasks/:id", s.get)
	r.PUT("/tasks/:id", s.update)
	r.DELETE("/tasks/:id", s.remove)
	return r
}
```

And one handler in full, against the same store the stdlib server uses (the error helpers here are thin local adapters rendering the project's envelope):

```go
func (s *server) create(c *gin.Context) {
	var in taskInput
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, http.StatusBadRequest, "bad_request", "request body is not valid JSON")
		return
	}
	if problems := validate(in); len(problems) > 0 {
		writeError(c, http.StatusBadRequest, "validation_failed", "request failed validation", problems)
		return
	}
	t, err := s.store.Create(in.Title)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.Header("Location", "/tasks/"+strconv.FormatInt(t.ID, 10))
	c.JSON(http.StatusCreated, t)
}
```

First probes against the port (real captured output) — compare with Chapter 12's:

```sh
$ curl -s -i -X POST http://localhost:18095/tasks -d '{"title":"Via Gin"}'
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Location: /tasks/1

{"id":1,"title":"Via Gin","done":false,"created_at":"2026-11-09T21:55:42.194739358Z"}

$ curl -s http://localhost:18095/tasks/99
{"error":{"code":"not_found","message":"task not found"}}
```

Same contract, held. The differences accumulate in Chapter 21, where binding's defaults diverge from the strict decoder's.


#### The port's main file, in full (`cmd/taskd-gin/main.go`)

```go
// Command taskd-gin is the Gin port of the task manager service
// (chapters 20–21). It lives in the same module as cmd/taskd — which
// is also why it may import internal/tasks: an internal package is
// importable only inside its own module tree (chapter 18).
//
// The Gin port of the task manager service.
// The store, the validation rules, and the error envelope are the
// project's own — only the HTTP surface changes. A client cannot
// tell which implementation answered: that is the acceptance test.
package main

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"taskmanager/internal/tasks"
)

// envelope writes the project's error shape from a Gin handler.
// Gin's own default error JSON looks different; keeping the contract
// identical across implementations is deliberate extra work, and
// chapter 21 prices it honestly.
func envelope(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}

type server struct {
	store tasks.TaskStore
}

func (s *server) routes() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery()) // Gin's recovery: a 500 with an empty body, not our envelope

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/tasks", s.list)
	r.POST("/tasks", s.create)
	r.GET("/tasks/:id", s.get)
	r.PUT("/tasks/:id", s.update)
	r.DELETE("/tasks/:id", s.remove)
	return r
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		envelope(c, http.StatusNotFound, "not_found", "task not found")
		return 0, false
	}
	return id, true
}

func (s *server) list(c *gin.Context) {
	var done *bool
	if raw := c.Query("done"); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			envelope(c, http.StatusBadRequest, "bad_request", "query parameter done must be true or false")
			return
		}
		done = &b
	}
	list := s.store.List(done, 50, 0)
	if list == nil {
		list = []tasks.Task{}
	}
	c.JSON(http.StatusOK, gin.H{"tasks": list})
}

type taskInput struct {
	Title string `json:"title" binding:"required"`
	Done  bool   `json:"done"`
}

func (s *server) create(c *gin.Context) {
	var in taskInput
	// ShouldBindJSON is convenient and dangerous in equal measure:
	// it does not reject unknown fields, and its error text is
	// framework-shaped. Chapter 21 compares it with the project's
	// strict decoder; here we keep Gin's way to feel the difference.
	if err := c.ShouldBindJSON(&in); err != nil {
		envelope(c, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	t, err := s.store.Create(in.Title)
	if err != nil {
		envelope(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.Header("Location", "/tasks/"+strconv.FormatInt(t.ID, 10))
	c.JSON(http.StatusCreated, t)
}

func (s *server) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	t, err := s.store.Get(id)
	if errors.Is(err, tasks.ErrNotFound) {
		envelope(c, http.StatusNotFound, "not_found", "task not found")
		return
	}
	if err != nil {
		envelope(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.JSON(http.StatusOK, t)
}

func (s *server) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in taskInput
	if err := c.ShouldBindJSON(&in); err != nil {
		envelope(c, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	t, err := s.store.Update(id, in.Title, in.Done)
	if errors.Is(err, tasks.ErrNotFound) {
		envelope(c, http.StatusNotFound, "not_found", "task not found")
		return
	}
	if err != nil {
		envelope(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.JSON(http.StatusOK, t)
}

func (s *server) remove(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := s.store.Delete(id); err != nil {
		if errors.Is(err, tasks.ErrNotFound) {
			envelope(c, http.StatusNotFound, "not_found", "task not found")
			return
		}
		envelope(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}
	c.Status(http.StatusNoContent)
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	store, err := tasks.OpenFileStore("tasks-gin.json")
	if err != nil {
		log.Fatal(err)
	}
	s := &server{store: store}
	log.Print("gin port listening on :18095")
	log.Fatal(http.ListenAndServe(":18095", s.routes()))
}
```

### Guided lab: port the read endpoints

1. Create `cmd/taskd-gin` in the project module; wire the same `OpenFileStore` and configuration as `cmd/taskd` (a different default port, so both can run side by side).
2. Port `/health`, `GET /tasks` (with Chapter 9's query policy — read parameters from `c.Query` into the same validation), and `GET /tasks/:id`.
3. Run both servers against copies of the same data file and diff the probe outputs for the read endpoints. Every difference goes in your findings list with a cause.


> ***Guided lab.***
>
> Checkpoint: read endpoints serve identical statuses and bodies on both servers; differences (headers included) are listed with causes, not vibes.


### Practice exercises

1. **(core)** Organise the Gin routes into a group (`/api/v1`) with a group-level middleware, keeping the un-grouped `/health` outside it. Note what group middleware makes easy that the stdlib chain from Chapter 14 does differently.
2. **(core)** Implement request-ID middleware the Gin way: generate the ID, set it on the response header, and stash it in the Gin context (`c.Set`) for the logging middleware to find. Compare with Chapter 14's `context.Context` approach in two sentences.
3. **(core)** Port `DELETE` and verify the 204/404 pair matches the stdlib contract exactly.
4. **(stretch)** Serve the Gin engine **through** the stdlib server struct from Chapter 1 (explicit timeouts), rather than `r.Run(...)`. State what `r.Run` hides that you now control.

### Common errors and pitfalls

- *Treating `gin.Context` as `context.Context`.* They share a word, not a contract: request deadlines live in `c.Request.Context()`; the Gin context is a handler-scoped bundle. Mixing them up loses cancellations.
- *Forgetting `ReleaseMode`.* Debug mode's startup noise and per-request behaviour differ; production binaries set the mode explicitly, as the port does.
- **Porting the store too.** The exercise is one variable changed. A "port" that also rewrites persistence compares nothing.
- **Assuming parameter syntax parity.** `:id` (Gin) versus `{id}` (mux) differ in wildcard behaviour as well as spelling — Gin has no multi-segment `{rest...}` equivalent under the same syntax (its `*filepath` catch-all has different matching rules). Inventory, don't assume.

### Session summary

Gin is an `http.Handler` with a router, a bundled request context, and strong defaults; the server underneath is unchanged. The port reuses the entire domain layer and rewrites only the HTTP surface, holding statuses and envelope bodies constant so that Chapter 21's binding differences — and Chapter 22's verdict — mean something.


> ***Key points.***
>
> 
> - `gin.Engine` is an `http.Handler`; Chapters 1–19 still apply underneath.
> - Port rule: same store, same contract, only the surface changes; every surviving difference is a recorded finding.
> - `gin.Context` is pooled and handler-scoped; deadlines still live in `c.Request.Context()`.
> 


### Recommended videos

- **Go API Tutorial — Make An API With Go** — Tech With Tim — https://www.youtube.com/watch?v=bj77B59nkTQ — about 38 minutes (Gin router setup 9:22, GET endpoints 9:50, POST and body binding 14:22, by-ID handlers 21:51, query parameters 29:01). Watch the POST/binding section before Chapter 21 and note where its error handling differs from this course's envelope discipline.
