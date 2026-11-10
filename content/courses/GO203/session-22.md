## Chapter 22 — Architecture decision records

**Objectives.** Write ADRs a future maintainer can actually use; retro-document this course's real decisions; review them against a quality bar.

**Time budget.** About 2 hours: 45 minutes theory, 75 minutes hands-on.

### Theory: record the forces, not the victory lap

An architecture decision record (ADR) is a short document — a page, rarely two — that captures one decision **at the moment it was made**: the context that forced a choice, the decision itself, and its consequences, **including the negative ones**. The format is deliberately plain:


| **Section** | **Content** |
| --- | --- |
| Title | The decision in a phrase: "ADR-003 — Transactions are owned by use cases via a unit-of-work port" |
| Status | Proposed / accepted / deprecated / superseded by ADR-NNN. The only section that ever changes. |
| Context | The forces at decision time: constraints, evidence, pressures — written so a reader in two years can feel why this was hard. |
| Decision | What was decided, in one or two unambiguous sentences. |
| Consequences | What follows — the good, the bad, and the follow-up obligations. Negative consequences are mandatory, not decorative. |


Three disciplines separate an ADR set from a pile of victory laps. First, **an ADR records forces, not outcomes**: "we chose X" is trivia; "we chose X because the benchmark showed Y, the team constraint was Z, and we accepted cost W" is an asset — it tells a future maintainer exactly what evidence would justify revisiting the decision. Second, **ADRs are never edited after acceptance.** A changed mind produces a **new** ADR that supersedes the old one, and the old one's status line points forward. The history of **why the mind changed** is the most valuable part of the archive; editing it away is archival fraud against your future selves. Third, **not every decision earns one.** The bar: hard to reverse, surprising to a new reader, or genuinely contested. Cheap-to-reverse, unsurprising, uncontested choices belong in code comments or commit messages — an ADR set padded with trivia stops being read, and unread records protect nothing.

Why this course insists on them, beyond tidiness: the ADRs are **primary evidence at the Week 26 capstone defence.** The examiners will not ask whether your structure is hexagonal; they will pick a decision and ask what it cost and what would change your mind. A team that wrote its forces down answers from record; a team that did not answers from memory, and memory, six weeks later, is a victory lap.

### Worked example: the capstone's ADR set

One record in full — the transaction decision of Chapter 17, written as the reference project records it:

```text
# ADR-003 — Transactions are owned by use cases via a unit-of-work port

## Status
Accepted (Session 17, GO203).

## Context
Order placement writes to three tables (orders, order lines, product
stock) and must be atomic: a partial order corrupts both the order
book and the stock count. In the pre-course codebase the HTTP handler
opened the transaction, welding storage mechanics to the transport
and making the atomicity rule invisible to anyone reading the
"business logic". Repository methods committing their own
transactions were also present elsewhere in the codebase, making
atomicity unpredictable per use case.

Three patterns were workable in Go: (1) transaction carried in
context behind a unit-of-work port, (2) repository methods accepting
an explicit querier handle, (3) per-method transactions (rejected:
multi-write atomicity becomes impossible from above).

## Decision
The application layer owns transaction boundaries through a
UnitOfWork port: WithinTx(ctx, fn) error. The PostgreSQL adapter
opens the transaction, carries it in the context, and its store
methods join it. Application code names no database type. The
pattern applies uniformly to every multi-write use case.

## Consequences
Positive: atomicity is a property of the use case, readable in its
code; the rollback test (forced failure after two writes) proves no
partial state survives; the port is fakeable, so application tests
run without a database.
Negative: participation is implicit — a port call made with the
wrong context silently runs outside the transaction. Mitigation:
ports always receive the context handed down by the use case, never
a stored or background context; this convention is stated in the
port's doc comment and checked in review.
Follow-up: if a use case ever needs two independent transactions,
the boundary between them must be explicit in its code and noted
here by amendment via a superseding ADR.
```

A second record in full — shorter, because the configuration decision's forces are simpler, and included because its **context** section is a worked example of Chapter 13's inventory doing its job:

```text
# ADR-004 — Configuration sources and precedence

## Status
Accepted (Session 14, GO203).

## Context
The pre-course service read configuration at the point of use: two
os.Getenv sites, one of them inside storage code with a fallback
literal containing a full database connection string, credentials
included. Bearer tokens lived in a static map in the auth package.
Nothing was validated; a missing or malformed value surfaced as a
late, partial failure far from its cause, and no component could be
constructed in a test without arranging the process environment.

## Decision
One config package owns all environment knowledge. Configuration is
typed, in one struct per consumer. Precedence: environment > YAML
file (local development only) > safe defaults. The whole config is
validated at load; an invalid configuration refuses the boot and
reports every problem at once. Secrets come from the environment
only, are never defaulted, and are redacted in log output.

## Consequences
Positive: a misconfigured deployment fails at boot, completely and
legibly; components receive values and can be tested without the
environment; no credential can exist in the repository as a default.
Negative: operators must learn the precedence order (documented in
the service README and rehearsed in Chapter 14's sabotage drills);
local development gains a config file to keep tidy.
Follow-up: secret *management* (rotation, distribution) is a
deployment concern and belongs to GO205; this record governs only
how the binary receives and treats values.
```

