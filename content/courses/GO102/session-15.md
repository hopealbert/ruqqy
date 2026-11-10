## Chapter 15 — TCP and UDP

### Objectives and time budget

**Session 15 of 24 · 2 hours (≈45 minutes theory, ≈75 minutes lab). Signature lab L15.**

By the end of this session you can:

- walk through the TCP three-way handshake and the connection teardown, naming each segment and what it establishes;
- explain how sequence numbers, acknowledgements and retransmission manufacture a reliable, ordered byte stream from unreliable packets;
- distinguish flow control from congestion control, and explain TCP's head-of-line blocking;
- watch live connections with `ss -tan` and identify LISTEN, ESTABLISHED and TIME_WAIT — including **why** TIME_WAIT exists and which side holds it;
- demonstrate with `nc` that TCP delivers a byte stream without message boundaries, while UDP preserves datagram boundaries and guarantees nothing;
- choose between TCP and UDP for a given job and defend the choice.

**Deliverable:** `tcp-vs-udp.md` — a comparison written from your own observations, with three `ss` snapshots you captured and can explain line by line.

### Theory

#### Sockets and the handshake

A TCP connection is identified by four values: source IP, source port, destination IP, destination port. Before any data flows, the two ends synchronise state with the **three-way handshake**:

```
Client                                   Server
   | ------- SYN  (seq = x) ------------> |   "I want to talk; my bytes start at x"
   | <----- SYN+ACK (seq = y, ack = x+1)  |   "Agreed; mine start at y; I expect x+1 next"
   | ------- ACK  (ack = y+1) ----------> |   "Noted. Begin."
   | ============ data flows ===========> |
```

Three messages because both directions need a starting sequence number **and** an acknowledgement of it, and the server's two can share one segment. Cost: one round trip before the first byte of application data (Session 13's connect phase — the reason connection reuse matters, and the number TLS then adds to). Teardown is a similar exchange of FIN/ACK pairs, each side closing its sending direction independently.

#### Reliability, manufactured

IP promises nothing (Chapter 14). TCP layers on:

- **Sequence numbers** on every byte, so the receiver can reorder arrivals and detect gaps.
- **Acknowledgements** reporting the next byte expected; the sender keeps unacknowledged data.
- **Retransmission** when an ACK does not arrive in time (or duplicate ACKs hint at a loss): the gap is filled before later data is delivered to the application — which is precisely **head-of-line blocking**: one lost packet stalls everything queued behind it, even data that arrived safely. Remember this in Session 22: it is the problem HTTP/2 inherits and HTTP/3 was built to escape.
- **Checksums** to discard corrupted segments.

Two different throttles, often confused: **flow control** protects the **receiver** — the receiver advertises a window ("send at most this much unacknowledged") sized to its buffers. **Congestion control** protects the **network** — the sender probes capacity (slow start, then additive increase) and backs off on loss, because loss usually means a queue somewhere overflowed. One guards a machine; the other, a shared commons.

#### States you will actually see

`ss -tan` shows every TCP socket and its state. The working set:


| `LISTEN` | A server socket, waiting for connections on its bound address:port. Recv-Q shows the pending-connection backlog. |
| --- | --- |
| `SYN-SENT` / `SYN-RECV` | Handshake in progress — normally milliseconds; persistent rows mean something is filtering or not answering. |
| `ESTABLISHED` | Connected; data can flow. |
| `TIME_WAIT` | The side that closed **first** waits (two maximum segment lifetimes) before releasing the socket identity — so that delayed duplicate packets from the old connection cannot corrupt a new one reusing the same four values, and so the final ACK can be re-sent if lost. |
| `CLOSE_WAIT` | **Their** side closed; yours has not yet. Rows accumulating here mean your application is leaking connections by not closing them. |


TIME_WAIT deserves its reputation check: it is normal, finite and mostly harmless — thousands of rows appear on any busy client (you will produce some below). It becomes a problem when ephemeral ports exhaust on a machine making huge numbers of short connections, which is a capacity conversation, not an error.

#### UDP: the deliberate minimum

