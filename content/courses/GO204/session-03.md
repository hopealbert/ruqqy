## Chapter 3 — gRPC Unary Services, End to End

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. By the end you can: implement a gRPC server from a generated interface; dial and call it from a client; map Go errors to gRPC status deliberately rather than accidentally; and structure server and client so later sessions (errors, deadlines, streaming, interceptors) slot in without rewrites.

The service built in this session is the capstone's inventory service. It grows across the next five sessions; nothing you write today is thrown away.

### Theory

#### The generated contract

From Session 2's schema, the plugins generated two things you now use. Message types (`GetStockRequest`, `GetStockResponse`, …) with getters that are nil-safe. And the service surface:

- `InventoryServer` — the interface your implementation must satisfy. You embed `UnimplementedInventoryServer` in your struct so that when the schema gains a method later, your code still compiles and calls to the new method return `Unimplemented` instead of breaking the build mid-deploy.
- `NewInventoryClient(conn)` — the client stub. Every method takes a `context.Context` first. That is not decoration: the context carries the deadline (Session 5), cancellation, and metadata.
- `RegisterInventoryServer(s, impl)` — attaches your implementation to a `grpc.Server`.

#### Server anatomy

A gRPC server is: a `net.Listener` (fallacy 5: bind explicitly, log the real address), a `grpc.Server` (options arrive in Sessions 5 and 7), your registered services, and `Serve`. Shutdown deserves the same care as startup: `GracefulStop` lets in-flight RPCs finish; `Stop` is the axe. Your `main` should trap SIGTERM, stop gracefully with a timeout, and only then exit — a deploy that kills in-flight calls manufactures exactly the ambiguous outcomes of Session 1 for your callers.

#### Client anatomy

A client is: a target string, dial options, and `grpc.NewClient` (the modern constructor; connections are lazy and shared). One `ClientConn` is a connection pool to a service, safe for concurrent use, and expensive to create — create one per service and reuse it for the process lifetime, the opposite of the per-request connection habit HTTP beginners bring with them. Errors from a call are status errors: `status.FromError(err)` extracts the code and message. Today the client prints codes; Session 4 gives codes a contract.

#### Where JSON went

Note what the wire carried: binary protobuf over HTTP/2, fields by number, no JSON anywhere. Debugging therefore needs tooling (`grpcurl`, Session 8) instead of eyeballs. Keep that cost in mind when choosing gRPC at a boundary: it is the right tool between your own services and a poor one at a public or browser-facing edge.

### Worked example: the inventory service, unary core

