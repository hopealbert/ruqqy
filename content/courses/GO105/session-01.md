## Chapter 1 — Why Go concurrency looks like this; the go statement

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** distinguish concurrency from parallelism; state what a goroutine is and is not; launch goroutines and explain why `main` returning kills the program


### Theory

#### Concurrency is structure; parallelism is execution

Two ideas are habitually confused, and separating them is the foundation of this course. **Concurrency** is a way of structuring a program as pieces that can make progress independently — pieces whose steps may interleave in many orders. **Parallelism** is a property of execution: steps literally happening at the same instant, which requires more than one processor. A concurrent program may run on one core (interleaved, never simultaneous), and a parallel program need not be concurrent in structure at all (a vectorised loop is parallel but not decomposed into independent actors).

Go is designed for the first idea and opportunistically delivers the second. You write concurrent structure; the runtime decides, moment by moment, how much parallelism the hardware allows. If you come from a thread-per-task language, the mental shift is this: you no longer manage execution resources. You describe independent work and its communication, and a scheduler — Chapter 2's subject — maps that work onto threads.

#### The goroutine

A **goroutine** is a function executing concurrently with other goroutines in the same address space. It is not an operating-system thread: it is a runtime-managed unit whose initial stack is about 2 KB (a thread typically reserves megabytes), which grows and shrinks as the goroutine runs. Because goroutines are cheap, programs launch them by the thousand and treat "start one" as a normal design move rather than a resource decision.

You start one with the `go` statement: `go f(x)` evaluates `f` and `x` immediately, then runs the call in a new goroutine while the caller continues. Three lifetime rules govern everything that follows in this course:

- A goroutine ends when its function returns. There is no handle, no ID, and no way to kill one from outside — if you need a goroutine to stop, you must arrange for its function to **decide** to return (Chapters 5 and 13 exist because of this rule).
- The program ends when `main` returns, whatever the other goroutines were doing. Half-finished work is simply abandoned mid-instruction.
- Nothing about ordering is promised. Two goroutines started in sequence may run in either order, or interleaved at any granularity the scheduler chooses. Any program whose correctness depends on unguaranteed ordering is already wrong; it just has not failed yet.

#### Loop variables and closures

The classic beginner trap was launching closures over a loop variable that all goroutines shared. Since Go 1.22, each loop iteration creates a fresh variable, so `for i := range n { go func() { use(i) }() }` captures a per-iteration `i` and behaves as most people expect. The trap survives in one form: if you **declare** a variable outside the loop and mutate it inside, all closures still share that one variable. Chapter 1's exercises make you meet both forms deliberately, because code you review in the wild still contains the old bug — and because "the language fixed it" is only true for variables the loop itself creates.
#### Worked example: Launch, wait, collect


Three workers each sum a range and send the result on a shared channel. Notice what makes this program correct: `main` cannot finish early, because it owes three receives before it may print. The channel is doing two jobs at once — carrying data **and** synchronising lifetimes. The sums are 55, 210 and 465; the total, 730, is the same on every run even though the order the workers finish in is not guaranteed — addition does not care about order, and the program was designed so nothing else does either.

```go
package main

import "fmt"

// worker sends its result on done when it finishes.
func worker(id int, done chan<- int) {
	sum := 0
	for i := 1; i <= id*10; i++ {
		sum += i
	}
	done <- sum // send result, then return: this goroutine is finished
}

func main() {
	done := make(chan int)
	for id := 1; id <= 3; id++ {
		go worker(id, done) // the go statement starts a new goroutine
	}
	// main must wait: if main returned now, the program would exit
	// and the workers would be killed mid-flight, results or not.
	total := 0
	for i := 0; i < 3; i++ {
		total += <-done // receive blocks until some worker sends
	}
	fmt.Println("total of three workers:", total)
}```
Real output of a verified run:

```text
total of three workers: 730
```
=== Worked example: A thousand goroutines, exactly counted


