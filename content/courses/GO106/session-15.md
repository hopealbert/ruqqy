## Chapter 15 — Recovery, timeouts, and the request context

**Objectives.** By the end of this session you can implement panic recovery that renders the envelope and keeps the server alive; attach per-request deadlines via context; and state honestly what context cancellation can and cannot stop.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### What a panic does without recovery

`net/http` recovers from a handler panic at the connection level: the connection is closed abruptly, the client sees an empty reply (curl reports a transfer error), and the server logs a stack trace. The **server** survives — but the client contract does not: no status, no envelope, and a log line shaped for debugging rather than operations. Recovery middleware converts the same event into a controlled 500 in the envelope, logged with the request ID, inside the logging layer so the request log records the 500 (Chapter 14's ordering experiment, now with stakes):

```go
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
```

Recovery is the last line of defence, not an error-handling strategy: a recovered panic is a bug that shipped, and its log line should be treated as an alert, not noise. (If the panic happens after the handler already wrote part of a response, nothing can un-send it — recovery then can only log. Yet another argument for Chapter 6's buffer-first discipline.)

#### Context: the request's lifetime

`r.Context()` is cancelled when the client disconnects, when the server finishes with the request, or when a parent context ends. Handlers and store calls that check the context — passing it to a query, selecting on `ctx.Done()` beside a timer — stop spending resources on a conversation that is over. The project's Timeout middleware attaches a deadline:

```go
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

The honest limit, which the project's comment states and this course insists on: **Timeout cannot forcibly stop a handler that ignores its context.** Nothing in `net/http` can preempt a running goroutine. The middleware's real job is to **broadcast** the deadline; cooperating code hears it. A handler doing CPU-bound work in a tight loop will run to completion and its late write will fail or be discarded. Design timeouts as cooperation contracts, and set them at boundaries whose code you control (Chapter 19's server-level `WriteTimeout` is the blunt backstop).

The other two context lessons: values stored in context should be request-scoped metadata (the request ID pattern from Chapter 14: unexported key type, accessor function), never a dumping ground for dependencies; and the request context must never be stored beyond the request's life.

### Worked example 1: panic and deadline, probed

A standalone server with a `/panic` route, a `/slow` route that honours its deadline (selecting on `ctx.Done()` against a 5-second sleep, with the chain's timeout set to 1 second), and `/ok`. Real captured output:

```sh
$ curl -s -i http://localhost:18091/panic
HTTP/1.1 500 Internal Server Error
Content-Type: application/json

{"error":{"code":"internal","message":"internal server error"}}

$ curl -s -i http://localhost:18091/slow
HTTP/1.1 503 Service Unavailable
Content-Type: application/json

{"error":{"code":"timeout","message":"request deadline exceeded"}}

$ curl -s http://localhost:18091/ok
still alive
```

Note the third probe: after a panic and a timeout, the server answers normally. Note also the 503's `timeout` code — the **handler** produced it when its context fired; the middleware made that possible by installing the deadline, but a handler that slept through its context would have answered late with 200 instead, which is exactly the cooperation point.


#### Worked example 1 — full listing

```go
// Chapter 15, worked example 1: recovery and timeouts on a real
// server. /panic panics; recovery turns it into a 500 envelope and
// the server lives on. /slow sleeps while honouring its context:
// the timeout middleware cancels the context, the handler notices,
// and answers 503 itself. A handler that ignored its context could
// not be stopped this way — that limit is the lesson.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

func recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("recovered panic: %v", v)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, `{"error":{"code":"internal","message":"internal server error"}}`)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func timeout(d time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
		panic("database is on fire (simulated)")
	})
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(5 * time.Second):
			fmt.Fprintln(w, "finished slowly")
		case <-r.Context().Done():
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, `{"error":{"code":"timeout","message":"request deadline exceeded"}}`)
		}
	})
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "still alive")
	})

	handler := recovery(timeout(1 * time.Second)(mux))
	srv := &http.Server{Addr: ":18091", Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	log.Print("listening on :18091 (request timeout 1s)")
	log.Fatal(srv.ListenAndServe())
}
```

### Guided lab: complete the project's chain

1. Replace the Chapter 14 stubs with the real `Recovery` and `Timeout` above; set the chain's timeout to 10 seconds in `main`.
2. Re-run the Chapter 14 panic probe through the project chain: the response is the envelope 500, the request log shows 500 for the path, and the panic line carries the request ID.
3. Add a tests-only slow handler honouring context (select on `ctx.Done()`), probe it with a tightened test timeout, and save the 503-equivalent result.


> ***Guided lab.***
>
> Checkpoint: panic → envelope 500 + log lines with request ID; slow cooperative handler → deadline response; server alive after both.


### Practice exercises

1. **(core)** Write `/work` that simulates a 300 ms job honouring context (select on `ctx.Done()` versus `time.After`), and probe it under timeouts of 1 s (succeeds) and 100 ms (deadline response).
2. **(core)** Prove the client-disconnect case: start a slow cooperative request with `curl`, abort it mid-flight (Ctrl-C), and capture the server-side log line showing the context was cancelled. Note how the handler learned of the disconnect.
3. **(core)** A panic occurs in a handler after it wrote a 200 and half a body. Observe the client's view with recovery in the chain, and write the two sentences explaining why recovery cannot fix this case — and which earlier chapter's discipline prevents it.
4. **(stretch)** Apply the timeout to one route only (a route-specific chain) and argue the general rule: which routes deserve deadlines tighter than the server-wide default, and why the default still exists.

### Common errors and pitfalls

- **Recovery as error handling.** `panic` for control flow ("task not found, panic!") destroys the log's signal and the envelope's calm. Errors are values; panics are bugs.
- **Believing the timeout middleware kills work.** It cannot. Non-cooperating code ignores it entirely — audit the handlers that matter.
- *Storing `r.Context()`* in a struct for later use. After the request ends, the context is cancelled; later use fails mysteriously. Pass it down the call stack, never park it.
- *`context.Background()` deep in a handler* "to avoid cancellation". That severs the deadline deliberately. If a piece of work must outlive the request, that is a design decision (a worker, a queue — GO105/GO204 territory), made in the open.

### Session summary

Recovery turns connection-killing panics into logged, enveloped 500s while keeping the process alive — defence, not strategy. Context carries the request's deadline and the client's disconnect signal; the Timeout middleware installs the deadline, and only cooperating code can honour it. Both mechanisms complete the project's middleware chain.


> ***Key points.***
>
> 
> - Without recovery: closed connection, empty reply. With it: 500 envelope + structured log, server alive.
> - Timeout middleware broadcasts a deadline via context; it cannot preempt uncooperative code.
> - Context values: request-scoped metadata only, unexported keys, never stored past the request.
>
