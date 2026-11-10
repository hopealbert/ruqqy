## Chapter 19 — HTTP anatomy: requests, responses, methods, status codes

### Objectives and time budget

**Session 19 of 24 · 2 hours (≈45 minutes theory, ≈75 minutes lab). Signature lab L19. Core EO3 support.**

By the end of this session you can:

- read and write raw HTTP: the request line, headers, blank line, body — and the response's status line, headers, body;
- take a URL apart into scheme, authority, path and query, and state which parts travel where (and which never travel at all);
- state the method contracts precisely — **safe** and **idempotent**, defined — and assign GET, POST, PUT, PATCH, DELETE, HEAD and OPTIONS correctly;
- assign the working status-code set with semantic justification, and argue why "200 with an error body" is a contract violation;
- speak HTTP by hand over `nc` and read the byte-level reply.

**Deliverable:** `http-anatomy.md` — your raw request/response transcripts, annotated, plus the status-code tribunal answers with one-line justifications.

### Theory

#### A text protocol on a byte stream

Session 15 ended with a problem: TCP delivers an undifferentiated byte stream, so every application protocol must frame its own messages. HTTP/1.1's framing is **text and lines**: a message is a start line, header lines, an empty line, and an optional body whose extent is declared by a header. Here is a complete exchange, captured raw (you will reproduce it by hand in the lab):

```
HTTP/1.1 200 OK
Content-Type: text/plain; charset=utf-8
Date: Mon, 09 Nov 2026 21:38:43 GMT
Content-Length: 20
Connection: close

hello from fieldkit
```

That is the **response**. The request that provoked it (from `curl -v`, where `>` marks sent lines):

```
> GET /hello HTTP/1.1
> Host: 127.0.0.1:18080
> User-Agent: curl/8.5.0
> Accept: */*
>
< HTTP/1.1 200 OK
< Content-Type: text/plain; charset=utf-8
< Content-Length: 20
```

Anatomy, precisely:

