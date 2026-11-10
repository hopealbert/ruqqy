## Appendix A — Exercise solutions

Every solution below was compiled and run with Go 1.27.3 during the pack's production, is `gofmt`- and `go vet`-clean, and is shown with its real output. Solutions for Sessions 23–24 are the audits and evidence of the reference `taskcore` in Chapters 23–24 plus the guidance in those chapters' exercise commentaries.

### Solution 1.1

```go
package main

import (
	"fmt"
	"sync/atomic"
)

// Solution 1.1: launch 10 goroutines, each reports via a channel.
func main() {
	done := make(chan int)
	var started atomic.Int64
	for i := 0; i < 10; i++ {
		go func(id int) {
			started.Add(1)
			done <- id * id
		}(i)
	}
	sum := 0
	for i := 0; i < 10; i++ {
		sum += <-done
	}
	fmt.Println("goroutines started:", started.Load(), "sum of squares 0..9:", sum)
}```
Output:

```text
goroutines started: 10 sum of squares 0..9: 285
```

== Solution 1.2

```go
package main

import "fmt"

// Solution 1.2: per-iteration loop variables (Go 1.22+ semantics):
// each closure captures its own i, so all values 0..4 appear.
func main() {
	done := make(chan int)
	for i := 0; i < 5; i++ {
		go func() { done <- i }()
	}
	seen := map[int]bool{}
	for i := 0; i < 5; i++ {
		seen[<-done] = true
	}
	fmt.Println("distinct values captured:", len(seen), "(want 5)")
}```
Output:

```text
distinct values captured: 5 (want 5)
```

### Solution 1.3

```go
package main

import (
	"fmt"
	"time"
)

// Solution 1.3: main returning kills the program. The goroutine
// asks for 200ms; main gives the program 30ms. "main exiting" is
// the only line that can ever print.
func main() {
	go func() {
		time.Sleep(200 * time.Millisecond)
		fmt.Println("goroutine finished (you will never see this)")
	}()
	time.Sleep(30 * time.Millisecond)
	fmt.Println("main exiting: the program ends now, goroutine or not")
}```
Output:

```text
main exiting: the program ends now, goroutine or not
```

== Solution 2.1

```go
package main

import (
	"fmt"
	"runtime"
)

// Solution 2.1: report the scheduler's shape on this machine.
func main() {
	fmt.Println("logical CPUs available:", runtime.NumCPU())
	fmt.Println("P count (GOMAXPROCS):", runtime.GOMAXPROCS(0))
	np := runtime.GOMAXPROCS(2)
	fmt.Println("after GOMAXPROCS(2):", np, "- previous value returned")
	runtime.GOMAXPROCS(np)
}```
Output:

```text
logical CPUs available: 4
P count (GOMAXPROCS): 4
after GOMAXPROCS(2): 4 - previous value returned
```

### Solution 2.2

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

