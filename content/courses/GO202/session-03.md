## Chapter 3 — Representations, filtering and query design

**Objectives.** Design query parameters for filtering and selection; control response shape without proliferating endpoints. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### Where a parameter lives says what it is

HTTP gives a request four places to carry data, and each has a meaning your design should respect. The **path** identifies the resource (`/v1/orders/1001`). The **query string** selects, filters, sorts and pages within a collection (`?status=paid&sort=-created_at`) — it refines the resource, it does not change its identity, which is why query strings are right for filters and wrong for required identifiers. **Headers** carry metadata about the request itself (authentication, content negotiation, idempotency keys). The **body** carries the representation being created or changed, on methods that have one. Putting a filter in a POST body "because it's complex" breaks caching, bookmarking and every generic tool; putting the resource ID in a header breaks the URL-as-identity idea entirely.

#### Filters are an allow-list, not a passthrough

A list endpoint typically offers exact filters (`category=oils`), ranges (`min_price=100&max_price=900`), and search. The dangerous implementation is the helpful one: iterate over the query parameters and turn each into a column condition. Two failures follow. First, **injection surface**: a parameter named after a column you did not mean to expose — above all a sort key concatenated into `ORDER BY`, which parameter binding cannot protect because identifiers are not values. Second, **exposure**: clients begin filtering on internal fields (`cost_price`, `supplier_id`, `flagged=true`) and your internal model becomes a public contract by accident.

The rule, applied in the worked example and everywhere in this course: every filterable field, sortable field and selectable field is on an explicit allow-list, and anything else is rejected with a 400. Rejecting — rather than silently ignoring — matters: a client filtering on a misspelt field and getting unfiltered results will make business decisions on wrong data and blame the API correctly.

#### Field selection and representation shape

Different consumers need different slices: a list view wants `id, name, price`; a detail view wants everything public. Field selection (`?fields=name,price_pence`) lets one endpoint serve both without leaking by default — but note that it operates on the **already-public** representation. It is a bandwidth tool, not a security boundary; Chapter 19 shows the real boundary (DTOs) and why confusing the two is an OWASP finding. Embedding related resources (`?embed=items`) versus linking to them is the same trade-off at one remove: embedding saves round trips and bloats every response; linking keeps representations lean and costs requests. Default to linking; embed only where a measured client workflow demands it.

#### Content negotiation, briefly

`Accept` and `Content-Type` exist so one URL can serve several representations. A JSON API mostly needs the discipline's floor: honour `Content-Type` on writes (Chapter 7 enforces it), return `application/json` (or `application/problem+json` for errors), and answer `406`/`415` rather than guessing when a client asks for something you do not speak. CSV export, if it ever arrives, is a separate representation negotiated the same way — not a separate "download" endpoint with its own rules.

### Worked example 3.1 — allow-listed filtering, sorting and field selection

```go
// Chapter 3, worked example 1: allow-listed filtering, sorting and
// field selection on the product list. Anything off the allow-list is
// rejected — never passed through to a query.
package main

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type product struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	PricePence int    `json:"price_pence"`
	CostPence  int    `json:"-"` // internal: never serialised
}

var products = []product{
	{1, "Palm Oil 500ml", "oils", 349, 210},
	{2, "Palm Oil 1L", "oils", 599, 360},
	{3, "Cocoa Butter 200g", "butters", 899, 540},
	{4, "Shea Butter 200g", "butters", 799, 470},
	{5, "Soap Bars (4)", "soap", 499, 260},
}

var filterAllow = map[string]bool{"category": true, "min_price": true, "max_price": true}
var sortAllow = map[string]bool{"price_pence": true, "name": true, "id": true}
var fieldAllow = map[string]bool{"id": true, "name": true, "category": true, "price_pence": true}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.GET("/v1/products", func(c *gin.Context) {
		// Reject unknown query parameters outright: a client asking
		// for a filter we do not support gets a 400, not silence.
		for k := range c.Request.URL.Query() {
			if !filterAllow[k] && k != "sort" && k != "fields" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported query parameter: " + k})
				return
			}
		}
		out := make([]product, len(products))
		copy(out, products)
		if cat := c.Query("category"); cat != "" {
			f := out[:0]
			for _, p := range out {
				if p.Category == cat {
					f = append(f, p)
				}
			}
			out = f
		}
		if v := c.Query("min_price"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "min_price must be an integer (pence)"})
				return
			}
			f := out[:0]
			for _, p := range out {
				if p.PricePence >= n {
					f = append(f, p)
				}
			}
			out = f
		}
		sortKey := c.DefaultQuery("sort", "id")
		if !sortAllow[sortKey] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported sort field: " + sortKey})
			return
		}
		sort.SliceStable(out, func(i, j int) bool {
			switch sortKey {
			case "price_pence":
				return out[i].PricePence < out[j].PricePence
			case "name":
				return out[i].Name < out[j].Name
			default:
				return out[i].ID < out[j].ID
			}
		})
		// Field selection: build maps containing only requested,
		// allow-listed fields.
		if fields := c.Query("fields"); fields != "" {
			want := strings.Split(fields, ",")
			for _, f := range want {
				if !fieldAllow[f] {
					c.JSON(http.StatusBadRequest, gin.H{"error": "unknown field: " + f})
					return
				}
			}
			rows := make([]map[string]any, 0, len(out))
			for _, p := range out {
				m := map[string]any{}
				for _, f := range want {
					switch f {
					case "id":
						m["id"] = p.ID
					case "name":
						m["name"] = p.Name
					case "category":
						m["category"] = p.Category
					case "price_pence":
						m["price_pence"] = p.PricePence
					}
				}
				rows = append(rows, m)
			}
			c.JSON(http.StatusOK, gin.H{"data": rows})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": out})
	})
	_ = r.Run("127.0.0.1:8103")
}
```

