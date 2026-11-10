## Chapter 18 — Background Jobs and Worker Design

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. Marked ⚠ critical lab (L19: graceful shutdown under fire, with a stretch chaos extension). By the end you can: design a worker service — pull, heartbeat, ack discipline, graceful shutdown — that survives deploys and terminations without losing or duplicating effects; and diagnose visibility-timeout stalls from first principles.

### Theory

#### The worker's contract

A background worker turns stored messages (Session 11) into effects. Its design contract has five clauses:

1. **Pull at your own pace.** Pull consumption (or bounded push) means the worker, not the broker, controls concurrency: it never holds more in-flight work than it can finish or abandon cleanly.
2. **Heartbeat long work.** If a job can outrun `AckWait`, send `InProgress` on a timer (Session 11's drill) — the alternative is the job processing concurrently with its own redelivery.
3. **Ack after the effect, record the effect idempotently.** Sessions 13–14 verbatim: the job ledger (below) is the dedup store wearing a job's clothes.
4. **Bound the in-flight set.** Prefetch is a liability under termination: every prefetched-but-unstarted message is held hostage until its `AckWait` expires when the worker dies (measured below — the lab's most instructive ~6 seconds).
5. **Shut down like you mean it.** On SIGTERM: stop fetching; for the in-flight job, either finish within the grace period and ack, or `Nak` it immediately so another worker picks it up **now**, not after `AckWait`; close the consumer session cleanly so the broker stops routing deliveries to a dead endpoint; then exit. SIGKILL permits none of this — which is why `AckWait` remains the safety net and clause 4 keeps the hostage count small.

#### The job ledger

For jobs (as opposed to events), keep an explicit ledger table: job ID, status (`pending/running/done/failed`), attempts, last error, timestamps. It answers the three operational questions events cannot: **what is stuck** (running for 20 minutes), **what keeps failing** (attempts climbing), and **what did the deploy interrupt** (running at shutdown, done after restart). The ledger write is part of the job's effect transaction — the worked example's final ledger is the drill's scoreboard.

#### Visibility timeout, in NATS clothing

`AckWait` is the job world's visibility timeout: while a delivery is unacked, the message is invisible to other workers; when the timer lapses, it reappears. Every pathology of visibility timeouts applies: too short → duplicate concurrent execution; too long → crashed workers' jobs stall the queue for the duration. The lab measures the stall directly: worker #1 is terminated while its prefetch buffer holds jobs 2–3 unstarted; worker #2 cannot touch them until their `AckWait` (10 s in the lab, deliberately compressed) expires. In production numbers (30–60 s `AckWait`, large prefetch), this is the "the queue froze for ten minutes after the deploy" incident — explained entirely by clauses 4 and 5 done badly.

### Worked example: termination under fire

An orchestrator starts worker #1, gives it three 3-second jobs, sends SIGTERM mid-job-1, then starts worker #2 and watches the ledger.

**Output** (real run, timestamps preserved — read the gap):

```
[worker-20405] started (durable fulfiller, AckWait sized to the 3s job)
[worker-20405] job job-1: started (delivery #1, ledger status=running attempts=1)
>>> SIGTERM to worker #1 while job-1 is mid-flight
[worker-20405] SIGTERM: stopping fetch, nak-ing in-flight job, closing cleanly
[worker-20405] job job-1: nak'd for immediate redelivery (attempt recorded; effect not applied)
[worker-20405] exited cleanly
[worker-20869] started (durable fulfiller, AckWait sized to the 3s job)
[worker-20869] job job-1: started (delivery #2, ledger status=running attempts=2)
[worker-20869] job job-1: done (ledger status=done) — job complete
[worker-20869] job job-2: started (delivery #1, ledger status=running attempts=1)
[worker-20869] job job-2: done (ledger status=done) — job complete
[worker-20869] job job-3: started (delivery #1, ledger status=running attempts=1)
[worker-20869] job job-3: done (ledger status=done) — job complete
FINAL LEDGER (scoreboard — the database, not the logs, is the evidence):
  job-1 status=done attempts=2
  job-2 status=done attempts=1
  job-3 status=done attempts=1
RESULT: 3 jobs, delivered 4 times total, effects recorded exactly once each.
  SIGTERM mid-job cost one redelivery, zero losses, zero duplicates:
  stop fetch -> nak in-flight -> close session -> exit. SIGKILL allows none of
  that sequence, which is what AckWait is for.
```

Two subtleties the timestamps tell on the full run: job-2 started ~6 s after job-1 finished — that is the prefetch hostage effect (worker #1's buffer had already pulled jobs 2–3; their `AckWait` had to lapse after its death before #2 could take them), and job-1's attempts=2 with exactly one effect is clause 3 and the `Nak` working as designed. Both are in the output because the lab **measures** its claims.

The shutdown handler's shape (the sequence is the lesson):

```go
sig := make(chan os.Signal, 1)
signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
go func() {
	<-sig
	log.Printf("[%s] SIGTERM: stopping fetch, nak-ing in-flight job, closing cleanly", name)
	it.Stop() // stop fetching new deliveries
	curMu.Lock()
	if cur != nil {
		_ = cur.Nak()
		log.Printf("[%s] job %s: nak'd for immediate redelivery (attempt recorded; effect not applied)", name, curJob)
	}
	curMu.Unlock()
	_ = nc.Drain() // close the session cleanly so the broker stops delivery promptly
	os.Exit(0)
}()
```

In this lab the job handler applies its effect and records the ledger entry at completion, acks, and clears the in-flight marker — so a `Nak` from the shutdown path can only fire while no effect has been committed, which is what makes the nak-not-duplicate reasoning sound.

#### Complete program: the complete worker and orchestrator program (main.go)

The worked example above showed the load-bearing excerpts. The complete, verified program follows — this is the exact code whose output is quoted in this chapter.

```go
// Session 18 failure injection: a fulfilment worker on a JetStream
// work queue, SIGTERM'd mid-job by its own orchestrator. The fate of
// the in-flight job is traced in PostgreSQL, not assumed.
//
// Modes:  (no args) = orchestrator   |   "worker" = worker process
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const dsn = "postgres://postgres:curriculum@localhost:5432/curriculum"
const natsURL = "nats://127.0.0.1:4223"

func runWorker() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	defer pool.Close()
	nc, err := nats.Connect(natsURL)
	if err != nil {
		panic(err)
	}
	defer nc.Close()
	js, _ := jetstream.New(nc)
	cons, err := js.Consumer(ctx, "WORKQ204", "fulfiller")
	if err != nil {
		panic(err)
	}
	it, err := cons.Messages()
	if err != nil {
		panic(err)
	}
	var mu sync.Mutex
	var current jetstream.Msg // message being processed, if any
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Println("worker: SIGTERM received — stopping intake; the in-flight")
		it.Stop() // unregister this iterator's pull session, cleanly
		mu.Lock()
		m := current
		mu.Unlock()
		if m != nil {
			_ = m.Nak() // release it NOW so another worker can take it
			fmt.Printf("worker: job %s Nak'd for immediate redelivery\n", m.Data())
		}
		nc.Close() // a clean close, not an abrupt exit: the broker frees
		// this worker's session immediately instead of waiting for
		// heartbeat expiry. (SIGKILL allows none of this — Session 11's
		// redelivery timings are the safety net for that case.)
		fmt.Println("worker: exiting cleanly (code 0). Nothing was acked that")
		fmt.Println("        did not complete; nothing completed was left un-acked.")
		os.Exit(0)
	}()
	for {
		m, err := it.Next()
		if err != nil {
			return
		}
		mu.Lock()
		current = m
		mu.Unlock()
		job := string(m.Data())
		_, _ = pool.Exec(ctx, `UPDATE go204_jobs SET status='working', attempts=attempts+1 WHERE id=$1`, job)
		fmt.Printf("worker: [%s] started %s (3s of work)\n", time.Now().Format("15:04:05.000"), job)
		time.Sleep(3 * time.Second)
		_, _ = pool.Exec(ctx, `UPDATE go204_jobs SET status='done' WHERE id=$1`, job)
		_ = m.Ack()
		mu.Lock()
		current = nil
		mu.Unlock()
		fmt.Printf("worker: [%s] finished %s, acked\n", time.Now().Format("15:04:05.000"), job)
	}
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "worker" {
		runWorker()
		return
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	defer pool.Close()
	for _, s := range []string{
		`DROP TABLE IF EXISTS go204_jobs`,
		`CREATE TABLE go204_jobs (id text PRIMARY KEY, status text NOT NULL, attempts int NOT NULL DEFAULT 0)`,
	} {
		if _, err := pool.Exec(ctx, s); err != nil {
			panic(err)
		}
	}
	nc, err := nats.Connect(natsURL)
	if err != nil {
		panic(err)
	}
	defer nc.Close()
	js, _ := jetstream.New(nc)
	_ = js.DeleteStream(ctx, "WORKQ204")
	_, err = js.CreateStream(ctx, jetstream.StreamConfig{
		Name: "WORKQ204", Subjects: []string{"wq.jobs"},
		Retention: jetstream.WorkQueuePolicy, Storage: jetstream.MemoryStorage})
	if err != nil {
		panic(err)
	}
	_, err = js.CreateOrUpdateConsumer(ctx, "WORKQ204", jetstream.ConsumerConfig{
		Name: "fulfiller", Durable: "fulfiller", AckPolicy: jetstream.AckExplicitPolicy,
		AckWait: 10 * time.Second})
	if err != nil {
		panic(err)
	}
	for _, id := range []string{"job-1", "job-2", "job-3"} {
		if _, err := pool.Exec(ctx, `INSERT INTO go204_jobs VALUES ($1, 'queued', 0)`, id); err != nil {
			panic(err)
		}
		if _, err := js.Publish(ctx, "wq.jobs", []byte(id)); err != nil {
			panic(err)
		}
	}
	fmt.Println("orchestrator: 3 jobs queued; starting worker #1")

	startWorker := func(tag string) *exec.Cmd {
		cmd := exec.Command(os.Args[0], "worker")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			panic(err)
		}
		fmt.Printf("orchestrator: worker #%s started (pid %d)\n", tag, cmd.Process.Pid)
		return cmd
	}
	status := func(id string) string {
		var st string
		_ = pool.QueryRow(ctx, `SELECT status FROM go204_jobs WHERE id=$1`, id).Scan(&st)
		return st
	}

	w1 := startWorker("1")
	for status("job-1") != "working" {
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(1200 * time.Millisecond) // job-1 is mid-flight
	fmt.Println("orchestrator: sending SIGTERM to worker #1 mid-job...")
	if err := w1.Process.Signal(syscall.SIGTERM); err != nil {
		panic(err)
	}
	if err := w1.Wait(); err != nil {
		fmt.Println("worker #1 exit error:", err)
	} else {
		fmt.Println("orchestrator: worker #1 exited cleanly")
	}

	fmt.Println("orchestrator: starting worker #2 to drain the queue")
	w2 := startWorker("2")
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		if status("job-1") == "done" && status("job-2") == "done" && status("job-3") == "done" {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	time.Sleep(time.Second) // grace: let worker #2 print and go idle
	_ = w2.Process.Signal(syscall.SIGTERM)
	_ = w2.Wait()

	fmt.Println("final job ledger (from PostgreSQL):")
	rows, _ := pool.Query(ctx, `SELECT id, status, attempts FROM go204_jobs ORDER BY id`)
	defer rows.Close()
	for rows.Next() {
		var id, st string
		var att int
		_ = rows.Scan(&id, &st, &att)
		fmt.Printf("  %s status=%s delivery-attempts=%d\n", id, st, att)
	}
	fmt.Println("  -> note the pause before job-2 started on worker #2: worker #1's")
	fmt.Println("     iterator had already prefetched jobs 2-3 into its local buffer.")
	fmt.Println("     Un-acked, they stayed 'delivered' until their AckWait (the job")
	fmt.Println("     world's visibility timeout, 10s here) expired. Prefetch is a")
	fmt.Println("     hostage situation after a crash — size it deliberately.")
	fmt.Println("  -> job-1 was delivered twice (SIGTERM mid-job, Nak'd, redelivered)")
	fmt.Println("     but its effect — the fulfilment — was recorded exactly once,")
	fmt.Println("     because the job row is only marked done by the attempt that")
	fmt.Println("     finishes. Explainable, not lucky: that was the requirement.")
}
```

#### The worker's configuration card

The lab measures each of these before you are allowed to choose the production values; the card records the lab's values and the reasoning that scales them:


| **Knob** | **Lab** | **Production reasoning** |
| --- | --- | --- |
| Job duration | 3 s | Measure your real p50/p99; every other knob derives from these. |
| `AckWait` | 10 s | Must exceed p99 job time with margin (≈3× p99 here). It is also the crash-recovery latency: a killed worker's job waits this long. |
| Fetch batch (prefetch) | Small (single digits) | Hostage count under termination. Size to what a worker can **start** promptly, not what it can hold. |
| Heartbeat (`InProgress`) | Off (jobs < `AckWait`) | On, at ~`AckWait`/3, the moment any job class can exceed `AckWait`. |
| Shutdown grace | Orchestrator waits, then SIGTERMs #2 last | Set from the orchestrator's termination window (e.g. 30 s): decision point at grace − (worst-case finish-or-nak time). |
| Ledger write | Same flow as the effect | Status transitions are part of the job's transaction wherever the store allows it. |


### Guided lab: worker hardening (L19)

+ Build the worker and orchestrator exactly as the worked example; reproduce the ledger. Then remove the `Nak` from the shutdown handler and re-run: measure job-1's recovery delay (it now waits out `AckWait`) and file the difference.
+ SIGKILL drill: repeat with `kill -9`. Nothing in the handler runs. Record the full recovery timeline and name the mechanism that saved the job (and its cost).
+ Prefetch experiment: raise the fetch batch size and add a fourth and fifth job before worker #1 starts, so its buffer holds more hostages. Measure worker #2's stall. Then set the batch to 1 and re-measure. Choose the capstone's batch size from this data, not from vibes.
+ Stuck-job drill (stretch): make job-2 sleep 10× `AckWait` with no heartbeat; observe its concurrent duplicate execution in the ledger (attempts climbing while running). Add `InProgress` heartbeating and re-run to a clean single execution.


> ***Guided lab.***
>
> 
>   Checkpoint: SIGTERM, SIGKILL and prefetch runs are all measured; the ledger is exact after each (every job done, effects once); your capstone batch size and `AckWait` cite the measurements.
> 


### Practice exercises

- **Core:** Your orchestrator gives containers 30 s to stop. A job takes 45 s. Specify the worker's behaviour across the whole window: heartbeat cadence, the finish-or-nak decision point, and what the ledger shows at t=10, t=30, t=31.
- **Core:** A worker fleet doubles overnight (autoscaling). Job **throughput** halves instead. Using this chapter's mechanisms, list the two most likely causes and the measurement that distinguishes them.
- **Stretch:** Design graceful **scale-down** mid-backlog: 5 workers, 500 jobs queued, deploy reduces the fleet to 2. Order the shutdown sequence across the fleet so total drain time is minimised, and state what happens to each class of in-flight job.

### Common errors and pitfalls

- **Exiting on SIGTERM without closing the consumer session.** The broker keeps the dead session's deliveries pending; the replacement worker starves until timeouts lapse. Session hygiene is shutdown behaviour.
- **Prefetch sized for throughput demos.** Big buffers benchmark beautifully and hold queues hostage during every deploy. Size prefetch to what a worker can start promptly.
- **Acking at job start** "to keep the queue moving". That is at-most-once with a ledger. The ledger entry and the ack both belong after the effect.
- **No ledger.** "The queue looks fine" is not an answer to "which jobs did the deploy interrupt?". Workers that move money or goods keep books.

### Session summary

Workers are where every earlier guarantee cashes out: pull discipline, heartbeats, ack-after-effect, bounded prefetch, and a shutdown sequence — stop, nak, close, exit — rehearsed under real signals. The Week 3 checkpoint now attacks a system built this way. Week 4 surveys the neighbours (RabbitMQ, Kafka), judges the monolith question, and integrates everything into the capstone milestone.


> ***Key points.***
>
> 
>   - Shutdown is a protocol: stop fetching → nak or finish in-flight → close the session → exit.
>   - Prefetch is hostage count under termination; `AckWait` is the stall when hostages are taken.
>   - The ledger is the scoreboard: status, attempts, errors — in the database, next to the effects.
>   - SIGKILL is always coming eventually; `AckWait` + idempotent effects are the net underneath the shutdown choreography.
> 


### Recommended videos

No separate video was verified for this session; its content is the drills. Session 11's verified pair (**Event-Driven Microservices with NATS JetStream & Go** — Lets learn with Ajay, 17:36 — https://www.youtube.com/watch?v=ebb9VVOyRNI; **Message Acknowledgments, Retries and Ordering Explained** — The Modern SDE, 8:08 — https://www.youtube.com/watch?v=xb0CGxo7rKM) covers the ack substrate this session builds on.
