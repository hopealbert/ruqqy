## Chapter 1 — REST design: resources, methods, status codes

**Objectives.** Model a domain as resources; apply method semantics (safe, idempotent) deliberately; choose status codes that carry meaning. **Time budget:** 2 hours — theory and worked example ≈45 minutes, guided lab ≈60 minutes, exercises ≈15 minutes (finish as homework if needed).

### Theory

#### Resources are nouns; the method is the verb

A REST API exposes **resources** — things with identity — at URLs, and acts on them with the small, fixed vocabulary of HTTP methods. The URL names the thing (`/v1/orders/1001`); the method says what to do with it. The moment a URL contains a verb — `/createOrder`, `/getOrdersByCustomer`, `/cancelOrder?id=7` — the design has slipped into RPC wearing a REST costume, and you lose everything the uniformity buys: caches, generic tooling, retry logic and client intuition all key off method + resource, not off your invented verbs.

Two levels of nesting is the practical ceiling. `/v1/customers/42/orders` is defensible (orders **of** a customer); `/v1/customers/42/orders/1001/items/3/reviews` is a query disguised as a path — flatten it to `/v1/reviews?order_item=3`.

#### Safe and idempotent are different promises

A method is **safe** if it does not change server state: GET and HEAD. A method is **idempotent** if repeating it has the same effect as doing it once: GET, PUT and DELETE are idempotent; POST is not; PATCH is not guaranteed to be. This is not pedantry — it is the contract that makes retries safe. Networks drop responses, not just requests: when a client times out on `POST /v1/orders` it cannot know whether the order was placed, and a blind retry can place it twice (Chapter 1's lab adds a `client_ref` conflict rule as a first defence; idempotency keys return in later courses). When a client times out on `DELETE /v1/orders/1001`, retrying is free of risk precisely because DELETE is idempotent — the worked example shows both attempts returning the same success.

PUT replaces a resource **entirely**: fields you omit are cleared, not preserved. PATCH applies a partial change. Confusing them is a data-loss bug wearing a design hat.

#### Status codes are the first thing every client reads

Generic clients — retry policies, load balancers, monitoring, other people's SDKs — read the status code before they ever parse your body. An API that answers `200 OK` with `{"error": "..."}` inside has lied to every one of them. The codes this API actually uses:


| **201 Created** | A POST (or PUT) created a resource. Send a `Location` header with the new resource's URL, and usually its representation in the body. |
| --- | --- |
| **200 OK** | A successful read or action with a body. |
| **204 No Content** | Success with deliberately no body — the natural answer to DELETE. |
| **400 Bad Request** | The request itself is malformed: unreadable JSON, wrong types, an unparseable parameter. The client must fix its syntax. |
| **401 Unauthorized** | No valid authentication. (The name is historical: it means **unauthenticated**.) |
| **403 Forbidden** | Authenticated, but not permitted. Chapter 13 complicates this choice deliberately. |
| **404 Not Found** | No such resource — or a resource this caller may not learn exists. |
| **409 Conflict** | The request clashes with current server state: a duplicate unique reference, a version clash. |
| **422 Unprocessable Content** | Well-formed request, semantically invalid: negative totals, impossible dates. (RFC 9110 renamed 422's phrase from "Entity" to "Content"; the meaning is unchanged.) |
| **429 Too Many Requests** | Rate limited; pair with `Retry-After` (Chapter 21). |
| **500 Internal Server Error** | Your fault, no detail owed to the client. Never dress a client error up as a 500, and never return 200 for one either. |


Notice the split between 400 and 422: **syntax** versus **semantics**. A body that is not JSON at all is a 400. A body that is perfect JSON describing an impossible order is a 422. Clients handle them differently (one is a bug in their serialiser, the other is a user-facing validation failure), and so should you.

### Worked example 1.1 — an orders endpoint that tells the truth

This small Gin service implements the conventions above on the capstone's orders resource, including idempotent DELETE and a 409 on a duplicated client reference. The full program was compiled and run on Go 1.27.3; the session below it is the real traffic.

```go
// Chapter 1, worked example 1: status codes that carry meaning, on a
// small slice of the e-commerce order system.
package main

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

type order struct {
	ID       string `json:"id"`
	Customer string `json:"customer"`
	Total    int    `json:"total_pence"`
}

var (
	mu     sync.Mutex
	orders = map[string]order{}
	nextID = 1000
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	r.POST("/v1/orders", func(c *gin.Context) {
		var in struct {
			Customer string `json:"customer"`
			Total    int    `json:"total_pence"`
			Ref      string `json:"client_ref"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "malformed JSON body"})
			return
		}
		if in.Customer == "" || in.Total <= 0 {
			// Well-formed JSON, semantically invalid: 422, not 400.
			c.JSON(http.StatusUnprocessableEntity,
				gin.H{"error": "customer is required and total_pence must be positive"})
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if in.Ref != "" {
			for id, o := range orders {
				if refs[id] == in.Ref {
					// Same client reference submitted twice: conflict
					// with the resource that already exists.
					c.Header("Location", "/v1/orders/"+o.ID)
					c.JSON(http.StatusConflict, gin.H{"error": "client_ref already used"})
					return
				}
			}
		}
		nextID++
		o := order{ID: strconv.Itoa(nextID), Customer: in.Customer, Total: in.Total}
		orders[o.ID] = o
		refs[o.ID] = in.Ref
		// 201 + Location tells the client exactly where the new
		// resource lives; the body echoes its representation.
		c.Header("Location", "/v1/orders/"+o.ID)
		c.JSON(http.StatusCreated, o)
	})

	r.GET("/v1/orders/:id", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		o, ok := orders[c.Param("id")]
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusOK, o)
	})

	// DELETE is idempotent: deleting twice gives 204 both times.
	r.DELETE("/v1/orders/:id", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		delete(orders, c.Param("id"))
		delete(refs, c.Param("id"))
		c.Status(http.StatusNoContent)
	})

	_ = r.Run("127.0.0.1:8101")
}