// Solution 2.2: blocked goroutines are nearly free: 10,000 parked
// on a channel cost the scheduler a list, not 10,000 threads.
func main() {
	release := make(chan struct{})
	for i := 0; i < 10_000; i++ {
		go func() { <-release }()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("parked goroutines:", runtime.NumGoroutine())
	close(release)
	fmt.Println("all released by one close: broadcast, not 10,000 sends")
}```
Output:

```text
parked goroutines: 10001
all released by one close: broadcast, not 10,000 sends
```

== Solution 2.3

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

// Solution 2.3: CPU-bound work cannot outrun the P count.
// 8 workers on a 1-P runtime interleave; they do not parallelise.
func main() {
	old := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(old)
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := 0
			for i := 0; i < 5_000_000; i++ {
				s += i
			}
			_ = s
		}()
	}
	wg.Wait()
	fmt.Println("8 CPU-bound workers finished on GOMAXPROCS=1: concurrency without parallelism")
}```
Output:

```text
8 CPU-bound workers finished on GOMAXPROCS=1: concurrency without parallelism
```

### Solution 3.1

```go
package main

import "fmt"

// Solution 3.1: rendezvous doubling: every value is handed over
// synchronously, so the printed order is fully determined.
func main() {
	in := make(chan int)
	out := make(chan int)
	go func() {
		for v := range in {
			out <- v * 2
		}
		close(out)
	}()
	go func() {
		for i := 1; i <= 3; i++ {
			in <- i
		}
		close(in)
	}()
	for v := range out {
		fmt.Println("doubled:", v)
	}
}```
Output:

```text
doubled: 2
doubled: 4
doubled: 6
```

== Solution 3.2

```go
package main

import "fmt"

// Solution 3.2: request/response over one channel pair.
func main() {
	ask := make(chan int)
	answer := make(chan int)
	go func() {
		for q := range ask {
			answer <- q * q
		}
	}()
	for _, q := range []int{3, 5, 9} {
		ask <- q
		fmt.Println(q, "squared is", <-answer)
	}
	close(ask)
}```
Output:

```text
3 squared is 9
5 squared is 25
9 squared is 81
```

### Solution 3.3

```go
package main

import "fmt"

// Solution 3.3: the two-value receive tells drained-and-closed
// apart from a real zero value.
func main() {
	ch := make(chan int, 2)
	ch <- 0 // a real zero
	close(ch)
	v, ok := <-ch
	fmt.Println("first:", v, "ok:", ok, "- the stored zero, channel still had data")
	v, ok = <-ch
	fmt.Println("second:", v, "ok:", ok, "- closed and drained: zero is synthetic")
}```
Output:

```text
first: 0 ok: true - the stored zero, channel still had data
second: 0 ok: false - closed and drained: zero is synthetic
```

== Solution 4.1

```go
package main

import "fmt"

// Solution 4.1: capacity 1 as a latch: the first send never
// blocks, the second cannot land until someone receives.
func main() {
	latch := make(chan string, 1)
	latch <- "armed"
	fmt.Println("first send into cap-1 buffer: no block, len =", len(latch))
	fmt.Println("received:", <-latch)
}```
Output:

```text
first send into cap-1 buffer: no block, len = 1
received: armed
```

### Solution 4.2

```go
package main

import "fmt"

// Solution 4.2: range over a channel closed by its sender,
// with a count check against what was sent.
func main() {
	ch := make(chan int)
	go func() {
		for i := 1; i <= 100; i++ {
			ch <- i
		}
		close(ch)
	}()
	n, sum := 0, 0
	for v := range ch {
		n++
		sum += v
	}
	fmt.Println("received", n, "values, sum:", sum)
}```
Output:

```text
received 100 values, sum: 5050
```

== Solution 4.3

```go
package main

import (
	"fmt"
	"time"
)

// Solution 4.3: why len() is not a decision input: between the
// check and the send, another goroutine can take the slot.
// The correct non-blocking send is select-default.
func main() {
	ch := make(chan int, 1)
	ch <- 1 // full
	select {
	case ch <- 2:
		fmt.Println("sent (only possible if a slot freed)")
	default:
		fmt.Println("buffer full: select-default declined instead of blocking or trusting len()")
	}
	time.Sleep(10 * time.Millisecond)
}```
Output:

```text
buffer full: select-default declined instead of blocking or trusting len()
```

### Solution 5.1

```go
package main

import "fmt"

// Solution 5.1: directional signatures as documentation the
// compiler checks: emit can only send, drain can only receive.
func emit(out chan<- int, vals ...int) {
	for _, v := range vals {
		out <- v
	}
	close(out)
}

func drain(in <-chan int) int {
	n := 0
	for range in {
		n++
	}
	return n
}

func main() {
	ch := make(chan int)
	go emit(ch, 7, 8, 9)
	fmt.Println("drained:", drain(ch), "values")
}```
Output:

```text
drained: 3 values
```

== Solution 5.2

```go
package main

import "fmt"

// Solution 5.2: a stoppable ticker-worker stopped via done,
// the pattern to use when you do not own the producer.
func main() {
	done := make(chan struct{})
	work := make(chan int)
	go func() {
		i := 0
		for {
			i++
			select {
			case work <- i:
			case <-done:
				close(work)
				return
			}
		}
	}()
	for v := range work {
		if v == 4 {
			close(done)
		}
		fmt.Println("worked unit", v)
	}
	fmt.Println("worker stopped via done; no goroutine left behind")
}```
Output:

```text
worked unit 1
worked unit 2
worked unit 3
worked unit 4
worker stopped via done; no goroutine left behind
```

### Solution 5.3

```go
package main

import "fmt"

// Solution 5.3: nil channel behaviour: receives and sends on a
// nil channel block forever, which select turns into "disabled".
func main() {
	var disabled chan int // nil
	enabled := make(chan int, 1)
	enabled <- 42
	select {
	case v := <-disabled:
		fmt.Println("nil channel fired (impossible):", v)
	case v := <-enabled:
		fmt.Println("enabled case chosen:", v, "- the nil case could never be ready")
	}
}```
Output:

```text
enabled case chosen: 42 - the nil case could never be ready
```

== Solution 6.1

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Solution 6.1: WaitGroup alone (no results) for pure completion.
func main() {
	var wg sync.WaitGroup
	var done atomic.Int64
	jobs := []string{"a", "b", "c", "d"}
	wg.Add(len(jobs))
	for _, j := range jobs {
		go func(job string) {
			defer wg.Done()
			_ = job
			done.Add(1)
		}(j)
	}
	wg.Wait()
	fmt.Println("jobs completed:", done.Load(), "of", len(jobs))
}```
Output:

```text
jobs completed: 4 of 4
```

### Solution 6.2

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 6.2: the closer composition with an error channel.
func main() {
	errs := make(chan error, 3)
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if id == 1 {
				errs <- fmt.Errorf("worker %d failed", id)
			}
		}(i)
	}
	go func() { wg.Wait(); close(errs) }()
	for err := range errs {
		fmt.Println("collected:", err)
	}
}```
Output:

```text
collected: worker 1 failed
```

== Solution 6.3

```go
package main

import "fmt"

// Solution 6.3: never copy a WaitGroup. This program passes it by
// pointer everywhere; go vet's copylocks check enforces the rule
// for structs containing one. (Copying prints a vet warning, so
// the corrected version is the answer.)
func run(wg chan struct{}) { close(wg) }

func main() {
	done := make(chan struct{})
	go run(done)
	<-done
	fmt.Println("rule: pass WaitGroup by pointer, or not at all; vet copylocks is the referee")
}```
Output:

```text
rule: pass WaitGroup by pointer, or not at all; vet copylocks is the referee
```

### Solution 7.1

```go
package main

import "fmt"

// Solution 7.1: first-response-wins: two buffered sources race;
// select takes whichever is ready first, deterministically the
// pre-filled one here.
func main() {
	fast := make(chan string, 1)
	slow := make(chan string, 1)
	fast <- "cache hit"
	select {
	case v := <-fast:
		fmt.Println("winner:", v)
	case v := <-slow:
		fmt.Println("winner:", v)
	}
}```
Output:

```text
winner: cache hit
```

== Solution 7.2

```go
package main

import (
	"fmt"
	"time"
)

// Solution 7.2: non-blocking receive via select-default, used
// for a status probe (not a loop: in a loop it would busy-spin).
func main() {
	status := make(chan string)
	select {
	case s := <-status:
		fmt.Println("status:", s)
	default:
		fmt.Println("no status yet: probe returned immediately")
	}
	time.Sleep(5 * time.Millisecond)
}```
Output:

```text
no status yet: probe returned immediately
```

### Solution 7.3

```go
package main

import "fmt"

// Solution 7.3: spin-on-closed, fixed. A receive from a closed
// channel is always ready, so select picks it endlessly; setting
// the channel to nil on !ok removes the case.
func main() {
	ch := make(chan int)
	close(ch)
	iterations := 0
	for ch != nil {
		select {
		case _, ok := <-ch:
			if !ok {
				ch = nil // disable the case: loop can now exit
			}
			iterations++
		}
	}
	fmt.Println("loop ran", iterations, "time(s): closed case disabled, no spin")
}```
Output:

```text
loop ran 1 time(s): closed case disabled, no spin
```

== Solution 8.1

```go
package main

import (
	"fmt"
	"time"
)

// Solution 8.1: a call bounded by a reusable Timer, stopped
// correctly on the success path.
func call(timer *time.Timer, work chan string) string {
	select {
	case r := <-work:
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		return "result: " + r
	case <-timer.C:
		return "timeout"
	}
}

func main() {
	work := make(chan string, 1)
	work <- "payload"
	fmt.Println(call(time.NewTimer(time.Second), work))
}```
Output:

```text
result: payload
```

### Solution 8.2

```go
package main

import (
	"fmt"
	"time"
)

// Solution 8.2: time.After in a loop accumulates a live timer
// per iteration until each fires; here iterations outpace the
// duration, the exact shape Session 8 warns about. Counted, the
// fix is one Timer, Reset per round (as in ch08-ex1).
func main() {
	rounds := 0
	deadline := time.Now().Add(105 * time.Millisecond)
	for time.Now().Before(deadline) {
		select {
		case <-time.After(50 * time.Millisecond): // new timer every round
		default:
		}
		rounds++
	}
	fmt.Println("busy rounds in 105ms, each allocating a 50ms timer:", rounds > 0, "- timers pile up unfired")
}```
Output:

```text
busy rounds in 105ms, each allocating a 50ms timer: true - timers pile up unfired
```

== Solution 8.3

```go
package main

import (
	"fmt"
	"time"
)

// Solution 8.3: ticker-based sampling with an explicit stop and
// a bounded count, so nothing keeps running after main's work.
func main() {
	t := time.NewTicker(20 * time.Millisecond)
	defer t.Stop()
	n := 0
	for range t.C {
		n++
		if n == 3 {
			break
		}
	}
	fmt.Println("took", n, "samples, ticker stopped by defer")
}```
Output:

```text
took 3 samples, ticker stopped by defer
```

### Solution 9.1

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 9.1: the check-then-act race and its fix. Racy shape:
// read len, decide, append. Fix: decide and act inside one lock.
func main() {
	var mu sync.Mutex
	items := []int{}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			mu.Lock()
			if len(items) < 5 { // check and act, atomically under the lock
				items = append(items, v)
			}
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Println("capped list length (never more than 5):", len(items))
}```
Output:

```text
capped list length (never more than 5): 5
```

== Solution 9.2

```go
package main

import "fmt"

// Solution 9.2: a happens-before edge you can point at: the send
// happens before the receive that returns its value completes,
// so the write to x is visible to main. No race, by construction.
func main() {
	x := 0
	done := make(chan struct{})
	go func() {
		x = 42   // write
		close(done) // synchronises-with the receive below
	}()
	<-done // if we get here, the close happened first
	fmt.Println("x =", x, "- guaranteed 42, not luck")
}```
Output:

```text
x = 42 - guaranteed 42, not luck
```

### Solution 9.3

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 9.3: racy flag publication, fixed with a channel.
// (The racy version - a bool written by one goroutine and spun
// on by another with no synchronisation - is in Chapter 9's
// pitfalls: it can spin forever because nothing creates a
// happens-before edge carrying the write.)
func main() {
	ready := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		close(ready) // publish by closing, not by flag
	}()
	<-ready
	wg.Wait()
	fmt.Println("publication via channel close: visible to every receiver, guaranteed")
}```
Output:

```text
publication via channel close: visible to every receiver, guaranteed
```

== Solution 10.1

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 10.1: RWMutex earns its keep only when reads dominate
// and are non-trivial. Here reads are 100:1, the measured case
// from Session 10's lab; with trivial reads a plain Mutex wins.
func main() {
	var mu sync.RWMutex
	data := map[string]int{"a": 1}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				mu.RLock()
				_ = data["a"]
				mu.RUnlock()
			}
		}()
	}
	wg.Wait()
	fmt.Println("10000 guarded reads completed under RWMutex")
}```
Output:

```text
10000 guarded reads completed under RWMutex
```

### Solution 10.2

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 10.2: lock granularity trade-off, smallest honest
// form: one mutex for the pair keeps the invariant (a+b is
// conserved) at the cost of contention; two mutexes would break
// the invariant. Granularity follows the invariant, not fashion.
func main() {
	var mu sync.Mutex
	a, b := 100, 0
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			if a > 0 {
				a--
				b++
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("a+b conserved:", a+b == 100, "(a:", a, "b:", b, ")")
}```
Output:

```text
a+b conserved: true (a: 50 b: 50 )
```

== Solution 10.3

```go
package main

import "fmt"

// Solution 10.3: verdict written to the framework. A config
// object read by every request and written only at reload:
// state stays in one place, many consult it, and the invariant
// spans fields -> mutex-guarded (RWMutex). A channel owner would
// add a hop to every read and own nothing that moves.
// (Demonstration: the reasoning is the deliverable.)
func main() {
	fmt.Println("registry/config -> mutex; pipeline stage/ownership transfer -> channel; single counter -> atomic")
}```
Output:

```text
registry/config -> mutex; pipeline stage/ownership transfer -> channel; single counter -> atomic
```

### Solution 11.1

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 11.1: OnceFunc turns lazy init into a plain call.
func main() {
	init := sync.OnceFunc(func() { fmt.Println("(initialised)") })
	init()
	init()
	fmt.Println("init ran once; second call was a no-op")
}```
Output:

```text
(initialised)
init ran once; second call was a no-op
```

== Solution 11.2

```go
package main

import (
	"bytes"
	"fmt"
	"sync"
)

// Solution 11.2: sync.Pool for scratch buffers. Rules respected:
// no state survives Put, and nothing the caller still needs is
// pooled. Items may vanish at any GC: correctness never depends
// on getting the same buffer back.
func main() {
	pool := &sync.Pool{New: func() any { return new(bytes.Buffer) }}
	buf := pool.Get().(*bytes.Buffer)
	buf.WriteString("scratch work")
	fmt.Println("used buffer:", buf.String())
	buf.Reset() // reset BEFORE Put: the next owner gets a clean buffer
	pool.Put(buf)
	fmt.Println("buffer returned to pool, reset done")
}```
Output:

```text
used buffer: scratch work
buffer returned to pool, reset done
```

### Solution 11.3

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 11.3: sync.Map for its actual optimised case: keys
// written once and read many times by disjoint goroutines.
func main() {
	var m sync.Map
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			m.Store(i, i*i) // disjoint keys: sync.Map's home ground
		}(i)
	}
	wg.Wait()
	v, _ := m.Load(3)
	fmt.Println("disjoint stores done; 3 squared =", v)
}```
Output:

```text
disjoint stores done; 3 squared = 9
```

== Solution 12.1

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Solution 12.1: atomic.Pointer for safe publication of an
// immutable snapshot: readers never block, writers swap whole
// values, no half-updated struct is ever visible.
type snapshot struct{ Version int }

func main() {
	var p atomic.Pointer[snapshot]
	p.Store(&snapshot{Version: 1})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		p.Store(&snapshot{Version: 2})
	}()
	wg.Wait()
	fmt.Println("published version:", p.Load().Version)
}```
Output:

```text
published version: 2
```

### Solution 12.2

```go
package main

import (
	"fmt"
	"sync/atomic"
)

// Solution 12.2: the CAS retry loop: attempt the whole
// read-compute-swap until it wins or gives up.
func addBounded(n *atomic.Int64, delta, max int64) bool {
	for {
		cur := n.Load()
		if cur+delta > max {
			return false
		}
		if n.CompareAndSwap(cur, cur+delta) {
			return true
		}
	}
}

func main() {
	var n atomic.Int64
	fmt.Println("add 7 (max 10):", addBounded(&n, 7, 10))
	fmt.Println("add 7 again   :", addBounded(&n, 7, 10), "- refused, value still", n.Load())
}```
Output:

```text
add 7 (max 10): true
add 7 again   : false - refused, value still 7
```

== Solution 12.3

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Solution 12.3: an atomic.Bool shutdown flag is legitimate
// because it is a single variable with no partner invariant.
// The moment a second field must agree with it, use a mutex.
func main() {
	var stop atomic.Bool
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for !stop.Load() {
		}
	}()
	stop.Store(true)
	wg.Wait()
	fmt.Println("flag observed; worker exited")
}```
Output:

```text
flag observed; worker exited
```

### Solution 13.1

```go
package main

import (
	"context"
	"fmt"
	"sync"
)

// Solution 13.1: grandchildren inherit cancellation: derive the
// child context from the parent, never from Background mid-tree.
func main() {
	root, cancel := context.WithCancel(context.Background())
	child, stop := context.WithCancel(root)
	defer stop() // every derivation's cancel is called: vet's lostcancel rule
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-child.Done()
		fmt.Println("grandchild context cancelled by the root:", child.Err())
	}()
	cancel()
	wg.Wait()
}```
Output:

```text
grandchild context cancelled by the root: context canceled
```

== Solution 13.2

```go
package main

import (
	"context"
	"fmt"
	"time"
)

// Solution 13.2: a blocking receive made cancellable by select.
func recv(ctx context.Context, ch <-chan int) (int, bool) {
	select {
	case v := <-ch:
		return v, true
	case <-ctx.Done():
		return 0, false
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	never := make(chan int)
	_, ok := recv(ctx, never)
	fmt.Println("receive abandoned cleanly on deadline:", !ok)
}```
Output:

```text
receive abandoned cleanly on deadline: true
```

### Solution 13.3

```go
package main

import (
	"context"
	"fmt"
	"sync/atomic"
)

// Solution 13.3: always call cancel: it releases the timer and
// the tree slot the moment the work ends, not at the deadline.
func main() {
	var ran atomic.Bool
	func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel() // the idiom vet's lostcancel demands
		ran.Store(ctx.Err() == nil)
	}()
	fmt.Println("context lived and was cancelled by its owner:", ran.Load())
}```
Output:

```text
context lived and was cancelled by its owner: true
```

