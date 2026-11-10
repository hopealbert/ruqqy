## Chapter 11 — The rest of sync: Once, Pool, Map, Cond

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** initialise exactly once under concurrency; use `sync.Pool` for its actual purpose; state when `sync.Map` is and is not the right structure


### Theory

#### sync.Once: exactly once, with an edge

`sync.Once` runs a function exactly once, however many goroutines call `Do` concurrently, and — the part that makes it a synchronisation primitive rather than a flag — everything the function does **happens before** every `Do` returns. That edge is what the naive check-then-act of Chapter 9 lacked, and worked example 1 shows both versions, the broken one's race captured for real. Two cautions: calling `Do` re-entrantly from inside its own function deadlocks (the inner `Do` waits for the outer to finish), and a `Once` whose function panicked is still considered used — the initialisation is spent. Since Go 1.21, prefer the typed wrappers where they fit: `sync.OnceFunc` turns lazy work into a plain function, `sync.OnceValue` / `sync.OnceValues` memoise a computation or a (value, error) pair, and example 2 shows how much ceremony they remove.

#### sync.Pool: a recycling bin, not a warehouse

`sync.Pool` holds temporary objects (scratch buffers are the canonical case) for reuse across goroutines, with a private slot per P plus a shared victim cache. Its defining property is hostile to intuition: **any item in the pool may be dropped at any garbage collection**, silently. Therefore Pool is only ever a performance optimisation for objects whose loss is a non-event — reusable scratch space you could equally `New` fresh — and it is actively harmful for anything with identity or obligations: connections, sessions, buffers holding unflushed data. Rules of engagement: reset an object **before** `Put`, never `Put` something a caller still references, and never let correctness depend on getting the same object back. Measured honestly, Pool earns its place when allocation churn of reusable buffers measurably feeds the GC; the lab measures exactly that rather than asserting it.

#### sync.Map and sync.Cond, at their true sizes

`sync.Map` is a specialised structure optimised for two workloads: keys written once and read many times (a cache of immutable entries), and disjoint key sets written by different goroutines. Outside those shapes, a mutex-guarded ordinary map is faster, type-safe (Map is `any`-typed) and simpler to reason about — the default remains Chapter 10's design. `sync.Cond` broadcasts wake-ups to waiters on a condition; it is real, occasionally right, and almost always replaceable by a channel close (broadcast) or a select — reading-level familiarity is the honest goal, and the course's designs never require it.
#### Worked example: Check-then-act initialisation, racing


The naive lazy singleton from Chapter 9's autopsy list, run under the detector: two goroutines both observe `cfg == nil`, and the unsynchronised read/write of the pointer is itself the race the report names. Even when no double-build is **visible**, the program has no edge guaranteeing a reader sees the fully-built config rather than a half-published pointer.

```go
package main

import (
	"fmt"
	"sync"
)

// DELIBERATELY RACY: check-then-act initialisation. Two goroutines
// can both observe cfg == nil and both build the config; the
// unsynchronised read/write of cfg is also a data race.
var cfg *config

type config struct{ DSN string }

func getConfig() *config {
	if cfg == nil { // check
		cfg = &config{DSN: "postgres://db:5432/app"} // act: too late
	}
	return cfg
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = getConfig()
		}()
	}
	wg.Wait()
	fmt.Println("config built, DSN:", getConfig().DSN)
}```
Real output of a verified run:

```text
config built, DSN: postgres://db:5432/app
==================
WARNING: DATA RACE
Read at 0x0000005e9c00 by goroutine 8:
  main.getConfig()
      deliverables/packs-work/GO105/codecheck/ch11-ex1-bad/main.go:16 +0x74
  main.main.func1()
      deliverables/packs-work/GO105/codecheck/ch11-ex1-bad/main.go:28 +0xfb

Previous write at 0x0000005e9c00 by goroutine 14:
  main.getConfig()
      deliverables/packs-work/GO105/codecheck/ch11-ex1-bad/main.go:17 +0xcb
  main.main.func1()
      deliverables/packs-work/GO105/codecheck/ch11-ex1-bad/main.go:28 +0xfb

Goroutine 8 (running) created at:
  main.main()
      deliverables/packs-work/GO105/codecheck/ch11-ex1-bad/main.go:26 +0x59

Goroutine 14 (finished) created at:
  main.main()
      deliverables/packs-work/GO105/codecheck/ch11-ex1-bad/main.go:26 +0x59
==================
Found 1 data race(s)
exit status 66
```
=== Worked example: The same initialisation with Once


Under the race detector: silent, and the `builds` counter proves the initialiser ran exactly once despite eight concurrent callers. The correctness argument is now one sentence — `Once.Do` provides the edge — which is the entire reason the primitive exists.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// sync.Once gives exactly-once initialisation with the
// happens-before guarantee the naive version lacked: everything
// done inside f happens before Do returns, for every caller.
var (
	once     sync.Once
	cfg      *config
	builds   atomic.Int64
)

type config struct{ DSN string }

func getConfig() *config {
	once.Do(func() {
		builds.Add(1)
		cfg = &config{DSN: "postgres://db:5432/app"}
	})
	return cfg
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = getConfig()
		}()
	}
	wg.Wait()
	fmt.Println("builds:", builds.Load(), "DSN:", getConfig().DSN)
}```
Real output of a verified run:

```text
builds: 1 DSN: postgres://db:5432/app
```
#### Worked example: OnceValue and OnceValues


The memoised-function forms remove the package-level `Once` variable and the getter ceremony. Note the single `(computing limits...)` line in the captured output across two calls: exactly-once is visible, not asserted.

```go
package main

import (
	"fmt"
	"sync"
)

// OnceValue and OnceValues (Go 1.21+) wrap Once in a function:
// cleaner call sites, same exactly-once guarantee.
var loadLimits = sync.OnceValue(func() int {
	fmt.Println("(computing limits...)")
	return 250
})

var loadPair = sync.OnceValues(func() (string, error) {
	return "eu-west", nil
})

func main() {
	fmt.Println("limit:", loadLimits()) // computes here, first call only
	fmt.Println("limit:", loadLimits()) // remembered, no recomputation
	region, err := loadPair()
	fmt.Println("region:", region, "err:", err)
}```
Real output of a verified run:

```text
(computing limits...)
limit: 250
limit: 250
region: eu-west err: <nil>
```

=== Worked example: Worked example 11.3 — The Pool's home fixture, measured


Now the positive case, with numbers. The benchmark writes 256 bytes into a buffer two ways: allocating a fresh `bytes.Buffer` per call, and taking one from a `sync.Pool` — resetting before `Put`, exactly per the rules. Same machine as the rest of the pack (AMD EPYC 9D25, this environment), ten thousand iterations each. The code under test and its benchmark:

```go
package bufpool

import (
	"bytes"
	"sync"
)

var pool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// Fresh allocates a new buffer per call.
func Fresh(n int) int {
	b := new(bytes.Buffer)
	for i := 0; i < n; i++ {
		b.WriteByte('x')
	}
	return b.Len()
}

// Pooled reuses a buffer and resets it before returning it -
// the whole contract of Chapter 11 in two lines.
func Pooled(n int) int {
	b := pool.Get().(*bytes.Buffer)
	for i := 0; i < n; i++ {
		b.WriteByte('x')
	}
	l := b.Len()
	b.Reset() // reset BEFORE Put
	pool.Put(b)
	return l
}```
Real output of a verified run:

```text
goos: linux
goarch: amd64
pkg: codecheck/ch11ex3
cpu: AMD EPYC 9D25 126-Core Processor               
BenchmarkFresh-4    	   10000	     11705 ns/op	     448 B/op	       3 allocs/op
BenchmarkPooled-4   	   10000	      6477 ns/op	       0 B/op	       0 allocs/op
PASS
ok  	codecheck/ch11ex3	0.501s
```


```go
package bufpool

