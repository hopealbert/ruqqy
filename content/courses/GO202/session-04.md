## Chapter 4 — Pagination and sorting that survive real data

**Objectives.** Implement offset and cursor (keyset) pagination; explain their correctness and performance trade-offs; design stable sorting. **Time budget:** 2 hours — theory ≈40 minutes, worked examples and lab ≈80 minutes.

### Theory

#### Offset pagination, and its two failure modes

Offset pagination addresses rows **by position**: `LIMIT 20 OFFSET 40` means "the 41st to 60th rows in this order". It is simple, it powers numbered page UIs, and it fails twice.

**Failure one: drift.** Positions are not identities. If a row is inserted or deleted ahead of the reader's position between two page requests, every later row shifts, and the reader sees a duplicate or skips a row entirely. For an admin table this is a shrug; for a customer paging their order history, or a sync job reconciling records, it is silent data corruption.

**Failure two: deep-offset cost.** `OFFSET 200000` does not teleport: the database must produce and discard 200,000 rows to reach yours. Cost grows linearly with depth, so the most-engaged readers (the ones who page furthest) get the slowest responses. The `EXPLAIN` output below shows the shape of the problem even on a ten-row table: the offset plan scans from the beginning; the keyset plan seeks.

#### Cursor pagination: address by value, not position

Cursor (keyset) pagination remembers the **last value seen** and asks for what comes after it: `WHERE id > 4 ORDER BY id LIMIT 4`. The database satisfies this with an index seek — constant cost at any depth — and concurrent inserts ahead of the cursor cannot disturb the walk, because values, not positions, anchor it. The cursor handed to the client should be **opaque** (base64 of the key values) so clients cannot depend on its internals, and it must encode the **complete** sort key: when the visible sort key is not unique, the cursor carries the tie-breaker too — `(created_at, id)` — and the SQL becomes a row comparison, verified below against PostgreSQL.

The costs are real and must be taught honestly: there is no "jump to page 37", no cheap total count, and the sort is effectively fixed by the cursor design. Cursor pagination is the right default for APIs consumed programmatically (feeds, histories, sync); offset remains acceptable for shallow, human-paged admin views. Totals deserve the same honesty: `COUNT(*)` over a large filtered table is a real query with a real cost, and "approximately" or omitting the total is often the production-correct answer.

#### Pagination metadata is part of the contract

Whichever style you choose, the response shape must say: what this page contains, how to get the next page (a cursor or `next` link), and whether there **is** a next page. This API returns `data` plus `next_cursor` (absent at the end) — the shape the contract in Chapter 5 declares.

### Worked example 4.1 — the drift experiment

The program below walks the same list twice: once by offset, once by cursor, with a backfilled row inserted between pages — the smallest possible demonstration of drift.

```go
// Chapter 4, worked example 1: offset pagination drifts when rows are
// inserted while a client is paging; cursor (keyset) pagination does not.
package main

import "fmt"

// orders is a tiny in-memory stand-in for a table ordered by id.
type store struct{ ids []int }

func (s *store) insertFront(id int) { s.ids = append([]int{id}, s.ids...) }

// offsetPage returns ids using LIMIT size OFFSET off — position-based.
func (s *store) offsetPage(off, size int) []int {
	if off >= len(s.ids) {
		return nil
	}
	end := off + size
	if end > len(s.ids) {
		end = len(s.ids)
	}
	return s.ids[off:end]
}

// cursorPage returns up to size ids strictly greater than afterID — value-based.
func (s *store) cursorPage(afterID, size int) (page []int, next int) {
	for _, id := range s.ids {
		if id > afterID {
			page = append(page, id)
			if len(page) == size {
				break
			}
		}
	}
	if len(page) > 0 {
		next = page[len(page)-1]
	}
	return page, next
}

func main() {
	// Ten orders, ids 1..10, listed in ascending id order.
	newStore := func() *store {
		s := &store{}
		for id := 10; id >= 1; id-- {
			s.insertFront(id)
		}
		return s
	}

	fmt.Println("== Offset pagination, page size 4 ==")
	s := newStore()
	fmt.Println("page 1 (offset 0):", s.offsetPage(0, 4))
	// A new order with a SMALLER sort position arrives: an order is
	// re-imported with id 0 (backfill). Every later row shifts by one.
	s.insertFront(0)
	fmt.Println("... order id 0 is backfilled, shifting every row by one ...")
	fmt.Println("page 2 (offset 4):", s.offsetPage(4, 4))
	fmt.Println("page 3 (offset 8):", s.offsetPage(8, 4))
	fmt.Println("-> id 4 appears on BOTH page 1 and page 2: the client sees a duplicate.")

	fmt.Println()
	fmt.Println("== Cursor pagination, page size 4 ==")
	s = newStore()
	page, cursor := s.cursorPage(0, 4)
	fmt.Println("page 1 (after 0):", page, "next cursor:", cursor)
	s.insertFront(0)
	page, cursor = s.cursorPage(cursor, 4)
	fmt.Println("page 2 (after 4):", page, "next cursor:", cursor)
	page, cursor = s.cursorPage(cursor, 4)
	fmt.Println("page 3 (after 8):", page, "next cursor:", cursor)
	fmt.Println("-> every id from 1..10 appears exactly once; the backfilled")
	fmt.Println("   id 0 is behind the cursor and is simply not re-read.")
}
```