The remaining records of the set, in summary (the lab writes yours in full):

- **ADR-001 — Project layout and boundaries.** Context: the Chapter 1 audit (one package, global state, change scatter across every feature). Decision: one module; `cmd/` + `internal/` with domain/app/adapters/config; the dependency rule as the allowed-imports table, enforced by the Chapter 20 fitness function. Consequences: mapping code at boundaries; newcomer must learn the map before contributing; `pkg/` rejected as an unneeded public promise.
- **ADR-002 — Dependency injection by hand.** Context: graph of ~15 constructions; container options evaluated. Decision: constructor injection, composition root in `main`, no container; `google/wire` assessed in a stretch exercise and not adopted at this size. Consequences: wiring is ordinary compiler-checked code; cost is a longer `main` that must be kept organised; revisit if the binary count or graph size grows materially.
- **ADR-005 — Read/write split for order lists.** Context: list screens forced through aggregate reconstruction. Decision: adopt the split for the orders list only (measured ≈19× on a 50-order list locally, Chapter 18), single-order reads stay on the domain path; an agreement test pins the two total computations. Consequences: two shapes of order data to keep consistent, by test; the split is per-endpoint and reversible. (Had the measurement been negligible, this ADR would record a **rejection** with the same evidence — an honest ADR set contains rejections.)

Review each against the quality bar: could a maintainer, given only this set, answer "why is it like this, what did it cost, and what would change it?" for every structural property of the service? Where the answer is no, the record is missing a force or a consequence.

### Guided lab: write your ADR set

+ Write full ADRs for your capstone's decisions, at minimum: 001 layout and boundaries, 002 hand-rolled DI, 003 transaction ownership, 004 configuration sources and precedence, 005 the read/write split — adopted **or honestly rejected** per your Chapter 18 measurements.
+ Each record must include at least one negative consequence you actually experienced (not a hypothetical), and the evidence available at decision time.
+ Review the set against the checklist: title states the decision; status present; context names forces, not just facts; decision is unambiguous; consequences include negatives and follow-ups; no record edited after acceptance — corrections go in new records.
+ File under `docs/adr/` in the capstone repository, numbered, immutable from here.


> ***Guided lab.***
>
> 
> At least four accepted ADRs pass the checklist; every one names a real negative consequence; and ADR-005's verdict matches your Chapter 18 findings note — if the note said negligible and the ADR says adopted-for-performance, one of them is lying.
> 


### Practice exercises

+ **(core)** Take a decision from GO201 or GO202 (a schema shape, the JWT choice) and retro-write its ADR. Mark clearly what is reconstructed memory versus contemporaneous evidence — the exercise demonstrates why this course writes them at decision time.
+ **(core)** Write the ADR for a decision you have **not** yet taken in the capstone (for example, adding a second transport). Draft it as "proposed" and list what evidence would move it to accepted.
+ **(stretch)** Argue against one of your own accepted ADRs in a new "proposed" record that supersedes it — then rebut it or accept it and act (the outline's Session 23 stretch, started early). Either outcome is a pass; a shrug is not.

### Common errors and pitfalls

- **Victory laps.** Consequences sections listing only benefits are marketing. The negative column is where the record earns its keep at the defence.
- **Editing accepted records.** Fixing a typo is fine; changing the context or the decision is falsifying the archive. Supersede, never rewrite.
- **ADR inflation.** Fourteen records about library choices nobody contested teaches the team to stop reading. The bar — hard to reverse, surprising, contested — exists to protect the set's credibility.
- **Decisions without evidence hooks.** "We chose the unit-of-work port" ages badly; "we chose it, and would revisit if a use case needs two independent transactions" tells the future exactly when to reopen the question.

### Session summary


> ***Key points.***
>
> 
> - An ADR records one decision with its context of forces, the decision, and its consequences — negative ones mandatory.
> - Accepted ADRs are immutable; changed minds produce superseding records. The archive's history is its value.
> - The bar for writing one: hard to reverse, surprising to a new reader, or contested. Everything else is a comment or a commit message.
> - The capstone set — layout, DI, transactions, configuration, read/write split — is primary evidence at the Week 26 defence.
> 


### Recommended videos

- **Generate ADRs with GitHub Copilot Instruction Files (.md)** — channel not named on the video page, duration not displayed. [youtube.com/watch?v=LSIzZKna2oE](https://www.youtube.com/watch?v=LSIzZKna2oE) — Watch for the Nygard ADR structure presented as a working template, and the insistence on documenting trade-offs rather than outcomes; the Copilot angle is incidental.
