## Chapter 22 — HTTP versions: 1.1, 2 and 3

### Objectives and time budget

**Session 22 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L23.**

By the end of this session you can:

- explain HTTP/1.1's transport model — text, one outstanding request per connection in practice, keep-alive — and why head-of-line blocking at the HTTP layer produced the browser's parallel-connection workaround;
- explain HTTP/2's answers: binary framing, multiplexed streams over one connection, HPACK header compression, and stream prioritisation — and why it runs over TLS in practice;
- explain what HTTP/2 does **not** fix (TCP's head-of-line blocking) and how HTTP/3/QUIC removes it: UDP substrate, per-stream loss isolation, connection migration, integrated TLS 1.3;
- describe version negotiation (ALPN inside the TLS handshake; h2c and prior-knowledge as the cleartext exceptions) and graceful degradation;
- measure the difference yourself: the same assets over 1.1 and 2, sequentially and in parallel, and read negotiated versions in tooling;
- argue the Session 22 question from evidence: for a new JSON API, how much does the version choice matter?

**Deliverable:** `http-versions.md` — your measured comparison table plus the decision paragraph.

### Theory

#### HTTP/1.1: one conversation at a time

HTTP/1.1 (the protocol of Chapters 19–21) is textual and strictly request/response **serialised per connection**: a client sends a request, waits for the complete response, then may send the next on the same connection (**keep-alive** — the default, avoiding repeated handshakes). **Pipelining** — sending several requests without waiting — was specified and failed in practice (a slow first response still blocks all behind it, and broken intermediaries mangled it): **head-of-line blocking** at the HTTP layer. Browsers' workaround became the era's architecture: open ~6 connections per host and parallelise across them, while developers bundled and sprited assets and sharded content across hostnames to multiply the connection budget. All of that was compensation for one fact: a connection could only think about one request at a time.

Server push's ancestor, caching, cookies, methods, status codes — everything from Sessions 19–21 — is **semantics**, and semantics do not change across versions. What changes is the **transport behaviour**: how the same messages ride the wire. Hold that separation firmly (misconception 14): HTTP/2 is not a new API you program against; your Go handlers in GO106 will neither know nor care which version delivered the request.

#### HTTP/2: many streams, one connection

HTTP/2 replaces the text format with **binary framing**: every message is chopped into typed frames (HEADERS, DATA, and control frames) tagged with a **stream identifier**. Many streams interleave frames over the **single** connection — true multiplexing: a slow response no longer blocks others at the HTTP layer; the browser's six connections collapse to one. Headers, being repetitive (Session 20's census showed how much of a request is boilerplate), are compressed with **HPACK** — a shared dictionary plus Huffman coding, so the tenth request's headers cost a few bytes of references. Streams can be prioritised and flow-controlled independently.

Deployment facts: the specification permits cleartext HTTP/2 (h2c), but every major browser implements HTTP/2 only over TLS — so in practice HTTP/2 arrives via **ALPN**, the TLS extension from Chapter 17 (`curl offers h2,http/1.1`; the server picks). One nuance lingers: HTTP/2 abolished HTTP-layer head-of-line blocking but still runs over **one TCP stream** — and Session 15's rule applies underneath: a single lost packet stalls delivery of **all** streams until retransmission, because TCP presents one ordered stream. On lossy networks, one HTTP/2 connection can underperform several HTTP/1.1 connections. That residual defect is HTTP/3's reason to exist.

**Server push** — the server sending resources before being asked — was HTTP/2's fourth headline feature; in practice it fought the browser cache, wasted bandwidth, and was removed from browsers. It survives in this chapter as a cautionary exhibit: a transport feature whose model of the client was wrong.

#### HTTP/3 and QUIC: rebuilding the transport