The second example scales the first idea up: 1,000 goroutines increment an atomic counter (atomics are Chapter 12's subject; here `atomic.Int64` is simply the safe shared counter) and a `sync.WaitGroup` (Chapter 6) lets `main` wait for all of them. Run it repeatedly: the count is 1000 every time. That exactness is what coordination buys you — contrast it with any version where `main` guesses how long to wait.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var count atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count.Add(1)
		}()
	}
	wg.Wait()
	fmt.Println("goroutines launched: 1000, counter:", count.Load())
}```
Real output of a verified run:

```text
goroutines launched: 1000, counter: 1000
```

### Guided lab


Work in a fresh module (`go mod init lab01`).

+ Write the two worked examples out yourself; do not paste them. Run each three times and note any output difference between runs.
+ Modify example 1: delete the receive loop and print `"main done"` instead. Run it. The workers' output never appears — you have just watched rule two (the program ends when `main` returns) execute your code.
+ Write a program that launches 10,000 goroutines which each send their index on a channel, and have `main` count the receives. Print the count.
+ Deliberately reproduce the pre-1.22 capture trap: declare `i` **outside** the loop, mutate it inside, and launch closures that print it after a rendezvous. Record what prints and explain it in one sentence.


> ***Guided lab.***
>
> After step 2 your program prints only `main done`. After step 3 the count is exactly 10000. After step 4 every closure prints the same final value of the shared variable, because there was only ever one variable to capture.


### Practice exercises

**Core — Ten squares (Solution 1.1).** Launch 10 goroutines; goroutine **i** sends **i**i* on a channel. Sum the receives and print both how many goroutines ran and the sum (285). Solutions are in Appendix A.

**Core — Fresh variable per iteration (Solution 1.2).** Launch 5 closures over a normal loop variable and collect the values they send. Show that 5 distinct values arrive, then state in a comment which language change guarantees this. Solutions are in Appendix A.

**Stretch — Death by main (Solution 1.3).** A goroutine needs 200 ms to finish its message; give the program 30 ms of life. Predict, then verify, which lines print — and write the one-sentence rule that decides it. Solutions are in Appendix A.

### Common errors and pitfalls


- **Expecting start order to be run order.** `go a()` before `go b()` promises nothing about which body executes first. If order matters, build it with channels (Chapter 3), never with hope.
- **Synchronising with sleep in disguise.** Making `main` sleep "long enough" for workers is the bug this course bans from Session 6 onward: it is simultaneously slow and racy.
- **Sharing an outer variable with closures.** The 1.22 fix covers variables the loop creates, not variables you declare outside and mutate inside it.
- **Leaking by default.** A goroutine blocked forever on a channel nobody touches is not cleaned up by the garbage collector; it is Chapter 20's subject and the course's most expensive bug class.

### Session summary


Goroutines are cheap, runtime-managed units of concurrent structure, launched with `go` and governed by three lifetime rules: they end when their function returns, the program ends when `main` returns, and no ordering is guaranteed. Concurrency is how you structure the program; parallelism is something the hardware and scheduler may or may not add. Correct concurrent programs get their guarantees from coordination — channels and the `sync` package — never from timing.


> ***Key points.***
>
> 
> 
> - Concurrency = independent structure. Parallelism = simultaneous execution. Go gives you the first and schedules the second.
> - A goroutine has no handle, no ID and no kill switch: stopping one is a design act, not a runtime call.
> - When `main` returns, everything else is abandoned mid-flight.
> - Since Go 1.22 loop variables are per-iteration; a variable declared outside the loop is still shared.
> 
> 


### Recommended videos

- **Concurrency is not Parallelism** — Rob Pike (31:22). Watch the gopher examples for how decomposition comes before any talk of cores. https://www.youtube.com/watch?v=oV9rvDllKEg

- **Google I/O 2012 — Go Concurrency Patterns** — Rob Pike (51:27). The patterns half of this talk is the map of Chapters 3, 15 and 16 of this course. https://www.youtube.com/watch?v=f6kdp27TYZs
