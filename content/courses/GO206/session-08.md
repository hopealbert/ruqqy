## Chapter 8 — Tracing the Whole Path: gRPC, Database, Queue

### Objectives and time budget

By the end of this session you can:

- Instrument a gRPC call on both sides with OpenTelemetry stats handlers.
- Add manual spans around database work that record the statement's identity, never its data.
- Trace asynchronous work honestly: producer and consumer spans joined by a span link, not a pretend parent.
- Read a complete order-journey trace and name its slowest span with evidence.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### Every hop, the same pattern

Chapter 7 traced one service. The order journey crosses four boundaries, and each is instrumented the same way: a library handler where one exists, a manual span where it does not.

- **gRPC:** `otelgrpc` provides a client handler and a server handler (stats handlers in current versions). Attach both; the client injects `traceparent` into metadata, the server extracts it, and the two `inventory.Inventory/Check` spans parent correctly across the wire — the direct descendant of Chapter 4's hand-rolled metadata, now standardised.
- **Database:** there is no universal auto-instrumentation for `pgx` that knows your query's meaning, so spans are manual: start one around the operation, name it by the statement's identity (`SELECT stock FROM go206_products`), attach `db.system` and the operation as attributes. Never the full SQL with parameter values: parameters are user data (secrets, personal data) and make span names high-cardinality (Chapter 7's rule).
- **HTTP edges you call:** `otelhttp.NewTransport` wraps a client the same way `NewHandler` wraps a server.

#### The asynchronous hop: links, not parents

The queue breaks parenting. The consumer's work is **caused** by the producer's message, but it is not **part of** the producer's span: it starts later, may be retried, may be one of a thousand messages a batch publish caused. OpenTelemetry models this with a **span link**: the consumer span records the producer's span context as a link — a stated relationship without a tree claim — and typically starts from the extracted remote context. In Jaeger the link renders as a reference you can follow from the job back to the request that caused it. Pretending instead — forcing the consumer span to be a child — produces waterfalls that lie about time (a "child" that begins after its parent ended, lasting longer than the whole trace), and breaks under redelivery, where one message would need two parents.

The consumer also keeps Chapter 4's discipline: build the working context from the message headers (trace context **and** correlation ID travel together), detached from any publisher deadline.

#### Naming and attribute discipline, once more

Across services, names are a shared schema just like log attributes (Chapter 2): operation names as templates, attributes from the semantic conventions where they exist (`db.system`, `messaging.system`, `rpc.method`). An estate where one team names a span `Check` and another `inventory.Inventory/Check` has two half-traces. The capstone's convention is the instrumentation libraries' own names, plus statement-name spans for database work.

### Worked example: one trace, four hops

The example (full code in `ch08-ex1`) runs the whole journey in one process over real transports: an `otelhttp` API calling the inventory service through an `otelgrpc`-instrumented client; the inventory handler running a manual span around a real PostgreSQL query (`SELECT stock FROM go206_products WHERE id = $1`); the API then publishing to NATS inside a producer span with the trace context injected into the message headers; the worker consuming with a linked consumer span.

The span inventory of one order, extracted from the verified run (all sharing TraceID `db03072e5eb84ac896444b77eabac1da`):

```text
POST /orders                                  (server, root)
inventory.Inventory/Check                     (client)
inventory.Inventory/Check                     (server)
SELECT stock FROM go206_products              (manual, inside the server span)
publish orders.placed                         (producer)
process orders.placed                         (consumer, LINK -> publish span)
```

And the evidence that the async hop is a link, from the consumer span's export — its `Links` names the producer span's context, flagged remote:

```text
"Links": [{"SpanContext": {"TraceID": "db03072e5eb84ac896444b77eabac1da",
  "SpanID": "d977d1ea053b164b", "TraceFlags": "01", "Remote": true}, ...}]
```

(`d977d1ea053b164b` is the `publish orders.placed` span's ID in that run.) The worker's log line carries the same trace ID, closing the loop with Chapter 7's convention: from any one artifact — a log line, a span, a dashboard anomaly — the whole journey is one lookup away.

### Guided lab: the complete order-journey trace

1. Instrument the capstone's inventory client and server with `otelgrpc` handlers; verify the paired `Check` spans parent correctly in Jaeger.
2. Add manual spans around the order placement's key `pgx` operations (insert order, insert items, update stock), named by statement, with `db.system=postgresql` and no parameter values.
3. Add the producer span to the pipeline publisher (context into NATS headers) and the linked consumer span to the worker.
4. Place one order and capture the complete journey trace in Jaeger. Annotate the export in the evidence pack: identify the slowest span and state its share of the total duration.


> ***Guided lab.***
>
> 
> The evidence pack contains the complete journey — API, inventory, database, queue, worker — as one trace, with the slowest span identified and its duration share computed.
> 


### Practice exercises

1. **(core)** Deliberately remove the consumer's link (leave the rest working). Describe precisely what an investigator loses, in terms of a question they can no longer answer.
2. **(core)** The database span currently wraps one query. The placement flow runs three statements in a transaction: argue for one span per statement versus one span for the transaction, and implement your verdict.
3. **(core)** Find a span in your capstone whose name contains a value (an ID, a number). Rename it to its template form and note what aggregation in Jaeger improves.
4. **(stretch)** Add trace context propagation to a Redis cache call path (manual span, `db.system=redis`) and show a cache hit and a cache miss as differently-attributed spans in one trace.

### Common errors and pitfalls

- **Client instrumented, server not (or the reverse).** One-sided `otelgrpc` yields traces that start or end mid-air. The handlers ship in pairs; so does the work.
- **Full SQL as span name or attribute.** Leaks data, explodes cardinality. Statement name and operation only.
- **Consumer as child.** See the theory: the waterfall lies, retries break it. Links are the honest model.
- **Instrumenting the happy path only.** Error paths need spans ended with status `Error` and the exception recorded as a span event — Chapter 9's failing hop is visible precisely because of this.

### Session summary

The whole journey is now one trace: HTTP, gRPC, database and queue spans in a single tree, with the asynchronous hop joined by a link and every artifact cross-referenced by trace ID. You have all three pillars. Next chapter makes you use them, under pressure, on a fault you have not seen.


> ***Key points.***
>
> 
> - Library handlers in pairs (client and server); manual spans for the database, named by statement.
> - Async hops are links, not children — the waterfall must not lie about time.
> - Slowest span plus its share of the total: the sentence every trace reading should end with.
> 


### Recommended videos

See the course video index for this session's verified recordings on OpenTelemetry instrumentation walkthroughs. This chapter stands alone without them.
