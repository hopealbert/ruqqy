## Chapter 19 — Deadlocks: recognising and preventing the standstill

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** state the four deadlock conditions in Go terms; classify a hung program from its stack dump; apply the standard preventions


### Theory

#### The four conditions, in Go terms

A deadlock needs four conditions simultaneously (Coffman, translated): goroutines **hold** resources (a lock, a channel slot, a partner's attention) while **waiting** for more; resources are not preemptible (you cannot take a mutex from its holder); holders wait rather than release; and the waits form a **cycle**. Break any one condition and that deadlock shape dies. The practical preventions map to the conditions one-to-one: consistent global lock ordering (kills cycles), never blocking while holding a lock you do not need (kills hold-and-wait), timeouts and contexts on waits (simulated preemption), and smaller critical sections (shrinks the window where cycles can form).

#### The runtime's detector, and its hard limit

When **every** goroutine in the process is blocked with no possibility of progress, the runtime gives up loudly: `fatal error: all goroutines are asleep - deadlock!`, followed by a dump of every goroutine and its state. Worked example 1 produces exactly this — two goroutines in `chan send`, each waiting for the other. Learn to love this error: it is the honest one.

Its limit is the chapter's darker half: the detector sees **total** deadlock only. A service in which two request handlers wedge on opposite-ordered locks while a health-check loop keeps serving is in **partial** deadlock — permanently broken, permanently silent, and (worked example 2) externally indistinguishable from health until someone reads a goroutine dump. Real deadlocks in production are overwhelmingly partial. Your diagnostic instrument there is the all-goroutine stack dump you request yourself (SIGQUIT on Unix, or the goroutine profile of Chapter 20): find goroutines parked in `chan send`, `chan receive`, `select`, or `sem lock`, name what each is waiting for, and look for the cycle among them. That pairing-and-cycle exercise, done on this chapter's real captures, is the lab.

#### Reading a dump

A dump entry gives you a goroutine's state, its stack, and its creator. States worth memorising: `chan send`/`chan receive` (parked on a channel), `select` (parked in a select), `sem lock` (parked on a mutex or WaitGroup), `sleep`, `IO wait` (parked on the netpoller — usually healthy), and `running`/`runnable`. Diagnosis is accounting: every parked goroutine is waiting for an event; list the events; the event whose only possible producer is itself parked is your cycle.
#### Worked example: Total deadlock: the runtime speaks


Two channel sends, each awaiting the other's receive that can now never happen. The captured output is complete, not excerpted: the fatal error, goroutine 1 in `chan send` at the second send, goroutine 6 in `chan send` at the first, its creation line pointing back into `main`. Everything you need is in those two states — the wait cycle is two lines long.

```go
package main

// DELIBERATELY DEADLOCKED: each goroutine sends on a channel the
// other is not yet receiving from. With every goroutine asleep,
// the runtime's own detector fires: this is the ONLY deadlock
// shape it can see. A partial deadlock in a live service, where
// other goroutines still run, hangs silently instead.
func main() {
	a := make(chan int)
	b := make(chan int)
	go func() {
		a <- 1 // blocks: nobody receiving from a yet
		<-b
	}()
	b <- 2 // main blocks too: circular wait, total deadlock
	<-a
}```
Real output of a verified run:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan send]:
main.main()
	deliverables/packs-work/GO105/codecheck/ch19-ex1-bad/main.go:15 +0xa6

goroutine 6 [chan send]:
main.main.func1()
	deliverables/packs-work/GO105/codecheck/ch19-ex1-bad/main.go:12 +0x27
created by main.main in goroutine 1
	deliverables/packs-work/GO105/codecheck/ch19-ex1-bad/main.go:11 +0x95
exit status 2
```
=== Worked example: Partial deadlock: the runtime is silent


Opposite lock orders plus one healthy goroutine equals a hang with no fatal error: the captured run had to be *killed* after repeated "health check OK" lines — the pack's record of this program is a timeout, not an exit. In a service, the equivalent evidence is a SIGQUIT dump showing two goroutines parked in `Mutex.Lock` frames, each holding what the other wants. Prevention is Chapter 19's first paragraph with its sleeves rolled up: one global lock order, everywhere, enforced in review — the fixed version below is the same program with the order unified.

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// DELIBERATELY DEADLOCKED, and invisible to the runtime
// detector: two goroutines take two locks in opposite orders,
// while a third goroutine (the stand-in for "the rest of the
// service") keeps running healthily. Because not every
// goroutine is asleep, the fatal error never fires: the two
// workers hang forever and main waits forever, while the
// service looks alive. This is the production shape of deadlock.
func main() {
	var muA, muB sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		muA.Lock()
		time.Sleep(10 * time.Millisecond) // hold A, let the other take B
		muB.Lock()                        // waits for B, holding A
		muB.Unlock()
		muA.Unlock()
	}()
	go func() {
		defer wg.Done()
		muB.Lock()
		time.Sleep(10 * time.Millisecond)
		muA.Lock() // waits for A, holding B: cycle complete
		muA.Unlock()
		muB.Unlock()
	}()
	go func() { // the healthy remainder of the service
		for {
			time.Sleep(500 * time.Millisecond)
			fmt.Println("health check OK (the service looks fine)")
		}
	}()
	wg.Wait() // never returns
	fmt.Println("both workers finished (never printed)")
}```
Real output of a verified run:

```text
health check OK (the service looks fine)
health check OK (the service looks fine)
health check OK (the service looks fine)
health check OK (the service looks fine)
health check OK (the service looks fine)
health check OK (the service looks fine)
health check OK (the service looks fine)
health check OK (the service looks fine)
... [trimmed]
```
#### Worked example: The fix: one order, no cycle


Both workers now take A before B. A cycle needs at least one participant to buck the order; with none, this deadlock shape is impossible **by construction** — the strongest kind of fix, because it does not depend on timing, load, or luck.

```go
package main

import (
	"fmt"
	"sync"
)

// The fix for ch19-ex2-bad: both goroutines acquire in the SAME
// global order (A before B). No cycle can form, so no deadlock
// of this shape is possible, by construction.
func main() {
	var muA, muB sync.Mutex
	var wg sync.WaitGroup
	work := func(name string) {
		defer wg.Done()
		muA.Lock()
		muB.Lock()
		fmt.Println(name, "holds both locks, working")
		muB.Unlock()
		muA.Unlock()
	}
	wg.Add(2)
	go work("first")
	go work("second")
	wg.Wait()
	fmt.Println("both finished: consistent lock order works")
}```
Real output of a verified run:

```text
first holds both locks, working
second holds both locks, working
both finished: consistent lock order works
```

== Guided lab


Work in a fresh module (`go mod init lab19`).

+ The gallery: build all four hangs — (i) this chapter's circular channel wait; (ii) the opposite-order locks *without* the healthy goroutine (observe the runtime catching it, and explain why removing a goroutine changed the detector's verdict); (iii) a WaitGroup whose count is one too high; (iv) a send on a full unbuffered-by-mistake channel with its receiver waiting on the sender. For each: capture the dump or the hang, pair the waiters, name the cycle, fix, and state which Coffman condition your fix broke.
+ SIGQUIT drill: run the partial-deadlock program, send it SIGQUIT, and annotate the real dump: find the two `Mutex.Lock` frames and the healthy goroutine, in the dump's own words.
+ Write your team's lock-order rule as you would in a codebase's CONTRIBUTING file: one paragraph, enforceable in review.


> **Guided lab.**
>
> Gallery item (ii) *does* trigger the fatal error — total versus partial is about whether anything at all can still run, not about the locks. Your SIGQUIT dump shows two parked lock-waiters and one sleeping health loop.


== Practice exercises

*Core — Read the dump (Solution 19.1).* Given Chapter 19's captured total-deadlock dump, list each goroutine's state, its wait target, and the cycle, in the chapter's accounting format. Solutions are in Appendix A.

*Core — Never block holding a lock (Solution 19.2).* Restructure a worker that sends on a channel while holding a mutex: compute inside the lock, send outside it. State which Coffman condition you broke. Solutions are in Appendix A.

*Stretch — A wait with an expiry (Solution 19.3).* Wrap a channel wait in a timeout so a stuck partner degrades one call instead of the process, and state what the timeout must trigger operationally (an alert, not silent tolerance). Solutions are in Appendix A.

== Common errors and pitfalls


- *Trusting the runtime to catch deadlocks.* It catches the total kind. The partial kind — the production kind — is silent by design; your monitoring of goroutine counts and your dump-reading skill are the detector.
- *Fixing a deadlock by adding a sleep.* Reordering by timing hides the cycle until load changes the timing back. Fix the order, the holding, or the cycle — structurally.
- *Locking "just in case" around channel operations.* A mutex held across a send is hold-and-wait with extra steps.
- *Reading a dump's goroutine *numbers* as identities.* Numbers are per-run artefacts; states and stack frames are the evidence.

== Session summary


Deadlocks need hold-and-wait, no preemption, and a cycle. The runtime detects only the total case and says so in a fatal error you should learn to read fluently; partial deadlocks — two handlers wedged, the service breathing — require your own dumps and the pairing discipline of this chapter. Prevention outranks diagnosis: one lock order, no blocking under lock, timeouts on waits, small critical sections.


> **Key points.**
>
> 
> 
> - Total deadlock: the runtime shouts. Partial deadlock: it filing-cabinets your service while the health checks pass.
> - Diagnosis is accounting: states, wait targets, find the cycle.
> - One global lock order kills the most common cycle by construction.
> 
> 


== Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.
