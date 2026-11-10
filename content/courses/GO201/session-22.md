## Chapter 22 — Cache invalidation, consistency, and Redis failure behaviour

**Objectives.** Invalidate cached data after committed writes; choose key-versioning or deletion strategies; make PostgreSQL-backed reads remain correct when Redis fails.

**Time budget.** About 2 hours: 42 minutes theory and worked examples, 78 minutes lab and practice.

### Theory

#### Invalidation is the hard part — here is the ordering law

Phil Karlton's joke about the two hard things in computer science survives because invalidation really is the hard part of caching. The rule that prevents the classic bug is an **ordering** rule:

**Update PostgreSQL and commit. Only then delete the cache key.**

Both halves matter. Delete **after** commit, because anything cached from a read that raced the uncommitted transaction may hold pre-write data — delete before commit and a concurrent reader can refill the key with the old value **after** your delete, leaving stale data with a fresh TTL. And **delete**, rather than write the new value into the cache, because two racing writers can update the cache in the opposite order to their database commits, leaving the older value on top; deletion has no ordering problem — the next read refills from the truth, whichever write won.

The residual race is worth naming honestly: reader misses, reads the database **just before** a writer commits, writer commits and deletes (nothing there), reader fills with the pre-commit value. The window is small, the consequence is bounded by the TTL (Chapter 21's reason for always having one), and stronger medicine (versioned keys, change-data-capture invalidation) exists for data whose staleness price justifies it. **Versioned keys** — embedding a data version that increments on write — trade the race for orphaned keys that expire naturally; **namespace versioning** does the same for whole groups (the catalogue) at once. Choose per data class, and write the choice down.

For comparison, the neighbours you are **not** choosing as defaults: write-through (cache updated synchronously with the database — consistent-feeling, couples write latency to both systems, still racy in its own ways) and write-behind (cache first, database later — fastest, and a data-loss design; unacceptable for facts). Cache-aside plus delete-after-commit plus TTL is this course's standard because its failure modes are all bounded and explainable.

#### Failing open, on purpose

When Redis is down or slow, a cache-aside read path should **fail open**: log the cache error, go to PostgreSQL, return correct data more slowly. The alternative — failing closed — turns a cache outage into a site outage, which inverts the architecture: the disposable copy became a single point of failure for the system of record's data. Failing open has one hazard to engineer around: a dead cache during peak load means the database suddenly takes **all** reads (the stampede of Chapter 21 at infrastructure scale). Bounded mitigations — short timeouts on cache calls so a sick Redis cannot stall requests, and operational alarms on hit ratio (GO206's signals begin here) — are part of the design, not afterthoughts. Writes during a Redis outage: commit to PostgreSQL, attempt invalidation, and if the delete fails, rely on the TTL bound and record the failure; correctness was never the cache's job.

**Cache warming** (pre-filling hot keys after a restart or deploy) is an operational nicety for known-hot sets; it is never a correctness requirement in this design, and treating it as one is a smell that the database cannot actually serve the load unaided — a capacity fact to face directly.

### Worked example: the stale-price bug, caught by ordering

From Chapter 21's verified program, the update path runs PostgreSQL first, deletes second:

```go
if _, err := pool.Exec(ctx, `UPDATE products SET price=84.99 WHERE sku='KB-01'`); err != nil {
	log.Fatal(err)
}
_ = rdb.Del(ctx, "go201:product:v1:KB-01").Err()
p, how, _ := getProduct(ctx, pool, rdb, "KB-01")
fmt.Println("after price update + invalidate:", p, "via", how)
```

Real output:

```text
after price update + invalidate: {KB-01 Keyboard 84.99} via cache MISS -> DB fill
```

The next read misses (the key was deleted), refills, and serves the **committed** price. In the lab you will run the buggy twin — delete **before** the update commits, with a reader filling in between — and watch a stale 79.99 survive with a fresh TTL. Same components, different order, opposite correctness: that is why this chapter exists.

### Guided lab

1. Introduce the stale-price bug deliberately: invalidate before commit, interleave a reader, and demonstrate the wrong price persisting. Capture the interleaving as a numbered timeline.
2. Fix the ordering to delete-after-commit for price and for stock-affecting product updates; re-run the identical interleaving and show the correct result.
3. Implement versioned keys for the featured-products list (namespace version bump on any product write) and compare its behaviour with per-key deletion under the same writes.
4. Stop Redis entirely. Run the catalogue read workload and an order placement. Record behaviour, latency change, and what your code logged. Restart Redis and observe recovery (cold cache, fill behaviour).


