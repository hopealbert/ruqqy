## Chapter 19 — Graceful shutdown and server lifecycle

**Objectives.** By the end of this session you can shut a server down gracefully on SIGINT/SIGTERM; distinguish `Shutdown` from `Close` and choose between them under a deadline; and handle `http.ErrServerClosed` correctly.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory

#### How servers actually die

In production, your process does not get to choose when it stops: an orchestrator sends SIGTERM during a deploy, systemd stops the service, a developer presses Ctrl+C (SIGINT). What happens next is entirely your code's decision:

- **Default (do nothing):** the process dies immediately. In-flight requests are severed mid-response; clients see truncated replies; a POST that succeeded in the store may never be acknowledged, inviting a duplicate retry of a non-idempotent operation (Chapter 13).
- **Graceful:** the process stops accepting **new** connections, lets in-flight requests finish within a bound, closes idle connections, and exits 0. Deploys become non-events for clients.

`Server.Shutdown(ctx)` is the graceful path: it closes the listener first (no new connections), then waits for active requests to drain until they finish or the context expires. `Server.Close()` is the emergency brake: everything is torn down now, in-flight requests included. The professional pattern is Shutdown with a deadline, escalating to Close only if the deadline passes.

Two implementation details catch everyone once. First, `ListenAndServe` **returns** `http.ErrServerClosed` when Shutdown or Close stops it — that error means "shutdown worked", and treating it as a crash (a `log.Fatal` in `main`) turns every clean deploy into a failure exit code. Second, Shutdown does not wait forever by itself: the context you pass is the bound, so choose it (10 seconds here) relative to your longest legitimate request — Chapter 1's `WriteTimeout` of 15s and this 10s drain are in a deliberate relationship worth noticing: a request that began just before the signal may be cut by the drain deadline before its write deadline, which is acceptable and visible in logs, not silent.

The signal wiring is `signal.NotifyContext`: a context cancelled by the first SIGINT or SIGTERM. The project's shape: serve in a goroutine, block on the context, then drain:

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

go func() {
	slog.Info("taskd listening", "addr", *addr, "data", *dataFile)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("serve", "err", err)
		os.Exit(1)
	}
}()

<-ctx.Done()
slog.Info("shutdown signal received; draining in-flight requests")
shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
if err := srv.Shutdown(shutdownCtx); err != nil {
	slog.Error("graceful shutdown failed; forcing close", "err", err)
	_ = srv.Close()
}
slog.Info("taskd stopped cleanly")
```

Chapter 17's store needs no shutdown hook of its own — every mutation is already durable the moment it is acknowledged (the atomic save happens inside the request), which is the deeper design lesson: make each operation safe, and shutdown has nothing to rescue.

### Worked example 1: the drain, on a timeline

A standalone server with a 4-second `/slow` handler. A request starts; two seconds in, the process receives SIGTERM. The captured server log:

```
2026/11/09 21:44:46 listening on :18093
2026/11/09 21:44:46 slow request started
2026/11/09 21:44:48 signal received: draining (new connections are refused from here)
2026/11/09 21:44:50 slow request finished
2026/11/09 21:44:51 stopped cleanly
server exit: 0
```

And the client that started the slow request received its complete response. Read the timeline again: the request finished **two seconds after** the shutdown signal, the process exited one second later with code 0, and a second client probing during the drain was refused a new connection. That is the whole contract, demonstrated.


#### Worked example 1 — full listing

```go
// Chapter 19, worked example 1: graceful shutdown, observed.
// Start a /slow request, then send SIGTERM (or Ctrl+C). The listener
// closes immediately, but Shutdown waits: the slow request finishes,
// its client gets a complete response, and only then does the
// process exit. The timestamps in the log are the evidence.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		log.Print("slow request started")
		time.Sleep(4 * time.Second)
		fmt.Fprintln(w, "slow response, complete")
		log.Print("slow request finished")
	})
	mux.HandleFunc("GET /fast", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "fast")
	})

	srv := &http.Server{Addr: ":18093", Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Print("listening on :18093")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Print("signal received: draining (new connections are refused from here)")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown deadline exceeded, forcing close: %v", err)
		_ = srv.Close()
	}
	log.Print("stopped cleanly")
}
```

### Guided lab: shut the project down properly

1. Wire the signal-driven shutdown above into `cmd/taskd/main.go` (drain deadline 10 s).
2. The acceptance drill: start the server; begin a slow request (use a scratch slow route or a large create under load); send SIGTERM; verify — the in-flight request completes, new connections are refused, the process exits 0, and `tasks.json` parses cleanly afterwards.
3. Repeat with SIGINT and confirm identical behaviour.


> ***Guided lab.***
>
> Checkpoint: drill outputs saved — complete in-flight response, refusal of new connections during drain, exit code 0, data file intact. Week 4's first milestone item is demonstrable, which matters: this exact drill is a Week 13 demo moment.


### Practice exercises

1. **(core)** Add a second-signal escape hatch: a second SIGINT/SIGTERM during the drain forces `srv.Close()` immediately. Test it against a very slow request and record the client's view.
2. **(core)** Build a comparison program switchable between `Shutdown` and `Close` by argument; run the same slow-request-plus-signal scenario under both and tabulate: client result, exit code, time to exit.
3. **(core)** On shutdown, write a final snapshot file (`final.json`) via a store method, then prove from the file's contents that the snapshot ran after the last in-flight request finished, not before.
4. **(stretch)** Serve HTTPS with a self-signed certificate generated in code (`ListenAndServeTLS`), and verify the graceful-shutdown drill works identically over TLS.

### Common errors and pitfalls

- *`log.Fatal(ListenAndServe())` forever.* It reports `ErrServerClosed` as a crash and skips all cleanup — the single most common shutdown bug in Go services.
- **Shutdown without a deadline.** One wedged connection (a client that stopped reading) blocks the deploy indefinitely. The context is not optional decoration.
- *Doing cleanup after `os.Exit`.* `os.Exit` runs no defers. Structure `main` so the normal path returns, and reserve `os.Exit(1)` for the genuinely-failed serve error, as the project does inside the goroutine.
- **Assuming SIGKILL can be handled.** It cannot — which is why Chapter 17 made every write durable instead of relying on exit hooks.

### Session summary

Graceful shutdown is a sequence: signal → stop listening → drain in-flight work under a deadline → escalate to `Close` only on expiry → exit 0. `ErrServerClosed` is success in disguise. A store that persists per-operation leaves shutdown with nothing to rescue — the two chapters are one design.


> ***Key points.***
>
> 
> - `Shutdown(ctx)` drains; `Close()` severs. Deadline first, brake second.
> - `ListenAndServe` returning `ErrServerClosed` means shutdown worked — never `Fatal` it.
> - `signal.NotifyContext` turns SIGINT/SIGTERM into ordinary control flow.
> - Durable-per-request storage (Chapter 17) is what makes shutdown boring.
> 


### Recommended videos

No verified video is assigned to this session; the chapter stands alone. (A candidate on graceful shutdown was reviewed for this session and rejected under the pack's verification rule: its creator could not be confirmed from the video page. The chapter's timeline experiment is the primary source here.)