UDP is IP plus ports and a checksum: no handshake, no sequence numbers, no acknowledgements, no retransmission, no ordering. What it preserves is **datagram boundaries**: each send is one message, delivered whole or not at all. That minimalism is a feature where the application prefers freshness to completeness (live audio/video: a late packet is worthless), needs one request/one response without connection cost (DNS, Session 16 — with its own retry logic), many receivers (discovery, multicast), or intends to build **its own** reliability tuned to its needs — which is exactly what QUIC did (Session 22). The registered-post vs leaflet-drop analogy from this session's video is accurate: TCP is the tracked, signed-for service; UDP is the leaflet — fast, cheap, and silent about what arrived.

The choice rule: if losing a message corrupts the outcome, and no other layer re-sends it, you need TCP (or must build reliability yourself). If stale data is worse than missing data, UDP earns its place.

### Worked examples

#### Worked example 15.1 — ss, read line by line

Captured on a working machine with local services running:

```
State     Recv-Q Send-Q Local Address:Port  Peer Address:Port
LISTEN    0      0            0.0.0.0:6379     0.0.0.0:*
LISTEN    0      0          127.0.0.1:18080    0.0.0.0:*
LISTEN    0      0          127.0.0.1:5432     0.0.0.0:*
ESTAB     0      0         198.19.0.2:33792   198.19.0.1:3128
```

