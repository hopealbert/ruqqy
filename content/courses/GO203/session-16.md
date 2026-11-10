## Chapter 16 — Logging boundaries

**Objectives.** Decide what each layer logs and — more important — what it must not; thread logging through the layers so each error is logged exactly once; keep the domain silent.

**Time budget.** About 2 hours: 45 minutes theory, 75 minutes hands-on.

### Theory: log at boundaries, log once, keep the core silent

Logging is the error taxonomy's sibling discipline: the same boundaries decide who speaks. The rules are few and strict.

**Domain and application logic return errors and stay silent.** A domain package that logs has acquired a dependency on a logging framework (Chapter 4 stirs) and an opinion about operations it knows nothing about. A use case that logs its failures **and** returns them guarantees double-logging, because the boundary above it must also decide what to do with the error — and "the layer that handles an error logs it, exactly once" is the only rule that scales. The handler of the error is whoever finally classifies it: for a request, the HTTP adapter; for startup, `main`. Everyone else wraps and returns.

**Boundaries log their crossings.** The HTTP adapter logs request in/out (method, path, status) and the failures it classifies as internal — with the full error chain, which is exactly the detail Chapter 15 forbade the client to see. Driven adapters log what operations need (slow queries, connection events) at their own edge. Startup logs the wiring facts: the redacted configuration (Chapter 14), the listen address, readiness. Shutdown logs its own completion. Between boundaries, silence is not missing telemetry — it is what makes the boundary logs readable.

**Levels follow the error families.** Domain rejections (insufficient stock, invalid transition) are **expected outcomes**: at most Info, usually nothing at the Error level — an Error line should mean "an operator may need to act", or operators learn to ignore Error lines, which is how real incidents hide. Infrastructure failures are Error. Transport rejections are the client's business, counted in status codes, not narrated. Chapter 15's `fail` function encodes this: expected outcomes pass a nil error and are not error-logged; the opaque `internal` case passes the real error and is logged once, there.

