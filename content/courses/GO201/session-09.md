## Chapter 9 — Isolation, MVCC, locks, and deadlocks

**Objectives.** Predict the anomalies permitted by PostgreSQL isolation levels; observe lock waits; recognise and recover from deadlocks and serialisation failures.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### MVCC: versions instead of blocking

PostgreSQL does not overwrite a row in place for readers to trip over. An update creates a new **version** of the row and marks the old one superseded; each transaction reads from a **snapshot** — a consistent view as of a moment — so a reader sees either the old version or the new one, never a blend, and readers do not block writers nor writers readers. The price is housekeeping: old versions ("dead tuples") accumulate until vacuum reclaims them, and a very long open transaction pins an old snapshot and blocks that cleanup. That is the second reason Chapter 8 warned against long transactions.

#### The anomalies and the dial

Isolation levels are defined by which anomalies they permit:

- **Dirty read:** seeing another transaction's uncommitted work. PostgreSQL never permits this, even at its lowest level.
- **Non-repeatable read:** re-reading a row inside one transaction returns a different value because a concurrent transaction committed in between.
- **Phantom read:** re-running a range query returns new rows.
- **Lost update:** two transactions read the same value, both write based on it, and one write silently overwrites the other.
- **Write skew:** two transactions each preserve a rule they checked against a snapshot, yet together break it (two on-call engineers each see a colleague on call, both drop off).

