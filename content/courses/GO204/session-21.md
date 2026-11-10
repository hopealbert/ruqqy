## Chapter 21 — Monolith versus Microservices: The Judgement Session

### Objectives and time budget

Time: 2 hours — 50 minutes theory, 70 minutes hands-on (structured debate and ADR writing). By the end you can: state when distribution pays and when it taxes; recognise the distributed monolith — the failure mode that has all the costs and none of the benefits; and defend, in writing, an architecture for the capstone's next stage.

### Theory

#### What distribution actually costs, now that you have paid it

Four weeks ago the fallacies were a list. Now each has a receipt: schema governance and breaking-change checks (Session 2) because services deploy independently; an error-model contract (Session 4) because failures cross process boundaries as codes, not exceptions; deadline budgets (Session 5) because latency compounds across hops; and an entire week of machinery — dedup stores, outboxes, DLQs, reconcilers — because effects must survive duplication and partial failure. None of that machinery exists inside one process: a monolith's function call cannot partially fail, its transaction can span the whole operation, and its "exactly-once" is a `COMMIT`.

That is the honest price list. Distribution buys: independent deployment and scaling of parts; fault isolation between parts; team autonomy at scale; and technology fit per part. The judgement question is never "monolith or microservices?" in the abstract — it is "for **this** system, **this** team, **this** year, do the buys exceed the price?"

#### The modular monolith

Between "one tangled binary" and "forty services" sits the architecture this course's evidence points most teams to first: the **modular monolith** — one deployable, internally divided into modules with enforced boundaries (separate packages, no cross-module table access, calls through interfaces). It banks most of the organisational benefit (ownership, comprehensibility) at almost none of the distributed price: in-process calls, one transaction manager, one deployment. Its modules' interfaces are drawn where service boundaries **would** go, so extraction later is a deployment change, not a rewrite. GO203 built the capstone this way — hexagonal modules in one process. This course's services exist because the course is **about** distribution; that is a curriculum reason, not a production recommendation, and saying so plainly is part of the session.

Extraction triggers — the honest list: a module needs independent scaling (different load shape); independent deployment cadence (its team is blocked by the shared release); fault isolation with a real blast radius; or a hard boundary (compliance, data residency). "The codebase feels big" is not a trigger; "the payments module must deploy without storefront downtime windows" is.

#### The distributed monolith

The failure mode to recognise on sight: services that must deploy together, call each other synchronously in long chains, share a database, and version in lockstep. It pays the full price list — partial failure, schema governance, deadline budgets — for **none** of the buys: no independence, no isolation, no autonomy. Its symptoms in this course's vocabulary: chains where one `Unavailable` takes down five user journeys; a "service" whose every change requires a coordinated release; events that are really RPCs (Chapter 9). The test from the recommended video is the quickest diagnostic: **if two components must deploy together, the boundary between them is wrong** — merge them or redesign the boundary until they do not.

#### Availability arithmetic

Distribution also multiplies failure domains arithmetically. A synchronous chain of n services, each 99.9% available, answers successfully at most 0.999^n of the time: five hops ≈ 99.5% — the chain is **less** available than its weakest member. Asynchrony (Chapter 9) is how you buy availability back: queues absorb a hop's outage into delay instead of failure, which is precisely the capstone drill's result (orders accepted while inventory was down). The ADR you write today must do this arithmetic for its design, with real numbers, not adjectives.

### Worked analysis: the capstone, judged

The capstone as built: an order API (REST edge), an inventory gRPC service, an order pipeline on JetStream, worker services, PostgreSQL. Judged coldly:

- **Inventory as a service:** defensible. It has a distinct scaling shape (read-heavy, latency-sensitive), a crisp contract, and its outage mode is designed (accept-and-reconcile) rather than accidental. The ADR's availability maths: checkout path availability = API × inventory for the **synchronous** stock check — which is why the milestone's policy degrades to `accepted_pending_stock` instead of failing: the design **spends** complexity to remove inventory from checkout's availability product.
- **The order pipeline as events:** defensible. Multiple consumers, replay requirements, outage absorption — Chapter 9's criteria, met.
- **What would NOT be defensible:** splitting fulfilment's steps (pick, pack, ship) into three synchronous services; a separate "pricing service" called inline by checkout with no degradation policy; a shared database between order API and workers "temporarily". Each is a distributed-monolith symptom with a name from this course.
- **The modular-monolith counterfactual:** for a two-person team at 1/50th of the volume, the honest recommendation is GO203's shape — one process, hexagonal modules, in-process events — extracting inventory only when its scaling or cadence demands it. The course's build is the **rehearsal** that makes that judgement informed rather than timid.