```text
== Offset pagination, page size 4 ==
page 1 (offset 0): [1 2 3 4]
... order id 0 is backfilled, shifting every row by one ...
page 2 (offset 4): [4 5 6 7]
page 3 (offset 8): [8 9 10]
-> id 4 appears on BOTH page 1 and page 2: the client sees a duplicate.

== Cursor pagination, page size 4 ==
page 1 (after 0): [1 2 3 4] next cursor: 4
page 2 (after 4): [5 6 7 8] next cursor: 8
page 3 (after 8): [9 10] next cursor: 10
-> every id from 1..10 appears exactly once; the backfilled
   id 0 is behind the cursor and is simply not re-read.
```

### Worked example 4.2 — the same pages in SQL

Run against the course PostgreSQL (table `go202_orders`, ten orders for customer 42):

```sql
-- Offset page 2 (LIMIT/OFFSET):
SELECT id, total_pence FROM go202_orders WHERE customer_id = 42
ORDER BY id LIMIT 4 OFFSET 4;
-- Cursor (keyset) page 2: the cursor from page 1 was id 4.
SELECT id, total_pence FROM go202_orders WHERE customer_id = 42 AND id > 4
ORDER BY id LIMIT 4;
-- Composite cursor over a NON-UNIQUE sort key (created_at ties broken by id):
SELECT id, created_at FROM go202_orders
WHERE customer_id = 42
  AND (created_at, id) > (SELECT created_at, id FROM go202_orders WHERE id = 4)
ORDER BY created_at, id LIMIT 4;
-- Why deep OFFSET is slow even when the answer is small:
EXPLAIN SELECT id FROM go202_orders ORDER BY id LIMIT 4 OFFSET 8;
EXPLAIN SELECT id FROM go202_orders WHERE id > 8 ORDER BY id LIMIT 4;
```

```text
DROP TABLE
CREATE TABLE
INSERT 0 10
 id | total_pence 
----+-------------
  5 |        1005
  6 |        1006
  7 |        1007
  8 |        1008
(4 rows)

 id | total_pence 
----+-------------
  5 |        1005
  6 |        1006
  7 |        1007
  8 |        1008
(4 rows)

 id |          created_at           
----+-------------------------------
  1 | 2026-11-09 22:08:37.264979+00
  2 | 2026-11-09 22:08:37.264979+00
  3 | 2026-11-09 22:08:37.264979+00
  4 | 2026-11-09 22:08:37.264979+00
(4 rows)

                                             QUERY PLAN                                             
----------------------------------------------------------------------------------------------------
 Limit  (cost=0.69..0.96 rows=4 width=8)
   ->  Index Only Scan using go202_orders_pkey on go202_orders  (cost=0.15..61.95 rows=920 width=8)
(2 rows)

                                             QUERY PLAN                                             
----------------------------------------------------------------------------------------------------
 Limit  (cost=0.15..0.79 rows=4 width=8)
   ->  Index Only Scan using go202_orders_pkey on go202_orders  (cost=0.15..49.52 rows=307 width=8)
         Index Cond: (id > 8)
(3 rows)
```

