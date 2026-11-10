## Chapter 16 — Load Testing I: Method and Baseline

### Objectives and time budget

By the end of this session you can:

- Design a load test around an explicit workload model: open versus closed, arrival rate versus concurrency.
- Build repeatable load-test assets: vegeta target files, authenticated flows, seed data.
- Execute a baseline test and record it in a form another engineer can reproduce.
- State why this programme's load tester is vegeta, a Go tool, and what k6 trades differently.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on.

### Theory

#### The workload model is the test

A load test is an argument: "the system sustains X under conditions Y." Everything hinges on Y being stated and honest. The first design decision is the model:

- A **closed** model fixes the number of concurrent clients; each client waits for its response before sending the next request. Throughput becomes an **output**, and — fatally — when the system slows, the clients politely slow with it, so the test stops offering load exactly when the system is struggling. This is **coordinated omission**, named and dissected in the Gil Tene talk recommended below: the worst delays, unmeasured, by construction.
- An **open** model fixes the **arrival rate** (requests per second, offered whether or not earlier ones finished). Latency then includes queueing, overload shows up as growing latency and failures, and the numbers describe what users at that arrival rate would experience. vegeta is an open-model tool: `attack -rate=200` offers 200 requests per second regardless of responses.

Measure the system you have with the model that matches your question. Capacity questions ("how much can it take?") demand the open model; this course uses it throughout.

#### The test-design checklist

- **Data realism:** seed data at production-like volume and shape; a lookup against a 50-row table is a different system from the same lookup against 5 million rows. Your capstone's seed data is committed with the test assets for exactly this reason.
- **The full path:** authenticated requests (GO202's flow), real payload sizes, the read/write mix production shows — or a stated simplification of it.
- **Warm-up and steady state:** discard the first stretch (cold caches, cold pools, JIT-less Go still has lazy connections and page caches) and measure the plateau, not the ramp.
- **Environment honesty:** the load generator and the system under test should not share a machine in any test whose numbers you will quote; where they must (a laptop, this sandbox), the report says so in its first lines, and absolute numbers are treated as lower bounds.
- **One variable per run:** a baseline exists to be compared against; changing the data, the rate shape and the code between runs voids the comparison.

#### Why vegeta

vegeta is a Go program: target files in, constant-rate attacks out, results exportable as text, JSON or histograms. It honours the programme's Go-only rule, needs no scripting runtime, and its reports lead with the percentiles this course insists on. k6 is the industry-common alternative — more expressive scenarios, a real load-testing platform — scripted in JavaScript, which this programme's constraints exclude; know it exists, know why it is not used here, and lose no sleep over it in interviews: the method is identical, the syntax is a detail.

### Worked example: a baseline you can reproduce

The target (`ch16-ex1`) is a minimal order API of the capstone's shape — POST /orders runs one transaction (insert order, insert item) against PostgreSQL through a default pool. The baseline attack is open-model, one target, 50 requests/s offered for 30 s (the lab's learner run is 5 minutes; the verification run here is shorter and says so):

```sh
echo "POST http://127.0.0.1:8082/orders" | vegeta attack -rate=50 -duration=30s | vegeta report
```

```text
Requests      [total, rate, throughput]  1500, 50.03, 50.02
Latencies     [mean, 50, 95, 99, max]    45.23049ms, 15.187746ms, 129.011344ms, 214.498148ms, 739.476165ms
Bytes In      [total, mean]              25500, 17.00
Bytes Out     [total, mean]              0, 0.00
Success       [ratio]                    100.00%
Status Codes  [code:count]               201:1500
```

Read it as a baseline, not a boast. All 1,500 offered requests were served (throughput ≈ offered rate; success 100%). The distribution is the story: median 15 ms, p95 129 ms, p99 214 ms, worst 739 ms — a long tail even at this gentle rate, on a sandbox where the generator, the API and the database share throttled CPUs with other work. That tail, recorded now, is what Chapter 17 pushes against: as the rate steps up, watch where the p99 breaks away from the median — that divergence, not the peak rate, is the capacity story. Note also what the report cannot tell you: **why** the tail exists (the dashboard, traces and profiles of Chapters 6–12 answer that), and what the database actually committed (a row count — 67,737 load-test orders by the end of this chapter's verification runs — which the next chapter uses to make a point about timeouts).

### Guided lab: the capstone's load-test assets and baseline

1. Write the target set: order placement (authenticated), order lookup, and a read/write mix matching your capstone's shape. Commit targets, headers and the seed procedure to the repo.
2. Decide and write down the workload model: open, the baseline rate (start from the highest rate your dashboard says the system handles comfortably), the duration (5 minutes), the warm-up you will discard.
3. Run the baseline while watching the RED dashboard. Export the vegeta report (text and JSON) and the dashboard state at the plateau.
4. File the baseline results table in the evidence pack: rate, duration, success ratio, p50/p95/p99/max, environment note.


> ***Guided lab.***
>
> 
> A second engineer, given only your committed assets and the evidence-pack table, could re-run your baseline and expect the same shape. If they could not, the assets are not finished.
> 


### Practice exercises

1. **(core)** Convert a closed-model description ("50 virtual users, think time 1 s") into the open-model question it cannot answer, and state what its results would hide during a 10-second downstream stall.
2. **(core)** Your baseline's p50 is 15 ms and p99 is 214 ms at a trivial rate. Before any tuning: list three candidate causes, and the instrument that discriminates each.
3. **(core)** Write the environment-honesty paragraph for a test run on your laptop with generator and system co-located: what claims survive, what claims are void?
4. **(stretch)** Add a second target (order lookup by ID) at a 4:1 read:write ratio and show how the combined report's percentiles must be read per-target rather than merged.

### Common errors and pitfalls

- **Testing localhost triviality.** An endpoint that returns a constant string measures your network stack's loopback, not your service. Real work per request — queries, transactions — or the test is theatre.
- **Reporting the mean.** vegeta leads with percentiles for the same reason Chapter 5 banned averages; quoting its `mean` in a report is a tell that the report was not read.
- **The victory lap at peak rate.** A rate the system survives for 5 seconds says nothing about the hour. Steady state at plateau is the unit of evidence.
- **Load-testing production-shaped claims on toy data.** Fifty seed rows cache entirely in memory; the same query at production volume is a different system wearing its name.

### Session summary

A load test is a workload model, honest data, a warm-up, a steady state, and a percentile report — with the environment's limits stated up front. The capstone has a reproducible baseline. Next chapter spends it: step the rate until the SLO breaks, and name what broke.


> ***Key points.***
>
> 
> - Open model for capacity: the offered rate does not politely slow down.
> - Coordinated omission is the closed model's original sin — know the term and the mechanism.
> - A baseline is assets plus a table plus an environment note. Anything less is not reproducible.
> 


### Recommended videos

- **"How NOT to Measure Latency"** — Gil Tene (Strange Loop). The coordinated-omission argument from its author, with the percentile discipline this course keeps citing. Watch before Chapter 17. (Course video index.)
