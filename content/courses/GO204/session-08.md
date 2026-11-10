## Chapter 8 — Testing, Health and Operability of gRPC Services

### Objectives and time budget

Time: 2 hours — 35 minutes theory, 85 minutes hands-on. By the end you can: test gRPC services in-process with bufconn under the race detector; expose and consume the standard health protocol; use reflection to explore a running service; and run the Week 1 checkpoint: the marker accepts the full gRPC foundation build.

### Theory

#### Testing at the right seams

A gRPC service has three natural test seams, and confusing them wastes effort:

- **Handler logic** — plain unit tests of the service struct's methods with contexts you control. Fast, and where most semantics live (this course's suite tests the server struct over bufconn, which covers this seam and the next together).
- **The wire** — bufconn (`google.golang.org/grpc/test/bufconn`) runs the real server and the real client in one process, through the real serialisation and interceptor chain, over an in-memory transport. You lose TCP behaviour; you gain millisecond tests with no ports, no flakes, and full race-detector coverage. Anything whose bug could be in marshalling, codes, details or interceptors belongs here.
- **The process** — a small number of smoke tests run the built binary, check its health endpoint, and kill it to observe shutdown. Reserve these for lifecycle properties (Session 3's graceful stop) that in-process tests cannot see.

The deadline test from Session 5 and the concurrency test below are the models: they use bufconn, contexts with real deadlines, and the invariant form — **N identical concurrent requests produce exactly one application of the effect** — which Week 3 generalises into chaos verification.

#### Health is a protocol, not an endpoint you invent

The gRPC health checking protocol (`grpc.health.v1.Health`) is a standard service with `Check` (and a streaming `Watch`) returning `SERVING` / `NOT_SERVING` per named service. Orchestrators and load balancers speak it already; inventing `/healthz` for a gRPC service strands that tooling. Set status deliberately: a service whose database is down should report `NOT_SERVING` for its own name while the process still answers — that is how a load balancer drains it without a hard failure. Wire the health server into the same `grpc.Server` (Session 3 did) and exclude health from auth interceptors (Session 7 did): a probe that needs a token is a probe that fails during the incident it exists for.

Liveness versus readiness, in gRPC clothing: health `Check` answering at all is liveness; the per-service status is readiness. Keep the check **cheap and honest** — it must not call the whole dependency tree per probe (probe storms are a real load), but a cached lie ("SERVING" from a value set at boot, never revisited) is worse than no endpoint. Cache dependency status for a few seconds and refresh it in the background.

#### Reflection and grpcurl

The reflection service (registered in Session 3) lets generic tools discover a running server's schema. `grpcurl` is the `curl` of this world:

```sh
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext -d '{"service":"inventory.v1.Inventory"}' localhost:50051 grpc.health.v1.Health/Check
grpcurl -plaintext -d '{"product_id":"SKU-1"}' localhost:50051 inventory.v1.Inventory/GetStock
```

This is the answer to Session 3's debuggability cost — during an incident, `grpcurl` plus the health check plus the structured logs are how you interrogate a gRPC service. Reflection on a public listener is an information leak; in production, register it only where the network already trusts the caller, or gate it off by configuration. Real transcript against this course's running server (reflection and health doing exactly their jobs — note `ReserveStock` returning `replayed: true` on its second identical call, Session 14's semantics visible through a generic tool):

```text
$ grpcurl -plaintext localhost:50051 list
grpc.health.v1.Health
grpc.reflection.v1.ServerReflection
grpc.reflection.v1alpha.ServerReflection
inventory.v1.Inventory
$ grpcurl -plaintext -d '{"service":"inventory.v1.Inventory"}' localhost:50051 grpc.health.v1.Health/Check
{
  "status": "SERVING"
}
$ grpcurl -plaintext -d '{"product_id":"SKU-1"}' localhost:50051 inventory.v1.Inventory/GetStock
{
  "productId": "SKU-1",
  "onHand": 100
}
$ grpcurl -plaintext -d '{"reservation_id":"grpcurl-1","product_id":"SKU-2","quantity":2}' localhost:50051 inventory.v1.Inventory/ReserveStock
{
  "reservationId": "grpcurl-1",
  "productId": "SKU-2",
  "quantity": 2
}
$ (same call again)
{
  "reservationId": "grpcurl-1",
  "productId": "SKU-2",
  "quantity": 2,
  "replayed": true
}
```

#### What "operable" means at this scale

Four habits, all cheap now and expensive to retrofit: structured logs with method/code/duration (Session 7); health that reflects dependency state; a version/build stamp in the startup log line so an incident report names the exact binary; and graceful shutdown with a bounded drain (Session 3). Metrics matter and grow in later courses; the interceptor's duration field is the seed.

### Worked example: the suite that guards the service

The bufconn harness and two of the suite's tests (the complete suite is listed at the end of this chapter's worked example):

```go
// bufconn: a real gRPC client/server over an in-memory transport (Session 8).
func testClient(t *testing.T, srv *server.Server) pb.InventoryClient {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	gs := grpc.NewServer(grpc.ChainUnaryInterceptor(server.RecoveryInterceptor))
	pb.RegisterInventoryServer(gs, srv)
	go func() { _ = gs.Serve(lis) }()
	t.Cleanup(gs.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewInventoryClient(conn)
}
```

```go
// Session 14's acceptance test: 20 goroutines fire the SAME reservation;
// exactly one applies the effect; the other 19 replay it. Run with -race.
func TestConcurrentDuplicateReservation(t *testing.T) {
	srv := server.New()
	c := testClient(t, srv)
	const n = 20
	var wg sync.WaitGroup
	replayed := make([]bool, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			resp, err := c.ReserveStock(context.Background(),
				&pb.ReserveStockRequest{ReservationId: "race-1", ProductId: "SKU-1", Quantity: 4})
			if err != nil {
				t.Error(err)
				return
			}
			replayed[i] = resp.GetReplayed()
		}(i)
	}
	wg.Wait()
	fresh := 0
	for _, r := range replayed {
		if !r {
			fresh++
		}
	}
	if fresh != 1 {
		t.Errorf("effect applied %d times, want exactly 1", fresh)
	}
	st, err := c.GetStock(context.Background(), &pb.GetStockRequest{ProductId: "SKU-1"})
	if err != nil {
		t.Fatal(err)
	}
	if st.GetReserved() != 4 {
		t.Errorf("reserved = %d, want 4 (one reservation of 4, not twenty)", st.GetReserved())
	}
	t.Logf("20 concurrent identical reservations -> applied=%d replayed=%d reserved=%d", fresh, n-fresh, st.GetReserved())
}
```

**Output** (real run, with the race detector — the only way concurrency tests count):

```
$ go test -race ./...
?   	codecheck/grpcinv/cmd/client	[no test files]
?   	codecheck/grpcinv/cmd/server	[no test files]
ok  	codecheck/grpcinv/server	1.150s
```

and from the verbose run, the two log lines this course keeps quoting:

```
    server_test.go:115: 20 concurrent identical reservations -> applied=1 replayed=19 reserved=4
    server_test.go:131: client saw DeadlineExceeded after 101ms (handler delay was 600ms)
```

Three test functions guard the service: `TestErrorModel` (a table of four cases through the wire — unknown product, zero quantity, insufficient stock, conflicting replay), `TestConcurrentDuplicateReservation` above, and `TestDeadlineStopsWork` (Chapter 5). Week 4's milestone re-runs exactly this suite as part of its acceptance.

#### Complete program: the complete bufconn test suite (server/server_test.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
package server_test

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	pb "codecheck/inventorypb/inventory/v1"
	"codecheck/grpcinv/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// bufconn: a real gRPC client/server over an in-memory transport (Session 8).
func testClient(t *testing.T, srv *server.Server) pb.InventoryClient {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	gs := grpc.NewServer(grpc.ChainUnaryInterceptor(server.RecoveryInterceptor))
	pb.RegisterInventoryServer(gs, srv)
	go func() { _ = gs.Serve(lis) }()
	t.Cleanup(gs.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewInventoryClient(conn)
}

func TestErrorModel(t *testing.T) {
	c := testClient(t, server.New())
	ctx := context.Background()
	cases := []struct {
		name string
		call func() error
		want codes.Code
	}{
		{"unknown product", func() error {
			_, err := c.GetStock(ctx, &pb.GetStockRequest{ProductId: "NOPE"})
			return err
		}, codes.NotFound},
		{"zero quantity", func() error {
			_, err := c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "r", ProductId: "SKU-1", Quantity: 0})
			return err
		}, codes.InvalidArgument},
		{"insufficient stock", func() error {
			_, err := c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "r2", ProductId: "SKU-2", Quantity: 99})
			return err
		}, codes.FailedPrecondition},
		{"conflicting replay", func() error {
			_, err := c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "r3", ProductId: "SKU-1", Quantity: 1})
			if err != nil {
				return err
			}
			_, err = c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "r3", ProductId: "SKU-1", Quantity: 2})
			return err
		}, codes.AlreadyExists},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := status.Code(tc.call()); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// Session 14's acceptance test: 20 goroutines fire the SAME reservation;
