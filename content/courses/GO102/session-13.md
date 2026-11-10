## Chapter 13 — How the web works, end to end

### Objectives and time budget

**Session 13 of 24 · 2 hours (≈45 minutes theory, ≈75 minutes lab). Signature lab L13.**

By the end of this session you can:

- narrate, without gaps, everything that happens between typing a URL and receiving a response — the **journey map** every later Week 3–4 topic hangs on;
- name the actor responsible at each stage: application, resolver, network, server process;
- take a `curl -w` timing breakdown and attribute each phase (DNS, connect, TLS, time-to-first-byte, total) to a stage of the journey;
- use `curl -v` to watch connection setup and the HTTP exchange in one transcript;
- state what "the network is slow" can concretely mean at each hop, and refuse to say it unqualified.

**Deliverable:** `request-journey.md` — your annotated end-to-end diagram with measured timings attached. It is the seed of the course project's Part C report (Session 24).

### Theory

#### The journey map

One request, nine stages. Every session for the next two weeks is a magnifying glass held over one row of this table.


| **No.** | **Stage** | **What happens, and who owns it** |
| --- | --- | --- |
| 1 | URL parsed | The client splits the URL into scheme, host, port (implied by scheme: 443/80), path and query. Application's job. |
| 2 | Name resolved | DNS turns the host name into an IP address, through caches and, if needed, a hierarchy of servers. Session 16. |
| 3 | Route chosen | The OS decides which interface and gateway the packets take, from its routing table. Session 14. |
| 4 | TCP connected | A three-way handshake establishes a byte-stream connection to (IP, port). Session 15. |
| 5 | TLS negotiated | For HTTPS: keys exchanged, certificate verified, encrypted channel established over the TCP connection. Session 17. |
| 6 | Request sent | The HTTP request — method, path, headers, body — crosses as bytes. Week 4. |
| 7 | Server works | A listening process accepts, routes, computes, queries its data, and composes the response. GO106's home; today, observed. |
| 8 | Response returns | Status line, headers, body stream back, possibly over the same connection for further requests. |
| 9 | Client processes | Browser renders / program parses (JSON: Session 23). Further requests for sub-resources repeat stages 2–8, usually over existing connections. |


Two organising ideas. **Layers:** each stage is provided by a layer that only talks to its neighbours — HTTP does not know what a packet is; TCP does not know what a URL is. When something fails, exactly one layer's contract broke, and debugging (Session 18) is the art of finding which. **Actors:** "the network" is not an actor. The browser, your OS resolver, your router, your ISP, authoritative DNS servers, a load balancer and the application server are — and "slow" or "broken" always belongs to one of them.

#### Where time goes

A request's total time decomposes additively: name lookup + connection setup + TLS setup + server thinking + transfer. The decomposition matters because the remedies are disjoint: a DNS problem is not fixed by a faster server; server thinking time is not fixed by a CDN in front of a healthy cache. `curl` reports the phases directly:


| `time_namelookup` | Until DNS resolution completed. |
| --- | --- |
| `time_connect` | Until the TCP handshake completed (so: DNS + one round trip, roughly). |
| `time_appconnect` | Until TLS finished (0 for plain HTTP). |
| `time_starttransfer` | **Time to first byte** (TTFB): until the first byte of the response arrived — server thinking dominates this phase. |
| `time_total` | The whole exchange, last byte included. |


The differences between consecutive timestamps are the phases: connect minus namelookup ≈ handshake round trip; TTFB minus appconnect ≈ server processing plus one trip; total minus TTFB ≈ transfer time, the phase bandwidth governs.

#### curl -v: the X-ray

`curl -v` narrates: resolution, connection target, TLS facts (Week 4 covers the HTTP headers it also prints; today, read only the connection lines, marked `*`, versus the message lines, marked `>` sent and `<` received). In the lab you will diff an HTTP transcript against an HTTPS one: the delta is exactly stages 5's existence — one reason the journey map is worth memorising as a **checklist of what must have happened**.

### Worked examples

Both examples run against the pack's local field-kit server (plain HTTP on `127.0.0.1:18080`), so every phase is measurable without internet noise. Times are real captures; yours will differ in the last digits and agree in structure.

#### Worked example 13.1 — A fast request, dissected

```sh
$ curl -s -o /dev/null -w 'dns=%{time_namelookup}s connect=%{time_connect}s ttfb=%{time_starttransfer}s total=%{time_total}s\n' http://127.0.0.1:18080/hello
dns=0.000034s connect=0.013758s ttfb=0.019854s total=0.019934s
```

Read it against the journey map. DNS: 34 microseconds — no lookup happened at all; `127.0.0.1` is already an address (stage 2 collapses when the URL contains an IP). Connect: ~14 ms to complete the handshake on this (shared, loaded) machine — on an idle laptop loopback is faster; the shape is the lesson. TTFB at 19.9 ms: the server "thought" for roughly 6 ms after the handshake. Total ≈ TTFB: the body is tiny, so transfer is unmeasurable. Each phase accounted for; nothing left to blame on "the network".

#### Worked example 13.2 — A slow request: the server is the delay

The server's `/slow?ms=600` endpoint sleeps 600 ms before answering:

```sh
$ curl -s -o /dev/null -w 'dns=%{time_namelookup}s connect=%{time_connect}s tls=%{time_appconnect}s ttfb=%{time_starttransfer}s total=%{time_total}s\n' 'http://127.0.0.1:18080/slow?ms=600'
dns=0.000056s connect=0.000214s tls=0.000000s ttfb=0.610310s total=0.610407s
```

