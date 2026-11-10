## Chapter 4 — Correlation Across Service Boundaries

### Objectives and time budget

By the end of this session you can:

- Propagate a correlation ID across a synchronous gRPC call (metadata) and an asynchronous NATS message (headers).
- State propagation as a contract between services, and name the places it silently breaks.
- Explain the relationship between the correlation ID and the idempotency key from GO204.
- Reconstruct one order's complete journey from the logs of three components, using one filter.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### Propagation is a contract

Chapter 3 made one service coherent. A real order, though, crosses the API, the inventory service and the pipeline worker — three processes, three log streams, owned (in a team) by three groups. Correlation survives only if every hop agrees on three things: the header/metadata name, the behaviour on receipt (use it, never re-mint), and the behaviour on sending (always attach it). That agreement is a **contract**, and like the API contracts of GO202 it should be written down, versioned with the services, and tested. A service that accepts the ID but forgets to forward it breaks the thread exactly where the investigation will need it most.

Each transport has its own carrier:

- **HTTP:** a header — `X-Request-Id` in this programme (Chapter 3).
- **gRPC:** metadata — the out-of-band key–value channel that accompanies every call, designed for exactly this. Client and server **interceptors** (GO204) attach and extract it so business code never touches it.
- **Message queues:** message headers. NATS messages carry a header map; the publisher writes the ID, the consumer reads it and adopts it as its correlation ID for everything the job causes.

#### The asynchronous twist

A queue breaks the request/response shape: the work happens later, in a different process, possibly after a retry. Two consequences. First, the consumer must build a **fresh** context from the message — the publisher's context is long gone — seeded with the ID from the header: a detached context, deliberately not carrying the publisher's cancellation or deadline. Second, the ID now names a **job lineage**, not a request: if the job is redelivered, the same ID appearing again is correct and useful (it is the same logical work), which is why the idempotency key from GO204 and the correlation ID are close relatives — often the same value can serve both, and your design should say explicitly whether yours does.

#### Where propagation silently breaks

The failures are never loud; the ID simply stops appearing, and the investigation hits a wall mid-journey. The usual break points:

- **New contexts.** Code that calls `context.Background()` mid-request (a fire-and-forget goroutine, a cache refresh) drops every value, including the ID. Sometimes detachment is right (below) — but the ID must be copied explicitly.
- **Detached background work.** Work that legitimately outlives the request — the worker's job, a deferred notification — needs a detached context carrying the ID but not the deadline. `context.WithoutCancel` (Go 1.21+) is the precise tool: it keeps values, drops cancellation.
- **Third-party clients.** An HTTP or gRPC client constructed without your interceptor/round-tripper forwards nothing.
- **The retry that starts over.** A consumer that fails a job and republishes it as a "new" message without copying headers severs the lineage and defeats duplicate detection.

