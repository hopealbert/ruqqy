## Chapter 13 — context I: cancellation as a propagated signal

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** explain why `context` exists; build a cancellation tree; make every blocking operation in a program respect `Done`


### Theory

#### The problem: work that outlives its welcome

Every mechanism so far stops work you **own**, in one program, on one stack. Real backend work has a different shape: a request arrives, spawns a tree of sub-work — lookups, computations, calls — and then the caller goes away, or a deadline passes, and every branch of the tree should stop, promptly, including the branches three levels down that you did not write. Chapter 5's done channel is the seed of the answer; `context` is that seed standardised, given a tree structure, deadlines, and conventions the whole ecosystem shares.

A `context.Context` is an immutable value carrying three things: a **done signal**, an optional **deadline**, and (Chapter 14) request-scoped values. New contexts are **derived**: `context.WithCancel(parent)` returns a child plus the `cancel` function that closes its done channel. Closing a parent's done channel cancels the whole subtree beneath it — the broadcast is structural, inherited at derivation time, which is why the rule "derive from the context you were given, never restart from `Background` mid-tree" is absolute: a context derived from `Background` deep in the tree has quietly seceded from every deadline and cancellation above it.

#### Cooperative cancellation: the obligation

Cancellation is a **signal**, never a kill. Closing `Done` does not interrupt any goroutine; it makes `<-ctx.Done()` ready in every `select` watching it. A goroutine that never looks is never cancelled — worked example 2 stages exactly this contrast. The engineering consequences:

- Every blocking operation in cancellable code is a `select` (or a library call that takes a `ctx` and does it for you) with `Done` as one case. This is not style; it is the mechanism itself.
- Cancellation is for **abandoning work whose result is no longer needed**. It is not an error-handling channel: `ctx.Err()` tells **you** why your context ended (Chapter 14 refines this with causes), but the outcome "cancelled" should usually be reported as cancellation, not dressed up as a failure of the work itself.
- Always call `cancel`. The function returned by `WithCancel` releases the timer and tree resources the child holds; skipping it because "the parent will end soon anyway" is a slow leak of exactly the family Chapter 20 catalogues, and `go vet`'s `lostcancel` check exists to say so. The idiom is `defer cancel()` at derivation site.

`context.Background()` is the root: no done channel, no deadline — for `main`, initialisation, and the top of request handling where the server's context arrives. `context.TODO()` is a placeholder that says "a context belongs here and the caller does not provide one yet"; treat any surviving `TODO` in finished code as a review comment addressed to you.
#### Worked example: One cancel stops the tree