Three LISTEN rows, three different **exposure postures** (Chapter 14's bind lesson, visible): port 6379 (a Redis) bound to `0.0.0.0` — every interface; ports 18080 (the field-kit server) and 5432 (a database) bound to `127.0.0.1` — this machine only. The ESTAB row shows a live outbound connection: local ephemeral port 33792 talking to port 3128 on the gateway (a proxy, in this environment). Peer `0.0.0.0:*` on LISTEN rows simply means "no peer yet — anyone".

After making three quick requests to the local server, its client side leaves the expected residue:

```
TIME-WAIT 0  0  127.0.0.1:48540  127.0.0.1:18080
TIME-WAIT 0  0  127.0.0.1:48550  127.0.0.1:18080
TIME-WAIT 0  0  127.0.0.1:48560  127.0.0.1:18080
```

Three short-lived connections, three ephemeral ports in TIME_WAIT, held by the **client** because `curl` closed first. In sixty seconds they will be gone. You have now **seen** the lifecycle that the state table describes.

#### Worked example 15.2 — TCP has no message boundaries (the nc experiment)

Set a listener saving what it receives, then send two writes down one connection — `abc`, then `def` followed by a newline:

```sh
# terminal 1
$ nc -l -p 15332 > received.txt
# terminal 2
$ { printf 'abc'; sleep 1; printf 'def\n'; } | nc 127.0.0.1 15332
# afterwards, terminal 1:
$ od -c received.txt
a   b   c   d   e   f  \n
```

Two sends, one second apart, arrive as a single undifferentiated stream `abcdef\n`. Nothing in what the receiver got records that a boundary existed after `abc` — because at the TCP layer it did not. (Run the same pair of sends over UDP — `nc -u` — and each **datagram** is delivered as its own message: the receiving side sees two discrete arrivals. Boundaries are a UDP feature precisely because nothing merges the stream.) This is misconception 10, and it is load-bearing for your whole career: HTTP, and every protocol you will ever debug, must invent its own framing on top of TCP — headers, lengths, delimiters — because the transport offers none. Protocols that forget this produce parsers that hang waiting for "the rest of the message".

#### Worked example 15.3 — Killing a server mid-transfer

Start a download of a large response from the local server (or a many-asset page), and terminate the server process halfway (Session 4's TERM). Observe the client: `curl` reports an error of the "transfer closed with outstanding read data remaining" family and exits non-zero; the partial output is simply short. The teaching points: TCP notices the **end** (the FIN/RST is in-band and reliable) but cannot conjure the missing bytes; recovery — retry, resume, idempotency — is the **application's** design problem. Week 4's method semantics (which operations are safe to retry) start here.

### Guided lab

+ **Connection watching (L15).** Terminal A: `watch -n 0.5 'ss -tan | grep -E "18080|State"'`. Terminal B: browse/request the local server repeatedly, including one held-open request (`curl` to `/slow?ms=8000`). Record snapshots at three moments: idle (LISTEN only), mid-request (find your ESTABLISHED pair and both its rows — client side and server side), after (TIME_WAIT rows, and which side holds them). Paste all three into `tcp-vs-udp.md`, annotated.
  

> ***Guided lab.***
>
> You can point at the server-side and client-side rows of the same connection and name the four values that identify it.


+ **The boundary experiment.** Reproduce Worked example 15.2 yourself over TCP, then over UDP, then over TCP with three sends of uneven sizes. Record what the receiver observed in each case, in the file, in one sentence each.

+ **Kill mid-transfer.** Reproduce Worked example 15.3; record the client's exact error text and exit code (`echo $?`), and which journey stage (Chapter 13) the failure lives at.

+ **Write it up (deliverable).** `tcp-vs-udp.md`: a comparison table (connection, reliability, ordering, boundaries, overhead, two example users each) where every row cites either your snapshots, your `nc` results, or a labelled line from the theory — no row from memory of other courses.

### Practice exercises

+ **(core)** A log shows a client making 300 short HTTPS requests per minute to your API, and thousands of TIME_WAIT sockets accumulate **on the client**. Explain why the accumulation is on that side, whether it is a fault, and two design changes (one client-side, one protocol-level, Session 22 preview allowed) that reduce it.
+ **(core)** During a capture, a connection sits in SYN-SENT for 30 seconds, repeatedly retransmitting. Name the layer(s) still possibly at fault and two concrete causes that produce exactly this state (compare: what does an immediate RST produce instead?).
+ **(core)** Voice call vs software update download: assign TCP or UDP to each **at the transport a product designer would choose**, and defend both in two sentences — including what the UDP choice must build for itself.
+ **(stretch)** CLOSE_WAIT rows for your server's port grow by the hour and never shrink. Whose bug is it — the clients', the server's, or the network's? Argue from the state's definition, and name the code-level cause you would grep for first in GO106's future server.
+ **(stretch)** Estimate: a client opens a connection (1 RTT), does TLS 1.3 (1 RTT, Session 17), sends a request and receives a small response (1 RTT). At 80 ms RTT, what is the floor for `time_total`? Which Session 22 technology removes one of those RTTs, and which removes another?

### Common errors and pitfalls

- **"TCP guarantees delivery."** It guarantees detection and retry **while both ends and the connection live**. Kill the server mid-transfer (you just did) and bytes are simply gone; the guarantee applications actually rely on is "delivered in order, or the connection visibly breaks". Design for the visible break.
- **Assuming one send = one receive.** Worked example 15.2 disproves it; the mirror-image error — assuming one receive can never contain **parts** of two messages — breaks parsers the other way. Read until your framing says the message is complete.
- **TIME_WAIT panic.** It is the protocol working as designed (see theory). The diagnostic question is always rate and port exhaustion, never existence.
- **Choosing UDP "for speed" without naming the cost.** You inherit retransmission, ordering, congestion behaviour and framing as **your** code. QUIC's existence proves it can be worth it; QUIC's size proves it is not free.
- **Confusing flow control with congestion control in explanations.** Receiver's buffers vs network's queues. Interviewers and incident reviews both notice.

### Session summary

TCP builds a reliable, ordered byte stream over an unreliable packet network with a handshake, sequence numbers, acknowledgements and retransmission — paying one round trip, head-of-line blocking, and TIME_WAIT bookkeeping for it. UDP keeps datagram boundaries and promises nothing, which is exactly right for a defined set of jobs. `ss` makes all of it visible on your own machine, and the `nc` experiments make the deepest fact tactile: streams have no messages in them; applications put them there.


> ***Key points.***
>
> 
> - Handshake: SYN, SYN+ACK, ACK — both sides' starting sequence numbers exchanged and acknowledged in one round trip.
> - Reliability = sequence + ACK + retransmit; the cost is head-of-line blocking. Flow control guards the receiver; congestion control guards the network.
> - TIME_WAIT belongs to whoever closed first and is normal. CLOSE_WAIT accumulating is an application bug.
> - TCP = byte stream, no boundaries (proven with `nc`). UDP = datagrams, boundaries preserved, nothing guaranteed.
> 


### Recommended videos

- **How TCP really works \/\/ Three-way handshake \/\/ TCP/IP Deep Dive** — David Bombal (≈25 min). https://www.youtube.com/watch?v=rmFX1V49K8U — Watch the handshake walkthrough from 03:57 with packet captures open beside your `ss` snapshots, and compare his capture rows with yours.
- **TCP vs UDP: Speed vs Reliability Trade-off** — Dara Oladapo (≈6 min). https://www.youtube.com/watch?v=iLcNuaHevsY — The registered-post vs leaflet analogy for the reliability trade-off, and the Wireshark demo at 04:35 showing the two protocols side by side.