var refs = map[string]string{}
```

Reading notes. The handler checks **syntax before semantics**: `ShouldBindJSON` failure is a 400, while a parsed body with a non-positive total is a 422 — the two failure kinds never share a code. Creation returns `201` **and** a `Location` header; the client never has to guess where its order went. The duplicate-`client_ref` case returns `409` with a `Location` pointing at the order that already exists, so a retried submission can reconcile instead of duplicating. DELETE removes if present and answers `204` either way: idempotent by construction.

Captured traffic against the running server:

```text
$ POST /v1/orders (valid)
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Location: /v1/orders/1001
Date: Mon, 09 Nov 2026 21:39:58 GMT
Content-Length: 49

{"id":"1001","customer":"ada","total_pence":2599}
$ POST same client_ref again
HTTP/1.1 409 Conflict
Content-Type: application/json; charset=utf-8
Location: /v1/orders/1001
Date: Mon, 09 Nov 2026 21:39:59 GMT
Content-Length: 35

{"error":"client_ref already used"}
$ GET /v1/orders/1001
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Mon, 09 Nov 2026 21:39:59 GMT
Content-Length: 49

{"id":"1001","customer":"ada","total_pence":2599}
$ GET /v1/orders/9999
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8
Date: Mon, 09 Nov 2026 21:39:59 GMT
Content-Length: 27

{"error":"order not found"}
$ POST semantically invalid (negative total)
HTTP/1.1 422 Unprocessable Entity
Content-Type: application/json; charset=utf-8
Date: Mon, 09 Nov 2026 21:39:59 GMT
Content-Length: 65

{"error":"customer is required and total_pence must be positive"}
$ POST malformed JSON
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Date: Mon, 09 Nov 2026 21:39:59 GMT
Content-Length: 31

