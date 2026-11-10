## Chapter 24 — Synthesis: Guarantees, Judgement and Exam Preparation

### Objectives and time budget

Time: 2 hours — 30 minutes theory, 90 minutes hands-on (consolidation and exam preparation). By the end you can: state the course's guarantee vocabulary without notes and apply it to an unseen design; trace any capstone behaviour to the session that engineered it; and walk into the final exam knowing exactly which practical stations to expect.

### The course in one argument

Session 1: a network call's outcome can be **unknown**, and no timing trick removes that. Everything after was the systematic response, in four movements:

- **Make the call precise (Week 1).** Contracts as schemas with evolution rules; errors as codes with prescribed client actions; time as budgets that propagate; behaviour wrapped uniformly by interceptors; everything tested through the wire and health-reported. Synchronous communication, engineered honestly.
- **Change the shape (Week 2).** Events decouple in time; brokers store and redeliver; guarantees get scoped — at-least-once delivery, per-publisher order, dedup inside a window — and "exactly-once delivery" is retired in favour of exactly-once **effects**.
- **Make effects safe (Week 3).** Idempotency by memory (dedup stores) and by design (convergent operations, stored outcomes); retries disciplined by failure regime, jitter and budgets, at one layer only; poison parked with context and replayed; the dual write dissolved by the outbox; workers that shut down like professionals.
- **Judge the whole (Week 4).** Neighbouring brokers mapped onto the same vocabulary; Kafka's log and its exactly-once boundary; the monolith question answered with triggers and arithmetic; and the capstone forced to **reconcile exactly** under chaos, on both its async and sync halves.

#### The guarantee paragraph, as a habit

The single transferable skill: for any design, on demand, produce the paragraph —

"Component X accepts ⟨work⟩ atomically with ⟨intent⟩; transport delivers ⟨at-least/at-most⟩-once, ordered per ⟨scope⟩; effects are applied exactly-once by ⟨named mechanism⟩; poison goes to ⟨destination⟩ with ⟨context⟩ and is replayed by ⟨path⟩; retries exist at ⟨one layer⟩ with ⟨policy and budget⟩; and the system reconciles as ⟨equation⟩, verified by ⟨evidence⟩."

If a clause cannot be filled in, the design has a hole exactly there. Run this template against any architecture you meet from now on — including, in the exam, two you have never seen.

#### The misconception ledger, settled

The outline promised twelve misconceptions; the course answered each with evidence, not argument. "Exactly-once delivery exists" — disproved by construction (Ch 12) and bounded at Kafka's edge (Ch 20). "A timeout means it failed" — measured false (Ch 1, 5). "A queue makes it reliable" — the queue changes failure's shape; reliability came from dedup, DLQ and reconciliation (Ch 9, 22). "Stream order is what consumers observe" — redelivery reorders (Ch 11–12). "Ack first is safer" — it is at-most-once in a coat (Ch 11). "Retries fix reliability" — they fix one regime and attack the other (Ch 15). "Idempotency is an API trick" — it is keys, stored outcomes and convergent design (Ch 13–14). "gRPC is just faster REST" — it is a contract discipline with its own operability costs (Ch 2–3, 8). "Microservices fix a messy monolith" — they distribute the mess and invoice you for it (Ch 21). "The DLQ is a bin" — it is an owned operations surface (Ch 16). "Streaming is a long unary call" — it is a session with a lifecycle (Ch 6). "Committed means published" — the outbox exists because it does not (Ch 17).

#### The template, filled in: the capstone's paragraph

So the standard is concrete, here is the milestone's own paragraph (Session 22–23 evidence in brackets):

"The order pipeline accepts an order atomically with its event intent in one PostgreSQL transaction [outbox row committed with the order]. The relay delivers at-least-once to JetStream, publishing in outbox-row order with the row's stable ID as the message ID [relay-kill drill: 0 lost]. Consumers apply effects exactly-once via insert-first transactional dedup keyed on the order ID, scoped per consumer [chaos run: 220 deliveries, 200 effects, 20 absorbed, 0 double-applied]. Poison is parked by the max-deliveries advisory into `ORDERS_DLQ` with payload, subject, stream sequence, delivery count and reason, alerted at depth > 0, and replayed rate-limited by the replay tool [Drill: 2 parked, 2 replayed, effects exact]. Retries exist at exactly one layer per path: broker redelivery for events (`MaxDeliver` 5), and policy-C client retries for `Unavailable` on keyed RPCs only. The system reconciles as submitted = fulfilled + in-flight + dead-lettered with unexplained = 0, verified from the database and stream state after a 200-order chaos run [Session 22 output], and stock reconciles across the service boundary after an inventory outage by two independent tallies [Session 23 output: 10 = 10]."

Every clause names a mechanism and cites its evidence. If your capstone's paragraph has a clause you cannot finish, Session 24's lab is where you finish the **system** until you can.

### Exam preparation

The GO204 final exam (in this pack's exam section) mirrors the course's assessment shape: a theory paper (40%) testing the guarantee vocabulary, the error model, the kill-point analysis and broker judgement; and a practical paper (60%) at four stations drawn from the milestone's own acceptance — a bufconn test to complete, a retry policy to configure against a failing rig, a poison/DLQ drill to operate, and a reconciliation to perform and defend. Preparation that works, in order:

1. Re-run the milestone acceptance script (Session 23) from a clean checkout until it is boring. The practical stations are its movements, isolated.
2. Rewrite the capstone's guarantee paragraph from memory; check it against Session 22's; fix the gaps in the **system**, not the paragraph, if you find any.
3. For each of the twelve misconceptions, produce the one piece of course evidence that settles it — a number, an output line, a drill. If you cannot, that session is your revision target.
4. Sleep. The exam rewards the counting discipline, and tired candidates blur fetched/processed/applied first.

### Where this leaves you

GO204's exit outcome (EO7, with EO2, EO4, EO6, EO10 in support) is: **design and build distributed Go services whose guarantees are stated, engineered and evidenced under failure.** The capstone repository — schema, services, pipeline, workers, ADRs, chaos evidence — is the portfolio artefact. GO205 takes the system you can now build and asks how it is packaged, deployed and observed in production; GO206 assembles the full portfolio. The questions change; the habit this course installed — **show me the reconciliation** — does not.

### Session summary

Guarantees stated, mechanisms named, evidence counted: that is the whole course in one posture. Complete the consolidation lab, sit Quiz 4, and take the exam with the milestone green.


> ***Key points.***
>
> 
>   - The guarantee paragraph is the course's deliverable skill — holes in it are holes in the design.
>   - Every misconception was settled by a measurement or a drill; revision means re-running them.
>   - Exactly-once effects, reconciled exactly, is the strongest claim this course teaches you to make — and to prove.
> 


### Recommended videos

No new videos for this session. Revisit the two that bookend the course: **System Design: What Makes Distributed Systems So Hard?** — Engineering Visualized, 6:10 — https://www.youtube.com/watch?v=R5Cxb95cIjM — and **Exactly Once Delivery: Why It Does Not Exist and What You Get Instead** — HafsDeepLearning, 9:25 — https://www.youtube.com/watch?v=W0k2JOUAbdU. Notice how much more of each you can now argue with.
