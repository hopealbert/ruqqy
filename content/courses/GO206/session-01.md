## Chapter 1 — Observability from First Principles: Auditing the Capstone

### Objectives and time budget

By the end of this session you can:

- Distinguish monitoring from observability, and say which question each one answers.
- Name the three pillars — logs, metrics, traces — and state what each is for and what each cannot do.
- Establish a telemetry baseline for a real system: what it can answer today, and what it cannot.
- Run the investigation loop — detect, localise, explain — that this whole course follows.

Time budget: about 2 hours — 45 minutes theory, 75 minutes hands-on (the audit of your capstone).

### Theory

#### Monitoring answers questions you predicted; observability answers questions you did not

Monitoring is the practice of collecting predefined signals and watching them against expectations: CPU under 80%, error rate under 1%, disk not full. It is excellent at telling you that something you already worried about is happening. Its weakness is built into its strength: the dashboard only contains the questions someone thought to ask in advance.

Observability is a property of the system itself: whether the signals it emits are rich enough that you can work out what is happening inside it when something new goes wrong — a failure nobody predicted, in a combination nobody tested. A system is observable when, during an incident at 3 a.m., you can ask a question you have never asked before — "which customers' orders were slow in the last ten minutes, and which step made them slow?" — and answer it from the system's output, without deploying new code to find out.

This course builds that property into your capstone, the e-commerce order system you have been growing since GO201: an order API, a gRPC inventory service, a NATS-based order pipeline with a worker, PostgreSQL and Redis. By the end of the course you will be able to follow one order through every component, prove where the system saturates under load, and show it surviving failures. This first session establishes where you are starting from — honestly, which for most systems means: nearly blind.

#### Symptoms and causes

Every investigation in this course separates two kinds of question:

- **Symptoms** are what a user experiences: requests are failing, responses are slow, orders are stuck. Symptoms are what you alert on, because they are what matters.
- **Causes** are why: a connection pool is exhausted, a query plan changed, a downstream service is timing out. Causes are what you fix.

Confusing the two is the most common beginner error in production work. Alerting on causes ("CPU above 90%") pages you for events users never felt, and stays silent during real outages whose cause you did not think to alert on. Session 10 turns this into alerting rules; the discipline starts here: dashboards lead with symptoms, and causes are what you go and find.

#### The three pillars

Each pillar answers a different kind of question, and none substitutes for the others:


| **Pillar** | **What it is** | **The question it answers** |
| --- | --- | --- |
| Logs | Timestamped records of individual events, ideally structured | "Why did **this** order fail?" — the detail of one event |
| Metrics | Numerical measurements aggregated over time and dimensions | "**How many** are failing, and since when?" — trends, rates, the shape of a problem |
| Traces | The recorded path of one request across services, as timed spans | "**Where** did this request spend its time?" — which hop is slow |


Metrics tell you **what** and **where in aggregate**; traces tell you **where for this request**; logs tell you **why**. Session 9 makes you run all three in sequence on a seeded fault, and fails any investigation that tries to root-cause from a dashboard alone.

#### Why "add more logs" fails

The instinctive response to blindness is volume: log more lines, in more places. It fails for three mechanical reasons. First, **search**: a million unstructured lines are not an answer to anything — if the operator cannot filter by order, customer or request, the relevant line is buried. Second, **correlation**: in a multi-service system one order produces lines in four components; without a shared identifier there is no way to know which lines belong together. Third, **cost and noise**: logs that record everything record mostly success, and the one failure line drowns. The fix is not more logs; it is structured logs (Chapter 2), carrying a correlation ID (Chapters 3–4), written at disciplined levels.

#### Cardinality, in one paragraph

You will meet cardinality properly in Chapter 5, but the one-paragraph version belongs here because it shapes every design decision in Week 1. A label or field's cardinality is the number of distinct values it takes. `status_code` has a handful; `order_id` has millions. Metrics systems store one time series per label combination, so high-cardinality labels explode metric storage — order IDs in metric labels are the classic way to take a Prometheus server down. Logs and traces, by contrast, are built for high-cardinality detail. Rule of thumb for the whole course: **metrics get low-cardinality dimensions; the high-cardinality story lives in logs and traces, joined by IDs.**

#### The investigation loop

Every incident in this course is worked the same way:

1. **Detect** — a metric or alert says a symptom exists and scopes it (which service, which endpoint, since when).
2. **Localise** — a trace shows which hop of one affected request is slow or failing.
3. **Explain** — logs for that request and hop give the cause.

Detect, localise, explain. Chapters 2–8 build the tooling pillar by pillar; Chapter 9 runs the loop under time pressure.

### Worked example: the capstone as found

Before instrumenting anything, look at what an uninstrumented order flow can tell you. This example is a single-file distillation of the capstone's order placement as it typically exists after GO204 — correct, tested, and almost mute. It processes four orders through inventory and payment steps, with the only telemetry being `fmt` lines.

```go
// Chapter 1, Example 1 — the capstone as found: an order flow whose only
// telemetry is unstructured fmt logging. Run it, then try to answer the
// three questions printed at the end from the output alone.
package main

import (
	"fmt"
	"math/rand"
	"time"
)

func checkInventory(sku string) bool {
	time.Sleep(time.Duration(rand.Intn(30)) * time.Millisecond)
	return true
}

func chargeCard(orderID int, pence int) error {
	time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
	if orderID == 3 {
		return fmt.Errorf("card declined")
	}
	return nil
}

func placeOrder(id int, sku string, pence int) {
	fmt.Printf("placing order %d\n", id)
	start := time.Now()
	if !checkInventory(sku) {
		fmt.Println("no stock, sorry")
		return
	}
	if err := chargeCard(id, pence); err != nil {
		fmt.Println("payment failed:", err)
		return
	}
	fmt.Printf("order %d done in %v\n", id, time.Since(start).Round(time.Millisecond))
}

func main() {
	for i := 1; i <= 4; i++ {
		placeOrder(i, "SKU-7", 1200)
	}
	fmt.Println()
	fmt.Println("Now answer from the output above:")
	fmt.Println("1. Which step of order 3 failed, and after how long?")
	fmt.Println("2. What was the slowest step across all four orders?")
	fmt.Println("3. How many orders failed in total — and would an operator")
	fmt.Println("   grepping for the word 'error' find them?")
}
```