Study the order of defences in the handler. Unknown parameters are rejected **before** any filtering happens — including the plausible-looking `admin=true` in the traffic below. Sort keys are checked against the allow-list because a sort key is destined for `ORDER BY`, where bound parameters cannot save you. The stored product carries a `CostPence` field tagged `json:"-"`: it exists in the domain and can never leave in a response, selected or not.

```text
$ GET /v1/products?category=oils&sort=price_pence
{"data":[{"id":1,"name":"Palm Oil 500ml","category":"oils","price_pence":349},{"id":2,"name":"Palm Oil 1L","category":"oils","price_pence":599}]}
$ GET /v1/products?fields=name,price_pence
{"data":[{"name":"Palm Oil 500ml","price_pence":349},{"name":"Palm Oil 1L","price_pence":599},{"name":"Cocoa Butter 200g","price_pence":899},{"name":"Shea Butter 200g","price_pence":799},{"name":"Soap Bars (4)","price_pence":499}]}
$ GET /v1/products?sort=cost_pence (internal field — rejected)
HTTP/1.1 400 Bad Request
{"error":"unsupported sort field: cost_pence"}
$ GET /v1/products?admin=true (unknown parameter — rejected)
{"error":"unsupported query parameter: admin"}
$ GET /v1/products?min_price=abc
{"error":"min_price must be an integer (pence)"}
```

### Guided lab — filtering for products and orders

1. Port the allow-list pattern to the capstone's products endpoint: filters `category`, `min_price`, `max_price`; sorts `price_pence`, `name`, `id`; field selection over the public fields.
2. Add filtering to the orders list endpoint: `status` (exact, validated against the status enum from the contract) and `placed_after`/`placed_before` (RFC 3339 timestamps; a malformed timestamp is a 400 with the envelope from Chapter 2).
3. Write tests for the **rejections**: unknown parameter, non-allow-listed sort, malformed range value, unknown selected field. Each asserts status 400 and error code.


> ***Guided lab.***
>
> Four rejection tests pass. A rejection that is only checked by eye in curl is a rejection that will silently vanish in a refactor.


4. Sort stability: add a secondary key (unique ID) to every sort in both endpoints, and write one sentence in the endpoint documentation saying why (Chapter 4 makes the reason concrete).

**Deliverable:** filtering and field selection on two list endpoints, with rejection tests in the suite.

### Practice exercises

1. **(core)** A client asks for `?sort=price_pence; DROP TABLE products--`. Trace exactly where this value goes in Worked example 3.1 and explain why it is harmless there — and in what kind of implementation it would not be.
2. **(core)** Design the query interface for a "search orders" endpoint combining a free-text term, a status set, and a total range. Decide which parts are query parameters and defend each placement.
3. **(core)** Your product manager wants `?fields=*,cost_pence` supported "for the internal dashboard". Write the refusal, citing the mechanism that makes it dangerous, and propose the correct alternative.
4. **(stretch)** Implement prefix search on product names (`name_prefix=`) with correct behaviour for Unicode input, and state what index PostgreSQL would need for it to stay fast at a million rows (GO201 has prepared you for the conversation).

### Common errors and pitfalls

- **Silently ignoring unknown parameters.** Typos become silent wrong answers. Reject loudly with a 400.
- **Binding query parameters into a struct with column tags and passing it to the query builder.** This is passthrough with extra steps; the allow-list must be a list you wrote, not a reflection of the request.
- **Sorting without a tie-breaker.** Equal sort keys return in arbitrary order, which pages and tests experience as nondeterminism. Always end the sort with a unique key.
- **Treating field selection as access control.** `fields` chooses among public fields. If a field must not be selectable by some callers, that is authorisation (Chapter 13/14), not representation design.

### Session summary


> ***Key points.***
>
> 
> - Path identifies, query selects, headers annotate, body represents.
> - Every filter, sort and selectable field is allow-listed; anything else is a 400, never a passthrough and never silently ignored.
> - Sort keys are injection surface (they reach `ORDER BY` as identifiers) and always end with a unique tie-breaker.
> - Field selection shapes the public representation; it is not a security boundary.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 08 at 26:38–30:29 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch lesson 08 for filtering, sorting and field selection presented as one design problem, and compare its parameter choices with this chapter's allow-list rule.
