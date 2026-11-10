## Chapter 1 — The `net/http` server: internals and the request lifecycle

**Objectives.** By the end of this session you can explain what happens between a TCP connection arriving and a handler running; name the four `http.Server` timeouts that matter and say what each one bounds; and start a server on an explicit, non-default configuration.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### What a server is, mechanically

When your program calls `ListenAndServe`, the standard library opens a TCP listener on the address you gave it, then loops: accept a connection, hand it to a new goroutine, keep listening. Everything else — reading the request line and headers, finding the handler, writing the response, deciding whether the connection may be reused — happens on that connection's goroutine. Hold on to that fact; it is the single most consequential sentence in this course. **Your handlers run concurrently whether you planned for it or not.** GO105 is teaching you goroutines, channels and mutexes in parallel with this course for exactly this reason: from the first day of this course, shared state (the task store, from Chapter 16) is being touched by many goroutines at once, and Chapter 17 makes it safe.

The request lifecycle, in order:

1. A client opens a TCP connection (after DNS and, for HTTPS, a TLS handshake — GO102 covered both).
2. The server reads the request line and headers. This phase is bounded by `ReadHeaderTimeout` — see below.
3. The server's `Handler` is invoked. In practice the handler is a `ServeMux` (Chapter 2), which matches method and path to one of your handlers.
4. Your handler reads the request (Chapter 3), does its work, and writes a response through `http.ResponseWriter` (Chapter 4).
5. The connection either closes or returns to an idle keep-alive pool, where `IdleTimeout` bounds how long it may wait for the next request.

#### The `Server` struct is the configuration

`http.ListenAndServe(addr, handler)` is a convenience wrapper: it builds a `Server` with every field at its zero value and calls `ListenAndServe` on it. Zero values here mean **no timeouts at all**. A client can open a connection, send one header byte per minute, and hold a goroutine and a file descriptor hostage indefinitely — a slow-loris. The default server is therefore a teaching hazard, and this course never uses the package-level convenience functions for a real service. You build the `Server` yourself:

- `Addr` — where to listen, e.g. `":8080"`.
- `Handler` — what answers requests; your mux, never nil for a real service (nil silently uses the global `DefaultServeMux`, which Chapter 2 argues against).
- `ReadHeaderTimeout` — the deadline for reading a request's headers. This is the slow-loris defence and the one timeout almost every service should set (5 seconds is generous; headers are small).
- `ReadTimeout` — the deadline for reading the **entire** request, body included. Setting it punishes legitimate slow uploads, so services that accept bodies usually leave it unset and bound bodies themselves (Chapter 10 does exactly that with `MaxBytesReader`).
- `WriteTimeout` — the deadline from the end of header reading to the end of the response write. It bounds slow handlers' total response time.
- `IdleTimeout` — how long an idle keep-alive connection is held open waiting for a next request before the server closes it.

Timeouts are not decoration. Each one is a promise about which resource you refuse to let a client consume forever: a goroutine, a connection, or your attention when something wedges in production.

#### Comparison: explicit servers elsewhere

