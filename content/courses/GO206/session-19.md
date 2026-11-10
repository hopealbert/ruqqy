## Chapter 19 — Health and Readiness: Saying "Not Yet" and "Not Anymore"

### Objectives and time budget

By the end of this session you can:

- Distinguish liveness from readiness as two different contracts with two different audiences.
- Implement dependency-aware readiness without turning health checks into a cascading-failure amplifier.
- Give an asynchronous worker a health signal where no HTTP probe fits.
- State what each check deliberately excludes, and why.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### Two questions, two endpoints

A container platform asks your service two questions, on a cadence, and acts very differently on the answers:

- **Liveness** — "are you still yourself?" A failing liveness probe **restarts the process**. It must therefore ask only about the process: is the event loop turning, is the server not deadlocked. The moment a liveness check consults a dependency, an outage elsewhere becomes a restart storm here — healthy processes, killed in rotation, while the actual fault (the database) watches.
- **Readiness** — "may I send you work?" A failing readiness probe **removes the instance from rotation** — no restart, no drama; traffic goes to instances that can take it, and returns when this one recovers. Readiness is where dependencies belong: PostgreSQL answering, Redis answering, migrations at the expected version, the process warmed.

GO205's Kubernetes fundamentals gave you the probe mechanics; this chapter is the contract design. Every check you add to readiness is a promise that its failure means "traffic would be wasted on me" — and every deep check runs on every probe, on every instance, so an expensive readiness check is a small, continuous denial-of-service you run against your own dependencies. Hence the pattern in the example: checks with short timeouts, **results cached** for a couple of seconds, so a fleet of instances probing every 5 seconds costs the database a handful of pings, not a flood.

#### Health for things that are not HTTP servers

The pipeline worker has no port for a probe to knock on. Its health signals are of a different kind: a **heartbeat** — the timestamp of the last successfully completed job, exported as a metric (Chapter 5) and alerted on when it ages beyond a bound (Chapter 10) — and **queue lag**, the age of the oldest unprocessed message, which is the worker's true readiness analogue: a worker that is alive but 40 minutes behind is not, in any sense that matters to users, well. Orchestrated workers also expose their state through the platform's own signals (exit codes, restart counts); the design point stands: choose the signal that means "work is flowing", not merely "process exists".

### Worked example: both contracts, one dependency removed

The example (`ch19-ex1`) implements the pattern: `/healthz` answers for the process alone; `/readyz` pings PostgreSQL and Redis inside a 250 ms timeout and caches the verdict for 2 s. Healthy run:

```text
GET /healthz  -> ok
GET /readyz   -> ok
GET /readyz   -> ok (cached)
```

Then the same binary is run with Redis pointed at a dead port. After the cache expires:

```text
GET /healthz  -> ok                                  [200]
GET /readyz   -> redis: dial tcp 127.0.0.1:6390: connect: connection refused   [503]
```

Read the asymmetry, because it is the whole chapter: the process is still **live** — restarting it would fix nothing and destroy evidence — and it is correctly **not ready**: orders depending on the cache path would fail. The load balancer drains it; the operator gets a precise, dependency-naming response instead of a mystery. Note also what the readiness response includes: the **name** of the failing dependency (operational gold) — and, by design, nothing about connection strings or internals (it is still an HTTP response; Chapter 23's checklist keeps it that way).

### Guided lab: health contracts for the capstone

1. Add `/healthz` and `/readyz` to the order API and the inventory service per the example's pattern: process-only liveness; readiness covering PostgreSQL ping, Redis check and migration version, with cached results and short timeouts.
2. Give the worker its signals: last-successful-job heartbeat as a metric, and queue-lag visibility on the Chapter 6 dashboard; write the alert (Chapter 10's machinery) for a heartbeat older than the bound you choose.
3. Prove the contracts: kill Redis in Compose and show the API leaving readiness while staying live; restore it and show readiness returning without a restart.
4. Write the design note for the evidence pack: per service, what each check includes, what it excludes, and the reasoning.


> ***Guided lab.***
>
> 
> The evidence pack's note would let a new operator predict each endpoint's behaviour in three scenarios: dependency down, process deadlocked, deploy in progress. If a prediction would be wrong, the note or the implementation changes.
> 


### Practice exercises

1. **(core)** A readiness check runs a `SELECT count(*)` over the orders table "to be thorough". Take it apart: cost, failure modes, and what it should be instead.
2. **(core)** During a PostgreSQL failover (30 s), every API instance's readiness fails simultaneously. Describe the user-visible outcome with and without readiness probes configured, and which you prefer — carefully, because there is a real argument each way when **all** instances are unready.
3. **(core)** The worker's heartbeat is 25 minutes old but the process is up and the queue is empty. Give two explanations and the check that separates them.
4. **(stretch)** Add a third state to your design: a "starting" behaviour for the first seconds after boot (migrations running, caches cold) and show how readiness expresses it without a new endpoint.

### Common errors and pitfalls

- **Liveness that checks dependencies.** The restart storm is not a metaphor; it is the standard postmortem of this exact line of code.
- **Deep checks, uncached, at probe cadence.** You have built a cron job that hammers your own database, fleet-wide, forever.
- *One combined `/health` doing both jobs.* The platform cannot act differently on two conflated answers; separation is the feature.
- **Readiness that lies politely.** A `/readyz` that always returns 200 "because the demo is tomorrow" converts the mechanism into decoration and the first real outage into a surprise.

### Session summary

Liveness restarts; readiness drains; each must answer only its own question. Cached, shallow, fast dependency checks make readiness honest without making it expensive, and asynchronous components report health as work-flow signals rather than ports. The capstone can now say "not yet" and "not anymore" — the vocabulary the next three chapters' patterns speak in.


> ***Key points.***
>
> 
> - Liveness = process only, because its consequence is a restart.
> - Readiness = dependencies, cached and shallow, because its consequence is traffic.
> - Workers report heartbeats and lag, not ports.
> 


### Recommended videos

See the course video index for this session's verified recordings on production health checking and service lifecycle. This chapter stands alone without them.