Detection is cheap: the Chapter 3 habit of filing one complete journey transcript per milestone (and Chapter 9's seeded faults) exists precisely to catch a broken hop the week it is introduced, not during an incident.

### Worked example: one order, three components, one ID

This module wires the capstone's three components in one process, over real transports: the inventory check is a genuine gRPC call (client and server interceptors move the ID in metadata), and fulfilment is a genuine NATS publish/consume (the ID rides in the message header). The gRPC service uses a hand-written service definition with a JSON codec in place of generated protobuf code, so the module stays self-contained; interceptors, metadata and the HTTP/2 wire behaviour are the real thing. In the capstone these are separate processes and the propagation code is byte-for-byte the code below.

The shared machinery lives in an `observability` package: context storage plus one inject/extract pair per transport. The gRPC pair:

```go
// InjectGRPC writes the correlation ID into outgoing gRPC metadata.
func InjectGRPC(ctx context.Context) context.Context {
	if id := ID(ctx); id != "" {
		return metadata.AppendToOutgoingContext(ctx, "x-request-id", id)
	}
	return ctx
}

// ExtractGRPC reads the correlation ID from incoming gRPC metadata.
func ExtractGRPC(ctx context.Context) context.Context {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("x-request-id"); len(vals) > 0 {
			return WithID(ctx, vals[0])
		}
	}
	return ctx
}
```

The queue pair:

```go
// PublishWithID publishes a NATS message carrying the correlation ID in a
// header, so asynchronous work continues the same story.
func PublishWithID(ctx context.Context, nc *nats.Conn, subject string, data []byte) error {
	msg := &nats.Msg{Subject: subject, Data: data, Header: nats.Header{}}
	if id := ID(ctx); id != "" {
		msg.Header.Set("X-Request-Id", id)
	}
	return nc.PublishMsg(msg)
}

// IDFromMsg reads the correlation ID from a received NATS message.
func IDFromMsg(m *nats.Msg) string { return m.Header.Get("X-Request-Id") }
```

And the journey itself — API handler calling inventory, then publishing; the worker adopting the ID from the header:

```go
	resp, err := inv.Check(obs.InjectGRPC(ctx), &inventorypb.CheckRequest{SKU: "SKU-7", Qty: 2})
	// ... availability check ...
	if err := obs.PublishWithID(ctx, nc, "orders.placed", []byte("order-1042")); err != nil {
		// ... error handling ...
	}
```

```go
	_, err := nc.Subscribe("orders.placed", func(m *nats.Msg) {
		ctx := obs.WithID(context.Background(), obs.IDFromMsg(m))
		obs.Logger(ctx, base.With(slog.String("service", "order-worker"))).
			Info("fulfilment started", slog.String("order", string(m.Data)))
	})
```

Real output from the verification run — one order, one ID, three services:

```text
{"time":"2026-11-09T21:45:17.079553888Z","level":"INFO","msg":"order received","service":"order-api","request_id":"req-1ad3cd37ac35393e","sku":"SKU-7","qty":2}
{"time":"2026-11-09T21:45:17.09458228Z","level":"INFO","msg":"stock check","service":"inventory","request_id":"req-1ad3cd37ac35393e","sku":"SKU-7","qty":2}
{"time":"2026-11-09T21:45:17.094711594Z","level":"INFO","msg":"inventory confirmed","service":"order-api","request_id":"req-1ad3cd37ac35393e","stock":1000}
{"time":"2026-11-09T21:45:17.094726837Z","level":"INFO","msg":"order published to pipeline","service":"order-api","request_id":"req-1ad3cd37ac35393e"}
client: order placed, status 201 Created
{"time":"2026-11-09T21:45:17.095358715Z","level":"INFO","msg":"fulfilment started","service":"order-worker","request_id":"req-1ad3cd37ac35393e","order":"order-1042"}
```

Filter this stream on `req-1ad3cd37ac35393e` and the journey reads top to bottom: received, checked, confirmed, published, fulfilled. Note especially the worker's line: it was produced by a different component, triggered asynchronously, and it still carries the ID the API generated — because the header carried it over the queue and the consumer adopted it.

### Guided lab: propagate through the real capstone

1. Extract the capstone's propagation into one shared internal package per the example's shape: context storage, one inject/extract pair per transport in use.
2. Add the client interceptor to the API's inventory client and the server interceptor to the inventory service. Verify: one order, both services logging the same ID.
3. Add header propagation to the order pipeline's publisher and consumer. The worker's logger must adopt the message's ID for the whole job, including its repository calls.
4. Run one order end to end and reconstruct the journey from logs alone — no code, no debugger. File the transcript in the evidence pack.
5. Break it deliberately: remove the consumer's adoption step, re-run, and observe the exact shape of the wall an investigator would hit. Restore the step.


> ***Guided lab.***
>
> 
> The evidence pack contains a journey transcript in which every component's records for one order appear under a single ID, produced by filtering logs only.
> 


### Practice exercises

1. **(core)** A job fails and the worker republishes it for a retry. Modify the worker so the retry keeps the original correlation ID and adds an `attempt` attribute. Show two attempts in one filtered transcript.
2. **(core)** Write a test for the gRPC interceptor pair: a call made with an ID in context arrives at the server with the same ID in its context; a call made without one arrives with none (and the server logs without inventing one — state what the server **should** do when no ID arrives, and implement that policy).
3. **(core)** Explain, in a short paragraph each, why the worker must not reuse the publisher's context, and why `context.WithoutCancel` is or is not the right tool on the consumer side of your capstone's queue.
4. **(stretch)** Add a fourth hop: the worker calls the inventory service to reserve stock. Propagate the ID through it and show the full five-line journey.

### Common errors and pitfalls

- **Forwarding on the way in, forgetting on the way out.** The classic half-implementation: the API logs the caller's ID but calls downstream with a bare context. Both interceptors, both directions, every client.
- **Minting at the consumer.** A worker that generates a fresh ID per job makes each job an island. The consumer adopts; only edges mint.
- **Confusing correlation ID with authentication context.** The ID is a diagnostic thread, not a credential: never make authorisation decisions from it, and never let its presence stand in for a user identity in logs.
- **Header name drift.** `X-Request-Id` in one service and `x-correlation-id` in another is a broken contract that compiles fine. One shared package or one documented constant per language in the estate — no per-service improvisation.

### Session summary

Propagation is a contract executed by interceptors and header code at every hop: HTTP headers, gRPC metadata, queue message headers. With it honoured, one ID reconstructs a whole order journey from three log streams. Next week the same ID meets its standardised successor — the trace ID — and metrics arrive to answer the questions logs cannot.


> ***Key points.***
>
> 
> - One ID, minted at the edge, adopted — never re-minted — at every hop.
> - Each transport has a carrier: HTTP header, gRPC metadata, message header.
> - Async consumers build a fresh context seeded from the header: ID yes, publisher's deadline no.
> - Propagation breaks silently; a filed journey transcript per milestone is the detection mechanism.
> 


### Recommended videos

See the course video index for this session's verified recordings on correlation-ID propagation patterns in microservice systems. This chapter stands alone without them.
