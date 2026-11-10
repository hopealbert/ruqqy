## Chapter 17 — Concurrency-safe stock operations with `pgx`

**Objectives.** Implement stock reservation safely under concurrent requests; compare pessimistic and optimistic concurrency controls.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### The problem, stated as an invariant

Stock must never go negative, and two buyers must never both succeed in buying the final unit. Every strategy in this chapter is a way of defending that invariant against interleaving; they differ in **where** the defence lives and what it costs under contention.

#### Pessimistic: lock the row, then decide

Inside a transaction, `SELECT ... FOR UPDATE` locks the product row before the stock check. A second transaction wanting the same row waits (Chapter 9's observed behaviour); when it proceeds, it sees the committed result of the first — stock 0 — and refuses cleanly. Costs: waiting (latency under contention), lock-ordering discipline (Chapter 9: one global order, always — for multi-item orders, lock in ascending product ID), and the absolute rule that the lock must never be held across anything slow: no user think time, no external service call, or your queue of waiters becomes the outage. Chapter 12's `PlaceOrder` is this pattern with `database/sql`; today you re-implement it with `pgx` transactions (`pool.Begin(ctx)` and the `pgx.Tx` it returns, with isolation set through `pgx.TxOptions` when needed).

#### Optimistic: attempt the change, check that it landed

No lock is taken in advance. A single guarded statement — `UPDATE products SET stock = stock - 1 WHERE id = $1 AND stock >= 1` — performs check and decrement atomically, and the caller inspects rows affected: 1 means success, 0 means "someone else won, or there was never stock". A **version-column** variant (`... SET version = version + 1 WHERE id = $1 AND version = $2`) generalises the same idea to whole-row edits: if the row changed since you read it, your update affects nothing and you re-read and decide again. Failure under optimism is cheap and lock-free; under heavy contention on one hot row, though, repeated retries can waste more work than queueing would have — the classic trade: optimism wins when conflicts are rare, pessimism wins when they are certain.

A third line of defence sits underneath both: the `CHECK (stock >= 0)` constraint from Chapter 3. Strategies can have bugs, races can be misjudged, but the constraint makes the **invalid state itself** unrepresentable — any path that would drive stock negative fails loudly instead of corrupting quietly. Belt, braces, and a database that refuses.

#### Retries, placed correctly

When a strategy can fail transiently — serialisation failure at `SERIALIZABLE` or `REPEATABLE READ`, a deadlock victim — retry the **whole transaction** with a small bounded loop (a handful of attempts, exponential backoff with jitter), and only for the transient SQLSTATEs (40001, 40P01). Never retry validation or business refusals: insufficient stock will still be insufficient after a nap. `FOR UPDATE SKIP LOCKED` — where a worker takes the next **unlocked** row instead of waiting — is flagged here as awareness: it is the backbone of the job-queue patterns GO204 builds, and it is wrong for stock reservation, where the buyer needs **this** row, not any row.

### Worked example: eight buyers, one unit, exactly one winner

This is Chapter 16's verified race, read now as the optimistic reference implementation: eight goroutines fire the guarded update at a product whose stock was reset to 1. Real output:

```text
buyer 7 WON
buyer 0 lost (no stock)
buyer 1 lost (no stock)
buyer 2 lost (no stock)
buyer 4 lost (no stock)
buyer 6 lost (no stock)
buyer 3 lost (no stock)
buyer 5 lost (no stock)
final stock: 0
```

Which buyer wins is nondeterministic; the **count** of winners is not. That asymmetry — fixed invariants, variable interleavings — is exactly what your concurrency tests in the lab must assert: never "buyer 3 wins", always "exactly one wins and stock ends at 0".

### Guided lab

1. Implement stock reservation with `pgx` twice: pessimistic (`FOR UPDATE` in a transaction) and optimistic (guarded update, plus a version-column variant for a product edit).
2. Race both variants with 16 concurrent buyers for the final unit, 20 rounds each. Assert exactly one success per round and final stock 0; record attempts, failures and rough timings per variant.
3. Add bounded retry for serialisation failures to the pessimistic variant run at `REPEATABLE READ`; log attempts so the retry is observable, and prove a validation refusal is never retried.
4. Write the comparison: contention behaviour, code complexity, failure modes, and the variant you choose for the capstone — with the conditions that would change your mind.


> ***Guided lab.***
>
> Expected checkpoint: both variants preserve the invariant across every race round; your comparison names a winner for the capstone workload and states the contention level at which the other variant would take over.


### Practice exercises

1. **(Core)** A flash-sale product expects 500 simultaneous buyers for 50 units. Choose a strategy and defend it against the other in four sentences, including what the constraint contributes.
2. **(Core)** Write the bounded-retry policy for the capstone: qualifying SQLSTATEs, max attempts, backoff shape, and the log line each attempt emits.
3. **(Core)** Explain why `SKIP LOCKED` is correct for "workers draining an outbox table" and incorrect for "buy the last ticket". (You will meet the outbox in GO204; the reasoning is this chapter's.)
4. **(Stretch)** Extend the version-column pattern to a product-price edit made by two admins simultaneously; show the interleaving where one edit is refused, and the user experience you would build on that refusal.

### Deep dive: the hot row, and designing so it cools down

Every strategy in this chapter concentrates contention on the product row — correctly, because that row is where the truth lives. At flash-sale scale the row itself becomes the bottleneck no strategy removes: a single row can only be exclusively locked, or atomically updated, a bounded number of times per second, and a queue (real or logical) forms. Recognising that ceiling early is an engineering skill: the honest options are to **shard the counter** (stock held as several rows summed at read time, decremented at a randomly chosen shard — trading exact instantaneous reads for throughput, with the constraint story redesigned to match), to **queue the demand** (accept orders into a processing pipeline and confirm asynchronously — GO204's shape, a product decision as much as a technical one), or to **accept the ceiling** because the business's real contention never approaches it. Most systems should choose the third and say so in the design note; the first two are for measured need, not for résumé decoration.

There is a testing corollary. Concurrency tests at laptop scale prove invariants, not throughput: "exactly one winner" is provable with eight goroutines; "the system survives ten thousand concurrent buyers" is a load question for GO206's tooling, and claiming it from a unit race is the kind of overreach this course's evidence discipline exists to prevent. Test the invariant here; measure the ceiling later; never confuse the two artefacts.

### Extended lab: deadlock by appointment

Deadlocks should be met first in a laboratory, not an incident. (1) With two sessions, lock product A then reach for product B in one, and B then A in the other, holding both moments open with sleeps: PostgreSQL's deadlock detector will choose a victim within about a second; capture its error — SQLSTATE 40P01, naming the victim's statement — from the losing session. (2) Identify, in the server's report of the event, the two transactions and the waits that formed the cycle. (3) Now impose the course's discipline — ascending ID order — on both sessions and repeat the attempt: the deadlock cannot form, and the second session simply waits, then proceeds. (4) Write the comparison the examiner wants: waiting is a queue, deadlock is a cycle; ordering converts cycles into queues; queues are slower and **finish**, which is the entire argument.

**Checkpoint:** one captured 40P01 with its cycle explained, one ordered re-run that serialises cleanly, and the placement code audited to prove its lock order is by ID everywhere.

### Common errors and pitfalls

- **Check-then-act across two statements without a lock or a guard.** The gap between the check and the act is where the second buyer lives. Every beginner builds this once; the lab is where you build it last.
- **Asserting interleavings in tests.** Concurrency tests that demand a specific winner flake. Assert invariants: counts, final state, no negatives.
- *Holding `FOR UPDATE` across a payment call.* The lock is for the database decision only. Reserve, release, then talk to the outside world — GO204 formalises the ordering patterns.

### Session summary

You can defend the stock invariant two ways — pessimistic locking and optimistic guarded updates — measure both under a real race, place bounded retries only where transience justifies them, and explain why the humble `CHECK` constraint remains the final guarantor beneath both strategies.


> ***Key points.***
>
> 
> - Pessimism queues, optimism retries; both are correct, contention decides.
> - A guarded single statement makes check-and-act atomic — rows affected is the verdict.
> - Tests assert invariants (exactly one winner, stock 0), never interleavings.
> 


### Recommended videos

- **Optimistic vs Pessimistic Locking in PostgreSQL: Version Columns, FOR UPDATE and Write Skew** — GrowAsEngineers — approx 7:20 — https://www.youtube.com/watch?v=cX--duECYQ4 — Four fixes for a lost update measured on identical conflicts; the natural companion to this chapter's lab.
