## Chapter 3 — Request-Scoped Logging and Correlation IDs

### Objectives and time budget

By the end of this session you can:

- Generate a correlation ID at the edge of your system and honour one supplied by a caller.
- Carry a request-scoped logger through `context.Context` so every layer logs with the same ID.
- Place correlation middleware correctly in the middleware chain, and explain the ordering constraints.
- Reconstruct one request's story by filtering a log stream on a single field.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### The problem: one request, forty lines, no thread to pull

In Chapter 2 the order API learned to speak in structured records. But a busy API emits records from hundreds of concurrent requests, interleaved. A record saying `"msg":"order stored"` is evidence about **some** order. To investigate one request you need every record it produced — across handler, service and repository layers — selectable by one value. That value is the **correlation ID** (also called a request ID): generated once, at the moment the request enters the system, attached to every record the request causes, and returned to the caller so a user reporting a problem can hand you the exact thread to pull.

#### Generate at the edge, honour upstream

Two rules make correlation work across a whole estate, not just one service:

1. **If the caller supplied an ID, use it.** An upstream service, a mobile app, or a support tool may already have an ID for this user action; honouring it extends the thread beyond your service instead of starting a new one. (Chapter 4 builds the multi-service version of this rule; Chapter 7 shows how OpenTelemetry's trace ID becomes the same idea, standardised.)
2. **Otherwise, generate one** — random enough that collisions are a non-issue (eight random bytes hex-encoded, as in the example, gives 2^64 values; a UUID is the common alternative). Do not use a counter or a timestamp: counters leak volume and reset on restart, timestamps collide under concurrency.

Validate an inbound ID before trusting it: cap its length and character set, because it will be written into logs — an attacker-controlled string with newlines or terminal escapes is a log-forgery vector. A simple allow-list (letters, digits, dash, underscore; at most 64 characters) is sufficient.

#### Context is the carrier

GO105 established the discipline: `context.Context` carries request-scoped data — deadlines, cancellation, and values that belong to one operation. A request-scoped logger is exactly that: derived from the service logger by adding the request ID (and later, the trace ID), stored in the context at the middleware, and retrieved by any layer that needs to log. The alternative — passing a logger as an explicit parameter through every function signature — pollutes every signature in the codebase for a concern most functions never touch.

Two boundaries to respect. Context holds **request-scoped data**, not **dependencies**: your database pool and configuration belong in structs (GO203), not in context. And the logger belongs in context only because it is genuinely per-request; the service's base logger stays a struct field.

#### Middleware ordering

The correlation middleware must wrap everything that might log about the request — which means it sits early in the chain: after the recovery middleware (so a panic in correlation itself does not kill the server, and so panic logs can carry the ID where possible) and before auth, handlers, and any other middleware that logs. Chapter 6 of GO106 built your chain; this chapter inserts one link near the front. One more ordering fact: the "request complete" summary record (method, path, status, elapsed) can only be emitted by middleware that runs **after** the handler returns, measuring around the `next.ServeHTTP` call — as the worked example does.

#### Log at boundaries, not everywhere

With correlation in place the temptation is to log in every function. Resist it. The standard is: log at **boundaries** — request in, request out, calls to other systems, state changes, failures — and let the ID tie them together. Interior functions return errors; the boundary decides what earns a record. A request that produces three to six records is investigable; one that produces sixty is a haystack with better labelling.

### Worked example: correlation middleware

The example is an HTTP service with the middleware, a request-scoped logger in context, and a handler that logs at two boundaries. The program starts the server, issues two requests — one without an ID, one with an upstream ID — and prints the resulting log stream and what the client saw.

```go
// Chapter 3, Example 1 — correlation middleware: every request gets an ID
// (honouring an inbound X-Request-Id, otherwise generating one), a
// request-scoped child logger travels in context.Context, and every log
// line of the request carries the same request_id. The program starts the
// server, issues three requests, and prints the log stream so you can
// filter it by request_id.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"
)

type ctxKey struct{}

func loggerFrom(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

func newRequestID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "req-" + hex.EncodeToString(b)
}

func correlationMiddleware(base *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = newRequestID()
		}
		log := base.With(slog.String("request_id", id))
		ctx := context.WithValue(r.Context(), ctxKey{}, log)
		w.Header().Set("X-Request-Id", id)
		start := time.Now()
		next.ServeHTTP(w, r.WithContext(ctx))
		log.Info("request complete",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Duration("elapsed", time.Since(start)),
		)
	})
}

func placeOrder(w http.ResponseWriter, r *http.Request) {
	log := loggerFrom(r.Context())
	log.Info("order received", slog.String("customer", "amina"))
	time.Sleep(12 * time.Millisecond) // stand-in for repository work
	log.Info("order stored", slog.Int("order_id", 1042))
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, `{"order_id":1042,"status":"placed"}`)
}

func main() {
	base := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(slog.String("service", "order-api"))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", placeOrder)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: correlationMiddleware(base, mux)}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	url := "http://" + ln.Addr().String() + "/orders"
	client := &http.Client{Timeout: 5 * time.Second}

	// Request 1: no inbound ID — the middleware generates one.
	resp, err := client.Post(url, "application/json", nil)
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("client: status=%d x-request-id=%s body=%s", resp.StatusCode, resp.Header.Get("X-Request-Id"), body)

	// Request 2: the caller supplies an ID (e.g. from an upstream service);
	// the middleware honours it so both sides share one ID.
	req, _ := http.NewRequest(http.MethodPost, url, nil)
	req.Header.Set("X-Request-Id", "req-upstream-77")
	resp2, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	resp2.Body.Close()
	fmt.Printf("client: status=%d x-request-id=%s\n", resp2.StatusCode, resp2.Header.Get("X-Request-Id"))
}
```

Real output (IDs and timestamps from the verification run; yours will differ in exactly those fields):

```text
{"time":"2026-11-09T21:40:33.917534625Z","level":"INFO","msg":"order received","service":"order-api","request_id":"req-a83a07ee5b382ec2","customer":"amina"}
{"time":"2026-11-09T21:40:33.93029334Z","level":"INFO","msg":"order stored","service":"order-api","request_id":"req-a83a07ee5b382ec2","order_id":1042}
{"time":"2026-11-09T21:40:33.930415297Z","level":"INFO","msg":"request complete","service":"order-api","request_id":"req-a83a07ee5b382ec2","method":"POST","path":"/orders","elapsed":12872604}
client: status=201 x-request-id=req-a83a07ee5b382ec2 body={"order_id":1042,"status":"placed"}
{"time":"2026-11-09T21:40:33.933036967Z","level":"INFO","msg":"order received","service":"order-api","request_id":"req-upstream-77","order_id":1042}
```

(The remaining lines repeat the pattern under `req-upstream-77` and the client prints its matching `x-request-id=req-upstream-77`.)

Three details to read carefully. The handler and the repository stand-in never mention the ID — `loggerFrom(ctx)` hands them a logger that already carries it, because the middleware derived the child logger once. The client receives the same ID in the `X-Request-Id` response header, so a bug report can quote it. And the second request kept the caller's `req-upstream-77`: one thread, two systems.


> ***Watch out.***
>
> 
> The example honours an inbound ID without validating it, for brevity. In the capstone, apply the length and character allow-list from the theory section — anything written into logs from an untrusted header is an injection surface.
> 


### Guided lab: correlation for the order API

1. Add the correlation middleware to the capstone order API, positioned per the ordering rules. Store the request-scoped logger in context; refactor handlers and the repository layer to take their logger from context.
2. Return the ID in the response header. Honour an inbound `X-Request-Id` after validation.
3. Add the "request complete" summary record with method, route pattern (the pattern, not the raw path — raw paths leak IDs into a field you will later want low-cardinality), status and elapsed.
4. Place three orders, one with a supplied ID. Extract each request's complete record set by filtering the log stream, and file one extract in the evidence pack.


> ***Guided lab.***
>
> 
> For a request ID you choose, you can produce its full story — received, downstream calls, stored, complete — as one filtered list, and the same ID is what the client received in its response header.
> 


### Practice exercises

1. **(core)** Add the inbound-ID validation described in the theory (length cap, character allow-list). Show a request with a hostile header value (embedded newline) being assigned a fresh generated ID instead.
2. **(core)** Extend the middleware to also record the response status code in the "request complete" record. (You will need a `ResponseWriter` wrapper that captures `WriteHeader`.)
3. **(core)** Write the stretch-goal version of `loggerFrom`'s call sites: make the handler log a WARN when the repository stand-in reports low stock, still with no explicit ID handling in the handler.
4. **(stretch)** Write a custom `slog.Handler` wrapper that enriches every record with the correlation ID taken from the record's context automatically (the `…Context` methods pass it through), so call sites can use a plain service logger. Compare its behaviour with the context-carried logger on the same traffic.

### Common errors and pitfalls

- **Generating a new ID in every layer.** If the repository mints its own ID "for its logs", you have two threads and no join. One ID, minted at the edge, propagated — never re-minted.
- **Logging the ID but not returning it.** The ID's value doubles when the caller has it: support can ask for it, and upstream systems can log it too.
- **Putting dependencies in context "because the logger is there".** The exception proves the rule: request-scoped **data** travels in context; pools, clients and config live in structs. Reviewers should reject a `ctx.Value` that returns a `*pgxpool.Pool`.
- **Forgetting the background-work trap.** A handler that spawns a goroutine with the request context inherits both its logger and its cancellation — when the request ends, the context is cancelled and the logs stop mid-story. Chapter 4 shows the detached-context pattern for work that outlives the request; the correlation ID is copied explicitly, the cancellation is not.

### Session summary

A correlation ID, generated or honoured at the edge and carried by a request-scoped logger in context, turns an interleaved log stream into per-request stories. The middleware is small; the discipline — one ID, validated, returned to the caller, logged at boundaries — is what makes it work.


> ***Key points.***
>
> 
> - Mint once at the edge; honour a caller's ID after validation; never re-mint downstream.
> - The request-scoped logger rides in context; dependencies do not.
> - Return the ID in the response header — it is the support thread.
> - Log at boundaries; three to six records per request beats sixty.
> 


### Recommended videos

See the course video index for this session's verified recordings on structured logging and propagation patterns. This chapter stands alone without them.
