## Chapter 6 — Streaming RPCs

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. By the end you can: choose correctly between unary and the three streaming shapes; implement both directions of streaming for the inventory service; and handle stream lifecycle — half-close, flow control and slow consumers — deliberately.

### Theory

#### The four shapes

A unary call is one request, one response. The schema from Session 2 adds the three streaming shapes, and each maps to a distinct need:

- **Server streaming** — one request, a sequence of responses. Use when the answer is naturally a feed: `WatchStock` pushes every change to a product's position. The alternative — clients polling `GetStock` — trades latency for load and still misses changes between polls.
- **Client streaming** — a sequence of requests, one response. Use when the input is naturally a batch produced incrementally: `ImportStock` accepts lines as the importer reads them and returns a single summary (accepted/rejected counts and the reasons) at the end.
- **Bidirectional streaming** — both, interleaved. Powerful and the hardest to reason about (ordering, independent half-close, two directions of failure). Reach for it only when the interaction is genuinely a conversation; the capstone does not need it, and this course implements it in an exercise rather than the project.

The misconception to drop early: streaming is not "unary, but longer". A stream is a **session** with its own lifecycle — it can deliver partial results and then fail, it can be cancelled mid-flow, and both sides must have a policy for what partial delivery means.

#### Lifecycle and flow control

A client stream ends when the client half-closes (`CloseSend`) and reads the single response — `CloseAndRecv` packages that pattern. A server stream ends when the handler returns; returning an error ends it with that error, after any messages already sent stay sent. Receivers loop on `Recv()` until `io.EOF` (clean end) or an error (the stream's final status).

HTTP/2 flow control means a fast producer cannot indefinitely outrun a slow consumer: sends block when the window fills. Blocking is backpressure, not a bug — but it couples the producer's goroutine to the slowest watcher. The inventory service's design (below) therefore never lets a slow watcher block a stock change: watchers get a buffered channel and are **dropped** if they fall behind, with the sequence number letting them detect the gap and resync via `GetStock`. Dropping-with-resync is one legitimate slow-consumer policy; the non-negotiable part is **having** one.

#### Failure semantics of partial results

A `WatchStock` client that received updates 1–5 and then an `Unavailable` holds a **prefix** of the truth. Its policy must be explicit: reconnect and resync from current state (possible here because `GetStock` gives the present and `sequence` orders the updates). Design every stream so a consumer can answer: "what do I hold, what might I have missed, and how do I resync?" If the answer is "replay the whole import", client streaming needs the same idempotency thinking as Session 14 — an import summary that reports per-line rejections makes partial replays safe to reason about.

### Worked example: the two streams

WatchStock — registration in the product's own watcher set, a per-watcher buffered channel, a snapshot first, exit on context end:

```go
func (s *Server) WatchStock(req *pb.WatchStockRequest, stream pb.Inventory_WatchStockServer) error {
	s.mu.Lock()
	p, ok := s.products[req.GetProductId()]
	if !ok {
		s.mu.Unlock()
		return status.Errorf(codes.NotFound, "product %s not found", req.GetProductId())
	}
	ch := make(chan *pb.StockUpdate, 8)
	p.watchers[ch] = struct{}{}
	initial := s.snapshot(p, req.GetProductId())
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(p.watchers, ch)
		s.mu.Unlock()
	}()
	if err := stream.Send(initial); err != nil {
		return err
	}
	for {
		select {
		case u := <-ch:
			if err := stream.Send(u); err != nil {
				return err
			}
		case <-stream.Context().Done():
			return status.FromContextError(stream.Context().Err()).Err()
		}
	}
}
```

Every stock mutation calls `notifyLocked`, which bumps the product's sequence and offers the update to each of its watchers **non-blockingly** — a watcher whose buffer is full is simply skipped for that update (its next update, or a resync via `GetStock`, restores it; the per-product `sequence` is what lets it detect the gap):

```go
func (s *Server) notifyLocked(id string, p *product) {
	p.seq++
	u := s.snapshot(p, id)
	for ch := range p.watchers {
		select {
		case ch <- u:
		default: // slow watcher: drop rather than block the writer
		}
	}
}
```

ImportStock — read until EOF, judge each line independently, then `SendAndClose` the summary:

```go
func (s *Server) ImportStock(stream pb.Inventory_ImportStockServer) error {
	var accepted, rejected int32
	var errs []string
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&pb.ImportStockResponse{
				Accepted: accepted, Rejected: rejected, Errors: errs,
			})
		}
		if err != nil {
			return err
		}
		if req.GetOnHand() < 0 {
			rejected++
			errs = append(errs, fmt.Sprintf("%s: on_hand must not be negative", req.GetProductId()))
			continue
		}
		s.mu.Lock()
		p, ok := s.products[req.GetProductId()]
		if !ok {
			p = &product{watchers: map[chan *pb.StockUpdate]struct{}{}}
			s.products[req.GetProductId()] = p
		}
		p.onHand = req.GetOnHand()
		s.notifyLocked(req.GetProductId(), p)
		s.mu.Unlock()
		accepted++
	}
}
```

**Output** (real run of the scenario client):

```
ImportStock(3 lines): accepted:2 rejected:1 errors:"SKU-4: on_hand must not be negative" [OK]
WatchStock update: product_id:"SKU-1" on_hand:120 sequence:1
WatchStock update: product_id:"SKU-1" on_hand:120 reserved:5 sequence:2
WatchStock stream ended: code=DeadlineExceeded msg="stream terminated by RST_STREAM with error code: CANCEL" -> client action: retryable — but only because the operation is idempotent
```

Trace the sequence numbers: the import raised SKU-1 to 120 (sequence 1); a reservation of 5 followed (sequence 2) — the watcher saw both changes as they happened, in per-product order. The stream then stayed open until the client's own watch budget ended it — the `DeadlineExceeded` ending is the **watcher's** decision to stop watching, not a server failure. That distinction — reading the ending code to know **whose** decision ended the stream — is the lifecycle literacy this session is after.

#### Complete program: the complete inventory service implementation (server/server.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Package server implements the capstone inventory service (Sessions 3-8, 14).
package server

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	pb "codecheck/inventorypb/inventory/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type product struct {
	onHand   int32
	reserved int32
	seq      int64
	watchers map[chan *pb.StockUpdate]struct{}
}

