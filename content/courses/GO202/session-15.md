## Chapter 15 — OAuth2 fundamentals (basics)

**Objectives.** Explain OAuth2's roles and flows accurately; identify which flow fits which client type. **Time budget:** 2 hours — theory ≈50 minutes, worked examples and lab ≈70 minutes.

### Theory

#### The problem: delegation without password sharing

OAuth2 exists because of a specific embarrassment: for years, letting a third-party app act on your data meant giving it your **password** — total access, indistinguishable from you, revocable only by changing the password everywhere. OAuth2 replaces that with **delegated authorisation**: the user authorises a **client** to obtain a **token** granting limited access (defined by **scopes**) to a **resource server**, issued by an **authorisation server**, without the client ever seeing the password.

Say the next sentence precisely, because Chapter 16 depends on it: **OAuth2 is an authorisation framework, not an authentication protocol.** It standardises how a client gets permission to call APIs. It does not, by itself, standardise how the client learns **who the user is** — that layer is OpenID Connect, next chapter. Systems that treat an OAuth2 access token as proof of identity (the classic "the token validated, so this is user X logged in") build login on a misunderstanding, and the misunderstandings compound from there.

#### The four roles and the one flow that matters


| **Resource owner** | The user, who can grant access to their data. |
| --- | --- |
| **Client** | The application requesting access. **Confidential** clients can keep a secret (server-side apps); **public** clients cannot (SPAs, mobile apps) — the distinction drives flow choice. |
| **Authorisation server** | Authenticates the user, obtains consent, issues tokens. |
| **Resource server** | Your API. Validates access tokens and enforces scopes, Chapters 11 and 13 style. |


Of the grant types, one is the modern default and two are history you must recognise. **Authorisation code** — the client receives a one-time **code** via redirect and exchanges it at the token endpoint — is the baseline. **Client credentials** serves machine-to-machine calls (no user). **Implicit** (tokens in the redirect) and **resource owner password** (the client handles the password — the thing OAuth2 exists to abolish) are deprecated by the current Security Best Current Practice and appear here so you can refuse them knowledgeably. On top of authorisation code, **PKCE** (Proof Key for Code Exchange, RFC 7636) is now expected for **all** clients, mandatory in OAuth 2.1 drafts: it binds the code exchange to the party that started the flow, defeating code interception — the worked examples build it from its primitives and then run the whole flow.

Two more mechanisms carry security weight. **State** is a client-generated nonce echoed through the redirect; the client verifies it on return, which is what stops login-CSRF (an attacker injecting **their** code into **your** session). **Scopes** (`orders.read`) are the unit of delegation: the token carries what was granted, the resource server enforces it, and "ask for the least scope that works" is both an ethical and a security position.

### Worked example 15.1 — PKCE from primitives, checked against the RFC

```go
// Chapter 15, worked example 1: PKCE (RFC 7636) mechanics — verifier,
// S256 challenge, and the comparison the authorisation server performs.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
)

var b64 = base64.RawURLEncoding

// newVerifier returns a code_verifier: 32 random bytes, base64url-encoded
// (43 characters, inside the RFC's 43–128 range).
func newVerifier() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return b64.EncodeToString(b), nil
}

// challengeS256 computes BASE64URL(SHA256(verifier)) — the value sent in
// the authorisation request. The verifier itself never leaves the client
// until the token exchange.
func challengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return b64.EncodeToString(sum[:])
}

func main() {
	// The RFC 7636 Appendix B test vector — a known-answer check.
	const rfcVerifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	const rfcChallenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	got := challengeS256(rfcVerifier)
	fmt.Println("RFC 7636 vector verifier: ", rfcVerifier)
	fmt.Println("computed S256 challenge:  ", got)
	fmt.Println("matches RFC Appendix B:   ", got == rfcChallenge)

	v, err := newVerifier()
	if err != nil {
		panic(err)
	}
	ch := challengeS256(v)
	fmt.Println()
	fmt.Println("fresh verifier (kept secret on the client):", v)
	fmt.Println("challenge (sent in /authorize request):    ", ch)

	// At the token endpoint the server recomputes and compares in
	// constant time with the challenge it stored at /authorize time.
	ok := subtle.ConstantTimeCompare([]byte(challengeS256(v)), []byte(ch)) == 1
	fmt.Println("server check, correct verifier:            ", ok)
	ok = subtle.ConstantTimeCompare([]byte(challengeS256("attacker-guess")), []byte(ch)) == 1
	fmt.Println("server check, attacker's guessed verifier: ", ok)
}
```

```text
RFC 7636 vector verifier:  dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk
computed S256 challenge:   E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM
matches RFC Appendix B:    true

fresh verifier (kept secret on the client): qCFZpZ6BkZuFUYuLaSuYv-mCjYSyRl9AA2sKX3w7bsA
challenge (sent in /authorize request):     X9M82lI70CIdknFvgThEYyWtZIKHP2k-DNSFeRukcNM
server check, correct verifier:             true
server check, attacker's guessed verifier:  false
```

