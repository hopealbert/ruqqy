## Chapter 18 — Security headers, TLS posture, and secrets handling

**Objectives.** Apply the standard security headers per response type; handle secrets so they never reach code, logs or images. **Time budget:** 2 hours — theory ≈45 minutes, worked examples and lab ≈75 minutes.

### Theory

#### Headers: small strings, specific jobs

Security headers are instructions to the browser about how to treat your responses. Applied globally without thought they are cargo cult; applied per response type they are cheap, real defence. The set that matters for an API:


| **Strict-Transport-Security** | After HTTPS exists: tells browsers to use HTTPS for this host for `max-age` seconds. Pointless-to-harmful on plain HTTP (ignored), essential in production; preload is a commitment — treat inclusion as a separate decision. |
| --- | --- |
| **X-Content-Type-Options: nosniff** | Stops browsers second-guessing content types. Cheap, always on. |
| **Cache-Control: no-store** | On authenticated and sensitive responses: tokens, account data, order details must not persist in browser or intermediary caches. The highest-value header on an API — and the one absent from most "security headers" starter packs. |
| **Referrer-Policy** | `no-referrer` or `strict-origin` for browser-facing surfaces, so URLs (which contain IDs and sometimes tokens) do not leak to third parties via the Referer header. |
| **Content-Security-Policy** | Primarily for HTML documents. On a JSON API it does little; serve a restrictive one (`default-src 'none'`) as defence in depth if you like, but do not mistake it for API protection. Likewise `X-Frame-Options`/frame-ancestors — an HTML concern. |


Placement follows Chapter 2's middleware discipline: one headers middleware for the global floor, response-specific overrides (notably `no-store`) applied by the handlers or route groups that need them.

#### TLS: terminated somewhere deliberate

TLS is terminated at your process (fine for small deployments) or at a gateway/load balancer in front of it (the usual production shape). Either way, three decisions are yours: **the hop behind the terminator** must be trusted or encrypted (traffic inside a VPC is a policy decision, stated, not assumed); **redirects** from HTTP to HTTPS belong at the terminator; and **HSTS only makes sense once HTTPS is universal** for the hostname. In Go the process-side configuration is `crypto/tls` with a floor of TLS 1.2 — this pack terminates TLS at the gateway in its deployment story (GO205 owns the mechanics), and this chapter owns the headers and the reasoning.

#### Secrets: the lifecycle, not the vault product

A secret (database password, signing key, API key) has a lifecycle: **creation**, **distribution** (how it reaches the process — environment, mounted file, or a secrets manager — GO205 covers the operations), **use** (in memory only), **rotation**, and **revocation**. Failures cluster at distribution: secrets in source code, in container images, in CI logs, in `.env` files committed "once". The rules are absolute because the failure mode is absolute — a committed secret is **public**, forever (the worked example proves why), regardless of whether the repo is private today:

