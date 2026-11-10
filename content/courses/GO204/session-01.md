## Chapter 1 — Why Systems Distribute, and Why They Fail

### Objectives and time budget

Time: 2 hours — 45 minutes theory, 75 minutes hands-on. By the end of this session you can: state the fallacies of distributed computing and give a concrete backend example of each; explain partial failure and why it differs from a local call failing; and articulate what a timeout does and does not tell the caller.

This session teaches no framework and writes almost no production code. It exists because every later session is a consequence of the facts established here, and because the most expensive bugs in distributed systems are not coding errors — they are wrong assumptions, held confidently, about what a network call means.

### Theory

#### Why systems distribute at all

A single process on a single machine is the simplest correct system you will ever build: calls are function calls, state is memory, and failure is total and obvious. Systems distribute for only a few honest reasons:

- **Scale**: one machine cannot hold the data, the connections, or the CPU load.
- **Team boundaries**: fifty engineers cannot all deploy one binary safely; separate services let teams own and ship independently.
- **Fault isolation**: a failure in recommendations should not take down checkout.
- **Geography and compliance**: data must live in a region; users must be near the service.

Against those, weigh the reasons not to distribute: every boundary you add converts a function call into a network call, and a network call can fail in ways a function call cannot. Distribution is a cost you pay to buy scale or independence. Session 21 returns to this trade-off with the whole course's evidence behind it.

#### The eight fallacies

In 1994 Peter Deutsch and colleagues at Sun Microsystems listed the assumptions programmers new to distributed systems reliably make. All eight are false:

1. **The network is reliable.** Packets are dropped, connections reset, switches reboot. Any send can fail — or worse, half-succeed.
2. **Latency is zero.** A function call takes nanoseconds. A network call takes microseconds on loopback, milliseconds across a data centre, tens of milliseconds across a region — and the tail (p99) is far worse than the average.
3. **Bandwidth is infinite.** It is not, and serialising a large payload costs CPU as well as wire time.
4. **The network is secure.** Anyone on the path may read or modify traffic; that is what TLS is for (GO202), and it is why "internal" traffic is not automatically trusted traffic.
5. **Topology does not change.** Services move, IPs change, instances are replaced. Anything cached about "where things are" ages.
6. **There is one administrator.** The service you call is deployed by another team, on their schedule, possibly mid-incident.
7. **Transport cost is zero.** Serialisation, copying, TLS handshakes and connection management are real work on both ends.
8. **The network is homogeneous.** One client is a data-centre peer; another is a phone on a train. Design for the worst caller you actually have.

You will meet each fallacy again in this course wearing a disguise: fallacy 1 behind every retry discussion, fallacy 2 behind every deadline, fallacy 5 behind service discovery, fallacy 6 behind every schema-evolution rule in Session 2.

#### Partial failure: the defining problem

When a local call fails, it fails completely: an exception, an error return, a crashed process. You know the outcome. When a network call fails, you face a third possibility that local calls never produce: **you do not know the outcome**. The request may never have arrived. It may have arrived and been processed, with the reply lost. It may be processed **right now**, slowly. The callee may be dead, or merely unreachable from you while serving everyone else happily. This is partial failure — part of the system broken, the rest working, and no observer who can see the whole truth.

Partial failure, not scale, is why this course exists. It forces the defining questions of distributed design. If I retry, might I do the work twice? (Sessions 13–14.) If I give up, might the work happen anyway, later, unseen? (Session 17.) How long am I willing to wait before deciding I do not know? (Session 5.)

#### The ambiguous timeout

A timeout is a decision by the caller to stop waiting. It conveys exactly one fact — "no reply arrived within my budget" — and is silent about the three very different realities behind it: the request was lost, the reply was lost, or the work is still running. Treating "timed out" as "failed, safe to retry blindly" is the root cause of most duplicate-charge and double-booking defects in production systems. Session 5 turns this into engineering: deadlines, budgeting, and handlers that stop wasting work when the caller has gone. Week 3 turns it into the idempotency discipline that makes retrying safe.