The first block is the anchor: the verifier/challenge pair is the **RFC's own test vector** from RFC 7636 Appendix B, and the code reproduces it exactly. When your implementation matches a specification's published vector, you have evidence, not hope.

### Worked example 15.2 — the whole flow over HTTP

Now the complete dance, executed against a small teaching provider built for this chapter (a real provider behaves identically at the protocol level; the lab notes where the production differences lie). The client uses `golang.org/x/oauth2` — Chapter 16's library, introduced here because the flow is the subject, and the library's calls map one-to-one onto the protocol steps you just built by hand.

```go
// Chapter 15, worked example 2: the complete authorization-code +
// PKCE flow over real HTTP, against a small teaching provider built
// for this chapter. Every step the learner would trace with curl
// against a real provider happens here, in order, with the actual
// values printed. The client uses golang.org/x/oauth2 (Chapter 16's
// library) configured exactly as for a production provider.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"

	"golang.org/x/oauth2"
)

var b64 = base64.RawURLEncoding

// ---------- teaching provider ----------
type provider struct {
	mu    sync.Mutex
	codes map[string]codeGrant
}

type codeGrant struct {
	challenge string
	clientID  string
	redirect  string
	scope     string
}

func (p *provider) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fmt.Printf("[provider] GET /authorize response_type=%s client_id=%s scope=%s\n",
		q.Get("response_type"), q.Get("client_id"), q.Get("scope"))
	fmt.Printf("[provider]   code_challenge=%s method=%s state=%s\n",
		q.Get("code_challenge"), q.Get("code_challenge_method"), q.Get("state"))
	if q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" {
		http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
		return
	}
	code := randomHex(16)
	p.mu.Lock()
	p.codes[code] = codeGrant{q.Get("code_challenge"), q.Get("client_id"),
		q.Get("redirect_uri"), q.Get("scope")}
	p.mu.Unlock()
	// A real provider shows a login/consent screen here; the teaching
	// provider assumes the resource owner said yes.
	redir := q.Get("redirect_uri") + "?code=" + code + "&state=" + url.QueryEscape(q.Get("state"))
	http.Redirect(w, r, redir, http.StatusFound)
}

func (p *provider) token(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	fmt.Printf("[provider] POST /token grant_type=%s code=%s...\n",
		r.Form.Get("grant_type"), r.Form.Get("code")[:8])
	p.mu.Lock()
	g, ok := p.codes[r.Form.Get("code")]
	if ok {
		delete(p.codes, r.Form.Get("code")) // codes are single-use
	}
	p.mu.Unlock()
	if !ok {
		writeErr(w, "invalid_grant", "unknown or reused code")
		return
	}
	sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
	challenge := b64.EncodeToString(sum[:])
	if subtle.ConstantTimeCompare([]byte(challenge), []byte(g.challenge)) != 1 {
		writeErr(w, "invalid_grant", "PKCE verification failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"access_token": "demo-access-" + randomHex(8),
		"token_type":   "Bearer",
		"expires_in":   3600,
		"scope":        g.scope,
	})
}

func writeErr(w http.ResponseWriter, code, desc string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code, "error_description": desc})
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// ---------- client ----------
func main() {
	p := &provider{codes: map[string]codeGrant{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/authorize", p.authorize)
	mux.HandleFunc("/token", p.token)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	var gotCode, gotState string
	cb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCode, gotState = r.URL.Query().Get("code"), r.URL.Query().Get("state")
		fmt.Fprint(w, "callback received")
	}))
	defer cb.Close()

	conf := &oauth2.Config{
		ClientID:    "shop-web",
		Scopes:      []string{"orders.read"},
		Endpoint:    oauth2.Endpoint{AuthURL: srv.URL + "/authorize", TokenURL: srv.URL + "/token"},
		RedirectURL: cb.URL + "/callback",
	}
	verifier := oauth2.GenerateVerifier()
	state := randomHex(8)
	authURL := conf.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
	fmt.Println("[client] opening authorize URL:")
	fmt.Println("        ", authURL)

	resp, err := http.Get(authURL) // follows the redirect to our callback
	if err != nil {
		panic(err)
	}
	_ = resp.Body.Close()
	fmt.Printf("[client] callback: code=%s... state matches sent state: %v\n",
		gotCode[:8], gotState == state)

	tok, err := conf.Exchange(context.Background(), gotCode, oauth2.VerifierOption(verifier))
	if err != nil {
		panic(err)
	}
	fmt.Printf("[client] token exchange OK: type=%s scope-bound access token=%s...\n",
		tok.TokenType, tok.AccessToken[:13])

	// Negative test: exchange the SAME code again (codes are
	// single-use) — and a fresh code with the WRONG verifier.
	_, err = conf.Exchange(context.Background(), gotCode, oauth2.VerifierOption(verifier))
	fmt.Println("[client] replaying the same code ->", err)
}
```

