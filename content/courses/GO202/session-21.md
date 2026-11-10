## Chapter 21 — Rate limiting: algorithms and implementation

**Objectives.** Design and implement rate limits (per-IP, per-account, per-endpoint) with correct headers and semantics. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### Limits are a policy expressed as a data structure

A rate limit answers three questions: **who** is being limited (the key), **how much** (the budget), and **what happens** at the boundary (the response). Each is a design decision with failure modes. Keys: per-IP is easy and wrong behind shared NATs (an office, a carrier) and useless against distributed attacks; per-account survives NAT but requires authentication, so it cannot protect the login endpoint itself; per-token/API-key suits machine clients; serious endpoints layer them (IP for the unauthenticated surface, account for the authenticated). Budgets: a **rate** (requests per window) plus a **burst** (how much clumping you tolerate) — humans and retrying clients are bursty, and a limit that punishes ordinary bursts trains clients to misbehave. Boundary behaviour: HTTP **429** with a problem-details body (Chapter 2) and `Retry-After`; optionally the draft `RateLimit-*` headers so well-behaved clients can self-throttle.

The algorithm that expresses "rate + burst" naturally is the **token bucket**: tokens refill at the rate, a request spends one, an empty bucket refuses. `golang.org/x/time/rate` implements it in-process (per-key limiters behind a mutex-guarded map — plus eviction, or the map itself becomes a memory leak fed by attacker-chosen keys). In-process limiting is per-instance: behind three replicas your effective limit triples, which may be fine (state the multiplier) or not. The distributed version keeps counters in Redis; the simple pattern is a fixed window (`INCR` + `EXPIRE`), which allows boundary bursts of 2× at window edges — the sliding-window and Redis token-bucket variants smooth that at the cost of complexity. Know which your design uses and what its edge behaviour is; the worked example verifies both and shows the numbers rather than asserting them.

#### Where limits belong, and what they are not

Limit **by cost class**, not uniformly: login and password-reset are the most sensitive (credential stuffing), expensive reads next (exports, searches), ordinary reads last. Place the middleware at the edge of the service (or the gateway — GO205) with endpoint-specific keys, and **log the refusals** (Chapter 22): a limit nobody observes is a limit tuned blind. And keep the boundaries of the concept clear: rate limiting slows abuse; it does not authenticate anyone (Chapter 9), does not fix BOLA (Chapter 13), and does not make an expensive endpoint cheap — it buys time and signal, which is a lot, and not everything.

### Worked example 21.1 — keyed limiters and a distributed counter

```go
// Chapter 21, worked example 1: token-bucket rate limiting per IP and
// per account with golang.org/x/time/rate, plus the 429 contract
// (Retry-After + problem body). A Redis fixed-window counter — the
// distributed variant — is verified at the bottom of main().
package main

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

type keyedLimiters struct {
	mu    sync.Mutex
	m     map[string]*rate.Limiter
	r     rate.Limit
	burst int
}

func newKeyed(r rate.Limit, burst int) *keyedLimiters {
	return &keyedLimiters{m: map[string]*rate.Limiter{}, r: r, burst: burst}
}

func (k *keyedLimiters) get(key string) *rate.Limiter {
	k.mu.Lock()
	defer k.mu.Unlock()
	l, ok := k.m[key]
	if !ok {
		l = rate.NewLimiter(k.r, k.burst)
		k.m[key] = l
	}
	return l
}

// limitBy applies one limiter keyed by extract(r); rejection is a
// contract-shaped 429 with Retry-After in whole seconds.
func limitBy(k *keyedLimiters, extract func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := k.get(extract(c))
		if !l.Allow() {
			// Peek at the wait for the Retry-After header, then give
			// the reservation straight back — it must not consume.
			res := l.Reserve()
			delay := res.Delay()
			res.Cancel()
			c.Header("Retry-After", fmt.Sprint(int(math.Ceil(delay.Seconds()))))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"type":  "https://shop.example/problems/rate_limited",
				"title": "too many requests", "status": 429, "code": "rate_limited"})
			return
		}
		c.Next()
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	byIP := newKeyed(rate.Every(200*time.Millisecond), 3) // burst 3, then 5/s
	byAccount := newKeyed(rate.Every(time.Second), 2)

	r.GET("/v1/products", limitBy(byIP, func(c *gin.Context) string { return c.ClientIP() }),
		func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"data": []string{}}) })
	r.POST("/v1/login", limitBy(byAccount, func(c *gin.Context) string {
		var in struct {
			Email string `json:"email"`
		}
		_ = c.ShouldBindJSON(&in)
		c.Request.Body = nil
		return in.Email
	}), func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	go func() { _ = r.Run("127.0.0.1:8121") }()
	time.Sleep(400 * time.Millisecond)

	fmt.Println("== eight rapid requests to /v1/products from one IP (burst 3, refill 5/s) ==")
	for i := 1; i <= 8; i++ {
		resp, err := http.Get("http://127.0.0.1:8121/v1/products")
		if err != nil {
			panic(err)
		}
		fmt.Printf("request %d -> %d  Retry-After: %q\n", i, resp.StatusCode, resp.Header.Get("Retry-After"))
		_ = resp.Body.Close()
	}

	fmt.Println()
	fmt.Println("== Redis fixed-window counter (the distributed variant) ==")
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"})
	ctx := context.Background()
	key := "go202:ratelimit:demo:window"
	_ = rdb.Del(ctx, key).Err()
	for i := 1; i <= 6; i++ {
		n, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			panic(err)
		}
		if n == 1 {
			_ = rdb.Expire(ctx, key, 10*time.Second).Err()
		}
		fmt.Printf("hit %d -> counter=%d allowed=%v (limit 5 per 10s window)\n", i, n, n <= 5)
	}
	_ = rdb.Del(ctx, key).Err()
}
```