// exactly one applies the effect; the other 19 replay it. Run with -race.
func TestConcurrentDuplicateReservation(t *testing.T) {
	srv := server.New()
	c := testClient(t, srv)
	const n = 20
	var wg sync.WaitGroup
	replayed := make([]bool, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			resp, err := c.ReserveStock(context.Background(),
				&pb.ReserveStockRequest{ReservationId: "race-1", ProductId: "SKU-1", Quantity: 4})
			if err != nil {
				t.Error(err)
				return
			}
			replayed[i] = resp.GetReplayed()
		}(i)
	}
	wg.Wait()
	fresh := 0
	for _, r := range replayed {
		if !r {
			fresh++
		}
	}
	if fresh != 1 {
		t.Errorf("effect applied %d times, want exactly 1", fresh)
	}
	st, err := c.GetStock(context.Background(), &pb.GetStockRequest{ProductId: "SKU-1"})
	if err != nil {
		t.Fatal(err)
	}
	if st.GetReserved() != 4 {
		t.Errorf("reserved = %d, want 4 (one reservation of 4, not twenty)", st.GetReserved())
	}
	t.Logf("20 concurrent identical reservations -> applied=%d replayed=%d reserved=%d", fresh, n-fresh, st.GetReserved())
}

// Session 5: the handler is context-aware, so an expired deadline stops
// the work instead of wasting it.
func TestDeadlineStopsWork(t *testing.T) {
	srv := server.New()
	srv.Delay = 600 * time.Millisecond
	c := testClient(t, srv)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.ReserveStock(ctx, &pb.ReserveStockRequest{ReservationId: "slow-1", ProductId: "SKU-1", Quantity: 1})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("got %v, want DeadlineExceeded", status.Code(err))
	}
	t.Logf("client saw DeadlineExceeded after %v (handler delay was 600ms)", time.Since(start).Round(time.Millisecond))
	st, _ := c.GetStock(context.Background(), &pb.GetStockRequest{ProductId: "SKU-1"})
	if st.GetReserved() != 0 {
		t.Errorf("reserved = %d, want 0: the cancelled call must not apply its effect", st.GetReserved())
	}
}
```

### Guided lab: the Week 1 checkpoint

+ Assemble the full suite for your build: the six test families above, run under `go test -race ./...`. Fix whatever they catch — the checkpoint is the suite green, not the suite written.
+ Health drill: start the real server binary; probe health with a tiny Go client or `grpcurl`; then set your service's status to `NOT_SERVING` (simulate a dependency failure) and show the checker observing it while unary calls still succeed — and write one sentence on what a load balancer would do with each signal.
+ Reflection drill: with the server running, use `grpcurl` to list services, describe `ReserveStock`, and execute one call with a JSON body. Save the transcript into your lab notes as your incident-runbook seed.
+ Marker acceptance run (assessed): the marker will start your server, run your scenario client, and execute a scripted sequence — lookups, a reservation, its identical repeat, an over-reservation, an invalid request, an import with a bad line, and a short watch — checking codes, details and final state against the error-model document from Session 4. Then Quiz 1 (in the pack's quiz section) closes the week.


> ***Guided lab.***
>
> 
>   Checkpoint: `go test -race ./...` green; health probe observed in both states; one real `grpcurl` transcript saved; scenario output matches your error-model document line for line.
> 


### Practice exercises

- **Core:** Add a test that kills the bufconn server mid-watch and asserts the client's resync procedure (Chapter 6) lands on the correct final state. 
- **Core:** Wire dependency-aware health: your service reports `NOT_SERVING` when a (simulated) downstream check fails, caching the result for 3 seconds. Probe it at 1 probe/second during a 10-second simulated outage and show the probe load on the dependency is two checks, not ten.
- **Stretch:** Write the process-level smoke test: build the binary, start it on a chosen port, wait for health `SERVING`, place one reservation via the real client, send SIGTERM during an armed delay hook, and assert graceful-stop semantics. Keep it under the `integration` build tag so unit runs stay fast.

### Common errors and pitfalls

- **Testing only through the struct, never through the wire.** Codes, details and interceptor behaviour exist only on the wire; a suite that never serialises cannot see its own error-model bugs. bufconn exists precisely to remove the excuse.
- **Health that always says SERVING.** It defeats draining and turns dependency outages into request failures instead of clean removal from rotation. Status must be set from real, cached dependency checks.
- **No race detector on concurrency tests.** A concurrency test without `-race` proves the outcome once, on a lucky schedule. The invariant form plus `-race` is the minimum bar.
- **Reflection forgotten on — or forgotten entirely.** Gate it by environment configuration, and document the choice in the ADR.

### Session summary

Week 1's service is now operable: tested through the wire under `-race`, health-reporting by the standard protocol, explorable by reflection, and logged uniformly. That closes the synchronous half of the course. Week 2 changes the shape of communication itself: from asking, to telling — messages, streams of events, and the guarantees a broker can and cannot give you.


> ***Key points.***
>
> 
>   - Test through the wire with bufconn; reserve process tests for lifecycle properties.
>   - Health is the standard protocol, excluded from auth, honest about dependencies, cached against probe storms.
>   - Concurrency claims require `-race` and invariants, not anecdotes.
>   - Operability is a feature: logs, health, version stamp, graceful shutdown — from the first week, not the last.
> 


### Recommended videos

No separate video was verified for this session; the labs carry it. If bufconn's transport feels like magic, re-run Session 3's verified walkthrough (**Golang gRPC** — Moss, 29:47 — https://www.youtube.com/watch?v=YudT0nHvkkE) and map its over-the-wire client onto your in-process one.
