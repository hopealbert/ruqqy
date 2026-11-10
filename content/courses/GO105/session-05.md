## Chapter 5 — Channel direction, ownership, and the done channel

**Time budget:** 35 minutes theory / 85 minutes hands-on. **Objectives:** use directional channel types to encode ownership in signatures; structure a small program around a single owner goroutine


### Theory

#### Direction is ownership, written in the type

A channel value can be restricted at any function boundary: `chan<- T` is send-only, `<-chan T` is receive-only, and the bidirectional `chan T` converts to either automatically when passed. The restriction is one-way — inside a function that received a `<-chan T`, no trick recovers the ability to send. This is not documentation; it is the compiler enforcing the course's central discipline:

**Ownership discipline.** The goroutine that creates a channel and sends on it **owns** it: it alone closes it, and its signature should say so. Functions that consume take `<-chan T` and can therefore neither send nor close — whole categories of Chapter 4's panics become compile errors instead of 3 a.m. surprises. When you read a signature like `func square(in <-chan int) <-chan int`, you are reading the program's ownership map: values flow in, transformed values flow out on a new channel this function owns and will close.

#### Confinement: the race that cannot happen

If a piece of mutable data is only ever touched by one goroutine, it needs no lock and cannot race — not because of discipline under pressure, but because there is nobody else in the room. This is **confinement**, and the owner-goroutine pattern is its purest form: the data lives inside a goroutine's local variables, and the outside world interacts with it only by sending command messages and awaiting replies. Worked example 2 is the pattern in miniature: a counter whose integer is a plain local variable, mutated by exactly one goroutine, correct by construction.

Confinement has a real cost — every interaction is a channel round-trip — which is why Chapter 10 will benchmark it against a mutex and sometimes rule against it. But as a default for state with a natural single owner (a connection, a session, a game, a device), it replaces a proof obligation ("did I lock everywhere?") with a structural fact ("there is only one pair of hands").

#### The done channel: stopping what you do not own

You often need to stop a producer you cannot close: perhaps several receivers share it, or the producer owns its output by right. The idiom is a separate `done` channel, closed by whoever decides "stop", which the producer **selects on while sending** (the full `select` mechanics are Chapter 7; the shape is simple: attempt the send, but abandon it if `done` closes). Closing `done` is safe from any goroutine, any number of times is **not** safe (close once), and every participant may receive from it — close is a broadcast, so a whole tree of workers can share one `done`. Chapter 13 generalises this into `context`; everything in that chapter is this pattern with deadlines, causes and conventions attached.
#### Worked example: Signatures that enforce the pipeline


`gen` returns a `<-chan int`: callers receive a channel they may only drain. `square` accepts `<-chan int` and returns its own. Try, in the lab, to send on the channel `gen` returned, or to close `square`'s input from inside `square`: the compiler refuses both, in advance, for free. That is the ownership discipline doing its work at the only moment it is cheap — compile time.

```go
package main

import "fmt"

// Directional types put ownership in the signature:
// gen may only send, square may only receive from in and send on out,
// print may only receive. The compiler enforces it.
func gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out) // gen owns out, so gen closes it
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

func main() {
	for v := range square(gen(2, 3, 4)) {
		fmt.Println(v)
	}
}```
Real output of a verified run:

```text
4
9
16
```
=== Worked example: The owner goroutine


The counter's `value` is touched by one goroutine only; the `cmd` struct turns increments into messages and gives queries a reply channel to wait on. The final read, 5 + 7 − 2 = 10, is exact, and there is not a lock in the file. Note the lifecycle: closing `cmds` ends the owner's `range`, the goroutine returns, and no resource outlives `main`.

```go
package main

import "fmt"

type cmd struct {
	delta int
	reply chan int
}

// counter is an owner goroutine: the value lives inside it and is
// only ever touched by it, so it needs no lock. Callers communicate.
func counter(cmds <-chan cmd) {
	value := 0
	for c := range cmds {
		value += c.delta
		if c.reply != nil {
			c.reply <- value
		}
	}
}

func main() {
	cmds := make(chan cmd)
	go counter(cmds)
	cmds <- cmd{delta: 5}
	cmds <- cmd{delta: 7}
	reply := make(chan int)
	cmds <- cmd{delta: -2, reply: reply}
	fmt.Println("counter value:", <-reply)
	close(cmds) // owner sees the close and returns: no goroutine left
}```
Real output of a verified run:

```text
counter value: 10
```

#### Worked example: Worked example 5.3 — Abandoning a stream without leaking the producer


