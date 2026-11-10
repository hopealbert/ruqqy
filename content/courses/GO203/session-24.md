## Chapter 24 — Course project verification and architecture review

**Objectives.** Verify the restructured capstone against the project acceptance criteria end to end; conduct a structured self-review; prepare the architecture evidence for the Week 26 defence.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on.

### Theory: claims must survive contact with hypothetical change

Verification has two halves. The first is mechanical: does the submitted project satisfy its acceptance criteria, proven from a clean checkout — not from the developer's warmed-up working tree, with its cached builds, running containers and forgotten environment variables. Clean-checkout verification is a discipline: fresh clone, documented commands, Compose stack up, migrations applied, every suite run, the API exercised. Anything that only works on your machine, as currently arranged, does not yet work.

The second half is the architecture review proper, and its method is **costed hypothetical change**. Structure claims ("the details are replaceable", "rules live in one place") are unfalsifiable as slogans; they become evidence when priced against concrete changes. The review walks each boundary, then samples three realistic changes and estimates their cost now versus in the pre-course codebase:

+ **Add a field end to end** — a new line-level attribute (say, a discount code on each order line) from JSON to storage and back. In the pre-course code: handler, model (which is also the wire shape — so the change is accidentally an API change), SQL in two places, and float-era money handling. In the restructured code: DTO + mapping, domain `Line`, adapter SQL — three deliberate touches, each in its owning layer, and the API change is a **decision** visible in the DTO diff rather than a side effect of a struct.
+ **Add a notification on order placement** — email the customer when an order is placed. Before: inside the handler's transaction flow, entangled with response timing and rollback semantics (does a failed email roll back the order? the old code cannot even pose the question cleanly). After: a new driven port declared by the use case, one adapter, one composition-root line; the transactional question is posed exactly where it belongs, in the use case.
+ **Swap the cache** — replace Redis with an in-process cache for a small deployment. Before: cache calls were wherever the old code put them; the swap is a grep-and-pray. After: one new `Cache` adapter, proven against the existing Chapter 12 contract suite, wired by changing one line in `main`. This is the change the whole course was priced against, and it is the one to actually **perform** in the review if time allows — a swap executed beats a swap estimated.

Priced against the actual files, the same three changes:


| **Change** | **Before: files touched** | **After: files touched** |
| --- | --- | --- |
| Discount code on each order line | `handlers.go` (parse + rule), `model.go` (which is also the wire shape — the API changes whether you meant it or not), `store.go` (SQL in two places) | `internal/adapters/httpapi/httpapi.go` (DTO field + mapping), `internal/domain/order/order.go` (the `Line` gains the attribute), `internal/adapters/postgres/orders.go` (one column in the line write/read) — the API change is a visible DTO decision |
| Notification on order placement | `handlers.go`, inside the transaction flow — with the rollback question (does a failed email undo the order?) unanswerable from the code's shape | `internal/app/place_order.go` (declare the port, call it after commit), one new adapter file, `cmd/orders/main.go` (one wiring line) |
| Swap Redis for an in-process cache | A grep across `handlers.go` and `store.go` for every place caching leaked into — the before-service caches nowhere **systematically**, so the honest before-price is "unknown until searched" | One new `Cache` adapter beside `internal/adapters/memory/cache.go`'s pattern, proven against `internal/adapters/cachecontract`, plus one line in `cmd/orders/main.go` |


Note the discipline the table enforces: a change priced as "one line in `main`" is believable because the file is named and the reviewer can open it. "Easily changed" without a file name is a slogan, and this review exists to refuse slogans — including its own.

Assemble the before/after evidence pack from the course's own records — Sessions 1 and 19's measurements, the ADR set, the audit, the fitness-violation experiment, the migration log. And close with the course's limits stated plainly, because they are the truth: this structure is about to be stressed by distribution (GO204), deployment (GO205) and observability (GO206). Some decisions recorded in the ADRs will be revisited there — network boundaries will test the ports, environments will test the configuration system, tracing will test the logging boundaries. That is expected, and the ADRs are what make revisiting cheap: the future maintainers inherit the forces, not just the shape.

### Worked example: the reference evidence pack


| **Measure** | **Before (GO202 end state)** | **After (GO203 submission)** |
| --- | --- | --- |
| Packages | 1 | 13 listed by `go list ./...` |
| Go files | 6 | 34 |
| Transitive dependencies of the binary | 351 | 374 |
| Places touching the database handle | 6, via a package global | 0 globals; storage behind ports, built in `main` |
| `os.Getenv` sites | 2, at point of use | 0 outside `internal/config` |
| Test functions | 2 (one recording a known float defect) | 29 test functions; contract subtests 4 + 5 per adapter pair; 6-case error envelope |
| Domain + application test time | n/a — no such layers | ≈0.16 s combined |
| Full suite | requires the database for nearly everything | ≈11 s cold including compilation; integration layers need Compose, domain/app/config do not |
| Money representation | `float64` prices and totals | integer minor units + currency, in domain and schema |
| API error stability | — | GO202 contract and error envelope unchanged, proven by contract tests + leak scan |
| Dependency rules | convention | fitness function, green, with recorded violation experiment |
| Decision records | none | ADR-001…005 accepted |


