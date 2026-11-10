## Chapter 12 — Sessions vs JWT: choosing, and versioning the API

**Objectives.** Evaluate session versus JWT architectures for concrete systems; apply an API versioning strategy to the capstone. **Time budget:** 2 hours — theory ≈45 minutes, worked example and lab ≈75 minutes.

### Theory

#### The decision, axis by axis

You now own both mechanisms, so the choice can be made on evidence instead of fashion. The axes that actually discriminate:


| **Axis** | **Sessions (Ch. 9)** | **JWT access + refresh (Ch. 11)** |
| --- | --- | --- |
| Revocation | Immediate: delete the record. | Access tokens live until expiry; denylist adds machinery. |
| Server cost per request | One store lookup. | Signature check only (plus denylist lookup if you need logout). |
| Scaling shape | Any instance can serve any request **via the shared store**. | Any instance verifies independently — the classic microservices argument (GO204). |
| Client types | Natural for browsers (cookies). | Natural for mobile/CLI/partner clients (header). |
| Data freshness | Role/permission changes apply at the next request. | Claims are as-of-issuance until refresh. |
| Failure mode | Store down = auth down. | Signing-key compromise = minting power until rotation propagates. |


Hybrids are legitimate and common: sessions for the first-party web app, JWTs for the public API and mobile clients, one identity behind both. What is not legitimate is choosing by slogan ("stateless scales", "sessions are old-fashioned"). Write the decision down — the lab produces an **architecture decision record** (ADR): context, options, decision, consequences. GO203 will hold you to it.

For the capstone, this course's recommendation: keep **both** — the web storefront uses sessions; the public API (and everything GO204 builds) uses JWT access + rotating refresh — because the capstone must demonstrate the choice is per-consumer, not per-company. Your ADR may conclude otherwise; it must argue, not assert.

#### Versioning: the other promise you cannot unmake

An API version is a promise that a contract shape will keep working. The strategies: **URI path** (`/v1/orders`) — visible, cache-friendly, trivially routable, and the choice of most public APIs including this course's; **header/media-type** (`Accept: application/vnd.shop.v2+json`) — keeps URLs pure, makes ad-hoc testing and logging harder, and is routinely forgotten by clients; **no versioning, only compatible change** — the discipline of never breaking anything (additive-only fields, tolerant readers), which works until the day it cannot and you version in a panic. Whatever the mechanism, the rules of compatible change matter more: adding optional fields is safe; removing, renaming or re-typing is breaking; tightening validation is breaking (Chapter 7's boundary cuts both ways); changing an error's `code` is breaking for every client that branches on it.

Deprecation is a process, not an event: announce (the `Deprecation` header, RFC 9745, marks when a resource was deprecated), give a horizon (the `Sunset` header, RFC 8594, states when it will be removed), point at the successor (`Link: rel="successor-version"`), and measure usage before removal. The worked example shows all three headers on a live route.

### Worked example 12.1 — two versions, one deprecation

```go
// Chapter 12, worked example 1: URI major versioning. /v1 stays frozen
// for existing clients; /v2 adds a field. A deprecated route carries
// Deprecation and Sunset headers so clients can plan migration.
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type orderV1 struct {
	ID         int `json:"id"`
	TotalPence int `json:"total_pence"`
}

type orderV2 struct {
	orderV1
	Currency string `json:"currency"` // v2-only addition
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	r.GET("/v1/orders/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, orderV1{ID: 1001, TotalPence: 2599})
	})
	r.GET("/v2/orders/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, orderV2{orderV1: orderV1{ID: 1001, TotalPence: 2599}, Currency: "GBP"})
	})
	// Legacy route kept alive for one release with explicit signals:
	// Deprecation (RFC 9745) says WHEN it was deprecated; Sunset
	// (RFC 8594) says when it will be removed.
	r.GET("/orders/:id", func(c *gin.Context) {
		c.Header("Deprecation", "Sat, 01 Nov 2026 00:00:00 GMT")
		c.Header("Sunset", "Sat, 01 May 2027 00:00:00 GMT")
		c.Header("Link", "</v1/orders/"+c.Param("id")+">; rel=\"successor-version\"")
		c.JSON(http.StatusOK, orderV1{ID: 1001, TotalPence: 2599})
	})
	_ = r.Run("127.0.0.1:8112")
}
```

