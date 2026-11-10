## Chapter 7 — Interceptors and Cross-Cutting Concerns

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. By the end you can: implement unary and stream interceptors on both sides; order a chain and defend the order; and place the standard concerns — logging, metrics, tracing context, recovery, auth hooks — in interceptors instead of copy-pasting them into handlers.

### Theory

#### The middleware idea, applied to RPC

Every call to the service passes the same needs: log it, time it, recover from panics in it, check its credentials, attach its trace. Writing those five lines into forty handlers guarantees forty variations, some wrong. An **interceptor** is a function that wraps a handler (server side) or an invoker (client side):

```go
type UnaryServerInterceptor func(
	ctx context.Context,
	req any,
	info *UnaryServerInfo,          // includes the full method name
	handler UnaryHandler,
) (resp any, err error)
```

It may inspect or replace the request's context, call the handler (or not — an auth interceptor that rejects never calls it), inspect or replace the result, and translate the error. `grpc.ChainUnaryInterceptor(a, b, c)` composes them: `a` is outermost — it sees the request first and the response last.

#### Order is semantics

Chains have a correct order, and the order is a design decision, not a taste:

- **Recovery outermost.** A panic in any inner interceptor or the handler must be caught and converted to `Internal`; if logging sits outside recovery, the panic skips the log line and kills the connection handler's goroutine path. Recovery first means everything else runs inside the safety net.
- **Logging/metrics next**, so they observe every call including auth rejections — a rejection is an operability signal, not a non-event.
- **Auth inside logging, outside handlers:** rejected calls never reach business logic, and every rejection is logged with its reason.
- **Validation** (where you add it generically) closest to the handler, after auth: there is no reason to validate a request you are about to refuse.

Client interceptors mirror this: attach request IDs and deadlines, log attempts, and — carefully — retry only where Session 15's rules permit. The course's client today carries logging only; retries arrive with their budgets in Week 3.

#### What does not belong in an interceptor

Business rules. An interceptor sees `any` request and a method string; logic that type-switches on request types to apply domain rules is a handler wearing a trench coat. Interceptors are for concerns that are genuinely uniform across methods: identity, observability, panic safety, coarse rate limits. The moment a rule names a product or an order, it belongs in the service.

#### Metadata: the side channel

Headers and trailers ride in **metadata** — key/value pairs carried outside the protobuf message. Incoming metadata is read with `metadata.FromIncomingContext`; outgoing set with `grpc.SetHeader`/`SetTrailer` or by returning an enriched context client-side. Use it for cross-cutting data: request IDs, auth tokens, trace context. Never use it for business payload — it is untyped, unversioned and invisible in the schema, which recreates every problem Session 2 solved.

### Worked example: logging and recovery

The pair the server has run since Session 3 (wired there as `grpc.ChainUnaryInterceptor(server.RecoveryInterceptor, server.LoggingInterceptor(logger))`, living in the server package beside the implementation):

```go
// LoggingInterceptor logs one structured line per RPC (Session 7).
func LoggingInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		logger.Info("rpc", "method", info.FullMethod, "code", status.Code(err).String(),
			"duration_ms", time.Since(start).Milliseconds())
		return resp, err
	}
}

// RecoveryInterceptor converts a panicking handler into Internal (Session 7).
// It must be the OUTERMOST interceptor so it catches everything inside it.
func RecoveryInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = status.Errorf(codes.Internal, "internal error (panic recovered)")
		}
	}()
	return handler(ctx, req)
}
```