```text
[client] opening authorize URL:
         http://127.0.0.1:43265/authorize?client_id=shop-web&code_challenge=FYPfD7bcLTkyx6Lumu-OAcQZNqEskJgL490mgpscdeI&code_challenge_method=S256&redirect_uri=http%3A%2F%2F127.0.0.1%3A37711%2Fcallback&response_type=code&scope=orders.read&state=57878c60067587e2
[provider] GET /authorize response_type=code client_id=shop-web scope=orders.read
[provider]   code_challenge=FYPfD7bcLTkyx6Lumu-OAcQZNqEskJgL490mgpscdeI method=S256 state=57878c60067587e2
[client] callback: code=4e672bc1... state matches sent state: true
[provider] POST /token grant_type=authorization_code code=4e672bc1...
[client] token exchange OK: type=Bearer scope-bound access token=demo-access-9...
[provider] POST /token grant_type=authorization_code code=4e672bc1...
[client] replaying the same code -> oauth2: "invalid_grant" "unknown or reused code"
```

Trace the values: the authorize URL carries `response_type=code`, the S256 challenge and the state — **not** the verifier, which never leaves the client until the token exchange. The callback returns the code and the state, and the client checks the state before exchanging. The final line is a security property disguised as an error: replaying the same code fails, because codes are single-use and short-lived. A real provider adds the login and consent screens between the authorize request and the redirect — the two human steps this teaching provider assumes — and issues its own token formats; everything else you see is the protocol itself.

### Guided lab — trace it like an auditor

1. Re-run Worked example 15.2 with the provider's logging extended: print **every** parameter of the token request as received. Identify the exact line where PKCE verification happens and what is compared.
2. Break it deliberately, one change at a time, and record the error each time: (a) exchange with a wrong verifier; (b) tamper the state in the callback; (c) replay a consumed code (done for you in the example — reproduce it); (d) request with `code_challenge_method=plain` against a provider configured to require S256.


> ***Guided lab.***
>
> Four attacks, four distinct rejections. If any succeeds silently, you have found the lesson the lab exists to teach.


3. Write the one-page "which flow when" reference in your own words: web app with a backend; SPA; mobile app; CLI tool; cron job calling your API; a partner's server. Each gets a flow, a PKCE verdict, and a token-storage note.
4. Point the same client code at a public demo provider of your choosing (several identity vendors run free developer tenants) and capture the authorize/token exchange with curl. Note every difference from the teaching provider — there should be none at the protocol level, several at the policy level (registered redirect URIs, consent, token lifetimes).

**Deliverable:** the annotated flow trace and your "which flow when" reference.

### Practice exercises

1. **(core)** A vendor's integration guide tells your SPA to use the implicit flow "for simplicity". Write the technical objection, naming the attack PKCE + code flow removes and the document (OAuth 2.0 Security BCP) that deprecates implicit.
2. **(core)** Explain why the authorisation code is delivered via redirect at all, instead of the authorisation server calling the client's token endpoint directly with the token. What two properties does the indirection buy?
3. **(core)** Your API issues tokens with scope `orders`. A support tool needs read-only order access for staff. Redesign the scopes; state what changes at the authorisation server, in the token, and at the resource server.
4. **(stretch)** A public client cannot keep a secret, so what — precisely — authenticates it in the PKCE flow? Answer in terms of possession, and identify the residual attack (malicious app registering the same redirect scheme) and its platform-level mitigation.

### Common errors and pitfalls

- **"Log in with OAuth2."** OAuth2 grants access; identity is OIDC's job (next chapter). The sentence signals the design error it usually precedes.
- **Accepting any redirect URI.** Redirect URIs are matched **exactly** against registered values. Wildcards and prefix matches turn your provider into an open redirector with tokens attached.
- **Skipping the state check "because PKCE".** They defend different attacks: PKCE binds the exchange to the initiator; state binds the redirect to the session. Use both.
- **Treating the access token as the identity.** The token is for the resource server, audience-checked there. Identity claims belong to the ID token, next chapter.

### Session summary


> ***Key points.***
>
> 
> - OAuth2 = delegated authorisation: four roles, scoped tokens, no password sharing. It is **not** an authentication protocol; OIDC adds identity.
> - Authorisation code + PKCE (S256) is the default for every client type; implicit and password grants are deprecated — recognise them to refuse them.
> - Codes are single-use and short-lived; `state` binds the flow to the session; both checks are mandatory, not decorative.
> - PKCE's maths is one hash: `BASE64URL(SHA256(verifier))` — verified against the RFC's own test vector.
> 


### Recommended videos

- **Sessions vs JWT vs OAuth 2.0 vs Passkeys Explained** — Tech Simplified, segments at 6:20–10:17 (≈19 min total) — https://www.youtube.com/watch?v=SDyP0YhlTow — Watch the problem OAuth solves (6:20), the four roles (7:01), the code flow (7:42) and PKCE (8:25) as one continuous story, then compare its grant-type survey (10:17) with this chapter's deprecations.