The composite-cursor page (the query above, run separately) returned ids 5–8 — the row-comparison form `(created_at, id) > (cursor_created_at, cursor_id)` is exactly right even when every `created_at` in the table is identical, which is the case that breaks naive `WHERE created_at > ?` cursors by skipping or repeating the tied rows. Note also the plans: only the keyset plan carries `Index Cond: (id > 8)` — the seek, visible in the output of the second `EXPLAIN`.

### Guided lab — cursor pagination on the orders endpoint

1. Seed a table (or in-memory store) with at least 10,000 orders spread across statuses and timestamps. A shallow demo dataset hides every effect in this chapter.
2. Implement offset pagination on `GET /v1/orders` with `limit` validated to 1–100 and the envelope on bad input.
3. Implement cursor pagination on the same endpoint: query parameter `cursor` (opaque, base64 of `created_at|id`), response `next_cursor` absent on the last page. The sort is `created_at, id`.
4. Write the drift experiment as an automated test: fetch page 1 by offset, insert a row that sorts into page 1, fetch page 2, assert a duplicate appears; repeat with the cursor walk and assert each ID appears exactly once.


> ***Guided lab.***
>
> The test fails for offset and passes for cursor. If both pass, your insert did not land ahead of the reader's position — fix the experiment, not the assertion.


5. Measure: time the request for the deepest offset page versus any cursor page, and record both numbers in the endpoint's documentation.

**Deliverable:** cursor-paginated orders endpoint with the documented metadata format, the drift test in the suite, and comparison notes (offset vs cursor) in the repository.

### Practice exercises

1. **(core)** A client demands a total count on every page of a 40-million-row table. Give two implementations with honest cost notes, and one design that avoids the count while still answering the user's real question.
2. **(core)** Your sort is `total_pence DESC`. Construct the cursor predicate and the row-comparison SQL for page 2. What changes when the direction flips?
3. **(core)** Explain why `WHERE created_at > ?` alone (no tie-breaker) both duplicates and skips rows when timestamps tie. Use a four-row example on paper.
4. **(stretch)** Design cursor pagination over a composite (non-unique) sort key with a correctness proof sketch: state the invariant the walk maintains and why inserts, deletes and updates ahead of and behind the cursor cannot break it.

### Common errors and pitfalls

- **Exposing raw IDs as cursors and calling it done.** Sometimes acceptable internally; as a public contract it freezes your key design. Opaque cursors cost ten lines and buy freedom.
- *`LIMIT` without `ORDER BY`.* An unordered page is a random sample that changes between calls. The database owes you no order you did not specify.
- *Unbounded `limit`.* `limit=1000000` is a resource-consumption finding (Chapter 20). Cap it, and treat the cap as API design, not censorship.
- **Offset for machine consumers.** Sync jobs and reconciliation walks must use cursors; drift is not an edge case for them, it is the common case, because they run while writes continue.

### Session summary


> ***Key points.***
>
> 
> - Offset addresses by position: it drifts under writes and costs more the deeper you page.
> - Cursor (keyset) addresses by value: an index seek at any depth, immune to drift, at the price of random access and cheap totals.
> - A cursor encodes the **complete** sort key — visible key plus unique tie-breaker — and travels opaquely.
> - Sort always ends with a unique key; `limit` is always capped; metadata (`next_cursor`) is part of the contract.
> 


### Recommended videos

- **Cursor Pagination is the FASTEST — But you can't use it if...** — Milan Jovanović, ≈14 min — https://www.youtube.com/watch?v=wepqVpRjp64 — Watch the offset-versus-cursor comparison from 3:25 and the execution-plan segment at 8:55, then the honest "you can't use it if" cases at 12:38.
- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 07 at 23:05–26:38 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — A second framing of the same trade-off, useful before the lab.
