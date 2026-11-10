## Weekly checkpoint quizzes

Four quizzes, one per course week, each worth a quarter of the 15% quiz component. Every question is mechanism-level: predict the behaviour, name the missing edge, choose the design. Answers follow each quiz in full — attempt the whole quiz before reading them. Checkpoint rule: below 70% on a quiz triggers the remediation path in Appendix F for that week's topics before the next block begins.

### Quiz 1 — Scheduler, channels, WaitGroup (after Session 6)

**Q1.** A program starts 10,000 goroutines on a machine reporting 4 logical CPUs with `GOMAXPROCS` untouched. How many goroutines can be executing Go code at the same instant, and what are the rest doing?

**Q2.** `ch := make(chan int)`; one goroutine sends 7; no other goroutine exists yet. What happens, and what exactly unblocks it?

**Q3.** A receiver wants to signal a sender to stop by closing the channel. Name the rule this breaks and the idiom that replaces it.

**Q4.** In the WaitGroup composition, who closes the results channel, and what event licenses the close?

**Q5.** A worker calls `wg.Add(1)` as its first line. Predict the failure mode and name the tool that catches it statically.

**Q6.** A buffered channel of capacity 3 holds 3 values. A fourth send is attempted and a receive happens a moment later. Describe the fourth send's history.

#### Answers — Quiz 1

**A1.** At most 4 — one per P. The others are runnable in run queues (local, global, or about to be stolen) or parked. Goroutines are not threads; the count costs queue entries, not stacks of threads. (Chapter 2.)

**A2.** The send blocks: an unbuffered channel has no storage, so the sender parks on the channel's sendq until a receiver arrives and takes the value hand-to-hand. Nothing else can unblock it — not time, not the scheduler. (Chapter 3.)

**A3.** The sender closes; closing is the sender's statement "no more values". A receiver cannot know it is the only would-be closer or that no other sender exists. The replacement: a separate done channel (or context) the producer selects on while sending. (Chapters 4–5.)

**A4.** A dedicated closer goroutine, licensed by `Wait()` returning — which certifies every sender has finished, so no send can ever race the close. (Chapter 6.)

**A5.** `Wait` can observe count 0 before the worker is even scheduled and return early, abandoning work. `go vet` reports it: "WaitGroup.Add called from inside new goroutine". The race detector does not: WaitGroup's internals are synchronised, so the bug is logical, not a data race. (Chapter 6.)

**A6.** It blocks (buffer full) until the receive frees a slot, then lands in the buffer — FIFO: the receiver took the oldest value, not the newcomer's. (Chapter 4.)

### Quiz 2 — Memory model, select, sync, atomics (after Session 12)

**Q1.** State the three conditions that make two accesses a data race.

**Q2.** A receive from a closed channel sits in a `select` loop whose other case is slow. What happens and what is the one-line fix?

**Q3.** Two designs for a sessions registry: owner goroutine, or RWMutex-guarded map. Give one workload where each wins, in the framework's terms.

**Q4.** `n.Store(n.Load() + 1)` from many goroutines loses updates, yet the race detector is silent. Explain both halves.

**Q5.** A colleague pools database connections in `sync.Pool` "for performance". Reject the design in two sentences.

**Q6.** When does `RWMutex` lose to `Mutex`? Name two distinct situations.

#### Answers — Quiz 2

**A1.** Same memory location; at least one access is a write; no happens-before edge orders the two accesses. Timing and simultaneity are irrelevant. (Chapter 9.)

**A2.** The closed case is always ready, so it wins the pseudo-random selection constantly and the loop spins on synthetic zero values. Fix: on `!ok`, assign the channel to `nil`, disabling the case. (Chapter 7.)

**A3.** Owner goroutine wins when access is naturally serialised through a workflow that already passes messages (ownership moves; one pair of hands). RWMutex wins when the state stays put and many goroutines consult it in place with non-trivial reads — no per-access hop, invariants span fields. (Chapter 10.)

**A4.** The sequence Load…Store is two operations; between them another goroutine can store, and both writers then store the same successor — an update is lost (logic bug). The detector is silent because each individual access is atomic and synchronised: there is no **data** race, only a broken composition. Fix: `Add`, or a CAS retry loop with the decision inside the loop. (Chapter 12.)

**A5.** Pool items may be dropped at any GC, silently, and a connection is an object with obligations (transactions, session state) whose silent loss is corruption, not a cache miss. Pool is for disposable scratch (buffers) whose loss is a non-event. (Chapter 11.)

