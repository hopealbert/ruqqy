## Chapter 6 — Coordinating completion: sync.WaitGroup and its traps

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** coordinate the completion of a known set of goroutines; recognise and avoid the classic WaitGroup misuses; choose between WaitGroup and channel-based collection


### Theory

#### Waiting for a set, and nothing more

`sync.WaitGroup` counts unfinished work. `Add(n)` raises the count, `Done()` lowers it, and `Wait()` blocks until the count reaches zero. That is the whole API, and its one job is **pure completion**: "these N things must all finish before I proceed, and I need nothing from them but the fact." The moment the workers produce values you care about, a channel is already in the room collecting them, and the WaitGroup's role shrinks to its other standard use — telling a closer goroutine when it is safe to close that channel, the composition worked example 1 is built from.

#### The two canonical misuses

Both classics come from treating the counter casually:

- *`Add` inside the goroutine.* `Add(1)` must happen in the launching goroutine, **before** the `go` statement. Put it inside the worker and `Wait` can observe a count of zero and return before the worker has even been scheduled — the program "works" in testing and abandons work in production. This one is so common that `go vet` detects it statically; you will see its exact diagnostic below, captured from a real run.
- **Reuse across generations.** A WaitGroup may be reused, but only once every previous `Wait` has returned and the count is zero with no concurrent `Add` in flight. Code that adds work to a WaitGroup while another goroutine may be waiting on it has the first bug wearing a coat.

Two more rules ride along: pass WaitGroups **by pointer** (or inside a struct by pointer) — a copied WaitGroup is a second counter that nobody decrements correctly, and `go vet`'s `copylocks` check flags copies because WaitGroup contains a lock-like state. And `Done` is `Add(-1)`: calling `Done` more times than `Add` panics with a negative counter, loudly, at the offending line.

#### WaitGroup or channel?

Decide by what flows. No data, just completion: WaitGroup alone. Data flows: results channel, with a WaitGroup only to arm its closer. Errors flow: results channel carrying errors — or, from Chapter 18, `errgroup`, which is this entire chapter's pattern with first-error semantics and cancellation built in. Reaching for a WaitGroup **and** a results channel **and** an error channel **and** a done channel in the same function is a sign the design wants restructuring, not a fifth mechanism.
#### Worked example: The closer composition


Three texts are counted in parallel; each worker sends its own map; a dedicated closer goroutine waits for the WaitGroup and then — only then — closes `results`, which is what allows `main` to `range` over a channel whose senders are anonymous and many. Remove the closer and the program deadlocks at the end (nobody may close); remove the WaitGroup and the closer has nothing to wait **for**. The totals (go: 5, is: 2, fun: 2) are exact and identical on every run.

```go
package main

import (
	"fmt"
	"sort"
	"sync"
)

// Wordcount-style fan-out: one goroutine per input, results collected
// on a channel that a closer goroutine shuts after Wait returns.
func countWords(texts []string) map[string]int {
	results := make(chan map[string]int)
	var wg sync.WaitGroup
	for _, t := range texts {
		wg.Add(1) // Add happens BEFORE go: never inside the goroutine
		go func(text string) {
			defer wg.Done()
			m := make(map[string]int)
			word := ""
			for _, r := range text + " " {
				if r == ' ' {
					if word != "" {
						m[word]++
					}
					word = ""
				} else {
					word += string(r)
				}
			}
			results <- m
		}(t)
	}
	go func() {
		wg.Wait()
		close(results) // safe: no sender can send after Wait returns
	}()
	total := make(map[string]int)
	for m := range results {
		for k, v := range m {
			total[k] += v
		}
	}
	return total
}

func main() {
	texts := []string{"go is fun", "fun is go", "go go go"}
	total := countWords(texts)
	keys := make([]string, 0, len(total))
	for k := range total {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s: %d\n", k, total[k])
	}
}```
Real output of a verified run:

```text
fun: 2
go: 5
is: 2
```

=== Worked example: the trap, caught by vet

The program below is worked example ch06-ex2-bad in the pack's records: `Add` called inside the goroutine, the canonical misuse, looped so the overlap is certain.

