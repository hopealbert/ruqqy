## Chapter 16 — DNS in depth

### Objectives and time budget

**Session 16 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L16.**

By the end of this session you can:

- explain the DNS hierarchy — root, TLD, authoritative — and delegation, and walk a resolution from stub resolver to authoritative answer;
- distinguish recursive from iterative resolution and name the caches on the path (browser, OS, resolver) with their TTL behaviour;
- read `dig` output completely: header status, flags, question/answer/authority sections, TTLs, and the answering server;
- use the working record types — A, AAAA, CNAME, MX, TXT, NS, SOA — and chase a CNAME chain;
- explain why "DNS propagation" is a myth (misconception 7): there is only cached data expiring on TTLs;
- use `/etc/hosts` as a local override and predict which tools honour it (`getent`, browsers, your Go programs) and which bypass it (`dig`);
- recognise the failure shapes: NXDOMAIN, SERVFAIL, stale answers, and the wrong-answer-that-isn't (a resolver that synthesises or filters).

**Deliverable:** `dns-drills.md` — drill answers with real `dig` excerpts, plus a resolution-chain diagram for one real domain drawn from `+trace` output.

### Theory

#### A separate system for names

IP addresses locate machines; humans and configurations need **names** that can move between addresses without every client changing. DNS is the distributed database that maps names to records. It is a **system**, with its own servers, caches and failure modes — which is why "the server is down" and "the name does not resolve" are different incidents with different owners (Session 18 runs on this).

The namespace is a tree. Reading right to left: the **root** (`.`) delegates top-level domains (`com`, `org`, `uk`…) to **TLD servers**, which delegate registered domains (`example.com`) to their **authoritative servers**, which hold the actual records. **Delegation** means each level only knows the next level down — the root cannot answer for `example.com`; it can only say who can.

#### Resolution, step by step

Your application asks the OS **stub resolver** (configuration: `/etc/resolv.conf` on Linux) for `api.example.com`. The stub asks a **recursive resolver** (your ISP's, your company's, or a public one such as 1.1.1.1 or 8.8.8.8) to do the whole job. The recursive resolver, on a cold cache, performs **iterative** resolution: ask a root server (referred to TLD), ask the TLD (referred to authoritative), ask the authoritative (answer). It then caches every level according to TTLs and returns the final answer. Subsequent queries — from you or anyone else sharing that resolver — are answered from cache until expiry. Four caches commonly sit on a request's path: the browser's, the application's/OS's, the recursive resolver's, and sometimes an additional forwarder. Every one of them is a place where an old answer can legitimately persist.

#### Records: the working set


| `A` / `AAAA` | The address records: name → IPv4 / IPv6. The end of most chains. |
| --- | --- |
| `CNAME` | An alias: this name **is** that name — restart resolution at the target. Cannot coexist with other records at the same name, and cannot be a zone's apex (the video's "CNAME trap"). |
| `MX` | Mail exchangers for the domain, with priorities. The classic non-web use, and a good dig drill. |
| `TXT` | Arbitrary text, conscripted for verification and policy: domain-ownership proofs, SPF/DKIM email authentication. You will publish these the first time you set up email for a service. |
| `NS` | The authoritative servers for a zone — delegation itself, as records. |
| `SOA` | Start of authority: the zone's primary server, serial number and timers. The record `dig` shows when a name does **not** exist. |


#### TTL and the propagation myth

Every record carries a **time to live** in seconds: how long caches may keep it. Change a record and the **authoritative** data changes instantly — but every cache that holds the old answer keeps serving it until its copy's TTL runs out. There is no push, no invalidation protocol, no propagation: **"DNS propagation" is caches expiring on their own clocks** (misconception 7, killed by Session 16's video in these terms). Operational corollaries: lower the TTL **a day before** a planned migration (so the pre-change cache lifetime is short), expect changeover to take up to the **old** TTL, and when a user reports "it works for me but not for them", suspect different caches before suspecting lies.

#### Failure shapes and local overrides

