## Chapter 20 — Redis fundamentals and the role of a cache

**Objectives.** Explain Redis's role as an in-memory data store used here for caching; manipulate core data types; connect from Go without treating Redis as the source of truth.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### What Redis is in this architecture

Redis is a networked, in-memory data store: it keeps working data in RAM, answers in well under a millisecond, and speaks a simple command protocol (`SET`, `GET`, `DEL`, `EXPIRE`, hundreds more). It offers rich types — strings, hashes, lists, sets, sorted sets — plus expiration per key and optional persistence (snapshots or an append-only log) for restart convenience.

In **this** architecture its job is exactly one word: **cache**. The outline's misconception list states it flatly — "Redis can be the real database because it is fast" is false here. PostgreSQL is the system of record; every fact that matters lives there first. Redis holds **copies** of hot, expensively-computed or frequently-read data, and the design rule for the next three chapters is: the system must stay **correct** if every Redis key disappears this second. It may get slower. It may not get wronger. Persistence options exist so a restart does not cold-start the cache — they do not promote Redis to authority, and GO204/GO205 will meet systems that use Redis differently with their own justifications.

#### Keys are a design surface

A cache key is a name in a shared namespace, and it deserves the same care as a table name: this course's convention is `<system>:<entity>:<version>:<identifier>` — for example `shop:product:v1:KB-01`. The version segment is cheap insurance: when the payload shape changes during a deployment, bump the version and the old entries become unreachable orphans that expire on their own, instead of poison that new code misreads (Chapter 22 returns to this). Payloads are serialised values — in this course, JSON of the same shape the API returns, so a cache hit and a database fill produce indistinguishable results.

#### Expiration and eviction, conceptually

Every cached entry should carry a TTL (time-to-live): a promise about how stale this copy is allowed to become. When memory fills, Redis evicts according to a configured policy (least-recently-used approximations are typical) — eviction is a performance event, never a correctness event, **because** the database still holds the truth. That sentence is the entire safety argument of the caching layer, and Chapters 21 and 22 are its engineering consequences.

The Go client is `go-redis` (`github.com/redis/go-redis/v9`): a `redis.Client` over a connection pool, context-first methods, and one famous sentinel — `redis.Nil`, returned by `Get` when the key does not exist. A missing key is an **expected outcome** (a cache miss), not an error to log; Chapter 21 builds its whole flow on distinguishing `redis.Nil` from a real failure.

### Worked example: the command line, verified

Executed against a real Redis for this pack:

```text
SET go201:product:v1:TEST-01 {"sku":"TEST-01","name":"Demo","price":"12.50"} EX 30   ->  OK
GET go201:product:v1:TEST-01   ->  {"sku":"TEST-01","name":"Demo","price":"12.50"}
TTL go201:product:v1:TEST-01   ->  30
TYPE go201:product:v1:TEST-01  ->  string
DEL go201:product:v1:TEST-01   ->  1
GET go201:product:v1:TEST-01   ->  (nil)
```

Read it as the cache's whole lifecycle in six lines: store with a 30-second expiry, read back byte-identical JSON, inspect the remaining lifetime, confirm the type, delete explicitly (the return is the number of keys removed), and observe the miss as an empty reply. The same six operations from Go are the lab's client prototype — `Set` with a TTL, `Get` distinguishing hit from `redis.Nil`, `TTL` for observability, `Del` for invalidation.

### Guided lab

1. With `redis-cli`, store product-shaped JSON for three seeded products under the course key convention; inspect types and TTLs; let one expire naturally and observe the miss.
2. Store the same product as a hash (`HSET`) and as a JSON string; write down which representation serves "whole product, read at once" better and which serves "update one field", and why this course standardises on JSON strings for cache-aside payloads.
3. Implement the Go prototype: set, get (hit and miss), expire, delete — with contexts — and print each outcome distinctly.
4. Write the "never only in Redis" list for the capstone: name every data class in the system and mark which may exist solely as cache copies (the answer for facts is: none).


> ***Guided lab.***
>
> Expected checkpoint: you can drive the full key lifecycle from both the CLI and Go, state the key convention and payload rule from memory, and your never-only-in-Redis list covers orders, stock and payments without hesitation.


### Practice exercises