Everything before TTFB costs 0.2 ms **in total**; TTFB is 610 ms. The diagnosis writes itself: stages 2–6 are healthy; stage 7 owns 99.97% of the user's wait. `tls=0.000000` also confirms on sight that this exchange had no TLS stage (plain HTTP) — the timing format reports the journey's **absences** as faithfully as its phases. When a user reports "the API is slow", this 30-second experiment is how you find out which stage they mean.

### Guided lab

+ **Trace a public request.** Run the timing format against one HTTPS site of your choosing. (On restricted networks a proxy may interpose — if your `connect` target mentions a proxy address, that is real information about your network path; record it, and compare with a neighbour's trace.) Identify all five numbers and the four derived phases in `request-journey.md`.
  

> ***Guided lab.***
>
> You can point at each of your five numbers and say which journey stages it covers, without notes.


+ **HTTP vs HTTPS, diffed.** Run `curl -v` against a plain-HTTP endpoint and an HTTPS endpoint (a public pair, or the field-kit server's HTTP and TLS ports if your network blocks direct tests). Save both transcripts; in `request-journey.md`, quote the three lines that exist **only** in the HTTPS trace (certificate/connection facts — Session 17 will teach you to read them fully).

+ **Draw the map.** Produce the journey diagram for **your** traced request: boxes for each actor you can name (your machine, resolver, gateway, the server), arrows numbered by stage, and your measured phase times written on the arrows they belong to. Unknown actors are drawn as labelled unknowns ("CDN? load balancer? — not observable from here") — an honest unknown is a finding, not a gap.

+ **Break a stage on purpose.** Against the local server, produce a request that fails at stage 2 (an unresolvable name — your machine's behaviour may vary with its resolver setup; record what yours actually does), one at stage 4 (a port nothing listens on), and one that succeeds through stage 6 but fails at 7's contract (a 404). Record the three different error surfaces; Session 18 will systematise exactly this.


> ***Guided lab.***
>
> request-journey.md contains: the diagram, one public HTTPS timing set with phases derived, the HTTP/HTTPS transcript delta, and three staged-failure observations. This document is assessed again in Session 24 — write it like it matters, because it does.


### Practice exercises

+ **(core)** For your public trace, compute and record: handshake time (connect − namelookup), TLS time (appconnect − connect), server time (TTFB − appconnect), transfer time (total − TTFB). Which phase would a **faster server CPU** improve? A **closer server**? A **cache** (Session 21 preview — argue from the map, not from caching knowledge)?
+ **(core)** A monitoring dashboard shows TTFB spiking every day at 09:00 while connect times stay flat. Using the journey map, list three hypotheses that fit and one observation that would separate each pair.
+ **(core)** "The page makes 71 requests." Explain, from stage 9, why most of those requests skip stage 4 and 5 — and what mechanism (named on sight in Week 4) makes that possible. What cost does the **first** request pay that the others do not?
+ **(stretch)** Run the same URL twice in a row with timings, then again in a fresh `curl` with `--no-keepalive`-style separation. Which phases change between run 1 and run 2, and which caches (name at least two stages' worth) explain it?
+ **(stretch)** Estimate the round-trip budget: for a brand-new HTTPS connection to a server 80 ms away (network RTT), use the handshake structure from Sessions 15/17 (as previewed in this chapter's video) to predict TTFB's floor for a zero-work server. Compare with a measurement if your network allows.

### Common errors and pitfalls

- **Quoting the total, diagnosing nothing.** "It takes 2 seconds" is a symptom, not a finding. The phase decomposition is the finding; never report a total without it.
- **Blaming DNS by default.** DNS is the most-accused and (after caching) rarely the slowest phase. Measure first: `time_namelookup` settles the argument in milliseconds.
- **Confusing TTFB with total.** A fast TTFB with a slow total is a **transfer** problem (large body, thin bandwidth); a slow TTFB is a **server/queueing** problem. The remedies do not overlap.
- **Testing from one vantage point.** Your laptop's path is one path: proxy, cache and route included. A result "from here" is evidence about here; Session 18's method starts by reproducing from the **affected** vantage point.
- *Reading `curl -v` as noise.* The `*`/`>`/`<` discipline turns it into three labelled channels — connection facts, bytes sent, bytes received. Every Week 4 chapter assumes you can read it.

### Session summary

A web request is nine stages across a handful of actors, decomposable in time with five `curl` numbers. Layers mean each failure has exactly one home; phases mean each slowness has exactly one address. From here the course zooms in: addressing and layers (14), the connection itself (15), names (16), encryption (17) — and then, in Session 18, you debug all of it under pressure.


> ***Key points.***
>
> 
> - The journey: parse → resolve → route → connect → TLS → request → server work → response → process. Every later session is one row, magnified.
> - Five numbers: namelookup, connect, appconnect, starttransfer (TTFB), total. Differences are the phases; report phases, never a bare total.
> - "The network is slow" is not a diagnosis. Name the stage, name the actor.
> 


### Recommended videos

- **Networking Will Finally Make Sense After This** — Cloud Explainers (≈12 min). https://www.youtube.com/watch?v=cJp3jGulgiM — One request followed end to end; the DNS (4:25), NAT (5:03) and layers (10:33) sections map directly onto this chapter's journey map.