Read the table adversarially, as your reviewers will: files and packages went **up** (that is Chapter 23's bill, and the audit records why it was worth paying **here**); dependencies went up slightly while their **reachability from the rules** collapsed to zero; the test count grew by an order of magnitude while the fast layers got faster than the old suite's quickest test. An evidence pack that shows only favourable rows is a brochure; this one shows the costs in the same table as the benefits, which is why it can be believed.

### Guided lab: clean-checkout verification and self-review

+ From a **clean checkout** of the capstone: bring up the Compose stack (PostgreSQL 17, Redis 8), apply migrations, build, and run every suite — domain, application, contracts, integration, fitness, and the GO202 API contract tests. Record the commands and their results verbatim.
+ Smoke the API end to end: health, place an order, read it back (detail and list), cancel it, and one error case per family from Chapter 15.
+ Perform the boundary walk and the three hypothetical changes from the theory; write cost estimates (files touched, layers touched, risks) for before and after, from your own records.
+ If time allows, execute the cache swap for real: implement the in-process `Cache` adapter, run the contract suite against it, rewire `main`, smoke again. Record the actual cost beside the estimate.
+ Assemble the evidence pack and score the project against the rubric in the Project chapter, dimension by dimension, with the evidence cited for each score. Optimism in self-scoring is expected and will be examined; accuracy is the graded skill.


> ***Guided lab.***
>
> 
> Clean-checkout verification passes end to end; the evidence pack is assembled from course records (not rewritten from memory); and the self-review scores every rubric dimension with cited evidence — including at least one dimension scored below full marks with a named reason.
> 


### Practice exercises

+ **(core)** Write the Week 26 defence brief: one page per ADR — the decision, the force that mattered most, the negative consequence you actually paid, and the evidence that would change your mind. Rehearse answering "why not flat?" and "why not a container?" from record, not from taste.
+ **(core)** Identify the first decision GO204 (distribution) is likely to stress in your structure, and write the paragraph you would add to its ADR when that day comes — as a **new** record, per Chapter 22's rules.
+ **(stretch)** Repeat the clean-checkout verification on a machine (or container) that has never built the project, following only your README. Every undocumented step you have to invent is a finding; fix the README, not your memory.

### Common errors and pitfalls

- **Verifying on the warm tree.** Cached builds and a long-running local database forgive sins a clean checkout will not. The submission is what a stranger can build.
- **Estimating changes you could execute.** The cache swap is an afternoon's proof; an estimate is an opinion. Where a claim can be executed inside the session, execute it.
- **Self-review as self-congratulation.** A rubric scored at full marks across all dimensions tells the examiners the review did not happen. The credible review finds its own weaknesses first.
- **Treating the course end as the structure's end.** The ADRs and fitness rules are a maintenance system, not a graduation display. What GO204/205/206 revisit should be **expected in writing** — this chapter's closing note is part of the submission.

### Session summary


> ***Key points.***
>
> 
> - Verification is from a clean checkout: Compose up, migrations, all suites, API smoke — the documented path or it does not count.
> - Architecture review prices structure against hypothetical change (a field end to end, a notification, a cache swap) before and after; executable claims beat estimated ones.
> - The evidence pack shows costs and benefits in the same table — packages and files up, global state and rule-reachability gone, decisions recorded.
> - The course's limits are part of the submission: GO204, GO205 and GO206 will stress these decisions, and the ADR set is what makes revisiting them cheap.
> 


### Recommended videos

- **GopherCon 2018: Kat Zien — How Do You Structure Your Go Apps** — Kat Zien (Gopher Academy), 46 min. [youtube.com/watch?v=oL6JBUk6tj0](https://www.youtube.com/watch?v=oL6JBUk6tj0) — Revisit the structure survey with a finished project in hand: the talk's closing criterion — structure chosen by the codebase's own pressures — is the standard your self-review is scored against.
- **Clean Code — Uncle Bob / Lesson 5** — Robert C. Martin (Coding Better World Together), ≈2 h 5 min. [youtube.com/watch?v=sn0aFEMVTpA](https://www.youtube.com/watch?v=sn0aFEMVTpA) — Watch 1:13:09, "fight for the architecture": the defence you are preparing for is an organisational act as much as a technical one, and it is won with recorded evidence.
