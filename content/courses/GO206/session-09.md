## Chapter 9 — One Investigation, Three Pillars: The Seeded-Fault Hunt

### Objectives and time budget

By the end of this session you can:

- Run the investigation loop — dashboard, trace, logs — in order, under time pressure, without reading code first.
- Carry one identifier (the trace ID) across all three pillars to join the evidence.
- Write an incident finding another engineer can verify from the artifacts alone.

Time budget: about 2 hours — 30 minutes theory, 90 minutes hands-on. This is a lab-led session; the theory is a method, and the method is the content.

### Theory

#### The triage order, and why it is an order

Incidents invite thrashing: five tabs, three hypotheses, code open before evidence. The loop from Chapter 1 exists to impose an order, because each pillar answers the question the previous one raises:

1. **Dashboard (what, where, since when).** Metrics scope the symptom: which service, which endpoint, what changed, when did it start. You leave this step with a **scoped symptom** — "POST /orders p99 up from 40 ms to 1.5 s since 14:03" — not a cause.
2. **Trace (which hop).** Take one affected request's trace (from a log line's trace ID, or by searching Jaeger for slow traces on that operation). The waterfall localises: the time or the error sits in one span.
3. **Logs (why).** With the trace ID and the guilty hop known, the logs for that request and service explain the cause: the error text, the retry count, the downstream's complaint.

Skipping steps is the classic failure. Jumping from dashboard to code produces a plausible story untested against evidence (Chapter 6's misconception: metrics cannot tell you why). Starting in logs produces a haystack search with no scope. The order is the skill.

#### The connective tissue

The loop only works because of plumbing laid in earlier chapters: trace IDs inside log records (Chapter 7), correlation across services (Chapter 4), dashboards whose panels are RED-shaped so "what and where" is a five-second read (Chapter 6). In trace backends, **exemplars** — metric data points annotated with the trace ID of one contributing request — automate step 1→2; where your stack supports them, one click moves from a latency spike to a representative trace. The manual discipline comes first in this course because it works on every stack, including the one in front of you during an interview.

#### Writing findings that survive scrutiny

The deliverable of an investigation is a write-up a second engineer can **verify**: symptom (with the query or panel), localisation (the trace ID and the span, with durations), root cause (the log evidence), and the fix or mitigation. Claims without artifact references are opinions; in the lab, and in Chapter 24's defense, an unreferenced claim scores as not done. The form matters professionally too: this document is what the next on-call reads at their 3 a.m.

### Worked example: two faults, one method

The example program (`ch09-ex1`) is a variant of the order API with two seeded faults of the kinds the lab plants in capstones: orders for one product run a database step that takes 1.5 s inside the database (a `pg_sleep` stand-in for a bad plan, so the cost is real), and large orders fail against a "fraud check". It places one healthy order and one of each faulty kind. The evidence, exactly as an investigator receives it:

Client view — one success that "felt slow" is indistinguishable at the status line from a fast one:

```text
client:  -> 201 Created
client: ?fault=slow -> 201 Created
client: ?fault=fraud -> 402 Payment Required
```

Step 1, scope: the duration histogram (Chapter 5) separates them — one order near 4 ms, one at 1.5 s, one fast failure. Step 2, localise — the spans, with durations computed from the export:

```text
POST /orders                        dur=      4.2 ms  trace=04b7d250
SELECT stock FROM go206_products    dur=   1504.4 ms  trace=b994c6bc
POST /orders                        dur=   1504.5 ms  trace=b994c6bc
SELECT stock FROM go206_products    dur=      0.6 ms  trace=08494ba6
POST /orders                        dur=      0.8 ms  trace=08494ba6
```

The slow request's story is complete in two lines: of its 1504.5 ms, 1504.4 ms sit inside the database span. The bottleneck is not "the service is slow"; it is **inside that statement's execution**, and the next action (look at the query and its plan — GO201's craft) is determined. Step 3, explain — the failing order's logs, selected by its trace ID:

```text
{"level":"ERROR","msg":"fraud check rejected order","trace_id":"08494ba6a0e619bff839b65eafe4dc3d","total_pence":75000,"reason":"provider timeout after 3 attempts"}
```

Cause, from the record: the downstream provider timed out after retries — a dependency failure, not a code bug, and the mitigation class (Chapter 20's timeouts and Chapter 21's breaker) is already implied. Note that at no point did the investigation read the handler's source. That is the discipline the lab grades.

### Guided lab: the seeded-fault hunt

Your tutor environment (or a partner learner) introduces two faults into the capstone stack from the course fault menu — for example a slowed query, a downstream that errors intermittently, a worker that stalls — without telling you which.

1. Detect: from the dashboard alone, write the scoped symptom (service, endpoint, signal, start time).
2. Localise: obtain one affected trace; name the guilty span and its share of the request.
3. Explain: from logs selected by trace ID, state the root cause with the record quoted.
4. Write the incident report in the evidence pack: symptom, localisation, cause, evidence references, proposed fix.


> ***Guided lab.***
>
> 
> The report's every claim points at an artifact (panel/query, trace ID, log record). Investigations that read code before completing steps 1–3 are restarted — the method, not the answer, is the milestone skill.
> 


### Practice exercises

1. **(core)** Repeat the worked example's investigation against the **healthy** order's trace (04b7d250…) and write the two-sentence "no fault found" report, with evidence, that an on-call would file.
2. **(core)** A dashboard shows the inventory service's error ratio at 30% but the API's at 0.1%. Explain how both are true and which pillar resolves the discrepancy first.
3. **(core)** Write the exemplar paragraph: describe, for your capstone's stack, what would have to be true for a click on the latency panel to open a trace, and what you do when it is not true.
4. **(stretch)** Time yourself: run the full loop on a partner's freshly seeded fault and log elapsed time per step. Which step dominates, and is it a tooling gap or a habit gap?

### Common errors and pitfalls

- **Root-causing from the dashboard.** The dashboard says what and where in aggregate. "The database is slow" read off a CPU panel is a guess wearing a uniform.
- **Losing the ID.** Copying a duration but not the trace ID severs the chain; the next pillar starts from zero. Every note in an investigation carries the ID.
- **Fixing before explaining.** Restarting the service "to clear it" destroys the evidence and guarantees a sequel. Capture first, mitigate second, unless users are actively harmed — and say so in the report when you do.
- **A write-up of conclusions.** "Database was slow, restarted, fine now" teaches the next on-call nothing. Evidence-linked findings are the professional artifact.

### Session summary

The investigation loop is a method with a strict order — metrics scope, traces localise, logs explain — joined by one identifier and finished with a verifiable write-up. Every earlier chapter existed to make this hour possible.


> ***Key points.***
>
> 
> - Dashboard → trace → logs, in that order; each step's output is the next step's input.
> - The trace ID is the thread: it appears in notes, panels, searches and the report.
> - A finding is a claim plus its artifact. Unreferenced claims are not findings.
> 


### Recommended videos

- **Debugging Go Applications** — Matt Boyle (Cloudflare). A live investigation that adds logs, metrics, pprof and tracing to one misbehaving application, in essentially this chapter's order. (Course video index.)
