## Chapter 23 — When NOT to: the over-engineering audit

**Objectives.** Evaluate hexagonal cost and benefit against service size, team size, lifespan and change rate; critique over-engineered Go code; simplify one real thing.

**Time budget.** About 2 hours: 40 minutes theory, 80 minutes hands-on. **Weekly checkpoint quiz 4** closes the session.

### Theory: the bill, itemised — and the break-even

This course has spent three weeks building structure. This chapter does the accounts, because a structure that cannot survive its own audit is a religion, not an engineering choice. The costs of the hexagonal shape, itemised from the reference build's real numbers:


| **Cost** | **Measured in the reference restructure** |
| --- | --- |
| Packages and files to navigate | 1 package / 6 Go files → 13 packages / 34 Go files |
| Transitive dependencies in the binary | 351 → 374 (Chapter 4: the rise is aiming, not bloat — but it is not free either) |
| Mapping code at boundaries | DTO mapping in the HTTP adapter, row↔aggregate translation in the PostgreSQL adapter, JSON shape in the cache decorator — each small, none zero |
| Interfaces awaiting a second implementation | 8 ports declared in `app`; 2 proven against two implementations by contract suites; the rest justified by tests-as-consumers or dependency-rule protection — each must answer for itself below |
| Indirection for a new reader | A rule change now requires knowing which of domain/app/adapter owns it before the first edit |


