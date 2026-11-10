## Chapter 10 — sync.Mutex and RWMutex — and the channels-vs-mutex judgement

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** guard shared state correctly with mutexes; choose lock granularity deliberately; state the course's decision framework for channels vs shared memory


### Theory

#### Critical sections, granularity, and the copy trap

A `sync.Mutex` makes the code between `Lock` and `Unlock` a **critical section**: at most one goroutine inside at a time, and the Unlock/Lock pair creates the happens-before edge Chapter 9 requires. Three engineering decisions follow immediately.

**Granularity.** One mutex for a whole struct serialises everything and is simple and often right; one mutex per field invites invariant bugs the moment two fields must agree (exercise 10.2: a transfer between two balances conserves their sum only if both move inside one critical section). Rule: a mutex guards an **invariant**, not a variable. Choose the lock that covers exactly the data whose joint consistency you must preserve.

**Copying.** A mutex must never be copied after first use: the copy has its own state word, locking the copy does not exclude holders of the original, and the illusion of safety is worse than none. Hence mutexes live in structs used through pointers, and `go vet`'s `copylocks` check patrols the rule. The related cost idiom: `defer mu.Unlock()` is the correct default — it survives panics and early returns — and in a genuinely hot, tiny, measured critical section you may hand-place the `Unlock` where the defer measurably costs; benchmark first (Chapter 22), because "defer is slow" is mostly folklore at modern Go speeds.

#### RWMutex: the honest trade

`sync.RWMutex` allows many concurrent readers (`RLock`) or one writer. It wins when reads are frequent, long, and truly concurrent — and loses in the two cases folklore forgets: when reads are trivial (the RW bookkeeping costs more than the Mutex it replaced), and under write pressure, where Go's writer-preference (a waiting writer blocks new readers, preventing starvation) can turn a read-mostly workload into a convoy. `RWMutex` is a measurement result, not an upgrade.

#### The judgement framework (the course's centre)

Go's proverb — **do not communicate by sharing memory; share memory by communicating** — is a default preference with named exceptions, not a law. This course's framework, applied for the rest of the programme:

**Choose channels when** something **moves**: work items through a pipeline, ownership of a value transfers to another goroutine, a signal or result must arrive, a lifetime must be managed (stop, timeout, first error). The communication **is** the design.

**Choose a mutex when** state **stays**: a cache, registry, counter set, or config that lives in one place while many goroutines consult and update it in place — especially when invariants span several fields and operations are short. Forcing an owner goroutine here buys a hop of latency on every access and a mailbox where a struct field belonged.

**Choose atomics when** exactly one variable, no partners, no invariants (Chapter 12).

The two worked examples are deliberately the same registry built both ways, with identical behaviour: the choice between them is not correctness but shape and cost, and Session 10's lab has you benchmark both so that Chapter 22 can add atomics and make it three.
#### Worked example: Design 1: mutex-guarded registry


Eight goroutines each record 500 hits on two pages against a shared map. `Snapshot` copies under the same lock — returning the live map would hand callers an unguarded alias, recreating the race outside the critical section. Exact totals (4000 per page) under a race-detector run, as captured.

```go
package main

import (
	"fmt"
	"sync"
)

// behaviour is the shared contract: both designs must produce
// identical, exact results under the same concurrent load.
func behaviour(newRegistry func() interface {
	Hit(page string)
	Snapshot() map[string]int
}) {
	r := newRegistry()
	var wg sync.WaitGroup
	for u := 0; u < 8; u++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				r.Hit("/index")
				r.Hit("/about")
			}
		}()
	}
	wg.Wait()
	snap := r.Snapshot()
	fmt.Println("/about:", snap["/about"], "/index:", snap["/index"])
}

// Design 1: mutex-guarded map. The state stays in one place and
// many goroutines consult it: the mutex's home ground.
type mutexRegistry struct {
	mu    sync.Mutex
	count map[string]int
}

func (r *mutexRegistry) Hit(page string) {
	r.mu.Lock()
	r.count[page]++
	r.mu.Unlock()
}

func (r *mutexRegistry) Snapshot() map[string]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]int, len(r.count))
	for k, v := range r.count {
		out[k] = v
	}
	return out
}

func main() {
	behaviour(func() interface {
		Hit(string)
		Snapshot() map[string]int
	} {
		return &mutexRegistry{count: make(map[string]int)}
	})
}```
Real output of a verified run:

```text
/about: 4000 /index: 4000
```
=== Worked example: Design 2: channel-owned registry