The levels: `READ COMMITTED` (PostgreSQL's default — each **statement** sees a fresh snapshot; non-repeatable reads and phantoms are possible, lost updates on a single row are prevented by row locking during update, but read-then-write patterns can still lose), `REPEATABLE READ` (one snapshot per **transaction**; prevents non-repeatable reads and phantoms; can abort with a serialisation failure you must retry), `SERIALIZABLE` (snapshot isolation plus dependency tracking; prevents write skew too; aborts more readily). Stronger is not automatically better: every step up trades throughput and retry complexity for guarantees. Choose from the invariant you must protect, and expect to **retry whole transactions** when PostgreSQL aborts one with SQLSTATE 40001 — a normal outcome under contention, not an error in your code's logic.

#### Locks, waits and deadlocks

Writes take row locks. `SELECT ... FOR UPDATE` takes the same lock at read time — the standard way to say "I am about to base a write on this row; queue behind me". A transaction that needs a locked row **waits**; waiting is visible in `pg_stat_activity` (`wait_event_type = 'Lock'`) and in `pg_locks`. When two transactions hold each other's next lock, PostgreSQL detects the **deadlock**, aborts one (SQLSTATE 40P01), and lets the other proceed. The prevention is boring and total: acquire locks in a consistent order everywhere (for example, always lock order lines by ascending product ID). The lab makes you create a deadlock on purpose so the error is familiar before it is expensive.

### Worked example: a lock wait, observed in the server

Two sessions were run concurrently for this pack. Session A updated the keyboard row inside a transaction and slept for six seconds holding the lock. Session B then tried to update the same row. While B waited, a third session inspected the server:

```text
  pid  | wait_event_type |  wait_event   | state  |                        query
-------+-----------------+---------------+--------+------------------------------------------------------
 54244 | Timeout         | PgSleep       | active | SELECT pg_sleep(6);
 54441 | Lock            | transactionid | active | UPDATE products SET stock=stock+0 WHERE sku='KB-01';
(2 rows)
```

Read it as a production diagnosis in miniature: one backend is sleeping with work uncommitted (the lock holder), the other is in `wait_event_type = Lock` (the waiter, blocked on the holder's transaction). When A committed, B's update completed:

```text
UPDATE 1
COMMIT
 B committed after wait
```

No error, no retry — plain waiting is the normal case. Errors begin when the wait becomes a cycle (deadlock) or when an isolation level refuses the interleaving (serialisation failure); both are signals to retry the **whole** transaction with a small bounded loop and jitter, never to retry a single statement inside a dead transaction.

### Guided lab

1. Reproduce the worked example: two `psql` sessions, one holder, one waiter, and a third window watching `pg_stat_activity`. Record who blocks whom.
2. Under `READ COMMITTED`, run two sessions that both read the mouse's stock (1), then both try to decrement based on the value they read, without locking. Observe the outcome; then repeat with `SELECT ... FOR UPDATE` and compare.
3. Create a controlled deadlock: session A locks product 1 then product 2; session B locks product 2 then product 1, interleaved. Record PostgreSQL's deadlock error verbatim. Fix by imposing a lock order and re-run cleanly.
4. Run an overlapping update pair under `REPEATABLE READ` and capture a serialisation failure (40001). Write the observation report: level, anomaly prevented or permitted, error, and the correction.


> ***Guided lab.***
>
> Expected checkpoint: your concurrency report contains a real lock-wait observation, a real deadlock error, and a real 40001 — each with the fix that resolves it.


### Practice exercises

1. **(Core)** For five scenarios (stock decrement; financial transfer; a report that must be self-consistent; a profile edit; two approvers who must not both approve) pick an isolation level and a locking strategy, and defend each in one sentence.
2. **(Core)** Explain in your own words why `READ COMMITTED` can still lose an update in a read-modify-write pattern even though its single-row updates are locked.
3. **(Core)** Design a bounded retry: how many attempts, what delay shape, which SQLSTATEs qualify, and which errors must never be retried (constraint violations, validation).
4. **(Stretch)** Construct a write-skew example on the capstone domain (hint: a rule spanning two rows) that `REPEATABLE READ` permits and `SERIALIZABLE` refuses, and show the interleaving.

### Second worked example: watching a lock wait happen

The lock-wait experiment from the guided lab produced this evidence, captured live. Terminal A held the product row inside a transaction (updating it, then sleeping to hold the moment open). Terminal B issued the same update and waited. While B waited, the activity view told the whole story:

```text
  pid  | wait_event_type |  wait_event   | state  |                        query                         
-------+-----------------+---------------+--------+------------------------------------------------------
 54244 | Timeout         | PgSleep       | active | SELECT pg_sleep(6);
 54441 | Lock            | transactionid | active | UPDATE products SET stock=stock+0 WHERE sku='KB-01';
(2 rows)
```

Read it as a sentence: session 54441 is **active** but not running — its `wait_event_type` is `Lock` and its `wait_event` is `transactionid`, which says it is queued behind another transaction's lock (the holder, 54244, visible above it, itself merely sleeping out the demonstration). When A committed, B's update completed immediately and B committed after the wait — the note its script recorded. Three operational habits follow. First, a blocked session looks busy in naive monitoring (state `active`); the wait columns are what separate running from queued. Second, `transactionid` waits point at row-lock contention on hot rows — Chapter 17's problem, now recognisable in the wild. Third, the demonstration's artificial sleep is exactly what an idle-in-transaction application session looks like from the database's side: a holder whose query finished long ago, whose lock has not. The view cannot tell a sleeping demo from a stuck service — which is the point of watching for both.

### Deep dive: choosing levels per operation, not per application

Applications do not have an isolation level; operations do. The same service correctly runs profile edits at the default, placement at `READ COMMITTED` with explicit row locks, a financial report at `REPEATABLE READ` so its twenty queries share one snapshot, and a cross-row allocation rule at `SERIALIZABLE` with a retry loop. Setting a global default stronger than the weakest operation's need taxes every operation for the strongest one's guarantee; setting it weaker leaves the strong operations to remember — which is why this course's rule is: default stays `READ COMMITTED`, and any operation needing more declares it in its transaction options, in code, next to a comment naming the anomaly it is refusing. Reviewers can then audit guarantees operation by operation.

The retry loop deserves its final form here, because GO204 will reuse it verbatim for message consumers. Retry when, and only when, the error is a serialisation failure or deadlock (40001, 40P01); retry the whole unit of work from a fresh begin; cap attempts (three to five is the usual band); delay with exponential backoff and full jitter so competing transactions decorrelate instead of marching in lockstep into the same collision; and log or meter every retry, because a rising retry rate is the earliest observable symptom of a hot row becoming a bottleneck. A retry loop without a cap is an infinite loop with extra steps; a retry loop without jitter is a synchronised collision generator; a retry loop without metrics is an invisible one.

### Extended lab: isolation, demonstrated not described

(1) Dirty reads first, by their absence: at `READ COMMITTED` and at `REPEATABLE READ`, have one session update a price uncommitted while another reads it repeatedly — the reader sees the old price both times; PostgreSQL simply has no level at which the new price leaks early. (2) The non-repeatable read: at `READ COMMITTED`, read a row, have another session update and commit it, read again in the same transaction — the value moved. Repeat under `REPEATABLE READ`: the value holds, because the snapshot was taken at the first statement. (3) The write skew sketch: two sessions each read both products' stock, each decrements a **different** product under a rule about their sum, both commit at `REPEATABLE READ` — the rule lies broken in the final state; then name the two course mechanisms that prevent it (a lock on a shared row, or `SERIALIZABLE` with its retry). (4) Record timings and the exact session interleavings in the lab note; an isolation claim without an interleaving is a slogan.

**Checkpoint:** three phenomena reproduced on demand, with the interleaving scripts kept — GO203 and GO204 will both ask you to reproduce the write-skew one from memory of the shape, if not the syntax.

### Common errors and pitfalls

- **Retrying the statement instead of the transaction.** After 40001 the transaction is dead; the retry must re-run the whole unit of work from a fresh snapshot.
- **Locking in whatever order the code happens to visit rows.** Deadlocks are order bugs. One global order, everywhere, no exceptions.
- **Reaching for SERIALIZABLE by default.** It is the right tool for cross-row invariants under contention and the wrong default for ordinary CRUD — aborts become your throughput ceiling.

### Session summary

You can explain MVCC snapshots, name the anomaly each isolation level permits, read a lock wait out of `pg_stat_activity`, reproduce and fix a deadlock, and treat serialisation failures as a retry signal for whole transactions. Next week these ideas become Go code.


> ***Key points.***
>
> 
> - Snapshots, not blocking, are PostgreSQL's default concurrency story.
> - The isolation level is a dial you set from the invariant, not a badge of rigour.
> - Consistent lock order prevents deadlocks; bounded whole-transaction retry survives the rest.
> 


### Recommended videos

- **How PostgreSQL Lets Readers and Writers Work Together** — Under the Stack — approx 10:30 — https://www.youtube.com/watch?v=PDtNN_52zG4 — Tuple visibility and snapshot rules, the mechanism behind every claim in this chapter.
- **Optimistic vs Pessimistic Locking in PostgreSQL: Version Columns, FOR UPDATE and Write Skew** — GrowAsEngineers — approx 7:20 — https://www.youtube.com/watch?v=cX--duECYQ4 — A lost update reproduced, then fixed four ways and measured; essential viewing before Chapter 17.
