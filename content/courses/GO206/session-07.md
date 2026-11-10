## Chapter 7 — Distributed Tracing with OpenTelemetry

### Objectives and time budget

By the end of this session you can:

- Explain traces, spans, parents and W3C Trace Context propagation, and why logs and metrics cannot reconstruct one request's path.
- Initialise the OpenTelemetry SDK in a Go service and separate API, SDK and exporter concerns.
- Instrument an HTTP service and add a manual span where auto-instrumentation cannot see.
- Make a deliberate sampling decision and state its trade-off.

Time budget: about 2 hours — 45 minutes theory, 75 minutes hands-on.

### Theory

#### The question only tracing answers

Chapter 5's metrics can say POST /orders p99 rose at 14:03. Chapter 3's logs can tell one order's story **inside one service**. Neither can answer: **this** slow order spent 1.4 of its 1.5 seconds somewhere — in which process, in which call? A **trace** is the record of one request's journey as a tree of **spans**: each span is one unit of work (an HTTP request handled, a gRPC call made, a query run) with a start, a duration, a name, attributes, and a parent. The **trace ID** identifies the whole journey; each span has its own **span ID** and names its parent. Rendered as a waterfall, the trace makes the slow hop visible at a glance — Chapter 9's hunt depends on it.

#### Propagation: the traceparent header

For a span in service B to join a trace begun in service A, the trace context must travel with the call — exactly the correlation problem of Chapter 4, now standardised. The W3C Trace Context standard defines the `traceparent` header (version, trace ID, span ID, flags) carried over HTTP and gRPC metadata. OpenTelemetry's propagator injects and extracts it, and the instrumentation libraries for HTTP and gRPC do so automatically. Your correlation ID from Chapters 3–4 and the trace ID now coexist: the convention this course adopts is that the trace ID **is** the correlation ID for new work — one thread, standard format — and Chapter 9 injects it into log records so the pillars join up.

#### API, SDK, exporter — three separate decisions

OpenTelemetry is deliberately split. The **API** is what your code and the instrumentation libraries call (`Start` spans, get a tracer); it is a stable interface with no behaviour of its own. The **SDK** is the implementation you configure: which sampler, which exporter, what resource attributes (service name above all). An **exporter** sends finished spans somewhere: OTLP to a Collector or straight to Jaeger in this course's Compose stack; the standard-output exporter in the example below, which is how you debug instrumentation itself. Keeping the split means swapping Jaeger for another backend next year is a `main`-function change, not a refactor.

#### Sampling: tracing is not free

Every span costs CPU to create, memory to hold, bandwidth to export and storage to keep. At capstone scale you can sample everything; at a million requests a day you cannot, and should not: most requests are boring. **Head-based sampling** decides at the trace's start (sample 10% of traces, decided by the root span's sampler, propagated in the flags so the whole trace is kept or dropped coherently). Its trade-off is structural: a fixed-rate sampler keeps a fair cross-section and reliably **misses the specific** rare, slow, failing request you wanted — mitigations (always sample errors and slow requests at the backend) belong to tail-based sampling in a Collector, noted here and costed in the stretch exercise; for this course, `AlwaysSample` in development and a ratio sampler with the trade-off stated is the honest configuration.

### Worked example: one service, one trace

The example wires the SDK with the stdout exporter, wraps the handler in `otelhttp`, adds one manual span for the repository step, and stamps the trace ID into the `slog` records. Key parts:

```go
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),       // carries service.name = "order-api"
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	otel.SetTracerProvider(tp)
```

```go
	// Manual span for the repository step otelhttp cannot see.
	tracer := otel.Tracer("order-api")
	_, span := tracer.Start(ctx, "store order in database")
	time.Sleep(15 * time.Millisecond) // stand-in for the INSERT
	span.End()
```

Real output from the verification run — the two log records and (abridged) the child span. Note the single value that appears in all three:

```text
{"time":"2026-11-09T21:51:26.389324183Z","level":"INFO","msg":"order received","service":"order-api","trace_id":"f93ad496a6795027bd9ce076075a016d","customer":"amina"}
{"time":"2026-11-09T21:51:26.456490802Z","level":"INFO","msg":"order stored","service":"order-api","trace_id":"f93ad496a6795027bd9ce076075a016d"}
client: status 201 Created
{
	"Name": "store order in database",
	"SpanContext": {
		"TraceID": "f93ad496a6795027bd9ce076075a016d",
		"SpanID": "2ec59514c3cbb8ea",
	},
	"Parent": {
		"TraceID": "f93ad496a6795027bd9ce076075a016d",
		"SpanID": "5071ffd02fd86097",
	},
	"SpanKind": 1,
	"StartTime": "2026-11-09T21:51:26.391146806Z",
	"EndTime": "2026-11-09T21:51:26.456440586Z",
	...
}
```

The parent span (`POST /orders`, SpanID `5071ffd02fd86097`, SpanKind 2 = server) is exported alongside. In Jaeger this pair renders as a two-bar waterfall. The mechanism to internalise: the child found its parent through the **context** — `otelhttp` placed the server span there, the handler passed `ctx` on, and `Start` parented automatically. Spans are context all the way down; a span started from `context.Background()` is an orphan that starts a new trace, which is the tracing form of Chapter 4's silent break.

### Guided lab: Jaeger and the first end-to-end trace

1. Add Jaeger (all-in-one image) to the Compose stack. Configure the order API's SDK with the OTLP exporter pointed at it (`OTEL_EXPORTER_OTLP_ENDPOINT`), service name set in the resource.
2. Instrument the API with `otelhttp` (or `otelgin` where the capstone uses Gin — the concepts are identical) and add a manual span around order placement's database work.
3. Place an order; in Jaeger's UI, find the trace by service and operation. Screenshot or export it into the evidence pack.
4. Unify IDs: make the API's log records carry `trace_id` from the span context (as the example does), and confirm a log filter and a Jaeger search agree on the ID for the same request.


> ***Guided lab.***
>
> 
> Jaeger shows the order's trace as a waterfall with the database span nested inside the request span, and the same trace ID selects the request's records in the log stream.
> 


### Practice exercises

1. **(core)** Start a span from `context.Background()` inside a handler and inspect the result in Jaeger (or stdout export). Explain the orphan in terms of context propagation, and fix it.
2. **(core)** Switch the sampler to `TraceIDRatioBased(0.25)`, place 40 orders, and count exported traces. Explain the variance in your count and what a 25% sample does to your chance of catching a one-in-a-thousand slow request.
3. **(core)** Add span attributes to the database span: `db.system`, the statement name (never the SQL text with parameter values). State why parameter values are forbidden.
4. **(stretch)** Configure a parent-based sampler (`ParentBased(TraceIDRatioBased(0.1))`) and show, with two services, that a trace sampled at the edge stays complete downstream while an unsampled one stays absent.

### Common errors and pitfalls

- *Forgetting `Shutdown`.* The batch exporter flushes on a timer and at shutdown; a service killed without `tp.Shutdown(ctx)` loses its last spans — exactly the spans of the crash you are investigating. Wire shutdown into Chapter 22's graceful-stop sequence.
- **Span per loop iteration.** A span for every row of a 10,000-row result is cardinality abuse in trace form: cost explosion and an unreadable waterfall. Spans mark boundaries (calls, queries, stages), not iterations.
- **Recording secrets as attributes.** Attributes are stored and displayed like logs but reviewed less. Same redaction discipline as Chapter 2, no exceptions for "just this debug attribute".
- **Naming spans with values.** Span names are templates (`SELECT stock FROM go206_products`, `POST /orders`), never instances (`SELECT … WHERE id = 88123`). Trace backends aggregate by name; value-laden names defeat search and grouping.

### Session summary

A trace is one request rendered as a tree of timed spans, joined across services by the W3C `traceparent` context and across pillars by stamping the trace ID into logs. The SDK is configured once — sampler, exporter, resource — and instrumentation then flows through context. Next chapter extends the waterfall across every hop of the order journey, including the asynchronous one.


> ***Key points.***
>
> 
> - Spans parent through context; a span from `Background()` is a new, orphaned trace.
> - API, SDK and exporter are separate decisions; backends are swappable at `main`.
> - Sampling is a cost decision with a known blind spot: the rare bad request.
> 


### Recommended videos

See the course video index for this session's verified recordings on OpenTelemetry concepts and Go instrumentation. This chapter stands alone without them.