The same contract with no locks at all: the map is a local variable of the owner goroutine (Chapter 5's confinement), hits are messages, a snapshot is a request with a reply channel. Identical output under `-race`. The behavioural equality is the point — both designs are *correct*; the framework and the benchmark decide which one your situation wants. Note the honest cost visible in the code: `Snapshot` now blocks until the owner is scheduled, and `Hit` blocks when the owner is busy, where the mutex version only contended on the lock itself.

```go
package main

import (
	"fmt"
	"sync"
)

// behaviour is the shared contract: both designs must produce
// identical, exact results under the same concurrent load.
func behaviour(newRegistry func() interface {
	Hit(page string)
	Snapshot() map[string]int
}) {
	r := newRegistry()
	var wg sync.WaitGroup
	for u := 0; u < 8; u++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				r.Hit("/index")
				r.Hit("/about")
			}
		}()
	}
	wg.Wait()
	snap := r.Snapshot()
	fmt.Println("/about:", snap["/about"], "/index:", snap["/index"])
}

// Design 2: channel-owned map. One owner goroutine holds the map;
// Hit and Snapshot are messages to it. No locks anywhere.
type chanRegistry struct {
	hits  chan string
	snaps chan chan map[string]int
}

func (r *chanRegistry) run() {
	count := make(map[string]int)
	for {
		select {
		case p := <-r.hits:
			count[p]++
		case reply := <-r.snaps:
			out := make(map[string]int, len(count))
			for k, v := range count {
				out[k] = v
			}
			reply <- out
		}
	}
}

func (r *chanRegistry) Hit(page string)     { r.hits <- page }
func (r *chanRegistry) Snapshot() map[string]int {
	reply := make(chan map[string]int)
	r.snaps <- reply
	return <-reply
}

func main() {
	r := &chanRegistry{hits: make(chan string), snaps: make(chan chan map[string]int)}
	go r.run()
	behaviour(func() interface {
		Hit(string)
		Snapshot() map[string]int
	} {
		return r
	})
}```
Real output of a verified run:

```text
/about: 4000 /index: 4000
```

### Guided lab


Work in a fresh module (`go mod init lab10`).

+ Implement both registries behind one shared test (write behaviour tests against an interface, run them against both constructors, under `-race -count=10`).
+ Benchmark both under two loads: read-heavy (95% snapshots of a small map — note this punishes the channel design, say why before you run it) and write-heavy (all hits). Record the table Checkpoint 2 will ask for.
+ Write the rationale paragraph the framework demands: for a sessions registry in a web service, which design, and what measurement would change your mind?


> ***Guided lab.***
>
> Both implementations pass the identical suite under `-race`. Your benchmark table shows at least one load where each design wins — if it does not, your loads are not different enough; sharpen them.


### Practice exercises

**Core — RWMutex where it earns (Solution 10.1).** Guard a read-mostly map with RWMutex across 10,000 concurrent reads, and state the two conditions that justify RW over plain Mutex. Solutions are in Appendix A.

**Core — Granularity follows the invariant (Solution 10.2).** Implement a two-balance transfer that conserves the total across 50 concurrent transfers. One lock; explain why two locks break it. Solutions are in Appendix A.

**Stretch — The verdict is the deliverable (Solution 10.3).** For a reloadable config read on every request: pick mutex, channel-owner or atomic publication, and defend the pick against the other two in three sentences. Solutions are in Appendix A.

### Common errors and pitfalls


- `lock copied` / copylocks vet findings — a Mutex (or a struct containing one) passed or returned by value. Pointers everywhere the lock lives.
- **Returning internal state from a guarded accessor.** A snapshot that aliases the live map exports the race to every caller. Copy under the lock.
- **RWMutex by default.** For cheap reads it is slower than Mutex, and writer-preference surprises appear exactly when traffic grows.
- **Holding a lock across a blocking call.** A critical section containing a channel send or I/O holds every contender hostage — and writes Chapter 19's deadlocks. Compute inside, communicate outside.

### Session summary


Mutexes guard invariants, not variables; granularity is chosen to cover exactly the data that must stay jointly consistent, and locks are never copied. RWMutex is a measured choice for genuinely concurrent, non-trivial reads. The chapter's permanent contribution is the framework: channels when work or ownership moves, mutexes when state stays and is consulted in place, atomics for lone variables — argued from the shape of the problem and confirmed by benchmark.


> ***Key points.***
>
> 
> 
> - One lock per invariant. Copy a lock and you have two locks and no protection.
> - Snapshots copy. Never let internal state escape the critical section by reference.
> - RWMutex wins on measured, concurrent, non-trivial reads — and can lose everywhere else.
> - Channels move things; mutexes guard places; that sentence decides most designs.
> 
> 


### Recommended videos

- **GopherCon 2023: Building a Highly Concurrent Cache in Go** — Konrad Reiche (40:23). A production cache argued about with measurements: the framework of this chapter, applied at scale. https://www.youtube.com/watch?v=vT5zI6-sKe8