import "testing"

func BenchmarkFresh(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Fresh(256)
	}
}

func BenchmarkPooled(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Pooled(256)
	}
}```


The result is the Pool's whole argument in one row: identical work at roughly half the time and — the figure that matters — *0 B/op, 0 allocs/op* against 448 B/op and 3 allocs/op. Every one of those allocations was future GC work and future pauses; the pool converted allocation pressure into reuse. Held next to Worked example 11.1's failure, the criterion sharpens: pool what is *disposable and hot* (a scratch buffer), never what is *obliged and cold* (a connection). Both halves of that sentence are now things you have measured, not memorised.

== Guided lab


Work in a fresh module (`go mod init lab11`).

+ Reproduce the three-way comparison from the outline: naive check-then-set (race evidence required), mutex-guarded getter, and `Once`. Argue in five lines which of the three a code review should accept for (a) process-wide config, (b) a per-request lazy value.
+ Buffer recycling measurement: format 100,000 records with a fresh `bytes.Buffer` each versus a `sync.Pool` of reset buffers; benchmark both with `-benchmem` and report allocations per operation, not just time.
+ Audit drill: find the canonical Pool misuse in a supplied snippet pattern — a pool of "database connections" — and write the review comment that rejects it, naming the property (items vanish at GC; connections carry obligations) that disqualifies Pool.


> **Guided lab.**
>
> The naive version produces a race report on demand; the Once version is silent at `-count=20`. Your benchmark shows the Pool variant allocating near-zero per operation in steady state.


== Practice exercises

*Core — OnceFunc (Solution 11.1).* Turn lazy initialisation into an idempotent plain function call with sync.OnceFunc; two calls, one initialisation. Solutions are in Appendix A.

*Core — Pool with the rules obeyed (Solution 11.2).* Recycle a bytes.Buffer through sync.Pool, resetting before Put, and state in comments the two properties that make Pool safe here and unsafe for connections. Solutions are in Appendix A.

*Stretch — sync.Map on its home ground (Solution 11.3).* Four goroutines store disjoint keys in a sync.Map; explain why disjointness is one of the two workloads the type is optimised for. Solutions are in Appendix A.

== Common errors and pitfalls


- *Re-entrant `Do`.* A Once function that (transitively) calls the same Once deadlocks against itself; the runtime cannot help, and the stack dump is Chapter 19's vocabulary.
- *Pooling things with obligations.* Sessions, connections, unflushed buffers in a Pool: the GC will eventually evaporate one and take your invariant with it.
- *Not resetting before Put.* The next owner receives your leftovers; Pool hygiene is a contract, not a courtesy.
- *Reaching for sync.Map as "the concurrent map".* It is a specialist. The general-purpose answer remains a guarded ordinary map.

== Session summary


`Once` gives exactly-once execution with a happens-before edge — the designed fix for check-then-act initialisation — and its Go 1.21 typed wrappers remove the ceremony. `Pool` recycles disposable scratch objects under a may-vanish-anytime contract that disqualifies anything with identity or obligations. `sync.Map` serves two named workloads; `sync.Cond` is reading-level. Each tool is small because each job is specific.


> **Key points.**
>
> 
> 
> - Once = exactly once + an edge. The naive version has neither, however often it "works".
> - Pool items may vanish at any GC: scratch only, reset before Put, no obligations.
> - sync.Map: write-once-read-many, or disjoint writers. Otherwise, mutex + map.
> 
> 


== Recommended videos

- *Go Sync or Go Home: Advanced Concurrency Techniques for Better Go Programs* — Yarden Laifenfeld (27:29). The sync and x/sync toolbox toured with production examples — this chapter and Chapter 18 in one sitting. https://www.youtube.com/watch?v=4RLXvqJtFio
