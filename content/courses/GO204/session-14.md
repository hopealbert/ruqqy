## Chapter 14 — Idempotency II: Operations Designed to Be Repeated

### Objectives and time budget

Time: 2 hours — 40 minutes theory, 80 minutes hands-on. By the end you can: distinguish state-based (convergent) operations from operation-based ones and refactor the latter; expose idempotency keys as an API surface; and state exactly what a stored-response replay must return.

### Theory

#### Two roads to safe repetition

Session 13 bought safety with memory: a dedup store that recognises a repeat. This session designs operations that need no memory because **repeating them converges to the same state**:

- **State-based (absolute) operations:** "set stock for SKU-1 to 120" — run it once or ten times, the state is identical. Session 6's `ImportStock` used absolute assignments for exactly this reason.
- **Natural-key upserts:** "insert this reservation, keyed by its ID" — the second execution conflicts and is folded into "already done".
- **Version-guarded updates:** "apply this change if the record is still at version 7" — compare-and-swap on a version turns a replay into a detectable no-op.
- **Operation-based (delta) operations:** "add 5 to stock", "charge £20" — repetition changes the result every time. These are the dangerous ones, and they are everywhere because deltas are how humans naturally phrase work.

The refactoring skill of this session: convert deltas into convergent operations by carrying identity and absolutes. "Add 5 units (delivery note DN-881)" becomes "record delivery note DN-881 for 5 units" — an insert keyed by the note's identity, folded into stock by a derivation — or, where the delta must stand, it gets an idempotency key and joins Session 13's world. Most real systems use both: convergent design where possible, dedup memory where not.

#### Idempotency as an API surface

The inventory service's `ReserveStock` shows the synchronous form: the caller supplies `reservation_id`, the service stores the **outcome** (not just a flag) under that key, and a repeat returns the stored outcome marked as a replay. Two details make this a contract rather than a trick:

1. **Same key + different payload is an error, not a replay.** `res-1` asking for 3 units then 99 units is a client bug (key reuse); the service answers `AlreadyExists` and changes nothing. Silently accepting either version would corrupt the meaning of the key.
2. **The replayed response is the original response.** Same reservation, same quantities, `replayed: true` the only difference. If a re-execution could produce a **different** success (different allocation, different price), storing outcomes is the only correct answer — "just run it again, it's idempotent" is false for any operation whose result contains generated values.

