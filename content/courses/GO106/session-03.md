## Chapter 3 — Requests in depth

**Objectives.** By the end of this session you can extract every part of an incoming request correctly; read a request body safely; and explain read-once body semantics, `ContentLength` versus chunked transfer, and the request's attached context.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### Anatomy of `*http.Request`

The request value is the server's complete view of what the client sent:

- `Method` — the HTTP method string (`"GET"`, `"POST"`, …).
- `URL` — a `*url.URL`: `Path`, `RawQuery`, and the parsed form via `r.URL.Query()` (Chapter 9 works with query parameters properly).
- `Header` — a map from canonical header name to a slice of values. Headers can repeat; `Header.Get` returns the first.
- `Host` — the host the client asked for, from the request line or `Host` header.
- `RemoteAddr` — the client's IP and port as seen by the server. Treat it as a string that may be a proxy's address, not as an identity.
- `Body` — an `io.ReadCloser`. Not a string, not a byte slice: a stream.
- `Context()` — the request's `context.Context`, cancelled when the client disconnects or the server is done with the request. Chapter 15 puts it to work.

#### The body is a stream, read exactly once

The body arrives over the network as the handler runs; the server cannot hand you bytes it has not received yet. So `Body` is a reader: `io.ReadAll(r.Body)` drains it, and a second read returns zero bytes and `io.EOF` — not an error, just a drained stream (exercise 3 makes you watch this happen). Code that needs the body twice — say, one middleware that logs it and a handler that decodes it — must buffer it once and share the buffer. Chapter 10 decodes the body once, strictly, and that is the only place the project reads it.

`ContentLength` is the declared length, or −1 when the client used chunked transfer encoding and no length was declared. Never use it as a safety limit: it is a claim by the client, and with chunked encoding there is not even a claim. The safe pattern is a bounded read — `io.LimitReader` here, `http.MaxBytesReader` when decoding (Chapter 10).

One more default to know: for server requests, the server itself closes the body; handlers should not rely on reading after the handler returns. Read what you need, during the handler, with a bound.

### Worked example 1: the echo inspector

```go
// Chapter 3, worked example 1: the echo inspector. It reports back
// everything the server can see in a request: method, path, headers,
// and the body read as a stream (bounded — never unbounded).
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func inspect(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "method: %s\n", r.Method)
	fmt.Fprintf(w, "path: %s\n", r.URL.Path)
	fmt.Fprintf(w, "remote: %s\n", r.RemoteAddr)
	fmt.Fprintf(w, "content-length: %d\n", r.ContentLength)
	for name, values := range r.Header {
		for _, v := range values {
			fmt.Fprintf(w, "header %s: %s\n", name, v)
		}
	}
	// The body is a stream that can be read exactly once. LimitReader
	// bounds the read: a request body is attacker-controlled input,
	// so its size is never trusted (chapter 10 makes this strict).
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		fmt.Fprintf(w, "body read error: %v\n", err)
		return
	}
	fmt.Fprintf(w, "body (%d bytes): %s\n", len(body), body)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/inspect", inspect) // any method: no METHOD in the pattern
	log.Print("listening on :18083")
	log.Fatal(http.ListenAndServe(":18083", mux))
}
```

Captured probes (header order varies between runs — maps do not promise order):

```sh
$ curl -s http://localhost:18083/inspect
method: GET
path: /inspect
remote: [::1]:58320
content-length: 0
header User-Agent: curl/8.5.0
header Accept: */*
body (0 bytes):

$ curl -s -X POST -H "X-Demo: yes" -H "Content-Type: text/plain" -d "raw body here" http://localhost:18083/inspect
method: POST
path: /inspect
remote: [::1]:58328
content-length: 13
header X-Demo: yes
header Content-Type: text/plain
header Content-Length: 13
header User-Agent: curl/8.5.0
body (13 bytes): raw body here
```

Read the second probe carefully: `Content-Length` appears both as a parsed field (`content-length: 13`) and inside the header map — the server lifts a few well-known headers into fields while leaving the raw map intact. GO102's wire-level HTTP knowledge is what you are looking at, one layer up.

### Guided lab: probe battery

Run the inspector and record at least six variations in your lab notes: (1) the two probes above; (2) a request with a repeated header (`curl -H "X-Multi: a" -H "X-Multi: b"`); (3) a request with a query string, observing where it does **not** appear in the report — this inspector prints `Path` only; note what you would add; (4) a chunked request: `printf 'hello' | curl -s --data-binary @- -H "Transfer-Encoding: chunked" http://localhost:18083/inspect`, and record the `content-length` line (−1, as theory predicted); (5) an empty POST (`curl -X POST` with no `-d`); (6) a request with a deliberately misleading declared length is hard to send with curl — instead, note from the theory why the handler's `LimitReader` does not care what was declared.


> ***Guided lab.***
>
> Checkpoint: your probe log has all six variations, and for the chunked request you recorded content-length −1.


### Practice exercises

1. **(core)** Extend the inspector to print parsed query parameters, one line per key with all of its values in order (repeated parameters must not be collapsed).
2. **(core)** Using your chunked probe from the lab, write the two or three sentences that explain `ContentLength == -1` to a colleague who expected a number.
3. **(core)** Write a handler that reads the body twice and reports both reads. Run it and record the second read's result — then write why "no error" is the dangerous part.
4. **(stretch)** Write a bounded-read helper that reads at most N bytes and reports whether truncation occurred (hint: read N+1). Test it against payloads on both sides of the limit.

### Common errors and pitfalls

- *Trusting `ContentLength` as a limit.* It is a claim. A client can declare 10 and send 10 MB, or declare nothing (chunked). Bound the read itself.
- **Reading the body after the handler returns** (for example, handing `r.Body` to a goroutine). The server recycles the connection; the bytes you get, if any, are not your request's.
- **Assuming one header, one value.** `Header.Get` returns the first value only. Repeated headers are legal and, for some headers, meaningful.
- *`r.Form` surprises.* Calling `r.ParseForm` consumes the body for form-encoded posts and merges query and body values. This course's APIs speak JSON and parse deliberately; know that the convenience exists and what it costs before using it elsewhere.

### Session summary

A request is method, URL, headers, remote address, a one-shot body stream, and a context. The body is the dangerous part: unbounded reads are a denial-of-service hole, the declared length is untrustworthy, and the stream reads exactly once. Everything in Chapter 10's decoding discipline is this chapter, enforced.


> ***Key points.***
>
> 
> - `Body` is a stream: read once, during the handler, with a bound.
> - `ContentLength` is a client claim (−1 when chunked), never a limit.
> - Repeated headers exist; `Get` shows only the first.
> - `r.Context()` is cancelled on client disconnect — Chapter 15 uses it.
>