- **NXDOMAIN** — the name does not exist (an authoritative fact, itself cacheable). Typos and decommissioned services live here.
- **SERVFAIL** — the resolver could not get a valid answer (broken delegation, DNSSEC validation failure, upstream timeout). A resolver-side "I failed", distinct from "it doesn't exist".
- **Stale answers** — not an error at all: correct behaviour of a cache within TTL, indistinguishable from the outside from "the change didn't take".
- **Filtered/synthesised answers** — some resolvers (corporate, ISP, and sandboxed environments like this pack's build machine, below) deliberately answer with substitute addresses for policy or testing. The tell: answers that contradict the authoritative data — which is why drills compare resolvers and query authoritatively.

`/etc/hosts` sits **before** DNS in the system lookup order (the NSS files-then-DNS sequence): an entry there wins for every application using the system resolver — browsers, `curl`, your Go programs — while `dig`, which speaks DNS directly to a server, ignores it completely. That asymmetry is a feature for testing (pin a name to a staging server) and a classic confusion ("dig says one thing, the browser does another — both are telling the truth about different systems").

### Worked examples

#### Worked example 16.1 — Anatomy of a dig answer

Captured live on this pack's build machine. The name queried is `localhost`, chosen because the answer exposes this resolver's nature:

```
$ dig localhost
;; ->>HEADER<<- opcode: QUERY, status: NOERROR, id: 13126
;; flags: qr aa rd ra; QUERY: 1, ANSWER: 1, AUTHORITY: 0, ADDITIONAL: 0

;; QUESTION SECTION:
;localhost.			IN	A

;; ANSWER SECTION:
localhost.		15	IN	A	198.18.163.162

;; Query time: 14 msec
;; SERVER: 198.19.0.1#53(198.19.0.1) (UDP)
```

Read every part. Status `NOERROR` — a successful answer. Flags: `qr` (this is a response), `aa` (the server claims authority), `rd ra` (recursion desired/available). The answer row is five fields: name, **TTL (15 seconds — remarkably short)**, class `IN`, type `A`, value `198.18.163.162`. And the server line: the answer came from resolver `198.19.0.1` over UDP port 53 (DNS's transport — Session 15's minimal protocol at work; large answers fall back to TCP).

Now the detective work: `198.18.163.162` is in `198.18.0.0/15` — the benchmarking range, not loopback. This environment's resolver **synthesises** answers (it is an instrumented sandbox); on your machine, `dig localhost` typically returns `127.0.0.1`, often from a local stub. The transferable skill is not the value — it is noticing that the value contradicts expectation and **having a next question**: what does the authoritative path say, what does a second resolver say, what does the **system** resolver say?

#### Worked example 16.2 — Two resolvers, two systems

```
$ grep localhost /etc/hosts
127.0.0.1 localhost
::1 localhost ip6-localhost ip6-loopback
$ getent hosts localhost
::1             localhost ip6-localhost ip6-loopback
$ dig +short example.com
198.18.163.159
```

`getent` asks the **system** (NSS): `/etc/hosts` wins, and `localhost` is loopback, IPv6 first on this machine. `dig` asks **DNS only**: it never saw `/etc/hosts`, and this resolver's synthesised `198.18…` addresses appear for public names too (your machine will show the real current addresses for `example.com` — a small set of A records with a TTL in the hundreds or thousands). Hold the contrast firmly: *applications resolve through the system; `dig` interrogates DNS.* Debugging uses each for what it is.

#### Worked example 16.3 — What public answers look like (expected pattern)

On an ordinary connection, the drills produce this shape (values rotate and TTLs count down — the **shape** is the expected result):

```
$ dig example.com A +noall +answer
example.com.		3600	IN	A	93.184.215.14      (address set varies)
$ dig example.com MX +short
0 .
$ dig google.com MX +short
10 smtp.google.com.
$ dig -x 1.1.1.1 +short
one.one.one.one.
```

And the TTL countdown, the propagation myth made visible: run `dig some-name` twice, a minute apart, against the same resolver — the second answer's TTL is roughly 60 less, because you are watching a **cached copy age**, not data travelling. If the TTL resets instead, a different cache answered. `dig +trace example.com` performs the iterative walk itself (root → TLD → authoritative), bypassing your resolver's cache — its output is the direct evidence for your deliverable's resolution-chain diagram, one referral per block, ending at the authoritative answer. (The pack's build sandbox cannot reach public resolvers directly, so `+trace` is specified here as the learner-machine pattern; every other output in this chapter was captured live.)

### Guided lab

+ **Drill set (L16).** For a domain you use daily: A, AAAA, MX, TXT, NS records; the SOA of its zone; a reverse lookup (`dig -x`) of one of its addresses. Record each with the answering server and TTL in `dns-drills.md`.
  

> ***Guided lab.***
>
> Each drill names its source: which server answered, from cache or authority (how do you know?), and the TTL you observed.


+ **TTL watch.** Pick a name with a TTL under 600. Query it every minute for five minutes against your default resolver; tabulate TTLs. Then query a public resolver (`dig @1.1.1.1`) and explain any difference in the numbers you see.

