## Chapter 10 — SLIs, SLOs and Alerts That Page for Symptoms

### Objectives and time budget

By the end of this session you can:

- Define an SLI and an SLO for a real endpoint, and compute an error budget and burn rate by hand.
- Write Prometheus alerting rules that page on symptoms (error ratio, latency against the SLO) rather than causes.
- Route alerts through Alertmanager to a receiver, with a runbook link on every alert.
- Explain alert fatigue as a design failure, and the `for` duration as a noise control.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### Indicators, objectives, budgets

A **service-level indicator** (SLI) is a measured ratio that stands for user experience: successful requests ÷ total requests; requests under 300 ms ÷ total requests. An **objective** (SLO) sets the target over a window: 99.9% of POST /orders requests succeed over 30 days. The complement is the **error budget**: at 99.9%, one request in a thousand may fail — at 184,320 requests a day, 184 failures a day, every day, are **within objective**. The budget reframes reliability work: it is a resource to spend (on change velocity) and a limit that, when burning too fast, redirects effort to reliability. It also terminates arguments — "zero failures" is not an SLO, it is a refusal to prioritise.

**Burn rate** is how fast the budget is being consumed relative to the sustainable rate: burn rate 1.0× spends the budget exactly by window's end; 7× exhausts a 30-day budget in about four days. Alerting on burn rate (rather than on raw error counts) pages in proportion to **actual user harm over time**: a two-minute blip at 50% errors on a quiet endpoint may spend less budget than a day at 2%.

#### Page on symptoms, ticket on trends

Chapter 1's symptom/cause distinction becomes policy. **Page** (wake a human) only for user-visible pain in progress: error ratio breaching a threshold, latency past the SLO line, burn rate high over a short window. **Ticket** (look tomorrow) for trends: budget consumption ahead of schedule, capacity approaching the Chapter 17 knee. **Never page on causes**: CPU, a full disk on a replicated node, one dead instance behind a load balancer — those are the system's problems to absorb or a ticket's to schedule. Every page that did not need a human trains the human to ignore pages; alert fatigue is not a people problem, it is an alert-design problem.

Two mechanical controls do most of the work. The `for` duration requires the condition to persist before firing (a 30-second spike is weather; five minutes is climate). And every alert carries a **runbook link**: the annotation that turns "something is wrong" into Chapter 23's "do this" — an alert without a runbook is an interruption without a plan.

#### Alertmanager's place

Prometheus evaluates rules and fires alerts; Alertmanager owns what happens next: grouping (fifty instances of one failure become one notification), inhibition (a page for the API suppresses tickets for its dependencies), routing by severity label (page vs ticket receivers) and silences. In this course's stack it routes to a local receiver (a webhook you can watch, or a chat channel); the topology lessons transfer unchanged to PagerDuty-style services.

### Worked example: the arithmetic and the rules

Part 1 of the example (`ch10-ex1`) does the arithmetic for one day of POST /orders traffic — 184,320 requests, 1,290 failures — against a 99.9% 30-day availability SLO, on day 12 of the window:

```text
Availability SLI (today):      99.3001%
SLO target:                    99.9% over 30 days
Failures allowed by day 12:    461 (scaled to today's volume)
Failures so far today:         1290
Budget consumed (today alone): 279.9% of the pro-rata budget
Current burn rate:             7.0x (1.0x = exactly sustainable)
Verdict: PAGE — burning at more than twice the sustainable rate.
```

Read it slowly: a 99.3% day **sounds** respectable and is in fact a five-alarm event against a 99.9% objective — nearly three days' budget spent by midday. This gap between intuition and arithmetic is why SLOs exist.

Part 2 ships the alert rules as a Prometheus rule file and parses it in the same program, so a YAML slip is caught by running a check rather than by Prometheus refusing to start during an incident. The rules (abridged — full text in `rules.yaml` beside the example):

