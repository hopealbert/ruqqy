## Chapter 12 — Adapters II: cache, fakes, and the contract suite

**Objectives.** Put the GO201 Redis cache behind a port; write a stateful in-memory fake adapter; prove two adapters interchangeable with one shared test suite.

**Time budget.** About 2 hours: 35 minutes theory, 85 minutes hands-on. **Weekly checkpoint quiz 2** closes the session.

### Theory: replaceable is a test result, not a hope

Every port promises replaceability. Until something has actually been replaced — or at least proven replaceable — that promise is marketing. This chapter builds the proof mechanism, and along the way settles three questions the course has been circling: which small capabilities deserve ports of their own, whether test doubles should be fakes or mocks, and how a decorator lets a cross-cutting concern (caching) compose with a port instead of polluting it.

**The small testability ports.** Cache, clock and ID generation share a profile: one production implementation, but a **second consumer already exists** — the test suite. Chapter 9's earning case (b) is exactly this. Tests need deterministic IDs (`SeqIDs`: ord-1, ord-2, …), frozen clocks, and a cache that behaves like the real one without a server. These ports are small (the `Cache` port has three methods) and their fakes are honest implementations, not scripts.

**Fakes beat mocks for repository-shaped ports.** A **mock** encodes expectations about calls: "expect `Save` once, then `ByID`". Such tests verify that the code does what the code does — they break when the implementation improves, and pass while behaviour rots. A **fake** is a stateful, working implementation kept in memory: it stores orders, returns them, honours the contract. Tests against a fake verify **behaviour** ("place an order, then the stock has fallen"), and survive refactors of the code under test. Expectation-based mocks retain one legitimate use — verifying an interaction with a system you cannot fake, such as "exactly one email was sent" — and Chapter 19's strategy assigns them precisely that niche. For stores and caches: fakes.

**The contract suite is the mechanism.** A contract suite is a single set of behaviour tests, written once against the port, executed against **every** implementation. It is the difference between "both adapters have tests" (which proves each does **something**) and "both adapters pass the same tests" (which proves they are interchangeable for the behaviours that matter). When the suite passes against the in-memory fake in milliseconds and against the real Redis/PostgreSQL under Compose, the port's promise is discharged: a third implementation now has a specification to meet, and a swap has a safety net.

**Decorators compose at the port.** Caching product reads is implemented as a `ProductCache` that itself satisfies `ProductStore` and wraps another `ProductStore`: cache-aside on read, invalidate on write. The use case cannot tell it is there; the composition root decides whether it is (Chapter 11 showed `GetProduct` receiving the decorated store while order placement bypasses it). Cross-cutting concerns become ordinary types at the boundary, instead of branches inside business code.

### Worked example: the Cache contract suite, against both adapters

The suite (in `adapters/cachecontract`), written once against the `app.Cache` port:

```go
// Run executes the contract against a fresh cache from newCache.
func Run(t *testing.T, newCache func(t *testing.T) app.Cache) {
	t.Helper()
	ctx := context.Background()

	t.Run("miss returns not-found, not an error", func(t *testing.T) {
		c := newCache(t)
		_, found, err := c.Get(ctx, "absent")
		if err != nil || found {
			t.Fatalf("Get(absent) = found %v, err %v; want false, nil", found, err)
		}
	})

	t.Run("set then get round-trips bytes", func(t *testing.T) {
		c := newCache(t)
		if err := c.Set(ctx, "k", []byte("value"), time.Minute); err != nil {
			t.Fatal(err)
		}
		got, found, err := c.Get(ctx, "k")
		if err != nil || !found || string(got) != "value" {
			t.Fatalf("Get(k) = %q, %v, %v; want value, true, nil", got, found, err)
		}
	})

	// ... "expired entries are misses" (30ms TTL, 60ms sleep) ...

	t.Run("delete removes the entry", func(t *testing.T) {
		c := newCache(t)
		_ = c.Set(ctx, "k", []byte("value"), time.Minute)
		if err := c.Delete(ctx, "k"); err != nil {
			t.Fatal(err)
		}
		_, found, err := c.Get(ctx, "k")
		if err != nil || found {
			t.Fatalf("Get(deleted k) = found %v, err %v; want false, nil", found, err)
		}
	})

	t.Run("stored bytes are isolated from caller mutation", func(t *testing.T) {
		c := newCache(t)
		buf := []byte("value")
		_ = c.Set(ctx, "k", buf, time.Minute)
		buf[0] = 'X'
		got, _, _ := c.Get(ctx, "k")
		if string(got) != "value" {
			t.Fatalf("stored value changed with the caller's buffer: %q", got)
		}
	})
}
```

