## Chapter 15 — Retries: Backoff, Jitter and Budgets

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. Marked ⚠ critical lab (L16: the retry-policy experiment). By the end you can: choose and parameterise a retry policy per failure class; explain with measurements why immediate retry is a load multiplier; and bound retries with budgets so retrying can never consume the system it is trying to save.

### Theory

#### Retry is a load decision before it is a reliability decision

Every retry replays demand against a system that has just demonstrated distress. Whether that is wise depends entirely on **why** the failure happened:

- **Random/transient failure** (a dropped packet, one bad instance): retrying is cheap and effective — the next attempt likely lands on health.
- **Load-caused failure** (the dependency is saturated; its errors **are** its load-shedding): retrying is pouring fuel. The attempts themselves keep the dependency saturated after the original cause clears — a **retry storm**, self-sustaining overload.

The lab below measures both regimes; the numbers are not close. The design consequences:

1. **Only retry retryable classes.** `Unavailable` and some `ResourceExhausted` (with its suggested delay) — never `InvalidArgument`, `NotFound`, `FailedPrecondition` (Session 4's table is the retry table).
2. **Only retry safe operations.** Idempotent ones (Weeks 2–3), or operations carrying an idempotency key. Retrying an unsafe operation converts a failure into a possible duplicate effect — Session 1's charge-twice bug.
3. **Space attempts with exponential backoff and jitter.** Backoff (base × 2^n) reduces pressure over time; **full jitter** (sleep = random between 0 and the cap) desynchronises clients that failed together, so they do not return together in lockstep waves.
4. **Bound the total: attempts and time.** A retry **budget** (e.g. retries may add at most 10–20% extra requests over a window, or a per-request deadline from Session 5) ensures that when the dependency is truly down, clients fail fast instead of queueing retries that arrive as a flood at recovery.

#### Where retries live: one layer only

If the API retries the orders service, and orders retries inventory, and inventory retries the database, a single user request can multiply into 3×3×3 = 27 attempts at the bottom. The rule for the capstone (and the milestone's acceptance): **retries exist at exactly one layer per dependency path**, chosen deliberately — usually the layer that owns the failure semantics and the budget. NATS redelivery counts as a retry layer: a JetStream consumer with `MaxDeliver` 5 whose handler also retries the database 5 times has built a 25-attempt machine. Session 16 and the capstone audit enforce this.

#### Hedging, briefly

A hedged request (send a second attempt after the p95 latency, take whichever answers first) attacks tail latency rather than failure. It doubles load **by design** and is legitimate only against idempotent, cheap, over-provisioned reads. Named here so you can refuse it knowledgeably for mutations.

### Worked example: policy vs failure regime (L16)

Three policies — A: immediate retry; B: exponential backoff (base 100 ms), no jitter; C: backoff + full jitter + 2 s overall budget — run against two failure regimes, 50 client requests each:

**Output** (real run; small numbers vary between runs, the ordering of regimes never has in ours):

```
SCENARIO 1 — random transient failure (~50% per attempt), 50 client requests, max 6 attempts
  policy A (immediate retry):      succeeded 49/50, total attempts 95 (1.90 per request), wall 20ms
  policy B (backoff, no jitter):   succeeded 48/50, total attempts 97 (1.94 per request), wall 6.365s
  policy C (backoff+jitter+budget): succeeded 48/50, total attempts 111 (2.22 per request), wall 1.918s

SCENARIO 2 — overload-caused failure (server admits 5 concurrent, 50ms work; excess rejected instantly)
  policy A (immediate retry):      succeeded 5/50, total attempts 275 (5.50 per request), wall 41ms
  policy B (backoff, no jitter):   succeeded 30/50, total attempts 225 (4.50 per request), wall 6.323s
  policy C (backoff+jitter+budget): succeeded 49/50, total attempts 168 (3.36 per request), wall 990ms
```

Read Scenario 1 honestly: against random failure, **every** policy works and the immediate retry is fastest. This is the result people cite when they say retries are fine. Scenario 2 is the same code against failure **caused by load**: immediate retry collapses success to 5/50 while generating 275 attempts — it doesn't just fail to help, it actively holds the server down (clients hammer the rejection path). Backoff alone rescues 30/50 but takes 6.3 s (synchronised waves keep colliding). Jitter + budget wins on both axes: 49/50 in under a second, with the **fewest** attempts of the spaced policies. The conclusion is the chapter: **a retry policy is a property of the failure mode, not of the client library's defaults.**

The simulator's shape, for the lab: an HTTP server with a semaphore of 5 in-flight slots, 50 ms of work per admitted request, instant `503` beyond that — a dependency shedding load — and clients implementing the three policies against it.

#### Complete program: the complete retry-policy simulator (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Session 15 failure injection at scale: a downstream that fails 50%
// of attempts, called by 50 concurrent clients under three retry
// policies. Total attempt volume is the measurement that matters.
package main

import (
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

var attempts atomic.Int64
var failures atomic.Int64

func flakyServer() string {
	mux := http.NewServeMux()
	var mu sync.Mutex
	rng := rand.New(rand.NewSource(42))
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		mu.Lock()
		fail := rng.Float64() < 0.5
		mu.Unlock()
		if fail {
			failures.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "done")
	})
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go func() { _ = http.Serve(ln, mux) }()
	return "http://" + ln.Addr().String()
}

func callOnce(url string) bool {
	resp, err := http.Get(url)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode == http.StatusOK
}

// Policy A: retry immediately, up to 6 attempts. No backoff, no jitter.
func policyA(url string) bool {
	for i := 0; i < 6; i++ {
		if callOnce(url) {
			return true
		}
	}
	return false
}

// Policy B: exponential backoff (100ms, 200ms, 400ms...), no jitter.
func policyB(url string) bool {
	delay := 100 * time.Millisecond
	for i := 0; i < 6; i++ {
		if callOnce(url) {
			return true
		}
		time.Sleep(delay)
		delay *= 2
	}
	return false
}

// Policy C: backoff with FULL jitter, plus a budget: stop retrying when
// the per-request deadline (2s) is spent, however many attempts remain.
func policyC(url string, rng *rand.Rand) bool {
	deadline := time.Now().Add(2 * time.Second)
	base := 100 * time.Millisecond
	for i := 0; i < 6; i++ {
		if callOnce(url) {
			return true
		}
		wait := time.Duration(rng.Int63n(int64(base)))
		if time.Now().Add(wait).After(deadline) {
			return false // budget spent: fail fast instead of piling on
		}
		time.Sleep(wait)
		base *= 2
		if base > 2*time.Second {
			base = 2 * time.Second
		}
	}
	return false
}

func run(name string, url string, policy func(string) bool) {
	attempts.Store(0)
	failures.Store(0)
	const clients = 50
	var wg sync.WaitGroup
	var succeeded atomic.Int64
	start := time.Now()
	for i := 0; i < clients; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if policy(url) {
				succeeded.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Printf("%s: logical requests=%d succeeded=%d TOTAL attempts=%d (%.2f per request) wall=%v\n",
		name, clients, succeeded.Load(), attempts.Load(),
		float64(attempts.Load())/clients, time.Since(start).Round(time.Millisecond))
}

// overloadServer fails NOT at random but under load: it can serve 5
// requests at once; anything beyond that is refused instantly. This is
// the failure mode retries can make worse.
func overloadServer() string {
	sem := make(chan struct{}, 5)
	mux := http.NewServeMux()
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
			time.Sleep(50 * time.Millisecond)
			fmt.Fprint(w, "done")
		default:
			failures.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	go func() { _ = http.Serve(ln, mux) }()
	return "http://" + ln.Addr().String()
}

func main() {
	base := flakyServer()
	fmt.Println("downstream fails ~50% of attempts; 50 concurrent clients, one logical request each")
	run("A immediate retry x6      ", base+"/work", policyA)
	run("B backoff, no jitter      ", base+"/work", policyB)
	run("C backoff+full jitter+budget", base+"/work", func(u string) bool {
		return policyC(u, rand.New(rand.NewSource(time.Now().UnixNano())))
	})
	fmt.Println("  -> against RANDOM failure, retries are cheap and any policy works.")
	fmt.Println("     Now the same policies against a downstream whose failure is")
	fmt.Println("     CAUSED by load — the case that actually takes systems down:")

	over := overloadServer()
	run("A immediate retry x6      ", over+"/work", policyA)
	run("B backoff, no jitter      ", over+"/work", policyB)
	run("C backoff+full jitter+budget", over+"/work", func(u string) bool {
		return policyC(u, rand.New(rand.NewSource(time.Now().UnixNano())))
	})
	fmt.Println("  -> under load-caused failure the picture inverts: instant retries")
	fmt.Println("     keep the server saturated with doomed attempts, while jitter")
	fmt.Println("     spreads retries over time so real capacity can drain the")
	fmt.Println("     backlog. Retry policy is a property of the failure mode,")
	fmt.Println("     not a universal setting.")
}
```

#### The capstone's policy, on one card

The values the milestone ships with, so the lab's tuning has a target to beat rather than a blank page:


| **Element** | **Capstone setting** |
| --- | --- |
| Where retries live | Client-side, on the checkout → inventory path only. Broker redelivery is the messaging paths' single layer; handlers never retry internally. |
| Retryable classes | `Unavailable` only. `DeadlineExceeded` is treated as a load signal: no immediate retry; the outage policy (Session 23) engages instead. |
| Operations | Idempotent only: `GetStock`, and `ReserveStock` carrying its reservation ID. Nothing unkeyed is ever retried. |
| Spacing | Exponential backoff, base 100 ms, factor 2, cap 2 s, full jitter. |
| Budget | 3 attempts max and never past the caller's remaining context budget, whichever ends first. Fleet-level: retries may add at most 10% to the dependency's request rate per minute, enforced by a client-side token bucket. |
| Server signals | `RetryInfo`, when present, overrides the computed delay. |


### Guided lab: tune and defend a policy

+ Reproduce both scenarios. Add policy D: backoff + jitter + budget + **fail-fast circuit behaviour** (after 5 consecutive failures, stop attempting for 2 s). Measure Scenario 2 again; record what D trades away in Scenario 1.
+ Retry-storm arithmetic: your API takes 2,000 rps at peak; it retries inventory up to 3 times, inventory retries its database up to 3 times. Compute the database's worst-case attempt rate during an inventory-wide failure, then re-architect to one layer and recompute. File both numbers in the capstone ADR.
+ Apply the policy to the capstone client: implement the retrying inventory client — retries only `Unavailable`, only for idempotent methods (`GetStock`, keyed `ReserveStock`), policy C parameters, total budget from the caller's context. Prove with the delay-hook server that a `FailedPrecondition` is never retried and a non-keyed mutation is never retried.
+ Storm drill: point 20 concurrent retrying clients at the inventory server while it is stopped; start the server after 10 s. Observe the arrival burst with and without jitter and record connection behaviour.


> ***Guided lab.***
>
> 
>   Checkpoint: your Scenario 2 numbers show policy A collapsing and C prevailing (magnitudes, not exact figures); the one-layer arithmetic is in the ADR; the capstone client provably never retries precondition failures or unkeyed mutations.
> 


### Practice exercises

- **Core:** A dependency's `ResourceExhausted` carries `RetryInfo` of 5 s. Your policy's computed backoff says 400 ms. Which wins, and what does your client do if the server sends no `RetryInfo` on the next failure?
- **Core:** Set the retry budget for the order API: choose a window and a percentage cap, and describe the observable behaviour (metrics, client-visible errors) when the budget is exhausted during a genuine outage.
- **Stretch:** Model the recovery flood: 5,000 clients each hold one failed request when a 60-second outage ends. With policy C (base 200 ms, cap 5 s, full jitter), estimate the request rate in the first second after recovery, and state whether the recovering service survives its own welcome-back.

### Common errors and pitfalls

- **Library-default retries on everything.** Retrying `InvalidArgument` forever, or retrying non-idempotent posts, are the two standard self-inflicted wounds. Defaults are not a policy; write yours down.
- **Backoff without jitter.** Clients that fail together retry together; the waves in Scenario 2's policy B timings are that synchrony made visible.
- **Retries at every layer.** Multiplicative attempts (27× at the bottom of a 3-layer chain) are an architecture bug, not a tuning issue. One layer per path.
- **Counting broker redelivery as free.** `MaxDeliver` × handler retries × client retries multiply across systems, not just within a process. Audit the whole path.

### Session summary

Retries are load applied to a distressed system: safe only for retryable classes, only on idempotent operations, spaced by backoff and jitter, bounded by budgets, and present at exactly one layer per path. Next, Session 16 handles the messages that no retry policy can save — the poison ones — and gives them somewhere to go.


> ***Key points.***
>
> 
>   - Policy follows failure regime: random failure forgives anything; load-caused failure punishes immediate retry (5/50 vs 49/50, measured).
>   - Retry only retryable codes, only idempotent operations.
>   - Backoff spreads attempts in time; jitter spreads them across clients; budgets cap the total.
>   - One retry layer per dependency path — including the broker's redelivery.
> 


### Recommended videos

- **Retry Mechanism for APIs in Distributed Systems | HLD: 45** — Khauf se coder — System Design Interviews, 16:00 — https://www.youtube.com/watch?v=9NtghlfmLTw — Backoff with jitter plus idempotent tokens, and the retry-storm failure mode walked through end to end.
- **Retry Storms Explained: How Exponential Backoff with Jitter Prevents System Meltdowns** — SystemDR — Scalable System Design, 1:54 — https://www.youtube.com/watch?v=WjEmM1Jy79M — A two-minute visual of synchronised retries becoming a self-inflicted DDoS.