+ **CNAME chase.** Find a name that is an alias (many `www` names are). Follow the chain with repeated `dig +noall +answer` until an A/AAAA record ends it; diagram the chain. Note the TTLs — they may differ per link, and the **effective** freshness of the answer is the minimum.

+ **The override experiment.** Add a line to `/etc/hosts` mapping a test name (e.g. `fieldkit.local`) to 127.0.0.1 (on locked-down machines, use the equivalent local-DNS facility or your instructor's provided override, and note the substitution). Then demonstrate the split personality: `getent hosts fieldkit.local` resolves it; `curl http://fieldkit.local:18080/hello` reaches the local server; `dig fieldkit.local` still reports NXDOMAIN (or your resolver's version of not-found). Record all three verdicts — this is Session 18 fault #1, rehearsed.
  

> ***Guided lab.***
>
> dns-drills.md contains the chain diagram from +trace (or from your resolver's authority sections, labelled as such), the TTL table, the CNAME chain, and the three-verdict override experiment.


### Practice exercises

+ **(core)** A migration runbook says "update DNS and wait for propagation". Rewrite the instruction correctly: what actually has to happen before every user sees the new address, and how the TTL should have been managed in the preceding 24 hours.
+ **(core)** `dig` returns SERVFAIL for a domain that worked an hour ago, while its website still loads for you. Explain both halves — the failure's location and your continued success — using the four caches.
+ **(core)** A colleague adds a CNAME at a zone apex and the provider refuses. Explain why, from what an apex must also hold (which record types live there by definition?).
+ **(stretch)** DNS over UDP has a size comfort zone; what happens when an answer is too big (name the flag in dig output that announces it), and what does the client do next? Connect to Session 15 in your answer.
+ **(stretch)** Your resolver's answer for a name differs from the authoritative answer **after** TTL expiry on both. List the remaining explanations (there are at least three, including deliberate filtering and a split-horizon setup) and an experiment to distinguish each.

### Common errors and pitfalls

- **"DNS is down" as a first conclusion.** Most name failures are one record, one zone, one cache or one typo. The drills exist so your second sentence is a specific claim: which name, which resolver, which status.
- **Testing with the browser when you mean DNS (and vice versa).** The browser uses the system resolver and its own cache and may use DNS-over-HTTPS, bypassing even that. `dig` for DNS truth, `getent` for system truth, the browser for user truth — three different witnesses; say which you asked.
- **Flushing one cache and declaring victory.** Browser, OS, resolver and forwarder caches age independently. "It works after I flushed" identifies **a** stale cache, not **the** stale cache.
- **Editing the wrong zone / a subdomain's shadow.** A record added at the registrar but the zone is delegated elsewhere (check NS), or a wildcard record masking your new entry's absence. `dig NS` and querying the authoritative server directly (`dig @<ns> name`) end the argument.
- **Long TTLs as a default.** A 86400 TTL is a day-long commitment to every answer. Set TTLs by change frequency: low for service endpoints you may move, higher for stable infrastructure.

### Session summary

DNS is a delegated, cached, distributed database: root → TLD → authoritative, walked iteratively by recursive resolvers and cached at up to four layers, each copy ageing on its record's TTL. There is no propagation — only expiry. Records are typed (A/AAAA end chains; CNAME aliases; MX/TXT/NS/SOA run the system itself), failures have distinct statuses with distinct owners, and `/etc/hosts` plus the system resolver form a second, separate name system that applications actually use — while `dig` speaks only to DNS. Next session adds encryption and identity to the connection this name system points at.


> ***Key points.***
>
> 
> - Delegation: each level knows only the next. Authoritative servers hold truth; caches hold ageing copies.
> - TTL is the only control. Lower it **before** planned changes; "propagation" = caches expiring.
> - NXDOMAIN = doesn't exist. SERVFAIL = resolver failed. Stale = cache within TTL, working as designed.
> - `dig` interrogates DNS; `getent` shows the system's answer (hosts file first). Applications follow the system.
> 


### Recommended videos

- **How DNS Really Works: Resolvers, TTL, CNAME Traps and Failover** — SystemDesignHub (≈13 min). https://www.youtube.com/watch?v=EfI0y_VGP-4 — Watch 0:49–4:51 (the resolution chain, the four cache layers, and why TTL is the only control you have) before the dig drills, and the CNAME-at-apex trap at 4:51 against Exercise 3.
