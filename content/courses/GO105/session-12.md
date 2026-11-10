## Chapter 12 — Atomics: sync/atomic and lock-free basics

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** use the typed atomic API correctly; recognise the read-modify-write trap; state when atomics beat a mutex and when they merely hide a design problem


### Theory

#### Per-operation atomicity, nothing more

The typed atomics of `sync/atomic` (Go 1.19+: `atomic.Int64`, `atomic.Bool`, `atomic.Pointer[T]`, and friends) make **single operations** on **single variables** indivisible: a `Load` sees some complete `Store`, an `Add` is one step, a `CompareAndSwap` tests and replaces as one act. Go's atomics are sequentially consistent — there is one global order of atomic operations that all goroutines agree on — which spares you the weaker memory-ordering menus of C++ entirely.

The trap is composition. `Add` is atomic; the sequence `Load`, think, `Store` is not, and worked example 3 in the pitfalls lineage (below) loses updates exactly as the unlocked counter did, only slower to suspect because each line looks safe. Whenever a decision depends on a value, the operation must be a CAS loop: load, compute, compare-and-swap, and **retry the whole decision** if the swap fails, because failure means someone else changed the world under you (exercise 12.2 builds a bounded adder this way). The moment an invariant spans **two** variables — a count and a sum, a flag and the data it publishes — atomics are finished and you are back to Chapter 10's mutex or Chapter 5's channel: atomicity does not compose across locations.

#### Where atomics genuinely win

Independent counters and gauges (metrics), single publication pointers swapped whole (`atomic.Pointer` to an immutable snapshot: readers never block and never see a half-built value), claim and shutdown flags, and the progress words inside lock-free structures built by experts who measured first. There is also an honest cost side: an atomic operation on a cache line that other cores keep modifying pays cache-coherence traffic on every hit — under heavy contention on one hot counter, the atomic can lose to a sharded counter or even to a mutex that batches work per acquisition. Chapter 22 adds atomics to the registry benchmark trio so the numbers, not the folklore, get the last word — including the stretch topic of **false sharing**, where two unrelated variables sharing one cache line tax each other's updates.
#### Worked example: The metrics registry


Ten goroutines update two counters 1,000 times each. Every update is a single atomic `Add`, no lock is taken, the race-detector run is silent, and both totals are exact (10,000 requests; one error per hundred per goroutine = 100). This is the sweet spot in its purest form: two variables, zero joint invariants.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// The typed atomics sweet spot: independent counters that need no
// coordination with each other. One atomic operation per update,
// safe by construction, no lock to hold.
type metrics struct {
	requests atomic.Int64
	errors   atomic.Int64
}

