## Appendix A — Exercise solutions

Model answers. For judgement exercises there is rarely one correct text; these are the answers the course's reasoning supports, and a well-argued different answer earns its marks the same way. Two solutions are programs and were compiled and run during this pack's production: the `Percentage` type (Chapter 7) and the sixth cache-contract subtest (Chapter 12).

### Chapter 1

**Ex. 1 (core).** The task manager's dependency count will be far smaller (fewer libraries, likely no web framework tree of Gin's size) and its package count likely also one. What the comparison proves: dependency count tracks **what a program links**, and package count tracks **how many boundaries exist** — neither measures whether the boundaries are in the right places or whether global state couples the interior. It does not prove the task manager is "better structured": at its size, one package is the correct economics (Chapter 23).

**Ex. 2 (core).** Model answer shape: for the chosen commit, list each touched package and classify. Typical finding in the before-structure: a pricing change touches the handler (rule), the model (float total), and the store (seed/schema) — the model and store touches are **accidental** (fallout from shared structs and the global), while the handler touch is **essential** only because the rule lived there. In the restructured code the same change touches `domain` essentially, and the adapter only if persistence of the new field is required — the accidental rows are the audit's change-scatter cost, priced.

**Ex. 3 (stretch).** Graded on specificity: the post-mortem must name the unexpected files/packages touched and the property responsible (shared struct, global handle, rule in a handler). "The code was messy" earns nothing; "adding a field to `Product` changed the API response because the storage struct was the wire struct" is the shape of a full-marks answer.

### Chapter 2

**Ex. 1 (core).** "Three sentences: (1) `pkg/` is a public promise that other modules may import this code — it creates an API-stability and support obligation. (2) The capstone is a deployed service, not a library; nobody should import it, and the layout repository is a community convention, not a standard we must match. (3) If another team genuinely needs a type, we publish a small, deliberate module (or share the type by contract), not a directory."

**Ex. 2 (core).** HTTP handlers → `internal/adapters` (module-only, translation). Order SQL → `internal/adapters` beside its port implementation. `Money` → `internal/domain` (it is policy, imported by app and adapters inside the module). The CLI admin tool sharing the config loader → same module, `cmd/admin` + the shared `internal/config` (a second module would force config out of `internal/` — a placement consequence to state for full marks). Metrics helper used by two binaries in one module → `internal/` (shared, not public).

**Ex. 3 (stretch).** Assessed on whether the admired codebase's directories correspond to promises the code keeps, and whether the cargo-cult example's tree contains empty or single-file directories mirroring a template — with quotations of actual package contents as evidence, not vibes.

### Chapter 3

**Ex. 1 (core).** `orderutils` → fold into `order` (utilities for a concept belong with the concept; if they serve several, name the service: `pricing`). `dbhelpers` → the adapter package it helps (`postgres`), or named by capability (`sqlscan` if genuinely about scanning). `models2` → the version smell means two concepts are sharing a drawer: split by feature (`order`, `product`). `httphandlersandmiddleware` → `httpapi` (what it provides: the HTTP API). Any "fine as-is" defence must show the name states a provision, not a container.

**Ex. 2 (core).** Typical: a `shop` package ("products and orders and payments") becomes `catalogue` (products, prices) and `orders` (orders, lines), files sorted by which noun their functions serve. The expected cycle: orders needs prices (orders → catalogue, fine) while catalogue's "products in open orders" report wants order data (catalogue → orders, cycle). Repair: the report composes in a third place (the use case in `app`), or catalogue exposes product data and the report lives with orders — the composition moves up, as in the chapter's worked fix.

**Ex. 3 (stretch).** Full marks require an actual inventory and a defensible sort. The usual result: date/ID formatting and error helpers are drawer items that belong beside their single consumers, while one or two contents (a money type, a clock) are genuine shared concepts that deserve named packages. Fractions vary; drawer fractions below ~50% are rare in the wild.

### Chapter 4

**Ex. 1 (core).** `context` is stable infrastructure, not a volatile detail: it is standard library, its API is effectively frozen, and it carries cancellation — a property of the **work**, not of HTTP (a CLI or a job has contexts too). Purging it would force the domain to invent its own cancellation and deadline vocabulary, modelled worse. The dependency rule targets dependencies whose change cadence and ownership are outside your control **and** volatile in practice; `context` fails that test for exclusion. (A domain function that needs no cancellation need not take a context — proportionality, not prohibition.)