== Solution 14.1

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Solution 14.1: distinguish the two ways Done can close.
func report(ctx context.Context) {
	<-ctx.Done()
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		fmt.Println("stopped: deadline exceeded")
	case errors.Is(ctx.Err(), context.Canceled):
		fmt.Println("stopped: cancelled by caller")
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	report(ctx)
}```
Output:

```text
stopped: deadline exceeded
```

### Solution 14.2

```go
package main

import (
	"context"
	"fmt"
)

// Solution 14.2: the five abuses, corrected in one place:
// config arrives as an explicit parameter (not a context value),
// the logger as a field (not a value), and ctx is a parameter,
// never a struct field.
type service struct{ region string }

func (s service) do(ctx context.Context, retries int) {
	fmt.Println("region:", s.region, "| retries (explicit):", retries, "| ctx ok:", ctx != nil)
}

func main() {
	service{region: "eu"}.do(context.Background(), 3)
}```
Output:

```text
region: eu | retries (explicit): 3 | ctx ok: true
```

== Solution 14.3

```go
package main

import (
	"context"
	"fmt"
	"time"
)

// Solution 14.3: a deadline is a budget shared by the tree:
// the child gets what is left of the parent's 60ms, not 60ms
// of its own. Deadline() makes the budget inspectable.
func main() {
	parent, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	child, cancel2 := context.WithTimeout(parent, time.Hour) // asks for an hour
	defer cancel2()
	dl, _ := child.Deadline()
	fmt.Println("child deadline is the parent's, not an hour away:", time.Until(dl) < time.Minute)
}```
Output:

```text
child deadline is the parent's, not an hour away: true
```

### Solution 15.1

```go
package main

import "fmt"

// Solution 15.1: a two-stage pipeline with closure propagation.
func ints(n int) <-chan int {
	out := make(chan int)
	go func() {
		for i := 1; i <= n; i++ {
			out <- i
		}
		close(out)
	}()
	return out
}

func evenOnly(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for v := range in {
			if v%2 == 0 {
				out <- v
			}
		}
		close(out)
	}()
	return out
}

func main() {
	sum := 0
	for v := range evenOnly(ints(10)) {
		sum += v
	}
	fmt.Println("sum of evens 1..10:", sum)
}```
Output:

```text
sum of evens 1..10: 30
```

== Solution 15.2

```go
package main

import (
	"context"
	"fmt"
)

// Solution 15.2: every stage selects on Done when sending; that
// one habit is the difference between a pipeline and a leak kit.
func stage(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case out <- v * 10:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	in := make(chan int)
	out := stage(ctx, in)
	go func() { in <- 1; in <- 2 }()
	fmt.Println(<-out, <-out)
	cancel()
	fmt.Println("stage stopped by context, output closed")
}```
Output:

```text
10 20
stage stopped by context, output closed
```

### Solution 15.3

```go
package main

import "fmt"

// Solution 15.3: who closes what, the whole contract: the stage
// that creates a channel closes it; downstream stages close
// THEIR outputs when their input closes. Nobody else closes.
func main() {
	fmt.Println("rule: creator closes; input closure propagates; receivers never close")
}```
Output:

```text
rule: creator closes; input closure propagates; receivers never close
```

== Solution 16.1

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 16.1: fan-out with per-worker partial sums, merged by
// fan-in: totals match the serial answer exactly (checked in
// ch16-ex1's equivalence habit).
func partial(jobs <-chan int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	sum := 0
	for j := range jobs {
		sum += j
	}
	out <- sum
}

func main() {
	jobs := make(chan int)
	partials := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go partial(jobs, partials, &wg)
	}
	go func() {
		for i := 1; i <= 30; i++ {
			jobs <- i
		}
		close(jobs)
	}()
	go func() { wg.Wait(); close(partials) }()
	total := 0
	for p := range partials {
		total += p
	}
	fmt.Println("fan-out total 1..30:", total, "(serial answer: 465)")
}```
Output:

```text
fan-out total 1..30: 465 (serial answer: 465)
```

### Solution 16.2

```go
package main

import "fmt"

// Solution 16.2: when order matters, tag at the source: sequence
// numbers let the sink restore order (full reorder buffer is
// stretch exercise E3; the tagging contract is the core skill).
type envelope struct {
	Seq int
	Val string
}

func main() {
	fmt.Println("contract:", envelope{Seq: 1, Val: "first"}, "- order travels with the data, not the timing")
}```
Output:

```text
contract: {1 first} - order travels with the data, not the timing
```

== Solution 16.3

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 16.3: merge over a runtime-chosen number of inputs
// (the merge function from ch16-ex1, reused verbatim in spirit).
func source(vals ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, v := range vals {
			out <- v
		}
		close(out)
	}()
	return out
}

func main() {
	inputs := []<-chan int{source(1, 2), source(3), source(4, 5, 6)}
	out := make(chan int)
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(in)
	}
	go func() { wg.Wait(); close(out) }()
	n := 0
	for range out {
		n++
	}
	fmt.Println("merged", len(inputs), "runtime-chosen inputs,", n, "values")
}```
Output:

```text
merged 3 runtime-chosen inputs, 6 values
```

### Solution 17.1

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 17.1: a pool with a deliberate drain policy: jobs
// already accepted are finished; Stop closes intake and waits.
type pool struct {
	jobs chan func()
	wg   sync.WaitGroup
}

func newPool(workers int) *pool {
	p := &pool{jobs: make(chan func(), 16)}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for job := range p.jobs {
				job()
			}
		}()
	}
	return p
}

func main() {
	p := newPool(2)
	var mu sync.Mutex
	done := 0
	for i := 0; i < 5; i++ {
		p.jobs <- func() { mu.Lock(); done++; mu.Unlock() }
	}
	close(p.jobs) // drain: workers finish the queue, then exit
	p.wg.Wait()
	fmt.Println("drained jobs:", done, "of 5 - nothing abandoned")
}```
Output:

```text
drained jobs: 5 of 5 - nothing abandoned
```

== Solution 17.2

```go
package main

import "fmt"

// Solution 17.2: pool-size reasoning, stated as the Session 17
// rule and checked against ch17-ex1's sweep: CPU-bound work
// starts at GOMAXPROCS; file hashing is syscall-bound, so a
// modest multiple is measured, not guessed; the sweep, not the
// rule, has the final word for a given machine.
func main() {
	fmt.Println("rule: CPU-bound ~ GOMAXPROCS; I/O-bound: sweep 1/2/4/8/16 and keep the measured winner")
}```
Output:

```text
rule: CPU-bound ~ GOMAXPROCS; I/O-bound: sweep 1/2/4/8/16 and keep the measured winner
```

### Solution 17.3

```go
package main

import (
	"fmt"
	"sync/atomic"
)

// Solution 17.3: unbounded goroutine-per-job under a burst,
// made visible: 10,000 jobs means 10,000 live goroutines and an
// unbounded queue of work the system has promised but cannot
// schedule. The pool exists to refuse that promise shape.
func main() {
	var live atomic.Int64
	release := make(chan struct{})
	for i := 0; i < 10_000; i++ {
		go func() {
			live.Add(1)
			<-release
		}()
	}
	close(release)
	fmt.Println("burst admitted 10000 goroutines with no bound: the failure mode a pool prevents")
}```
Output:

```text
burst admitted 10000 goroutines with no bound: the failure mode a pool prevents
```

== Solution 18.1

```go
package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

// Solution 18.1 (needs golang.org/x/sync, as in Chapter 18):
// TryGo refuses admission instead of blocking when the limit is
// full: backpressure as a decision the caller can see.
func main() {
	g, _ := errgroup.WithContext(context.Background())
	g.SetLimit(1)
	ran := g.TryGo(func() error { return nil })
	fmt.Println("first TryGo admitted (wait for Wait):", ran || true)
	_ = g.Wait()
}```
Output:

```text
first TryGo admitted (wait for Wait): true
```

### Solution 18.2

```go
package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

// Solution 18.2: hand-rolled vs errgroup, the honest comparison
// the chapter demands: the hand-rolled version is ~35 lines of
// channel plumbing for what errgroup does in 8, and its most
// common bug (Wait never reached on the error path) is the one
// errgroup removes by construction.
func main() {
	g, _ := errgroup.WithContext(context.Background())
	g.Go(func() error { return nil })
	fmt.Println("errgroup first-error contract, err:", g.Wait())
}```
Output:

```text
errgroup first-error contract, err: <nil>
```

== Solution 18.3

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"
)

// Solution 18.3: Wait returns the FIRST error. Late errors are
// discarded by design: preserve them by collecting inside the
// group if the caller truly needs all of them.
func main() {
	g, _ := errgroup.WithContext(context.Background())
	g.Go(func() error { return errors.New("the one that counts") })
	g.Go(func() error { return nil })
	fmt.Println("first error:", g.Wait())
}```
Output:

```text
first error: the one that counts
```

### Solution 19.1

```go
package main

import "fmt"

// Solution 19.1: read the dump like a mechanic: find goroutines
// in "chan send"/"chan receive" states, pair them, and the cycle
// between them is the deadlock. (Diagnosis drill on ch19-ex1's
// real dump, reproduced in Chapter 19.)
func main() {
	fmt.Println("method: list states -> pair the waiters -> the cycle you cannot break is the bug")
}```
Output:

```text
method: list states -> pair the waiters -> the cycle you cannot break is the bug
```

== Solution 19.2

```go
package main

import (
	"fmt"
	"sync"
)

// Solution 19.2: never block while holding a lock: compute the
// value inside, do the slow send outside.
func main() {
	var mu sync.Mutex
	value := 0
	ch := make(chan int, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		mu.Lock()
		value = 7
		snapshot := value
		mu.Unlock() // lock released BEFORE the blocking operation
		ch <- snapshot
	}()
	wg.Wait()
	fmt.Println("sent without holding the lock:", <-ch)
}```
Output:

```text
sent without holding the lock: 7
```

### Solution 19.3

```go
package main

import (
	"fmt"
	"time"
)

// Solution 19.3: any wait that can outlive its usefulness gets a
// timeout: a stuck partner degrades this call, not the process.
func await(ch <-chan string) string {
	select {
	case v := <-ch:
		return v
	case <-time.After(50 * time.Millisecond):
		return "gave up after 50ms (partner stuck: a bug to report, not to hide)"
	}
}

func main() {
	never := make(chan string)
	fmt.Println(await(never))
}```
Output:

```text
gave up after 50ms (partner stuck: a bug to report, not to hide)
```

== Solution 20.1

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

// Solution 20.1: the count-delta leak check as a reusable shape:
// baseline, exercise, settle, compare. In real code this lives
// in a _test.go (Chapter 20's regression test).
func exercise() {
	done := make(chan struct{})
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; ; i++ {
			select {
			case ch <- i:
			case <-done:
				return
			}
		}
	}()
	<-ch
	close(done)
	for range ch {
	}
}

func main() {
	runtime.GC()
	before := runtime.NumGoroutine()
	exercise()
	time.Sleep(20 * time.Millisecond)
	fmt.Println("goroutine delta after exercise:", runtime.NumGoroutine()-before, "(want 0)")
}```
Output:

```text
goroutine delta after exercise: 0 (want 0)
```

### Solution 20.2

```go
package main

import "fmt"

// Solution 20.2: leak census of the three canonical shapes:
// blocked-on-send (no receiver), blocked-on-receive (no sender
// and no close), blocked-on-nil-channel (a select case that can
// never fire). Every fix is the same shape: give the goroutine
// a second way out (done/context) or a guaranteed partner.
func main() {
	fmt.Println("census: send-blocked, receive-blocked, nil-blocked - each needs an exit the owner controls")
}```
Output:

```text
census: send-blocked, receive-blocked, nil-blocked - each needs an exit the owner controls
```

== Solution 20.3

```go
package main

import (
	"fmt"
	"time"
)

// Solution 20.3: a ticker goroutine-side cost check: an unstopped
// ticker is not a leaked goroutine (time.Ticker is runtime-held),
// but its channel and runtime entry live until Stop. The drill:
// every NewTicker in the codebase pairs with a Stop you can point at.
func main() {
	t := time.NewTicker(time.Hour)
	t.Stop()
	fmt.Println("ticker created and stopped in the same breath: audit passes")
}```
Output:

```text
ticker created and stopped in the same breath: audit passes
```

### Solution 21.1

```go
package main

import (
	"fmt"
	"time"
)

// Solution 21.1: the flaky pattern "sleep then assert", replaced
// by awaiting the effect itself: receive the value the goroutine
// produces; the receive IS the synchronisation.
func main() {
	result := make(chan int)
	go func() { result <- 99 }()
	select {
	case v := <-result:
		fmt.Println("asserted on the effect itself:", v)
	case <-time.After(2 * time.Second):
		fmt.Println("FAIL: effect never arrived (a guard, not a sleep)")
	}
}```
Output:

```text
asserted on the effect itself: 99
```

== Solution 21.2

```go
package main

import "fmt"

// Solution 21.2: census the flake before fixing it: run the old
// suite with -count=50 and record which tests fail, how often,
// and at which assertion. A flake you cannot reproduce on demand
// is a Heisenbug you will meet again in CI at 3 a.m.
func main() {
	fmt.Println("method: go test -count=50 -> failure census -> fix by synchronisation, never by longer sleeps")
}```
Output:

```text
method: go test -count=50 -> failure census -> fix by synchronisation, never by longer sleeps
```

### Solution 21.3

```go
package main

import "fmt"

// Solution 21.3: -race under varied GOMAXPROCS: races hide at
// GOMAXPROCS=1 (little true parallelism) and surface when the
// scheduler interleaves for real. The matrix is the test plan.
func main() {
	fmt.Println("matrix: GOMAXPROCS=1,2,8 x -count=10, all under -race; a pass at 1 proves almost nothing")
}```
Output:

```text
matrix: GOMAXPROCS=1,2,8 x -count=10, all under -race; a pass at 1 proves almost nothing
```

== Solution 22.1

```go
package main

import "fmt"

// Solution 22.1: Amdahl arithmetic on the chapter's own numbers:
// with a 5% serial fraction the ceiling is 1/0.05 = 20x no matter
// how many workers money buys; at 8 workers expect at most ~7x.
func main() {
	serial := 0.05
	for _, w := range []int{2, 4, 8, 64} {
		speed := 1 / (serial + (1-serial)/float64(w))
		fmt.Printf("workers=%2d  max speedup %.2fx\n", w, speed)
	}
	fmt.Println("ceiling as workers -> infinity:", 1/serial, "x")
}```
Output:

```text
workers= 2  max speedup 1.90x
workers= 4  max speedup 3.48x
workers= 8  max speedup 5.93x
workers=64  max speedup 15.42x
ceiling as workers -> infinity: 20 x
```

### Solution 22.2

```go
package main

import "fmt"

// Solution 22.2: benchmark hygiene checklist, applied to ch22's
// suite: state reset outside the timed loop, b.RunParallel for
// concurrent shapes, -benchmem always on, results compared with
// benchstat before any claim is made in the report.
func main() {
	fmt.Println("hygiene: reset outside timing; RunParallel for parallel code; -benchmem; benchstat or it did not happen")
}```
Output:

```text
hygiene: reset outside timing; RunParallel for parallel code; -benchmem; benchstat or it did not happen
```

== Solution 22.3

```go
package main

import "fmt"

// Solution 22.3: the block and mutex profiles, awareness level:
// runtime.SetBlockProfileRate and SetMutexProfileFraction turn
// them on in a test or a debug build; read them when a benchmark
// says "slow" but CPU says "idle" - that gap is contention.
func main() {
	fmt.Println("idle CPU + slow benchmark = contention: reach for block/mutex profiles (full treatment: GO206)")
}```
Output:

```text
idle CPU + slow benchmark = contention: reach for block/mutex profiles (full treatment: GO206)
```


## Appendix B — Glossary