Real output from running it in the verification sandbox:

```text
placing order 1
order 1 done in 103ms
placing order 2
order 2 done in 67ms
placing order 3
payment failed: card declined
order 4 done in 53ms
placing order 4
```

Notice three things, because they are the whole argument of this chapter. First, the output is not even in the order you would expect when components interleave in a real system — here, one `fmt.Println` in `main` landed between order 3's lines and order 4's start because the final summary print races nothing but still confuses the eye; in a concurrent service, lines from different requests interleave arbitrarily. Second, question 1 is unanswerable: you know payment failed for order 3, but not after how long, because the elapsed time is only printed on success. Third, question 3 is a trap: there is no occurrence of the word "error" anywhere — the failure is recorded as "payment failed", a phrase an operator would have to already know to grep for. And question 2 — the slowest **step** — cannot be answered at all: only whole-order durations exist, and only for successes.


> ***Watch out.***
>
> 
> This is not a straw man. Most real systems' logging looks like this: written for the developer watching a terminal, not for an operator answering questions under pressure. The audit in the lab below usually finds the capstone in the same state.
> 


### Guided lab: the telemetry audit

Work on your own capstone, in its Block 5 state (order API, inventory service, pipeline worker, PostgreSQL, Redis).

1. Start the full Compose stack. Place one order through the API and let it flow to completion in the worker.
2. Collect every line of output that order produced, from every component. Note which component produced each line and what identifiers it carries.
3. Now write down, for each of these questions, whether you can answer it from the telemetry alone, and what it cost you to try: Which orders failed in the last hour, grouped by reason? What was the slowest step of the slowest order today? Is the inventory service slower than yesterday? How many orders are stuck between the API and the worker right now?
4. Catalogue the current state per component: what it logs, in what format, at what levels; whether `/metrics` or anything equivalent exists; whether any request carries an ID between components.


> ***Guided lab.***
>
> 
> You have a gap list in which every question from step 3 is marked answerable or not, with the missing signal named for each "not" (no structure, no shared ID, no metrics, no timing). That list is the first entry in your evidence pack — it is the "before" picture the rest of the course is judged against.
> 


5. Turn the gap list into an instrumentation plan ordered by the investigation loop: first the signals that detect (metrics), then localise (traces), then explain (structured, correlated logs) — in practice this course builds logs first because correlation IDs designed now become the trace IDs later.

### Practice exercises

1. **(core)** Take any service you have written before this programme. List five questions an operator would ask during an incident, and mark which its current output can answer. Write the gap list in the same format as the lab.
2. **(core)** Classify each of these as symptom or cause: "p99 latency on POST /orders above 800 ms"; "PostgreSQL CPU at 95%"; "checkout error rate at 4%"; "connection pool wait queue non-empty"; "worker is 2,000 jobs behind". For each cause, name the symptom it would eventually produce.
3. **(core)** A colleague proposes putting `customer_id` on every log line **and** every metric label "so we can slice everything by customer". Explain, in a paragraph, which half of the proposal is sound and which half is dangerous, and why.
4. **(stretch)** Your capstone processes an order in four components. Sketch — on paper — the minimum set of signals that would let you answer "where did order 88123 spend its time?" end to end. Keep it; Chapter 8 will ask you to compare it with what you actually built.

### Common errors and pitfalls

- **Treating a dashboard as the investigation.** A red panel tells you a symptom exists. Learners who stay on the dashboard guessing causes burn the incident clock; the loop exists to move you to traces and logs quickly.
- **Logging for the developer, not the operator.** Output that only makes sense with the source code open beside it ("here", "got here 2", a bare number) is the default failure mode of `fmt.Println` debugging that escaped into production.
- **Counting on grep.** If finding a failure depends on knowing the exact words the code happens to print, the failure is effectively unlogged. Structure (Chapter 2) is what makes failures findable by field, not by phrase.
- **Planning to "add observability later".** Retrofitting correlation across services you do not control the release order of is far harder than building it in. This course goes last in the programme precisely so the capstone can still be changed freely — do not waste that.

### Session summary

Observability is the property of being able to answer unanticipated questions from a system's output; monitoring only answers anticipated ones. Logs, metrics and traces are complementary: metrics detect, traces localise, logs explain. The audit of your capstone gives you the gap list and instrumentation plan — the baseline every later chapter improves, and the first artifact of your evidence pack.


> ***Key points.***
>
> 
> - Symptoms are what users feel and what you alert on; causes are what you go and find.
> - Metrics = what/where in aggregate; traces = where for this request; logs = why.
> - Volume is not observability. Structure, correlation and restraint are.
> - High-cardinality detail belongs in logs and traces, never in metric labels.
> 


### Recommended videos

- **Charity Majors — Observability and the Glorious Future** — Charity Majors (Philly ETE). Watch for the argument that tooling built for predictable, single-server systems fails on distributed ones, and what "instrument your code as you write it" means in practice. (Link in the course video index; verify duration on the video page.)
