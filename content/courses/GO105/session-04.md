## Chapter 4 — Channels II: buffering, capacity and closing rules

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** choose a buffer capacity as a design decision; apply the closing rules without exception; consume a channel with `range`


### Theory

#### Buffers change the meeting into a mailbox

`make(chan T, n)` gives the channel storage for **n** values. The blocking rules become asymmetric in a precise way: a **send** blocks only when the buffer is full; a **receive** blocks only when the buffer is empty (and no sender is waiting). Everything else from Chapter 3 is unchanged — the happens-before edge, the wait queues, the handoff when a receiver is already waiting.

A buffer is therefore a decoupling decision, priced in units of "how far ahead may the producer run before the consumer's pace matters?" Choose it as a sentence you can defend:

- **Capacity 0** — the producer and consumer move in lockstep. Right when the meeting itself is the point (synchronisation, handshakes, turn-taking).
- **Capacity 1** — a latch or a signal slot: the first send never blocks, which is exactly what "report the result and get on with dying" needs (Chapter 7's timeout example uses it so a late sender never wedges).
- **Capacity N** — absorbing a burst: the producer may outrun the consumer by N. Right when bursts are real and bounded and the consumer catches up between them.
- **Huge capacity "so it never blocks"** — a smell, not a size. It converts backpressure into unbounded memory growth and hides the fact that the consumer is the bottleneck (Chapter 17 makes this quantitative).

`len(ch)` tells you how full the buffer is **right now**, in a world where another goroutine can change it before you act on the answer. It is a debugging convenience, not a control input: any logic of the form "if len < cap then send" is a race wearing a trench coat. Exercise 4.3 makes you feel why.

#### The closing rules, stated as law

Closing a channel is the sender's broadcast: **no more values will ever be sent on this channel.** Three rules, without exception:

- **The sender closes.** Never the receiver: the receiver cannot know whether another sender exists, and closing is a statement about the future of sends.
- **Sending on a closed channel panics.** So does closing twice, and closing a nil channel. These panics are the type system of the closing discipline — they exist to make violations loud at the exact line that broke the rule.
- **Receiving from a closed channel drains, then yields zero values.** Buffered values still arrive, in order, with the two-value receive reporting `ok == true`; once drained, every receive returns the element type's zero value immediately with `ok == false`, forever. `for v := range ch` is the idiom built on this: it ends precisely when the channel is closed and drained.

Note what close is **not**: it is not a value, it carries no payload, and it does not tell receivers **why** production stopped. A receiver that must distinguish "finished normally" from "failed halfway" needs that information in the data or in a second channel — Chapter 13's `context` is the grown-up form of that signal.
#### Worked example: The sender closes; range drains


The simplest correct producer–consumer. `produce` is the only sender, so `produce` closes; `main` ranges, receiving "alpha, beta, gamma" and then — this is the entire point — the loop **ends**, with no counts agreed in advance and no sentinel value wasted. If the close were deleted, the program would deadlock at the end of the third receive and Chapter 19's fatal error would introduce itself early.

```go
package main

import "fmt"

// produce is the sender, so produce closes the channel:
// close is the sender's broadcast "no more values, ever".
func produce(out chan<- string) {
	for _, s := range []string{"alpha", "beta", "gamma"} {
		out <- s
	}
	close(out)
}

func main() {
	ch := make(chan string)
	go produce(ch)
	// range drains the channel, then ends when it is closed
	// and empty. Receivers never close.
	for s := range ch {
		fmt.Println("got", s)
	}
	fmt.Println("channel closed and drained")
}```
Real output of a verified run:

```text
got alpha
got beta
got gamma
channel closed and drained
```
=== Worked example: Backpressure at capacity 2


Two sends fit without any receiver. The third, attempted from a goroutine, cannot land until `main` receives — and you can watch the freeing of a slot complete the blocked send, because the program does not print the final state until a completion signal confirms the send landed. Final contents, 20 and 30, prove the buffer behaved as a queue, not a stack, and that the blocked send joined the *back* of it.

```go
package main

import "fmt"

func main() {
	ch := make(chan int, 2) // buffer holds 2 values
	ch <- 10                // fits: no receiver needed yet
	ch <- 20                // fits: buffer now full
	fmt.Println("buffered:", len(ch), "of", cap(ch))

	received := make(chan int)
	go func() {
		// this third send cannot fit, so it blocks until main
		// receives from ch and frees a slot.
		ch <- 30
		close(received)
	}()
	fmt.Println("main receives:", <-ch) // frees one slot; the blocked send lands
	<-received                           // the send of 30 has now completed
	fmt.Println("buffered now:", len(ch), "values:", <-ch, <-ch)
}```
Real output of a verified run:

```text
buffered: 2 of 2
main receives: 10
buffered now: 2 values: 20 30
```

### Guided lab


Work in a fresh module (`go mod init lab04`).

+ Rebuild worked example 1, then commit the canonical sin: move the `close` into the receiving loop ("close from the receiver, to tell the sender to stop"). Run it until it panics or misbehaves, capture the panic text, and write down which rule you broke and what the correct idiom is (answer: you do not close; you signal on a separate done channel — Chapter 5).
+ Take example 2 and run it at capacities 0, 1, 2 and 10, recording at which send the producer first blocks for each capacity.
+ Bursty producer: a producer emits 20 values in a tight loop; the consumer takes one every few milliseconds (simulated work). Measure total runtime at capacities 0, 5 and 20 and explain the differences using backpressure, not "speed".


> ***Guided lab.***
>
> Step 1 panics with `send on closed channel` (or closes under a live sender). Step 2's first-block point moves exactly with capacity. Step 3 shows total time dominated by the consumer at every capacity — the buffer changed **when** the producer waited, not how long the work took.


### Practice exercises

**Core — Capacity 1 latch (Solution 4.1).** Send one value into a capacity-1 channel with no receiver anywhere. Prove with `len` that the send completed without blocking, then receive it. Solutions are in Appendix A.

**Core — A hundred values, counted (Solution 4.2).** A producer sends 1..100 and closes; the consumer ranges and must report exactly 100 values summing to 5050. Solutions are in Appendix A.

**Stretch — Why len is not a guard (Solution 4.3).** Use select-with-default to attempt a send on a full buffer. Explain in a comment why this is correct and an `if len(ch) < cap(ch)` check would not be. Solutions are in Appendix A.

### Common errors and pitfalls


- `panic: send on closed channel` — a sender outlived the close. Someone closed a channel they did not solely own, or a producer was never told to stop (Chapter 13 exists for this).
- `panic: close of closed channel` — two owners, or a close in both a success and a deferred path. One owner, one close.
- **Receiving zero values forever** — a drained closed channel inside a plain receive loop that ignores `ok`. The loop is not hanging; it is spinning at full speed on synthetic zeroes (Chapter 7 shows the `select` version of this bug).
- **Buffer as anaesthetic.** If raising capacity "fixes" your deadlock, you have relocated it to production at higher memory cost.

### Session summary


A buffered channel blocks sends only when full and receives only when empty; capacity is a defended design decision (0 for meetings, 1 for latches, N for bounded bursts, never "as big as possible"). Closing belongs to the sender, means "no more values", panics when violated, and lets receivers drain then observe `ok == false` — which is what makes `range` over channels terminate honestly.


> ***Key points.***
>
> 
> 
> - Buffer capacity = how far the producer may outrun the consumer. Say the sentence out loud before choosing the number.
> - Sender closes. Receiver never closes. Send after close panics. Drained closed channels yield zero + `ok == false` forever.
> - `len(ch)` is a photograph of a moving crowd: fine for debugging, never a guard condition.
> 
> 


### Recommended videos

- **GopherCon 2017: Understanding Channels** — Kavya Joshi (21:45). The buffer and sudog-queue sections explain exactly where a buffered value waits and who wakes whom. https://www.youtube.com/watch?v=KBZlN0izeiY
