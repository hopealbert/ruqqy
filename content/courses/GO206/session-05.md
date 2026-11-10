## Chapter 5 — Metrics and Prometheus

### Objectives and time budget

By the end of this session you can:

- Choose the correct Prometheus metric type — counter, gauge, histogram, summary — for a given measurement, and defend the choice.
- Instrument an HTTP service with `prometheus/client_golang`, labelling by route pattern and status class.
- Explain buckets and percentile estimation, and why averages are banned from this course's dashboards.
- State the cardinality rule and apply it as a schema-design decision.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### What metrics are for

Logs are per-event and high-cardinality; traces are per-request. Metrics are the third shape: numerical measurements **aggregated** over time, stored as time series, cheap enough to keep for weeks and fast enough to graph and alert on. They answer the aggregate questions — how many, how fast, since when, trending which way — that detect problems (Chapter 1's loop). Their price is detail: by the time a measurement is a metric, the individual request is gone. That trade is correct for detection and fatal for explanation, which is why the pillars are complements, not rivals.

Prometheus is the standard metrics system for Go services: the service exposes a `/metrics` endpoint in a text exposition format; a Prometheus server **pulls** (scrapes) it on an interval (typically 15s), stores the series, and answers PromQL queries. The pull model has a consequence worth understanding: Prometheus knows a target is down when the scrape fails, and series go stale between scrapes — metrics are a sampled, aggregated view, never a ledger.

#### The four types


| **Type** | **Behaviour** | **Use it for** |
| --- | --- | --- |
| Counter | Only increases (resets on restart); query with `rate()` | Requests, errors, jobs completed — anything you count |
| Gauge | Goes up and down | In-flight requests, queue depth, stock levels, goroutine count |
| Histogram | Counts observations into configured buckets, plus sum and count | Durations and sizes, whenever you need percentiles across instances |
| Summary | Computes percentiles client-side per instance | Rarely, in this course: percentiles cannot be aggregated across instances, so histograms are the default |


The histogram deserves its mechanics. You configure bucket boundaries (in seconds, for durations). Each observation increments every bucket whose boundary it is under (cumulative counts), plus the total count and sum. At query time, `histogram_quantile(0.99, …)` interpolates within buckets to estimate the 99th percentile. Two implications: percentile **accuracy** is bounded by bucket granularity near the percentile you care about — choose buckets around your SLO threshold with care — and the **mean** is always available (sum/count), which does not make it interesting: the mean of a latency distribution hides precisely the tail your users feel. Averages are banned on this course's dashboards for that reason.

#### Labels are a schema, and cardinality is the budget

A metric's identity is its name plus its full label set; each distinct combination is a separate time series that Prometheus must store and index. Series count multiplies across labels: 20 routes × 3 methods × 5 status classes = 300 series for one counter — healthy. Add `customer_id` with 40,000 values and the same counter wants 12 million series — an outage, caused by a label. Hence the rule, stated as Chapter 1 promised:


> ***Key points.***
>
> 
> Every label value must come from a small, bounded, known-in-advance set. Route **patterns** (`GET /orders/{id}`), never raw paths. Status **classes** (`5xx`), or individual codes — both bounded. Never order IDs, customer IDs, user names, free text, or error strings.
> 


Treat adding a label like adding a database column that multiplies your table: sometimes right, always deliberate.

#### expvar: the standard-library starting point

Per the programme's approach rule, note that Go ships `expvar`: it publishes variables (including some runtime counters) as JSON over HTTP. It costs nothing and is genuinely useful for a quick internal page. Its limits are the lesson: no label model, no histogram semantics, no ecosystem — no PromQL, no alerting rules, no Grafana panels. Prometheus's client is the production choice not because `expvar` is bad, but because detection needs the query and alert machinery around the numbers.

### Worked example: instrumenting the order API

The example instruments two endpoints with a counter (`http_requests_total`, labelled by route pattern, method, status class) and a histogram (`http_request_duration_seconds`, labelled by route pattern), serves six requests, then prints the scrape — the exact text Prometheus would pull.

```go
var (
	requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests by route pattern, method and status class.",
		},
		[]string{"route", "method", "status_class"},
	)
	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration by route pattern.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5},
		},
		[]string{"route"},
	)
)
```

The middleware wraps a `ResponseWriter` to capture the status code, derives the class, and records both instruments (full program in the course code folder, `ch05-ex1`). Real scrape output after three placements, two lookups and one 404 — abridged to the histogram tail and the counters:

```text
http_request_duration_seconds_bucket{route="GET /orders/{id}",le="0.005"} 2
http_request_duration_seconds_bucket{route="GET /orders/{id}",le="0.01"} 2
http_request_duration_seconds_bucket{route="GET /orders/{id}",le="0.025"} 2
http_request_duration_seconds_bucket{route="GET /orders/{id}",le="0.05"} 2
http_request_duration_seconds_bucket{route="GET /orders/{id}",le="0.1"} 3
http_request_duration_seconds_bucket{route="GET /orders/{id}",le="+Inf"} 3
http_request_duration_seconds_count{route="GET /orders/{id}"} 3
http_request_duration_seconds_bucket{route="POST /orders",le="0.005"} 0
http_request_duration_seconds_bucket{route="POST /orders",le="0.01"} 0
http_request_duration_seconds_bucket{route="POST /orders",le="0.025"} 2
http_request_duration_seconds_bucket{route="POST /orders",le="0.05"} 2
http_request_duration_seconds_bucket{route="POST /orders",le="0.1"} 3
http_request_duration_seconds_bucket{route="POST /orders",le="+Inf"} 3
http_request_duration_seconds_count{route="POST /orders"} 3
http_requests_total{method="GET",route="GET /orders/{id}",status_class="2xx"} 2
http_requests_total{method="GET",route="GET /orders/{id}",status_class="4xx"} 1
http_requests_total{method="POST",route="POST /orders",status_class="2xx"} 3
```

Read it as Prometheus would. Buckets are cumulative: of the three `POST /orders` observations, none finished within 5 ms, two within 25 ms, all three within 100 ms — consistent with the handler's 18 ms of stand-in work plus overhead on a shared machine. The counters split cleanly into the RED signals of the next chapter: rate (requests per second, from `rate()`), errors (the 4xx/5xx share), duration (from the histogram). Note what is **not** here: no order IDs, no customer names, no raw paths — the 404's series is `route="GET /orders/{id}"`, the pattern, so one million distinct missing orders still produce one series.

### Guided lab: Prometheus against the capstone

1. Add `/metrics` to the capstone order API with the counter and histogram from the example, on a **separate registry** (not the default) so you control exactly what is registered; expose it on the API's admin listener, not the public one.
2. Add Prometheus to the Compose stack: a `prometheus.yml` scraping the API and the inventory service every 15s, with the Compose service names as targets.
3. Generate traffic (your order-placement script from earlier courses) and confirm in Prometheus's own UI that the series arrive: query `http_requests_total` and watch it grow.
4. Record these three PromQL queries in the evidence pack, each verified against live data: request rate by route; error ratio over 5 minutes; p99 duration from the histogram.


> ***Guided lab.***
>
> 
> Prometheus shows your series with fresh samples, and the three queries return numbers that move when you generate traffic and stop when you stop.
> 


### Practice exercises

1. **(core)** Add a gauge `orders_inflight` incremented on handler entry and decremented on exit. Drive ten concurrent slow requests and show the gauge's value mid-flight in a scrape.
2. **(core)** A colleague instruments durations with a Summary "to get exact percentiles". Write the paragraph you would send back explaining why the team standard is Histogram, naming the aggregation scenario that decides it.
3. **(core)** Your histogram's tightest bucket boundary is 250 ms but the latency SLO is 300 ms. Explain what `histogram_quantile` can and cannot tell you about SLO compliance, and fix the bucket set.
4. **(stretch)** Estimate the series count of a proposed metric: `checkout_duration` labelled by route (12), payment provider (4), status class (5), and country (180). Show the arithmetic and your verdict.

### Common errors and pitfalls

- **Counting with a gauge.** A value that only ever increases is a counter; as a gauge you lose `rate()` semantics and reset detection, and every query becomes a lie of omission.
- **Raw paths and IDs as labels.** The cardinality explosion of the theory section, committed by one `WithLabelValues(r.URL.Path)`. Route patterns exist in your mux (GO106) — use them.
- **Buckets chosen by vibes.** Default buckets may bracket nothing you care about. Buckets are chosen around the latencies the business feels: fine-grained near the SLO, coarse in the tail.
- **Registering on the default registry from a library.** Libraries that call `prometheus.MustRegister` in `init` collide and panic in consumers. Libraries take a registerer as a parameter; applications own the registry.

### Session summary

Metrics detect: counters for events, gauges for states, histograms for distributions. Prometheus pulls them from `/metrics` and PromQL turns them into rates, ratios and percentiles. The schema discipline — bounded labels, route patterns, buckets around the SLO — is what keeps the system alive and the percentiles honest.


> ***Key points.***
>
> 
> - Counter counts, gauge states, histogram distributes. Summaries cannot aggregate; default to histograms.
> - Percentiles come from buckets; averages hide the tail and are banned here.
> - Labels are a multiplying schema. Bounded sets only — patterns, classes, never IDs.
> 


### Recommended videos

See the course video index for this session's verified recordings on Prometheus instrumentation, histograms and cardinality. This chapter stands alone without them.