Each adapter package runs the same `Run` with its own factory — the in-memory cache (a mutex-guarded map with expiry), and the Redis adapter over a real server. The captured result, both suites in full:

```text
--- PASS: TestCacheContract (0.11s)
    --- PASS: TestCacheContract/miss_returns_not-found,_not_an_error (0.00s)
    --- PASS: TestCacheContract/set_then_get_round-trips_bytes (0.00s)
    --- PASS: TestCacheContract/expired_entries_are_misses (0.11s)
    --- PASS: TestCacheContract/delete_removes_the_entry (0.00s)
    --- PASS: TestCacheContract/stored_bytes_are_isolated_from_caller_mutation (0.00s)
ok  	orders/internal/adapters/memory	0.257s
--- PASS: TestCacheContract (0.10s)
    --- PASS: TestCacheContract/miss_returns_not-found,_not_an_error (0.01s)
    --- PASS: TestCacheContract/set_then_get_round-trips_bytes (0.00s)
    --- PASS: TestCacheContract/expired_entries_are_misses (0.09s)
    --- PASS: TestCacheContract/delete_removes_the_entry (0.00s)
    --- PASS: TestCacheContract/stored_bytes_are_isolated_from_caller_mutation (0.00s)
ok  	orders/internal/adapters/rediscache	0.184s
```

Every subtest earns its place. "Miss returns not-found, not an error" pins a semantic decision (a miss is a normal outcome, not a failure) that both adapters must honour identically, or the decorator above them cannot treat them alike. "Stored bytes are isolated from caller mutation" catches the classic fake bug — the in-memory adapter storing the caller's slice — which Redis, copying bytes over the wire, cannot have; contract suites exist precisely to force the fake to be as honest as the real thing. Note also the order of events: the fake was **corrected by the suite**, not written correctly by inspiration. That is the suite doing its job.

For the record, the fake in full — note the injected clock (`now func() time.Time`, which is what makes the expiry subtest deterministic rather than sleep-based in spirit), the mutex, and the copies on both write and read:

```go
type cacheEntry struct {
	value  []byte
	expiry time.Time
}

// Cache is the in-memory implementation of app.Cache.
type Cache struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[string]cacheEntry
}

func NewCache() *Cache {
	return &Cache{now: time.Now, entries: map[string]cacheEntry{}}
}

var _ app.Cache = (*Cache)(nil)

func (c *Cache) Get(_ context.Context, key string) ([]byte, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || c.now().After(e.expiry) {
		return nil, false, nil
	}
	out := make([]byte, len(e.value))
	copy(out, e.value)
	return out, true, nil
}

func (c *Cache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	stored := make([]byte, len(value))
	copy(stored, value)
	c.entries[key] = cacheEntry{value: stored, expiry: c.now().Add(ttl)}
	return nil
}

func (c *Cache) Delete(_ context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, key)
	return nil
}
```

Forty lines, and every one of them is a semantic decision the contract suite can interrogate: lazy expiry on read (no background sweeper), copy-in and copy-out, expired-is-miss. A fake is a small production system for the port's semantics — that is precisely why it, and not a mock, can stand in for Redis in a thousand fast tests.

The same pattern, applied to `OrderStore`, produces the store contract — four subtests (save/load round-trip with total equality; missing order yields `ErrNotFound`; re-saving replaces lines rather than duplicating them; `ByCustomer` isolation) passing against both the memory fake and the real PostgreSQL adapter:

```text
--- PASS: TestOrderStoreContract (0.00s)
    --- PASS: TestOrderStoreContract/save_then_load_returns_the_same_order (0.00s)
    --- PASS: TestOrderStoreContract/missing_order_reports_ErrNotFound (0.00s)
    --- PASS: TestOrderStoreContract/saving_again_replaces_lines,_not_duplicates_them (0.00s)
    --- PASS: TestOrderStoreContract/ByCustomer_returns_only_that_customer's_orders (0.00s)
ok  	orders/internal/adapters/memory	0.025s
--- PASS: TestOrderStoreContract (0.69s)
    --- PASS: TestOrderStoreContract/save_then_load_returns_the_same_order (0.11s)
    --- PASS: TestOrderStoreContract/missing_order_reports_ErrNotFound (0.11s)
    --- PASS: TestOrderStoreContract/saving_again_replaces_lines,_not_duplicates_them (0.19s)
    --- PASS: TestOrderStoreContract/ByCustomer_returns_only_that_customer's_orders (0.27s)
ok  	orders/internal/adapters/postgres	0.898s
```

