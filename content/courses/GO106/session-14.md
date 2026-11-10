## Chapter 14 — The middleware pattern and request logging

**Objectives.** By the end of this session you can write middleware as composable handler wrappers; reason precisely about wrapping order and its observable consequences; capture response status with a wrapping `ResponseWriter` without breaking optional interfaces; and assemble request ID, logging, recovery and timeout middleware into a chain.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### Middleware is a function shape

```go
type Middleware func(http.Handler) http.Handler
```

A middleware takes a handler and returns a handler that does something before, after, or around calling the inner one. Composition is just nesting:

```go
handler = RequestID(Logging(Recovery(Timeout(mux))))
```

That nesting is the whole mechanism — no registry, no framework magic — and it makes the central fact of this chapter unavoidable: **the order of the chain is part of the program's meaning**, because each layer observes only what the layers inside it let escape.

Read a chain outside-in: the outermost middleware sees the request first and the response last; everything it must observe (including failures) must happen inside it, or be reported inward. This produces the chapter's key experiment (worked example 2): a panic inside the handler is converted into a 500 by the recovery middleware; whether the logging middleware **records** that 500 depends entirely on whether logging wraps recovery or vice versa.

#### The status recorder, and its trap

Logging needs the response status, but `http.ResponseWriter` does not let you read it back — so a middleware that logs must wrap the writer and remember what passed through:

```go
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK // implicit 200 on first Write
	}
	return r.ResponseWriter.Write(p)
}
```

The trap: wrapping the writer **hides optional interfaces** the real writer may implement — `http.Flusher` (streaming), `http.Hijacker` (websockets), `io.ReaderFrom`. A handler that type-asserts for `Flusher` gets "not supported" from your recorder unless the recorder also implements and forwards it. The standard mitigations: implement the common optional interfaces on your wrapper deliberately (exercise 4), or use a wrapper generated for the combinations. Know the trap exists even where you accept it: this course's recorder is used on JSON endpoints only, which never flush — a scoped, documented acceptance.

#### The chain's membership

The project's chain, outermost first: **RequestID → Logging → Recovery → Timeout → mux**.

- **RequestID** mints (or propagates) an ID per request, stores it in the request context, and echoes it in an `X-Request-Id` response header — you have seen it in probe outputs since Chapter 12.
- **Logging** (with the recorder) emits one structured `slog` line per request: method, path, status, duration, request ID.
- **Recovery** converts panics to the 500 envelope.
- **Timeout** attaches a deadline context (Chapter 15 gives it teeth).

Order rationale: RequestID is outermost because everything downstream logs with the ID; Logging wraps Recovery so recovered panics are logged **as 500s** (not as suspicious 200s or missing lines); Recovery wraps Timeout and the mux so nothing inside can crash the process.

### Worked example 1: nesting made visible

Three tracing middlewares print on entry and exit around a handler. Captured output:

```
-> A-requestID in
-> B-logging in
-> C-recovery in
   handler runs
<- C-recovery out
<- B-logging out
<- A-requestID out
```

Onion order, exactly: first in, last out. If you can predict this diagram for any chain, you understand middleware; the rest is application.

### Worked example 2: the ordering experiment

The same panicking handler, wrapped both ways. Captured output:

```
Arrangement 1: logging OUTSIDE recovery (the project's chain)
LOG GET /panic -> 500
client status: 500

Arrangement 2: recovery OUTSIDE logging
client status: 500 (note: no LOG line — the panic unwound past logging before it could record)
```

In arrangement 2 the client is equally well served — and your logs contain **no trace** of a crashing endpoint. Order is not tidiness; order decides what you can observe in production.


#### The project's middleware, in full (`internal/tasks/middleware.go`)

