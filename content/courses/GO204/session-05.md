## Chapter 5 — Deadlines, Timeouts and Cancellation

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. Marked ⚠ critical lab (L5: deadline budgeting under a forced slow dependency). By the end you can: budget a deadline across a call chain instead of guessing one; propagate deadlines and cancellation without leaking or severing them; and make handlers stop promptly when the caller's context ends.

### Theory

#### A deadline is a budget, not a hope

Session 1 established that a timeout tells the caller nothing about the outcome. Deadlines still matter — without one, a slow dependency can hold your goroutines, connections and memory hostage indefinitely, and slowness cascades (Session 15 shows the cascade measured). The discipline is to treat the deadline as a **budget that the whole request spends**, not a per-call guess.

Budgeting arithmetic. Suppose the public API promises to answer order placement within 800 ms, p99. The placement handler's budget is therefore 800 ms minus its own work. It calls the inventory service, which calls PostgreSQL. A workable split: API keeps 100 ms for its own logic and serialisation, grants inventory 500 ms, keeps 200 ms reserve for the tail; inventory in turn grants its database work 300 ms and keeps the rest. Three rules make budgets real:

1. **Pass the deadline, not a duration.** gRPC propagates the absolute deadline inside the call's metadata from the incoming context; each hop sees the **remaining** time. Setting a fresh 500 ms at every hop lets a five-hop chain spend 2.5 s against an 800 ms promise.
2. **Check remaining budget before starting work.** `ctx.Deadline()` tells a handler how much is left; a handler with 20 ms remaining should fail fast with `DeadlineExceeded` rather than begin a 300 ms query whose result nobody will read.
3. **Reserve beats optimism.** Budgets that allocate 100% of the promise to dependencies fail at p99 exactly when the tail arrives. Keep a reserve, and measure where the budget actually goes (Session 8's instrumentation) before tuning the split.

#### Context mechanics in Go

The deadline rides in `context.Context`. Incoming server contexts are cancelled when: the client's deadline expires, the client cancels, or the connection dies. A handler that ignores `ctx` — running its query on `context.Background()`, sleeping uninterruptibly, looping without a `ctx.Done()` check — continues spending shared resources on work whose result has no reader, and under load this is how a struggling service finishes itself off: every timed-out request keeps consuming, so load never sheds.

The well-behaved handler pattern: pass `ctx` to every blocking operation (database drivers, HTTP clients and gRPC clients all accept it), select on `ctx.Done()` in loops and sleeps, and when `ctx.Err()` is non-nil, stop and return promptly — mapping `context.DeadlineExceeded` to `codes.DeadlineExceeded` and `context.Canceled` to `codes.Canceled`. Deliberately severing the chain — deriving from `context.Background()` inside a handler "so the work finishes anyway" — is occasionally the right call (auditing, fire-and-forget bookkeeping) and must then be a **named, reviewed** decision with its own timeout, never a reflex. The mirror-image mistake is severing accidentally: building the outgoing call on a context that does not descend from the incoming one quietly cancels the budget propagation for that subtree.

#### Cancellation is contagious — by design

When a client cancels, gRPC cancels the server handler's context; if that handler is itself a client of a third service and passed its context along, the cancellation reaches the third service too. This is a feature: a user closing a page should stop the whole tree of work it triggered. It also means a handler must tolerate its callees returning `Canceled` because **its own caller** lost interest — which is not a callee failure and should not be logged as one, nor retried.

### Worked example: the deadline experiment

The inventory server carries a test hook: a `Delay` field that makes `ReserveStock` sleep before doing any work, **respecting context while it sleeps** (the select at the top of the handler, Chapter 4). The test suite (bufconn — Session 8 covers the transport; today, read it as "the real server, in-process") arms `Delay` at 600 ms and calls with a 100 ms budget:

```
--- PASS: TestDeadlineStopsWork (0.10s)
    server_test.go:131: client saw DeadlineExceeded after 101ms (handler delay was 600ms)
```

and the test then inspects the server from the inside — the one vantage point a real client never has:

```go
	st, _ := c.GetStock(context.Background(), &pb.GetStockRequest{ProductId: "SKU-1"})
	if st.GetReserved() != 0 {
		t.Errorf("reserved = %d, want 0: the cancelled call must not apply its effect", st.GetReserved())
	}
```

`reserved` stayed 0: the handler abandoned its delay at the context's end and returned before touching stock. Read the result with Session 1's eyes. The client stopped waiting at ~100 ms. The handler, respecting the context, stopped too — **this time**. Had the handler ignored `ctx`, it would have completed at 600 ms and applied the reservation, and the client's `DeadlineExceeded` would have meant "I don't know". Both behaviours produce the identical client error. The deadline did not make the outcome knowable; it made the **waiting** bounded and, with a cooperative handler, the **wasted work** bounded. Knowability comes from idempotency (Weeks 2–3), never from timing.

The hook itself is the first five lines of `ReserveStock` (Chapter 4): a `select` on `time.After(s.Delay)` versus `ctx.Done()`, returning `status.FromContextError(ctx.Err())` when the context ends first. Every long operation you write should have that shape: the wait is interruptible, and interruption is a return, not a shrug.

#### The capstone's budget, filled in

The lab makes you budget a chain; here is the reference allocation for the capstone's order placement, against its 800 ms p99 promise at the API edge:


| **Hop** | **Grant** | **Notes** |
| --- | --- | --- |
| API edge: own work + serialisation | 100 ms | Held back first; the edge never grants what it needs itself. |
| Orders service: own logic | 100 ms of 700 | Receives the propagated deadline (700 ms remaining), spends 100 on its own work. |
| Orders → inventory call | 400 ms | The Session 15 retry policy must fit **inside** this grant, budget and all. |
| Inventory: own logic | 100 ms of 400 | Checks remaining budget on entry; refuses work it cannot finish. |
| Inventory → PostgreSQL | 250 ms | One query plan, no N+1: the grant assumes the Session 13/17 indexes exist. |
| Reserve, unallocated | 50 ms + slack | The tail's share. A budget with no reserve is a promise to breach at p99. |


The numbers are less important than the two properties: they sum to less than the promise, and every hop can state its grant without asking anyone. In the L5 lab you will measure how far reality drifts from this card — that drift, not the card, is what you tune.

### Guided lab: budget a chain under a forced slow dependency

+ Build the L5 rig: the order handler (an HTTP handler in a scratch program is fine) calls the inventory service, which has the delay hook armed at 600 ms for SKU-1. Give the API an 800 ms promise.
+ First run **without** an end-to-end budget: the API sets its own 800 ms, the handler passes a fresh context with its own 800 ms to inventory. Record what the caller sees and when, and how long the inventory handler works after the caller has given up (add a log line when the handler finally returns).
+ Now implement the budget properly: one deadline derived at the API edge, propagated through the chain; the inventory handler checks remaining budget on entry and refuses work it cannot finish. Re-run and record the differences: total time, wasted handler work, and the error the caller receives.
+ Vary the delay to 100 ms and 2 s. For each, state before running what the caller observes and what the server does, then verify.


> ***Guided lab.***
>
> 
>   Checkpoint: your notes contain the three-run table (no-budget vs budgeted vs varied delays) with observed, not predicted, numbers — and the wasted-work figure for the unbudgeted run is visibly worse.
> 


### Practice exercises

- **Core:** A chain is API → orders → inventory → PostgreSQL with a 1 s promise at the edge. Allocate a written budget across the hops, including a reserve, and name the single measurement you would take first if p99 breaches start.
- **Core:** Find a handler in your capstone code that starts work without checking its context. Add the remaining-budget check and a fast `DeadlineExceeded` return, and a test proving a nearly-expired context produces no side effects.
- **Stretch:** The `WatchStock` stream (Session 6) with a client that disconnects mid-stream: trace, with log timestamps, how cancellation reaches the handler and what makes it exit. Identify the leak that would occur if the handler selected only on its send channel.

### Common errors and pitfalls

- **A fresh timeout at every hop.** Budgets multiply silently down the chain; propagate the deadline itself.
- *`context.Background()` inside handlers* "to be safe". It severs both deadline and cancellation for that subtree; if you truly need detached work, use an explicitly detached context with its own timeout and a comment defending it.
- *Retrying a `DeadlineExceeded` immediately with the same budget.* The most likely cause is a dependency at its limit; an instant retry adds load to the exact bottleneck. Session 15 formalises this; for now: a `DeadlineExceeded` is ambiguous **and** a load signal.
- **Long work after the caller has gone.** Handlers that finish "for the metrics" or "for consistency" under load convert a degradation into an outage. Stop, return, let idempotent design make stopping safe.

### Session summary

Deadlines are budgets spent by the whole chain: set at the edge, propagated as absolute deadlines, checked before work begins, reserves kept. Cancellation is contagious and handlers must cooperate by honouring `ctx` everywhere. None of this makes an outcome knowable — it bounds waiting and waste. Knowability is engineered later, with idempotency.


> ***Key points.***
>
> 
>   - Budget the chain, not the call; propagate deadlines, never fresh durations.
>   - Check remaining budget before starting expensive work; fail fast when it cannot finish.
>   - Pass `ctx` into every blocking call; a handler that ignores it keeps spending after the caller leaves.
>   - A cooperative handler makes waste bounded. Only idempotency makes outcomes knowable.
> 


### Recommended videos

- **The Bug That Charges Your Card Twice (Timeouts & Retries)** — The Hot Path, 9:10 — https://www.youtube.com/watch?v=hLoIWC2NSNI — The lost-reply scenario from 0:00: a timeout that cannot distinguish "never happened" from "happened, reply lost". Session 4's ambiguous codes, dramatised.
