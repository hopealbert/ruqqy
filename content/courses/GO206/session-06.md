## Chapter 6 — RED and USE: Dashboards That Answer Questions

### Objectives and time budget

By the end of this session you can:

- Apply the RED method (Rate, Errors, Duration) to any request-driven service.
- Apply USE (Utilisation, Saturation, Errors) to resources, and know which method a given panel belongs to.
- Read the Go runtime series the Prometheus client exposes for free, and say what each is for.
- Lay out a dashboard as an argument whose first row answers "is it broken?".

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on. This session ends with Weekly Milestone 1.

### Theory

#### Two methods, two kinds of subject

A dashboard without a method is a wall of graphs somebody found pretty. Two complementary methods cover almost everything:

**RED** is for **services** — anything that answers requests. For each service (and, where it matters, each endpoint): **Rate** — requests per second; **Errors** — the fraction failing; **Duration** — the latency distribution, shown as percentiles. RED is deliberately user-shaped: it describes the service as its callers experience it, which is why RED panels belong at the top of the dashboard and in alerts (Chapter 10).

**USE** is for **resources** — CPU, memory, disks, connection pools, goroutines, queues. For each resource: **Utilisation** — how busy it is; **Saturation** — how much work is queued waiting for it; **Errors** — failures of the resource itself. USE tells you **why** a RED symptom exists: the p99 rose (RED) because the database pool saturated (USE). Chapter 17's load test is, formally, the hunt for the first resource whose saturation breaks a RED signal.

If you know Google's "four golden signals" — latency, traffic, errors, saturation — you already know this material: RED is the first three, USE contributes saturation. Use whichever vocabulary your team speaks; the coverage is what matters.

#### The runtime is a resource — and it is already instrumented

A Go process is itself a resource with utilisation and saturation behaviour: goroutines waiting, heap growing, the garbage collector pausing the world. The Prometheus client's default registry includes the **Go collector**, which publishes the runtime as series — no code required beyond serving `promhttp` on the default registry (or registering the collector on yours). The worked example scrapes the load-bearing ones:

```text
go_gc_duration_seconds_count 0
go_goroutines 10
go_memstats_heap_inuse_bytes 1.59744e+06
go_memstats_heap_objects 673
go_threads 7
```

Read them as an operator. `go_goroutines` is a gauge of concurrency in flight — flat is normal, a staircase that never descends is Chapter 12's leak signature. `go_memstats_heap_inuse_bytes` and `go_memstats_heap_objects` track live heap; growth under constant load means retention, not "Go uses a lot of memory". `go_gc_duration_seconds` is a summary of GC pause quantiles with a `_count` — the count rising fast with long pauses is allocation pressure (Chapter 14). The example's numbers are one idle-ish process in a sandbox; in the lab you will watch them move under your own traffic, which is when they become a dashboard row instead of trivia.

#### Bucket selection is dashboard design

Chapter 5 chose buckets around the SLO; the dashboard consequence lands here. A duration panel that plots p50, p90 and p99 from the same histogram shows the distribution's shape — p50 flat with p99 climbing is a tail problem (some requests are slow; go find one with a trace), all three climbing together is a capacity problem (everything is slow; go find the saturated resource). That single visual distinction routes the whole investigation, which is why duration panels plot several percentiles and never a mean line.

#### Layout as an argument

Order panels the way the investigation runs. Row one: the service's RED — the "is it broken, for whom, since when" row, readable in five seconds at 3 a.m. Row two: the dependencies' RED (inventory, database-as-seen-by-clients). Row three: USE for the resources those services consume, including the Go runtime row. Everything else — per-endpoint detail, business counters — goes below or on a linked detail dashboard. A dashboard whose first screen requires interpretation has failed its only job.

### Worked example: runtime series under load

The example (`ch06-ex1`) serves the default registry, churns allocations across 40 goroutines, and scrapes mid-flight; its output is quoted in the theory above. The point to verify yourself: those five series exist with **zero** instrumentation code — if your capstone's `/metrics` lacks them, you replaced the registry and forgot the collectors (the commonest cause; `prometheus.NewRegistry()` starts empty, and you must `Register(collectors.NewGoCollector())` yourself).

### Guided lab: the capstone's first dashboard

1. Confirm both capstone services expose the Go collector series; fix registries where missing.
2. In Grafana (Compose stack), build dashboard "Capstone — Service Health" with: row 1, RED for the order API (rate by route, error ratio, p50/p90/p99 duration); row 2, RED for the inventory service; row 3, runtime panels (`go_goroutines`, heap in use, GC pause p99) for both.
3. The three PromQL shapes you will reuse all course (verify each returns data):

```text
sum by (route) (rate(http_requests_total{job="order-api"}[5m]))
sum(rate(http_requests_total{status_class="5xx"}[5m])) / sum(rate(http_requests_total[5m]))
histogram_quantile(0.99, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))
```

4. Generate normal traffic for five minutes. Then write the dashboard reading notes in the evidence pack: for each panel, one sentence — what it would tell you at 3 a.m. and what you would click next.


> ***Guided lab.***
>
> 
> The dashboard JSON is exported and committed to the capstone repo, and your reading notes name, for every panel, the question it answers. Milestone 1 evidence is now complete: gap list (S1), logging standard and schema (S2), correlation extracts (S3–S4), PromQL queries (S5), dashboard plus notes (S6).
> 


### Practice exercises

1. **(core)** Classify each signal as RED or USE, and name its subject: checkout error ratio; `pgxpool` acquire wait count; order API p95; worker queue depth; inventory request rate; host disk utilisation.
2. **(core)** Your p50 is flat and p99 has doubled. Write the next three investigation steps, naming the pillar used at each.
3. **(core)** A dashboard shows mean latency prominently. Rewrite that panel's queries as percentiles and state, in one sentence for the PR description, why the mean had to go.
4. **(stretch)** Add a saturation panel for the NATS pipeline: messages waiting for the worker. Decide what series you need (consumer-side gauge), instrument the worker for it, and add the panel.

### Common errors and pitfalls

- **One mega-dashboard.** Forty panels means no panel gets read. Split by investigation: service health (this chapter), dependency detail, runtime detail.
- **Graphs of raw counters.** A counter's ever-rising line communicates nothing; `rate()` (and ratios of rates) are the unit of every RED panel.
- **Alerting off the dashboard's prettiest graph.** Alerts are designed from SLOs in Chapter 10, not scraped from whatever panel happened to spike once.
- **Forgetting the time axis lie.** A dashboard defaults to "last 1 hour" during an incident that started 90 minutes ago. Reading notes should name the range each panel assumes.

### Session summary

RED describes services as their users feel them; USE describes the resources underneath; the Go collector gives you the runtime row for free. A dashboard is an argument laid out in investigation order, and yours now exists, is committed, and has been read like an operator. Week 1 closes with the capstone detectable: logs tell stories, metrics show shape.


> ***Key points.***
>
> 
> - RED for services (Rate, Errors, Duration); USE for resources (Utilisation, Saturation, Errors).
> - p50/p90/p99 together route the investigation: tail problem vs capacity problem.
> - The runtime series are free — a registry without them is a bug, not a choice.
> 


### Recommended videos

See the course video index for this session's verified recordings on the RED and USE methods and dashboard design. This chapter stands alone without them.