type reservation struct {
	productID string
	quantity  int32
}

// Server is the inventory service. All state is in memory; Sessions 13
// and 17 move the equivalent guarantees into PostgreSQL.
type Server struct {
	pb.UnimplementedInventoryServer
	mu           sync.Mutex
	products     map[string]*product
	reservations map[string]reservation
	// Delay injects artificial latency into ReserveStock (Session 5 lab).
	Delay time.Duration
}

func New() *Server {
	return &Server{
		products: map[string]*product{
			"SKU-1": {onHand: 100, watchers: map[chan *pb.StockUpdate]struct{}{}},
			"SKU-2": {onHand: 5, watchers: map[chan *pb.StockUpdate]struct{}{}},
		},
		reservations: map[string]reservation{},
	}
}

func (s *Server) snapshot(p *product, id string) *pb.StockUpdate {
	return &pb.StockUpdate{ProductId: id, OnHand: p.onHand, Reserved: p.reserved, Sequence: p.seq}
}

func (s *Server) notifyLocked(id string, p *product) {
	p.seq++
	u := s.snapshot(p, id)
	for ch := range p.watchers {
		select {
		case ch <- u:
		default: // slow watcher: drop rather than block the writer
		}
	}
}

func (s *Server) GetStock(_ context.Context, req *pb.GetStockRequest) (*pb.GetStockResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.products[req.GetProductId()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "product %s not found", req.GetProductId())
	}
	return &pb.GetStockResponse{ProductId: req.GetProductId(), OnHand: p.onHand, Reserved: p.reserved}, nil
}