Against the bill, the benefit side, stated as break-even reasoning rather than faith. Hexagonal structure pays when: **details genuinely change** (a second storage engine, a second transport, a provider swap — real prospects, not horoscopes); **the core is long-lived and frequently modified** (rules churn monthly for years — the domain's isolation compounds); or **the core must be testable without infrastructure** at a scale where slow tests become the bottleneck. It **taxes**: honest CRUD services (few rules to protect — the structure guards an empty room), prototypes (the code's lifespan is shorter than the structure's payback period), and short-lived internal tools. The Semester 1 task manager is the standing evidence: Chapter 2 restructured it into `cmd/` + `internal/` as an exercise — and its honest final shape for a tool of its size is **flatter than the capstone's**, because its rule count and change rate never cross the break-even. Layout follows the economics; the course's own exercises are not exempt.

One more framing, because it decides real arguments: the **modular monolith is the default end-state, not a failure to distribute.** This course's restructured capstone — one deployable, honest internal boundaries, executable rules — is a legitimate production architecture for a large class of real systems. Whether to split it into services is a separate decision with separate, much larger costs (network boundaries, distributed consistency, operational surface), and it belongs to GO204. "We can distribute it later for free" is misconception 9; boundaries inside a monolith are cheap to move precisely because they are not network boundaries.

### Worked example: auditing the reference restructure

The audit applies the checklist to the course's own build. Each port and pattern must produce its earning evidence or be simplified:


| **Item** | **Evidence** | **Verdict** |
| --- | --- | --- |
| `OrderStore`, `ProductStore` | Two implementations each (PostgreSQL + memory fake), one contract suite passing against both (Chapter 12). | Keep — proven |
| `Cache` | Two implementations, contract suite, decorator in production wiring. | Keep — proven |
| `InventoryChecker`, `Pricer` split from `ProductStore` | One implementation today; the split costs nothing (same adapter satisfies all three) and names the use case's actual needs; an external pricing service is a named prospect from Chapter 4's stretch work. | Keep — cheap, honest |
| `UnitOfWork` | One real implementation; the fake is a pass-through. Earns its place by Chapter 9's case (c): without the port, the application names a pgx transaction type and the dependency rule breaks. | Keep — boundary protection |
| `IDGen` | One production implementation (time-based); the test fake (`SeqIDs`) is used across application, HTTP and integration tests for deterministic assertions. Weakest case in the set — a function value could carry this. | Keep, flagged — re-audit if test usage shrinks |
| Read/write split (order list) | Measured ≈19× on a 50-order list (Chapter 18); agreement test in place. | Keep — measured |
| `DBConfig.StatementLogOff` field | Defined in the config struct; **never read anywhere in the program.** Dead configuration surface — an operator can set nothing with it and a reader cannot tell. | **Simplify — removed** |


The last row is the audit's proof of seriousness: a small, real over-application found in this course's own reference code — a configuration field that exists because a shape was copied forward without a consumer. It is removed in one commit whose message says exactly that. Audits that find nothing are not audits; they are tours. Note also what the audit does **not** do: it does not flatten the domain because "the service is small" — the capstone's rule count, change rate and lifespan are the evidence, and they cross the break-even the task manager does not. Same checklist, opposite verdicts, both honest: that is the skill the session certifies.

### Guided lab: audit your own capstone

+ Run the audit checklist over your restructured capstone: every port (earning case, implementations, contract coverage), every pattern (read split, config layers, fitness rules), every boundary mapping — with numbers where numbers exist (file/package counts, dependency counts, mapping function count from Chapter 6's exercise).
+ Re-examine the Semester 1 task manager's final shape with the same checklist. Record the verdict the economics dictate, even if it is "flatter than we left it".
+ Produce one simplification: a real removal or flattening in your capstone, committed separately with its reasoning — **or**, if every candidate survives scrutiny, the evidence-backed no-change note that shows the scrutiny happened (per-item evidence, as in the reference audit table).
+ **Weekly checkpoint quiz 4** follows.


> ***Guided lab.***
>
> 
> The audit note exists with per-item evidence and verdicts; one simplification commit (or the evidence-backed no-change note) is in the history; and the task manager's verdict is recorded with its economic reasoning, not by loyalty to Chapter 2's exercise.
> 


### Practice exercises

+ **(core)** Two provided over-engineered Go repositories (your tutor supplies them) are autopsied: for each, list the three most expensive structural choices, the evidence each was speculative, and the flattest shape that would have served. Compare your autopsy with a partner's.
+ **(core)** Write the break-even for a described service: a two-person startup's billing prototype, expected lifespan 3 months, rules changing weekly. Hexagonal, layered, or flat — with the lifespan/change-rate arithmetic shown.
+ **(stretch)** Write the ADR arguing **against** hexagonal structure for the catalogue area of your capstone; then rebut it or accept it and act accordingly. File whichever record wins, per Chapter 22's rules.

### Common errors and pitfalls

- **Auditing other people's code only.** The checklist applied outward is criticism; applied to your own build, it is the discipline. This session's target is your capstone.
- **Counting interfaces as waste by default.** The audit prices each port against its earning case — a port with two implementations and a contract suite is not indirection, it is a proven seam. The sin is the **unexamined** port, not the port.
- **Sunk-cost defence.** "We spent three weeks building it" is not evidence a boundary pays. The audit's loyalty is to the next change's cost, not to the last three weeks.
- **Simplifying the load-bearing thing to have a commit.** The deliverable is the **scrutiny**; a no-change note with real evidence outranks a theatrical removal.

### Session summary


> ***Key points.***
>
> 
> - The hexagonal bill is real and measurable: packages, files, mapping code, ports awaiting justification, reader indirection.
> - Break-even turns on detail-change prospects, rule churn, lifespan and test economics — CRUD services, prototypes and short-lived tools should stay flat, and the task manager is the standing example.
> - The modular monolith is a legitimate end-state; distribution is GO204's separate, costlier decision.
> - An audit that finds nothing is a tour. The reference audit keeps most of its structure on evidence — and removes a dead config field from this course's own code.
> 


### Recommended videos

- **10 Tips to Keep Your Software Simple** — ArjanCodes, ≈21 min. [youtube.com/watch?v=0U-RwnWaFIM](https://www.youtube.com/watch?v=0U-RwnWaFIM) — Watch 2:10 (YAGNI) and 5:58 (avoid overengineering) for the simplicity case stated as engineering economics rather than taste.
- **The Cost of Anticipation: Navigating the YAGNI Boundary** — SEG (seg.dev), duration not displayed on the video page. [youtube.com/watch?v=J_Om7Ko9gps](https://www.youtube.com/watch?v=J_Om7Ko9gps) — Watch for speculative flexibility named as technical debt, and the principled exceptions (security, architecture) where anticipation **is** warranted — the boundary this chapter's break-even tries to locate.