**The mechanics.** `log/slog` is the structured interface: key-value fields, JSON in production, levels as data. Two threading styles exist — logger as an injected dependency (a field, passed to constructors) and logger carried in `context` — and both are defensible. This course injects: the dependency is visible in signatures (Chapter 11's discipline), request-scoped values that genuinely vary per request (correlation IDs) ride the context, and the two mechanisms are not mixed for the same logger. Correlation IDs themselves belong to the request context from the driving adapter inward; **distributed tracing** — spans crossing processes — is GO206's topic, and this course's boundary is drawn exactly there: structured logs with correlation now, tracing later.

### Worked example: one request, one failure policy, one coherent trail

The boundary logging in the HTTP adapter:

```go
func (s *Server) logRequests() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		s.log.Info("request",
			"method", c.Request.Method, "path", c.Request.URL.Path,
			"status", c.Writer.Status())
	}
}

// fail writes the error envelope. Errors are logged exactly once —
// here, at the boundary that handles them (Chapter 16) — and internal
// detail never reaches the client (Chapter 15).
func (s *Server) fail(c *gin.Context, status int, code, message string, err error) {
	if err != nil {
		s.log.Error("request failed",
			"code", code, "path", c.Request.URL.Path, "error", err)
	}
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}
```

And the real trail from booting the service, placing the Chapter 10 order, listing orders, and shutting it down (timestamps trimmed in the first two lines only):

```text
{"time":"2026-11-09T21:57:59.2951706Z","level":"INFO","msg":"starting orders service","config":"server.port=18098 db.url=postgres://postgres:curriculum@localhost:5432/curriculum db.max_conns=10 cache.addr=localhost:6379 cache.ttl=5m0s auth.token_secret=<redacted>"}
{"time":"2026-11-09T21:57:59.373617049Z","level":"INFO","msg":"listening","addr":":18098"}
{"time":"...","level":"INFO","msg":"request","method":"GET","path":"/healthz","status":200}
{"time":"...","level":"INFO","msg":"request","method":"POST","path":"/orders","status":201}
{"time":"...","level":"INFO","msg":"request","method":"GET","path":"/orders","status":200}
{"time":"...","level":"INFO","msg":"shutting down"}
```

(Field values in the startup line are the verification environment's; the redaction of the token secret is performed by `Config.Redacted` and is structural, as Chapter 14 established.) Read the trail as an operator: startup facts with the winning configuration, one line per request with its outcome, a clean shutdown. No line originates inside a use case; no rule narrates itself; a failure would add exactly one Error line at its boundary with the wrapped chain attached. The field glossary the lab asks you to write:


| **Field / message** | **Meaning and owner** |
| --- | --- |
| `starting orders service` + `config` | Startup, composition root: the redacted winning configuration (Chapter 14). |
| `listening` + `addr` | Startup: the bound address, logged only after a successful listen setup. |
| `request` + `method`/`path`/`status` | HTTP adapter, one per request: the boundary's account of the crossing. |
| `request failed` + `code`/`error` | HTTP adapter, Error level, only for the opaque internal case: full chain, once. |
| `shutting down` | Composition root: signal received, graceful drain begun. |


#### The other half of the log: framework noise

The trail above is the service's own voice. The real boot log contains a second voice — the framework's — and the boundary discipline applies to it too:

```text
[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
 - using env:	export GIN_MODE=release
 - using code:	gin.SetMode(gin.ReleaseMode)

[GIN-debug] GET    /healthz                  --> orders/internal/adapters/httpapi.(*Server).Handler.func1 (3 handlers)
[GIN-debug] POST   /orders                   --> orders/internal/adapters/httpapi.(*Server).placeOrder-fm (4 handlers)
[GIN-debug] GET    /orders/:id               --> orders/internal/adapters/httpapi.(*Server).getOrder-fm (4 handlers)
[GIN-debug] GET    /orders                   --> orders/internal/adapters/httpapi.(*Server).listOrders-fm (4 handlers)
[GIN-debug] POST   /orders/:id/cancel        --> orders/internal/adapters/httpapi.(*Server).cancelOrder-fm (4 handlers)
[GIN-debug] GET    /products/:sku            --> orders/internal/adapters/httpapi.(*Server).getProduct-fm (4 handlers)
```

Two lessons. First, the route table is genuinely useful **once** — it is the adapter's surface, printed by the framework at boot, and checking it against the API contract is a legitimate smoke test. Second, it is not boundary logging: it is unstructured, it is in the framework's format rather than the service's, and the debug-mode warning is the framework telling you this voice is a development convenience. Production runs set release mode (the warning itself documents both routes), after which the boot log is exactly the service's own trail and nothing else. The rule generalises: **a library's chatter is not your observability** — if a line matters operationally, your code emits it, in your format, at your boundary.

### Guided lab: the logging pass

+ Remove stray output from your capstone's domain and application code: `grep -rn "fmt.Print\|log\." --include="*.go" internal/domain internal/app` should return nothing but (in `app`) nothing at all — the target is an empty result, not a small one.
+ Add boundary logging: request in/out at the HTTP adapter; the once-only Error at the classification point; startup facts (redacted config, listen address) and shutdown in the composition root; driven-adapter logging only where an operator would act on it.
+ Drive one successful request and one failure of each family through the service; capture the trails and verify: exactly one coherent trail per request, exactly one Error line for the infrastructure failure, none for the domain rejection.
+ Commit a sample of the JSON output to the docs with a field glossary in the style above.


> ***Guided lab.***
>
> 
> The domain/application grep is empty, each driven request produced one trail, the domain rejection produced no Error line, and the infrastructure failure produced exactly one — with the full wrapped chain and none of it in the client response.
> 


### Practice exercises

+ **(core)** A teammate proposes logging every use-case entry and exit "for debugging". Cost it honestly: lines per request, signal-to-noise at 200 requests/second, and the debugging scenario it actually serves. Propose the boundary-only alternative for the same scenario.
+ **(core)** Decide for your capstone: injected logger or context-carried logger — one paragraph, naming which request-scoped data (correlation ID, customer) rides where, and how the choice is recorded (Chapter 22 is coming).
+ **(stretch)** Add a correlation ID: generated or propagated at the HTTP adapter, carried in `context`, present in every boundary log line for the request. Note precisely where you stopped — and why GO206 owns the rest.

### Common errors and pitfalls

- **Log-and-return.** The double-log special: a layer logs the error, returns it, and the boundary logs it again. Every duplicate trains operators to divide by two; some day they divide wrong.
- **Domain packages importing a logger.** Beyond the coupling, it makes the domain's tests noisy and its reuse (in a CLI, a batch job) drag an operational opinion along.
- **Errors at the wrong level.** A stock rejection at Error level is a false alarm with a stack trace. Levels are an operational contract: Error means "a human may need to act".
- **Unstructured nostalgia.** `log.Printf("order %d placed for %s")` (the before-service's style) cannot be filtered, counted or alerted on. Structured fields or silence.

### Session summary


> ***Key points.***
>
> 
> - Log at boundaries; the layer that handles an error logs it — once. Domain and application code return errors and stay silent.
> - Levels follow the error families: domain rejections are not Error lines; infrastructure failures are.
> - `log/slog` structured fields, logger injected as a dependency; correlation IDs ride the request context; distributed tracing is GO206's, and stops at this boundary.
> - The startup trail proves the wiring: redacted configuration, listen address, one line per request, clean shutdown.
> 


### Recommended videos

- **27. The Twelve-Factor App** — channel not named on the video page, ≈1 h 35 min. [youtube.com/watch?v=2_fcv3-XfN4](https://www.youtube.com/watch?v=2_fcv3-XfN4) — Watch 1:24:04, factor XI (Logs): treat logs as event streams the environment routes — the doctrine behind boundary-owned, structured, stdout-bound logging.
