## Chapter 14 — IP addressing and the layered model

### Objectives and time budget

**Session 14 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L14.**

By the end of this session you can:

- name the four layers of the Internet model, state each layer's job and its unit of data, and explain encapsulation with headers;
- read an IPv4 address with its prefix (`/24`, `/30`) and compute network address, broadcast address and usable host range;
- identify the private ranges, loopback, and link-local space on sight, and explain NAT at concept level;
- explain ports as the transport layer's way of addressing **processes**, and read a socket as `IP:port`;
- inspect your own machine with `ip addr` and `ip route`, and draw your position on your network: interfaces, addresses, gateway, resolver;
- state what IPv6 changes in shape (and what it does not change in model).

**Deliverable:** a verified ten-problem CIDR worksheet, and a one-page map of your own network position.

### Theory

#### The four layers

The Internet model (RFC 1122) divides communication into four layers. Each layer solves one problem, uses the layer below as a black box, and wraps its data in its own header — **encapsulation**.


| **Layer** | **Unit** | **Job** | **Example actors** |
| --- | --- | --- | --- |
| Link | frame | Move bits across one local network segment; address devices by MAC address. | Ethernet, Wi-Fi, ARP |
| Internet | packet | Move packets between networks, hop by hop, towards an IP address. Best effort: no promise of arrival, order or uniqueness. | IPv4, IPv6, routers, ICMP |
| Transport | segment / datagram | Address **processes** (ports) and, for TCP, manufacture reliability over the unreliable internet layer. Session 15. | TCP, UDP |
| Application | message | The actual conversation: HTTP, DNS, SSH — everything from Weeks 1–2 and 4 lives here. | HTTP, DNS, TLS (between transport and application in spirit) |


Two corollaries run the whole of Week 3. First, **each layer can fail independently**: the link can be healthy while routing is wrong; routing fine while the transport connection is refused; the connection perfect while the application answers 500. Second, **each layer has its own addressing**: MAC (link), IP (internet), port (transport), name/URL (application). Session 18's diagnostic method is nothing but "test the layers in order and name the one that broke".

(The seven-layer OSI model appears in job adverts and older texts; the mapping is roughly link→1–2, internet→3, transport→4, application→5–7. This course uses the four-layer model because it is the one the protocols themselves follow.)

#### IPv4 addresses, masks, CIDR

An IPv4 address is 32 bits written as four decimal octets: `192.168.1.20`. Every address is split by a **prefix length**: the first N bits identify the **network**, the remaining 32−N identify the **host within it**. CIDR notation writes it as `192.168.1.20/24` — this host, on the network whose addresses share the first 24 bits. The equivalent **subnet mask** for /24 is `255.255.255.0`.

For a given network prefix, three addresses have special roles: the **network address** (host bits all 0) names the network itself; the **broadcast address** (host bits all 1) addresses every host on it; the rest are **usable** host addresses — 2^(32−N) − 2 of them (the two specials excluded), for prefixes up to /30.


| **Prefix** | **Mask** | **Addresses** | **Usable hosts** |
| --- | --- | --- | --- |
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /30 | 255.255.255.252 | 4 | 2 — point-to-point links |
| /16 | 255.255.0.0 | 65,536 | 65,534 |
| /8 | 255.0.0.0 | 16,777,216 | 16,777,214 |


To find a host's network: bitwise-AND the address with the mask. You will do ten of these by hand in the lab, because the skill being built is not arithmetic — it is **instantly seeing** that `10.0.7.13` and `10.0.14.24` are on different /24s but the same /16, a judgement call you will make while reading logs and firewall rules for the rest of your career.

#### Which addresses can appear where


| `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` | **Private** (RFC 1918): reusable inside organisations and homes, never routed on the public internet. Your log files from Session 3 are full of `10.0.x.x` — internal clients. |
| --- | --- |
| `127.0.0.0/8` | **Loopback**: traffic to `127.0.0.1` (conventionally; the whole /8 is loopback) never leaves the machine. `localhost` is the **name** that resolves to it — a name, resolvable and overridable, not a protocol fact (misconception 5). Services you run locally live here until deliberately exposed. |
| `169.254.0.0/16` | **Link-local**: self-assigned when no address is granted; its presence in `ip addr` output is a symptom (DHCP failed), not a configuration. |
| Everything else | **Public**: globally unique, routable. Scarcity of these is why NAT exists. |


**NAT** (network address translation) is the router trick that lets a whole private network share one public address: as packets leave, the router rewrites their source (IP, port) to its own public identity and remembers the mapping for replies. Consequences you already depend on: your laptop is unreachable from the internet unless the router has a mapping (which is why "it works locally" proves nothing — Session 18), ports become part of a host's public identity, and Session 13's video shows the same request wearing two different source addresses on either side of the router.