#### The availability product, tabulated

For a synchronous chain of $n$ hops each at availability $a$, the ceiling is $a^n$. With $a = 99.9\%$:


| **Hops** | **Ceiling** | **Failed requests per 100,000** |
| --- | --- | --- |
| 1 | 99.90% | 100 |
| 2 | 99.80% | 200 |
| 3 | 99.70% | 300 |
| 5 | 99.50% | 499 |
| 8 | 99.20% | 797 |
| 10 | 99.00% | 996 |


Read the last column as a business sentence: a ten-hop synchronous chain of individually excellent services fails one request in a hundred. Every hop must therefore be **bought** — with independence, isolation or fit — or removed from the synchronous path by asynchrony or a degradation policy. There is no third option; there is only arithmetic.

### Guided lab: the debate and the ADR

+ Availability arithmetic: compute the end-to-end availability of (a) the capstone's synchronous checkout chain as built, using stated per-service figures you choose and defend; (b) the same path with the inventory check degraded to accept-and-reconcile. Express both as expected failed checkouts per 100,000.
+ Structured debate: two positions — "Extract payments next" vs "Keep payments a module for another year" — each argued **only** with course mechanisms (extraction triggers, availability products, the price list). Fifteen minutes per side, then swap sides for five. (Solo learners: write both cases, then the rebuttal of your own preferred side.)
+ Write the capstone ADR (assessed): "The next boundary" — context, the trigger analysis, the availability arithmetic, the decision, the consequences (including the Week 3 machinery the decision obliges you to build or lets you avoid). Peer-review it against the rubric: an ADR without numbers is an opinion. The format is the skeleton generated in Chapter 3 (title, context, decision, consequences); GO203 Session 22 formalises the checklist.
+ Distributed-monolith audit: take the checklist of symptoms and audit the capstone honestly. File any true positives as issues with the fix (merge, async-ify, or add a degradation policy).


> ***Guided lab.***
>
> 
>   Checkpoint: your ADR contains the availability product with numbers, names its extraction trigger (or its absence), and survives the deploy-together test for every boundary it keeps.
> 


### Practice exercises

- **Core:** A startup with 3 engineers, 200 orders/day and one deploy a week proposes 9 microservices "to be ready to scale". Write the review: which services survive your trigger analysis, what the other 8 become, and the one metric that would change your answer.
- **Core:** Your monolith's checkout module and reporting module share tables. Reporting's month-end queries are slowing checkout. Extraction, read replica, or module-internal separation? Argue with blast radius and the price list.
- **Stretch:** Take a system you know (or the film of one in a postmortem you can find) that became a distributed monolith. Map each symptom to the session it violates, and identify the cheapest single change that would have bought back one real benefit of distribution.

### Common errors and pitfalls

- **Resume-driven architecture.** Services chosen because the technology is fashionable or familiar from a larger employer's context. The price list is paid by your team, at your scale.
- **Boundaries drawn by entity, not by change.** One service per noun (orders, customers, products) guarantees lockstep change. Boundaries follow deployment cadence, scaling shape and blast radius.
- **Counting services as progress.** The metric is independent deployability and isolated failure. Ten services that ship together are one monolith with network latency.
- **Forgetting the arithmetic.** Every synchronous hop multiplies availability down. If the ADR lacks the product, the availability claim in it is unfounded.

### Session summary

Distribution is a purchase: the buys are independence, isolation and fit; the price is this entire course. The modular monolith banks most benefits cheaply for most teams; extraction is justified by named triggers, not by size or fashion; and the distributed monolith — all price, no buys — is recognised by the deploy-together test. The capstone's remaining sessions now integrate everything into the milestone, with this session's judgement as its frame.


> ***Key points.***
>
> 
>   - Price of distribution = partial failure machinery + schema governance + deadline budgets + multiplied failure domains.
>   - Modular monolith first; extract on triggers: scaling shape, deploy cadence, blast radius, hard boundaries.
>   - Deploy-together = wrong boundary. That is the distributed-monolith test.
>   - Availability of a synchronous chain is the **product** of its hops; asynchrony and degradation policies are how you buy it back.
> 


### Recommended videos

- **Microservices Myths: 5 Mistakes That Build a Distributed Monolith** — Code Story, 3:18 — https://www.youtube.com/watch?v=plrlNyg345c — The distributed-monolith test in three minutes: if two services must deploy together, the boundary is wrong.