If you come from Node/Express, the analogue is `http.createServer()` with its `headersTimeout` and `requestTimeout` options — the same knobs, the same default-off problem. In Python, most developers meet servers through a framework (Flask's development server famously sets almost nothing). Go's position is unusual: the production-grade server is in the standard library, and its configuration surface is one struct you can read in a minute. Learn the struct.

### Worked example 1: an explicit server

```go
// Chapter 1, worked example 1: a server built on an explicit
// http.Server value — never http.ListenAndServe on the default server.
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello from an explicit server")
	})

	srv := &http.Server{
		Addr:              ":18081",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
```

Line by line: the mux is created with `http.NewServeMux()` — your own, not the global default (Chapter 2 explains why). The pattern `"GET /hello"` restricts the route to GET requests (method patterns are Chapter 7; for now, note that a pattern can carry a method). The `Server` value sets three of the four timeouts; `ReadTimeout` is deliberately absent and the absence is a decision, not an oversight. `log.Fatal` prints the error and exits non-zero if `ListenAndServe` returns one — for instance when the port is already taken. That return value matters again in Chapter 19, where a graceful shutdown makes `ListenAndServe` return a specific error you must not treat as a crash.

Run it, and probe it in a second terminal:

```sh
$ go run .
2026/11/09 21:42:05 listening on :18081

$ curl -s -i http://localhost:18081/hello
HTTP/1.1 200 OK
Date: Mon, 09 Nov 2026 21:42:05 GMT
Content-Length: 30
Content-Type: text/plain; charset=utf-8

hello from an explicit server

$ curl -s http://localhost:18081/missing
404 page not found
```

Three observations. First, the `Date` header and the sniffed `Content-Type: text/plain; charset=utf-8` were added by the server — you wrote only the body (Chapter 4 makes response writing precise). Second, an unregistered path returns the mux's own plain-text 404; replacing it with the API's error format is Chapter 11's problem, and noticing that it needs replacing is this chapter's. Third, nothing in that exchange required a framework — a point worth remembering in Chapter 22, when frameworks are priced.

### Guided lab: your project skeleton, and the slow client

1. In the running project's repository, create the layout this course will grow: a module (`go mod init taskmanager`, with `go 1.27` in `go.mod`), and `cmd/taskd/main.go` holding worked example 1's server, renamed appropriately, with the response text changed to `taskd up`.
2. Run it and repeat the two probes from the worked example. Save the outputs to your lab notes.


> ***Guided lab.***
>
> Checkpoint: your server answers on its port with your text, and an unknown path returns 404. If `go run` reports the address is already in use, an earlier server is still running — find and stop it before continuing.


3. **The slow-client probe.** With the server running, open a raw connection and trickle headers:

```sh
$ python3 -c "
import socket, time
s = socket.create_connection(('localhost', 18081))
s.sendall(b'GET /hello HTTP/1.1\r\nHost: localhost\r\n')
time.sleep(8)            # headers still incomplete after 8s
s.sendall(b'\r\n')
print(s.recv(200))
"
```

With `ReadHeaderTimeout: 5s`, the server has already given up: the receive shows the connection closed (an empty read, or a 408 on some configurations) rather than a response. Now set `ReadHeaderTimeout` to 0, restart, and repeat: this time the response arrives. You have just demonstrated, with your own hands, the difference between the explicit server and the default one.


> ***Guided lab.***
>
> Checkpoint: you can state, from observation, which timeout fired and why the zero value disables it.


4. Restore `ReadHeaderTimeout: 5 * time.Second` and commit the skeleton.

### Practice exercises

1. **(core)** Add a `GET /version` route to worked example 1 answering with a version string, and set `IdleTimeout` to 30 seconds. Write one sentence in your lab notes justifying the shorter idle timeout for a development service.
2. **(core)** Run the worked example and probe it with `curl -v` instead of `-s -i`. From the verbose output, identify: the moment the connection opens, the request line curl sends, and whether the connection is left open for reuse. Note which timeout governs that reuse window.
3. **(core)** Start the server twice on the same port (two terminals). Record the exact error the second instance prints, and what `log.Fatal` does with the exit code (`echo $?`).
4. **(stretch)** Run two different servers from one program — a public one on `:18097` and an admin one on `:18098`, each with its own mux and timeouts.

### Common errors and pitfalls

- **"address already in use"** on startup. Almost always yesterday's server (or this morning's) still running. The fix is process hygiene, not code: find the listener (`ss -ltnp` or `lsof -i :18081`) and stop it.
- **The server "hangs" when you run it.** It is supposed to: `ListenAndServe` blocks until the server stops or fails. Probing happens from a second terminal.
- **Setting every timeout to the same small value.** `ReadTimeout: 5s` will kill a client uploading a large body over a slow link — which is why this course bounds bodies in Chapter 10 instead. Match each timeout to the phase it bounds.
- *Using `http.ListenAndServe` "just for now".* Temporary defaults become production defaults. The explicit `Server` is four extra lines; write them from the first commit.

### Session summary

A Go HTTP server is a listener loop plus one goroutine per connection; the `Handler` — normally your own `ServeMux` — does the dispatching. `http.ListenAndServe` builds a `Server` with no timeouts, which is a liability in any real deployment, so you construct `http.Server` yourself and choose `ReadHeaderTimeout`, `WriteTimeout`, and `IdleTimeout` deliberately, leaving `ReadTimeout` unset when bodies are bounded by other means.


> ***Key points.***
>
> 
> - One goroutine per connection: handlers always run concurrently.
> - Build `http.Server` explicitly; the convenience functions hide timeouts set to zero — meaning "no limit".
> - `ReadHeaderTimeout` is the slow-loris defence; set it on every service.
> - The lifecycle: accept → read headers → dispatch via handler → write response → keep-alive or close.
>
