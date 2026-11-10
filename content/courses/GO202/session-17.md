## Chapter 17 — CORS: what it is, what it is not

**Objectives.** Explain the same-origin policy accurately; configure CORS deliberately. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### What CORS is, stated precisely

Start with the sentence this chapter exists to defend: **CORS is a browser mechanism, not an authentication or authorisation control.** It never protects your API from non-browser clients — curl, Postman, another server, an attacker's script running outside a browser — all ignore it completely, as this chapter's own transcripts demonstrate. What CORS governs is narrower and stranger: whether **JavaScript running on one origin** may **read responses** from another.

The browser's baseline is the **same-origin policy**: a page from `https://shop.example` may freely embed and send many kinds of cross-origin requests, but its scripts may not **read** cross-origin responses. That asymmetry is the subtlety newcomers miss — for simple requests, the request still arrives and executes server-side; the browser withholds the response from the script. CORS (Cross-Origin Resource Sharing) is the opt-in relaxation: the server labels responses with headers naming which origins may read them (`Access-Control-Allow-Origin`), and the browser honours the label.

For **non-simple** requests — custom headers, `Authorization`, JSON content types, methods beyond GET/POST/HEAD — the browser first sends a **preflight**: an `OPTIONS` request asking permission before the real one. Preflight answers are cacheable (`Access-Control-Max-Age`), and preflights are where misconfigurations usually live, because the failing request is not the one in your access log looking like the feature.

#### The rules that bite

*Allow-list origins by echoing the exact `Origin` value* — never reflect arbitrary origins, and treat `Access-Control-Allow-Origin: *` as "public data only": it cannot be combined with credentials at all (browsers reject the combination outright). **Credentials mode is its own decision:** with cookies or `Authorization` headers flying, the response needs `Access-Control-Allow-Credentials: true` **and** a specific echoed origin — this is the configuration that turns a CORS mistake into a data leak, because a reflected origin + credentials lets any website read your users' authenticated responses. **Vary: Origin** belongs on responses whose CORS headers vary by origin, or a shared cache will serve one origin's permissions to another. And `Origin` itself is a **browser-set** header: its presence means "a browser is asking"; its absence means nothing at all — command-line clients omit it, and your server must not treat omission as trust.

When does an API need CORS at all? Only when a browser app on a **different origin** must read it. Same-origin front-ends, server-to-server calls and mobile apps need none — and "enable CORS everywhere just in case" is how the dangerous configurations happen.

### Worked example 17.1 — an exact CORS middleware

Hand-written, deliberately: library defaults hide precisely the decisions this chapter teaches. The policy: two named origins, credentials allowed, the standard methods and the two headers the storefront uses.

```go
// Chapter 17, worked example 1: a hand-written CORS middleware with an
// origin allow-list and credentials. CORS relaxes the browser's
// same-origin policy for listed origins; it authenticates nobody.
package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

var allowedOrigins = map[string]bool{
	"https://shop.example":       true,
	"https://admin.shop.example": true,
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next() // not a browser CORS request at all (curl, servers)
			return
		}
		if allowedOrigins[origin] {
			c.Header("Access-Control-Allow-Origin", origin) // echo, never "*" with credentials
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		if c.Request.Method == http.MethodOptions &&
			c.GetHeader("Access-Control-Request-Method") != "" {
			// Preflight: answer from the policy, run no handler.
			if allowedOrigins[origin] {
				c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE")
				c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
				c.Header("Access-Control-Max-Age", "600")
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(cors())
	r.GET("/v1/products", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data": []string{"palm oil"}})
	})
	r.POST("/v1/orders", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"ok": true})
	})
	_ = r.Run("127.0.0.1:8117")
}

var _ = strconv.Itoa
var _ = strings.Contains
```

```text
$ simple request from an allowed origin
HTTP/1.1 200 OK
Access-Control-Allow-Credentials: true
Access-Control-Allow-Origin: https://shop.example
Vary: Origin

$ simple request from an UNLISTED origin (server still answers 200 — the BROWSER blocks the read)
HTTP/1.1 200 OK

$ preflight from allowed origin
HTTP/1.1 204 No Content
Access-Control-Allow-Credentials: true
Access-Control-Allow-Headers: Authorization, Content-Type
Access-Control-Allow-Methods: GET, POST, DELETE
Access-Control-Allow-Origin: https://shop.example
Access-Control-Max-Age: 600

$ preflight from unlisted origin
403
$ no Origin header at all (curl/scripts/servers ignore CORS entirely)
200
```