{"error":"malformed JSON body"}
$ DELETE /v1/orders/1001 (twice)
204
204
```

Read the DELETE pair at the end twice. The second delete is not an error and not a lie: the post-state the client asked for — "this order does not exist" — holds, so `204` holds. That is idempotency doing its job.

### Guided lab — rebuild the capstone's endpoint inventory

You inherit, from GO106, a working but sloppy endpoint list for the e-commerce order system. Redesign it.

1. List the domain's resources (orders, products, users, carts, cart items, payments). For each, write its collection URL and item URL. **Checkpoint:** every URL is a noun; nesting never exceeds two levels.


> ***Guided lab.***
>
> No URL contains a verb. If you wrote one, rename the resource, not the method.


2. For each resource, fill in the method table: which of GET (collection), GET (item), POST, PUT, PATCH, DELETE exist, and — for each — the success status code and the three most likely error codes.
3. Take the existing sloppy routes (`POST /createOrder`, `GET /getOrder?id=`, `POST /orders/cancel`) and map each to your design. Note what clients of the old routes would have to change.
4. Implement the status-code conventions from Worked example 1.1 in the capstone service for products and orders: 201 + `Location` on create, 204 on delete, 422 on semantically invalid input, 400 on malformed input.
5. Deliberately trigger each code with curl and save the transcript; it is evidence for the Week 1 milestone.


> ***Guided lab.***
>
> Your transcript shows 200, 201, 204, 400, 404, 409 and 422 — each produced by the request that is **supposed** to produce it, not by accident.


**Deliverable:** the endpoint inventory for the capstone API — method, URI, success code and error codes per route — committed alongside the service.

### Practice exercises

1. **(core)** A colleague's API returns `200` with `{"success": false}` for a failed login, `404` for a validation failure, and `500` when a product is out of stock. Rewrite each response with the correct status code and justify each choice in one sentence.
2. **(core)** Design the method table for a `carts` resource and its `items` sub-resource, including what happens on `DELETE /v1/carts/12/items/3` when the cart exists but the item does not.
3. **(core)** Explain, with a concrete timeline of two requests, why a retried `POST /v1/payments` can double-charge but a retried `PUT /v1/customers/42/address` cannot double-apply.
4. **(stretch)** Your API must let a client ask "has this order been paid?" Design it without a verb URL. Then design the "cancel this order" action, and defend your choice between `DELETE`, `PATCH` with a status field, and a sub-resource — there is a real argument for each.

### Common errors and pitfalls

- **200 for everything.** Usually caused by a framework default plus a `success` boolean in the body. Every generic tool between you and your client — proxies, retries, alerts — is now blind.
- **404 for validation failures.** "Order not found" and "your order is nonsense" are different sentences. Validation is 400/422; absence is 404.
- **Returning the deleted resource with 200 instead of 204.** Acceptable if consistent — but then DELETE is no longer trivially idempotent-looking to clients, and you must document it. Pick deliberately.
- **Verbs sneaking back in.** `/v1/orders/1001/cancelOrder` — the tell is a URL that only makes sense with one method. That shape is a sub-resource (`/v1/orders/1001/cancellation`) or a state change (`PATCH` with `status`), each with trade-offs you should be able to state.

### Session summary


> ***Key points.***
>
> 
> - URLs name resources (nouns, ≤2 levels of nesting); methods supply the verb.
> - Safe ≠ idempotent. Idempotency is what makes retries safe; POST is the odd one out.
> - Status codes are a contract read by machines first: 201 + `Location` for creation, 204 for body-less success, 400 for syntax, 422 for semantics, 409 for state conflicts, never 200 for an error.
> 


### Recommended videos

- **REST API Design: Everything You Need to Build APIs Clients Can Trust** — sokurenko.dev, ≈3 min — https://www.youtube.com/watch?v=BzpcPezUFQw — Watch for the method/idempotency segment from 0:50 and the status-code rules at 2:00; it compresses this whole chapter into three minutes.
- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 05 at 15:20–19:16 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch lesson 05 for a second pass over resource modelling and URI design, and lesson 01 (0:55) for the statelessness mental model.