// ReserveStock is idempotent on reservation_id (Session 14): the first
// call applies the effect; identical repeats replay the stored outcome;
// a repeat with different parameters is AlreadyExists.
func (s *Server) ReserveStock(ctx context.Context, req *pb.ReserveStockRequest) (*pb.ReserveStockResponse, error) {
	if s.Delay > 0 {
		select {
		case <-time.After(s.Delay):
		case <-ctx.Done():
			// Session 5: a context-aware handler stops wasting work.
			return nil, status.FromContextError(ctx.Err()).Err()
		}
	}
	if req.GetQuantity() <= 0 || req.GetReservationId() == "" {
		st := status.New(codes.InvalidArgument, "invalid reservation request")
		detailed, err := st.WithDetails(&errdetails.BadRequest{FieldViolations: []*errdetails.BadRequest_FieldViolation{
			{Field: "quantity", Description: "must be greater than zero"},
			{Field: "reservation_id", Description: "must not be empty (idempotency key)"},
		}})
		if err == nil {
			return nil, detailed.Err()
		}
		return nil, st.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if prev, ok := s.reservations[req.GetReservationId()]; ok {
		if prev.productID == req.GetProductId() && prev.quantity == req.GetQuantity() {
			return &pb.ReserveStockResponse{
				ReservationId: req.GetReservationId(), ProductId: prev.productID,
				Quantity: prev.quantity, Replayed: true,
			}, nil
		}
		return nil, status.Errorf(codes.AlreadyExists,
			"reservation %s already exists with different parameters", req.GetReservationId())
	}
	p, ok := s.products[req.GetProductId()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "product %s not found", req.GetProductId())
	}
	if available := p.onHand - p.reserved; available < req.GetQuantity() {
		st := status.New(codes.FailedPrecondition, "insufficient stock")
		detailed, err := st.WithDetails(&errdetails.ErrorInfo{
			Reason: "INSUFFICIENT_STOCK",
			Domain: "inventory",
			Metadata: map[string]string{
				"available": fmt.Sprint(available),
				"requested": fmt.Sprint(req.GetQuantity()),
			},
		})
		if err == nil {
			return nil, detailed.Err()
		}
		return nil, st.Err()
	}
	p.reserved += req.GetQuantity()
	s.reservations[req.GetReservationId()] = reservation{productID: req.GetProductId(), quantity: req.GetQuantity()}
	s.notifyLocked(req.GetProductId(), p)
	return &pb.ReserveStockResponse{
		ReservationId: req.GetReservationId(), ProductId: req.GetProductId(),
		Quantity: req.GetQuantity(), Replayed: false,
	}, nil
}

func (s *Server) WatchStock(req *pb.WatchStockRequest, stream pb.Inventory_WatchStockServer) error {
	s.mu.Lock()
	p, ok := s.products[req.GetProductId()]
	if !ok {
		s.mu.Unlock()
		return status.Errorf(codes.NotFound, "product %s not found", req.GetProductId())
	}
	ch := make(chan *pb.StockUpdate, 8)
	p.watchers[ch] = struct{}{}
	initial := s.snapshot(p, req.GetProductId())
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(p.watchers, ch)
		s.mu.Unlock()
	}()
	if err := stream.Send(initial); err != nil {
		return err
	}
	for {
		select {
		case u := <-ch:
			if err := stream.Send(u); err != nil {
				return err
			}
		case <-stream.Context().Done():
			return status.FromContextError(stream.Context().Err()).Err()
		}
	}
}