The server implementation (the full service also carries ReserveStock and the streaming methods; this session's core is the store and the unary pair — the remaining methods arrive in Sessions 4, 6 and 14 and are shown there):

```go
// Package server implements the capstone inventory service (Sessions 3-8, 14).
package server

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

func (s *Server) GetStock(_ context.Context, req *pb.GetStockRequest) (*pb.GetStockResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.products[req.GetProductId()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "product %s not found", req.GetProductId())
	}
	return &pb.GetStockResponse{ProductId: req.GetProductId(), OnHand: p.onHand, Reserved: p.reserved}, nil
}
```

(The `product` struct carries a per-product watcher set and sequence number — Session 6 uses them; `Delay` is Session 5's test hook. This session's subject is the shape: generated interface embedded, one mutex over the store, and every failure leaving as a deliberate status.)

The server entry point — note health and reflection registered from the start (Session 8 explains them; they cost two lines now and save a debugging session later):

```go
// Inventory service binary (Sessions 3-8). Listens on :50051.
func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	gs := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			server.RecoveryInterceptor, // outermost first
			server.LoggingInterceptor(logger),
		),
	)
	pb.RegisterInventoryServer(gs, server.New())
	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	hs.SetServingStatus("inventory.v1.Inventory", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(gs, hs)
	reflection.Register(gs) // development aid; see Session 8 on production use
	logger.Info("inventory service listening", "addr", ":50051")
	if err := gs.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
```

And a client that dials and calls (the complete scenario client is listed at the end of this chapter's worked example; the excerpt below is its shape):

```go
conn, err := grpc.NewClient("127.0.0.1:50051",
	grpc.WithTransportCredentials(insecure.NewCredentials()))
if err != nil {
	log.Fatalf("dial: %v", err)
}
defer func() { _ = conn.Close() }()
client := pb.NewInventoryClient(conn)

ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()
resp, err := client.GetStock(ctx, &pb.GetStockRequest{ProductId: "SKU-1"})
```

**Output** (real run of the full scenario client against the live server; this session's lines are the first four — the rest is the week's story arriving early):

```
GetStock(SKU-1): product_id:"SKU-1" on_hand:100 [OK]
GetStock(NOPE): code=NotFound msg="product NOPE not found" -> client action: do NOT retry (caller/data problem)
ReserveStock(res-1, SKU-2 x3): reservation_id:"res-1" product_id:"SKU-2" quantity:3 [OK]
ReserveStock(res-1 again, identical): reservation_id:"res-1" product_id:"SKU-2" quantity:3 replayed:true [OK]
```

The server's own log (structured, one line per RPC — the interceptors arrive properly in Session 7):

```
time=2026-11-09T22:46:08.347Z level=INFO msg=rpc method=/inventory.v1.Inventory/GetStock code=OK duration_ms=0
time=2026-11-09T22:46:08.347Z level=INFO msg=rpc method=/inventory.v1.Inventory/GetStock code=NotFound duration_ms=0
```

#### Complete program: the complete scenario client (cmd/client/main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Scripted client: exercises every RPC and every documented error case,
// reacting per status code (Sessions 3-6). Run against cmd/server.
package main

import (
	"context"
	"fmt"
	"io"
	"time"

	pb "codecheck/inventorypb/inventory/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func react(err error) string {
	if err == nil {
		return "OK"
	}
	st, _ := status.FromError(err)
	s := fmt.Sprintf("code=%s msg=%q", st.Code(), st.Message())
	for _, d := range st.Details() {
		switch v := d.(type) {
		case *errdetails.ErrorInfo:
			s += fmt.Sprintf(" details=ErrorInfo{reason:%s metadata:%v}", v.Reason, v.Metadata)
		case *errdetails.BadRequest:
			for _, fv := range v.FieldViolations {
				s += fmt.Sprintf(" details=BadRequest{%s: %s}", fv.Field, fv.Description)
			}
		}
	}
	switch st.Code() {
	case codes.NotFound, codes.InvalidArgument, codes.FailedPrecondition:
		s += " -> client action: do NOT retry (caller/data problem)"
	case codes.Unavailable, codes.DeadlineExceeded:
		s += " -> client action: retryable — but only because the operation is idempotent"
	}
	return s
}

func main() {
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer func() { _ = conn.Close() }()
	c := pb.NewInventoryClient(conn)
	ctx := context.Background()

	st, err := c.GetStock(ctx, &pb.GetStockRequest{ProductId: "SKU-1"})
	fmt.Printf("GetStock(SKU-1): %+v [%s]\n", st, react(err))

	_, err = c.GetStock(ctx, &pb.GetStockRequest{ProductId: "NOPE"})
	fmt.Printf("GetStock(NOPE): %s\n", react(err))

	r1, err := c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "res-1", ProductId: "SKU-2", Quantity: 3})
	fmt.Printf("ReserveStock(res-1, SKU-2 x3): %+v [%s]\n", r1, react(err))

	r2, err := c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "res-1", ProductId: "SKU-2", Quantity: 3})
	fmt.Printf("ReserveStock(res-1 again, identical): %+v [%s]\n", r2, react(err))

	_, err = c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "res-1", ProductId: "SKU-2", Quantity: 1})
	fmt.Printf("ReserveStock(res-1, different qty): %s\n", react(err))

	_, err = c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "res-2", ProductId: "SKU-2", Quantity: 99})
	fmt.Printf("ReserveStock(res-2, SKU-2 x99): %s\n", react(err))

	_, err = c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "res-3", ProductId: "SKU-1", Quantity: 0})
	fmt.Printf("ReserveStock(res-3, qty 0): %s\n", react(err))

	// Streaming: import 3 lines (one invalid), watch fires on each change.
	imp, err := c.ImportStock(ctx)
	if err != nil {
		panic(err)
	}
	for _, line := range []*pb.ImportStockRequest{
		{ProductId: "SKU-3", OnHand: 50},
		{ProductId: "SKU-4", OnHand: -1},
		{ProductId: "SKU-1", OnHand: 120},
	} {
		if err := imp.Send(line); err != nil {
			panic(err)
		}
	}
	summary, err := imp.CloseAndRecv()
	fmt.Printf("ImportStock(3 lines): %+v [%s]\n", summary, react(err))

	wctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	watch, err := c.WatchStock(wctx, &pb.WatchStockRequest{ProductId: "SKU-1"})
	if err != nil {
		panic(err)
	}
	// Trigger one change while watching.
	go func() {
		time.Sleep(200 * time.Millisecond)
		_, _ = c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "res-9", ProductId: "SKU-1", Quantity: 5})
	}()
	for {
		u, err := watch.Recv()
		if err == io.EOF || status.Code(err) == codes.DeadlineExceeded || status.Code(err) == codes.Canceled {
			fmt.Printf("WatchStock stream ended: %s\n", react(err))
			break
		}
		if err != nil {
			fmt.Printf("WatchStock error: %s\n", react(err))
			break
		}
		fmt.Printf("WatchStock update: %+v\n", u)
	}
}
```

### Guided lab: first build of the milestone service

+ Create the module layout: `proto` (or the combined module from your Session 2 lab), `server`, `cmd/server`, `cmd/client`. Wire the code generation from Session 2 so a single command regenerates after schema changes.
+ Implement the store and `GetStock` exactly as in the worked example. Seed SKU-1 = 100, SKU-2 = 5.
+ Write the client to call `GetStock` for SKU-1, SKU-2, and a nonexistent SKU, printing the status code and the client decision for each — today the decision table is just "NotFound: do not retry".
+ Generate the architecture decision record skeleton for the capstone (title, context, decision, consequences). The first ADR — "gRPC for internal service contracts, REST at the public edge" — gets its evidence sections filled across the week.


> ***Guided lab.***
>
> 
>   Checkpoint: server and client run; the three GetStock calls print 100, 5, and NotFound respectively; and your client prints a **decision** beside each error rather than a bare error string.
> 


### Practice exercises

- **Core:** Add graceful shutdown to `cmd/server`: on SIGTERM, call `GracefulStop` in a goroutine and force `Stop` after 5 seconds. Demonstrate with a slow call in flight (temporarily add a 2-second sleep to a handler) that the in-flight call completes while new calls are refused.
- **Core:** Move the port and the seed data behind flags or environment variables, defaulting to today's values. State, in your lab notes, which fallacy from Session 1 this is defending against.
- **Stretch:** Write a second client in the same module that calls `GetStock` for 100 product IDs concurrently from goroutines sharing one `ClientConn`. Confirm from the server log that all 100 arrive, and note the connection count the server observes.

### Common errors and pitfalls

- **Returning a raw Go error from a handler.** `return nil, fmt.Errorf("not here")` becomes code `Unknown` on the wire — the client cannot distinguish your bug from a missing product. Always map to a status code deliberately (Session 4 makes this a contract).
- *A `ClientConn` per call.* Dial is lazy but not free; per-call connections defeat pooling and will exhaust ports under load. One per service, process-wide.
- *Forgetting the embedded `Unimplemented` struct.* The next schema addition then breaks every implementation's build at the worst possible moment — during someone else's deploy.
- *`log.Fatalf` inside a handler.* It kills the process mid-request, manufacturing an ambiguous outcome for the caller. Handlers return errors; only `main` decides to exit.

### Session summary

A gRPC service is a generated interface, an implementation with deliberate status errors, one shared client connection, and shutdown behaviour that respects in-flight calls. The inventory service now answers unary calls; Session 4 gives its errors a contract callers can program against.


> ***Key points.***
>
> 
>   - Embed `Unimplemented…Server`; register health and reflection from day one.
>   - Handlers return **status** errors, never raw errors and never `Fatalf`.
>   - One `ClientConn` per service, shared by all goroutines.
>   - Graceful shutdown is part of correctness, not polish.
> 


### Recommended videos

- **Golang gRPC | Build a Unary Service Method - Part 1** — Moss, 29:47 — https://www.youtube.com/watch?v=YudT0nHvkkE — The same unary build in another codebase: proto definition, generated code, server and client wiring. Sessions 4, 7 and 8 have no separately verified video; this one and Session 6's carry the week's viewing.