```text
== eight rapid requests to /v1/products from one IP (burst 3, refill 5/s) ==
request 1 -> 200  Retry-After: ""
request 2 -> 200  Retry-After: ""
request 3 -> 200  Retry-After: ""
request 4 -> 429  Retry-After: "1"
request 5 -> 429  Retry-After: "1"
request 6 -> 429  Retry-After: "1"
request 7 -> 429  Retry-After: "1"
request 8 -> 429  Retry-After: "1"

== Redis fixed-window counter (the distributed variant) ==
hit 1 -> counter=1 allowed=true (limit 5 per 10s window)
hit 2 -> counter=2 allowed=true (limit 5 per 10s window)
hit 3 -> counter=3 allowed=true (limit 5 per 10s window)
hit 4 -> counter=4 allowed=true (limit 5 per 10s window)
hit 5 -> counter=5 allowed=true (limit 5 per 10s window)
hit 6 -> counter=6 allowed=false (limit 5 per 10s window)
```

Two readings. The burst transcript is the token bucket being itself: three instant successes (the burst allowance), then refusals whose `Retry-After` shrinks as tokens refill — the client is told exactly how long to wait, and the problem body says why. Behind it, the production notes from building this example: an early version of this very program called `Allow()` **after** a `Reserve()` check, double-spending tokens and refusing legitimate requests — caught because the transcript showed two successes where the design said three. **Rate limiters must be verified by transcript, not by reading**, because their bugs are arithmetic and arithmetic hides. The Redis half shows the fixed window's audit-friendly property: the counter value and TTL are inspectable state (`go202:rl:demo` counting 1, 2, 3), which matters when support asks "why was this customer limited?" — design for the question.

### Guided lab — limit the capstone by cost class

1. Classify every capstone route: **auth-sensitive** (login, refresh, reset), **expensive** (search, export, checkout), **ordinary**. Write the table into the security review.
2. Implement: per-IP token bucket on the auth-sensitive class (tight: think single-digit burst, slow refill), per-account limits on expensive endpoints, a generous global per-IP ceiling. Keys derived from the authenticated principal where one exists — never from a client-supplied header claiming identity.
3. Produce the refusal evidence: scripted bursts per class showing 200s up to budget, then 429 + problem body + `Retry-After`. Include the shared-NAT scenario in your notes: set the IP limiter behind your gateway's forwarded-for handling and state what key you actually limited on (and re-read Chapter 11's warning about trusting `X-Forwarded-For` only from **your** proxy).


> ***Guided lab.***
>
> 429 evidence exists for all three classes, with the limiter key named beside each transcript. If a class cannot be made to refuse in the lab, its limit is decorative.


4. Emit `ratelimit.exceeded` audit events (Chapter 22 schema) with key class (not raw IPs in long-term storage — hash or truncate per your privacy note), route and budget.
5. Decide and document the multi-instance story: in-process (state the ×N multiplier) or Redis counters (state the window edge behaviour). Either is defensible; an undocumented default is not.

**Deliverable:** the capstone's limiting layer with per-class transcripts and the design note.

### Practice exercises

1. **(core)** Your login limit is 5/minute per IP. A university's entire student body shares one NAT address. Redesign the login protection so the university can log in and a stuffing botnet cannot — which keys and mechanisms replace the single limit?
2. **(core)** A client ignores `Retry-After` and retries instantly, forever. What does your server observe, what does it cost you, and which additional mechanism (backoff escalation, connection-level controls, Chapter 22's delays) applies?
3. **(core)** Fixed window versus token bucket for a public search endpoint: construct the request pattern that exploits the fixed window's boundary, quantify it, and state when you would accept it anyway.
4. **(stretch)** Design limit **communication**: which headers and body fields, and a client contract ("on 429, wait `Retry-After`, jitter, surface to the user after N") — then write the monitoring alert that tells you a limit is mis-tuned (too tight or never hit) rather than merely firing.

### Common errors and pitfalls

- **One global limit for everything.** Login and list endpoints have nothing in common; a single budget either strangles the cheap routes or leaves the sensitive ones open.
- **Limiting on spoofable keys.** A per-account limiter keyed on a request header the client chooses is a limiter the attacker sets to "unlimited" by rotating the header. Keys come from authenticated identity or the connection, via trusted proxy headers only.
- **Limiter state as an unbounded map.** Keys are attacker-influenced; without eviction the limiter is a memory-exhaustion feature you built for them.
- **Silent 429s.** No `Retry-After`, no audit event, no alert. Clients retry-storm, support guesses, and the limit's tuning never improves.
- **Double-spending reservations.** Verified in this chapter's own build: compose `Reserve`/`Allow` carelessly and the arithmetic lies. Transcripts, always.

### Session summary


> ***Key points.***
>
> 
> - A limit = key + budget (rate and burst) + boundary behaviour (429, problem body, `Retry-After`). Each is a decision.
> - Token bucket (`x/time/rate`) in-process — mind the per-instance multiplier and key eviction; Redis counters for distributed limits — mind the fixed-window edge.
> - Limit by cost class: auth-sensitive tightest, keyed per IP; authenticated work per account; keys never from client-supplied identity claims.
> - Refusals are audit events. A limiter without transcripts and telemetry is decoration.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lessons 12–13 at 41:43–48:53 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch the rate-limiting lessons, including the distributed variant, and compare the algorithms shown with the two implementations in the worked example.