Everything so far has assumed consumers finish their streams. Real consumers leave early — enough results, an error page, a closed tab — and a producer mid-send at that moment is Chapter 20's leak in embryo. The done-channel idiom is the chapter's answer, shown whole: the producer selects on **every** send against a `done` channel the consumer closes when it leaves. Note what the producer's exit costs: nothing is drained, nothing is acknowledged — the close is broadcast, and the select makes the very next send attempt a coin the done case wins immediately.

```go
package main

import (
	"fmt"
	"time"
)

// The done-channel idiom, whole: the producer selects on every
// send, so the consumer can abandon the stream at any point and
// the producer exits instead of wedging on a send nobody wants.
func squares(done <-chan struct{}, out chan<- int) {
	defer close(out)
	for i := 1; ; i++ {
		select {
		case out <- i * i:
		case <-done:
			fmt.Println("producer: done received, exiting cleanly")
			return
		}
	}
}

func main() {
	done := make(chan struct{})
	out := make(chan int)
	go squares(done, out)
	for i := 0; i < 4; i++ {
		fmt.Println("consumer took:", <-out)
	}
	close(done) // consumer has seen enough
	time.Sleep(50 * time.Millisecond)
	fmt.Println("main: producer abandoned mid-stream, nothing leaked")
}```
Real output of a verified run:

```text
consumer took: 1
consumer took: 4
consumer took: 9
consumer took: 16
producer: done received, exiting cleanly
main: producer abandoned mid-stream, nothing leaked
```


Hold this shape in mind for Chapter 13: a `context` is, mechanically, this pattern industrialised — a done channel, closed once, watched by an entire tree of selects. The discipline you are practising by hand here is the discipline the context chapters will ask of every stage you ever write.

== Guided lab


Work in a fresh module (`go mod init lab05`).

+ Take Chapter 4's producer–consumer and refactor it until every function signature is directional and the program still compiles and runs. For each signature, write the ownership sentence it encodes ("`produce` owns `out` and closes it").
+ Deliberately break it: attempt a send on a receive-only parameter and save the compiler's error text for the pitfalls discussion.
+ Build a stoppable background counter on the example-2 pattern, adding a `done` channel so `main` can halt it mid-count rather than only by closing its command channel. Verify with `runtime.NumGoroutine` that nothing survives.


> **Guided lab.**
>
> Step 2's error reads like `cannot send to receive-only channel`. Step 3's goroutine count returns to its starting value after the stop — the leak test you will formalise in Chapter 20.


== Practice exercises

*Core — Directional emit and drain (Solution 5.1).* Write `emit(out chan<- int, vals ...int)` and `drain(in <-chan int) int`. Move three values through them and print the count drained. Solutions are in Appendix A.

*Core — Stoppable worker (Solution 5.2).* A worker emits units on a channel until its done channel closes; the consumer stops it after unit 4 and the worker closes its output before returning. Solutions are in Appendix A.

*Stretch — The disabled case (Solution 5.3).* Place a nil channel and a ready channel in one `select`. Explain — then demonstrate — why the nil case can never be chosen. Solutions are in Appendix A.

== Common errors and pitfalls


- `cannot send to receive-only channel` / `cannot receive from send-only channel` — the compiler enforcing direction. Do not "fix" it by widening the parameter back to `chan T`; the signature was telling the truth about the design.
- *Closing a channel you were handed as `<-chan`.* You cannot (it will not compile) — and if you hold the bidirectional original as well, you are an owner with duties, not a consumer.
- *Owner goroutines with no exit.* A confined counter that can never be told to stop is a leak with good manners. Every owner needs its close/done path designed in the same sitting as its command set.

== Session summary


Directional channel types put ownership in signatures where the compiler enforces it. Confinement — data touched by exactly one goroutine — removes races by structure rather than by care, and the owner-goroutine pattern is its standard shape. Work you do not own is stopped with a done channel, the seed of Chapter 13's `context`.


> **Key points.**
>
> 
> 
> - `chan<-` sends, `<-chan` receives; the conversion is one-way and that is the point.
> - The creator/sender owns the channel and closes it. Signatures should say who that is.
> - One pair of hands = no race. Owner goroutines trade a channel round-trip for that certainty.
> - Stop what you do not own with a done channel, never by closing its channels.
> 
> 


== Recommended videos

- *GopherCon 2017: Understanding Channels* — Kavya Joshi (21:45). Watch for how the talk's wait-queue diagrams make ownership visible: parked senders belong to a channel's owner side. https://www.youtube.com/watch?v=KBZlN0izeiY
