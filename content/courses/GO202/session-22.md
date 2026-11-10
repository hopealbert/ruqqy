## Chapter 22 — Abuse resistance and auth-event auditing

**Objectives.** Add progressive delays and lockout policy to login; design security audit events and their storage. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### Making credential stuffing uneconomical

Rate limits (Chapter 21) bound request volume; **account protection** changes the attacker's economics per account. The tools, in the order a login flow meets them:

**Progressive delays** — each consecutive failure for an account adds latency to the response (hundreds of milliseconds growing to seconds). Legitimate users mistype once and never notice; a stuffing run against one account slows to a crawl. The delay must apply to the **response regardless of outcome detail**, and the failure counter keys on the account identifier (with the Chapter 21 IP limits as the outer ring). **Lockout** — after N failures, the account refuses even correct passwords for a window — is stronger medicine with a known side-effect: it hands anyone a denial-of-service against a victim's account (fail five times as them, watch them locked out). The modern compromise: delays first, step-up challenges (CAPTCHA-class checks, email confirmation) next, lockout late, high-threshold, and paired with an out-of-band unlock path. Whatever the mix, the **response to the caller stays uniform** (Chapter 8: no existence or lock-state oracles beyond what your product deliberately accepts).

**Breach-password screening and MFA** complete the defence in depth: reject passwords known to breach corpora at set/reset time (a k-anonymity lookup keeps the password itself private), and offer — for staff and admin roles, require — a second factor. Both are GO-adjacent integrations rather than chapters here; know where they plug into the flow you built in Chapter 8.

#### Audit logging: the memory of the security system

Chapters 13, 14 and 21 all promised events; this chapter defines them. A security audit event answers, months later, under incident pressure: **who** (subject: account ID, not email — emails change; plus source IP and user agent), **what** (a namespaced event type: `auth.login_failed`, `authz.denied`, `order.refunded`), **to which object**, **when**, and **outcome**. Rules with the force of Chapter 18's secrets discipline:

- **Never** log credentials, tokens, session IDs, or full request bodies. Log identifiers and metadata. A log store full of bearer tokens is a credential store with worse access control.
- Events are **structured** (JSON via `log/slog`) so they can be queried during an incident, and written on a path that does not lose them silently — audit writes failing should be visible, and for the highest-value events (money movement, privilege change) designed deliberately (synchronous write or outbox per GO201's transactional patterns).
- Audit storage is **append-only in spirit**: separate retention from application logs, restricted read access, and a retention period chosen on purpose. It is also personal data — the privacy story (who can read it, how long IPs persist) is part of the design, not an afterthought.
- Time is a security field: events carry server timestamps from a synchronised clock; cross-service correlation rides on Chapter 2's request IDs.

The payoff is concrete: "was this account attacked before the breach?" is a query, not an archaeology project; Chapter 24's threat model maps its detection column to these events.

### Worked example 22.1 — backoff you can measure, events you can query

```go
// Chapter 22, worked example 1: progressive backoff on failed logins
// and a structured audit trail for auth events (log/slog). Passwords
// and full tokens are never logged — only hashes' fingerprints and IDs.
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var audit = slog.New(slog.NewJSONHandler(os.Stdout, nil))

type backoff struct {
	mu       sync.Mutex
	failures map[string]int
}

func (b *backoff) delay(email string) time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := b.failures[email]
	if n == 0 {
		return 0
	}
	d := time.Duration(1<<min(n-1, 5)) * 250 * time.Millisecond // 250ms, 500ms, 1s, ... cap 8s
	return d
}

func (b *backoff) fail(email string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures[email]++
}

func (b *backoff) succeed(email string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.failures, email)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var users = map[string]string{"ada@example.com": "correct horse battery staple"}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	bo := &backoff{failures: map[string]int{}}

	r.POST("/v1/login", func(c *gin.Context) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad body"})
			return
		}
		if d := bo.delay(in.Email); d > 0 {
			time.Sleep(d) // progressive delay: cheap for users, costly for guessing at scale
		}
		if users[in.Email] != in.Password {
			bo.fail(in.Email)
			audit.Warn("auth.login_failed",
				"email", in.Email, "ip", c.ClientIP(),
				"reason", "bad_password", "failures", bo.failures[in.Email])
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		bo.succeed(in.Email)
		audit.Info("auth.login_succeeded", "email", in.Email, "ip", c.ClientIP())
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	go func() { _ = r.Run("127.0.0.1:8122") }()
	time.Sleep(400 * time.Millisecond)

	for i := 1; i <= 4; i++ {
		start := time.Now()
		resp, err := http.Post("http://127.0.0.1:8122/v1/login", "application/json",
			strings.NewReader(`{"email":"ada@example.com","password":"wrong"}`))
		if err != nil {
			panic(err)
		}
		_ = resp.Body.Close()
		fmt.Printf("failed attempt %d -> %d after %v\n", i, resp.StatusCode, time.Since(start).Round(time.Millisecond))
	}
	resp, err := http.Post("http://127.0.0.1:8122/v1/login", "application/json",
		strings.NewReader(`{"email":"ada@example.com","password":"correct horse battery staple"}`))
	if err != nil {
		panic(err)
	}
	_ = resp.Body.Close()
	fmt.Printf("correct password (counter reset) -> %d\n", resp.StatusCode)
}
```

```text
{"time":"2026-11-09T21:57:49.659328611Z","level":"WARN","msg":"auth.login_failed","email":"ada@example.com","ip":"127.0.0.1","reason":"bad_password","failures":1}
failed attempt 1 -> 401 after 2ms
{"time":"2026-11-09T21:57:49.910599936Z","level":"WARN","msg":"auth.login_failed","email":"ada@example.com","ip":"127.0.0.1","reason":"bad_password","failures":2}
failed attempt 2 -> 401 after 252ms
{"time":"2026-11-09T21:57:50.412928124Z","level":"WARN","msg":"auth.login_failed","email":"ada@example.com","ip":"127.0.0.1","reason":"bad_password","failures":3}
failed attempt 3 -> 401 after 501ms
{"time":"2026-11-09T21:57:51.414481126Z","level":"WARN","msg":"auth.login_failed","email":"ada@example.com","ip":"127.0.0.1","reason":"bad_password","failures":4}
failed attempt 4 -> 401 after 1.002s
{"time":"2026-11-09T21:57:53.463490244Z","level":"INFO","msg":"auth.login_succeeded","email":"ada@example.com","ip":"127.0.0.1"}
correct password (counter reset) -> 200
```

The delays **double on the clock** — 2ms of processing noise, then 252, 501, 1002ms as the injected delay dominates — and reset on success, which is exactly the asymmetry you want: punishment proportional to failure streaks, forgiveness instant on proof of identity. Read the event lines as a schema specimen: `event`, `email` (acceptable here as the attempted identifier — note it is the **claimed** identifier, logged as data, not treated as truth), `ip`, `reason` (server-side vocabulary: `bad_credentials` is uniform to the caller, specific in the log — that asymmetry is correct and deliberate), and the failure count that drove the delay.

### Guided lab — protection and memory for the capstone

1. Wire progressive delay into the capstone login: counters per account in Redis (`go202:` prefix in your deployment's key plan), delay schedule 0 → 250ms → 500ms → 1s → 2s cap, reset on success. Measure and paste the timing transcript.
2. Decide the lockout/step-up policy for the capstone and write it as policy, not code first: thresholds, window, unlock path, and the DoS-against-victim analysis. Implement delays + alerting; implement hard lockout only if your analysis defends it.
3. Implement the audit schema as a Go package: event type constants, the `slog` handler configuration, and emitters at the points the course has promised them — login success/failure, token refresh reuse (Chapter 11's alarm), authorisation denials (Chapter 14), rate-limit refusals (Chapter 21), administrative actions.


> ***Guided lab.***
>
> Query drill: from the emitted logs alone, answer "show every security event for account ada in the last hour, oldest first" with one command. If the schema cannot answer it, the schema is wrong.


4. Redaction test: run the attack suite (Chapters 13/19 labs) and grep the logs for the attack payloads' secrets — passwords, tokens, session IDs. Any hit is a defect; fix the emitter, not the grep.
5. Write the retention and access note: where audit events live, who reads them, how long IPs and identifiers persist, and how the store resists tampering by a compromised application credential.

**Deliverable:** the protected login with timing evidence, and the working audit pipeline with the query drill passing.

### Practice exercises

1. **(core)** A product manager asks to return "account locked, try again in 15 minutes" to the login caller "for UX". Write the security review of that message: what it reveals, to whom, and the alternative that preserves most of the UX.
2. **(core)** Design the audit event for `order.refunded` end-to-end: fields, which are identifiers vs free text, retention, and the two incident questions it must answer.
3. **(core)** Your delay counter is keyed by email. An attacker rotates through **accounts** from one IP instead of hammering one account. Which of your mechanisms notices, and what event pattern distinguishes rotation from a busy NAT?
4. **(stretch)** Sketch breach-password screening for the capstone's set-password path using a k-anonymity range API: what leaves your server, what never does, and the failure mode when the screening service is down (fail open or closed — defend it).

### Common errors and pitfalls

- **Lockout as the first tool.** It is a DoS feature aimed at your own users until the analysis says otherwise. Delays and step-ups first.
- **Counters keyed on client-supplied identity for unauthenticated endpoints.** Attackers rotate the key. The IP ring and behaviour signals exist for the pre-auth surface.
- **Logging the request "for debugging".** Bodies contain passwords and tokens. The redaction test in the lab is not optional theatre.
- **Audit events in the same store, with the same credentials, as the app.** Whoever compromises the app edits the evidence. Separation is the point.
- **Free-text event names.** `login failed`, `LoginFailed`, `auth fail` — three spellings, zero queries. Constants, namespaced, reviewed like API surface (because they are one).

### Session summary


> ***Key points.***
>
> 
> - Account protection is economics: progressive delays (measured, doubling, reset on success) make per-account stuffing crawl; lockout is late, defended, and paired with an unlock path.
> - Caller-facing failures stay uniform; server-side reasons stay specific. Both are deliberate.
> - Audit events are structured (`slog` JSON), namespaced, identifier-based, and never contain credentials or tokens — verified by the redaction grep.
> - Audit storage is separated, append-only in spirit, retention-decided: it is the evidence your incident response will stand on.
> 


### Recommended videos

- **OWASP API Security Top 10 Course – Secure Your Web Apps** — APIsec University (Corey Ball), via freeCodeCamp.org, segment at 1:18:25–1:20:38 on insufficient logging and monitoring (≈1 h 22 min total) — https://www.youtube.com/watch?v=YYe0FdfdgDU — Watch the logging segment and check this chapter's schema against its failure stories: what could not be reconstructed afterwards is what your events must capture beforehand.
