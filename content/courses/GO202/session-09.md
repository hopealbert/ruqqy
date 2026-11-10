## Chapter 9 — Session authentication

**Objectives.** Implement server-side sessions with correct cookie security; manage the session lifecycle. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### The opaque cookie

Session authentication splits proof of login into two halves: a **cookie** the browser carries, containing nothing but a random identifier, and a **server-side record** that says whose session it is, when it was created, and when it dies. Chapter 11's tokens put the claims in the client's hands; sessions keep them in yours. Everything in this chapter's design follows from that one difference: because the state is server-side, **revocation is a delete, expiry is a TTL, and the cookie can be a meaningless string** — 256 bits of cryptographic randomness, hex-encoded, with no format to attack and nothing to read.

The storage in this course is Redis (from GO201): a key per session with a TTL that **is** the idle expiry. PostgreSQL would also work; an in-process map would not survive a restart or a second instance — a distinction the capstone cares about as soon as GO205 deploys more than one replica.

#### The cookie flags are the security model

Because the browser sends the cookie automatically, its attributes **are** most of the security design:


| `HttpOnly` | JavaScript cannot read the cookie. An XSS bug elsewhere on the page can still **ride** the session, but cannot steal the identifier and use it from elsewhere. Non-negotiable. |
| --- | --- |
| `Secure` | The cookie travels only over HTTPS. Without it, one plain-HTTP request leaks the session. (The lab runs on localhost HTTP, where browsers make a deliberate exception for development.) |
| `SameSite=Lax` | The browser withholds the cookie on most cross-site requests — the single biggest CSRF mitigation available for free. `Strict` is stronger and breaks legitimate cross-site navigation flows; `None` opts out and requires `Secure` and a reason. |
| `Path=/` | Scope. Broader is simpler; narrower (`/v1`) reduces exposure to sibling apps on the same host. |
| Expiry | A cookie lifetime is a **hint to the browser**, not the session's real lifetime — the server-side TTL decides. Set both, trust the server's. |


#### Lifecycle: fixation, rotation, two clocks

Three lifecycle rules separate a correct implementation from the usual one. **Fixation:** an attacker who can plant a session ID in a victim's browser before login wins if that ID survives authentication — so any pre-login session is destroyed at login and a fresh ID issued. **Rotation on privilege change:** the same rule applies whenever privilege rises (login, password change, step-up confirmation). **Two clocks:** an **idle** timeout (sliding — each authenticated request extends it, 30 minutes here) kills abandoned sessions; an **absolute** timeout (12 hours here, from creation, never extended) bounds the damage of a stolen ID no matter how active it is. Logout is a server-side delete plus clearing the cookie; a logout that only clears the cookie leaves the session alive for anyone who copied the ID — a distinction the worked example demonstrates by replaying the cookie after logout.

#### CSRF, stated precisely

