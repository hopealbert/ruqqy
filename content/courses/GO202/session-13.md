## Chapter 13 — Authorisation: roles, ownership, and BOLA

**Objectives.** Distinguish authentication from authorisation in code; implement ownership checks that prevent broken object-level authorisation (BOLA/IDOR). **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### The gap where the breaches live

Authentication answers "who are you?" Authorisation answers "may you do this to that?" The industry's most damaging API failures live in the gap: a perfectly authenticated user, a valid token, a correct password — and an endpoint that never asks the second question. The OWASP API Security Top 10 has ranked **Broken Object Level Authorization** (BOLA, also called IDOR) at number 1 in both its 2019 and 2023 editions, ahead of every cryptographic failure, because it is everywhere and it is simple: the client supplies an object ID, the server fetches the object, nobody checks that the object belongs to the caller. `GET /v1/orders/1002` with order 1002 belonging to someone else is the entire attack. No tooling exploits it; a changed number in a URL exploits it.

#### Models, and when each fits

**Ownership** is the baseline for user-scoped resources: a customer may act on objects whose owner is them. Most BOLA defence is ownership checks, consistently applied. **Role-based access control** (RBAC) layers coarse permissions on top: customers, staff, admins differ in kind, not in identity — staff may **view** all orders (support work) without being able to **cancel** them. **Attribute-based** rules (this staff member, this region, this order state) refine further and are justified only when the business genuinely speaks that way; every model you add is audit surface. This course's capstone uses roles + ownership, which covers the overwhelming majority of real APIs.

#### Placement is the whole game

Checks fail by geography. A check in the **handler** is forgotten by the next handler; a check on **some** paths to the data is routed around by the other paths (the batch endpoint, the export, the nested route). The reliable placement is the **service layer**, at the point where the object is loaded: `orders.get(principal, id)` takes the caller's identity as a mandatory parameter and returns "not visible" for objects the caller may not see — so there exists no code path that fetches an order without deciding. Signature design enforces architecture: a service method that **can** be called without a principal eventually will be.

Related decision: when the object exists but is not yours, answer **404**, not 403. A 403 confirms the object exists and invites enumeration; a 404 makes "not yours" indistinguishable from "does not exist", which is why existence-hiding is the API default for owner-scoped resources. (For purely role-gated **areas** — an admin console a customer should not use — 403 is honest and appropriate: the resource class is public knowledge, the permission is the point.)

**Deny by default** completes the posture: a route with no explicit authorisation decision is denied, not open. New endpoints should fail closed when a developer forgets the check — Chapter 14 builds the route-table audit that proves none was forgotten.

### Worked example 13.1 — BOLA, attacked and defended

The service below takes the principal as a mandatory argument; handlers merely authenticate. Demo tokens are minted openly (this chapter isolates authorisation; Chapters 9/11 own authentication) — the attacks use a **legitimate** token for the wrong user, which is precisely BOLA's shape.

```go
// Chapter 13, worked example 1: authorisation enforced in the service
// layer. Handlers authenticate; only the service decides whether this
// subject may touch this object. Not-owned objects answer 404 so the
// API does not confirm they exist.
package main

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var signKey = []byte("go202-demo-signing-key-do-not-use-in-production")

type principal struct {
	Email string
	Role  string // customer | staff | admin
}

type order struct {
	ID         int    `json:"id"`
	OwnerEmail string `json:"owner"`
	TotalPence int    `json:"total_pence"`
	Status     string `json:"status"`
}

var orders = map[int]*order{
	1001: {ID: 1001, OwnerEmail: "ada@example.com", TotalPence: 2599, Status: "placed"},
	1002: {ID: 1002, OwnerEmail: "bob@example.com", TotalPence: 899, Status: "placed"},
}

var errNotVisible = errors.New("order not found")

// --- service layer: the ONLY place ownership is decided ---
type orderService struct{}

func (orderService) get(p principal, id int) (*order, error) {
	o, ok := orders[id]
	if !ok {
		return nil, errNotVisible
	}
	if p.Role == "customer" && o.OwnerEmail != p.Email {
		return nil, errNotVisible // BOLA defence: indistinguishable from missing
	}
	return o, nil
}

func (orderService) cancel(p principal, id int) (*order, error) {
	o, err := orderService{}.get(p, id)
	if err != nil {
		return nil, err
	}
	o.Status = "cancelled"
	return o, nil
}

func (orderService) list(p principal) []*order {
	var out []*order
	for _, o := range orders {
		if p.Role != "customer" || o.OwnerEmail == p.Email {
			out = append(out, o)
		}
	}
	return out
}

func issue(p principal) string {
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": p.Email, "role": p.Role,
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	s, _ := tok.SignedString(signKey)
	return s
}

func authRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		if len(raw) < 8 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		parsed, err := jwt.Parse(raw[7:], func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("bad alg")
			}
			return signKey, nil
		})
		if err != nil || !parsed.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		mc, _ := parsed.Claims.(jwt.MapClaims)
		sub, _ := mc["sub"].(string)
		role, _ := mc["role"].(string)
		c.Set("principal", principal{Email: sub, Role: role})
		c.Next()
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	svc := orderService{}

	// Demo login: NOT production auth — it exists so the chapter can
	// mint principals. The capstone uses Chapters 9/11 flows.
	r.GET("/demo-token/:who", func(c *gin.Context) {
		switch c.Param("who") {
		case "ada":
			c.JSON(200, gin.H{"token": issue(principal{"ada@example.com", "customer"})})
		case "bob":
			c.JSON(200, gin.H{"token": issue(principal{"bob@example.com", "customer"})})
		case "staff":
			c.JSON(200, gin.H{"token": issue(principal{"sam@example.com", "staff"})})
		default:
			c.JSON(404, gin.H{"error": "unknown demo user"})
		}
	})

	r.GET("/v1/orders/:id", authRequired(), func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		o, err := svc.get(c.MustGet("principal").(principal), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusOK, o)
	})
	r.POST("/v1/orders/:id/cancel", authRequired(), func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		o, err := svc.cancel(c.MustGet("principal").(principal), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusOK, o)
	})
	r.GET("/v1/orders", authRequired(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data": svc.list(c.MustGet("principal").(principal))})
	})
	_ = r.Run("127.0.0.1:8113")
}
```