func main() {
	var m metrics
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				m.requests.Add(1)
				if j%100 == 0 {
					m.errors.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println("requests:", m.requests.Load(), "errors:", m.errors.Load())
}```
Real output of a verified run:

```text
requests: 10000 errors: 100
```
=== Worked example: CAS as a claim flag


Sixteen goroutines race to flip one boolean; `CompareAndSwap(false, true)` can succeed for exactly one of them, because the test and the store are a single operation. Print says winners: 1, on every run, without a lock in sight. Extend the shape mentally: a job-claim, a leader latch, a once-only fallback — all are this example with consequences attached.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// CompareAndSwap as a claim flag: exactly one goroutine can flip
// false -> true, so exactly one wins the job, however many race.
func main() {
	var claimed atomic.Bool
	var winners atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if claimed.CompareAndSwap(false, true) {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println("claimants: 16, winners:", winners.Load())
}```
Real output of a verified run:

```text
claimants: 16, winners: 1
```
#### Worked example: The Load/Store trap (a logic bug, not a race)


Every line is a legitimate atomic operation, yet the total comes out short — the captured run lost updates exactly like Chapter 9's unguarded counter. Note carefully what the race detector says about this program: **nothing**, because each access is atomic and synchronised; the bug lives one level up, in the non-atomicity of the sequence. Different tools, different bug classes — Chapter 9's distinction, collecting its second exhibit.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// DELIBERATELY WRONG (a logic trap, not a data race): Load then
// Store is two atomic operations, not one. The sequence is not
// atomic, so updates are lost. The busy loop between Load and
// Store stands in for the real computation a program would do
// with the loaded value, and widens the window so the loss is
// visible on every run instead of occasionally. Atomics make
// single operations safe; they do not compose. Use Add or a
// CAS retry loop.
func main() {
	var n atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				v := n.Load()
				sink := 0
				for k := 0; k < 200; k++ { // "using" the loaded value
					sink += k
				}
				_ = sink
				n.Store(v + 1) // TRAP: another goroutine may have stored since Load
			}
		}()
	}
	wg.Wait()
	fmt.Println("Load/Store counter (expect heavy loss):", n.Load(), "of 10000")
}```
Real output of a verified run:

```text
Load/Store counter (expect heavy loss): 2681 of 10000
```

== Guided lab


Work in a fresh module (`go mod init lab12`).

+ Extend Chapter 10's comparison: add the atomic design to the registry benchmark (counters only — notice the registry's *map* cannot follow you here; state precisely which part of the contract atomics cannot express, and build the honest hybrid: atomic counters + mutex-guarded map, if you judge it worth it).
+ Write a CAS-based "claim exactly one of N jobs" executor: 8 workers, 100 jobs, each job claimed via a shared atomic cursor; prove every job ran exactly once by counting executions per index.
+ Checkpoint 2 lab check: submit the three-way table (channel, mutex, atomic) with your rationale paragraph.


> **Guided lab.**
>
> The claim executor's per-job counts are all exactly 1 across `-race -count=10`. Your three-way table now disagrees with at least one piece of folklore you arrived with — name it in the rationale.


== Practice exercises

*Core — Publish a snapshot (Solution 12.1).* Use atomic.Pointer to swap an immutable config snapshot from version 1 to version 2 while readers load concurrently; readers must only ever see a whole version. Solutions are in Appendix A.

*Core — The CAS retry loop (Solution 12.2).* Implement a bounded add: refuse any addition that would exceed a maximum, using Load + CompareAndSwap with retry. Demonstrate acceptance and refusal. Solutions are in Appendix A.

*Stretch — One flag, honestly scoped (Solution 12.3).* Use atomic.Bool as a shutdown flag and state the exact boundary: the moment a second field must agree with the flag, which tool replaces it, and why. Solutions are in Appendix A.

== Common errors and pitfalls


- *Load–modify–Store.* The most expensive three lines in concurrent code reviews. If a decision intervenes, it is a CAS loop or a lock — no third option.
- *Two atomics, one invariant.* A count and a total updated in separate atomic operations can be observed mid-pair by any reader. Joint facts need joint protection.
- *Assuming "lock-free" means "faster".* A contended CAS loop retries under exactly the load where a mutex queues politely; measure under your contention, not under a demo's.
- *Mixing atomic and plain access to one variable.* One non-atomic access reintroduces the data race the atomics were avoiding. A variable is atomic for its whole life or not at all.

== Session summary


Atomics make single operations on single variables indivisible and sequentially consistent — perfect for independent counters, whole-value publication and claim flags. They do not compose: sequences need CAS retry loops with the decision inside the loop, and multi-variable invariants belong to mutexes or channels. The race detector will not save you from atomic misuse, because these bugs are logical, not data races.


> **Key points.**
>
> 
> 
> - Atomicity is per operation. A Load/Store pair is a race against every other goroutine's good intentions.
> - CAS is the building block; the retry loop is the idiom; the decision lives inside the loop.
> - One variable, no partners: atomics. Two variables, one truth: mutex or channel.
> - Checkpoint 2 closes this week: the three-way registry comparison is the graded artefact.
> 
> 


== Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.