```go
package tasks

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

// Middleware is the standard shape: a function that wraps a Handler
// and returns a Handler. Chains read outside-in: the first middleware
// in the chain is the first to see the request.
type Middleware func(http.Handler) http.Handler

// Chain applies middleware so that Chain(h, a, b) runs a, then b,
// then h for each request, and unwinds in reverse.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

type ctxKey string

const requestIDKey ctxKey = "request-id"

// RequestID gives every request a correlation ID: the client's
// X-Request-Id when supplied, otherwise a fresh random one. The ID is
// stored in the request context and echoed in the response header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			var b [8]byte
			_, _ = rand.Read(b[:])
			id = hex.EncodeToString(b[:])
		}
		w.Header().Set("X-Request-Id", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFrom returns the correlation ID stored by RequestID.
func RequestIDFrom(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

// statusRecorder wraps ResponseWriter to capture the status code for
// logging. It deliberately implements only the core interface;
// handlers that need Flusher or Hijacker must be given a wrapper that
// preserves them (see chapter 14 for the trap and the options).
type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.wrote {
		return
	}
	s.status = code
	s.wrote = true
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if !s.wrote {
		s.WriteHeader(http.StatusOK)
	}
	return s.ResponseWriter.Write(b)
}

// Logging records one structured line per request: method, path,
// status, duration, request ID. It must sit inside Recovery in the
// chain if panics are to be logged with a 500 status.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", RequestIDFrom(r.Context()),
		)
	})
}

// Recovery converts a handler panic into a 500 envelope and keeps the
// server alive. net/http already recovers panics per connection, but
// it just closes the connection — the client sees an empty reply and
// nothing structured is logged. Recovery belongs INSIDE the logging
// middleware, so the 500 it writes is captured by the status recorder
// and appears in the request log.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("panic recovered",
					"panic", v, "path", r.URL.Path,
					"request_id", RequestIDFrom(r.Context()))
				writeError(w, internal(nil))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Timeout bounds each request's context with a deadline. Work that
// respects r.Context() — a database call, a sleep in a select, a
// store operation — stops when the deadline passes. Timeout cannot
// forcibly stop a handler that ignores its context (nothing in
// net/http can); chapter 15 demonstrates a handler that honours the
// deadline and answers with a timeout response itself.
func Timeout(d time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
```

### Guided lab: build the project's chain

1. Implement `Chain` (apply a list of middlewares in order), `RequestID` (ID from `crypto/rand` hex, into context + header), `statusRecorder`, `Logging` (slog, after-call line including the recorded status), and stubs for Recovery/Timeout that Chapter 15 completes.
2. Wrap the project's mux with the chain in `main`; probe `/health` and a 404 and save the log lines: both must carry request IDs, and the 404 must log status 404.
3. Add the panic probe handler (scratch build only), reproduce both arrangements from worked example 2, then keep arrangement 1.


> ***Guided lab.***
>
> Checkpoint: log lines show request ID + correct statuses for 200 and 404; the ordering experiment's two outputs are in your notes with the one-sentence explanation. Milestone M3's observability half is in place.


### Practice exercises

1. **(core)** Write an API-key middleware: requests without the expected `X-Demo-Key` header receive a 401 envelope. Place it in a chain and justify its position relative to logging (should rejected requests be logged? Decide, and say why).
2. **(core)** Test the status recorder: cases for explicit `WriteHeader(404)`, implicit 200 via `Write` only, and `WriteHeader(204)` with no write.
3. **(core)** Add a `duration_ms` field to the logging middleware's line and confirm it appears once per request, including for the panic case under the project's chain.
4. **(stretch)** Make the recorder preserve `http.Flusher`: implement `Flush()` forwarding to the underlying writer when it supports it, and prove it with the streaming endpoint from Chapter 4's stretch exercise passing through the middleware unchanged.

### Common errors and pitfalls

- **Recovery inside logging** (or absent around the mux). Panics then escape logging — or kill the connection without a response at all. The experiment's arrangement 2, shipped.
- **A recorder that reports 0** for handlers that only call `Write`. The implicit-200 case must set the status in `Write`, as the code above does.
- **Middleware that swallows the request body** for logging and forgets Chapter 3: the body reads once. Logging bodies requires buffering and **replacing** `r.Body` for the inner handler.
- **Per-route chains built ad hoc.** One chain, assembled in `main`, wrapping the whole mux; exceptions (a route without the timeout) are deliberate and visible.

### Session summary

Middleware is handler-wrapping with onion semantics: first in, last out, and outer layers see only what inner layers let through. The project's order — RequestID, Logging, Recovery, Timeout — is argued from observability: panics must land in the log as 500s. The status recorder is the standard tool, carrying a known, scoped limitation around optional writer interfaces.


> ***Key points.***
>
> 
> - `func(http.Handler) http.Handler` — composition is nesting; order is semantics.
> - Logging outside Recovery, or crashes vanish from your logs.
> - The recorder must handle implicit 200; wrapping hides `Flusher`/`Hijacker` unless forwarded.
> - One chain in `main`, wrapping the whole mux.
> 


### Recommended videos

- **The standard library now has all you need for advanced routing in Go** — Dreams of Code — https://www.youtube.com/watch?v=H7tbjKFSg58 — about 13 minutes (middleware 6:07, chaining 8:56). Compare its chaining helper with this chapter's `Chain`, then run its example order against your tracing experiment.