```text
$ v1 client view
{"id":1001,"total_pence":2599}
$ v2 client view (extra field is additive for v2 only)
{"id":1001,"total_pence":2599,"currency":"GBP"}
$ legacy unversioned route — note the headers
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Deprecation: Sat, 01 Nov 2026 00:00:00 GMT
Link: </v1/orders/1001>; rel="successor-version"
Sunset: Sat, 01 May 2027 00:00:00 GMT
Date: Mon, 09 Nov 2026 21:55:15 GMT
Content-Length: 30
```

Note what v2's change is: **additive** (a new field), served at a new path, with v1 byte-for-byte unchanged. That combination — additive change, separate path — is the conservative default: old clients are provably unaffected because their code path was never edited. The legacy unversioned route shows the deprecation triple on the wire: `Deprecation` (when it was deprecated), `Sunset` (when it goes away), and a `Link` to the successor.

### Guided lab — the ADR and the versioned capstone

1. Write the capstone's authentication ADR (`docs/adr/0001-authentication-model.md`): context (consumers, revocation needs, deployment shape), the options with the axis table applied to **this** system, your decision, and the consequences you accept. Two pages maximum; assertions without reasons are returned unmarked.
2. Confirm `/v1` prefixing across the whole capstone surface (the contract from Chapter 5 already declares it — make the running service match, and let Chapter 20's inventory diff prove it).
3. Implement the deprecation mechanism: middleware that stamps `Deprecation`, `Sunset` and `Link` onto routes marked deprecated in one configuration place. Apply it to one genuinely legacy route of your choosing.
4. Compatibility regression: write a test that pins v1 responses for the core resources (status, shape, error codes) and add a v2-only field to one resource; the v1 tests must pass **unmodified**.


> ***Guided lab.***
>
> The v1 test file's diff in this lab's commit is empty. That emptiness is the deliverable's strongest evidence.


5. Add the deprecation policy to the API documentation: minimum support window after a `Sunset` is announced, and how consumers are notified besides the headers.

**Deliverable:** the auth ADR, plus the versioned capstone API with compatibility tests and a live deprecated route.

### Practice exercises

1. **(core)** A payments partner integrates server-to-server and must have immediate revocation when an employee leaves. Sessions or JWT? Defend with two axes, and name what you give up.
2. **(core)** Classify each change as compatible or breaking for a tolerant JSON client: new optional response field; new **required request** field; a field's values gain a new enum member; an error's HTTP status changes 400 → 422; response field renamed with the old name kept as an alias for one release.
3. **(core)** Your API has no versions and a breaking change is now unavoidable. Write the migration plan: mechanism, timeline with `Deprecation`/`Sunset` dates, and the metric that tells you removal is safe.
4. **(stretch)** Argue the other side: write the ADR for a fictional competitor who chose header versioning, steelmanning it — then write the rebuttal paragraph for your own ADR's appendix.

### Common errors and pitfalls

- **Choosing auth by fashion.** The axis table exists so the decision survives review. "Industry standard" is not an axis.
- **Versioning everything per-endpoint.** Versions are per-API-surface. `/v1/orders` next to `/v3/users` is a confession that no one is steering.
- **Breaking changes labelled as bug fixes.** Tightening validation, changing an error code, removing a field "nobody uses" (you measured?) — all breaking. The sunset process is how adults break things.
- **Deprecating without measuring.** A route with three enterprise callers is not unused because your dashboard's default view rounds it to zero.

### Session summary


> ***Key points.***
>
> 
> - Sessions vs JWT is decided per consumer on revocation, freshness, client type and failure modes — and recorded in an ADR, not by slogan.
> - Hybrids (sessions for the web app, JWT for API/mobile) are normal engineering.
> - URI major versioning + additive changes keep old clients provably untouched; the contract declares the version.
> - Deprecation is a process with headers (`Deprecation`, `Sunset`, `Link`), a horizon, and usage measurement before removal.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lessons 06 at 19:16–23:05 and 23 at 1:23:30–1:27:08 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch lesson 06 for versioning strategies argued against each other, and lesson 23 for the backward-compatibility rules this chapter applies.
