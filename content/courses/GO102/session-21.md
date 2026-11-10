## Chapter 21 — Caching and conditional requests

### Objectives and time budget

**Session 21 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L22. Core EO3 support.**

By the end of this session you can:

- name where caches live (browser, shared proxy/CDN, and the server-side caches you will meet again in GO201) and what each is for;
- predict behaviour from `Cache-Control` alone: `max-age`, `no-cache`, `no-store`, `private` vs `public`, and the interactions between them;
- explain validators — `ETag`/`If-None-Match` and `Last-Modified`/`If-Modified-Since` — and narrate the conditional request and its 304 verdict step by step;
- measure the savings of a 304 exchange in bytes, and run a prediction round: given headers, forecast the second request's behaviour, then verify;
- state the danger cases: caching authenticated or personalised responses, and negotiated responses without `Vary`.

**Deliverable:** a caching experiment log — predictions vs outcomes for five header regimes, including one full annotated 304 transcript.

### Theory

#### Why caches, and where they sit

Every cache is a bet: that a stored response will be asked for again, soon enough, and will still be true. The bet pays in latency (Chapter 13's phases collapse — no connection, no server time), bandwidth and server load. It loses when the stored truth expires semantically before it expires administratively: the stale-answer incident, caching's original sin.

Caches live at three kinds of place. **Private** caches serve one user: the browser's (and an HTTP library's). **Shared** caches serve many: corporate proxies and CDNs — a CDN is a shared cache with geography, placed near users so the bet pays in round trips. **Server-side** caching (your application caching its own data or responses) shares this chapter's vocabulary but is a design topic of GO201's; today is the **protocol** level: what a server may **instruct** clients and intermediaries to do.

The instruction language is `Cache-Control`, sent on responses; the client's wishes can also appear on requests. The directives that decide real behaviour:


| `max-age=N` | The response is **fresh** for N seconds from its `Date`. Within freshness, a cache may serve it **without contacting the server at all** — no request, no log line, nothing. After N, it is stale and must be revalidated or refetched. |
| --- | --- |
| `no-cache` | **Not** "do not cache" (misconception 12, the one this chapter exists to kill): the cache **may store** the response but must **revalidate** before every reuse. Storage yes, trust no. |
| `no-store` | The actual prohibition: do not store any part of the request or response. The directive for credentials, tokens, personal data. |
| `private` / `public` | `private`: only the end user's private cache may store (shared caches must not — the personalised-content guard). `public`: shared caches may store even where they normally would not (e.g. responses to authorised requests). Default, for most GET responses, is cacheable-by-shared unless headers say otherwise — which is why the danger case below is a **default**, not an opt-in. |
| `must-revalidate` | Once stale, no serving without successful revalidation — forbids the "serve stale while the server is down" fallback that some caches otherwise apply. |


#### Validators and the conditional request

Freshness by clock (`max-age`) needs no server contact; **validation** is the cheap alternative when freshness has expired or was never granted. The server attaches a **validator** to the stored response; on reuse, the cache asks "has it changed?":

- *Strong validation — `ETag`.* An opaque version tag for the exact bytes (our server's is the quoted SHA-256 of the body — Session 5's checksum, as a version stamp). The cache revalidates with `If-None-Match: "<tag>"`. If the current version's tag still matches, the server answers `304 Not Modified` **with no body**; else `200` with the new body and tag.
- *Weak/time validation — `Last-Modified`.* The response's last-change timestamp; revalidation asks `If-Modified-Since: <that time>`. One-second granularity, clock-based, and semantically weaker (a resource can change twice within a second, or revert) — but free to produce, and adequate for static content.

The 304 exchange is the economic heart of caching: a full round trip (you cannot avoid the network latency of **asking**) but almost no bytes, and no server-side generation cost beyond the comparison. Against that, `max-age` freshness saves the round trip itself. Choosing between them — or layering both (fresh window, then cheap revalidation) — is the routine design decision this chapter teaches you to make on evidence.

#### Danger cases