For HTTP APIs the same pattern wears the `Idempotency-Key` header (Stripe's design, from the recommended viewing, is the reference); for RPC the key is a field, as here. Either way the semantics are identical: key scoped per caller, outcome stored, mismatch rejected, retention bounded and stated.

#### Where each road fails

Memory-based dedup fails when the key is wrong (too coarse, too fine, unstable) or the memory is lost early. Design-based convergence fails when the operation cannot be made absolute — a charge against an external card network is irreducibly a delta, which is why payments stack keys **and** stored outcomes **and** reconciliation. The professional habit is to ask, for every mutating operation: **if this runs twice, what breaks, and which mechanism — memory, convergence, or both — stands in the way?** The capstone's acceptance ("every mutating operation safe to repeat") is that question asked of the whole system.

### Worked example: ReserveStock's replay semantics

The idempotency core of the handler (the full function is Chapter 4's worked example; the guard is today's subject). The service stores the reservation's **parameters** under the key and rebuilds the original response on a match — for this API the outcome is fully determined by the stored parameters; where an outcome contains server-generated values, the response itself must be stored (the stored-outcome probe in the lab demonstrates why):

```go
	s.mu.Lock()
	defer s.mu.Unlock()
	if prev, ok := s.reservations[req.GetReservationId()]; ok {
		if prev.productID == req.GetProductId() && prev.quantity == req.GetQuantity() {
			return &pb.ReserveStockResponse{
				ReservationId: req.GetReservationId(), ProductId: prev.productID,
				Quantity: prev.quantity, Replayed: true,
			}, nil
		}
		return nil, status.Errorf(codes.AlreadyExists,
			"reservation %s already exists with different parameters", req.GetReservationId())
	}
```

**Output** (real run — the same behaviour the concurrency suite asserts under 20 parallel callers):

```
ReserveStock(res-1, SKU-2 x3): reservation_id:"res-1" product_id:"SKU-2" quantity:3 [OK]
ReserveStock(res-1 again, identical): reservation_id:"res-1" product_id:"SKU-2" quantity:3 replayed:true [OK]
ReserveStock(res-1, different qty): code=AlreadyExists msg="reservation res-1 already exists with different parameters"
```

And the convergent counterpart from Session 6, replayed in the lab: importing the same stock file twice leaves stock exactly as importing it once did — no key, no store, because the operation assigns absolutes. The two mechanisms sit in one service; choosing per operation is the lesson.

### Guided lab: make it safe to repeat

+ Inventory the capstone's mutating operations (reserve, import, place order, fulfil, cancel). For each, write: the double-run failure story, the mechanism chosen (key+stored outcome / convergent design / dedup store), and the retention or version rule. This table joins the acceptance evidence in Session 22.
+ Implement the key-mismatch rejection in your build if missing, and extend the test suite: same key + same payload → replay; same key + different payload → `AlreadyExists` and unchanged state; 20 concurrent identical → exactly one application.
+ Delta-refactor drill: a scratch endpoint `AddStock(product, delta)` exists. Demonstrate its double-run defect concretely, then refactor it into a delivery-note design (`RecordDelivery(noteID, product, qty)` with stock derived) and prove the same double run is now harmless.
+ Stored-outcome probe: make `ReserveStock` return a server-generated allocation ID in its response. Show that a re-execution without stored outcomes could return a **different** ID, and that your stored replay returns the original. Write the general rule this demonstrates.


> ***Guided lab.***
>
> 
>   Checkpoint: your mutating-operations table covers the capstone with a mechanism per row; the three-case test (replay / mismatch / concurrent) passes under `-race`; the delta refactor's before/after double-run results are recorded.
> 


### Practice exercises

- **Core:** An HTTP `POST /orders` creates an order and returns its ID. Add idempotency: specify the header, where outcomes are stored, the mismatch behaviour, the retention period, and the response difference between first execution and replay. (Model answer in Appendix A is assessed against the Stripe semantics in the video.)
- **Core:** "Cancel reservation" arrives twice, and also arrives for a reservation that never existed. Define all three outcomes so that every combination is safe and the client can tell them apart — using codes from Session 4.
- **Stretch:** Your convergent import uses absolute `on_hand`. Two importers run concurrently with files produced an hour apart. Convergence now preserves the **stale** file if it runs last. Add the version guard (file timestamp or batch version) and prove last-writer-wins becomes newest-writer-wins.

### Common errors and pitfalls

- **Idempotency keys that clients generate per attempt.** A fresh UUID per retry dedups nothing. Keys are generated per **intended operation** and reused across its retries — document this on the API, loudly.
- **Re-executing instead of replaying the stored outcome.** Any generated value (IDs, allocations, prices) makes re-execution observably different. Store outcomes.
- **Treating key mismatch as a replay.** Same key, different payload is a bug or an attack; `AlreadyExists`/409, never silent acceptance.
- **Convergence without a version story.** Absolute writes converge to whoever writes last. If staleness is possible, guard with versions.

### Session summary

Repetition is made safe by memory (Session 13) or by design: absolute state assignments, natural-key upserts, version guards, and — where deltas are irreducible — keys with stored outcomes and mismatch rejection. Every mutating operation in the capstone now has a named mechanism. Session 15 weaponises the other half of reliability: when to try again at all.


> ***Key points.***
>
> 
>   - Deltas are the enemy; convert them to absolutes, upserts or keyed operations.
>   - A replay returns the **stored** outcome — including its generated values — marked as a replay.
>   - Same key + different payload = `AlreadyExists`. Never a silent second meaning.
>   - Ask of every mutation: if this runs twice, what breaks, and what stands in the way?
> 


### Recommended videos

- **Designing Idempotent API Endpoints for Payments at Stripe** — Arpit Bhayani, 14:26 — https://www.youtube.com/watch?v=J2IcD9FZvZU — Idempotency keys as a production API surface, and why storing the original response matters. Pairs with Session 13's verified video if you have not watched it.
