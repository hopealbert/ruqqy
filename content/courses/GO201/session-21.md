## Chapter 21 — Cache-aside reads, TTLs, and stampede awareness

**Objectives.** Implement the cache-aside pattern correctly; choose TTLs based on staleness tolerance and data volatility; recognise cache stampede and negative-result risks.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### The cache-aside flow, step by step

Cache-aside (also called lazy loading) puts the application in charge:

1. Read the cache. Hit: return the copy.
2. Miss: read PostgreSQL (the truth).
3. Store the result in the cache with a TTL.
4. Return the result.

Writes do not touch the cache on the read path's behalf — they update PostgreSQL and **invalidate** (Chapter 22's subject, with its ordering law). The pattern's virtues are its honesty: only data actually requested gets cached, a dead cache degrades to "every read goes to the database" rather than to wrong answers, and each step is visible in your own code. Its costs are equally visible: the first reader after expiry pays full database cost (the stampede seed), and a miss-then-fill sequence can interleave with a write — the race Chapter 22 dissects.

#### TTL is a consistency bound, chosen per data class

A TTL is not a guess at freshness; it is a **bound you are willing to defend**: "a product description may be stale for at most five minutes; a price, at most sixty seconds; a stock display, at most a few seconds — and stock **truth** is never served from cache at all" (Chapter 17 owns stock correctness; the cached number is display data). Choose from the business consequence of staleness and the data's volatility, write the choice in a TTL decision table (a deliverable of this session), and add **jitter** — a small random spread on TTLs — so that keys created together do not expire together and stampede in chorus.

Detail versus list caching differ: a product detail is one key per product, invalidated per write; a featured-products list is one key for a computed set — cheaper to serve, blunter to invalidate, and usually given a short TTL and no per-item invalidation pretence. **Negative caching** — remembering "this SKU does not exist" briefly — absorbs repeated lookups for junk identifiers, and is an abuse magnet if the TTL is long or the key space unbounded; if you use it, use it briefly and knowingly.

#### Stampede: the expiry thundering herd

A hot key expires at a busy moment; a hundred concurrent readers all miss, all query the database, all fill. Defences in ascending complexity: jitter (prevents synchronised expiry), short lock or request coalescing (one reader fills, the rest wait briefly or serve slightly stale), and probabilistic early refresh. This course's rule: measure first. The lab counts database fills under a burst so you can see whether your workload has a stampede worth engineering against — complexity added before measurement is just weight.

### Worked example: cache-aside, executed end to end

The verified implementation (abridged only in its setup lines — the flow is complete):

```go
var dbFills int

func getProduct(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client, sku string) (Product, string, error) {
	key := "go201:product:v1:" + sku
	cached, err := rdb.Get(ctx, key).Result()
	if err == nil {
		var p Product
		if json.Unmarshal([]byte(cached), &p) == nil {
			return p, "cache HIT", nil
		}
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		fmt.Println("redis error (fail-open to DB):", err)
	}
	dbFills++
	var p Product
	err = pool.QueryRow(ctx, `SELECT sku, name, price::text FROM products WHERE sku=$1`, sku).Scan(&p.SKU, &p.Name, &p.Price)
	if err != nil {
		return Product{}, "", err
	}
	b, _ := json.Marshal(p)
	_ = rdb.Set(ctx, key, b, 60*time.Second).Err()
	return p, "cache MISS -> DB fill", nil
}
```

