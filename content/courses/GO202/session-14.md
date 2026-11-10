## Chapter 14 — Authorisation middleware and policy in Gin

**Objectives.** Structure authorisation as composable middleware and policy functions; keep route tables auditable. **Time budget:** 2 hours — theory ≈35 minutes, worked example and lab ≈85 minutes.

### Theory

#### From scattered checks to a policy layer

Chapter 13 put the **object-level** decision in the service layer, where it cannot be bypassed. This chapter organises the **route-level** half: which roles may attempt which actions at all. The two halves compose in a fixed order on every request:

```text
authenticate -> load resource -> authorise (policy) -> handler -> service (ownership)
```

**Authenticate** establishes the principal (Chapters 9/11). **Load** resolves the target resource's identity (not yet its data). **Authorise** applies a named policy: a function of (principal, action, resource) returning allow/deny **with a reason**. The **handler** then calls the service, where Chapter 13's ownership checks run as the second, unbypassable line. Route-level policy without service-level ownership is theatre (the next internal caller skips it); service-level ownership without route policy is unauditable (nobody can print the rules). You need both, and this chapter builds the auditable half.

#### Policy as code

A policy in Go is best kept boring: a function with a name that reads like the rule — `canCancelOrder`, `orderView` — over explicit inputs, returning `(bool, reason)`. The reason matters twice: denial logs that say **why** (Chapter 22's audit schema) turn "users report random 403s" into a debuggable event, and a policy table that fits on one screen is a security review that actually happens. Frameworks and policy languages (OPA, Casbin) earn their complexity in large multi-service estates; in a single service, named Go functions with tests are clearer, faster, and — decisively — reviewable by the same people who review the code. Permission **naming** is part of the design: `order.view`, `order.cancel`, `order.refund` — resource-dot-action, stable, greppable.

#### The matrix is a generated artifact

The output that makes this auditable is the **route-permission matrix**: every route, the permission it demands. Hand-maintained matrices rot; this one is **generated** — the worked example joins the live Gin route table against the permission bindings and prints the result, and the lab wires the same generation into a test that fails when a route lacks a binding. That test is how "deny by default" becomes mechanical rather than aspirational: an unbound route cannot be added quietly, because CI prints red.

Two structural rules complete the chapter. **List endpoints are scoped in the query**, never filtered after fetch (Chapter 13) — the policy for a list is therefore "permission + scope", and the matrix records it as such. **Denials are logged** with the permission, the principal and the reason, at the moment of denial; an authorisation system that cannot show you its denials cannot be tuned, and cannot distinguish attack from bug.

### Worked example 14.1 — policies and a generated matrix

```go
// Chapter 14, worked example 1: authorisation as policy functions,
// and a route-permission matrix generated from the live route table
// so the audit artifact can never drift from the code.
package main

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
)

type principal struct{ Email, Role string }
type order struct {
	ID    int
	Owner string
}

// Policy answers one question: may this subject do this action to
// this resource? Returning (bool, reason) makes denials auditable.
type policy func(p principal, o *order) (bool, string)

func canView(p principal, o *order) (bool, string) {
	switch {
	case p.Role == "staff" || p.Role == "admin":
		return true, "staff and admin may view all orders"
	case o != nil && o.Owner == p.Email:
		return true, "owner"
	default:
		return false, "customers may view only their own orders"
	}
}

func canCancel(p principal, o *order) (bool, string) {
	switch {
	case p.Role == "admin":
		return true, "admin"
	case o != nil && o.Owner == p.Email:
		return true, "owner"
	default:
		return false, "only the owner (or an admin) may cancel"
	}
}

func canRefund(p principal, o *order) (bool, string) {
	if p.Role == "admin" {
		return true, "admin"
	}
	return false, "refunds are admin-only"
}

// routePerm binds a route to the permission it requires. The matrix
// below is printed from this table joined with the engine's routes.
type routePerm struct{ method, path, permission string }

var routePerms = []routePerm{
	{"GET", "/v1/orders/:id", "order.view"},
	{"POST", "/v1/orders/:id/cancel", "order.cancel"},
	{"POST", "/v1/orders/:id/refund", "order.refund"},
	{"GET", "/v1/orders", "order.list (scoped)"},
}

var policies = map[string]policy{
	"order.view": canView, "order.cancel": canCancel, "order.refund": canRefund,
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	noop := func(c *gin.Context) { c.Status(http.StatusOK) }
	for _, rp := range routePerms {
		r.Handle(rp.method, rp.path, noop)
	}

	fmt.Println("== Route-permission matrix (generated from the live route table) ==")
	fmt.Printf("%-6s %-26s %s\n", "METHOD", "PATH", "PERMISSION")
	routes := r.Routes()
	sort.Slice(routes, func(i, j int) bool { return routes[i].Path < routes[j].Path })
	for _, ri := range routes {
		for _, rp := range routePerms {
			if rp.method == ri.Method && rp.path == ri.Path {
				fmt.Printf("%-6s %-26s %s\n", ri.Method, ri.Path, rp.permission)
			}
		}
	}

	fmt.Println()
	fmt.Println("== Policy decisions over the test matrix ==")
	ada := principal{"ada@example.com", "customer"}
	bob := principal{"bob@example.com", "customer"}
	sam := principal{"sam@example.com", "staff"}
	adm := principal{"root@example.com", "admin"}
	adasOrder := &order{ID: 1001, Owner: ada.Email}
	cases := []struct {
		name string
		p    principal
		perm string
	}{
		{"ada views her order", ada, "order.view"},
		{"bob views ada's order", bob, "order.view"},
		{"sam (staff) views ada's order", sam, "order.view"},
		{"bob cancels ada's order", bob, "order.cancel"},
		{"sam (staff) cancels ada's order", sam, "order.cancel"},
		{"admin cancels ada's order", adm, "order.cancel"},
		{"sam (staff) refunds ada's order", sam, "order.refund"},
		{"admin refunds ada's order", adm, "order.refund"},
	}
	for _, tc := range cases {
		ok, why := policies[tc.perm](tc.p, adasOrder)
		fmt.Printf("%-34s -> allow=%-5v (%s)\n", tc.name, ok, why)
	}
}
```

```text
== Route-permission matrix (generated from the live route table) ==
METHOD PATH                       PERMISSION
GET    /v1/orders                 order.list (scoped)
GET    /v1/orders/:id             order.view
POST   /v1/orders/:id/cancel      order.cancel
POST   /v1/orders/:id/refund      order.refund

== Policy decisions over the test matrix ==
ada views her order                -> allow=true  (owner)
bob views ada's order              -> allow=false (customers may view only their own orders)
sam (staff) views ada's order      -> allow=true  (staff and admin may view all orders)
bob cancels ada's order            -> allow=false (only the owner (or an admin) may cancel)
sam (staff) cancels ada's order    -> allow=false (only the owner (or an admin) may cancel)
admin cancels ada's order          -> allow=true  (admin)
sam (staff) refunds ada's order    -> allow=false (refunds are admin-only)
admin refunds ada's order          -> allow=true  (admin)
```

Two readings. First, the matrix block: it is printed from the engine's own route list, so it **cannot** describe routes that do not exist or omit ones that do — the only human-maintained input is the permission binding beside each route. Second, the decision table: staff can **view** but not **cancel**, which surprises people twice — once when designed, once when the matrix is reviewed. That surprise is the audit working. A permission matrix's job is to make a room full of engineers say "wait, really?" in a meeting instead of in an incident.

### Guided lab — the policy package for the capstone

1. Create the policy package: one function per permission in the capstone (`order.view`, `order.cancel`, `order.refund`, `product.manage`, `user.view.self`…), each returning `(bool, reason)`, each unit-tested over the role × ownership grid.
2. Bind permissions to routes in one file (the route table) and write middleware that enforces the binding after authentication: no binding → 403 and a loud log line (deny by default, visibly).
3. Generate the matrix in a test: walk `engine.Routes()`, join with bindings, fail if any route is unbound or any binding names a route that does not exist. Print the matrix as a build artifact for review.


> ***Guided lab.***
>
> Add a dummy route without a binding. The test fails and names it. Remove the route. This thirty-second experiment is the chapter's entire argument, demonstrated.


4. Emit denial audit events from the middleware with permission, subject, route and reason (schema finalised in Chapter 22).
5. Review your own matrix as an attacker: find the cheapest permission that reaches money (refunds, price changes) and confirm its policy is the one you would defend in the Week 3 milestone review.

**Deliverable:** the policy package plus the printed permission matrix for the capstone API, with the unbound-route test in CI.

### Practice exercises

1. **(core)** A new endpoint `POST /v1/orders/:id/resend-receipt` is proposed. Decide its permission, its policy function, and whether it needs a service-layer check as well. Defend each answer in one sentence.
2. **(core)** The matrix shows `DELETE /v1/products/:id` bound to `product.manage` held by staff. Write the review comment that challenges it, citing the blast radius.
3. **(core)** Explain why the policy functions take the loaded resource (not just its ID) as an argument, using a rule that cannot be decided from the ID alone.
4. **(stretch)** Two services share the policy package; the second needs an additional regional attribute rule. Design the extension (policy signature, attribute source) without forking the package, and state what the matrix generator must now also print.

### Common errors and pitfalls

- **Permissions as string literals scattered through handlers.** Un-greppable, un-auditable, and guaranteed to drift into synonyms (`order.view` vs `orders.view`). Constants in one package, bindings in one file.
- **Middleware that authorises before loading.** Order matters: authorising against a resource you have not identified produces checks against the wrong object or a second fetch inside the policy. Authenticate → identify → authorise.
- **Allow-by-default middleware.** If the absence of a rule means "permit", every forgotten route is public. Default deny, and make the generator prove coverage.
- **Policy that returns only a bool.** Six months later, "why was this denied?" is unanswerable. The reason string is cheap today and priceless in the incident.

### Session summary


> ***Key points.***
>
> 
> - Route-level policy and service-level ownership are two halves of one system; each alone is insufficient.
> - Policies are named Go functions returning (allow, reason); permissions are named resource-dot-action and bound in one place.
> - The route-permission matrix is **generated** from the live route table, and a test fails on any unbound route — deny by default, enforced mechanically.
> - Denials are audit events with permission, subject and reason.
> 


### Recommended videos

- **Sessions vs JWT vs OAuth 2.0 vs Passkeys Explained** — Tech Simplified, segment at 14:19–15:08 (≈19 min total) — https://www.youtube.com/watch?v=SDyP0YhlTow — Watch the RBAC-versus-ABAC segment and map its vocabulary onto this chapter's policy functions before the lab.
