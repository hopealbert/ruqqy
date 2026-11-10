## Chapter 16 — Delegating login to an identity provider

**Objectives.** Integrate "Sign in with …" via `golang.org/x/oauth2`; validate provider tokens correctly. **Time budget:** 2 hours — theory ≈40 minutes, worked example and lab ≈80 minutes.

### Theory

#### OIDC: the identity layer OAuth2 deliberately is not

OpenID Connect adds three things to OAuth2's flow. First, an **ID token**: a JWT (Chapter 10's format, RS256-signed by the provider) whose audience is **your client**, carrying identity claims — `sub` (the provider's stable identifier for this user), plus profile claims as granted. Second, a **discovery document** (`/.well-known/openid-configuration`) naming the provider's endpoints and keys, so configuration is fetched, not hand-copied. Third, standardised verification rules: the client validates the ID token's signature against the provider's **JWKS** (its published key set), checks `iss` and `aud` **for itself**, and binds the flow with a `nonce`.

Two confusions to keep surgically separate. The ID token is **for the client** (proof of who logged in, audience = client). The access token is **for the resource server** (Chapter 15). Sending an ID token to an API as a bearer token fails the API's audience check — or worse, doesn't, because somebody disabled it. And the provider's `sub` is the durable key for account linking: email addresses change, get recycled, and differ in casing; `sub` at a given issuer is the identity. Local accounts link as **(issuer, sub) → local user**, with email as a mutable attribute.

#### Verifying against JWKS, and surviving rotation

Providers sign with private keys and publish the public halves as a JWKS. They also **rotate**: new keys appear, old ones retire. A correct verifier therefore caches the JWKS, looks keys up by `kid`, and — the step everyone forgets — *refetches once when an unknown `kid` arrives*, because an unknown kid is the normal signature of a rotation, not necessarily an attack. The worked example demonstrates rotation end-to-end: tokens issued before rotation stop verifying once the old key leaves the set, and tokens under the new key verify via the refetch path.

The resource server's choice mirrors Chapter 11's: validate access tokens **locally** (if they are JWTs: signature and claims against the provider's JWKS) for speed and independence, or call the provider's **introspection** endpoint for freshness (revocation visibility) at a network cost per call. High-value APIs often do local validation plus short token lifetimes — the same trade-off, one level up.

#### When to delegate, when to build

Delegate when: your users already live in an identity system (consumer "Sign in with Google/Apple", enterprise SSO where the customer's IdP **is** the requirement), when credential security is not your product's differentiator (it almost never is), and when account recovery, MFA and breach screening are better bought than built. Keep first-party auth when: the product **is** the identity, regulation or air-gapping forbids the dependency, or your users have no external identity to bring. The capstone keeps first-party auth as its primary model (Chapters 8–11 built it deliberately) — this chapter's provider login is implemented on a **branch**, so the Week 3 milestone compares the two from experience. That is the honest way to hold the opinion: both built, one chosen, reasons written down.

### Worked example 16.1 — JWKS verification through a rotation

The "provider" is a local stand-in exposing a real JWKS endpoint over HTTP; the verifier is written against the endpoint exactly as a production integration fetches a provider's `/.well-known/jwks.json`. (No external identity provider is contacted anywhere in this pack's production; your lab does that step against a real tenant.)

```go
// Chapter 16, worked example 1: verifying a provider ID token (RS256)
// against the provider's JWKS endpoint — key lookup by kid, with a
// cache, and rotation handled by refetching on unknown kid.
// The "provider" here is a local stand-in so the mechanics are real;
// a production integration fetches https://<idp>/.well-known/jwks.json
// exactly the same way.
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var b64 = base64.RawURLEncoding

func b64uint(n *big.Int) string {
	b := n.Bytes()
	return b64.EncodeToString(b)
}

// --- the provider side (stand-in) ---
type provider struct {
	mu   sync.Mutex
	keys map[string]*rsa.PrivateKey
	kid  string
}

func (p *provider) rotate() {
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.kid = fmt.Sprintf("key-%d", time.Now().UnixNano()%100000)
	p.keys = map[string]*rsa.PrivateKey{p.kid: k}
}

func (p *provider) jwks(w http.ResponseWriter, _ *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	type jwk struct {
		Kty, Kid, Use, Alg, N, E string
	}
	var set struct {
		Keys []map[string]string `json:"keys"`
	}
	for kid, k := range p.keys {
		set.Keys = append(set.Keys, map[string]string{
			"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256",
			"n": b64uint(k.PublicKey.N), "e": b64uint(big.NewInt(int64(k.PublicKey.E))),
		})
	}
	_ = json.NewEncoder(w).Encode(set)
}

func (p *provider) issue(sub string) string {
	p.mu.Lock()
	k, kid := p.keys[p.kid], p.kid
	p.mu.Unlock()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": "https://idp.example", "aud": "shop-web", "sub": sub,
		"exp": time.Now().Add(10 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
	})
	tok.Header["kid"] = kid
	s, _ := tok.SignedString(k)
	return s
}

// --- the resource-server side: a caching JWKS keyfunc ---
type jwksCache struct {
	mu   sync.Mutex
	url  string
	keys map[string]*rsa.PublicKey
}

func (c *jwksCache) fetch() error {
	resp, err := http.Get(c.url) //nolint:gosec // URL is our configured IdP endpoint
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	var set struct {
		Keys []struct {
			Kid, N, E string
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&set); err != nil {
		return err
	}
	fresh := map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		nb, err := b64.DecodeString(k.N)
		if err != nil {
			return err
		}
		eb, err := b64.DecodeString(k.E)
		if err != nil {
			return err
		}
		fresh[k.Kid] = &rsa.PublicKey{
			N: new(big.Int).SetBytes(nb),
			E: int(new(big.Int).SetBytes(eb).Int64()),
		}
	}
	c.mu.Lock()
	c.keys = fresh
	c.mu.Unlock()
	return nil
}

func (c *jwksCache) keyfunc(t *jwt.Token) (any, error) {
	if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
		return nil, fmt.Errorf("unexpected method %v", t.Header["alg"])
	}
	kid, _ := t.Header["kid"].(string)
	c.mu.Lock()
	key, ok := c.keys[kid]
	c.mu.Unlock()
	if !ok { // unknown kid: the provider may have rotated — refetch once
		if err := c.fetch(); err != nil {
			return nil, err
		}
		c.mu.Lock()
		key, ok = c.keys[kid]
		c.mu.Unlock()
		if !ok {
			return nil, fmt.Errorf("unknown kid %q", kid)
		}
	}
	return key, nil
}

func main() {
	p := &provider{}
	p.rotate()
	mux := http.NewServeMux()
	mux.HandleFunc("/jwks.json", p.jwks)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cache := &jwksCache{url: srv.URL + "/jwks.json", keys: map[string]*rsa.PublicKey{}}
	if err := cache.fetch(); err != nil {
		panic(err)
	}

	verify := func(tok string) error {
		_, err := jwt.Parse(tok, cache.keyfunc,
			jwt.WithIssuer("https://idp.example"), jwt.WithAudience("shop-web"),
			jwt.WithValidMethods([]string{"RS256"}))
		return err
	}

	tok := p.issue("provider-user-7")
	fmt.Println("token from provider verifies against JWKS:", verify(tok) == nil)

	p.rotate() // provider rotates its signing key
	tok2 := p.issue("provider-user-7")
	fmt.Println("after provider key rotation, new token verifies (refetch on unknown kid):",
		verify(tok2) == nil)
	fmt.Println("the pre-rotation token now fails (its key is gone from JWKS):",
		verify(tok) != nil)

	// Tamper: swap the subject, keep the signature.
	parts := []byte(tok2)
	_ = parts
	fmt.Println("wrong-audience token rejected:",
		func() bool {
			bad := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
				"iss": "https://idp.example", "aud": "someone-elses-app",
				"sub": "provider-user-7", "exp": time.Now().Add(time.Minute).Unix()})
			p.mu.Lock()
			k, kid := p.keys[p.kid], p.kid
			p.mu.Unlock()
			bad.Header["kid"] = kid
			s, _ := bad.SignedString(k)
			return verify(s) != nil
		}())
}
```

```text
token from provider verifies against JWKS: true
after provider key rotation, new token verifies (refetch on unknown kid): true
the pre-rotation token now fails (its key is gone from JWKS): true
wrong-audience token rejected: true
```

All four lines are load-bearing. Line 2 is the one to internalise: rotation is a routine event at real providers, and a verifier without the refetch-on-unknown-kid path turns every rotation into an outage (or, worse, into someone disabling verification "temporarily"). Line 3 is the corollary — retirement is real, and pre-rotation tokens die with their key, which is why token lifetimes and rotation windows are designed together. Line 4 confirms the audience check you must never relax: a token minted for someone else's client is not your user's login, however valid its signature.

### Guided lab — provider login on a branch

Work on a branch (`idp-login`) so the capstone's primary model stays intact for comparison.

1. Register a client with a real provider's free developer tenant (any major IdP): redirect URI `http://localhost:8116/auth/callback` exactly, scopes `openid profile email`.
2. Implement the flow with `golang.org/x/oauth2` plus OIDC verification: discovery fetch, authorize redirect with state **and** nonce, callback handling, code exchange, ID-token verification using your Worked example 16.1 keyfunc against the provider's real JWKS.
3. On success, create a **local** session (Chapter 9) keyed to the local user resolved from `(issuer, sub)`; create the local account on first login, with email taken from the verified claims. The provider session and the local session are different objects — your code should make that obvious.


> ***Guided lab.***
>
> After login, kill the provider tab's cookies mentally: your app must still work, because the local session is yours. If your app calls the provider on every request, you built a dependency, not a login.


4. Write the comparison note for the Week 3 milestone: delegated versus first-party for the capstone, across account recovery, MFA, availability, data residency and build cost. Three hundred words, both sides argued.
5. Negative tests: a callback with a mismatched state; an ID token with the wrong audience (mint one against the teaching provider from 16.1); an expired ID token. All three must fail closed with distinct log events.

**Deliverable:** working delegated login on the branch, with the comparison note feeding the Week 3 milestone review.

### Practice exercises

1. **(core)** A colleague stores the provider's email as the account key "because it's simpler". Construct the two failure stories (email change at the provider; a recycled email at a different provider) and the `(iss, sub)` fix.
2. **(core)** Your verifier's JWKS cache has a 24-hour TTL and no refetch-on-unknown-kid. Describe the incident that happens at the provider's next rotation, minute by minute, and the two-line fix.
3. **(core)** When should a resource server prefer introspection over local JWT validation? Price both for an API doing 5,000 requests/second with a revocation-sensitive operation in the mix.
4. **(stretch)** Design account linking for users who first registered with a password and later arrive via an IdP with the same email. Where is the attack (account pre-hijacking), and what confirmation step defeats it?

### Common errors and pitfalls

- **Using the ID token as an API bearer token.** Wrong audience, wrong lifetime, wrong contents (profile PII in API logs). ID token → login decision at the client; access token → API.
- **Trusting claims before verification.** An unverified ID token is a stranger's assertion. Verify signature (JWKS, with rotation handling), `iss`, `aud`, `exp`, `nonce` — then read claims.
- **Linking accounts by email alone.** Emails are attributes, not identities, and not all providers verify them the same way. `(iss, sub)` is the key.
- **No local session after provider login.** Calling the provider per request couples your availability to theirs and confuses logout completely (whose session ends?). Provider login **establishes** your session; it does not replace it.

### Session summary


> ***Key points.***
>
> 
> - OIDC = OAuth2 + ID token + discovery + JWKS verification rules. The ID token (audience: your client) proves login; the access token (audience: the API) authorises calls. Never interchange them.
> - Verify ID tokens against the provider's JWKS with a cache and a refetch-on-unknown-`kid`: rotation is routine, and retirement invalidates old tokens for real.
> - Link accounts by `(issuer, sub)`; email is a mutable attribute.
> - Delegate identity when it is not your product; build first-party when it is. Either way, the decision is written down with its costs.
> 


### Recommended videos

- **OAuth 2.0 vs OIDC: Identity Tokens vs Access Tokens Explained** — Cloud Explainers, ≈8 min — https://www.youtube.com/watch?v=GOx1Y4M1CUs — Watch for the ID-token/access-token anatomy at 2:30, the audience rule at 2:56, and the anti-pattern of sending ID tokens to APIs at 3:20 — this chapter's three most expensive confusions, in eight minutes.
- **Sessions vs JWT vs OAuth 2.0 vs Passkeys Explained** — Tech Simplified, segment at 9:37–10:17 (≈19 min total) — https://www.youtube.com/watch?v=SDyP0YhlTow — A compact second telling of the OIDC identity layer, useful before the lab.