- **Request line:** `METHOD SP request-target SP HTTP-version` — `GET /hello HTTP/1.1`. The target is usually path + query only; the host travels separately (below).
- **Headers:** `Name: value` lines — metadata about the message and the desired exchange. Names are case-insensitive (Session 20 takes headers apart properly).
- **The empty line** ends the header block. It is not decoration: parsers frame on it.
- **Body:** exactly `Content-Length` bytes if that header is present (or chunked encoding, or until close — framing rules that exist because Session 15's stream offers none).
- **Status line:** `HTTP-version SP status-code SP reason-phrase` — `HTTP/1.1 200 OK`. The reason phrase is folklore for humans; clients act on the number.
- *`Host` is mandatory* in HTTP/1.1 and carries the authority from the URL: it is what makes virtual hosting (many sites, one IP — Session 17's SNI story at the HTTP layer) possible.

And the URL's anatomy, one final time, as HTTP sees it: `scheme://authority/path?query#fragment` — of which the **fragment never leaves the client** (it addresses a position inside the retrieved document), the scheme selects the port default and the TLS decision, the authority becomes `Host` (and the connection target), and path + query form the request target.

#### Method contracts: safety and idempotency

Two defined properties govern method choice. A method is **safe** if it is read-only — the client does not request, and is not accountable for, any state change. A method is **idempotent** if performing it twice has the same **effect** as performing it once (responses may differ; the server's state may not).


| **Method** | **Safe** | **Idempotent** | **Contract** |
| --- | --- | --- | --- |
| GET | yes | yes | Retrieve a representation. No body in the request (semantics undefined). The cacheable default (Session 21). |
| HEAD | yes | yes | GET without the body — headers only. Existence/size/freshness probes. |
| OPTIONS | yes | yes | Ask about the target itself: allowed methods, and (Session 20) CORS preflight. |
| POST | no | no | Process this body against the resource — create a subordinate, run an operation. The general-purpose unsafe verb; repeating it repeats the effect (two orders, two charges — hence payment APIs' idempotency keys, an industry patch on this contract). |
| PUT | no | yes | Replace the target's state with this body, wholesale. Sending it twice converges. |
| PATCH | no | not inherently | Apply a partial modification described by the body. Idempotent only if the patch format makes it so (setting a field: yes; "increment by 1": no). |
| DELETE | no | yes | Remove the target. Deleting what is already deleted leaves the same state (the second response is typically 404 — effect identical, response different; that is the definition working as intended). |


Why clients care: intermediaries, browsers and libraries may **automatically retry** idempotent requests and prefetch safe ones. A GET that deletes, or a POST endpoint that is secretly idempotent-but-undocumented, breaks machinery you will never see. Method choice is a promise to strangers.

#### Status codes: the contract in three digits

Classes first: 1xx informational (rarely met directly), 2xx success, 3xx redirection ("what you want is elsewhere / unchanged"), 4xx **client** error ("your request is at fault"), 5xx **server** error ("your request was fine; we failed"). The 4xx/5xx boundary is an accountability boundary: monitors alert on 5xx; clients must fix 4xx.

The working set, with the semantic distinctions that matter:


| `200 OK` | Success, representation enclosed. The default — and the ceiling of lazy APIs. |
| --- | --- |
| `201 Created` | A new resource exists because of this request; `Location` names it. POST's honest success. |
| `204 No Content` | Success, nothing to send back. DELETE and PUT's tidy ending. |
| `301` / `308` | Permanent move (308 preserves the method on the follow-up request; 301 historically may rewrite POST to GET). |
| `302` / `307` | Temporary move (307 preserves method; 302 the same historical caveat). |
| `304 Not Modified` | Session 21: your cached copy is current; no body. A 3xx that means "nothing to do". |
| `400 Bad Request` | The request itself is malformed/unprocessable in form. |
| `401 Unauthorized` | Authentication required or failed — "unauthenticated", despite the name; `WWW-Authenticate` accompanies it. |
| `403 Forbidden` | Authenticated (or not) but **not allowed**. Identity known, permission denied — the 401/403 distinction interviews love. |
| `404 Not Found` | No such resource (also used, deliberately, to avoid revealing that a resource exists but is forbidden). |
| `405 Method Not Allowed` | The resource exists; that verb does not apply to it. `Allow` header lists what does. |
| `409 Conflict` | The request conflicts with current state — versioning clashes, duplicate unique values. |
| `422 Unprocessable Content` | Well-formed, semantically invalid: the JSON parsed, the fields failed validation. The 400/422 split is a per-API contract — state yours and keep it. |
| `429 Too Many Requests` | Rate limit; `Retry-After` advises. A client error the client can cure by waiting. |
| `500 Internal Server Error` | The server's confession of an unhandled fault. Never a substitute for a deliberate 4xx. |
| `502 Bad Gateway` | A proxy/gateway got an invalid response from upstream — the fault is **behind** the speaker. |
| `503 Service Unavailable` | Overload or maintenance; the server asks the world to retry later. Load balancers generate this when no backend is healthy. |


And the anti-pattern that motivates the tribunal: **200 with an error body** (`{"error":"not found"}` under a 200 status). Every actor that trusts the status — caches (which will store it), monitors (which will not alert), clients (which will parse it as data), retry logic (which will not retry the 5xx that never arrived) — is betrayed at once. The status line is the contract; the body is commentary. Misuse the contract and the commentary stops mattering.

### The lab instrument: the field-kit server, in full

Week 4's experiments run against this supplied Go program. You are not expected to write Go yet — GO101 owns the language; read this as a specification of behaviours, one endpoint per experiment. It logs every request with the validation headers it received, which several labs use as evidence.

```go
// Command fieldkit is the instrumented local HTTP server supplied with
// GO102 (Backend Engineering Foundations). Learners never modify it; they
// interrogate it with curl, nc and a browser while learning how HTTP works.
//
// Run:
//
//	go run . -addr 127.0.0.1:8080
//	go run . -addr 127.0.0.1:8443 -tls-cert cert.pem -tls-key key.pem
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

var hits atomic.Int64

func logReq(r *http.Request, note string) {
	log.Printf("%s %s %s if-none-match=%q if-modified-since=%q -> %s",
		r.Proto, r.Method, r.URL.RequestURI(),
		r.Header.Get("If-None-Match"), r.Header.Get("If-Modified-Since"), note)
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	cert := flag.String("tls-cert", "", "TLS certificate file (PEM); enables HTTPS + HTTP/2")
	key := flag.String("tls-key", "", "TLS key file (PEM)")
	flag.Parse()

	mux := http.NewServeMux()

	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		logReq(r, "200 text")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "hello from fieldkit")
	})

	mux.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
		logReq(r, "200 json")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"message":"hello from fieldkit","course":"GO102"}`)
	})

	// /greet negotiates: JSON or plain text depending on Accept,
	// 406 for anything else. The content-negotiation demonstrator.
	mux.HandleFunc("/greet", func(w http.ResponseWriter, r *http.Request) {
		switch accept := r.Header.Get("Accept"); {
		case accept == "" || accept == "*/*" || accept == "application/json":
			logReq(r, "200 json")
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{"greeting":"hello"}`)
		case accept == "text/plain":
			logReq(r, "200 text")
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprintln(w, "hello")
		default:
			logReq(r, "406")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotAcceptable)
			fmt.Fprintf(w, "{\"error\":\"no representation for Accept: %s\"}\n", accept)
		}
	})

	// /echo reports exactly what the server received: method, path,
	// protocol, headers and body. The mirror for raw-HTTP experiments.
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		logReq(r, "200 echo")
		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"method":  r.Method,
			"path":    r.URL.Path,
			"query":   r.URL.RawQuery,
			"proto":   r.Proto,
			"headers": r.Header,
			"body":    string(body),
		})
	})

	// /status/N answers with status code N so learners can meet the whole
	// status-code working set on demand.
	mux.HandleFunc("/status/", func(w http.ResponseWriter, r *http.Request) {
		code, err := strconv.Atoi(r.URL.Path[len("/status/"):])
		if err != nil || code < 100 || code > 599 {
			http.Error(w, "want /status/<100-599>", http.StatusBadRequest)
			return
		}
		logReq(r, strconv.Itoa(code))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		fmt.Fprintf(w, "{\"status\":%d}\n", code)
	})

	mux.HandleFunc("/set-cookie", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:     "session",
			Value:    "learner-42",
			Path:     "/",
			MaxAge:   300,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		logReq(r, "200 + Set-Cookie")
		fmt.Fprintln(w, "cookie set")
	})

	mux.HandleFunc("/whoami", func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session")
		if err != nil {
			logReq(r, "200 anonymous")
			fmt.Fprintln(w, "anonymous (no session cookie received)")
			return
		}
		logReq(r, "200 known")
		fmt.Fprintf(w, "session cookie received: session=%s\n", c.Value)
	})

	// Cache regimes. The body carries a hit counter so a refetch is
	// visible; a cached response keeps the old counter.
	cacheBody := func(w http.ResponseWriter) {
		n := hits.Add(1)
		fmt.Fprintf(w, "fieldkit cache body, generated as hit #%d at %s\n",
			n, time.Now().Format("15:04:05"))
	}
	mux.HandleFunc("/cache-maxage", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=60")
		logReq(r, "200 max-age=60")
		cacheBody(w)
	})
	mux.HandleFunc("/cache-nostore", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		logReq(r, "200 no-store")
		cacheBody(w)
	})
	etagBody := []byte("fieldkit validator body: the quick brown fox\n")
	etag := fmt.Sprintf("\"%x\"", sha256.Sum256(etagBody))
	mux.HandleFunc("/cache-etag", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			logReq(r, "304 (etag matched)")
			w.WriteHeader(http.StatusNotModified)
			return
		}
		logReq(r, "200 (etag sent)")
		_, _ = w.Write(etagBody)
	})
	birth := time.Now().UTC().Truncate(time.Second)
	mux.HandleFunc("/cache-lastmod", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Last-Modified", birth.Format(http.TimeFormat))
		if ims := r.Header.Get("If-Modified-Since"); ims != "" {
			if t, err := http.ParseTime(ims); err == nil && !birth.After(t) {
				logReq(r, "304 (not modified since)")
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
		logReq(r, "200 (last-modified sent)")
		_, _ = w.Write(etagBody)
	})

	// /slow?ms=800 delays its answer, for timing breakdowns.
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		ms, _ := strconv.Atoi(r.URL.Query().Get("ms"))
		if ms < 0 || ms > 10000 {
			ms = 800
		}
		time.Sleep(time.Duration(ms) * time.Millisecond)
		logReq(r, fmt.Sprintf("200 after %dms", ms))
		fmt.Fprintf(w, "slow answer after %d ms\n", ms)
	})

	// /assets serves a page pulling 12 small assets: the multiplexing demo.
	mux.HandleFunc("/assets", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintln(w, "<!doctype html><title>fieldkit assets</title>")
		for i := 1; i <= 12; i++ {
			fmt.Fprintf(w, "<script src=\"/asset/%d\"></script>\n", i)
		}
	})
	mux.HandleFunc("/asset/", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		fmt.Fprintf(w, "// fieldkit asset %s\n", r.URL.Path)
	})

	srv := &http.Server{Addr: *addr, Handler: mux}
	if *cert != "" {
		log.Printf("fieldkit listening on https://%s (TLS; HTTP/2 on by default)", *addr)
		log.Fatal(srv.ListenAndServeTLS(*cert, *key))
	}
	log.Printf("fieldkit listening on http://%s", *addr)
	log.Fatal(srv.ListenAndServe())
}
```

(The pack prints the server's `go.mod` for completeness: `module codecheck/fieldkit`, `go 1.27`. Start it with `go run . -addr 127.0.0.1:18080` from its directory.)

### Worked examples

#### Worked example 19.1 — The mirror: what the server actually received

`/echo` returns the request as the server parsed it. A hand-built PUT:

```sh
$ curl -s -X PUT -H 'Content-Type: application/json' -d '{"title":"write pack"}' http://127.0.0.1:18080/echo
```

```json
{
  "body": "{\"title\":\"write pack\"}",
  "headers": {
    "Accept": ["*/*"],
    "Content-Length": ["22"],
    "Content-Type": ["application/json"],
    "User-Agent": ["curl/8.5.0"]
  },
  "method": "PUT",
  "path": "/echo",
  "proto": "HTTP/1.1",
  "query": ""
}
```

Every header curl added **for** you is visible: `Accept: */*` by default, its own `User-Agent`, the computed `Content-Length` (22 — count the JSON body's bytes and check). Nothing about an HTTP request is implicit once you have a mirror; use `/echo` whenever a client library's behaviour is in doubt.

#### Worked example 19.2 — The status drill

The `/status/N` endpoint answers any code, turning the working set from a table into a reflex:

```sh
$ for c in 200 201 204 301 400 404 405 409 422 429 500 503; do
    printf '%s -> %s\n' "$c" "$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:18080/status/$c)"
  done
200 -> 200
201 -> 201
204 -> 204
301 -> 301
400 -> 400
404 -> 404
405 -> 405
409 -> 409
422 -> 422
429 -> 429
500 -> 500
503 -> 503
```

Trivial as mechanics — deliberately: the drill's real content is the tribunal in the lab, where each code must be **assigned to a scenario and defended**, because retrieval is not the skill; judgement is.

### Guided lab

+ **Raw HTTP by hand (L19).** With the server running, open a connection and type a request yourself:
  ```sh
  $ nc 127.0.0.1 18080
  GET /hello HTTP/1.1
  Host: localhost

  ```
  (The blank line is yours to type — the server waits for it.) You should receive exactly the response printed in the theory section. Then repeat with a POST to `/echo` including a correct `Content-Length` (count your body's bytes by hand; a wrong count hangs or truncates the exchange — experience that framing failure once, here, safely).
  

> ***Guided lab.***
>
> Your transcript shows a hand-typed request and the byte-level response; your POST's body arrived intact in the echo because your Content-Length was exact.


+ **Method sweep.** Against `/echo`, send GET, POST, PUT, PATCH, DELETE (curl `-X`), and note from the mirror how curl's defaults change (body, Content-Type, Content-Length) per method. Then send a GET **with** a body and observe what the server reports — legal to transmit, semantically undefined, ignored by the endpoint: the contract table's footnote in action.

+ **The tribunal (L19).** Twelve scenarios; assign and defend a code for each in `http-anatomy.md`: (1) login with a wrong password; (2) a valid token asking for another user's document; (3) creating a task with a missing title; (4) creating a task whose ID already exists; (5) deleting a task, successfully, second time; (6) a JSON body that is not JSON at all; (7) 200 requests in a minute from one client under a 100/min limit; (8) the database is down and the request was well-formed; (9) a moved endpoint, permanently; (10) a search that found nothing; (11) a file upload of a disallowed type; (12) the service is deploying and asks clients to retry in 30 seconds.
  

> ***Guided lab.***
>
> Each answer names a code and a one-line defence citing the contract (safety, accountability class, or convention) — answers keyed in the appendices; agreement matters less than the quality of the argument where the spec allows two.


+ **Annotate (deliverable).** `http-anatomy.md` collects: the raw GET transcript with each line labelled; the POST echo with the framing fields marked; the tribunal answers.

### Practice exercises

+ **(core)** A teammate's API returns 200 for "user not found", 200 for "invalid input", and 500 for "wrong password". Rewrite their status policy as a table, and write the paragraph you would put in the PR explaining the cache/monitor/retry consequences of the old behaviour.
+ **(core)** Is `DELETE` on `/tasks/42` followed by `GET /tasks/42` returning 404 consistent with DELETE's idempotency? Is a second `DELETE` returning 404 also consistent? Argue both from the definition (effect vs response).
+ **(core)** An API needs "create-or-replace a task with a client-chosen ID". Choose PUT or POST and defend the choice in terms of idempotency and retry behaviour under a flaky network (Chapter 15's mid-transfer kill is your scenario).
+ **(stretch)** Capture a HEAD and a GET against `/hello` and diff the outputs: what exactly is absent, what must be identical, and what is `Content-Length` claiming in the HEAD response?
+ **(stretch)** The reason phrases are folklore — prove it: use `/status/418` and inspect what curl reports; then find where 418 comes from and why its persistence in culture matters to the "codes are the contract" argument (bodies/phrases evolve, numbers do not).

### Common errors and pitfalls

- **200-with-error.** Covered in theory because it is everywhere: the status is the contract that caches, monitors and retry logic read. An error under 200 is a lie told to machinery.
- **401 vs 403 swaps.** 401 = "who are you?" (authentication absent/failed); 403 = "I know who you are; no." Returning 404 for forbidden resources is a **deliberate** third option (existence hiding) — choose it knowingly.
- **POST for everything.** A "POST /deleteTask" API throws away idempotency promises, cacheability and every intermediary's assumptions. Verbs in URLs are a smell that the method contracts were not consulted.
- **Body framing slips by hand.** A `Content-Length` short by one truncates silently; long by one hangs the server waiting for a byte that is actually the next request's start. `nc` sessions teach respect for the count.
- **Trusting the reason phrase or the body for logic.** Clients must branch on the numeric code (and documented headers); bodies are for humans and details. APIs that require parsing prose to detect errors have moved the contract somewhere unversioned.

### Session summary

HTTP/1.1 is lines of text on a stream: request line, headers, blank line, body — answered by a status line, headers, blank line, body. Methods are contracts defined by safety and idempotency, not verbs of convenience; status codes are the machine-readable verdict, in classes of accountability, with a working set you can now assign and defend. The field-kit server gives you a mirror, a status vending machine and a patient victim for hand-typed requests — Week 4's bench is built.


> ***Key points.***
>
> 
> - Framing: start line, headers, empty line, body of exactly Content-Length bytes. Host is mandatory; the fragment never travels.
> - Safe = read-only. Idempotent = same effect when repeated. POST is neither; PUT/DELETE are idempotent; GET/HEAD/OPTIONS are safe.
> - Classes: 2xx did it, 3xx elsewhere/unchanged, 4xx your fault, 5xx ours. 401 = unauthenticated; 403 = unauthorised.
> - 200-with-error is a contract violation: caches store it, monitors sleep through it, retries skip it.
> 


### Recommended videos

- **HTTP Requests and Responses Explained in 5 Minutes** — WebZoneCode (≈5 min). https://www.youtube.com/watch?v=vPpWgK2LqDI — The whole video maps to this chapter: request anatomy at 00:35, methods at 01:18, status codes at 02:45.
- **HTTP/HTTPS Deep Dive** — Dargslan (duration not stated on the video page). https://www.youtube.com/watch?v=CIacr-Kwddk — The request/response slides as a visual second pass; also the source for Session 21's caching sections.