**Ex. 2 (core).** Allowed: domain/order imports `time` (stable stdlib); app imports domain/order (toward policy); postgres imports app (adapter satisfies consumer-declared ports); main imports rediscache (composition root may know everything); config imports yaml.v3 (config is a boundary package; the library is its detail, contained). Violation: httpapi imports pgx (an adapter importing another detail's driver — the HTTP edge must not know storage technology).

**Ex. 3 (stretch).** The SDK may be imported only inside one adapter package (say `adapters/pricingapi`). The rest of the service sees the `Pricer` port and domain types; the adapter translates SDK types and its notorious error shapes at the boundary. Mechanism: Chapter 9's consumer-declared port + Chapter 10's translation-only adapter, chosen by Chapter 4's rule — the unstable thing is quarantined where a swap touches one package.

### Chapter 5

**Ex. 1 (core).** A method is a pure forward if deleting it and calling the repository directly changes no behaviour: no validation, no rule, no transaction, no translation. In the before-style code, expect `GetOrder`-shaped methods to be forwards and `PlaceOrder` to (wrongly) contain the rules itself. Removing forwards costs nothing but a call-site rename; their presence costs a hop per read of the code, forever.

**Ex. 2 (core).** The classic finds: a discount or free-shipping threshold in a handler (the reference: £100/5% in `placeOrder`), a stock rule in a SQL `WHERE`, a status string literal in a migration. Destination in the target structure: the rule becomes a domain method or an application-orchestrated check over the aggregate (Chapter 8/18 reasoning applies — threshold discounts that need order totals live naturally as a domain service over the aggregate, or on the aggregate itself). The proving test: a domain-level test asserting the rule at its boundary values, runnable without HTTP or a database.

**Ex. 3 (stretch).** A passing answer names a service whose rule count is genuinely low (a CRUD admin over reference data is the canonical case), change rate low, and shows the leaks are **priced and accepted** rather than unnoticed: e.g., "the storage struct is the wire struct **because** the API is internal and versioned with the schema." The deciding property must be named: rules × change rate × lifespan.

### Chapter 6

**Ex. 1 (core).** For refunds (the usual choice): packages touched — domain/order (refund state or a Refund domain type), app (RefundOrder use case), adapters/postgres (persistence of the new state), adapters/httpapi (new route + DTO). Ports: OrderStore gains nothing new if Save/ByID suffice (a good answer notices this); a PaymentGateway port is genuinely new if refunds move money. Shared with order placement: the aggregate, the store ports, the envelope mapping pattern. Genuinely new: the external payment boundary and its error family.

**Ex. 2 (core).** The reference count: request DTO → use-case request (1), use-case result → response DTO (1), domain → rows and rows → domain in each store adapter (2 per store), cache JSON shape (1) ≈ 6–8 hand-written mappings for order placement. The number itself matters less than the act of counting: it is the figure Chapter 23 weighs.

**Ex. 3 (stretch).** The three newcomer questions are usually: "Where does the stock check live?" (domain/product's `Reserve`, orchestrated by app — package names answer it), "Where do I add an endpoint?" (httpapi + a use case — answered by the map), "Where is the SQL?" (adapters/postgres — answered). A design whose names answer two of three is doing well; the exercise's value is finding the one they do not.

### Chapter 7

**Ex. 1 (core).** For dropping the currency field: one less thing to validate; simpler arithmetic; the business truly trades in one currency today. Against: currency is exactly the kind of assumption that changes by acquisition or expansion, and the change, when it comes, touches every stored row and every computation simultaneously — the most expensive kind. The deciding event: signing a contract to sell in a second currency (or acquiring a business that does). Course verdict: keep the field; its carrying cost is one string and one comparison.

**Ex. 2 (core).** The `Percentage` value object — verified code (compiled and tested during pack production):

```go
// Percentage is a value object: a percentage with two decimal places
// of precision, stored as hundredths of a percent (750 means 7.50%).
// The range 0–100 is enforced by the constructor, so any Percentage
// value in a program is known-good.
type Percentage struct {
	hundredths int
}

func NewPercentage(hundredths int) (Percentage, error) {
	if hundredths < 0 || hundredths > 10000 {
		return Percentage{}, fmt.Errorf("%w: %d hundredths is outside 0-10000",
			ErrInvalidPercentage, hundredths)
	}
	return Percentage{hundredths: hundredths}, nil
}

// Discount returns the discount amount, in minor units, that this
// percentage takes from an amount in minor units. The arithmetic is
// integer-only, rounded half-up: 5% of 3375 minor is 169, not 168.
func (p Percentage) Discount(amountMinor int64) int64 {
	return (amountMinor*int64(p.hundredths) + 5000) / 10000
}

// Apply returns the amount after the discount: Apply(3375) at 5% is 3206.
func (p Percentage) Apply(amountMinor int64) int64 {
	return amountMinor - p.Discount(amountMinor)
}
```

Verified output: `ok codecheck/apxpercentage 0.090s` (validation bounds −1/10001 rejected; 5% of 3375 = 169; apply → 3206). The discount rule itself lives with the order aggregate or a domain service over it (Ex. 5.2's reasoning); `Percentage` is its vocabulary, not its home.

**Ex. 3 (stretch).** Either answer passes if argued from the domain: if credits/refunds are first-class (they are, in most order systems — a refund **is** a negative movement), negatives are legitimate and the constructor accepts them, with the package comment saying why and `Times`/totals handling sign deliberately. If money in this domain is only ever prices and payments, tightening to non-negative moves a class of caller bugs to construction time. What fails: leaving the behaviour accidental and undocumented.

### Chapter 8

**Ex. 1 (core).** The discount depends on the order's total — a fact **of the aggregate** — and on a threshold policy that may change independently. Defensible homes: (a) on the aggregate as a method computing the discounted total when asked (rule and data together; the threshold becomes a value object parameter, as in 7.2); (b) a domain service that takes the aggregate and a `Percentage`/policy and returns the price breakdown (keeps the aggregate free of pricing policy that marketing owns). The answer must confront the counter-argument: (a) risks growing the aggregate into a pricing engine; (b) risks the anaemic drift of Chapter 5. Either, argued, passes; "in the use case" does not — that is the service-layer trap.

**Ex. 2 (core).** New table rows: Placed + AmendLines allowed within 15 minutes of placement (a time-guarded transition — needs a `placedAt` on the aggregate and a clock source, raising the Chapter 12 clock-port question); after 15 minutes, `ErrInvalidTransition`. New invariants: amendments cannot reduce a line below what has shipped (if shipping exists — scoping the requirement is part of the answer). Tests that change: the transition-table tests for Placed×AddLine (split into within-window/after-window), plus total-recomputation tests after amendment.

**Ex. 3 (stretch).** The three named mutants map to: drop `Place`'s empty check → caught by `TestPlaceEmptyOrder`; allow `AddLine` on placed → caught by the second half of `TestOrderLifecycle`; stop merging → caught by `TestAddLineMergesSameSKU`. Any mutant that survives indicates a missing assertion — the expected discovery is usually around `Cancel` from draft, or totals after a merge.

### Chapter 9

**Ex. 1 (core).** `EmailSender`: no second implementation, but use-case tests **today** use a recording stub — that stub **is** the second consumer (tests), so a one-method port is honestly earned, provided the interface is sized to what the use case calls (`Send(ctx, msg) error`), not to the provider's API. `Clock`: earn it — the current cost is real sleeps (slow, flaky tests), and a frozen clock is a genuine second implementation. `PaymentGateway`: earn it — case (a) is now concrete (a named negotiation), and the boundary also protects the dependency rule from a provider SDK (Ch. 4 stretch). All three earn ports, for three different stated reasons — the exercise's point is that the **reason** differs and must be written down.

**Ex. 2 (core).** Do not add it. Rule: a port method exists when a use case calls it (present tense). Speculative methods misdescribe the contract the contract suite must then maintain, and they invite an adapter behaviour nobody specified. When a deletion use case is designed, the method is added in that change — with its semantics and its contract subtests.

**Ex. 3 (stretch).** Method: for the chosen fat interface, tabulate implementers and callers per method. The typical distribution: 2–3 methods used by nearly all consumers (the real port), 1–2 used by a single specialist consumer (a second, smaller port), and occasionally a method used by nobody (delete). Report format: methods × consumers matrix with the split drawn on it.

### Chapter 10

**Ex. 1 (core).** On read, `loadLines`' constructor validation rejects `mug-001` (`NewSKU` fails: lower-case) — the order containing it becomes unloadable and the error surfaces as an internal error at the boundary, in domain vocabulary but operationally a 500. Options: **repair** (normalise case in the adapter) — dangerous silently: it asserts the legacy value means the same SKU, which is probable but unverified; **reject** (current behaviour) — safe, but one legacy row poisons reads; **tolerate** (accept-and-canonicalise with a logged warning + a data fix ticket + backfill) — the defensible production answer for known legacy data: the adapter canonicalises deterministically, the incident is visible, and the migration log records the decision and the backfill that makes the tolerance temporary.

**Ex. 2 (core).** Cancel response: same `orderDTO` mapping as placement (status now `cancelled`) — the mapping is reused, not duplicated. Get product: `{sku, name, price (rendered), price_minor, currency, stock}` — the rendered price string is computed on the **adapter** side (wire concern) from the domain's `Money`; the domain never formats for the wire. Counts (line_count, totals) are computed by whoever owns the fact: line count from the aggregate for detail reads; from SQL for the read path (Ch. 18).

**Ex. 3 (stretch).** Count honestly: in the reference, mapping lives in `toOrderDTO` + line mapping (httpapi), `Save`/`loadLines` conversions (postgres), the cache JSON shape (rediscache). A generator would have eliminated the **field-copying** lines but not the decisions (money rendering, currency coalescing, DTO shape choices) — typically a third to a half of the mapping lines, at the cost of a tool and its failure modes. Keep the count for Chapter 23 either way.

### Chapter 11

**Ex. 1 (core).** Nine parameters is a smell test, not a verdict. Decide by cohesion: if the nine are nine **capabilities the component genuinely orchestrates**, a wide constructor is honest (the reference `NewPlaceOrder` takes six ports for exactly this reason). If several parameters travel together everywhere (always the same three, always from the same source), they are a missing component — split or group by **that** evidence, not by the count. A config struct is right when the grouped values are configuration **values** (Ch. 13's per-consumer slices), wrong when it groups **behavioural dependencies** — that recreates a service locator with named fields.

**Ex. 2 (core).** The case for `wire` strengthens with: many binaries sharing most of a graph (the wiring is written once per binary by hand today — duplication, not complexity, is the cost), frequent graph changes across a large team (generated wiring removes a class of merge conflicts and stale constructions), and compile-time safety retained (wire generates code; errors stay compile errors). The hand-written page stops scaling when the **number of distinct graphs** (binaries × environments) makes hand-maintenance the bottleneck — for one binary of ~15 constructions, it is nowhere near.

**Ex. 3 (stretch).** The verdict must be evidence-based: generated file size vs the hand-written root, the quality of wire's error messages when a provider is missing (try it — delete one), and the learning cost for a newcomer (build tags, provider sets, a second idiom). Either verdict passes; "it felt cleaner" does not.

### Chapter 12

**Ex. 1 (core).** The verified solution. The subtest:

```go
t.Run("set with an already-expired TTL behaves as a miss immediately", func(t *testing.T) {
	c := newCache(t)
	if err := c.Set(ctx, "k", []byte("value"), -time.Second); err != nil {
		t.Fatal(err)
	}
	_, found, err := c.Get(ctx, "k")
	if err != nil || found {
		t.Fatalf("Get(k after expired set) = found %v, err %v; want false, nil", found, err)
	}
})
```

Run against both adapters (verified during pack production): the in-memory fake **passes immediately** (its expiry is `now + ttl`, already past). The Redis adapter **fails**: `Get` returns found=true, because go-redis treats a non-positive TTL as "no expiry" and persists the value — two adapters, two semantics, caught by the suite doing its job. The reconciliation belongs in the **Redis adapter** (the port's semantics are defined by the contract, and adapters translate): `Set` normalises `ttl <= 0` to a delete — store nothing — before calling Redis. After the normalisation, both suites pass (`ok memory 0.106s`, `ok rediscache 0.295s`).

**Ex. 2 (core).** Verifying that exactly one "order confirmation" message is handed to the email provider on placement: the property is an **interaction count with an external side effect**, and a fake email service would have to re-implement the provider's semantics to be meaningful — the honest double is a mock/recording stub at the `EmailSender` port asserting one call with the right order ID. (A recording fake and a mock differ mainly in assertion style; either earns the marks if the reasoning names why state-based verification cannot express the property.)

**Ex. 3 (stretch).** Pin it or document it — both defensible; silently differing is not. The reference position: the port's ordering guarantee should be **documented as unspecified** unless a consumer depends on order, because pinning `created_at` order forces the fake to track insertion order (easy) but also commits every future adapter (a different store may not have a natural order). If a consumer **does** depend on it (a "most recent orders" screen), pin it in the contract with a subtest and let adapters pay. The answer must identify whether a real consumer depends on ordering — that fact decides.

### Chapter 13

**Ex. 1 (core).** Discount threshold (£100): **neither** — it is a business rule, and it belongs in the domain as code (Ch. 5/8), not in configuration, unless the business genuinely retunes it per deployment without a release (then it is configuration owned by the pricing component, and the answer must say who may change it). JWT signing key: **secret**. Maximum order quantity (10,000): **neither** — an invariant of the domain (Ch. 7's `Quantity` bound); making it configuration makes the domain's guarantees deployment-dependent. Database URL: **configuration** (with credentials inside it handled as secret material in logs). Log level: **configuration**. VAT rate: the genuinely hard one — a rule of the domain that changes by **legislation**, not deployment; keep it in code/policy, versioned with releases, unless multi-jurisdiction deployment makes it per-environment data. The two hardest calls are the threshold and the VAT rate: both are "numbers that change", and the discriminator is **who changes them and how** (business decision through a release vs operator per environment).

**Ex. 2 (core).** The mechanism is presence in `Defaults` plus validation: settable-with-default values appear in `Defaults()` and are merely range-checked; never-defaulted values are absent from `Defaults` and are **required** by `Validate` (db.url, token secret). Documentation lines: "cache.ttl — default 5m; how long catalogue reads may be stale." / "auth.token_secret — required, no default; the bearer-token signing secret, supplied by the environment only."

**Ex. 3 (stretch).** Changes: a new source with its own failure modes (unreachable at boot — fail fast, or serve stale? a decision, not an implementation detail), boot ordering (config client before config), authentication of the config fetch itself, and tests (the loader gains a fake-source seam). Unchanged: the typed shape, per-consumer slices, precedence discipline (the remote source takes a **stated** position), validation and redaction. If the answer concludes the complexity is not yet earned, that is a passing answer with the trigger named (number of services × environments).

### Chapter 14

**Ex. 1 (core).** `ORDERS_CACHE_TTL=0` fails `cache.ttl must be positive` because a zero TTL in this design means "every entry already expired" — a state indistinguishable from an operator typo, and silently accepting it would run the service with caching **effectively** off while the config claims otherwise. If "disabled" is a real requirement, express it as itself: an explicit `cache.enabled=false` (env: `ORDERS_CACHE_ENABLED`) that makes the composition root wire the raw store instead of the decorator — a visible, reviewable wiring decision (Ch. 11), not a magic zero.

**Ex. 2 (core).** Pointers: zero-value overrides work naturally (a file may deliberately set `ttl: 0s`… which validation then rejects **as a value**, correctly attributed); cost is a parallel shape struct and nil checks. Sentinels (−1, `""`): breaks for types with no spare value (booleans, durations where −1ns is merely weird, strings where "" can be meaningful), and every consumer must know the sentinel convention. The pointer design's invited bug is forgetting to apply a field in `applyFile`; the sentinel design's is a sentinel leaking into real logic. Pointers win on uniformity across types.

**Ex. 3 (stretch).** A defensible placement: CLI flag **above** environment for the one knob it controls (flags are the most deliberate, per-invocation act an operator makes), with the precedence comment and a precedence test updated in the same commit. Equally defensible: refusal — a fourth source for one knob buys a permanent "which source won?" debugging dimension for a one-off need better served by the environment. Either passes with the reasoning and the test/documentation consequences stated.

### Chapter 15

**Ex. 1 (core).** Yes, it has domain meaning: "a product with that SKU already exists" is a fact in the catalogue's vocabulary. Treatment: domain error `ErrDuplicateSKU` (catalogue package); the PostgreSQL adapter translates the unique-violation (`pgconn` code 23505 on the SKU constraint) into it; status 409 Conflict; envelope code `duplicate_sku`; client message authored: "a product with that SKU already exists." The raw constraint name and SQL stay in the log.

**Ex. 2 (core).** By Chapter 16's rule, the layer that **handles** the error logs it; everyone else returns it. In the usual find (a repository logging a query failure then returning it to a handler that logs again), the repository's log goes: the adapter may keep a **debug**-level operational note if it adds facts the boundary cannot see (query time), but the Error-level record belongs to the boundary, once.

**Ex. 3 (stretch).** Carries over unchanged: the three families, translation at adapter edges, sentinel identity through `%w` wrapping, authored client-facing messages, log-once at the handling boundary. Replaced: the status/envelope mapping table becomes a **message outcome** mapping — domain error → retryable vs dead-letter vs drop-with-alert — decided in the messaging adapter only, for exactly the reason HTTP codes live in the HTTP adapter: disposition is a transport opinion about a domain fact.

### Chapter 16

**Ex. 1 (core).** Entry/exit logging per use case: at 200 rps it adds ≥400 lines/s of near-identical text (storage and review cost), and its debugging value is low because the **interesting** facts (which branch, which rule) are not in an entry line. The scenario it claims to serve — "which use case handled this request and how did it end" — is fully served by the boundary request line (path → use case mapping is static) plus the once-only error line. If a specific use case needs internals, the answer is targeted debug instrumentation behind log level, not blanket entry/exit Info.

**Ex. 2 (core).** Either choice passes with the trade-off named: injected logger (visible dependency, trivially silenced in tests with a discard handler; request-scoped fields must be attached per call site) versus context-carried (fields travel automatically; the dependency becomes invisible in signatures — Chapter 11's objection). The reference injects the logger and rides only the correlation ID in context. The decision is recorded in an ADR or the logging section of the docs.

**Ex. 3 (stretch).** Implementation: middleware generates (or propagates an inbound) ID, stores it in the request context; boundary log calls extract and attach it; adapter logs within the request include it. Stop point: the ID is a **log correlation** device inside one process. The moment it must survive a network hop with spans and sampling, it is tracing — GO206 — and hand-rolling more of it here would build a worse version of a solved problem.

### Chapter 17

**Ex. 1 (core).** A reporting query is not a repository concern in this chapter's sense: repositories are per-aggregate persistence ports for the **write/read of aggregates**; a cross-aggregate report owns no aggregate and protects no invariant. It belongs on the read side (Ch. 18): a query shaped for its screen/report, returning DTOs, in the adapter that owns read queries — calling it a "repository" would import write-side expectations (Save-shaped methods, aggregate translation) it should not have.

**Ex. 2 (core).** The pattern composes by **sequence**, not nesting: the use case calls `WithinTx` for the reservation act, commits, then performs the payment act in its own transaction (or via a port whose internal atomicity is its own). The boundary is visible as two sequential `WithinTx` blocks with the saga-shaped consequence stated in a comment and, if the two acts must not diverge silently, a recorded state (reservation held → payment pending) in the domain. What the pattern forbids is pretending the two acts are one atomic act.

**Ex. 3 (stretch).** Assessed on measured comparison: call-site signature noise (every repository call gaining a handle argument), test shape (fakes must emulate handles), failure mode (unit-of-work: wrong-context calls silently escape the transaction; explicit handle: the compiler refuses a missing handle — the honest point in the handle's favour). Numbers required: lines changed per call site and per test.

### Chapter 18

**Ex. 1 (core).** "Customers also bought" protects no invariant and decides nothing; its shape (ranked aggregates over all orders) resembles no aggregate. Read path at minimum; at real scale, **neither** — a precomputed projection (batch or GO204's event-fed read model) because an on-the-fly ranking over the full order history is a read-path query that will eventually miss its latency budget. The deciding evidence: query cost at production volume, measured.

**Ex. 2 (core).** An order with no lines can appear if the query's `LEFT JOIN` meets an order row whose lines were never written — which the write path makes impossible **today** (orders are saved placed, with lines, in one transaction). The `COALESCE … 'GBP'` therefore defends against a state the system cannot produce — it is a smell of the mild kind: harmless, but it hides an assumption. Cleaner: an inner join for the currency-bearing aggregation, or a comment naming the assumption. The deeper point the exercise teaches: defaults in read queries are decisions about impossible states; make them consciously.

**Ex. 3 (stretch).** Graded on the honesty of the setup (latency realism, warm/cold cache states, list-size distribution) and whether the conclusion follows the numbers — including a conclusion that the split should be reverted.

### Chapter 19

**Ex. 1 (core).** Example: "quantity must be 1–10,000" tested only via HTTP today. Move: table-driven domain tests on `NewQuantity` (bounds and just outside) plus one application test that an invalid quantity in a request fails the use case. The end-to-end suite keeps exactly one case asserting the **mapping** (invalid quantity → 400 `invalid_request`), because the envelope mapping is the HTTP layer's own behaviour.

**Ex. 2 (core).** Structural causes and their removals: shared mutable state between tests (a shared fake/store instance) → fresh fixture per test (the reference fixture pattern); real clock (TTL and window logic) → the Cache port's fake with injected `now`, or a Clock port (Ch. 12); real network/database in a test claiming to be a unit test → reassign the test to the integration layer where the dependency is honest, and add the missing lower-layer test.

**Ex. 3 (stretch).** As 8.3: the expected survivors in a good-but-human suite are around merge-arithmetic (quantity merge overflowing the 10,000 bound is the classic — `AddLine` revalidates through `NewQuantity`, so it should be caught; verify rather than assume) and `Cancel`-from-draft legality. Every survivor gets a named new test in the report.

### Chapter 20

**Ex. 1 (core).** Reject it. Chapter 4: the rule excludes **volatile details**; `time` is the standard library, and time is intrinsic to this domain (orders are placed **at** times; TTLs, windows and the 15-minute amendment rule are time-shaped). Encoding the ban would force the domain to model time through wrappers — pure obstacle, teaching the team to route around fitness rules. The ADR-style argument names the decision the rule would contradict (stdlib is welcome in the domain) — traceability test failed, rule rejected.

**Ex. 2 (core).** Keep it in `go test ./...` in its own package (the reference placement): 1.4 s is not slow in a suite that includes integration tests, and a violation caught at merge time costs a CI cycle and a context switch, versus seconds locally. Build tags or CI-only placement are acceptable only with evidence the local suite time is a real problem (measured, not felt) — and the trade (later detection) stated in the team docs.

**Ex. 3 (stretch).** The extraction is justified only when a second service actually adopts it (Chapter 9's second-consumer rule applied to tooling). Compare: the inline version is ~70 lines owned in-repo; the module version adds versioning, its own test burden, and an upgrade path — repaid when services two and three import it rather than copy it. Copying, honestly, is a legitimate intermediate state.

### Chapter 21

**Ex. 1 (core).** The plan must show: characterisation targets (the reporting queries' current outputs on fixture data — including any known-wrong totals, pinned as known), slice order by volatility (the most-edited report first), the boundary the slice moves behind (read-path queries in the postgres adapter; **not** a repository — Ch. 17 Ex. 1), deletion criteria (old query code has no callers; dashboards read the new path), and commit granularity (one report per commit, green throughout).

**Ex. 2 (core).** Pin-and-keep within the migration, fix as a separate change — almost always. The migration's contract is "no behaviour change, verified"; folding in the fix makes the characterisation suite pass **and** the behaviour change unreviewable, and if the fix is wrong, two changes must be untangled. Structure: migration commits land green; then a separate, small behaviour-change commit with its own tests, its own review, and product/bug-owner approval recorded. Exception admitted: if the pinned behaviour is actively harmful (data corruption, security), stop the migration and fix first — as its own change, still.

**Ex. 3 (stretch).** Typical honest numbers: the second migration is cheaper in design time (the patterns are decided — ports, contract suites, fitness rules all exist) and **not** cheaper in characterisation (the catalogue's quirks were less known than orders'). Git archaeology and test-writing dominate both times; structure decisions dominate only the first.

### Chapter 22

**Ex. 1 (core).** Retro-ADRs are graded on the honesty labelling: facts contemporaneously evidenced (a migration file's date, a commit message) versus reconstructed rationale (interviews, memory) must be distinguishable in the text. The exercise's lesson stands either way: the reconstruction is **lossy** in exactly the places (forces, rejected alternatives) that matter at a defence.

**Ex. 2 (core).** A "proposed" record for, e.g., a gRPC transport: context (a named internal consumer prefers it), decision **not yet taken**, and the evidence that would move it: the consumer's contract requirements, a prototype adapter's measured cost, the envelope/error mapping translation (Ch. 15 Ex. 3's mapping problem, made concrete). Status discipline: proposed records may be edited freely — they are not yet history.

**Ex. 3 (stretch).** Either outcome passes. The anti-hexagonal ADR for the catalogue must engage the real evidence (catalogue rule thinness, change rate from Ch. 1's scatter) rather than slogans; the rebuttal (or acceptance) must then meet it on the same evidence. If accepted, the follow-through — flattening the catalogue behind its characterisation tests — is part of the deliverable.

### Chapter 23

**Ex. 1 (core).** Autopsies are graded on costed specificity: each named expense (mapping layers with one implementation and no tests; a generic repository over an ORM over SQL; interfaces per struct) must be tied to the evidence of speculation (the second implementation that never arrived, the swap that never happened) and to the flattest sufficient shape. Reciting "too many layers" without the per-item evidence repeats the tour error.

**Ex. 2 (core).** For the billing prototype: flat or lightly layered. Arithmetic: 3-month lifespan × weekly rule changes means the rules will be rewritten ~12 times **at most**, in a codebase small enough to hold in one head; the hexagonal bill (mapping, ports, package navigation) is paid immediately for isolation benefits that need **years** of churn or a second detail to materialise. The one structural investment that still pays at this scale: money as integer minor units (a **correctness** fix, Ch. 7, not structure) and tests around the rules. Naming the revisit trigger (the prototype survives past month three, or a second payment provider signs) completes the answer.

**Ex. 3 (stretch).** As 22.3 — the two exercises are deliberately the same muscle from opposite ends of the course: argue from the catalogue's own evidence, then abide by the result.

### Chapter 24

**Ex. 1 (core).** The brief is graded on answerability: for each ADR, the four prompts (decision / decisive force / negative consequence actually paid / mind-changing evidence) answered from the record in under a page. "Why not flat?" is answered with the capstone's rule count, change scatter and lifespan (Ch. 1, 23); "why not a container?" with the graph size and the compile-time argument (Ch. 11). Answers citing preference score zero.

**Ex. 2 (core).** The likeliest first stress: a port becoming a **network** boundary (an inventory or pricing capability extracted to another service in GO204) — the port's semantics (errors, latency, partial failure) were designed for in-process calls. The new record (superseding or amending by reference, per Ch. 22) states what distribution changed about the forces, and which in-process assumptions (cheap calls, shared transactions — ADR-003 is the usual second casualty) are withdrawn.

**Ex. 3 (stretch).** Every invented step is a README defect: an undocumented environment variable, a migration command known only to the author, a seed step. The fix list, applied to the README and re-verified, is the deliverable; a clean run on the second attempt is the pass condition.


## Appendix B — Glossary

**Adapter.** Code that translates between a port's vocabulary and a technology's vocabulary (HTTP/JSON, SQL, Redis commands) — and contains nothing else.
**Aggregate.** A cluster of objects treated as one consistency unit, with a single root whose methods are the only mutation paths.
**Anaemic domain model.** Structs as pure data bags while every rule about them lives in services or handlers; the condition Chapters 5 and 8 repair.
**Boundary.** A place where one vocabulary ends and another begins: a port, an adapter edge, the composition root.
**Characterisation test.** A test that pins current behaviour (quirks included) before refactoring, so "no behaviour change" is verified.
**Composition root.** The one place the object graph is assembled — `main` — permitted to know every concrete type.
**Contract suite.** One set of behaviour tests executed against every implementation of a port, proving interchangeability.
**Cohesion.** The degree to which things inside a boundary belong together: one sentence, one reason to change.
**Coupling.** The degree to which a change in one place forces changes in others; measured via import graph, shared state, change scatter.
**Domain error.** An expected failure expressed in the domain's vocabulary (`ErrInsufficientStock`), owned by the domain.
**Driving / driven port.** A driving port is a use case the world invokes; a driven port is a capability the application needs from the world.
**DTO.** A struct shaped by a wire or screen, living in an adapter or read model — never in the domain.
**Entity.** An object whose identity persists through state change.
**Fake.** A stateful, working in-memory implementation of a port, used in tests; contrasted with a mock's scripted expectations.
**Fitness function.** An executable check encoding an architectural property, run in the normal build.
**Layer (in Go).** A package grouping plus an import discipline — an allowed-arrows table.
**Policy / detail.** Policy: business rules, changing slowly and deliberately. Detail: technology, changing often. Dependencies point from detail to policy.
**Port.** A boundary declared by its consumer, in the consumer's vocabulary; in Go, usually a small interface (driven) or a use-case struct (driving).
**Premature port.** An interface with one implementation, no test consumer and no boundary to protect — indirection bought for nothing.
**Strangler migration.** Growing new structure around old code slice by slice, deployable at every step, deleting the old shape when its callers reach zero.
**Unit of work.** The pattern/object that owns a transaction boundary for a use case.
**Value object.** An object defined by its contents, immutable, compared by value, constructed through validation.

## Appendix C — Cheat sheet

**The dependency rule.** Imports point from detail toward policy. Domain imports: stdlib + own domain packages only. App imports: domain + stdlib. Adapters import: app, domain, their own technology — never each other. Main imports: everything.

**Ports.** Declared by the consumer. One to three methods. Accept interfaces, return structs. A port earns its place via: second implementation, tests as second consumer, or dependency-rule protection — else it is premature, and Go makes late introduction cheap.

**Errors.** Three families (domain / infrastructure / transport). Translate at adapter edges; wrap with `%w`; classify once, where the error is handled; status codes only in the HTTP adapter; nothing internal reaches the client.

**Logging.** Boundaries log; the handler of an error logs it once; the domain is silent; domain rejections are not Error lines.

**Configuration.** Environment > file (development only) > defaults. Typed, per-consumer, parsed once at startup. Aggregated validation refuses the boot. Secrets: env-only, never defaulted, redacted in every print.

**Transactions.** Owned by the use case; one pattern everywhere (course: UnitOfWork port, transaction in context); validate everything before mutating anything; rollback proven by test against the real database.

**Money.** Integer minor units + currency. Never `float64`. (0.10 + 0.20 ≠ 0.30.)

**Testing.** Each rule once, at the lowest owning layer. Contract suite per port with ≥2 implementations. Domain + application fast (target < 5 s).

**Structure economics.** Hexagonal pays when details change, rules churn, and the core is long-lived. CRUD, prototypes, short-lived tools: stay flat — and write down why.

## Appendix D — Command reference


| **Command** | **What it gives you** |
| --- | --- |
| `go list ./...` | Every package in the module — the shape of the structure at a glance. |
| `go list -deps ./cmd/orders \| wc -l` | Transitive dependency count of the binary (before 351, after 374 in the reference). |
| `go list -f "{{.Imports}}" ./internal/...` | Direct imports per package — the census and fitness evidence. |
| `go list -json ./...` | Machine-readable package data; the fitness function's input. |
| `go mod graph` | The module-level dependency graph. |
| `go build ./...` | Everything compiles — the migration's per-commit gate. |
| `go vet ./...` | The standard static checks; part of every verification in this course. |
| `gofmt -l .` | Files needing formatting; must print nothing. |
| `go test ./...` | The whole suite, fitness function included. |
| `go test ./internal/domain/... ./internal/app/` | The fast layers; the under-5-seconds target applies here. |
| `go test -run TestCacheContract ./internal/adapters/...` | One contract suite against every adapter that runs it. |
| `go test -bench . -benchtime 30x ./internal/adapters/postgres/` | The Chapter 18 read-path benchmarks. |
| `grep -rn "os.Getenv" --include="*.go" .` | Configuration scatter; after Ch. 13, hits live only in `internal/config`. |
| `grep -rn "^var " --include="*.go" internal/` | Package-level state audit; sentinel errors and constants only, after Ch. 11. |
| `git log --name-only -20` | Raw material for the change-scatter table (Ch. 1). |


## Appendix E — Troubleshooting

*`use of internal package ... not allowed`.* The importer sits outside the module (or outside the subtree) that owns the `internal` directory. Either the import should not exist (the dependency is wrong — Ch. 2), or the package is genuinely shared and must move out of `internal/` — a public API decision, taken consciously.

*`import cycle not allowed`.* Two packages need each other; one of the needs is false. Find the convenience (a helper that composes the other package's concepts) and move the composition up, or promote a genuinely shared concept into its own package with arrows pointing in (Ch. 3). Never merge or junk-drawer your way out.

*The same struct cannot satisfy two ports (`Save` conflicts).* Go has no method overloading: one type cannot offer `Save(*Order)` and `Save(*Product)`. Use two adapter faces over one shared store (Ch. 9).

**A test passes against the fake and fails against the real adapter.** The contract suite is the arbiter: run it against both. If the suite passes on both but the behaviour differs, the suite has a gap — add the subtest that pins the semantic (Ch. 12's expired-TTL case is the worked example).

**The service refuses to boot after the config refactor.** Read the aggregated message — that is what it is for. The usual causes: a missing required value (db.url, token secret), a malformed environment value (the message names the variable), or a YAML file the loader found that you forgot existed (the file layer applies whenever the path is set).

*An error reaches the client as `internal` that should map to a domain outcome.* The sentinel was lost in wrapping: somewhere a layer used `%v` instead of `%w`, or returned a fresh error. Trace the chain with `%+v`/logging at the boundary; `errors.Is` must survive every layer (Ch. 15).

**The fitness function fails after what felt like an innocent import.** It is doing its job. Read the rule's reason, find what the importing package actually needed, and supply it without the import — a value, a port method, or a moved responsibility (Ch. 20). Amending the rule is the last resort and goes through an ADR.

**Totals disagree between the detail screen and the list screen.** The read/write split's two computations have diverged (Ch. 18). The agreement test should have caught it; if it did not, the test's fixture no longer resembles the divergent case — extend it, then fix whichever computation is wrong (the aggregate is the authority for what an order **is**).

**Tests are slow after the restructure.** Measure by layer before optimising: `go test` prints per-package times. The usual cause is rule tests still running through HTTP or the database that should have migrated down in Chapter 19 — the pyramid is a discipline, not an event.

## Appendix F — What to review if you are stuck


| **Symptom** | **Review** |
| --- | --- |
| Cannot say where a rule lives, or rules keep being found in handlers | Sessions 1, 5 — audit and trace again; then 6 for the target |
| Layout arguments going in circles; `pkg/` pressure; cycle fights | Sessions 2–3 |
| Unsure whether an import is legal in spirit, not just in compiler terms | Session 4, then 20 for enforcement |
| Domain types feel like data bags; invariants leak | Sessions 7–8 |
| Interface count exploding; adapters importing port packages | Session 9 |
| Adapters growing rules; contract tests breaking on refactors | Sessions 10, 15 |
| `main` is a mess; globals keep coming back | Session 11 |
| Fakes and real adapters behaving differently | Session 12 |
| Configuration surprises in deployment; secrets in logs | Sessions 13–14 |
| Errors logged twice, or nowhere; clients seeing internals | Sessions 15–16 |
| Partial writes; transactions owned inconsistently | Session 17 |
| Reads slow, or the split feels unjustified | Session 18 + your findings note |
| Suite slow or redundant; a rule tested in three places | Session 19 |
| Boundaries eroding between features | Session 20, and the ADR behind the rule (22) |
| A migration stalled half-way, old and new coexisting forever | Session 21 |
| Cannot defend a decision at review | Session 22 — write the ADR now, honestly labelled as reconstructed |
| Suspicion the structure itself is the problem | Session 23 — run the audit, including on this course's answers |


## Appendix G — The OrderStore contract suite, in full

Chapter 12 introduces the contract-suite pattern and Chapter 19 generalises it; this is the complete reference implementation for the `OrderStore` port, exactly as it runs against both the in-memory and PostgreSQL adapters in the verified build. Four subtests: round-trip fidelity, the not-found error contract, replace-not-duplicate on re-save, and per-customer isolation. Any adapter that cannot pass all four is not an implementation of the port, whatever its compiler says.

```go
// Package storecontract holds the shared contract suite for
// app.OrderStore: the behaviour tests every implementation of the
// port must pass (Chapters 12 and 19).
package storecontract

import (
	"context"
	"errors"
	"testing"

	"orders/internal/app"
	"orders/internal/domain/order"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func sampleOrder(t *testing.T, id, customer string) *order.Order {
	t.Helper()
	sku, err := order.NewSKU("MUG-001")
	must(t, err)
	qty, err := order.NewQuantity(2)
	must(t, err)
	price, err := order.NewMoney(1250, "GBP")
	must(t, err)
	o := order.NewOrder(id, customer)
	must(t, o.AddLine(order.NewLine(sku, qty, price)))
	must(t, o.Place())
	return o
}

// Run executes the contract against a fresh store from newStore.
func Run(t *testing.T, newStore func(t *testing.T) app.OrderStore) {
	t.Helper()
	ctx := context.Background()

	t.Run("save then load returns the same order", func(t *testing.T) {
		s := newStore(t)
		want := sampleOrder(t, "ord-contract-1", "alice@example.com")
		must(t, s.Save(ctx, want))
		got, err := s.ByID(ctx, "ord-contract-1")
		must(t, err)
		if got.Customer() != want.Customer() || got.Status() != want.Status() {
			t.Fatalf("loaded order header differs: %+v", got)
		}
		total, err := got.Total()
		must(t, err)
		if total.Minor() != 2500 {
			t.Fatalf("loaded total = %d, want 2500", total.Minor())
		}
	})

	t.Run("missing order reports ErrNotFound", func(t *testing.T) {
		s := newStore(t)
		_, err := s.ByID(ctx, "ord-absent")
		if !errors.Is(err, order.ErrNotFound) {
			t.Fatalf("ByID(absent) error = %v, want ErrNotFound", err)
		}
	})

	t.Run("saving again replaces lines, not duplicates them", func(t *testing.T) {
		s := newStore(t)
		o := sampleOrder(t, "ord-contract-2", "alice@example.com")
		must(t, s.Save(ctx, o))
		must(t, o.Cancel())
		must(t, s.Save(ctx, o))
		got, err := s.ByID(ctx, "ord-contract-2")
		must(t, err)
		if got.Status() != order.StatusCancelled {
			t.Fatalf("status = %s, want cancelled", got.Status())
		}
		if len(got.Lines()) != 1 {
			t.Fatalf("lines = %d, want 1 (no duplicates)", len(got.Lines()))
		}
	})

	t.Run("ByCustomer returns only that customer's orders", func(t *testing.T) {
		s := newStore(t)
		must(t, s.Save(ctx, sampleOrder(t, "ord-contract-3", "alice@example.com")))
		must(t, s.Save(ctx, sampleOrder(t, "ord-contract-4", "bob@example.com")))
		got, err := s.ByCustomer(ctx, "alice@example.com")
		must(t, err)
		for _, o := range got {
			if o.Customer() != "alice@example.com" {
				t.Fatalf("ByCustomer returned %s's order", o.Customer())
			}
		}
		if len(got) == 0 {
			t.Fatal("ByCustomer returned nothing for alice")
		}
	})
}
```

Study the shape, because you will write suites like this for every port you own: the suite imports the **port** and the **domain**, never an adapter; each adapter's test file contributes only a `newStore` factory and one call to `Run`. The behaviour is specified once, in the port's own vocabulary — including the subtlest clause, replace-not-duplicate, which is a semantic decision about `Save` that no interface signature could express.

## Appendix H — The Cache contract suite, in full

The companion suite for the `Cache` port, complete as verified. Five subtests: a miss is not an error, byte round-trip, expiry, delete, and isolation from caller mutation (the clause that catches aliasing bugs in fakes). Chapter 12's first exercise adds a sixth subtest — an already-expired TTL must behave as an immediate miss — whose solution (Appendix A) records the one place the two adapters genuinely diverged: go-redis treats a non-positive TTL as "no expiry", so the Redis adapter normalises `ttl <= 0` to a delete. That divergence is the contract pattern earning its keep: the suite found a semantic difference that compilation never could.

```go
// Package cachecontract holds the shared contract suite for
// app.Cache: the behaviour tests every implementation of the port
// must pass. A port is "replaceable" only when a suite like this
// says so (Chapter 12).
package cachecontract

import (
	"context"
	"testing"
	"time"

	"orders/internal/app"
)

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

	t.Run("expired entries are misses", func(t *testing.T) {
		c := newCache(t)
		if err := c.Set(ctx, "k", []byte("value"), 30*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		time.Sleep(60 * time.Millisecond)
		_, found, err := c.Get(ctx, "k")
		if err != nil || found {
			t.Fatalf("Get(expired k) = found %v, err %v; want false, nil", found, err)
		}
	})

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

Together, Appendices G and H are the course's replaceability evidence: two ports, two suites, four adapter implementations, one standard. When Chapter 24's review prices a cache swap at "one new adapter plus one line in `main`", these pages are why the price is believable.