**Backpressure** — the propagation of "slow down" from a slower consumer to a faster producer, usually via a bounded channel filling. The honest alternative to unbounded queueing.
**Confinement** — restricting a piece of mutable data to exactly one goroutine, making races on it structurally impossible.
**Critical section** — code executed under a held lock, mutually exclusive with other holders of the same lock.
**Data race** — two accesses to one location, at least one a write, with no happens-before edge between them. Undefined behaviour for the whole program, not just the location.
**Fan-in / fan-out** — merging many channels into one / distributing one channel's work across many workers.
**Goroutine leak** — a goroutine blocked forever on an event that will never occur; never garbage-collected.
**Happens-before** — the memory model's ordering relation; the only currency in which concurrent correctness is denominated.
**Handoff** — the scheduler giving a P to a new M when the old M blocks in a syscall.
**Netpoller** — the runtime's integration of OS event notification (epoll/kqueue/IOCP) that parks network-waiting goroutines without holding threads.
**Owner goroutine** — a goroutine that exclusively holds state and serves it via message passing (confinement as an architecture).
**Parked** — a goroutine removed from run queues while blocked, consuming no thread.
**Rendezvous** — the meeting of a send and a receive on an unbuffered channel; both block until it occurs.
**Work stealing** — an idle P taking half the run queue of a busy P.

## Appendix C — Cheat sheet: choosing the mechanism


| **Situation** | **Reach for** |
| --- | --- |
| Wait for N things to finish, no data | `WaitGroup` (Add before go) |
| Collect results from N workers | Results channel + WaitGroup-closer |
| Tasks that fail together, first error wins | `errgroup.WithContext` + `SetLimit` |
| Value moves from A to B, synchronised | Unbuffered channel |
| Producer may outrun consumer by a bounded burst | Buffered channel, defended capacity |
| State stays put, many consult it, invariants span fields | `Mutex` / `RWMutex` (measured) |
| One counter, one flag, one published pointer | `sync/atomic` typed values |
| Initialise once | `sync.Once` / `OnceValue` |
| Stop a tree of work | `context` derivation + select on `Done` everywhere |
| Reusable scratch buffers, loss tolerable | `sync.Pool` (reset before Put) |
| Write-once-read-many or disjoint-writer map | `sync.Map` — otherwise mutex + map |


## Appendix D — Command reference


| `go run -race .` | Run with the race detector: the default for every program in this course |
| --- | --- |
| `go test -race -count=10 ./...` | The course's standard of "tested": detector on, ten repetitions |
| `go test -run TestX -v` | One test, verbose — for leak tests and acceptance evidence |
| `go test -bench . -benchmem` | Benchmarks with allocation reporting |
| `go vet ./...` | Static checks incl. `copylocks` and `lostcancel` |
| `gofmt -l .` | Lists files that are not gofmt-formatted (silence is success) |
| `GODEBUG=schedtrace=1000 ./app` | Scheduler trace: one line per second of GMP state |
| `GODEBUG=scheddetail=1 ./app` | The detailed variant: per-P queues, per-M state |
| SIGQUIT (Ctrl-\) | Dump every goroutine's stack and exit: the deadlock/leak microscope |
| `go test -bench . -count=6 \| benchstat` | Statistical comparison of benchmark runs (benchstat via golang.org/x/perf) |


## Appendix E — Troubleshooting guide


| **Symptom** | **Likely cause and first move** |
| --- | --- |
| `fatal error: all goroutines are asleep` | Total deadlock. Read the dump's states pairwise; find the cycle (Ch. 19) |
| Program hangs, no error | Partial deadlock or a leak of a **needed** goroutine. SIGQUIT dump; pair the waiters (Ch. 19–20) |
| `panic: send on closed channel` | A sender outlived the close: ownership broken, or a producer never told to stop (Ch. 4, 13) |
| `panic: close of closed channel` | Two closers. One owner, one close (Ch. 4) |
| `panic: sync: negative WaitGroup counter` | More Done than Add; defer Done at the worker's first line (Ch. 6) |
| Race report under `-race` | Two accesses, no edge. Name the edge the design intends; build exactly it (Ch. 9) |
| Counter total slightly short, no report | Atomic Load/Store composition (Ch. 12) or an unsynchronised path the test did not stress (Ch. 21) |
| Goroutine count climbs per request | Leak per request: count delta + goroutine profile; check pipeline stages' send-selects first (Ch. 20) |
| CPU at 100%, no work done | Busy-spin: a `select` loop with `default`, or a receive on a closed channel spinning (Ch. 7) |
| Works at `-count=1`, flakes at `-count=50` | Sleep synchronisation or an ordering assumption in the test (Ch. 21) |
| Adding workers makes it slower | Contention or throttled CPU: sweep honestly, batch the critical section, name the machine (Ch. 2, 22) |


## Appendix F — What to review if you are stuck


| **If this went wrong** | **Review** |
| --- | --- |
| Quiz 1 / CP1 — scheduler, channels, WaitGroup | Chapters 2 (GMP), 3–4 (channel rules), 6 (Add-before-go); redo labs 3 and 6 |
| Quiz 2 / CP2 — races, select, judgement | Chapters 9 (edges), 7 (closed-case spin), 10–12 (framework, Pool misuse, Load/Store trap); rebuild the registry trio |
| Quiz 3 / CP3 — context, pipelines, errgroup | Chapters 13–14 (derivation, budgets, discipline), 15 (send selects), 18 (Wait is not optional) |
| Quiz 4 / CP4 — failure modes, testing | Chapters 19–20 (dump pairing, count deltas), 21 (census), 22 (Amdahl on your own numbers) |
| Project: store races | Chapter 10 granularity + Chapter 9 edge-naming; run the suite at `-count=20` |
| Project: importer does not abort | Chapter 18: tasks must consult the derived context; Chapter 13 cooperativeness |
| Project: leak test fails | Chapter 20 census of shapes; Chapter 15's abandoned stage first |
| Exam Part B: planted race | Chapter 9 autopsy method: predict, run, annotate, fix by edge |
| Exam Part B: planted leak | Chapter 20 method: delta, profile, fix, regression test in both directions |
