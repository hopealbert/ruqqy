## Chapter 4 — Responses in depth

**Objectives.** By the end of this session you can control status codes, headers and bodies precisely; state the write-order law and its consequence; and produce contract-exact responses — a 201 with a `Location` header, a 204 with no body, a plain-text error.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on.

### Theory

#### `ResponseWriter` and the write-order law

`http.ResponseWriter` is an interface with three methods that matter daily: `Header()` returns the mutable header map; `WriteHeader(status)` sends the status line and headers; `Write(p)` sends body bytes. The law that governs them:

*Headers are frozen the moment the first body byte is written — or `WriteHeader` is called, whichever comes first.*

If you call `Write` without `WriteHeader`, the server sends an implicit 200 first. After that moment, `Header().Set(...)` still mutates the map, but the map is no longer consulted: the header is silently absent from the response, and a second `WriteHeader` call is silently ignored (the server logs a "superfluous WriteHeader call" warning in your server logs — learn to recognise it). "Silently" is the operative word. Nothing crashes; the client simply receives a 200 that should have been a 201, without the `Location` header you set one line too late. Clients program against those details, so the bug ships.

The order in every correct handler is therefore fixed: set headers, call `WriteHeader` with the real status, then write the body.

#### Content types and sniffing

If you do not set `Content-Type`, the server sniffs the first bytes of the body and guesses — usually `text/plain; charset=utf-8` for text, which is how Chapter 1's response got its content type without asking. Sniffing is a convenience for browsers and a liability for APIs: a JSON body should be labelled `application/json` by **you**, every time (Chapter 6's `writeJSON` does). Rule for this course: any response whose format matters sets its `Content-Type` explicitly before `WriteHeader`.

#### Status codes are a contract

The codes this API uses, and what each promises:

- 200 OK — a successful read or replacement.
- 201 Created — a new resource exists; accompany it with a `Location` header naming it.
- 204 No Content — success, and deliberately no body (deletes, typically). Anything you write after `WriteHeader(204)` is discarded.
- 400, 404, 405, 500 — Chapter 11 gives these the API's single error format; this chapter establishes that the status itself is part of the contract clients depend on.

Streaming responses exist (write, flush, write more — see stretch exercise 4), but the default for API work is: assemble the full body, then write it once. Chapter 6 shows why buffering JSON before writing is a correctness issue, not a style one.

### Worked example 1: response contracts, exact

```go
// Chapter 4, worked example 1: response contracts, exact.
// /created returns 201 with a Location header; /empty returns 204 with
// no body; /broken demonstrates the write-order law — a header set
// after Write is silently lost.
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /created", func(w http.ResponseWriter, r *http.Request) {
		// Headers first, then WriteHeader, then body. This order is
		// not a style preference: the status line and headers are sent
		// with the first Write, whichever comes first.
		w.Header().Set("Location", "/things/7")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w, "created thing 7")
	})

	mux.HandleFunc("DELETE /empty", func(w http.ResponseWriter, r *http.Request) {
		// 204 means "success, and there is deliberately no body".
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /broken", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "body first") // implicit 200, headers now frozen
		// Both of these are silently ignored: too late.
		w.Header().Set("X-Too-Late", "yes")
		w.WriteHeader(http.StatusTeapot)
	})

	log.Print("listening on :18084")
	log.Fatal(http.ListenAndServe(":18084", mux))
}
```

Captured output — read `/broken`'s response twice: status 200 (not 418), and no `X-Too-Late` header anywhere:

```sh
$ curl -s -i -X POST http://localhost:18084/created
HTTP/1.1 201 Created
Content-Type: text/plain; charset=utf-8
Location: /things/7
Content-Length: 16

created thing 7

$ curl -s -i -X DELETE http://localhost:18084/empty
HTTP/1.1 204 No Content

$ curl -s -i http://localhost:18084/broken
HTTP/1.1 200 OK
Content-Length: 11
Content-Type: text/plain; charset=utf-8

body first
```

### Guided lab: contracts under test

1. Recreate the three endpoints in your project skeleton as a scratch mux (not the task API yet — that arrives in Chapter 7).
2. Verify each contract with `curl -i` and save the outputs: 201 + `Location`, 204 + empty body, and the broken case.
3. Add a fourth endpoint that returns a JSON 404 for a made-up resource, with `Content-Type: application/json` set by you. Verify with `curl -i` that the content type is exactly what you set and was not sniffed.


> ***Guided lab.***
>
> Checkpoint: saved `curl -i` outputs show all four contracts exact — statuses, `Location`, empty 204 body, explicit JSON content type.


### Practice exercises

1. **(core)** Write an endpoint returning a JSON 404 (as in the lab) — this time for `/things/{id}`, echoing the requested ID in the body.
2. **(core)** A colleague's handler sets `Content-Type: application/json` **after** an early error write and "sometimes" clients see plain text. Write the two-sentence diagnosis, then the minimal fix.
3. **(core)** Fix the chapter's `/broken` handler so the client receives 418 and the `X-Too-Late` header — by reordering only, changing nothing else.
4. **(stretch)** Write a streaming endpoint that emits three lines a second apart, flushing after each (assert `w` to `http.Flusher`). Watch it arrive live with `curl -N`, and note what the client receives if the flush calls are removed.

### Common errors and pitfalls

- *Calling `WriteHeader` twice.* The second call is ignored and logged server-side as superfluous. Usually it means an error path and a success path both wrote — structure handlers so exactly one path writes (Chapter 11's helpers exist for this).
- **Writing a body with 204.** It is discarded by definition. If the client needs data back, the status was wrong — use 200.
- **Letting the server sniff API content types.** Sniffing reads the body's first bytes and guesses; a JSON error message starting with `{` is `text/plain` under sniffing rules in some paths. Set the type.
- *`http.Error` for API errors.* It writes plain text with a sniffed content type. Fine for a quick internal page; wrong for an API that Chapter 11 holds to one JSON error format.

### Session summary

Responses obey one law — headers, then status, then body, because the first write freezes everything before it. Status codes and headers like `Location` are contractual, not decorative; 204 means the body is empty by definition; and an API sets its own content types rather than accepting the sniffer's guess.


> ***Key points.***
>
> 
> - Write order: `Header().Set` → `WriteHeader(status)` → `Write(body)`. No exceptions.
> - A late header or second `WriteHeader` fails **silently** — the client just gets the wrong contract.
> - 201 carries a `Location`; 204 carries nothing.
> - Set `Content-Type` explicitly on every API response.
>