Note the small asymmetry with the generic pattern in the theory section: `LoggingInterceptor` is a **factory** (it takes the logger and returns the interceptor), because the interceptor needs configuration. And the recovery here converts the panic to `Internal` without logging the stack itself — the log line for the panicked call still comes from the logging interceptor inside it; a production version should also log the panic value and stack at the recovery site (the guided lab's panic drill asks you to add exactly that and observe the difference).

**Output** — the server's log across the standard scenario, one line per call, including the failures (an interceptor that only logs successes is a vanity metric):

```
time=2026-11-09T22:46:08.347Z level=INFO msg=rpc method=/inventory.v1.Inventory/GetStock code=OK duration_ms=0
time=2026-11-09T22:46:08.347Z level=INFO msg=rpc method=/inventory.v1.Inventory/GetStock code=NotFound duration_ms=0
time=2026-11-09T22:46:08.348Z level=INFO msg=rpc method=/inventory.v1.Inventory/ReserveStock code=OK duration_ms=0
time=2026-11-09T22:46:08.349Z level=INFO msg=rpc method=/inventory.v1.Inventory/ReserveStock code=FailedPrecondition duration_ms=0
time=2026-11-09T22:46:08.349Z level=INFO msg=rpc method=/inventory.v1.Inventory/ReserveStock code=InvalidArgument duration_ms=0
```

Stream interceptors have the analogous shape (`StreamServerInterceptor` wrapping a `ServerStream`). The course's services use the unary chain for all unary methods; the capstone's stream methods log at the handler level (start/end/duration) rather than per-message — per-message logging on a busy stream is how you turn observability into a denial-of-service on your own log pipeline.

### Guided lab: build the chain

+ Implement `Logging` and `Recovery` as above; wire them into both servers you run (inventory today; every service from now on).
+ Panic drill: add a hidden test-only method (or a flag-guarded branch in `GetStock`) that panics. Call it and verify: the client receives `Internal` with a sanitised message, the server logs the stack, the server **keeps serving** subsequent calls, and there is exactly one `rpc` log line for the panicked call. Note which property fails if you swap the chain order, then swap it and watch.
+ Add an auth-stub interceptor inside logging: it rejects calls whose metadata lacks `x-lab-token: go204` with `Unauthenticated` — except the health service's methods (Session 8), which orchestrators must reach unauthenticated. Verify rejections are logged with code `Unauthenticated` and never reach the handler (add a counter or a log inside the handler to prove it).
+ Client side: add a unary client interceptor that attaches a fresh `x-request-id` (a UUID) to outgoing metadata, and extend server logging to print it when present. Call twice; correlate client and server logs by ID.


> ***Guided lab.***
>
> 
>   Checkpoint: panic drill passes with the correct chain order and fails observably with the wrong one; unauthenticated calls are logged and refused before the handler; request IDs correlate across client and server logs.
> 


### Practice exercises

- **Core:** Add a metrics interceptor beside logging: per-method counters by final code, and a duration histogram (a simple in-memory implementation is fine today; Prometheus wiring is GO203/GO205 territory). Expose the counters on a debug endpoint and produce a one-minute traffic burst to populate them.
- **Core:** Write the stream interceptor for `WatchStock` that logs start, the terminal code, duration, and number of updates sent (counting wrapper around `SendMsg`). Explain why counting **messages** in the interceptor is acceptable while logging each message is not.
- **Stretch:** Implement server-side rate limiting as an interceptor: token bucket per method, refusing excess with `ResourceExhausted` plus `RetryInfo` (Session 4's details). Load-test with your concurrent client from Chapter 3 and tune the bucket so legitimate bursts pass and floods shed.

### Common errors and pitfalls

- **Recovery not outermost.** A panic in an inner interceptor bypasses it. Order: recovery, observability, auth, validation, handler.
- **Business logic in interceptors.** Type-switching on requests inside an interceptor hides rules from the service's tests and code review. Uniform concerns only.
- **Logging the request payload by default.** Payloads contain personal and commercial data; log method, code, duration, sizes — content only under a deliberate, reviewed debug flag.
- **Forgetting stream interceptors differ.** A unary chain does not wrap streaming methods; services that log "everything" via the unary chain have an observability hole exactly on their streams.

### Session summary

Interceptors factor the uniform concerns out of handlers: recovery outermost, observability next, auth inside it, nothing domain-specific anywhere. The inventory service's log — one line per call, failures included, correlatable by request ID — is the baseline every later service inherits. Next, Session 8 makes the service testable and operable: bufconn suites, health, reflection and graceful lifecycle.


> ***Key points.***
>
> 
>   - Chain order is semantics: recovery → logging/metrics → auth → validation → handler.
>   - Interceptors hold uniform concerns only; domain rules live in the service.
>   - Metadata is for cross-cutting data (IDs, tokens, trace) — never business payload.
>   - Unary and stream interceptors are separate chains; cover both or admit the gap.
> 


### Recommended videos

No separate video was verified for this session. The chain you built is small; the chapter's panic drill teaches more than a walkthrough would. Keep Session 6's verified video (**gRPC Deep Dive** — thingsDecoded, 10:20 — https://www.youtube.com/watch?v=0BXkPiCxE60) for its HTTP/2 section if flow control is still fuzzy.