Two timings to internalise: the fake's suite runs in 25 ms, the real adapter's in about 0.9 s (server round trips). Chapter 19 builds the test pyramid on exactly this asymmetry.

### Guided lab: cache behind a port, proven twice

+ Extract a `Cache` port from your capstone's GO201 product-cache code (or adopt the reference three-method shape if yours matches its semantics).
+ Implement the Redis adapter against the port; implement a stateful in-memory fake — with TTL expiry and byte-copying on both write and read.
+ Write the contract suite and run it against both. Fix the **fake** (or the adapter) wherever the suite disagrees with itself — the suite is the specification, both parties conform to it.
+ Rewire the composition root so catalogue reads go through a cache-aside decorator and order placement provably does not. The proof is a wiring fact in `main`, reviewable in one glance — plus a test that places an order against a deliberately stale cache and shows the stock decision was still correct.


> ***Guided lab.***
>
> 
> One suite, two green runs (fake and real Redis under Compose), and the stale-cache placement test passes. **Weekly checkpoint quiz 2** follows (Quizzes chapter). Week 2's pass standard also requires the GO202 contract tests still green and unchanged — run them now, not later.
> 


### Practice exercises

+ **(core)** Add a sixth subtest to the cache contract: "Set with an already-expired TTL behaves as a miss immediately". Run it against both adapters; report any semantic difference you had to reconcile, and where the reconciliation belongs.
+ **(core)** Write one scenario in which an expectation-based mock is the **right** tool in this codebase (hint: something that leaves the process). State why a fake cannot serve, in two sentences.
+ **(stretch)** Your fake's `ByCustomer` iterates a map, so its result order is nondeterministic, while the PostgreSQL adapter orders by `created_at`. Should the contract pin an ordering? Decide, and either extend the suite or document the port's ordering guarantee (or deliberate non-guarantee) in the port's comment.

### Common errors and pitfalls

- **A fake that returns canned answers.** If the fake's behaviour is scripted per-test, it is a mock with storage envy: it cannot catch behaviour bugs, and it rots with every scenario change. Fakes implement the port's **semantics**.
- **Testing each adapter with different tests.** Two suites prove two things. The contract suite's entire value is that it is one suite.
- **Caching decisions, not displays.** A stale catalogue **page** is a cosmetic bug; a stale stock **decision** sells the same teapot twice. Which paths may be cached is an architectural decision, made in the composition root.
- **Forgetting expiry in the fake.** A fake without TTL semantics lets tests pass that production fails twenty minutes later. The contract's expiry subtest exists to force parity.

### Session summary


> ***Key points.***
>
> 
> - Replaceability is proven, not declared: one contract suite, executed against every implementation of a port.
> - Fakes (stateful, semantic) serve store-shaped ports; mocks are reserved for interactions that cannot be faked.
> - Small testability ports — cache, clock, ID generation — earn their interfaces because tests are a genuine second consumer.
> - Decorators place cross-cutting behaviour (cache-aside) at the port boundary, wired in by the composition root, invisible to use cases.
> - Contract suites discipline fakes into honesty: the fake is corrected by the suite, not trusted by default.
> 


### Recommended videos

- **Designing for Testable Code with a Testable Architecture** — Ted M. Young (Calgary Software Crafters Meetup), ≈1 h 45 min. [youtube.com/watch?v=dT3jORSx6C4](https://www.youtube.com/watch?v=dT3jORSx6C4) — Watch 57:37 and 1:04:49 for test doubles built by hand — stubs and fakes carrying semantics — and the I/O-free versus I/O-based test distinction this chapter's pyramid relies on.
- **Backend Testing: 10 Core Concepts (Unit, Integration, Mocks)** — channel not named on the video page, ≈10 min. [youtube.com/watch?v=VzGhNjL_17A](https://www.youtube.com/watch?v=VzGhNjL_17A) — Watch 3:32, mocks, fakes and the 100% trap, and 8:43, contract tests, for the same toolkit from a Python stack's perspective.
