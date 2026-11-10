## Chapter 19 — OWASP API Security Top 10 (2023), part 1: authorisation and exposure

**Objectives.** Map your own API against the OWASP API Security Top 10 (2023); fix the first three categories in code. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

The OWASP API Security Top 10 (2023 edition) is the industry's shared vocabulary for API weaknesses. Its value is not the ranking but the **checklist discipline**: walk your own endpoints against each category and produce evidence, not vibes. This chapter takes the first three — which you have, in fact, already been building against — and Chapter 20 takes the rest.

**API1 — Broken Object Level Authorisation (BOLA).** Chapter 13's subject, and #1 in both editions for a reason: it is present wherever an ID crosses the trust boundary. Your defence (service-layer ownership, existence-hiding 404s, scoped lists) is the reference fix; this chapter's work is the **audit** — every object-ID-accepting endpoint, evidenced.

**API2 — Broken Authentication.** Chapter 8–12 territory: credential stuffing against weak login endpoints (Chapter 22's controls), JWT verification shortcuts (Chapter 10's algorithm pinning), password recovery flows that leak account existence, tokens that never expire. The category's lesson is breadth: "authentication" includes the recovery, verification and lifecycle endpoints, not only `/login`.

**API3 — Broken Object Property Level Authorisation.** The subtle one, in two halves. **Excessive data exposure**: the API returns the stored object wholesale and trusts the client to display only what it should — cost prices, internal flags and other users' data ride along. **Mass assignment**: the mirror image on writes — the API binds the request body wholesale into the stored object, so fields the form never shows (`is_admin`, `credit_balance`) become writable by anyone who guesses their names. Both halves share one root cause — **using the storage representation as the API representation** — and one fix: explicit request and response DTOs (Chapter 7's boundary discipline, now with its security name). The worked example demonstrates both halves against one endpoint and fixes them with the DTO pair.

#### The audit method

For each category, the deliverable shape is identical: the endpoints in scope, the test you ran, the observed result, the fix or the accepted risk. Chapters 19–20 build this into the capstone's standing security review (Chapter 24's threat model keeps it alive). Note what the Top 10 is **not**: a compliance standard, a penetration test, or a ranking to optimise ("we fixed #1" is meaningless next to an unaudited #3).

### Worked example 19.1 — mass assignment and exposure, then the DTO fix

One endpoint, written the convenient way, attacked with the field names any attacker guesses first — then rewritten with explicit DTOs and attacked again with the identical payload.

```go
// Chapter 19, worked example 1: excessive data exposure and mass
// assignment — the vulnerable shape and the fixed shape, side by side.
// The fix is a DTO boundary: separate structs for wire input and
// output, never the stored record itself.
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// userRecord is the STORED shape. It must never be bound or serialised
// directly: it carries a password hash and internal flags.
type userRecord struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash"`
	IsAdmin      bool   `json:"is_admin"`
	CreditPence  int    `json:"credit_pence"`
}

var users = map[int]*userRecord{
	7: {ID: 7, Email: "ada@example.com", PasswordHash: "$argon2id$v=19$m=65536$...", IsAdmin: false, CreditPence: 0},
}

// --- fixed shapes ---
type publicUser struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
}

