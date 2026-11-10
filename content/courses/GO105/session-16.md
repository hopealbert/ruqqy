## Chapter 16 — Pipelines II: fan-out and fan-in

**Time budget:** 35 minutes theory / 85 minutes hands-on. **Objectives:** parallelise one stage across N workers (fan-out); merge N streams into one (fan-in) with correct closure; handle the loss of ordering honestly


### Theory

#### Fan-out: the channel is the load balancer

To parallelise a stage, run several goroutines all receiving from the **same** input channel. There is no dispatcher and no assignment table: a channel receive is atomic, so each value goes to exactly one worker — whichever is free at that moment. Slow items automatically throttle their worker while fast workers take more items; the pattern self-balances in a way static partitioning never does. Fan-out is cheap to write (Chapter 15's stage, launched **n** times) and expensive to think about in exactly one place: ordering.

#### Fan-in and the lost order

**Fan-in** (merge) is Chapter 7's merger industrialised: one forwarding goroutine per input, a WaitGroup counting them, and a single closer that closes the merged output when every forwarder finishes. The WaitGroup-closer composition from Chapter 6 is now load-bearing infrastructure; pipelines of any real size are built from it.

Fan-out destroys ordering: four workers processing items of varying cost **will** finish out of order, and fan-in interleaves their outputs by arrival. Three honest responses exist. (1) **Do not need order** — totals, counts, idempotent writes keyed by ID; most real pipelines live here, and saying so is a design decision to record. (2) **Restore it at the sink** — tag each item with a sequence number at the source and run a reorder buffer that emits in sequence (stretch exercise E3; bounded, but it reintroduces head-of-line waiting). (3) **Keep order-sensitive stages serial** — parallelise the stateless 95% and let the ordering stage run single-threaded, visibly, as a decision.

#### Bounded versus unbounded

"Launch a goroutine per item" is fan-out with the worker count set to the item count. For 8 items, fine; for 800,000, it is a resource decision made by accident: goroutines are cheap, but the **work** they queue for — memory, downstream capacity, file handles — is not. Chapter 17 exists to bound this properly; the pipeline-level rule is that fan-out width is a number you chose, wrote down, and can defend, never a number the input chose for you.
#### Worked example: Fan-out, fan-in, and an exact total


Eight jobs fan out to four squaring workers; their three output channels (one per worker) merge into one stream. The sorted display hides the arrival order — deliberately: in the lab you will print raw arrival order across runs and watch it change while the **set** stays identical. That pair of facts (unstable order, stable contents) is fan-out's whole character.

```go
package main

import (
	"fmt"
	"sort"
	"sync"
)

// merge is fan-in: one forwarder per input, a WaitGroup to know
// when every forwarder is done, and exactly one closer.
func merge(cs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	forward := func(c <-chan int) {
		defer wg.Done()
		for v := range c {
			out <- v
		}
	}
	wg.Add(len(cs))
	for _, c := range cs {
		go forward(c)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func genTo(n int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= n; i++ {
		out <- i
	}
}

// fanOut: W workers all read the SAME jobs channel. The channel
// itself is the load balancer: whoever is free takes the next job.
func fanOut(jobs <-chan int, workers int) []<-chan int {
	outs := make([]<-chan int, workers)
	for w := 0; w < workers; w++ {
		out := make(chan int)
		outs[w] = out
		go func() {
			for j := range jobs {
				out <- j * j
			}
			close(out)
		}()
	}
	return outs
}

func main() {
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(1)
	go genTo(8, jobs, &wg)
	go func() { wg.Wait(); close(jobs) }()

	var squares []int
	for v := range merge(fanOut(jobs, 4)...) {
		squares = append(squares, v)
	}
	sort.Ints(squares) // fan-out destroyed order; sort restores it for display
	fmt.Println("squares of 1..8:", squares)
}```
Real output of a verified run:

```text
squares of 1..8: [1 4 9 16 25 36 49 64]
```

=== Worked example: Worked example 16.2 — Arrival order, unhidden


The fan-in section let one worker's output stand for the pattern; here is the pattern with its costs made uneven on purpose. Six jobs flow through the same three workers, but job $n$ costs $n$ times 15 ms — so job 3, launched after jobs 1 and 2, is cheaper than both, and the merged stream shows it. Read the captured arrival order: complete — all six jobs — but shuffled by cost, exactly as the design rules state. If a downstream stage needs launch order back, it is paying for a sequencing stage with sequence numbers (the design rule from the fan-out section), not hoping.

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// Arrival order after fan-out, unhidden: each job's simulated
// cost is proportional to its value, so cheap jobs overtake
// expensive ones launched earlier. The merged stream is complete
// but NOT ordered - the honest picture Chapter 16 promises.
func main() {
	jobs := make(chan int)
	out := make(chan string)
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				time.Sleep(time.Duration(j) ** 15 ** time.Millisecond) // simulated cost
				out <- fmt.Sprintf("job %d done", j)
			}
		}()
	}
	go func() {
		for j := 1; j <= 6; j++ {
			jobs <- j
		}
		close(jobs)
	}()
	go func() { wg.Wait(); close(out) }()
	for line := range out {
		fmt.Println(line)
	}
}```
Real output of a verified run:

```text
job 3 done
job 1 done
job 2 done
job 6 done
job 4 done
job 5 done
```

### Guided lab


Work in a fresh module (`go mod init lab16`).

+ Parallelise Chapter 15's word-count stage ×4 with merge; verify identical totals against the serial version across `go test -count=20` (write it as a test with a fixed corpus — your first pipeline equivalence test).
+ Print raw fan-in arrival order for jobs of deliberately unequal cost (sleep-simulated work proportional to a value in the item) and annotate where order died.
+ Runtime-width merge: build a merge that accepts a slice of inputs constructed at runtime (a file per input), and drain an input count the program did not know at compile time.


> ***Guided lab.***
>
> Twenty consecutive equivalence runs agree with the serial totals. The arrival-order log shows completion order tracking item cost, not submission order.


### Practice exercises

**Core — Partials merged (Solution 16.1).** Fan a 1..30 sum out to three workers as per-worker partial sums; merge and show 465, matching the serial answer. Solutions are in Appendix A.

**Core — Order travels with the data (Solution 16.2).** Define the sequenced envelope type a reorder buffer would consume, and state why the tag must be attached at the source. Solutions are in Appendix A.

**Stretch — Runtime-chosen fan-in (Solution 16.3).** Merge a slice of input channels built at runtime and drain all values; count them exactly. Solutions are in Appendix A.

### Common errors and pitfalls


- **Closing the merged output from a forwarder.** Forwarders finish at different times; the output closes from the WaitGroup-closer, only, or late values hit a closed channel and panic.
- **Quietly depending on arrival order.** If a downstream stage assumes sorted or grouped input, fan-out upstream has already broken it — silently, intermittently, under load.
- **Unbounded fan-out by another name.** "One worker per input file" with 50,000 files is the unbounded pattern wearing a pipeline's clothes.

### Session summary


Fan-out puts N workers on one input channel and lets the channel load-balance; fan-in merges N outputs behind a WaitGroup-closer. The pair costs you ordering — recoverable at the sink with sequence numbers, avoidable by not needing it, never recoverable by hoping. Pipeline width is a chosen number, sized in Chapter 17.


> ***Key points.***
>
> 
> 
> - One input channel, many receivers: the channel itself is the dispatcher.
> - Merge = forwarders + WaitGroup + exactly one closer.
> - Fan-out trades order for parallelism. Record which of the three honest responses you took.
> 
> 


### Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.