#### Ports: addressing processes

An IP address reaches a **machine**; a **port** (0–65535) reaches a **process** on it. A **socket** is the pair `IP:port`. One machine can therefore host many services: 22 SSH, 80 HTTP, 443 HTTPS, 5432 PostgreSQL — the low numbers (0–1023, **well-known**) are assigned to standard services and historically need privilege to bind; 1024–49151 are **registered**; the rest are **ephemeral**, handed out by the OS to clients for the life of a connection. When Session 13's server listened on 127.0.0.1:18080, it was bound to one address (loopback only — other machines cannot reach it) and one port. "Port already in use" (`EADDRINUSE` in Go's error text) means another process holds that socket's listening claim — Session 6's env-check tests exactly this.

#### IPv6, in one paragraph

IPv6 keeps the model and changes the address: 128 bits, written as eight hex groups (`fd8b:4f84:7d32:99::2` — `::` compresses one run of zero groups). No broadcast; NAT largely unnecessary given the space; every interface typically holds several addresses (link-local `fe80::/10` plus global). You will meet it in real `ip` and `ss` output (below) and in DNS as AAAA records (Session 16). For this programme: recognise it, don't fear it, and remember a service can be listening on IPv6 only — one of Session 18's seeded faults.

### Worked examples

#### Worked example 14.1 — Reading your own machine

Real output from a (containerised) workstation; yours will show your own interface names and ranges:

```sh
$ ip -brief addr
lo               UNKNOWN        127.0.0.1/8 ::1/128
host0@if3        UP             198.19.0.2/30 fd8b:4f84:7d32:99::2/64 fe80::70dc:7cff:fe34:2ffd/64
$ ip route
default via 198.19.0.1 dev host0
198.19.0.0/30 dev host0 proto kernel scope link src 198.19.0.2
```

Decode it line by line. `lo` is loopback, always present, carrying `127.0.0.1/8` and IPv6's `::1`. `host0` is the real interface, state UP, with **three** addresses: an IPv4 on a /30 (a tiny point-to-point style network — 2 usable hosts: this machine and its gateway), an IPv6 global-style address `/64`, and an IPv6 link-local `fe80::…`. The routing table says: destinations inside `198.19.0.0/30` are **direct** (`dev host0 … src 198.19.0.2` — note the kernel derived this route from the interface's prefix automatically; that derivation **is** the AND operation from the theory), and everything else goes via the **default gateway** `198.19.0.1`. Every routing decision on the machine is those two rules, longest-prefix-match first.

#### Worked example 14.2 — CIDR computation, by hand

Given `172.16.35.128/26`: the /26 mask is `255.255.255.192`; the last octet's top two bits are network. `128` = `10000000` — network part `10`, host part `000000`. Therefore: network `172.16.35.128`, broadcast `172.16.35.191` (host bits all 1: `10111111` = 191), usable range `.129`–`.190`, count 2^6 − 2 = 62. Verify against the /26 row of the theory table. The method — mask, AND for network, set host bits for broadcast, count as 2^(host bits) − 2 — solves all ten worksheet problems; the only errors available are arithmetic, which is why the worksheet is predict-then-verify with a calculator tool **after** your hand answer exists.