1. **(Core)** Design keys for: a product detail, the featured-products list, a customer's recent-orders summary. Justify the version segment in each.
2. **(Core)** Explain why eviction under memory pressure is acceptable in this architecture and would not be if Redis held sessions (GO202's different, deliberate choice) or order facts.
3. **(Core)** A `Get` returns an error that is not `redis.Nil`. List two plausible causes and the correct application behaviour for each, given the fail-open rule of Chapter 22 (preview: the database must serve).
4. **(Stretch)** Compare storing a product as JSON string versus hash for a payload that gains a new field next release. Which representation degrades more gracefully, and what role does the key version play?

### Second worked example: one key's whole life at the CLI

Before any Go code, the guided lab walks a single cache entry through its lifecycle with `redis-cli`. The transcript, captured live:

```text
SET product:TEST-01 '{"sku":"TEST-01","name":"Demo","price":"12.50"}' EX 30
OK
GET product:TEST-01
{"sku":"TEST-01","name":"Demo","price":"12.50"}
TTL product:TEST-01
30
TYPE product:TEST-01
string
DEL product:TEST-01
1
GET product:TEST-01
(nil)
```

Five observations carry the chapter. The `SET` replies `OK` — the write is acknowledged, nothing more is promised. The expiry is attached to the write itself (`EX 30`), so no code path can create this key without its bound — the shape Chapter 22 will insist on. `TTL` answers in whole seconds (30, counting down), the operational way to verify expiry behaviour without waiting for it. `TYPE` reports `string` because the JSON document is stored **as** a string — Redis has not parsed it and cannot query inside it; the structure exists only in your application's reading of the bytes, a fact worth pausing on. And `DEL` returns the count of keys actually removed (1), after which `GET` returns the nil reply — the CLI renders the same absence your Go code will meet as `redis.Nil` in Chapter 21. Every cache behaviour in the next two chapters is one of these five replies, composed.

### Deep dive: memory, eviction and the shape of a cache bill

Redis stores everything in memory, which makes its capacity question arithmetic rather than mystery: the working set is keys multiplied by average value size, plus per-key overhead that is easy to underestimate for very small values. A cache of tiny strings can spend more bytes on bookkeeping than on payload — one reason the course caches whole product JSON (a few hundred bytes, read in one round trip) rather than scattering fields across dozens of micro-keys. When memory pressure arrives, the eviction policy decides what is sacrificed: policies that sample recently-used keys preserve the hot set that makes a cache worth having, while a no-eviction configuration converts memory pressure into write errors — the worst failure mode for a component whose entire job is to be disposable. The correct production posture for this architecture is: a memory ceiling set deliberately, an LRU-family eviction policy, and an alarm on evicted-keys counters, because a rising eviction rate is the earliest sign the working set outgrew the cache — a capacity observation for GO206, made possible by the counters this chapter's tooling exposes.

Persistence deserves its final sentence here: enabling snapshots or an append log for the capstone's cache is a warm-start convenience for deploys, nothing more. The moment a design **needs** the cache to survive a restart in order to be correct, it has stopped being a cache — and that design belongs to a different chapter of a different course.

### Extended lab: data structures with a job to do

Each Redis structure earns its place with a capstone-shaped job. (1) **Hash:** store one product as a hash of fields; update only its price with a field write; read the whole product back in one command — and state the trade against the Chapter 21 JSON string (partial updates and field reads versus one atomic blob). (2) **Sorted set:** build a "top sellers" board from the order items, scores as units sold; read the top three with scores; add a new sale and watch the ranking move. (3) **Set:** collect the distinct customer IDs who ordered today; intersect with yesterday's set to find repeat buyers — the same question Chapter 6 answered in SQL, answered here in memory, with a sentence on when each home is right. (4) **Expiry on structure:** give the board a TTL and state the product decision that expiry encodes (a daily board that dies at midnight is a policy, not a bug).

**Checkpoint:** four structures, four jobs, and one written paragraph on why the cache layer still standardises on strings for product payloads despite the hash's charms.

### Common errors and pitfalls

- **Treating a miss as an error.** `redis.Nil` is the cache working as designed; logging it as an error trains everyone to ignore real errors.
- **Keys without a convention.** Ad hoc keys cannot be invalidated systematically (Chapter 22) or versioned safely. The convention is decided once, here.
- **Caching first, asking what the database says later.** Cache entries are derived data. The write path always starts at PostgreSQL (Chapters 21–22 make this an ordering law).

### Session summary

You can operate Redis's core string lifecycle from the CLI and from Go, apply the course's key and payload conventions, and state the architectural rule that makes caching safe: PostgreSQL is the truth, Redis is a disposable copy with a TTL, and correctness must survive the cache vanishing.


> ***Key points.***
>
> 
> - Cache is a copy with an expiry date, never the record.
> - Keys are namespaced and versioned: `system:entity:version:id`.
> - A miss is an outcome (`redis.Nil`), not an error.
> 


### Recommended videos

- **System Design Part 3: Caching Layer** — Preparing for the AI Era series — approx 11:00 — https://www.youtube.com/watch?v=yf1VvSXUANI — The hit/miss framing at 0:54 and "a cache is a copy, not the truth" argument underpin this whole week; the stampede segment (7:14) previews Chapter 21.
