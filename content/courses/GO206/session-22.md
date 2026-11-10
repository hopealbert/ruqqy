## Chapter 22 — Graceful Shutdown and Service Lifecycle

### Objectives and time budget

By the end of this session you can:

- Implement complete graceful shutdown for an HTTP service and for a queue worker.
- Order the shutdown sequence correctly: stop accepting, drain, finish or safely return in-flight work, close pools, exit.
- Prove under load that a mid-traffic SIGTERM loses nothing and duplicates nothing.
- Explain the shutdown behaviour a deployment system expects, and the time window it grants.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### Catching the signal is the first line, not the pattern

Misconception 11 from the outline is the one to retire today: "`signal.NotifyContext` — done." The signal is the starting gun. What follows is a sequence with a correct order, and each step exists because the wrong order loses work:

1. **Stop accepting new work.** The HTTP listener closes (`http.Server.Shutdown` does this), and the worker stops claiming new jobs. Readiness (Chapter 19) should already be failing — a well-behaved deployment drains the instance from rotation **before** the signal, which is what readiness is for.
2. **Drain what is in flight.** `Shutdown` waits for active handlers to finish, inside a budget you choose — long enough for real requests, short enough to fit the platform's termination window (30 s is a common container default; know yours, and budget inside it).
3. **Finish or safely return jobs.** The worker's job in hand completes, or is returned to the queue in a state another worker can claim. "Safely" is GO204's machinery: visibility timeouts and idempotency keys make a returned job a non-event instead of a duplicate.
4. **Close in dependency order.** Queue consumers before producers' pools; database pools last among the data resources; the tracer provider shuts down too (Chapter 7's warning: the last spans — the crash's, the deploy's — are the ones a skipped `Shutdown` loses).
5. **Exit 0, promptly.** A clean exit code tells the platform this was a plan, not a crash; supervisors and dashboards read it that way.

#### The worker case deserves its own paragraph

An HTTP request is short and its completion is visible. A job can run for minutes, and its mid-states live in the database. The worker's shutdown contract is therefore expressed in the job table, not in memory: claimed jobs are owned with a timestamp; on shutdown the worker finishes the job in hand if it can, and anything still claimed is **released** — set back to claimable — rather than abandoned, because an abandoned `claimed` row is a lost order wearing a status. The proof below checks the table, not the logs: after the dust settles, `done + pending` must equal the accepted count, with nothing left in `claimed` and no job `done` twice. The database is the referee because the database is what the business believes.

### Worked example: SIGTERM mid-flight, zero lost

`ch22-ex1` runs the API and worker in one binary against the `go206_jobs` table: POST /orders inserts a `pending` job; the worker claims (atomically, `FOR UPDATE SKIP LOCKED`), works 300 ms, marks `done`. The shutdown sequence is the theory's five steps, logged. The run: ten orders posted, a second of processing, then SIGTERM:

```text
{"level":"INFO","msg":"signal received: draining HTTP (5s budget)","service":"capstone"}
{"level":"INFO","msg":"HTTP drained; waiting for the worker's job in hand","service":"capstone"}
{"level":"INFO","msg":"shutdown complete","service":"capstone"}
process exit code: 0
```

And the referee's verdict, from the table itself:

```text
 status  | count
---------+-------
 done    |     6
 pending |     4

 total accepted: 10
```

Six jobs completed (several finished during the drain — draining is not freezing), four returned to `pending` for the next worker, *zero in `claimed`, zero lost, zero duplicated*. That table — not the tidy logs — is the evidence the outline demands ("the zero-lost-orders evidence"), and it is reproducible on demand: the same script runs in the lab and again, verbatim, as a demonstration in the Chapter 24 defense.

### Guided lab: shutdown for every component

1. Implement the five-step sequence for the capstone's order API (signal context, readiness pre-drain where the platform supports it, `Server.Shutdown` with a budget inside the termination window, pool and tracer shutdown in order).
2. Implement the worker's contract: stop claiming on signal, finish the job in hand, release anything still claimed.
3. Add the inventory (gRPC) service: `GracefulStop` with a deadline after which `Stop` is the backstop, and state when the backstop is acceptable.
4. Run the under-load proof per component: traffic flowing, SIGTERM delivered, then the referee checks — HTTP: no request erroring that had been accepted; worker: the job-table identity; and a combined run against the full stack.


> ***Guided lab.***
>
> 
> The evidence pack holds the shutdown test records: commands, the signal timing, exit codes, and the referee counts, for each component and for the whole stack.
> 


### Practice exercises

1. **(core)** A service's drain budget is 25 s but its platform kills at 10 s. Describe the resulting behaviour for in-flight requests and jobs, and fix the budget — naming every place the number must change.
2. **(core)** Explain why the tracer provider's shutdown belongs in the sequence **after** the last handlers finish, and what evidence an incident loses if it is closed first.
3. **(core)** A worker releases its claimed job on shutdown but the job's side effect (an email) already happened. Using GO204's vocabulary, state the two mechanisms that make this safe, and which layer owns each.
4. **(stretch)** Extend the proof to a rolling redeploy: replace the API and worker containers one at a time under continuous load in Compose, and show zero failed orders across the whole redeploy.

### Common errors and pitfalls

- *`log.Fatal(http.ListenAndServe(...))` as the whole lifecycle.* The idiom from every first-week tutorial makes graceful shutdown impossible; `main` owns a server value and its shutdown from the start in production-shaped code.
- **Draining with the request context.** Background cleanup written against the (now-cancelled) signal context fails instantly; shutdown steps get fresh, budgeted contexts — visible in the example's drain code.
- **Exit before the worker's step.** Closing the pool while the worker still holds a job converts a clean stop into exactly the lost-work scenario the pattern exists to prevent. Order is the content.
- **Testing shutdown on an idle service.** Everything shuts down gracefully when nothing is happening. The proof is defined under load or it is not a proof.

### Session summary

Graceful shutdown is an ordered sequence — stop, drain, finish or return, close, exit clean — executed under a signal and **proven** under load with the database as referee. Every capstone component now stops like it was built by someone who has been paged during a bad deploy.


> ***Key points.***
>
> 
> - The signal starts the sequence; the sequence is the pattern.
> - Workers prove shutdown in the job table: done + pending = accepted, nothing claimed, nothing twice.
> - Fresh budgeted contexts for cleanup; the cancelled one is for stopping, not for finishing.
> 


### Recommended videos

See the course video index for this session's verified recordings on graceful shutdown and service lifecycle in containerised deployments. This chapter stands alone without them.