Three workers share one derived context; a single `cancel()` ends all of them, and `wg.Wait()` **proves** the tree is empty before main prints its verdict — the difference between "we signalled" and "it stopped". (The workers' loop spins on `default` here so the example stays small; a production worker blocks in the select on a work channel **and** `Done` together. The `default` in this listing is doing simulated work, and the lab replaces it with the real shape.) Note each worker prints its own stop reason from `ctx.Err()`.

```go
package main

import (
	"context"
	"fmt"
	"sync"
)

// Cancellation is a broadcast: closing Done reaches the whole
// tree derived from one root. Every worker here selects on Done
// in its loop: cancellation is cooperative, so selecting is the
// obligation that makes it work.
func worker(ctx context.Context, name string, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println(name, "stopped:", ctx.Err())
			return
		default:
			// one unit of work would go here
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for _, name := range []string{"parent", "child-a", "child-b"} {
		wg.Add(1)
		go worker(ctx, name, &wg)
	}
	cancel()  // one call stops the whole tree
	wg.Wait() // and Wait proves every goroutine actually exited
	fmt.Println("all workers stopped")
}```
Real output of a verified run:

```text
child-b stopped: context canceled
parent stopped: context canceled
child-a stopped: context canceled
all workers stopped
```
=== Worked example: The uncooperative worker ignores you


`stubborn` simulates work with a bare sleep and never consults its context: it finishes at 150 ms regardless of the cancel at 20 ms, and its line prints *second*, after `polite` has already exited via `Done`. The captured order is the lesson: cancellation latency is exactly as good as the worst blocking point in the tree, and no runtime flag will rescue a function that does not participate.

```go
package main

import (
	"context"
	"fmt"
	"time"
)

// The uncooperative worker: it never looks at ctx, so cancel
// cannot stop it. Cancellation is a request the code must honour
// at its blocking points, not a kill signal from the runtime.
func stubborn(ctx context.Context, done chan<- string) {
	time.Sleep(150 * time.Millisecond) // "work" that ignores ctx entirely
	done <- "stubborn finished anyway"
}

func polite(ctx context.Context, done chan<- string) {
	select {
	case <-time.After(150 * time.Millisecond):
		done <- "polite finished"
	case <-ctx.Done():
		done <- "polite stopped: " + ctx.Err().Error()
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan string, 2)
	go stubborn(ctx, done)
	go polite(ctx, done)
	time.Sleep(20 * time.Millisecond)
	cancel()
	fmt.Println(<-done)
	fmt.Println(<-done)
}```
Real output of a verified run:

```text
polite stopped: context canceled
stubborn finished anyway
```

### Guided lab


Work in a fresh module (`go mod init lab13`).

+ Rebuild example 1 in the production shape: workers block in one `select` on a jobs channel **and** `ctx.Done()`; a feeder that also selects on `Done` while sending. Cancel mid-stream and prove, via WaitGroup, that feeder and all workers exited and no send blocked forever.
+ Depth drill: root → two children → a grandchild per child. Cancel the root; log each level's exit with its depth. Then cancel only one child mid-run and observe the other subtree surviving: derivation boundaries are cancellation boundaries.
+ Break it on purpose: derive one branch from `context.Background()` instead of the root and watch it ignore the root cancel. Write the review sentence that catches this in someone else's code.


> ***Guided lab.***
>
> Step 1 exits completely with no deadlock under `-race`. Step 2's second experiment leaves exactly the cancelled subtree dead and the other alive. Step 3's seceded branch is found still running after the root cancel — the bug, reproduced on demand.


### Practice exercises

**Core — Inheritance is the mechanism (Solution 13.1).** Derive child from parent and grandchild from child; cancel the parent; the deepest context must report Canceled. Then state what deriving from Background would have changed. Solutions are in Appendix A.

**Core — Make a receive cancellable (Solution 13.2).** Wrap a channel receive in a select on ctx.Done with a short timeout; show the receive abandoned cleanly and how the caller knows. Solutions are in Appendix A.

**Stretch — cancel is not optional (Solution 13.3).** Write the derivation idiom vet's lostcancel demands, and explain what resource an uncalled cancel actually leaks. Solutions are in Appendix A.

### Common errors and pitfalls


- `lostcancel` (go vet): "the cancel function returned by context.WithCancel should be called, not discarded". Discarding it leaks the child context's resources until the parent ends — which, for a server root, is never.
- **Storing a context "for later" in a struct and reusing it across requests.** Chapter 14 makes this law; here it suffices that a stored context is a stored **lifetime**, and lifetimes must be per-operation.
- *Checking `ctx.Err()` once, then blocking forever.* A single check at the top of a long loop that never re-checks is decoration. Cancellation belongs at every blocking point.
- **Cancelling as error handling.** Using cancel to mean "this failed" scrambles the signal for everyone derived from the same parent; return errors **as errors**, and let cancellation mean only "no longer needed".

### Session summary


`context` standardises the done channel into a tree: derive children from the context you were given, broadcast cancellation by closing `Done`, and honour it at every blocking point — because cancellation is cooperative and a goroutine that never looks is never cancelled. `Background` roots trees, `TODO` marks unfinished wiring, `cancel` is always called, and a context derived from `Background` mid-tree has seceded from every signal above it.


> ***Key points.***
>
> 
> 
> - Derive, never restart: cancellation flows down the derivation tree and nowhere else.
> - One cancel, whole subtree — provided every blocking point selects on Done.
> - Polite code exits promptly; stubborn code defines your cancellation latency.
> - `defer cancel()` at the derivation site, every time. Vet is watching.
> 
> 


### Recommended videos

- **Golang UK Conference 2017 — How to Correctly Use Package Context** — Jack Lindamood (32:21). The discipline rules argued from production misuse: derivation, storage, and values. https://www.youtube.com/watch?v=-_B5uQ4UGi0