- Configuration loads from the environment; the process **fails fast** at startup when a required secret is absent or obviously weak — a server that boots without its signing key and improvises one has created a silent vulnerability.
- Secrets never appear in logs, error bodies, or metrics labels; Chapter 2's redaction discipline applies to config dumps most of all ("log the config on startup" is a leak with good intentions).
- Different environments, different secrets. The development signing key in this pack is labelled do-not-use precisely because reused keys make staging a skeleton key for production.
- Rotation is designed, not improvised: signing keys rotate via `kid` overlap (Chapter 16's JWKS pattern applies to your own keys too); credentials rotate by dual-accept windows (new accepted, then old revoked).

### Worked example 18.1 — headers + fail-fast config

```go
// Chapter 18, worked example 1: security headers middleware, and
// configuration that fails fast when a required secret is missing or
// weak — at startup, not at first request.
package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type config struct {
	JWTSigningKey string
	DatabaseURL   string
	Port          string
}

func loadConfig() (config, error) {
	cfg := config{
		JWTSigningKey: os.Getenv("SHOP_JWT_SIGNING_KEY"),
		DatabaseURL:   os.Getenv("SHOP_DATABASE_URL"),
		Port:          os.Getenv("SHOP_PORT"),
	}
	if cfg.Port == "" {
		cfg.Port = "8118"
	}
	var problems []string
	if cfg.JWTSigningKey == "" {
		problems = append(problems, "SHOP_JWT_SIGNING_KEY is not set")
	} else if len(cfg.JWTSigningKey) < 32 {
		problems = append(problems, "SHOP_JWT_SIGNING_KEY is shorter than 32 bytes (too weak for HS256)")
	}
	if cfg.DatabaseURL == "" {
		problems = append(problems, "SHOP_DATABASE_URL is not set")
	}
	if len(problems) > 0 {
		return cfg, errors.New("invalid configuration: " + join(problems))
	}
	return cfg, nil
}

func join(s []string) string {
	out := ""
	for i, p := range s {
		if i > 0 {
			out += "; "
		}
		out += p
	}
	return out
}

func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "no-referrer")
		c.Next()
	}
}

// sensitive marks responses that must never be cached by any intermediary.
func noStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

func main() {
	if os.Getenv("DEMO_CONFIG_ONLY") == "1" {
		_, err := loadConfig()
		fmt.Println("config load error:", err)
		return
	}
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(securityHeaders())
	r.GET("/v1/products", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"data": []string{}}) })
	r.GET("/v1/me", noStore(), func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"email": "ada@example.com"}) })
	_ = r.Run("127.0.0.1:" + cfg.Port)
}
```

```text
$ public route headers
Referrer-Policy: no-referrer
Strict-Transport-Security: max-age=63072000; includeSubDomains
X-Content-Type-Options: nosniff
$ sensitive route adds Cache-Control: no-store
Cache-Control: no-store
Strict-Transport-Security: max-age=63072000; includeSubDomains
```

### Worked example 18.2 — "I deleted the secret" is not a fix

A scratch repository demonstrates the permanence: a key is committed, then "removed" in a later commit. The worktree is clean; the secret is not gone.

```text
$ git log --oneline
43874e7 remove secret (not enough)
146faae add config

$ git log -p --all -S "planted-secret" --oneline
43874e7 remove secret (not enough)
diff --git a/config.go b/config.go
index b705012..b159cb7 100644
--- a/config.go
+++ b/config.go
@@ -1,4 +1,4 @@
 package main
 
-// Demo file for Chapter 18: a secret committed, then "removed".
-const jwtSigningKey = "go202-planted-secret-9f3ac27"
+// Fixed in the working tree — but history remembers.
+const jwtSigningKey = ""
146faae add config
diff --git a/config.go b/config.go
new file mode 100644
index 0000000..b705012
--- /dev/null
+++ b/config.go
@@ -0,0 +1,4 @@
+package main
```

`git log -S` finds the planted key in history in seconds, and history is what clones, forks, CI caches and backups all keep. The only correct response to a committed secret is **revocation and rotation** — treat it as published, issue a new one, then (optionally) rewrite history for hygiene, knowing copies may exist. Prevention is the actual control: the fail-fast loader never tempts anyone to paste a default into source "to make it run".

### Guided lab — harden the capstone's edge

1. Add the headers middleware to the capstone: global floor everywhere; `Cache-Control: no-store` on all authenticated routes (prove it with curl on `/v1/me` **and** on a public route where it should be absent or cacheable by design).
2. Convert all capstone configuration to fail-fast environment loading: database DSN, JWT signing key (≥32 bytes, checked), Redis address, port. Boot with each missing in turn and record the exit behaviour — immediate, specific, no partial startup.
3. Grep the entire repository — source, tests, docs, example configs — for anything resembling a secret, including your own earlier chapters' demo keys. Each find is either rotated, labelled as a public demo value, or removed. Write the `.env.example` with variable **names** and obviously fake values only.


> ***Guided lab.***
>
> The acceptance check is a cold boot in a clean shell with only the documented environment: it starts, serves, and the logs contain configuration **names** and no values.


4. Write the rotation runbook for the capstone's signing key using the `kid` mechanism: generate new key, publish both, sign with new, retire old after the longest token lifetime. Half a page, commands included.

**Deliverable:** the hardened capstone edge — headers evidence, fail-fast captures, secret-free repository, rotation runbook.

### Practice exercises

1. **(core)** For each header in the theory table, state the response category of the capstone where it must appear, may appear, or must not appear (one line each, with the reason).
2. **(core)** A startup log prints the full DSN "to help debugging". Rewrite the log line to be equally useful with zero secret material, and name two other places DSNs leak (error aggregators, health endpoints — find them in the capstone and check).
3. **(core)** The CI system needs a database password for integration tests. Specify where it lives, what it can reach, and how it rotates — and why the production password must not be used "just for the pipeline".
4. **(stretch)** Design key rotation for the **session-signing** material of Chapter 9 alongside the JWT keys: what overlaps, what does not (think: what invalidates existing sessions), and the user-visible impact of each choice.

### Common errors and pitfalls

- **Headers by checklist, without response types.** `no-store` on public cacheable content wastes your CDN; HSTS before HTTPS works breaks the site. Each header has a scope.
- **Default secrets in code "for local dev".** The default ships, the default is found, the default is production's key because someone deployed the sample. Fail fast instead: no key, no boot.
- **"We removed it from the repo."** History, clones and caches disagree. Rotate first; hygiene second; prevention (pre-commit scanning, GO205) always.
- **Logging "safe" config.** DSNs embed passwords; URLs embed tokens; headers embed credentials. Redaction lists exist for this — apply them to config output specifically.

### Session summary


> ***Key points.***
>
> 
> - Headers are per-response-type decisions: HSTS once HTTPS is universal, `nosniff` always, `no-store` on authenticated/sensitive responses, CSP is an HTML tool.
> - TLS termination is an explicit placement decision; traffic behind the terminator is a stated policy.
> - Secrets live in the environment, load fail-fast, never touch source, logs or images — and different environments hold different secrets.
> - A committed secret is published: revoke and rotate first; history rewriting is hygiene, never the fix.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 15 at 48:53–52:51 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch the authentication-methods survey as a recap of this week's credential story before the lab; note where it treats headers briefly and compare with this chapter's per-response-type discipline.