type updateProfileRequest struct {
	Email string `json:"email"` // the ONLY client-writable field
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// VULNERABLE (kept only to demonstrate): binds the stored record —
	// a client can set is_admin and credit_pence — and returns it whole.
	r.PUT("/vuln/users/:id", func(c *gin.Context) {
		var in userRecord
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		u := users[7]
		u.Email, u.IsAdmin, u.CreditPence = in.Email, in.IsAdmin, in.CreditPence
		c.JSON(http.StatusOK, u) // leaks password_hash too
	})

	// FIXED: bind a request DTO, copy allow-listed fields by hand,
	// respond with a response DTO.
	r.PUT("/v1/users/:id", func(c *gin.Context) {
		var in updateProfileRequest
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		u := users[7]
		if in.Email != "" {
			u.Email = in.Email
		}
		c.JSON(http.StatusOK, publicUser{ID: u.ID, Email: u.Email})
	})
	r.GET("/v1/users/:id", func(c *gin.Context) {
		u := users[7]
		c.JSON(http.StatusOK, publicUser{ID: u.ID, Email: u.Email})
	})
	_ = r.Run("127.0.0.1:8119")
}
```

```text
$ ATTACK on the vulnerable shape: mass assignment + exposure
{"id":7,"email":"ada@example.com","password_hash":"$argon2id$v=19$m=65536$...","is_admin":true,"credit_pence":1000000}
$ same attack on the fixed shape
{"id":7,"email":"ada@example.com"}
$ fixed read shape (no hash, no flags)
{"id":7,"email":"ada@example.com"}
```

Read the vulnerable half slowly; it contains **three** failures in four lines. The write binds `is_admin` and a million-pence credit from the request (mass assignment). The response — before and independent of the attack — already contains `password_hash` (exposure of the worst possible field). And nothing about the code **looks** insecure: `ShouldBindJSON` into the record is the idiomatic shortcut in a thousand tutorials. The fixed half is boring in the way security fixes should be: the same attack payload changes the email and nothing else; the response is a purpose-built record that could not contain a hash if it tried — there is no field to leak from. That is the design principle worth memorising: **make the unsafe representation unrepresentable**, rather than remembering to scrub it.

### Guided lab — the API1–API3 sweep of the capstone

1. **API1:** list every capstone route containing an object ID. For each, cite the service-layer ownership check (file and function) or open a defect. Re-run the Chapter 13 attack suite as the evidence.
2. **API2:** inventory the authentication surface — login, refresh, logout, password change/reset, session listing — and check each against Chapter 22's controls (rate limiting, backoff, audit events) and Chapter 11's revocation. The reset/recovery paths get the closest read: what do they reveal to an unauthenticated caller about account existence?
3. **API3:** grep the capstone for binds into persistence structs and for handlers returning entities directly. Replace each with DTOs (Chapter 7's catalogue is the style guide) and re-run the worked example's attack payload shape against every write endpoint.


> ***Guided lab.***
>
> The sweep is done when every endpoint in the inventory has a line: defence cited, test referenced, or defect filed. "Probably fine" is not a line.


4. Write the findings into the security review document (started here, completed in Chapter 20, owned by Chapter 24): category, endpoint, evidence, disposition.

**Deliverable:** the API1–API3 section of the capstone security review, with the DTO conversion complete.

### Practice exercises

1. **(core)** Your orders endpoint returns the order with the customer's full record nested "for the admin UI". Classify the risk under API3, name who can reach it, and design the two response DTOs that replace it.
2. **(core)** A write DTO needs one privileged field (`status`) settable by staff but not customers. Show the structure (two DTOs? one DTO plus a policy gate?) and defend the choice against the mass-assignment attack.
3. **(core)** Password reset: the endpoint returns 200 "if the account exists, mail was sent" for all inputs. Audit the **timing** side channel that remains and whether it matters at your scale.
4. **(stretch)** An internal serialisation package auto-generates API representations from entities "to save time". Write the policy that governs its use (which layers may use it, what review a new entity field requires) as if for a team handbook.

### Common errors and pitfalls

- **Serialising entities.** The single habit behind API3 in both directions. DTOs at the boundary, always, no exceptions for "internal" endpoints — internal endpoints get called by compromised internal things.
- **Fixing the response, forgetting the request.** Exposure audits are common; mass-assignment audits are rare. The write path is the dangerous one.
- **Treating the Top 10 as a score.** It is a sweep list. The output is evidence per category, not a number.
- **Scrubbing fields at response time.** A denylist on an entity ("remove password_hash before sending") fails the day a new sensitive field ships. DTOs are allow-lists by construction.

### Session summary


> ***Key points.***
>
> 
> - OWASP API Top 10 (2023) is a sweep discipline: per category, endpoints in scope, a test, evidence, a disposition.
> - API1 BOLA = Chapter 13's ownership checks, audited everywhere an ID crosses the boundary.
> - API2 covers the whole authentication lifecycle — recovery and reset flows included.
> - API3 (exposure + mass assignment) has one root cause: the storage representation used as the API representation. The fix is explicit DTOs — allow-lists by construction.
> 


### Recommended videos

- **OWASP API Security Top 10 Course – Secure Your Web Apps** — APIsec University (Corey Ball), via freeCodeCamp.org, lessons at 19:38 (API1), 25:07 (API2) and 32:23 (API3) (≈1 h 22 min total) — https://www.youtube.com/watch?v=YYe0FdfdgDU — Watch the three lessons before the lab sweep so its findings vocabulary matches the list exactly; the remaining seven lessons are Chapter 20's viewing.
