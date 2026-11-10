## Chapter 20 — Headers, cookies and content negotiation

### Objectives and time budget

**Session 20 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature labs L20, L21.**

By the end of this session you can:

- explain header mechanics — case-insensitive names, repeated headers, the request/response split — and navigate the working families: content, negotiation, identification, control;
- explain content negotiation end-to-end: `Accept` and its siblings, media types, quality values, and the 406 verdict;
- explain how cookies bolt state onto stateless HTTP: `Set-Cookie` in, `Cookie` out, and the attributes (`Path`, `Domain`, expiry/`Max-Age`, `HttpOnly`, `Secure`, `SameSite`) with their security meanings;
- manage cookies by hand with curl cookie jars, watching state appear, persist and expire;
- explain CORS at the header level: origins, the same-origin policy, simple vs preflighted requests, and what the browser enforces that curl never will.

**Deliverable:** `headers-field-guide.md` — twenty headers you now own, each with a captured real example and a one-line "why a backend developer cares".

### Theory

#### Headers: the metadata system

A header is a `Name: value` line. Mechanics first, because they bite: names are **case-insensitive** (`content-type`, `Content-Type`, `CONTENT-TYPE` are one header — HTTP/2, Session 22, exploits this by lower-casing everything); a header may legitimately appear **multiple times** (recipients combine or treat as a list — the `/echo` mirror shows values as arrays for this reason); whitespace around the value is trimmed; and either side may add headers — proxies add their own, which is why debugging reads the **server's** view (the mirror) rather than trusting what the client believes it sent.

The working families:


| **Content** | `Content-Type` (the body's media type, e.g. `application/json`), `Content-Length`, `Content-Encoding` (a compression coding applied to the body — gzip in transit). These describe **the bytes attached**. |
| --- | --- |
| **Negotiation** | `Accept`, `Accept-Language`, `Accept-Encoding` — the client's preferences among representations the server may hold. Below. |
| **Identification** | `User-Agent` (client's self-description — a hint, often a lie, never an authorisation), `Authorization` (credentials on the wire: `Bearer …`, `Basic …`. The **mechanics** live here; token and session **design** is GO202's), `Cookie` (below). |
| **Control** | `Host` (Chapter 19: which virtual site), `Connection` (hop-by-hop wishes — `keep-alive`, `close`), `Referer` (the page that led here — spelled with one `r` by historical accident, standardised forever), cache directives (Session 21), and the conditional family. |


#### Content negotiation

One URL can name a **resource**; the bytes returned are a **representation** of it — as JSON or text or HTML, in English or Welsh, compressed or not. Negotiation is the client stating preferences and the server choosing: `Accept: text/plain` asks for text; quality values rank (`Accept: text/html, application/json;q=0.9` — HTML preferred, JSON acceptable); `*/*` accepts anything. The server answers with the representation and labels it (`Content-Type`, and `Vary: Accept` to warn caches — Session 21 — that the choice was negotiated). If nothing the server holds matches, the honest answer is `406 Not Acceptable`. APIs in this programme negotiate mainly on `Content-Type`/`Accept` for format; the mechanism generalises, and browsers negotiate constantly on your behalf.

#### Cookies: state, bolted on

HTTP is stateless: each request is complete and forgetful (Chapter 13's model). Applications need memory — above all, **who you are** across requests. Cookies are the standard bolt-on:

+ The server, in any response, may send `Set-Cookie: name=value; attributes…`. The client (browser, or curl with a jar) stores it.
+ On later requests to matching hosts/paths, the client attaches `Cookie: name=value` automatically. The server reads identity/state from it.

Our lab's endpoint sets exactly this (from its source, Chapter 19 — capture pipelines redact cookie values in this pack's tooling, so the header is quoted from the code that emits it; the round trip itself is captured below):

```
Set-Cookie: session=learner-42; Path=/; Max-Age=300; HttpOnly; SameSite=Lax
```

Attribute by attribute — the security content of this chapter:


| `Path` / `Domain` | Where the cookie goes back to: this path subtree / this host (and subdomains, if set). Scoping limits leakage. |
| --- | --- |
| `Expires` / `Max-Age` | Lifetime. Absent both: a **session cookie**, deleted when the browser closes. `Max-Age=300` here: five minutes, after which the client silently stops sending it — state with a self-destruct. |
| `HttpOnly` | JavaScript may not read the cookie (`document.cookie` is refused). Blunts cross-site scripting theft of session tokens. The jar file below records it as the `#HttpOnly_` prefix. |
| `Secure` | Send only over HTTPS. A session cookie without it can leak over any stray HTTP request to the host. |
| `SameSite` | `Lax` (default-ish: withheld on cross-site POSTs), `Strict` (withheld on all cross-site requests), `None` (sent everywhere; requires `Secure`). The browser's main CSRF brake: a forged cross-site form post arrives **without** your cookies, so the server sees an anonymous request and refuses. |


Understand the shape of the thing: the cookie is a **bearer token the browser presents automatically**. Whoever holds it, the server believes. That is why `HttpOnly`/`Secure`/`SameSite` exist, why session IDs must be unguessable, and why GO202 will treat session design as a security topic proper.

#### CORS: the browser's fence, at header level

Browsers enforce the **same-origin policy**: a script from origin A (scheme + host + port) may not **read** responses from origin B unless B permits it. **CORS** is the permission protocol, expressed in headers: the browser marks cross-origin requests with `Origin: <A>`; the server may answer `Access-Control-Allow-Origin: <A>` (or `*`) to authorise reading. Requests that are not "simple" (custom headers, non-simple methods or content types) trigger a **preflight**: an automatic `OPTIONS` request asking permission for the actual request's method and headers, answered with `Access-Control-Allow-Methods`/`-Headers` and a cacheable verdict (`Access-Control-Max-Age`).

Two facts keep this sane. First, the **server still receives and processes** non-preflighted cross-origin requests — CORS governs whether the **script may read the response**, which is why "it worked in curl but failed in the browser" (this session's video, 11:50) is the expected report: curl is not a browser and enforces nothing. Second, CORS is not authentication: it protects users' browsers from confused-deputy reading; it does not protect your API from non-browser clients. Both halves return in GO202; here you need the wire mechanics cold.

### Worked examples

#### Worked example 20.1 — The cookie round trip

```sh
$ curl -s http://127.0.0.1:18080/whoami
anonymous (no session cookie received)
$ curl -s -c jar.txt http://127.0.0.1:18080/set-cookie
cookie set
$ cat jar.txt
# Netscape HTTP Cookie File
#HttpOnly_127.0.0.1	FALSE	/	FALSE	1794260628	session	learner-42
$ curl -s -b jar.txt http://127.0.0.1:18080/whoami
session cookie received: session=learner-42
```

`-c` writes the jar (cookies received), `-b` reads it (cookies sent). The jar line is a fossil record of the attributes: the `#HttpOnly_` prefix on the host, path `/`, an expiry epoch (the capture instant plus `Max-Age=300`), name, value. Note the state machine across three requests: the server knew nothing, issued a token, and recognised its return — memory manufactured from two headers, exactly as theorised. Wait five minutes and repeat the last command: the jar's expired entry is no longer sent, and you are anonymous again. State expired on schedule, client-side, without the server being consulted.

#### Worked example 20.2 — The negotiation matrix

Against `/greet`, varying only `Accept`:

```
(no Accept header)  → 200, Content-Type: application/json, {"greeting":"hello"}
Accept: text/plain  → 200, Content-Type: text/plain,       hello
Accept: application/xml → 406 Not Acceptable, {"error":"no representation for Accept: application/xml"}
```

Same URL, same resource, three outcomes driven by one request header — including the honest refusal. (curl sends `Accept: */*` by default; the "no Accept" row above was produced with `-H 'Accept:'` to remove it, and the endpoint treats absence as JSON.) Browsers, APIs and crawlers differ essentially in what they put in this header and whether they handle 406 with grace.

### Guided lab

+ **Header census.** `curl -sI` (HEAD) and `curl -sv` against the local server and one public site; list every header you meet into `headers-field-guide.md` with its family. Target: twenty entries by session's end, each with the captured line as evidence.
  

> ***Guided lab.***
>
> Each entry: header name, one real captured line containing it, one sentence of "why a backend developer cares", written by you — not copied definitions.


+ **Cookie replay by hand (L20).** Repeat Worked example 20.1, then go manual: extract the cookie from the jar and send it with an explicit `-H 'Cookie: session=learner-42'`, jar-free. Tamper with the value and observe the endpoint's verdict (it echoes any value — note, in the guide, why a real session system must not: the value must be an unguessable, server-verifiable token). Delete the jar and confirm anonymity returns.

+ **Expiry and scope.** Set the cookie; poll `/whoami` at intervals until expiry (300 s); record the transition. Predict first: does the **server** know you expired? (No — expiry is client-side bookkeeping; write the implication for logout design in the guide.)

+ **Preflight, observed (L21).** In a browser's dev tools (Network tab), load the instructor's demo page that fetches the local API cross-origin with a custom header; capture the automatic `OPTIONS` preflight and the actual request; record the CORS response headers the server (configured for the demo) returns, and what changes when they are removed. No browser available? The headers can be replayed with curl (`-H 'Origin: …' -X OPTIONS …`) — but record honestly which route you took: curl shows the **conversation**, only the browser shows the **enforcement**.
  

> ***Guided lab.***
>
> guide contains the preflight transcript (or its curl replay, labelled), the four enforcement-relevant headers named, and a two-sentence answer to: "the API worked in curl and Postman all week — why did it fail the day the frontend called it?"


### Practice exercises

+ **(core)** A session cookie is set without `Secure`, `HttpOnly` or `SameSite`. For each missing attribute, write the concrete attack or accident it invites, naming the mechanism (not just "insecure").
+ **(core)** An API returns `Content-Type: text/html` for its JSON error pages "because the framework defaults to it". List two downstream consumers this misleads (think negotiation, and Chapter 19's contract argument), and the fix.
+ **(core)** Explain, to a frontend colleague, why their cross-origin `fetch` receives an opaque network error while the server logs show a perfectly good 200 — and why the fix belongs in the server's response headers, not in their code or yours-to-disable.
+ **(stretch)** `Vary` research: why must a negotiated response carry `Vary: Accept`, and what goes wrong in a shared cache without it? (Session 21 will cash this in; write the prediction now and check it there.)
+ **(stretch)** Cookie prefixes: look up `__Host-` and `__Secure-` cookie name prefixes and state which attribute mistakes they make **impossible** rather than merely discouraged. Why is "impossible" a stronger design tool than "documented"?

### Common errors and pitfalls

- **Treating headers as decoration.** A missing `Content-Type` makes clients guess (and browsers sniff — a security hole class of its own). An absent `Content-Length` changes framing (Chapter 19). Headers **are** the protocol's control plane.
- **Case-matching header names in your own scripts.** `grep '^content-type:'` misses `Content-Type:`. Match case-insensitively, always, when analysing captures.
- *Confusing `Set-Cookie` direction.** Servers **set**, clients **send*: `Set-Cookie` appears in responses, `Cookie` in requests. Two cookies are two `Set-Cookie` lines or one comma-joined `Cookie` line — another echo-mirror reading skill.
- **"CORS error" read as "server broken".** The server usually answered fine; the browser withheld the response from the script. The fix is server headers (`Access-Control-Allow-Origin` scoped to real origins — `*` with credentials is both forbidden and a smell), not disabling browser security.
- **Sessions in the cookie itself.** Storing user data (not just an ID) in a cookie value invites tampering — the client holds it. The lab endpoint echoes any value; production session cookies carry an opaque, server-side-referenced or signed token, designed in GO202.

### Session summary

Headers are HTTP's metadata system: case-insensitive, repeatable, and organised in families — content, negotiation, identification, control. Negotiation lets one resource have many representations, with 406 as the honest refusal. Cookies manufacture state on a stateless protocol: a server-issued bearer token, scoped and timed by attributes that are mostly security controls. CORS is the browser's same-origin fence with a header-based gate — invisible to curl, decisive for frontends.


> ***Key points.***
>
> 
> - Names are case-insensitive; headers repeat; read the server's view (the mirror) when in doubt.
> - `Accept` proposes, `Content-Type` disposes; 406 is an answer, not an error in your client.
> - Cookie = bearer token the browser replays automatically. `HttpOnly` (no JS), `Secure` (HTTPS only), `SameSite` (cross-site brake), `Max-Age` (its lifetime).
> - CORS gates **reading** in browsers only: preflight asks, `Access-Control-Allow-*` permits. Curl's success proves nothing about the browser.
> 


### Recommended videos

- **Why CORS Errors Happen, How Cookies Work, and Why HTTPS Matters | API Fundamentals** — Topictrick (≈19 min). https://www.youtube.com/watch?v=IzINw8BTCFI — Cookies and sessions at 03:57–05:46; same-origin policy and preflight at 06:33–11:50; and at 11:50, "why curl works but the browser shows a CORS error" — this chapter's signature confusion, resolved on screen.