```yaml
groups:
  - name: order-api-slo
    rules:
      - alert: OrderAPIHighErrorRatio
        expr: |
          (sum(rate(http_requests_total{route="POST /orders",status_class="5xx"}[5m]))
            / sum(rate(http_requests_total{route="POST /orders"}[5m]))) > 0.05
        for: 5m
        labels: {severity: page}
        annotations:
          summary: "POST /orders 5xx ratio above 5% for 5m"
          runbook: "runbook#orders-failing"
      - alert: OrderAPISlowP99
        expr: |
          histogram_quantile(0.99, sum by (le) (rate(http_request_duration_seconds_bucket{route="POST /orders"}[5m]))) > 0.8
        for: 10m
        labels: {severity: page}
        annotations:
          summary: "POST /orders p99 latency above 800ms for 10m"
          runbook: "runbook#orders-slow"
      - alert: OrderAPIBurnRateFast
        # 1h 5xx ratio above 2% — twenty times the 0.1% budget rate
        for: 5m
        labels: {severity: ticket}
```

The check's real output:

```text
rule ok: group=order-api-slo alert=OrderAPIHighErrorRatio for=5m
rule ok: group=order-api-slo alert=OrderAPISlowP99 for=10m
rule ok: group=order-api-slo alert=OrderAPIBurnRateFast for=5m
```

Note the design choices: all three alerts are symptoms (error ratio, latency, burn), all read from Chapter 5's own series, each has a `for`, a severity, and a runbook anchor that Chapter 23 will make real. (In the lab, `promtool check rules` — shipped with Prometheus — performs the deeper validation, including PromQL syntax, on the learner's machine.)

### Guided lab: SLOs and a deliberate firing

1. Write two SLOs for the order API — availability and latency — with windows and targets, as a document in the capstone repo. Justify each target from what the system demonstrably achieves (Chapter 6's dashboard), not from aspiration.
2. Implement the three rules from the example against your real series names; validate with `promtool check rules`; load them into the Compose Prometheus.
3. Wire Alertmanager with two routes (page → a webhook receiver you run locally; ticket → a file/log receiver).
4. Fire one alert deliberately: drive the error ratio up (a test endpoint that 500s, or stop the inventory service and place orders) and watch the full path — rule pending through its `for`, firing, Alertmanager grouping, receiver delivery, resolution when the condition clears. File the record in the evidence pack.


> ***Guided lab.***
>
> 
> The evidence pack shows one alert's complete lifecycle with timestamps: pending, firing, delivered, resolved — plus the SLO document and the rule file as committed.
> 


### Practice exercises

1. **(core)** Compute by hand: an endpoint serves 2.4M requests in 30 days at 99.95% SLO and records 1,500 failures. Budget, consumption, verdict.
2. **(core)** A proposed alert pages when any single instance's CPU passes 90% for 1 minute. Rewrite the proposal as symptom-based alerting, and state what happens to the CPU signal (it does not disappear — where does it belong?).
3. **(core)** Choose `for` durations for: a payment-error-ratio alert on a low-traffic endpoint (3 orders/minute) and the same alert on checkout at 300/minute. Explain why one number cannot serve both.
4. **(stretch)** Add the multi-window burn-rate alert for the availability SLO (fast window 1h at 14.4×, slow window 6h at 6× — the standard recipe) as a recording-rule pair, and explain what the second window buys.

### Common errors and pitfalls

- **SLOs copied from a blog.** A 99.99% target on a system that achieves 99.5% produces a permanently exhausted budget and ignored alerts. Targets are set from measured reality plus an improvement step, then tightened as the system earns it.
- **Alerting on every cause "to be safe".** The safest-feeling configuration is the one that pages into deafness. Causes belong on dashboards and in tickets.
- *No `for`, instant pages.* Thresholds without persistence convert noise into adrenaline. If an alert has never fired falsely, check it can fire at all.
- **Runbook link to a wiki homepage.** The annotation must land on the specific procedure (Chapter 23 writes them), or the link is decoration.

### Session summary

SLIs measure user experience as ratios; SLOs set the target; the error budget turns reliability into arithmetic; burn rate pages in proportion to harm. Alerts fire on symptoms, persist through a `for`, route through Alertmanager, and land on a runbook. The capstone now not only shows its health — it says when to wake someone.


> ***Key points.***
>
> 
> - Budget = (1 − SLO) × volume. Burn rate 1.0× is sustainable by definition.
> - Page on symptoms, ticket on trends, never page on causes.
> - Every alert: a `for`, a severity, a runbook link — or it does not ship.
> 


### Recommended videos

See the course video index for this session's verified recordings on SLI/SLO practice and error budgets from site-reliability engineering sources. This chapter stands alone without them.