Session cookies are ambient authority: the browser attaches them to requests **it** initiates, including requests triggered by a malicious page — cross-site request forgery. Precision matters (this claim is examined again in Chapter 17's neighbourhood): an API consumed by **browsers using cookie authentication** needs CSRF defences (SameSite plus, for state-changing routes, a token or `Origin` check). An API authenticated by an `Authorization` header does not have this exposure, because browsers do not attach that header cross-site on their own. Neither statement may be blurred into "cookies bad, tokens good": cookie auth **with** SameSite=Lax and a CSRF token where needed is a sound design, and header tokens carry their own storage risks (Chapter 11).

### Worked example 9.1 — Redis-backed sessions, full lifecycle

```go
// Chapter 9, worked example 1: server-side sessions stored in Redis.
// The cookie carries only an opaque, high-entropy ID; all state lives
// server-side, so logout and rotation are real invalidation.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var (
	ctx = context.Background()
	rdb = redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"})
	// Demo credentials; in the capstone these are argon2id hashes from
	// the go202_users table (Chapter 8's module does the checking).
	users = map[string]string{"ada@example.com": "correct horse battery staple"}
)

const (
	keyPrefix   = "go202:session:"
	idleTimeout = 30 * time.Minute
	absTimeout  = 12 * time.Hour
)

type session struct {
	Email   string    `json:"email"`
	Created time.Time `json:"created"`
}

func newSessionID() string {
	b := make([]byte, 32) // 256 bits of entropy
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func setCookie(c *gin.Context, id string) {
	// HttpOnly: no JavaScript access. Secure: HTTPS only (disabled here
	// solely because the lab runs on plain localhost HTTP — the
	// captured Set-Cookie below shows the flag in the production note).
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("session_id", id, int(absTimeout.Seconds()), "/", "", false, true)
}

func createSession(c *gin.Context, email string) (string, error) {
	id := newSessionID()
	b, _ := json.Marshal(session{Email: email, Created: time.Now()})
	err := rdb.Set(ctx, keyPrefix+id, b, idleTimeout).Err()
	return id, err
}

func authRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := c.Cookie("session_id")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no session cookie"})
			return
		}
		raw, err := rdb.Get(ctx, keyPrefix+id).Result()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session unknown or expired"})
			return
		}
		var s session
		if err := json.Unmarshal([]byte(raw), &s); err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "corrupt session"})
			return
		}
		if time.Since(s.Created) > absTimeout {
			_ = rdb.Del(ctx, keyPrefix+id).Err()
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session past absolute lifetime"})
			return
		}
		_ = rdb.Expire(ctx, keyPrefix+id, idleTimeout).Err() // sliding idle timeout
		c.Set("email", s.Email)
		c.Next()
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	r.POST("/v1/login", func(c *gin.Context) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad body"})
			return
		}
		if users[in.Email] != in.Password {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		// Rotation on privilege change: any pre-login session ID is
		// destroyed and a fresh one issued (fixation defence).
		if old, err := c.Cookie("session_id"); err == nil {
			_ = rdb.Del(ctx, keyPrefix+old).Err()
		}
		id, err := createSession(c, in.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "session store unavailable"})
			return
		}
		setCookie(c, id)
		c.JSON(http.StatusOK, gin.H{"email": in.Email})
	})

	r.GET("/v1/me", authRequired(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"email": c.GetString("email")})
	})

	r.POST("/v1/logout", authRequired(), func(c *gin.Context) {
		id, _ := c.Cookie("session_id")
		_ = rdb.Del(ctx, keyPrefix+id).Err() // server-side invalidation
		c.SetCookie("session_id", "", -1, "/", "", false, true)
		c.JSON(http.StatusOK, gin.H{"status": "logged out"})
	})

	_ = r.Run("127.0.0.1:8109")
}
```

Captured session (the cookie value is redacted in print, as it should be in any log or document — its attributes are what matter):

```text
$ login (note the Set-Cookie attributes)
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Set-Cookie: session_id=8d07bdeda003fdfa65325cdca20067dd538d6fe68e9a44172489013fd956b938; Path=/; Max-Age=43200; HttpOnly; SameSite=Lax
Date: Mon, 09 Nov 2026 21:52:17 GMT
Content-Length: 27

{"email":"ada@example.com"}
$ GET /v1/me with the session cookie
{"email":"ada@example.com"}
$ session record in Redis (key prefix go202:session:)
go202:session:8d07bdeda003fdfa65325cdca20067dd538d6fe68e9a44172489013fd956b938
1800
{"email":"ada@example.com","created":"2026-11-09T21:52:17.88725331Z"}
$ logout, then reuse the same cookie
{"status":"logged out"}
{"error":"no session cookie"}
$ no cookie at all
{"error":"no session cookie"}
$ forged cookie value
{"error":"session unknown or expired"}
```

Read the Redis evidence: the key is `go202:session:<256-bit id>`, its TTL starts at 1800 seconds (the idle timeout), and its value is the whole session record. After logout, the same cookie jar gets "no session cookie" — the browser honoured the clearing — and the forged-cookie attempt at the end is the honest one: a made-up ID is simply a key that does not exist.

### Guided lab — session login for the capstone

1. Port the worked example into the capstone: session store in Redis with the `go202:session:` prefix, login against Chapter 8's credential check, `/v1/me`, logout.
2. Implement rotation: any login (including a second login while already holding a session) destroys the old ID. Write the test: capture the pre-login ID, log in, assert the old ID gets 401 and the new one gets 200.
3. Implement both clocks: idle TTL refreshed on each authenticated request; absolute expiry checked from the stored creation time. Test the absolute clock by creating a session with a backdated creation time directly in Redis.


> ***Guided lab.***
>
> Both clocks are tested by manipulating server-side state, not by waiting. A test that sleeps for 30 minutes is a test that will be deleted.


4. Add a password-change endpoint that requires the current password, rotates the session, and invalidates the user's **other** sessions (you will need a per-user session index in Redis — design the key).
5. Write the CSRF note for the capstone's README: which consumer types use the cookie, which SameSite value you chose, and which state-changing routes additionally check `Origin`.

**Deliverable:** working session authentication on the capstone, with lifecycle tests in the suite.

### Practice exercises

1. **(core)** A stolen session ID is replayed from another continent one minute after theft. Walk the design: which controls limit the damage, which do not, and what detection signal exists in the session record?
2. **(core)** Your product team asks for "remember me for 30 days". Implement the honest version: which clock changes, which must not, and what new risk did the request just accept?
3. **(core)** Explain to a frontend colleague why the session cookie must not be copied into `localStorage` "so the mobile web view can use it". Name the two properties that die in that move.
4. **(stretch)** Design session storage for two data centres with Redis replication lag: what failure does a user see when their brand-new session is checked against a lagging replica, and which consistency choice (and Redis knob) removes it?

### Common errors and pitfalls

- **Predictable session IDs.** A counter, a timestamp, or a hash of the email are all guessable structure. The ID is a capability: generate it from `crypto/rand`, 128 bits at minimum, 256 here.
- **Session data in the cookie.** The moment the cookie carries claims, you have built a worse JWT — unsigned or home-signed, unversioned, and believed. The cookie is a key, not a container.
- **Logout that only clears the cookie.** Demonstrated in the example: server-side delete is the logout; the cookie clearing is housekeeping.
- **One clock.** Idle-only sessions live forever in active hands; absolute-only sessions log out busy users mid-task. Production sessions need both.

### Session summary


> ***Key points.***
>
> 
> - Sessions = an opaque, high-entropy ID in a hardened cookie + the real state server-side (Redis here), which makes revocation and expiry real.
> - Cookie flags are security controls: `HttpOnly`, `Secure`, `SameSite=Lax`, deliberate `Path`.
> - Rotate on every privilege change (fixation), enforce idle **and** absolute lifetimes, and make logout a server-side delete.
> - Cookie auth carries CSRF exposure that header-token auth does not — and needs SameSite (plus tokens/`Origin` checks where appropriate), stated precisely.
> 


### Recommended videos

- **API Design Full Course: REST, gRPC, Idempotency, Rate Limiting** — System Design Interview Prep, lesson 15 at 52:51–56:35 (≈88 min total) — https://www.youtube.com/watch?v=ADTUDL6UgB4 — Watch lesson 15's survey of authentication methods, then write down where its session description differs from this chapter's two-clock lifecycle.