- **Caching the personalised.** A response containing one user's data, stored by a shared cache and served to another user, is a confidentiality breach implemented by defaults. Defences are the headers: `private`, `no-store` for the truly sensitive, authentication-aware CDN configuration. When you see a "users saw each other's data" post-mortem, this paragraph is usually the plot.
- *Negotiation without `Vary`.* Session 20's stretch question, cashed: a cache that stored the JSON representation may serve it to a client that asked for text — unless the response carried `Vary: Accept`, instructing caches to key on the negotiated headers. Correctness of caching is a property of the **whole header set**, not of `Cache-Control` alone.
- **Caching errors and POSTs.** Error responses can be cacheable by the same rules (a cached 404 is a real phenomenon — and sometimes a useful one); POST responses are effectively uncacheable in practice. GO202 inherits both facts.

### Worked examples

All against the field-kit server's cache endpoints. Note the server's body for the freshness endpoints carries a generation counter ("hit \"): a refetch is **visible** in the body, which is how the experiments below distinguish "served from cache" from "generated again".

#### Worked example 21.1 — The ETag exchange, full transcript

First fetch:

```
HTTP/1.1 200 OK
Cache-Control: no-cache
Etag: "6ca717a519a3667b1b9ffad05144fb3d84b6f86cf8fcd79c88f5c963a3c28ffa"
Content-Length: 45
Content-Type: text/plain; charset=utf-8

fieldkit validator body: the quick brown fox
```

The response **may be stored** (`no-cache` permits storage) but must be revalidated — so the client stores body + tag, and on the next request sends `curl -H 'If-None-Match: "6ca717…"'` (a browser does this automatically; by hand, you are the cache):

```
HTTP/1.1 304 Not Modified
Cache-Control: no-cache
Etag: "6ca717a519a3667b1b9ffad05144fb3d84b6f86cf8fcd79c88f5c963a3c28ffa"
```

No `Content-Length`, no body, no content type worth the name: the verdict and nothing else. Accounting: the 200 cost 45 body bytes plus headers; the 304 cost headers alone — and on a real resource (kilobytes to megabytes) the saving is the entire body, every revalidation, forever, for the price of one hash comparison server-side. Note also the server's log line for the exchange (`if-none-match="6ca717…" -> 304 (etag matched)`) — the lab instrument narrating the protocol.

#### Worked example 21.2 — Last-Modified, same shape, weaker claim

```
First:  200 OK, Last-Modified: Mon, 09 Nov 2026 21:38:20 GMT, body served.
Then:   If-Modified-Since: Mon, 09 Nov 2026 21:38:20 GMT
        → 304 Not Modified (no body)
```

Identical choreography, one semantic difference: the ETag asked "are these the **same bytes**?"; the timestamp asks "has it changed **since then**?" — a question clocks and one-second granularity answer approximately. Prefer ETags where you can compute them; accept timestamps where generation cost forbids hashing (the server's code shows both endpoints serving the same body so you can compare honestly).

#### Worked example 21.3 — The two Cache-Control regimes, side by side

```
GET /cache-maxage  → Cache-Control: public, max-age=60
                     "fieldkit cache body, generated as hit #1 at 21:38:49"
GET /cache-nostore → Cache-Control: no-store
                     "fieldkit cache body, generated as hit #2 at 21:38:49"
```

Same body generator, opposite instructions. With `max-age=60`, a conforming cache serves repeats for a minute **without any request reaching the server** — the hit counter freezes, which your prediction round will exploit as the observable. With `no-store`, nothing may be retained: every request generates anew (the counter climbs). Between them sits `no-cache`'s middle way — stored, never trusted without asking — the regime of Worked example 21.1. Three directives, three observably different systems.

### Guided lab

+ **Prediction round 1 (L22).** Before touching a client: given only the three `Cache-Control` values above, predict for `/cache-maxage`, `/cache-nostore`, `/cache-etag` — on a second request 5 seconds later, will (a) a request reach the server? (b) a body cross the wire? (c) the hit counter advance? Write the table; then verify all nine cells using a browser (real cache) against `/cache-maxage` and `/cache-nostore`, and your manual conditional requests for `/cache-etag`. curl alone is **not** a cache — say so in the log, and note which cells curl therefore cannot test.
  

> ***Guided lab.***
>
> Predictions written before experiments; every miss explained by the directive semantics, not by "the browser did something odd".


+ **Byte accounting.** Measure the 200 vs 304 costs precisely (`curl -w` with size_download, plus header sizes from `-v`): compute the saving ratio for the 45-byte body, then for a hypothetical 2 MB asset with the same validator. State, in the log, at what body size revalidation beats a 60-second max-age for a resource requested every 10 seconds — with your arithmetic shown.

+ **Two more regimes.** Your instructor's server variants (or the appendix's header table, applied to the prediction method) add `private, max-age=300` on an "account page" response and a missing-`Vary` negotiated response. Predict their behaviours in a shared-cache scenario; identify which is dangerous and which is merely buggy, and write the corrected header sets.

+ **The annotated 304 (deliverable).** The experiment log closes with one full conditional exchange — request and response, both directions — with every line annotated: which header carried the validator out, which carried it back, where the body went (nowhere), and what the server's log recorded.


> ***Guided lab.***
>
> Log complete: nine prediction cells with outcomes, byte arithmetic, both extra regimes judged, one annotated exchange. The Week 4 milestone's caching check reuses exactly this format — headers in, prediction out, verification attached.


### Practice exercises

+ **(core)** A news API's articles change at most hourly, but its **front page** changes every minute and its **account endpoint** is personalised. Assign a caching policy (directives + validator choice) to each of the three, defending each in one sentence.
+ **(core)** "We set `no-cache` on everything, so nothing is cached and we are safe." Take the sentence apart: what is actually stored, what traffic still occurs, and which directive the author believed they had used.
+ **(core)** A CDN reports a 98% hit ratio but users complain of stale prices. Using freshness vs revalidation economics, propose the header change that trades a small amount of hit ratio for correctness, and predict its effect on origin load.
+ **(stretch)** Stale-while-revalidate: research the `stale-while-revalidate` extension directive and explain which failure it converts into which behaviour. When is serving knowingly-stale data the **right** engineering answer?
+ **(stretch)** Strong vs weak ETags (`W/"…"`): when is a weak validator legitimate (the bytes differ but the semantics do not — think format conversions), and which cache operations (range requests) does weakness disqualify it from?

### Common errors and pitfalls

- *`no-cache` means no caching.* The chapter's named misconception: it means revalidate-before-reuse. `no-store` is the prohibition. Teams "fix" privacy bugs with `no-cache` and remain exposed — the stored copy exists; only its **trust** was revoked.
- **Assuming curl tests caching.** curl keeps no cache between invocations (only the cookie jar persists). Cache experiments need a browser, a proxy, or your own manual validator discipline — using the wrong instrument and concluding "caching doesn't work" is the lab's most common false result.
- **ETags that change every generation.** A tag computed from a timestamp or a per-server value (multi-server farms with per-machine tags are the classic) never matches, and every revalidation returns 200: the machinery runs, the savings never arrive. The tag must be a function of the **content**.
- *Forgetting `Vary`.* Session 20's negotiated endpoint plus a cache minus `Vary: Accept` equals wrong representations served confidently. Key your cache on everything the response **depends on**.
- **max-age on the mutable.** A long freshness window on data that changes is not a performance strategy; it is a scheduled stale-data incident. Set freshness by the resource's real change cadence, and let validators handle the rest.

### Session summary

Caching is instructed, not accidental: `Cache-Control` tells private and shared caches what they may store and when they must ask again. `max-age` grants trust for a window; `no-cache` stores without trusting; `no-store` forbids storage; `private` fences shared caches out. Validators make asking cheap: the ETag's content-hash precision or Last-Modified's timestamp approximation, answered by a body-less 304. The failure modes are equally systematic — personalised data in shared caches, unkeyed negotiation, tags that never match.


> ***Key points.***
>
> 
> - `no-cache` = store but revalidate. `no-store` = never store. `max-age` = trust for N seconds. Confusing the first two is a privacy bug.
> - Conditional request: validator out (`ETag`/`Last-Modified`), validator back (`If-None-Match`/`If-Modified-Since`), verdict 304 with no body.
> - ETag must be a function of the content, or revalidation never pays.
> - Shared caches + personalised responses = breach by default. `private`/`no-store` are the fences; `Vary` keeps negotiation honest.
> 


### Recommended videos

- **HTTP/HTTPS Deep Dive** — Dargslan (duration not stated on the video page). https://www.youtube.com/watch?v=CIacr-Kwddk — The caching slides: Cache-Control directives and revalidation, watched against this chapter's five-regime experiment log. (Same video as Session 19, different sections.)