On your own machine, `ping` and `traceroute`/`mtr` complete the picture (they need raw-socket privileges this pack's build sandbox lacks, so they are learner-machine exercises — the expected pattern: `ping -c 3 <gateway>` answers in sub-milliseconds on a LAN; `traceroute` lists one line per hop with three timings each, latency accumulating hop by hop, with `* * *` where a hop declines to answer — a common and **non-fatal** sight, since ICMP filtering is widespread; remember misconception 6 before concluding anything from silence).

### Guided lab

+ **Own-network map (L14).** On your machine: `ip -brief addr`, `ip route`, and your resolver from `/etc/resolv.conf` (`nameserver` line) or system settings. Draw the one-page map: interfaces and addresses, your network's prefix, gateway, resolver, and one sentence on whether your IPv4 is private, and what your public address therefore is **not**.
  

> ***Guided lab.***
>
> The map names your gateway and resolver, and correctly labels your address private or public with the range cited.


+ **CIDR worksheet (L14).** Ten prefixes (your instructor's set, or: 192.168.1.20/24, 10.0.7.13/8, 10.0.7.13/16, 172.16.35.128/26, 198.19.0.2/30, 203.0.113.55/25, 192.168.0.0/23, 10.1.2.3/31, 172.31.255.255/12 — is that a network address? — and 127.0.0.1/8). For each: network, broadcast, usable range, count. Predict fully, then verify with a tool (`ipcalc` if present; otherwise a few lines of Go with `net/netip` — `netip.ParsePrefix`, then `Masked()` — print the network address, and the broadcast is that address with every host bit set).
  

> ***Guided lab.***
>
> At least 9 of 10 fully correct by hand before verification; any miss re-derived by hand after seeing the tool's answer, with the error named (mask slip, bit slip, off-by-two).


+ **Same-network judgements.** From Session 3's `access.log`: are `10.0.7.13` and `10.0.7.15` on the same /24? Same /16 as `10.0.14.24`? What prefix makes `10.0.20.12` and `10.0.23.21` neighbours? Answer from the addresses alone, then state what "neighbour" would imply operationally (direct link-layer reachability, no router between).

+ **Hops.** `ping -c 3` your gateway, then a public address; `traceroute` (or `mtr -r -c 10`) to the same public address. Record: where the first big latency step appears, and one `* * *` hop if present, with your interpretation written next to it. (If your environment blocks ICMP entirely, that blocking **is** your observation — record which layer's evidence you therefore lack, and what you would use instead: Session 13's `curl` timings.)

### Practice exercises

+ **(core)** A service must bind "only where the team can reach it" on a machine with addresses 127.0.0.1, 192.168.1.20 and a public 203.0.113.7. For each candidate bind address (127.0.0.1, 192.168.1.20, 0.0.0.0), state who can connect. What does 0.0.0.0 mean as a **bind** address (it is not a routable destination)?
+ **(core)** Your home router gives your laptop 192.168.0.42/24 and your phone 192.168.0.77/24; a neighbour's laptop shows 192.168.1.15/24. Which pairs can talk directly? A friend insists "we're all 192.168, same network" — correct them precisely.
+ **(core)** A cloud firewall rule allows `10.0.0.0/8`. A packet arrives from 172.16.5.4 claiming to be "private, so allowed". Verdict and reasoning. Which single prefix would cover **all three** RFC 1918 ranges, and why is writing it usually wrong anyway?
+ **(stretch)** The /31 case from the worksheet: RFC 3021 makes /31 usable for point-to-point links with **both** addresses assignable. Explain which assumption from this chapter it repeals, and reconcile the usable-host formula.
+ **(stretch)** Your `ip addr` shows a `169.254.x.x` address on an interface that should have DHCP. Narrate the failure that produced it, layer by layer, and the fix order you would attempt.

### Common errors and pitfalls

- **Reading /24 as "the 24 network".** The number is a **bit count**: /24 means 24 network bits, 8 host bits. Carrying the mask table in your head (/24, /25, /26, /30) is a fluency milestone; the worksheet exists to install it.
- **Forgetting the −2.** A /26 has 64 addresses and 62 usable hosts. Sizing a subnet from the raw power of two overprovisions by exactly the network and broadcast addresses — and on a /30, by 100%.
- *Assuming `localhost` is magic.* It is a name in `/etc/hosts` / the resolver configuration, resolving (conventionally) to 127.0.0.1. Session 16 will override names deliberately; a service "down on localhost but up on 127.0.0.1" is a name problem wearing a network costume.
- **Ping-based theology.** ICMP echo is one protocol at one layer, frequently filtered. Ping success proves a path for ICMP; ping failure proves almost nothing about TCP services (misconception 6). Session 18's clinic is built on this.
- **Binding without thinking.** The same program on 127.0.0.1:8080 (private to this machine) and 0.0.0.0:8080 (every interface, including the public one) is two different security postures with identical code. The bind address is a decision; make it on purpose.

### Session summary

Four layers — link, internet, transport, application — each with its own addressing and its own failure modes; encapsulation is how they compose. IPv4 addresses split into network and host at the prefix; private, loopback and link-local ranges have fixed meanings; NAT rewrites identity at the boundary; ports address processes, and a socket is `IP:port`. You can read your own machine's interfaces and routes and compute any small subnet by hand — the literacy every later diagnosis in this course (and your career) silently assumes.


> ***Key points.***
>
> 
> - Layers fail independently; debug layer by layer. MAC → IP → port → name: one addressing scheme per layer.
> - Network = address AND mask; broadcast = host bits all 1; usable = 2^(32−N) − 2.
> - Private: 10/8, 172.16/12, 192.168/16. Loopback 127/8 never leaves the machine. 169.254/16 means address assignment failed.
> - Bind address is a security decision: 127.0.0.1 is private, 0.0.0.0 is everyone.
> 


### Recommended videos

- **Linux Networking Explained: IP, Routes, Sockets, DNS, SSH And Firewalls** — GraphL (≈12 min). https://www.youtube.com/watch?v=PaC9roPmqF4 — Watch the IP addressing and routes sections alongside your own `ip addr` and `ip route` output, pausing to map each of his examples onto your machine's map.