func (s *Server) ImportStock(stream pb.Inventory_ImportStockServer) error {
	var accepted, rejected int32
	var errs []string
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&pb.ImportStockResponse{
				Accepted: accepted, Rejected: rejected, Errors: errs,
			})
		}
		if err != nil {
			return err
		}
		if req.GetOnHand() < 0 {
			rejected++
			errs = append(errs, fmt.Sprintf("%s: on_hand must not be negative", req.GetProductId()))
			continue
		}
		s.mu.Lock()
		p, ok := s.products[req.GetProductId()]
		if !ok {
			p = &product{watchers: map[chan *pb.StockUpdate]struct{}{}}
			s.products[req.GetProductId()] = p
		}
		p.onHand = req.GetOnHand()
		s.notifyLocked(req.GetProductId(), p)
		s.mu.Unlock()
		accepted++
	}
}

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

### Guided lab: streams under stress

+ Implement `WatchStock` and `ImportStock` as above; reproduce the scenario output (import three lines including one invalid, watch while reserving).
+ Slow-consumer drill: add a watcher client that reads one update then sleeps 10 seconds, while another client makes 20 stock changes. Observe (from a counter you add or the dropped-watcher path) that the slow watcher is dropped and the mutations never block. State the policy in your error-model document: dropped watchers resync via `GetStock` + sequence.
+ Mid-stream failure drill: kill the server while a watch is open. Record the client's terminal error and implement its resync: reconnect, `GetStock`, compare sequence, resume watching.
+ Import replay drill: send the same 3-line import twice. Record the state after each and write the sentence that makes this safe (or unsafe) in the import's design notes — the absolute-`on_hand` semantics here are naturally repeat-safe; a **delta** import would not be.


> ***Guided lab.***
>
> 
>   Checkpoint: both streams run; the slow watcher is dropped without stalling a mutation; the kill drill's client resyncs to the correct current position; and your notes state the resync rule using sequence numbers.
> 


### Practice exercises

- **Core:** Add a `ListProducts` server-streaming RPC that streams the full catalogue in pages the client requests one stream at a time (client sends page size via request; server streams that page). Justify streaming vs a unary repeated field at 10, 10,000 and 1,000,000 products.
- **Core:** Make `ImportStock` report progress: convert it to bidirectional streaming where the server sends an acknowledgement per 100 lines. State what new lifecycle questions the second direction introduces.
- **Stretch:** Measure `WatchStock` fan-out: 200 watchers, 100 mutations/second for 10 seconds. At what watcher count does the drop policy start triggering with channel buffer 8, and what does that tell you about buffer sizing versus watcher honesty?

### Common errors and pitfalls

- **Sending on a stream after the client has gone.** `Send` returns the error; ignoring it and looping leaks the handler goroutine. Always return on a send error, and select on `ctx.Done()`.
- **An unbounded channel (or buffer) for watchers.** It converts backpressure into memory growth and hides slow consumers until the OOM. Bounded, with a drop policy, is the honest design.
- **Treating a stream error as "nothing was delivered".** Messages already sent stay sent. Consumers need the prefix policy — what they hold and how they resync — designed in advance.
- *Holding the service lock while blocking on `Send`.* One slow watcher then freezes every mutation. Send outside the critical section, or — as here — only ever offer to buffered channels non-blockingly under the lock.

### Session summary

Streaming trades the simplicity of one-in/one-out for feeds, batches and conversations, and charges you lifecycle design in return: half-close, flow control, slow-consumer policy, and a resync rule for partial delivery. The inventory service now exposes both patterns the capstone needs. Week 1 closes with the machinery that makes services operable: interceptors, health and tests.


> ***Key points.***
>
> 
>   - Choose the stream shape by the shape of the data, not by fashion; bidi is a last resort.
>   - A stream delivers a **session**: partial results plus a terminal status. Design the consumer's prefix policy.
>   - Bounded buffers plus a stated drop/resync policy beat unbounded queues that fail as memory.
>   - The ending code says whose decision ended the stream — read it before reacting.
> 


### Recommended videos

- **gRPC Deep Dive | Protobuf, HTTP/2 & Streaming** — thingsDecoded, 10:20 — https://www.youtube.com/watch?v=0BXkPiCxE60 — Section 3 (HTTP/2 multiplexing, the flow-control substrate) and Section 4 (all four communication patterns) as a visual map of this session.