QUIC is a transport protocol over UDP (Session 15's other citizen, chosen because UDP passes through middleboxes that ossified around TCP and because its userspace implementation can evolve without OS upgrades). HTTP/3 maps HTTP semantics onto QUIC streams:

- **Independent streams at the transport itself:** packet loss stalls only the stream(s) whose data was in it — head-of-line blocking is gone at both layers.
- **TLS 1.3 integrated:** the transport and cryptographic handshakes are one handshake (1 RTT; 0-RTT resumption exists, with replay caveats) — Session 15's stretch arithmetic, cashed.
- **Connection migration:** a QUIC connection is identified by a connection ID, not the four-tuple — a phone walking from Wi-Fi to mobile keeps its connections alive across an address change that would kill TCP's.
- **Header compression, again:** QPACK, HPACK's analogue adapted to independent streams.

Costs: UDP is blocked or throttled on some networks (fallback to HTTP/2 via ALPN/Alt-Svc is the designed behaviour, and "graceful degradation" is a real feature of the whole version system); CPU cost per byte is currently higher; and debugging tooling is younger. HTTP/3's position in 2026: the default for major properties and CDNs, an optimisation at the edge — while your origin API typically still speaks HTTP/1.1 or /2 to its load balancer. (This pack's sandbox curl has no HTTP/3 support, so this section is taught from the protocol design and the readings, not measured — the honest label, per this pack's convention; the measurements below are 1.1 vs 2, which the bench supports fully.)

### Worked examples

All measurements against the field-kit server's TLS endpoint (HTTP/2-capable) and its `/assets` rig: a page referencing 12 assets, each costing the server 50 ms of work.

#### Worked example 22.1 — Confirming the negotiated version

```sh
$ curl -s -o /dev/null -w '%{http_version}\n' --cacert ca.pem https://fieldkit.local:18443/hello
2
$ curl -s -o /dev/null -w '%{http_version}\n' --http1.1 --cacert ca.pem https://fieldkit.local:18443/hello
1.1
```

`%{http_version}` prints `2` when ALPN negotiated HTTP/2 — the same handshake transcript as Chapter 17's (`ALPN: curl offers h2,http/1.1`), with the server choosing. `--http1.1` pins the older version against the same endpoint for comparisons.

#### Worked example 22.2 — The measurement that teaches the caveat

Fetching the 12 assets **one at a time** (a fresh curl process per asset, sequentially):

```
HTTP/2:   real 1.632s
HTTP/1.1: real 1.590s
```

Statistically a tie — and **that is the correct result**, worth more than a rigged demo. Sequential one-shot requests cannot multiplex; each pays its own connection or reuse pattern, and the 50 ms server delay dominates (12 × 50 ms of server work plus per-request overheads ≈ 1.6 s either way). Version marketing that ignores the workload is how wrong conclusions get published. Now the parallel case — all 12 requested concurrently, as a browser loads a page (curl's `--parallel` against the same URLs):

```
HTTP/2:   real 0.302s   (one connection, twelve streams)
HTTP/1.1: real 0.685s   (twelve connections, one request each)
```

Multiplexing appears exactly where the theory said it would: under **concurrency**. HTTP/2's single connection interleaves the twelve 50 ms responses; HTTP/1.1 pays twelve connection setups (TCP + TLS handshakes each, on this TLS endpoint) and still parallelises by brute force. Note the honest middle: 1.1's workaround **works** — it is merely expensive in connections, handshakes and server state. The gap widens with asset count and latency, and narrows to nothing for a single API call — which is the bridge to the deliverable's decision paragraph.

### Guided lab

+ **Negotiation census.** Using browser dev tools (Protocol column) or curl against several real sites, record negotiated versions for five services you use. On restricted networks, record what your proxy path permits and label it as such. Note any `Alt-Svc` headers advertising `h3` — version **advertisement** for future visits.
  

> ***Guided lab.***
>
> Five services, five versions, each with the tool that evidenced it — no version claimed from a site's reputation.


+ **Reproduce the pair (L23).** Stand up the TLS field-kit server; run Worked example 22.2 both ways (sequential and parallel), three runs each, and tabulate medians in `http-versions.md`. If your numbers contradict the chapter's ordering, debug the **workload** before doubting the result: are connections being reused? Is the parallel flag actually parallel?

+ **Connection counting.** During the parallel runs, watch `ss -tan` (Session 15) filtered on the server's port: count ESTABLISHED connections under each version. Attach the two counts to the table — the connection count **is** the mechanism, photographed.

+ **The decision paragraph (deliverable).** "For a new JSON API in this programme, version choice matters / does not matter because…" — argue from your table: a JSON API's requests are typically few, sequential and programmatic; browsers loading asset-heavy pages are the multiplexing showcase. Address at least: who terminates HTTP/2/3 in a typical deployment (edge vs origin), what it costs to enable, and what you would measure on **your** API before caring.


> ***Guided lab.***
>
> http-versions.md holds a measured table (both workloads, medians, connection counts), the census, and a decision paragraph that cites the table at least twice.


### Practice exercises

+ **(core)** A page loads 40 small assets. Under HTTP/1.1 with 6 connections per host, roughly how many "rounds" of assets must complete? Under HTTP/2? State your assumptions (per-asset server time equal) and the general formula.
+ **(core)** Explain why HTTP/2 over a **lossy** link can lose to HTTP/1.1's six connections, naming the layer at fault. Which version removes the problem, and by what structural change?
+ **(core)** Your API gateway reports clients negotiating: 70% HTTP/1.1, 25% HTTP/2, 5% HTTP/3. A manager proposes dropping 1.1 support "to simplify". Write the two-paragraph engineering response.
+ **(stretch)** 0-RTT's replay caveat: why must only safe/idempotent requests (Chapter 19's vocabulary) be sent in 0-RTT data? Construct the attack in three sentences using a non-idempotent POST.
+ **(stretch)** HPACK's risk file: research why header compression required a purpose-built format rather than gzip (the CRIME attack is the key) and summarise in four sentences. Compression plus secrets plus attacker-controlled input is a recurring formula — note where else it could bite.

### Common errors and pitfalls

- **Benchmarking the demo, not the workload.** Worked example 22.2's tie is the canonical trap: sequential tests of a concurrency feature. Match the workload to the claim, or publish neither.
- **"HTTP/2 needs new code."** Semantics are identical; servers and clients negotiate transport beneath your handlers. The changes are deployment (TLS, ALPN, a capable endpoint), not programming model (misconception 14).
- **Assuming /2 always wins.** One TCP stream + packet loss = everyone's stall (theory). Version choice interacts with network quality; the measurements you trust are your own, on your paths.
- **Forgetting the fallback is a feature.** HTTP/3 blocked → /2; /2 refused → 1.1. The version **system** is designed for a heterogeneous internet; "we only support the newest" breaks the design's central promise.
- **Server push nostalgia.** It was removed for cause (cache conflicts, wasted bytes). If a design reaches for push, the modern answers are preload hints and 103 Early Hints — know the history before repeating it.

### Session summary

Versions change transport, not semantics. HTTP/1.1 serialises per connection and the world compensated with parallelism; HTTP/2 multiplexes many streams over one connection with compressed headers, inheriting TCP's loss coupling; HTTP/3/QUIC rebuilds the transport on UDP with independent streams, integrated TLS and migration. Negotiation (ALPN, advertisement, fallback) makes the three coexist. And the measurements discipline the story: multiplexing pays exactly under concurrency — a single API call will never notice, a 40-asset page cannot miss it.


> ***Key points.***
>
> 
> - Same semantics, new plumbing: methods, codes, headers and bodies are unchanged across 1.1, 2 and 3.
> - HTTP/2: binary frames, streams, HPACK, one connection. Its blind spot is TCP's: one loss stalls all streams.
> - HTTP/3/QUIC: UDP, per-stream loss isolation, 1-RTT integrated TLS, connection migration. Fallback is designed-in.
> - Measure under the real workload — sequential tests of multiplexing prove nothing.
> 


### Recommended videos

- **DNS, TLS and HTTP/3 Explained: What Happens When You Type a URL** — CodeFlow Daily (≈10 min). https://www.youtube.com/watch?v=GjWOqYPPB2c — Watch 4:40–7:05: HTTP/1.1 vs HTTP/2 multiplexing, head-of-line blocking, QUIC and HTTP/3 — the visual version of this chapter's argument. (Also used in Session 17, different sections.)
- **HTTP/3 - HTTP over QUIC is the next generation** — Daniel Stenberg (conference talk; watch the motivation and design sections). https://www.youtube.com/watch?v=idViw4anA6E — The curl author's primary-source account of why QUIC was needed and what HTTP/3 changes, from the engineer who had to implement it.