> ***Guided lab.***
>
> Expected checkpoint: you have produced the stale-cache bug on demand, fixed it by ordering alone, and your outage evidence shows correct reads and successful orders with Redis stopped.


### Practice exercises

1. **(Core)** Write the timeline of the residual race (fill racing commit) for a price change, mark the exact step ordering that creates it, and state what bounds its damage.
2. **(Core)** Choose invalidation strategies for: product detail, featured list, a category tree, search results. Delete, version, TTL-only — defend each.
3. **(Core)** A write commits but the invalidation delete fails (Redis briefly down). State what readers see, for how long, and what your system records for operators.
4. **(Stretch)** Argue for and against write-through for the product catalogue in this capstone. Conclude with the condition under which you would switch.

### Deep dive: invalidation beyond one service

This course's capstone has one writer, which keeps invalidation tractable. The design note should still record how the scheme bends when writers multiply, because GO204's services are coming. With several services able to change product data, "delete after commit" survives — but **who** deletes becomes a coordination question: the writing service deletes, and every other service's cached copies are the same shared Redis keys, so the deletion still works, provided all services share the key convention and the cache. The failure mode to design against is the private cache: the moment one service caches in its own process memory, no other service's delete can reach it, and its staleness bound becomes its TTL alone. That is sometimes an accepted trade for ultra-hot, low-consequence data — made explicitly, with the TTL as the whole story.

Versioned namespaces scale the other dimension: when a change affects an unbounded set of keys (a category restructure touching every product in it), enumerating keys to delete is fragile, while bumping the namespace version invalidates the universe in one write and lets the old universe expire. The costs are a cold cache after each bump and orphan memory until expiry — which is why bumps are for rare, broad events and per-key deletes for the daily grain of single-product writes. Recording which events use which mechanism, in the design note, is the difference between a caching layer and a caching habit.

### Extended lab: the failure drill, scored

Run Chapter 22's failure matrix as a drill against the assembled layer, and score the system's behaviour rather than your intentions. (1) Stop Redis entirely mid-exercise: catalogue reads continue from PostgreSQL, placement is unaffected, and nothing in the logs claims a cache hit occurred. (2) Corrupt one cached value in place (write malformed bytes under a product key): the next read must treat it as a miss — delete, refill, serve correctly — and the corruption must be visible in a counter or a log line, not silently absorbed forever. (3) Commit a price change while a second process holds a just-filled stale copy: walk the race from Chapter 22's timeline against your actual code and state whether your fill path can resurrect the stale value after the invalidation delete; if it can, name the mechanism you would add and the chapter that owns it. (4) Restart Redis empty (a cold cache) during a burst of reads and record the fill multiplier against Chapter 21's stampede notes.

**Checkpoint:** four scored behaviours with evidence, and no score resting on "it should" — each row was observed or is marked, in the lab note, as unobserved.

### Common errors and pitfalls

- **Invalidating before commit.** The canonical bug of this chapter — it manufactures stale data with a fresh TTL, the worst of both worlds.
- **Updating the cache value on write instead of deleting.** Two racing writers invert the cache order while the database order stands. Delete; let reads refill.
- **Failing closed on cache errors.** A cache outage must cost latency, never correctness or availability of reads.

### Session summary

You can order invalidation correctly (commit, then delete), explain and bound the residual race, choose deletion versus versioning per data class, and keep the system correct and available through a total Redis outage. The caching layer is now trustworthy enough to bolt onto the capstone — which is the remaining work of the course.


> ***Key points.***
>
> 
> - Commit first, delete second, never write-through by default.
> - Delete beats update-in-place: deletion has no ordering race.
> - Fail open to PostgreSQL; the TTL bounds every invalidation miss.
> 


### Recommended videos

- **System Design Part 3: Caching Layer** — Preparing for the AI Era series — approx 11:00 — https://www.youtube.com/watch?v=yf1VvSXUANI — The invalidation race condition at 5:14 and "delete the key on write" at 4:57 are this chapter in miniature.