### Worked example: the anatomy of a call

This program measures the three call shapes and then demonstrates the ambiguous timeout directly. It is complete; run it.

```go
// Chapter 1 worked example: the anatomy of a call.
// Compares an in-process call, a loopback HTTP call, and a loopback
// call to a slow handler — with and without a client timeout.
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func inProcess(n int) int { return n * 2 }

func main() {
	// --- Experiment A: in-process vs loopback, 1000 calls each ---
	const calls = 1000
	start := time.Now()
	for i := 0; i < calls; i++ {
		_ = inProcess(i)
	}
	inProc := time.Since(start)

	mux := http.NewServeMux()
	mux.HandleFunc("/fast", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(800 * time.Millisecond) // work the client cannot see
		fmt.Fprint(w, "slow-done")
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Close() }()
	base := "http://" + ln.Addr().String()

	start = time.Now()
	for i := 0; i < calls; i++ {
		resp, err := http.Get(base + "/fast")
		if err != nil {
			panic(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}
	loop := time.Since(start)
	fmt.Printf("A: %d in-process calls: %v (%.0f ns/call)\n", calls, inProc, float64(inProc.Nanoseconds())/calls)
	fmt.Printf("A: %d loopback HTTP calls: %v (%.0f us/call) — %.0fx slower\n",
		calls, loop, float64(loop.Nanoseconds())/calls/1000, float64(loop)/float64(inProc))

	// --- Experiment B: the ambiguous timeout ---
	// No timeout: the client waits and learns the truth.
	t0 := time.Now()
	resp, err := http.Get(base + "/slow")
	if err != nil {
		panic(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	fmt.Printf("B: no timeout: after %v client received %q (server DID the work)\n",
		time.Since(t0).Round(time.Millisecond), body)

	// 200ms timeout: the client gives up. Did the server stop? No.
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/slow", nil)
	t0 = time.Now()
	_, err = http.DefaultClient.Do(req)
	fmt.Printf("B: 200ms timeout: after %v client error: %v\n", time.Since(t0).Round(time.Millisecond), err)
	fmt.Println("B: the server handler is still sleeping and will still write its")
	fmt.Println("   response to a connection nobody is reading. A timeout means")
	fmt.Println("   'the caller stopped waiting' — never 'the work did not happen'.")
	time.Sleep(900 * time.Millisecond) // let the slow handler finish before exit
}
```

**Output** (captured from a real run; your timings will differ, the orders of magnitude will not):

```
A: 1000 in-process calls: 862ns (1 ns/call)
A: 1000 loopback HTTP calls: 817.671541ms (818 us/call) — 948575x slower
B: no timeout: after 801ms client received "slow-done" (server DID the work)
B: 200ms timeout: after 208ms client error: Get "http://127.0.0.1:34427/slow": context deadline exceeded
B: the server handler is still sleeping and will still write its
   response to a connection nobody is reading. A timeout means
   'the caller stopped waiting' — never 'the work did not happen'.
```

Read the numbers carefully. Even on loopback — no switch, no router, no other machine — an HTTP call costs roughly a million times a function call in this measurement (the in-process loop is partly optimised by the compiler, which is itself a lesson: the local side of the comparison can be **too** fast to measure honestly). Across a real network the gap narrows but stays at five to six orders of magnitude. And in Experiment B, note what the client with the 200 ms timeout actually knows at the moment it gives up: nothing about the server, which completes the work 600 ms later regardless.

#### The eight fallacies, mapped to this course

Keep this table open for the whole course; every later session is one row's answer.


