## Chapter 3 — Channels I: synchronisation by communication

**Time budget:** 40 minutes theory / 80 minutes hands-on. **Objectives:** use unbuffered channels correctly; explain send/receive blocking semantics; describe what a channel is underneath


### Theory

#### A channel is a rendezvous with a type

A channel is a typed conduit that does two things at once: it moves a value from one goroutine to another, and it synchronises the two goroutines that meet there. Create one with `make(chan T)` for an **unbuffered** channel, or `make(chan T, n)` for a buffered one (Chapter 4). The zero value of a channel is `nil`, and a nil channel blocks forever on both send and receive — a property that looks like a trap and becomes a tool in Chapter 7.

An unbuffered channel has no storage at all. A send `ch <- v` blocks until another goroutine executes a receive `<-ch`, and the receive blocks until a sender arrives. The two meet — a **rendezvous** — the value changes hands, and both proceed. This is why the sent/received lines in worked example 1 can interleave in different orders across runs yet the values always arrive intact and in send order: the channel guarantees the meeting, not the printing schedule around it.

#### What a channel is underneath

The runtime implements a channel as a struct (conventionally called `hchan`) containing: a circular buffer (empty for unbuffered channels), indices for the buffer, a lock, and two wait queues — `sendq` and `recvq` — holding **sudogs**, the runtime's records of goroutines parked on this channel. When you send with no receiver waiting, your goroutine is wrapped in a sudog, enqueued on `sendq`, and parked by the scheduler (Chapter 2's machinery, doing exactly its job). When a receiver arrives, the value is copied — for the unbuffered case, directly from the sender's stack to the receiver's — the sender's sudog is dequeued, and the sender is made runnable.

Two consequences matter for design. First, the embedded lock explains why a channel operation is never free: it costs roughly a short critical section plus, when it blocks, a park/unpark cycle. Second, the direct handoff explains why unbuffered channels are synchronisation devices first and transport second: if you do not need the meeting, you want a buffer (Chapter 4) or a different structure entirely (Chapters 10–12).

#### Happens-before, previewed

The Go memory model gives channel operations synchronisation force: a send on a channel **happens before** the corresponding receive completes. Anything the sender did before the send — including writes to ordinary variables — is guaranteed visible to the receiver after the receive. Chapter 9 formalises this; for now, file it as: a channel is also a publication mechanism, which is why example code in this course passes data through channels instead of sharing it under guard wherever communication is the honest shape of the problem.
#### Worked example: The handshake


Run it several times: the `sent` and `received` lines shuffle around each other, but `received` always shows 1, 2, 3, 4, 5 in order and every `sent i` is matched by exactly one `received i`. The values cannot overtake each other on an unbuffered channel because there is nowhere for a value to wait: it exists only in the sender's hands until the moment of the meeting.

```go
package main

import "fmt"

// generator sends the numbers 1..5 on an unbuffered channel.
// Every send blocks until main receives: a rendezvous.
func generator(out chan<- int) {
	for i := 1; i <= 5; i++ {
		out <- i // blocks until a receiver takes the value
		fmt.Println("sent", i)
	}
}

func main() {
	ch := make(chan int) // unbuffered: capacity 0, no storage
	go generator(ch)
	for i := 0; i < 5; i++ {
		v := <-ch
		fmt.Println("received", v)
	}
	fmt.Println("handshake complete")
}```
Real output of a verified run:

```text
sent 1
received 1
received 2
sent 2
sent 3
received 3
received 4
sent 4
sent 5
received 5
handshake complete
```
=== Worked example: A rally with a provable turn order


Two channels — one per direction — make the alternation structural. Ping can only receive what pong returned, and pong can only receive what ping sent, so the sequence 1 to 6 with strictly alternating players holds on every run, on any scheduler, under any load. Compare this with designs that "usually alternate": in concurrent code, *usually* is a bug report that has not been filed yet. The last hit is special: pong does not return ball 6 but reports completion on `done`, because a returned 6 would need a seventh participant to receive it.