```text
$ ada reads her own order 1001
200
$ ATTACK: bob reads ada's order 1001 (BOLA attempt)
{"error":"order not found"}
404
$ ATTACK: bob cancels ada's order
{"error":"order not found"}
404
$ ada's order afterwards (must still be placed)
{"id":1001,"owner":"ada@example.com","total_pence":2599,"status":"placed"}
$ staff reads ada's order (staff role may view all)
200
$ bob lists orders (list is scoped to his own)
{"data":[{"id":1002,"owner":"bob@example.com","total_pence":899,"status":"placed"}]}
$ no token
401
```

Read Bob's two attacks carefully: the read **and** the cancel both return the same 404 as a nonexistent order, and Ada's order is verifiably untouched afterwards. The list endpoint shows the other placement rule: scoping happens in the **query** (Bob's list is built from his orders only), not by fetching everything and filtering after — post-fetch filtering is how the objects end up in a log, a cache, or a response on the day the filter has a bug.

### Guided lab — authorisation on the capstone

1. Introduce the `principal` type (from your Chapter 9/11 authentication) and thread it into the order service: every method that loads or mutates an object takes it. Delete any signature that loads an order by ID alone.
2. Write the attack tests **first**: Bob reads Ada's order; Bob cancels Ada's order; Bob refunds (staff-only action) any order; an unauthenticated request reaches nothing. Watch them fail against the current code — that failure is the vulnerability, demonstrated.


> ***Guided lab.***
>
> The attack tests fail before your fix and pass after. If they passed before, they were not testing the attack.


3. Implement ownership + role checks in the service layer until the attack suite passes. Confirm the check lives in exactly one layer by grepping the handlers for ownership logic (there should be none).
4. Apply the same treatment to carts and user profiles; profiles have the sharpest version of the rule (a customer reads and edits only their own; staff read with fields limited per Chapter 19).
5. Decide, per endpoint, 404 versus 403, and write the decision into the error catalogue: owner-scoped object access → 404; role-gated areas → 403.

**Deliverable:** the authorisation layer on capstone resources, with the BOLA regression suite passing.

### Practice exercises

1. **(core)** A batch endpoint accepts `{"order_ids": [1001, 1002, 1003]}` and returns their statuses. Where does BOLA hide in batch shapes, and what should the response be when exactly one ID is not the caller's?
2. **(core)** Nested resources: `GET /v1/customers/42/orders`. Name the two ownership checks this route needs and the order in which they must run.
3. **(core)** Your service has an internal admin tool that legitimately fetches any order **without** a user principal. Design the API so this capability cannot leak into the public surface (types, packages, or build structure — your choice, defended).
4. **(stretch)** A marketplace adds sellers: a seller may view orders **containing their products** but not the customer's other items in the same order. Model the authorisation rule and the response shape. What did "ownership" have to become?

### Common errors and pitfalls

- **Checking in the handler you remembered.** Authorisation in handlers is a memory test administered to future you. Service-layer placement or it does not count.
- **403 on owner-scoped objects.** You have built an existence oracle. Attackers enumerate IDs and learn which are real; the fix (404) costs nothing.
- **Fetching, then filtering.** Any design where unauthorised objects are loaded and then removed from the response leaks through logs, metrics, timing and the next refactor. Scope in the query.
- **Role checks as the whole model.** Roles say what a **kind** of user may do; they say nothing about **whose** object it is. Most BOLA survives a perfect RBAC implementation that never checks ownership.

### Session summary


> ***Key points.***
>
> 
> - BOLA (OWASP API #1) is the missing second question: authenticated, but not authorised **for this object**.
> - Ownership first, roles second, attributes only when the business truly speaks that way.
> - Checks live in the service layer, take the principal as a mandatory parameter, and scope lists in the query — deny by default.
> - Not-yours answers 404 (existence hidden); role-gated areas answer 403.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 16 at 56:35–1:00:34 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch lesson 16 on API authorisation and BOLA, then compare its examples with the attack transcripts from the lab.