Read the transcript as a paired experiment. The **unlisted** origin's actual request returns **200 with the data computed** — and no CORS headers, so a browser would hide the body from the script while the server remains entirely unaffected. That is the whole model in one output block: the server did not block anything; the **browser** enforces reading rights. Its preflight, by contrast, is refused 403 — preflights are questions about future requests, and this middleware answers strangers with no. Note also the no-`Origin` request sailing through: your API's real clients rarely send one.

### Guided lab — wire the storefront to the capstone

1. Add the worked middleware to the capstone with the storefront's real origin(s) from your environment config; no wildcard anywhere. Confirm the preflight for `POST /v1/orders` with `Authorization` and JSON succeeds and is cached per `Max-Age`.
2. Reproduce the classic failure: call the API from an origin **one character** off the allow-list (a subdomain you forgot: `admin.shop.example` vs `shop.example`). Capture the browser-visible symptom from curl headers: request succeeds server-side, response unreadable client-side. Then decide — add the origin, or conclude the subdomain should not have API access. Both answers exist; pick deliberately.


> ***Guided lab.***
>
> You can diagnose every CORS failure from response headers alone with curl, because browsers add nothing magic beyond the headers. If your debugging needs the browser console, you are reading the symptom, not the mechanism.


3. Attack your own configuration: set `Origin` to `https://evil.example` with credentials mode on and show that no combination of your config echoes it. Then temporarily reflect origins (one-line change) and show the leak shape — and revert. The reverted state is the deliverable.
4. Verify `Vary: Origin` is present on actual responses, and write the cache-poisoning paragraph: what a CDN would serve to origin B after origin A's response was cached without it.

**Deliverable:** the capstone's CORS policy (origins, credentials decision, allowed headers/methods) with header-level evidence for each rule — note, again, that the evidence here is header-level: this pack's production environment has no browser, and CORS **browser** behaviour is verified by spec-conformant headers, the same evidence a security review accepts.

### Practice exercises

1. **(core)** A teammate proposes `Access-Control-Allow-Origin: *` "to fix the frontend errors". Write the review: what it fixes, what it cannot fix (credentials), and what it would expose if the API ever returns per-user data.
2. **(core)** Why does the browser send a preflight for a request with an `Authorization` header but not for a plain form POST? Connect the answer to "simple requests" and to why CSRF (Chapter 9) is a different problem from CORS.
3. **(core)** Your API is only ever called by your mobile app and your own server. A consultant says "add CORS for security". Give the two-sentence correction.
4. **(stretch)** The storefront moves to the **same** origin as the API behind your gateway (Chapter 18's proxy terminates both). What happens to the CORS configuration, and what new same-origin risk (CSRF) moves to the top of the list as a result?

### Common errors and pitfalls

- **Believing CORS secures the API.** It secures **browser script reading**. Every non-browser client ignores it; authentication and authorisation (Chapters 9–14) secure the API.
- **Reflected origins with credentials.** The one configuration that converts CORS into a genuine hole: any site can read your users' authenticated responses. Allow-list, echo exact values, never reflect.
- **Debugging preflights in the browser only.** The failing exchange is fully visible in headers; reproduce with curl and read them.
- **Wildcard plus credentials, "temporarily".** Browsers reject the combination, so the "fix" silently breaks auth'd calls while succeeding for public ones — the worst failure mode is partial.

### Session summary


> ***Key points.***
>
> 
> - CORS relaxes the same-origin policy's **reading** rule for browser scripts. It is not authentication, not authorisation, and invisible to non-browser clients.
> - Simple requests execute regardless; preflight (`OPTIONS`) gates non-simple ones. The server labels; the browser enforces.
> - Echo exact allow-listed origins; credentials mode demands a specific origin and forbids `*`; send `Vary: Origin`.
> - APIs with no cross-origin browser reader need no CORS at all — "just in case" is how the holes get in.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 4 at 10:58–15:20 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch the CORS lesson for a second pass over preflight mechanics, then check its claims against this chapter's transcript, especially the "request still executes" point.