```go
package main

import "fmt"

// Ping-pong with a provable turn order. There are two channels,
// one per direction, so a player can only ever receive on its
// own turn: the alternation is structural, not scheduled luck.
func ping(table chan int, pong chan int) {
	for ball := 1; ball <= 5; ball += 2 {
		<-table // wait for the serve or the return
		fmt.Println("ping hits ball", ball)
		pong <- ball + 1
	}
}

func pong(table chan int, ping chan int, done chan<- bool) {
	for ball := 2; ball <= 6; ball += 2 {
		<-table
		fmt.Println("pong hits ball", ball)
		if ball == 6 {
			done <- true // last hit: nobody returns it
			return
		}
		ping <- ball + 1
	}
}

func main() {
	toPing := make(chan int)
	toPong := make(chan int)
	done := make(chan bool)
	go ping(toPing, toPong)
	go pong(toPong, toPing, done)
	toPing <- 1 // serve
	<-done
	fmt.Println("rally over: 6 hits, strictly alternating")
}```
Real output of a verified run:

```text
ping hits ball 1
pong hits ball 2
ping hits ball 3
pong hits ball 4
ping hits ball 5
pong hits ball 6
rally over: 6 hits, strictly alternating
```

### Guided lab


Work in a fresh module (`go mod init lab03`).

+ Write both examples yourself. Run example 1 ten times (`for i in {1..10}; do go run . | head -3; done` in spirit) and log the distinct interleavings you observe.
+ Deadlock on purpose: make a program whose only act is `ch <- 1` on an unbuffered channel with no other goroutine. Run it and save the runtime's fatal error message — you will meet this message again in Chapter 19, and recognising it instantly is the skill.
+ Extend example 2 so the rally lasts 20 hits and ends cleanly. The end condition is the hard part; the hitting is free.


> ***Guided lab.***
>
> Step 2's output begins `fatal error: all goroutines are asleep - deadlock!`. Step 3 ends after hit 20 with no goroutine left blocked on either table channel.


### Practice exercises

**Core — Doubling rendezvous (Solution 3.1).** Build a doubler goroutine between two channels. Values 1, 2, 3 go in; 2, 4, 6 come out, in order, deterministically. Solutions are in Appendix A.

**Core — Request/response (Solution 3.2).** A squaring service goroutine answers queries sent on one channel with replies on another. Ask for 3, 5, 9 and print both sides of each exchange. Solutions are in Appendix A.

**Stretch — The honest zero (Solution 3.3).** Store a real 0 in a buffered channel, close it, then receive twice using the two-value form. Print both `ok` values and explain what the second receive returned. Solutions are in Appendix A.

### Common errors and pitfalls


- `fatal error: all goroutines are asleep - deadlock!` — every goroutine is parked and none can ever wake. In this chapter it means a send with no receiver (or the mirror image). Chapter 19 covers the harder cases the runtime **cannot** detect.
- **Sending on a nil channel** blocks forever, silently — a nil channel is usually an uninitialised field, not a design. Chapter 7 turns this into a deliberate tool inside `select`.
- *Expecting `fmt.Println` order to prove channel order.* Printing is itself scheduling-dependent. Assert on values and counts, not on log interleavings.
- **Copying channels or passing them by pointer.** Channels are already reference-like handles; pass the value.

### Session summary


An unbuffered channel is a rendezvous: send and receive block until they meet, the value is handed directly across, and that meeting carries a happens-before edge that makes the sender's prior writes visible to the receiver. Underneath, the `hchan` holds a buffer, a lock and two queues of parked goroutines, which is why channel operations synchronise correctly — and why they are not free.


> ***Key points.***
>
> 
> 
> - Unbuffered = no storage: the value moves hand to hand, and the meeting is the synchronisation.
> - `hchan`: circular buffer + lock + `sendq`/`recvq` of parked goroutines.
> - A send happens-before the matching receive completes: channels publish data safely.
> - Nil channels block forever on both operations. Remember this; Chapter 7 weaponises it.
> 
> 


### Recommended videos

- **GopherCon 2017: Understanding Channels** — Kavya Joshi (21:45). The hchan internals in this talk are worked example 1's machinery, drawn out in full. https://www.youtube.com/watch?v=KBZlN0izeiY

- **Google I/O 2012 — Go Concurrency Patterns** — Rob Pike (51:27). Watch the generator and fan-in sections: you will rebuild both in Chapters 15 and 16. https://www.youtube.com/watch?v=f6kdp27TYZs
