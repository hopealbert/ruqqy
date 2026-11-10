## Chapter 20 — Timeouts, Deadlines and Retries: One Budget End to End

### Objectives and time budget

By the end of this session you can:

- Build a timeout budget for a request path and do its arithmetic: inner timeouts must sum inside outer ones.
- Propagate deadlines with `context` so a caller's budget binds every hop it pays for.
- Bound retries correctly: idempotent operations only, exponential backoff with jitter, inside a retry budget.
- Demonstrate, with a sick downstream, the difference a budget makes to users and to the downstream itself.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### Every wait is a decision

A call without a timeout waits as long as the slowest failure takes — a hung connection can hold a goroutine, a connection and a user's request for as long as the operating system's TCP patience lasts, which is measured in minutes and paid for in Chapter 17's collapse dynamics: at the knee, it is precisely the unbounded waits that convert a sick dependency into a total outage, as every worker parks on the dead call. A timeout is the decision, made in advance and in calm, about how much of a user's wait a given dependency is allowed to spend.

#### Budget arithmetic

Budgets nest. If the API promises its caller a response within 1 s, then everything the API waits for must fit inside 1 s with room for its own work: the inventory call gets, say, 400 ms; the database calls inside the request share what remains; and the inventory service subdivides **its** 400 ms among its own dependencies. Two disciplines make it real. The deadline travels: pass the request's `context` (which carries the remaining budget) into every client call, so expiry anywhere cancels everywhere — a handler still working after its caller gave up is burning capacity on a corpse. And server-side timeouts complement client-side ones: `http.Server`'s read/write timeouts defend the server against clients that trickle; the transport's dial and TLS timeouts bound connection setup, the phase most "no timeout" configurations forget.

#### Retries: a bounded, budgeted amplifier

A retry converts one failure into more load, at the moment the system is least able to carry it. Chapter 17's collapse is what unbounded retries do at scale — the **retry storm**, in which every layer retries every layer below it and offered load multiplies combinatorially. Retries earn their place only under all of these conditions:

- **The operation is idempotent** — safe to execute twice (GO204's idempotency keys make order-affecting operations qualify; a bare "charge the card" does not).
- **The failure is plausibly transient** — timeouts and connection resets, not validation errors or 404s.
- **The count is small and the spend is budgeted** — attempts × per-attempt timeout plus backoff must fit inside the caller's remaining budget, and the arithmetic is written down.
- **Backoff grows and jitters** — exponential backoff (`base × 2^attempt`) spreads retries over time; jitter (randomising each wait) prevents a fleet whose timers all started together from retrying in lockstep — the thundering herd wearing a watch.

### Worked example: three callers, one sick downstream

The downstream in `ch20-ex1` answers in 900 ms (sick, not dead — the interesting case). Three callers, verified output:

```text
naive   : waited 905ms for one call
budget  : gave up after 401ms err=true (user waits ~0.4s, not 0.9s+)
retry   : attempts=3 total=1.62s err=true (budget contained the damage)
```

The naive caller pays whatever the downstream charges: 905 ms of user wait and of held resources, per request — at Chapter 17's rates, that is the whole service parked. The budgeted caller (1 s overall, 400 ms per attempt) fails in 401 ms: the user gets a fast, honest error — which the API can convert into a degraded response (Chapter 21) — and the goroutine and connection are freed 500 ms earlier, every time. The retrying caller (2.5 s budget, 400 ms attempts, backoff 100→200 ms with jitter) spends 1.62 s across 3 attempts and stops — inside its budget, having given a genuinely transient failure two fair chances to clear. Note what it did **not** do: it did not retry forever, and its total spend was known before it started. That predictability is the difference between a retry policy and a hope.

### Guided lab: the capstone's timeout budget

1. Draw the order path's budget as a table in the design document: the caller's promise, then per hop — API handling, inventory call, each database operation, the publish — the allotted milliseconds, summing inside the promise with headroom named.
2. Implement it: deadline-bearing contexts from the HTTP edge through the gRPC client (GO204 interceptors already carry your context), per-call timeouts on database operations, transport timeouts on outbound clients.
3. Add bounded retry with backoff and jitter to the inventory **read** path only (idempotent), with its budget arithmetic written beside the code.
4. Fault-inject: slow the inventory service artificially (a delay flag or a paused container) under light load, and show from dashboard and trace that the API's latency stays inside its budget and errors surface as designed.


> ***Guided lab.***
>
> 
> The timeout budget table is committed, and the fault-injection results in the evidence pack show the API holding its budget while the inventory service is sick — p99 and error shape, before and during.
> 


### Practice exercises

1. **(core)** Budget this path: caller promise 800 ms; API work 50 ms; two sequential database calls and one gRPC call in between. Produce the table with headroom, and state which hop you would parallelise first if the sum did not fit, and why.
2. **(core)** A client library retries any error 5 times with no backoff "for reliability". Compute the worst-case added load on a downstream that just began timing out, assuming three layers use the same library.
3. **(core)** Explain why a retry of a non-idempotent POST without an idempotency key is a correctness bug even when it "usually works", using Chapter 17's committed-but-unconfirmed orders as your example.
4. **(stretch)** Add a retry **budget** in the token-bucket sense (retries capped at 10% of requests in a window) to the example's retrying caller, and show it refusing retries during a sustained outage while still retrying a blip.

### Common errors and pitfalls

- **Timeouts only on the client call.** The database query inside the handler, unbounded, still waits forever; the budget must reach every blocking operation, and `context` must actually be passed into them (a `QueryRow` without the request context ignores the deadline entirely).
- **Inner timeout longer than the outer.** The inventory service cheerfully working to its own 5 s limit inside a caller's 400 ms budget produces work nobody reads. Arithmetic, checked in review.
- **Retrying 4xx.** A validation failure will fail identically three more times, at three times the cost, with extra log noise to explain later.
- **Fixed-interval retries across a fleet.** Synchronised retries are a metronome for collapse; jitter is not a garnish.

### Session summary

Timeouts turn unbounded waits into budgeted decisions that travel with the request's context; retries, where they belong at all, are few, idempotent, backed-off, jittered, and inside the same arithmetic. The sick downstream now costs your users 400 ms and an honest error instead of 905 ms and a parked service — and Chapter 21 decides what the API says instead of that error.


> ***Key points.***
>
> 
> - Budget arithmetic: inner sums inside outer, headroom named, deadlines travel in context.
> - Retry only the idempotent and plausibly transient, with backoff, jitter, and a written budget.
> - A missing timeout is still a timeout decision — the worst one available.
> 


### Recommended videos

See the course video index for this session's verified recordings on resilience patterns: timeouts and retries in production systems. This chapter stands alone without them.
