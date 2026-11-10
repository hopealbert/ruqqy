## Chapter 20 — OWASP API Top 10, part 2: resources, injection, consumption

**Objectives.** Complete the OWASP sweep (API4–API10) including SSRF defences and API inventory management. **Time budget:** 2 hours — theory ≈40 minutes, worked examples and lab ≈80 minutes.

### Theory

Continuing the 2023 list from Chapter 19:

**API4 — Unrestricted Resource Consumption.** Unbounded page sizes, unbounded request bodies, expensive operations on tap, no rate limits (Chapter 21's whole subject). Your standing controls: Chapter 4's capped limits, Chapter 7's `MaxBytesReader`, Chapter 1's timeouts. The audit adds cost thinking: which endpoint, if scripted, runs your cloud bill or your thread pool to zero?

**API5 — Broken Function Level Authorisation.** The vertical sibling of BOLA: not "someone else's object" but "a function your role should never reach" — admin endpoints callable by any authenticated user because authorisation was only checked at the object level, or not at all. Chapter 14's generated route-permission matrix is the standing defence; this chapter audits it against reality.

**API6 — Unrestricted Access to Sensitive Business Flows.** Automation abuse of **legitimate** flows: scripted purchasing of limited stock, mass account creation, voucher grinding. Defences are business-shaped (velocity checks, proof-of-work friction, per-account flow quotas) — Chapter 21's account-keyed limits are the main tool; the design judgment is naming which flows are sensitive before someone else demonstrates it.

**API7 — Server-Side Request Forgery (SSRF).** Your server makes requests to URLs the client influences (webhook fetchers, image importers, link previews); the attacker aims it at internal addresses — cloud metadata (`169.254.169.254`), admin panels, other services. The worked example builds the standard defence stack: HTTPS only, host allow-list, resolve-then-check (reject private/loopback/link-local results), no redirect following to unlisted hosts, tight timeouts. Understand the residual honestly: DNS can change between check and use (rebinding) — the robust upgrades are egress proxies and resolving once and pinning the checked address, and the chapter names both.

**API8 — Security Misconfiguration.** Verbose errors (Chapter 2 fixed those), debug endpoints left live, default credentials, permissive CORS (Chapter 17), missing headers (Chapter 18). Mostly a **process** category: these slip in at deploy time, so the check belongs in the deployment pipeline and the smoke tests, not in memory.

**API9 — Improper Inventory Management.** You cannot secure endpoints you do not know exist: old versions still deployed, undocumented routes, a debug handler from a tutorial. Chapter 5's contract and Chapter 14's route table hand you the inventory — the worked example diffs route table against contract and flags every zombie. Shadow APIs are usually born as "temporary" diagnostics; the category exists because temporary is a lie servers tell.

**API10 — Unsafe Consumption of APIs.** Inbound trust of **upstream** data: third-party API responses bound without validation, redirects followed blindly, TLS verification disabled "for the integration". Chapter 7's boundary discipline applies to data arriving from partners exactly as to data from users — a compromised or sloppy upstream is an input source, and Chapter 15's provider integration is the case study.

### Worked example 20.1 — the SSRF egress guard

```go
// Chapter 20, worked example 1: two defences.
// (a) An egress allow-list for server-side fetching of user-supplied
//
//	URLs (SSRF): scheme, host allow-list, and private-IP rejection
//	AFTER DNS resolution.
//
// (b) An inventory diff: live routes vs the OpenAPI contract — any
//
//	route the contract does not know about is a finding (API9).
package main

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
)

var egressAllowHosts = map[string]bool{"images.supplier.example": true}

func checkEgress(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("unparsable URL")
	}
	if u.Scheme != "https" {
		return fmt.Errorf("scheme %q rejected: https only", u.Scheme)
	}
	host := u.Hostname()
	if !egressAllowHosts[host] {
		return fmt.Errorf("host %q is not on the egress allow-list", host)
	}
	// Resolve and reject private/loopback targets — an allow-listed
	// name must not be a DNS-rebinding path to internal services.
	ips, err := net.DefaultResolver.LookupIP(context.Background(), "ip", host)
	if err != nil {
		return fmt.Errorf("DNS lookup failed for %q", host)
	}
	for _, ip := range ips {
		if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			return fmt.Errorf("host %q resolves to non-public address %s", host, ip)
		}
	}
	return nil
}

func main() {
	fmt.Println("== SSRF egress checks ==")
	for _, u := range []string{
		"https://images.supplier.example/products/1.jpg",
		"http://images.supplier.example/products/1.jpg",
		"https://169.254.169.254/latest/meta-data/",
		"https://localhost:8109/v1/me",
		"https://images.supplier.example@evil.example/x",
	} {
		err := checkEgress(u)
		fmt.Printf("%-52s -> %v\n", u, err)
	}

	fmt.Println()
	fmt.Println("== Inventory diff: live routes vs contract ==")
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	noop := func(c *gin.Context) {}
	r.GET("/v1/products", noop)
	r.GET("/v1/orders", noop)
	r.POST("/v1/orders", noop)
	r.GET("/v1/orders/:id", noop)
	r.GET("/internal/debug/dump", noop) // the zombie endpoint

	doc, err := new(openapi3.Loader).LoadFromFile("../ch05-ex1/openapi.yaml")
	if err != nil {
		panic(err)
	}
	contract := map[string]bool{}
	for p, pi := range doc.Paths.Map() {
		if pi.Get != nil {
			contract["GET "+p] = true
		}
		if pi.Post != nil {
			contract["POST "+p] = true
		}
	}
	var undocumented []string
	for _, ri := range r.Routes() {
		key := ri.Method + " " + strings.Replace(ri.Path, ":id", "{orderId}", 1)
		key = strings.Replace(key, "/v1", "", 1)
		if !contract[key] {
			undocumented = append(undocumented, ri.Method+" "+ri.Path)
		}
	}
	sort.Strings(undocumented)
	if len(undocumented) == 0 {
		fmt.Println("all live routes are documented in the contract")
	}
	for _, u := range undocumented {
		fmt.Println("UNDOCUMENTED ROUTE (API9 finding):", u)
	}
}
```

```text
== SSRF egress checks ==
https://images.supplier.example/products/1.jpg       -> <nil>
http://images.supplier.example/products/1.jpg        -> scheme "http" rejected: https only
https://169.254.169.254/latest/meta-data/            -> host "169.254.169.254" is not on the egress allow-list
https://localhost:8109/v1/me                         -> host "localhost" is not on the egress allow-list
https://images.supplier.example@evil.example/x       -> host "evil.example" is not on the egress allow-list

== Inventory diff: live routes vs contract ==
UNDOCUMENTED ROUTE (API9 finding): GET /internal/debug/dump
```

Both attack URLs die before any network I/O, for the right reasons: the metadata address is not on the allow-list **and** resolves to a link-local address; the userinfo trick (`https://allowed@evil`) is parsed honestly — the real host is what gets checked. (In this pack's sandbox, DNS resolves through a wildcard, so the allow-listed demonstration host resolves to a public address here; on a normal network it would fail resolution and the guard would report that instead — the check order, HTTPS → allow-list → DNS privacy, is the lesson.)

### Worked example 20.2 — zombie routes: route table versus contract

```text
ZOMBIE (in routes, not in contract): GET /internal/debug/dump
4 contract operations, 3 live routes
FAIL: undocumented routes exist
```

`GET /internal/debug/dump` is the classic: added for one debugging session in March, discoverable forever. The check is mechanical — routes minus contract — and belongs in the same CI battery as Chapter 14's unbound-route test.

### Guided lab — completing the sweep (API4–API10)

1. **API4:** compute the worst case for your three most expensive endpoints (page size × row cost; body size × parse cost; export × generation cost). Confirm a cap exists for each; add Chapter 21's limits where missing and note the dependency in the review.
2. **API5:** take the Chapter 14 matrix and, for every route bound to a privileged permission, produce one test transcript of a lower-role caller being refused. Missing transcript = missing evidence.
3. **API6:** name the capstone's three most abuse-worthy flows (checkout, account creation, discount redemption). For each, state the automation signal you would detect and the friction you would apply (Chapter 21/22 mechanisms).
4. **API7:** any place the capstone fetches a client-influenced URL gets the worked guard or a written exception. Grep for HTTP clients and audit each call site's URL provenance.
5. **API8/API9:** run the route-versus-contract diff and a headers check (Chapter 18) against a running instance; file every delta. Confirm no debug endpoints, no default credentials, no `InsecureSkipVerify` anywhere in the tree (grep it — the string should never appear outside a test comment explaining why not).


> ***Guided lab.***
>
> The full sweep (Chapters 19–20) closes when the review document holds, for all ten categories: endpoints in scope, a test or transcript, and a disposition. Ten categories, thirty lines minimum.


**Deliverable:** the completed OWASP section of the capstone security review (API1–API10), closing the Week 4 milestone's audit requirement.

### Practice exercises

1. **(core)** A webhook feature must POST to customer-supplied URLs (they cannot be allow-listed). Design the SSRF defence for arbitrary **customer** hosts: which checks remain possible, and which additional containment (egress proxy, response size/time caps, no redirects) you require.
2. **(core)** Explain DNS rebinding against a resolve-then-check guard, and implement the pin-the-checked-address variant for a single-host fetcher. What breaks (virtual hosting, CDNs) and how do real systems cope?
3. **(core)** Your contract diff flags a route the mobile team says an old app version still needs. Write the disposition: the route stays — under what controls, with what expiry date and what telemetry to prove the old version is gone?
4. **(stretch)** API6 design exercise: a flash-sale endpoint sells 100 units in minutes. Bot operators script purchases in the first second. Specify the layered defence (account quotas, queueing, anomaly signals) and the false-positive cost to legitimate fast buyers, honestly weighed.

### Common errors and pitfalls

- **"Internal endpoints don't need the sweep."** API9 exists precisely because "internal" endpoints sit on reachable networks. The debug dump in the worked example was internal too.
- **SSRF checks on the URL string only.** Parsing tricks (userinfo, decimal IPs, redirects) bypass string filters. Parse, resolve, check the address, control redirects.
- **Disabling TLS verification to get an integration working.** `InsecureSkipVerify` converts an upstream connection into a man-in-the-middle invitation (API10). Fix the certificate chain; there is no deadline that justifies the flag.
- **Inventories kept in documents.** Documents rot; route tables don't. Generate the inventory from the running system and diff it against the contract, in CI.

### Session summary


> ***Key points.***
>
> 
> - API4 consumption caps, API5 function-level checks (the Chapter 14 matrix, evidenced), API6 business-flow abuse — three faces of "authorised but unbounded".
> - API7 SSRF: allow-list hosts, resolve then reject private/loopback/link-local addresses, control redirects, pin where it matters; know the rebinding residual.
> - API8/9 are process failures: misconfiguration and unknown inventory. The antidotes are generated artifacts diffed in CI — route table versus contract.
> - API10: upstream data is untrusted input. Chapter 7's boundary applies to partners too.
> 


### Recommended videos

- **OWASP API Security Top 10 Course – Secure Your Web Apps** — APIsec University (Corey Ball), via freeCodeCamp.org, lessons at 39:08 (API4), 42:54 (API5), 48:02 (API6), 51:48 (API7 SSRF), 56:49 (API8), 1:05:00 (API9) and 1:11:22 (API10) (≈1 h 22 min total) — https://www.youtube.com/watch?v=YYe0FdfdgDU — Watch the seven remaining lessons alongside the lab; for each, write its category name in your review document before you start the corresponding sweep step.