```text
$ go vet ./...
main.go:15:10: WaitGroup.Add called from inside new goroutine
```

That diagnostic is real — it is the exact output `go vet` produced for this program during the pack's verification runs. Note what did *not* happen: the race detector stayed silent, because WaitGroup's internals are synchronised; the bug is a *logic* race (Wait legitimately observed zero), not a data race. Different tools catch different bug classes, and Chapter 9 will be precise about which is which. The program itself ran to completion printing its 200 rounds — several of those `Wait` calls returned before the rounds' work had registered at all.
=== Worked example: The fix: Add before go


Same shape, one line moved. `Add(1)` runs in the launching loop, so by the time `Wait` can execute, the count already includes every worker. The atomic tally confirms all five finished — every time, not usually.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// The fix: Add(1) runs in the launching goroutine, before go.
func main() {
	var wg sync.WaitGroup
	var finished atomic.Int64
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			finished.Add(1)
		}()
	}
	wg.Wait()
	fmt.Println("all finished:", finished.Load())
}```
Real output of a verified run:

```text
all finished: 5
```

### Guided lab


Work in a fresh module (`go mod init lab06`).

+ Build the wordcount both ways: (a) results channel + WaitGroup closer as in example 1; (b) WaitGroup alone, with workers merging into a shared map under a mutex (Chapter 10 previews itself — keep the critical section tiny). Write three sentences comparing the two shapes.
+ Run `go vet` on the deliberately broken program from this chapter (rewrite it from memory) and capture the diagnostic. Then run it under `-race` and record the detector's silence; explain both results.
+ Checkpoint 1 lab check: your wordcount must pass at `-count=10` with identical output every run.


> ***Guided lab.***
>
> Vet names the misuse and its line. The race detector says nothing, correctly: no data race exists in that program. Your wordcount prints identical totals ten times out of ten.


### Practice exercises

**Core — Completion only (Solution 6.1).** Run four jobs under a WaitGroup with no results channel at all; an atomic counter proves all four completed before main prints. Solutions are in Appendix A.

**Core — Errors through the closer (Solution 6.2).** Three workers, one fails: collect the error through a channel closed by the WaitGroup composition and print it. Solutions are in Appendix A.

**Stretch — Copylocks (Solution 6.3).** State the rule vet enforces about copying a WaitGroup, and structure a program that passes vet while coordinating through a channel instead. Solutions are in Appendix A.

### Common errors and pitfalls


- `WaitGroup.Add called from inside new goroutine` (go vet) — move `Add` before `go`. Every time. No exceptions, no "but the worker adds its own sub-tasks" (that is what nested WaitGroups or errgroup limits are for, and the adding still happens from a goroutine already counted).
- `panic: sync: negative WaitGroup counter` — more `Done` than `Add`. Usually a worker that can exit down two paths, both deferred or both explicit.
- `copylocks` vet warnings — a WaitGroup (or Mutex) was copied by value, most often by a value receiver or a struct passed by value. Pointer receivers end the argument.
- **Waiting forever with a count that never reaches zero** — a worker exited without `Done` on an error path. `defer wg.Done()` as the worker's first line is the idiom precisely because it cannot be forgotten by a return.

### Session summary


A WaitGroup is a completion counter: `Add` before `go`, `Done` deferred inside the worker, `Wait` to block for zero. Its irreplaceable role in channel programs is arming the closer goroutine that shuts a results channel once every sender has finished. Vet catches the Add-inside misuse statically; the race detector cannot, because the bug is logical, not a data race — a distinction the next week formalises.


> ***Key points.***
>
> 
> 
> - Add before go. Done via defer. Wait for zero. Pass by pointer.
> - Data flowing means a channel is primary; the WaitGroup serves its closer.
> - Vet and the race detector patrol different bug classes; a clean report from one says nothing about the other.
> - Checkpoint 1 closes this week: quizzes plus this lab are the graded artefact.
> 
> 


### Recommended videos

No video is assigned to this session: no recording on this exact topic passed the pack's verification standard, and the chapter stands alone without one.