**A6.** When reads are trivial (the RW bookkeeping costs more than the critical section) and under write pressure, where writer-preference blocks new readers behind a waiting writer and convoys form. (Chapter 10.)

### Quiz 3 — Context, pipelines, pools, errgroup (after Session 18)

**Q1.** A deep helper derives its context from `context.Background()` "to avoid being cancelled by the caller". Name the failure this creates and the rule it breaks.

**Q2.** A pipeline's consumer stops after 100 items; the generator has no cancellation select. Trace the blockage and name the resulting defect class.

**Q3.** A parent context has 60 ms left; a child derives `WithTimeout(parent, time.Hour)`. When does the child die, and why?

**Q4.** State what `errgroup.Wait` returns when three tasks fail, and what a caller who needs all three errors must do instead.

**Q5.** A jobs channel is unbounded in effect (goroutine per job). A burst arrives. Describe the failure mode and what a bounded pool converts it into.

**Q6.** A configuration value is passed to callees through a context value "to keep signatures clean". Name two rules this breaks.

#### Answers — Quiz 3

**A1.** The helper's subtree has seceded: root cancellation and deadlines never reach it, so abandoned work runs on — a cancellation leak. Rule: always derive from the context you were given; `Background` is for roots only. (Chapter 13.)

**A2.** The generator blocks on its next send; that blocks the stage feeding it, and so on up the line: every upstream goroutine wedges permanently — goroutine leaks, one per stage. The missing piece is selecting on Done/context at every send. (Chapters 15, 20.)

**A3.** At 60 ms (or earlier, if the parent is cancelled): derivation intersects lifetimes; a child can shorten a budget, never extend it. (Chapter 14.)

**A4.** The first error only; the rest are discarded by design. The caller who needs all of them collects errors inside the tasks (guarded slice or channel) and treats `Wait` as the completion signal. (Chapter 18.)

**A5.** The burst materialises as unbounded goroutines and queued promises: memory growth until the process degrades or dies — overload expressed as resource exhaustion. A bounded pool converts it into backpressure: the producer blocks or sheds deliberately, at the point of admission. (Chapter 17.)

**A6.** Values are only for request-scoped metadata crossing API boundaries — configuration is an explicit parameter or a struct field; and (as usually implemented, with a string or foreign key) keys must be unexported typed values. (Chapter 14.)

### Quiz 4 — Failure modes and concurrent testing (Session 24)

**Q1.** A service's two handlers are wedged forever, yet the process answers health checks and the runtime never complains. Classify the deadlock and name your first diagnostic move.

**Q2.** A goroutine count climbs by exactly the request rate. Name the defect class and the two instruments that localise it.

**Q3.** A test sleeps 200 ms "for the worker to finish" and asserts. Rewrite its synchronisation in one sentence.

**Q4.** Your benchmark shows 4 workers only 1.8× faster than 1 on an 8-core machine. Give the Amdahl reading and two concrete suspects beyond the serial fraction.

**Q5.** A race report's two traces both point at the same source line. Explain how that can be, and what the bug lives between.

**Q6.** State the course's acceptance standard for a concurrent test suite, exactly.

#### Answers — Quiz 4

**A1.** Partial deadlock: not every goroutine is asleep (the health path runs), so the runtime's total-deadlock detector stays silent. First move: capture an all-goroutine dump (SIGQUIT or goroutine profile) and pair the parked waiters — here, two goroutines in Mutex.Lock frames holding each other's next lock. (Chapter 19.)

**A2.** Goroutine leaks — one (or a fixed number) per request, blocked forever. Instruments: `runtime.NumGoroutine` deltas to prove and isolate, the goroutine profile to identify what the extra goroutines are blocked on. (Chapter 20.)

**A3.** Wait for the effect itself: receive the worker's result (or its done signal) and assert on that, with any timer present only as a failure guard — "the receive is the synchronisation". (Chapter 21.)

**A4.** Amdahl: a serial fraction around 25–30% caps 8 workers near this range already — estimate it from the numbers before touching code. Suspects: lock contention serialising the hot path, and per-item synchronisation granularity (channel or lock per tiny task); cache effects and GC pressure complete the usual list. (Chapter 22.)

**A5.** Both accesses are the **same instruction** (one line, e.g. `counter++`) executed by two goroutines: the line identifies the location, not the access. The bug lives in the missing happens-before edge between the two executions. (Chapter 9.)

**A6.** `go test -race -count=100` fully clean, at more than one GOMAXPROCS setting, with no sleep-based synchronisation anywhere in the suite. (Chapter 21.)