| **Fallacy** | **What it looks like in a Go backend** | **Answered in** |
| --- | --- | --- |
| 1. The network is reliable | A publish that "succeeded" and never arrived; an ack lost after the effect landed | Sessions 11–13, 17 |
| 2. Latency is zero | A p99 ten times the mean; a chain of "fast" calls blowing the edge budget | Sessions 5, 15 |
| 3. Bandwidth is infinite | A 40 MB import stream stalling a shared connection for every other call | Session 6 |
| 4. The network is secure | Plaintext gRPC between services "because it is internal" | GO202; Session 7's auth hook |
| 5. Topology does not change | A hard-coded `inventory:50051` surviving exactly one redeploy | Sessions 3, 8 |
| 6. There is one administrator | The other team deploys at noon; your client meets a schema from the future | Sessions 2, 16 |
| 7. Transport cost is zero | Serialisation and TLS dominating a chatty endpoint's CPU profile | Sessions 2, 6 |
| 8. The network is homogeneous | The data-centre client fine, the field device on 3G timing out | Session 5 |


### Guided lab: failure-mode field notes

+ Re-run the worked example three times. Record how much the loopback figure moves between runs and write one sentence on what that variance means for any design that depends on a latency **average**.
+ Change the slow handler's sleep to 2 seconds and the client timeout to 500 ms. Before running, predict exactly what the client prints and what the server does, and when. Run it and score your prediction.
+ Add a third handler that sleeps a random 0–900 ms. Call it 20 times with a 300 ms timeout and count successes. Those "failures" all completed their work server-side. Write down, in your own words, what a retry would do to this endpoint if the handler charged a card.
+ Start your course repo's failure-mode field notes: one page, each of the eight fallacies, and beside each the lab evidence or a concrete example from a system you know.


> ***Guided lab.***
>
> 
>   Checkpoint: your notes should now contain, for fallacy 1 and fallacy 2, a measured fact from your own runs — not a quotation. If they contain only definitions, redo steps 1 and 3.
> 


### Practice exercises

- **Core:** Extend Experiment B so the slow handler logs a line with a timestamp when it finishes. Run the timed-out call and capture both sides' timelines in your notes: client gave up at T+200 ms; server finished at T+800 ms. This two-timeline view is the correct mental picture for every timeout you will ever set.
- **Core:** A payment endpoint processes a charge in 700 ms on average. A client sets a 500 ms timeout and retries immediately on timeout, up to 3 times, and the endpoint is **not** idempotent. In your notes, enumerate every possible final state of the customer's account, and which of them the client can distinguish. (Solution in Appendix A.)
- **Stretch:** Repeat Experiment A with the HTTP calls made concurrently from 50 goroutines. Does throughput scale linearly? What becomes the bottleneck first, and how does that change the fallacy-2 discussion?

### Common errors and pitfalls

- **Treating a timeout error as a failure verdict.** `context deadline exceeded` describes your waiting, not their working. Every design in Week 3 exists because of this distinction.
- **Quoting average latency in design discussions.** Averages hide the tail; the requests that time out live in the tail. When you budget deadlines (Session 5), budget for percentiles.
- **Benchmarking a network call against an optimised-away local call.** If the local result is unused, the compiler may delete the work. Check what you actually measured before quoting a ratio — this chapter's own output carries that warning deliberately.

### Session summary

Systems distribute for scale, team boundaries and fault isolation — and pay for it with partial failure: the state where a call's outcome is unknown. A timeout is the caller giving up, not the work failing. The eight fallacies are the checklist of assumptions to unlearn; the rest of the course is the machinery — schemas, deadlines, acknowledgements, deduplication, outboxes — that each fallacy makes necessary.


> ***Key points.***
>
> 
>   - A network call is not a slow function call; it is a function call whose outcome can be **unknown**.
>   - Partial failure is the defining problem of distributed systems.
>   - A timeout means "I stopped waiting". It never means "it did not happen".
>   - Every retry question is really the question: what if it actually succeeded?
> 


### Recommended videos

- **System Design: What Makes Distributed Systems So Hard?** — Engineering Visualized, 6:10 — https://www.youtube.com/watch?v=R5Cxb95cIjM — The catalogue of failure modes — partial failure, duplicates, retry storms — that this course takes one at a time.
- **08. Why Distributed Systems Fail Silently — DDIA Explained** — Snugify, 10:02 — https://www.youtube.com/watch?v=EZlpoZeCL_I — Why partial failures are more dangerous than total ones, and why a timeout tells you almost nothing.