Called three times for the same product after deleting the key, then exercised across a committed price update with invalidation (Chapter 22's flow, previewed), it produced:

```text
call 1: {SKU:KB-01 Name:Keyboard Price:79.99} via cache MISS -> DB fill err=<nil>
call 2: {SKU:KB-01 Name:Keyboard Price:79.99} via cache HIT err=<nil>
call 3: {SKU:KB-01 Name:Keyboard Price:79.99} via cache HIT err=<nil>
ttl seconds (approx): 60 db fills: 1
after price update + invalidate: {KB-01 Keyboard 84.99} via cache MISS -> DB fill
```

Three reads, one database fill — and note the fail-open branch in the code: a Redis error that is **not** a miss is reported and the read continues to PostgreSQL. Chapter 22 turns that branch into policy.

### Guided lab

1. Implement cache-aside for product detail and a bounded featured-products list in the capstone data layer, with the course key convention and explicit TTLs.
2. Instrument: count fills and hits in the lab harness; run a fixed read workload and report the hit ratio before tuning anything.
3. Expire a popular key and fire concurrent reads at it; count fills during the burst. Add jitter to TTLs and re-run; report what changed and what did not.
4. Write the TTL decision table: product price, description, stock display, featured list — TTL, staleness consequence, justification.


> ***Guided lab.***
>
> Expected checkpoint: your counters prove the fill count for repeated reads is one per TTL window, your stampede burst is measured (with or without a problem found), and the TTL table defends every number it contains.


### Practice exercises

1. **(Core)** Choose TTLs for: price, description, stock display, featured list, a "does this SKU exist" negative entry. Defend each against the staleness-consequence test.
2. **(Core)** Trace a cache-aside read during a Redis outage, step by step, stating the user-visible result at each step. (This is the outline's E16.)
3. **(Core)** A featured list is cached for an hour; a product's price changes. Describe exactly what shoppers see, for how long, and which of Chapter 22's tools fixes or bounds it.
4. **(Stretch)** Design versioned keys for a catalogue whose payload shape changes during a deployment: old and new code run simultaneously for ten minutes. What do readers on each version see, and when do the orphans die? (The outline's E20.)

### Deep dive: hit ratio is a means, not a target

Once counters exist, someone will propose optimising the hit ratio. Resist the framing: a high hit ratio is valuable only insofar as it removes database load or latency that mattered. Caching a rarely-read product to push the ratio up costs memory and invalidation surface for nothing; deliberately **not** caching long-tail items — letting them miss every time — is a legitimate, often superior design, because the database handles them cheaply and the cache stays dense with what is hot. The metric that disciplines the conversation is database fills per second (and the latency of the underlying reads), with hit ratio as its explanatory companion, never its replacement.

Stampede protection follows the same economics. The lab's burst measurement tells you the fill multiplier when a hot key expires: if fifty concurrent readers produce fifty fills of a two-millisecond query, the event is a rounding error and jitter is all the engineering it deserves. If the fill query is a 400-millisecond report-shaped monster, the conversation changes — but the first fix is to ask why a 400-millisecond query is being cache-filled per request at all, which usually ends at precomputation or a shorter, cheaper cached shape rather than at lock-based coalescing. Complexity in caching should always be the **last** explanation tried, because every mechanism added here is a mechanism that can fail in Chapter 22's territory.

### Extended lab: expiry is a policy, not a number

The worked example uses one TTL for everything. Interrogate that choice with the running system. (1) Instrument the demonstration to report, per product, reads per minute and fills — on the seed data the numbers are toys, but the **shape** of the report is the deliverable. (2) Set per-class TTLs: hot catalogue entries longer, a deliberately volatile entry (a flash-sale price placeholder you create) much shorter, and state the staleness bound each class now carries in the design-note format: "a price change is visible within N seconds on this path, without invalidation". (3) Add TTL jitter by deriving each key's expiry from a base plus a small deterministic spread, and explain — in writing, before running — what changes at the next mass expiry. Run the burst measurement again and compare fill counts. (4) Remove the jitter and state the condition under which you would also remove the per-class TTLs (simplicity is a feature; every policy is a liability until its measurement justifies it).

**Checkpoint:** a TTL policy table (class, TTL, jitter, staleness bound, invalidation path) whose every row names the observation that would change it.

### Common errors and pitfalls

- **Caching without a TTL "because we invalidate on write".** Invalidation has races (next chapter); the TTL is the bound that catches everything invalidation misses. Every key gets one.
- **One TTL for everything.** A price and a product description have different staleness prices. Per-class TTLs, in a written table.
- **Synchronised expiry.** Keys created by the same deploy or the same warm-up expire together. Jitter is two lines of code; add it when the burst measurement says it matters.

### Session summary

You can implement cache-aside with correct miss/hit/fill behaviour, choose TTLs as defended consistency bounds per data class, and measure — rather than imagine — stampede pressure on a hot key. The remaining caching problem is the write side, and it is next.


> ***Key points.***
>
> 
> - Hit: return the copy. Miss: read the truth, fill with a TTL, return. That is the whole pattern — everything else is refinement.
> - TTL is a staleness bound you can defend per data class, not a magic constant.
> - Count fills before engineering against stampedes.
> 


### Recommended videos

- **System Design Part 3: Caching Layer** — Preparing for the AI Era series — approx 11:00 — https://www.youtube.com/watch?v=yf1VvSXUANI — Cache-aside at 1:51, the TTL-as-shield segment at 5:46, and the stampede drill at 7:14 map directly onto this chapter's lab.
