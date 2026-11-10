## Chapter 10 — JWTs by hand: format, signing, verification

**Objectives.** Construct and verify a JWT using only the standard library; explain precisely what a JWT does and does not guarantee. **Time budget:** 2 hours — theory ≈45 minutes, worked example and lab ≈75 minutes.

### Theory

#### Three base64url segments and a promise

A JWT in its common form is a JWS: three base64url-encoded segments joined by dots.

```text
<base64url(header)> . <base64url(payload)> . <base64url(signature)>
```

The header names the algorithm and, usually, a key ID (`kid`). The payload carries **claims** — statements about a subject: `sub` (who), `iss` (who issued it), `aud` (who it is for), `exp`/`nbf`/`iat` (its time window). The signature is computed over the first two segments **including the dot**, with a key.

Now the sentence this whole chapter exists to make permanent: **a standard JWT is signed, not encrypted.** Base64url is an encoding for transport, not a protection: anyone holding the token can decode and read every claim, as the worked example does with no key at all. The signature provides **integrity and issuer authenticity** — proof the claims were minted by the key holder and not altered since. Confidentiality is a different mechanism entirely (JWE, a five-segment format), rarely needed, and no excuse for putting sensitive data in a JWS payload. Design claims accordingly: identifiers and roles, never secrets, never personal data you would not print.

#### Symmetric versus asymmetric, and the confusion between them

With **HS256**, one shared secret both signs and verifies: fast and simple, and every verifier holds minting power — appropriate when one service issues and consumes its own tokens. With **RS256/ES256**, a private key signs and a public key verifies: verifiers cannot mint, which is what makes third-party identity providers (Chapter 16) and multi-service verification possible.

Algorithm confusion is the classic catastrophic failure, and it is a **verifier** bug. If the verifier lets the token's own `alg` header choose the verification method and key interpretation, an attacker rewrites an RS256 token's header to HS256 and signs it with the server's **public** key — public, printed on the internet by design — used as an HMAC secret. The verifier obligingly checks an HMAC with that key and accepts a forged admin. The `alg=none` variant simply deletes the signature. Both die the same death: **the verifier pins the algorithm (and key type) it accepts, from its own configuration, before it looks at the token's claims about itself.** You will implement exactly that pin, then attack it.

#### Claims discipline

Verification is more than a signature. A correct verifier checks: signature valid under a pinned algorithm and the right key (selected by `kid` from **your** key set, never from a URL the token supplies); `exp` not passed (with a few seconds of clock-skew leeway); `nbf`/`iat` sane; `iss` exactly your issuer; `aud` contains your service. Each skipped check is a historically real vulnerability class. Keys need management even in the simple HS256 case: a `kid` header lets you rotate — publish tokens under the new key while the old still verifies — which Chapter 18's rotation drill exercises.

### Worked example 10.1 — build it, read it, attack it

Pure standard library: `crypto/hmac`, `crypto/sha256`, `encoding/base64`, `encoding/json`. No JWT library is permitted to hide anything in this chapter.

```go
// Chapter 10, worked example 1: a JWT (JWS, HS256) built and verified
// with nothing but the standard library — then attacked.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var b64 = base64.RawURLEncoding

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	Kid string `json:"kid,omitempty"`
}

type claims struct {
	Sub string `json:"sub"`
	Iss string `json:"iss"`
	Aud string `json:"aud"`
	Exp int64  `json:"exp"`
	Iat int64  `json:"iat"`
}

func sign(key []byte, h header, c claims) (string, error) {
	hb, err := json.Marshal(h)
	if err != nil {
		return "", err
	}
	cb, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	unsigned := b64.EncodeToString(hb) + "." + b64.EncodeToString(cb)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(unsigned))
	return unsigned + "." + b64.EncodeToString(mac.Sum(nil)), nil
}

var (
	errAlg   = errors.New("rejected: unexpected alg")
	errSig   = errors.New("rejected: signature mismatch")
	errExp   = errors.New("rejected: token expired")
	errClaim = errors.New("rejected: issuer/audience mismatch")
)

// verify pins the algorithm BEFORE checking the signature — the single
// most important line in any JWT verifier.
func verify(key []byte, token string, wantIss, wantAud string, now time.Time) (claims, error) {
	var c claims
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return c, errors.New("rejected: not three segments")
	}
	hb, err := b64.DecodeString(parts[0])
	if err != nil {
		return c, errors.New("rejected: bad header encoding")
	}
	var h header
	if err := json.Unmarshal(hb, &h); err != nil {
		return c, errors.New("rejected: bad header JSON")
	}
	if h.Alg != "HS256" { // allow-list, never "whatever the token says"
		return c, errAlg
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, err := b64.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return c, errSig
	}
	cb, err := b64.DecodeString(parts[1])
	if err != nil {
		return c, errors.New("rejected: bad payload encoding")
	}
	if err := json.Unmarshal(cb, &c); err != nil {
		return c, errors.New("rejected: bad payload JSON")
	}
	if now.Unix() > c.Exp {
		return c, errExp
	}
	if c.Iss != wantIss || c.Aud != wantAud {
		return c, errClaim
	}
	return c, nil
}

func main() {
	key := []byte("go202-demo-signing-key-do-not-use-in-production")
	now := time.Unix(1767225600, 0) // fixed clock: 2026-01-01T00:00:00Z

	good := claims{Sub: "user-42", Iss: "go202-shop", Aud: "shop-api",
		Iat: now.Unix(), Exp: now.Add(15 * time.Minute).Unix()}
	tok, err := sign(key, header{Alg: "HS256", Typ: "JWT", Kid: "2026-01"}, good)
	if err != nil {
		panic(err)
	}
	fmt.Println("token:", tok)
	segs := strings.Split(tok, ".")
	hb, _ := b64.DecodeString(segs[0])
	cb, _ := b64.DecodeString(segs[1])
	fmt.Println("decoded header (anyone can read this):", string(hb))
	fmt.Println("decoded payload (anyone can read this):", string(cb))
	fmt.Println("signature segment (base64url, not readable data):", segs[2])

	got, err := verify(key, tok, "go202-shop", "shop-api", now)
	fmt.Printf("verify good token:      %+v err=%v\n", got, err)

	// Attack 1: tampered payload — sub changed, signature reused.
	tamperedCB := b64.EncodeToString([]byte(
		`{"sub":"admin","iss":"go202-shop","aud":"shop-api","exp":1767226500,"iat":1767225600}`))
	_, err = verify(key, segs[0]+"."+tamperedCB+"."+segs[2], "go202-shop", "shop-api", now)
	fmt.Println("attack 1 tampered payload:  ", err)

	// Attack 2: alg=none with an empty signature.
	noneTok, _ := sign(nil, header{Alg: "none", Typ: "JWT"}, good)
	noneTok = strings.TrimSuffix(noneTok, noneTok[strings.LastIndex(noneTok, ".")+1:])
	_, err = verify(key, noneTok, "go202-shop", "shop-api", now)
	fmt.Println("attack 2 alg=none:          ", err)

	// Attack 3: right format, wrong key.
	other, _ := sign([]byte("attacker-key"), header{Alg: "HS256", Typ: "JWT"}, good)
	_, err = verify(key, other, "go202-shop", "shop-api", now)
	fmt.Println("attack 3 wrong key:         ", err)

	// Attack 4: expired token (correctly signed, clock moved on).
	_, err = verify(key, tok, "go202-shop", "shop-api", now.Add(16*time.Minute))
	fmt.Println("attack 4 expired token:     ", err)

	// Attack 5: RS256 header — the confusion attempt. Our verifier
	// rejects on alg before any key is touched.
	rsTok, _ := sign(key, header{Alg: "RS256", Typ: "JWT"}, good)
	_, err = verify(key, rsTok, "go202-shop", "shop-api", now)
	fmt.Println("attack 5 alg confusion:     ", err)
}
```

```text
token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjIwMjYtMDEifQ.eyJzdWIiOiJ1c2VyLTQyIiwiaXNzIjoiZ28yMDItc2hvcCIsImF1ZCI6InNob3AtYXBpIiwiZXhwIjoxNzY3MjI2NTAwLCJpYXQiOjE3NjcyMjU2MDB9.6RooDQOELH_M9jN4C6LhEEP8rUMKHrulfwGH01UxBqI
decoded header (anyone can read this): {"alg":"HS256","typ":"JWT","kid":"2026-01"}
decoded payload (anyone can read this): {"sub":"user-42","iss":"go202-shop","aud":"shop-api","exp":1767226500,"iat":1767225600}
signature segment (base64url, not readable data): 6RooDQOELH_M9jN4C6LhEEP8rUMKHrulfwGH01UxBqI
verify good token:      {Sub:user-42 Iss:go202-shop Aud:shop-api Exp:1767226500 Iat:1767225600} err=<nil>
attack 1 tampered payload:   rejected: signature mismatch
attack 2 alg=none:           rejected: unexpected alg
attack 3 wrong key:          rejected: signature mismatch
attack 4 expired token:      rejected: token expired
attack 5 alg confusion:      rejected: unexpected alg
```

(The full token is printed in the run captured in the course repository; it is a demo token for a demo key, which is the only kind of token that should ever be printed anywhere.) Read the attack list as a checklist against the code: tampered payload → the HMAC no longer matches; `alg=none` and the RS256 confusion attempt → both die at the algorithm pin, **before** any signature computation; wrong key → signature mismatch; expired → rejected on time, with the signature valid — proof that expiry is a separate, necessary check. One more property to verify by eye: the decoded payload in the output was produced **without the key**. Anyone can do that to any token you issue. Write claims like it.

### Guided lab — your verifier, your tamper suite

1. Rebuild the example from scratch (do not copy it) until your verifier passes the same five attacks. The algorithm pin must be a constant of your verifier, not a parameter a caller can relax.
2. Extend the claims policy: reject tokens with no `exp`; reject `iat` more than 60 seconds in the future; make the skew leeway an explicit named constant with a comment defending its size.
3. Add a second key and `kid`-based selection: tokens signed under `kid: 2026-01` and `kid: 2026-02` both verify; a token naming `kid: 1999-01` is rejected **without** an HMAC computation against a wrong key.


> ***Guided lab.***
>
> Key selection happens by `kid` from your key map. A `kid` that is treated as a file path or a URL is an injection vulnerability (path traversal / SSRF) wearing a header.


4. Write the claims policy as a one-page document for the capstone: accepted algorithms, issuer, audience, maximum lifetime, skew, required claims. Chapter 11's library implementation must satisfy this same document.

**Deliverable:** a hand-rolled JWT verifier that rejects the full tamper suite, with the written claims policy.

### Practice exercises

1. **(core)** Decode (by hand, with any base64 tool) the header and payload of a token from the worked example. List everything an attacker learns from a stolen token, and everything they still cannot do.
2. **(core)** A verifier uses the token's `kid` to fetch `https://<kid>.example/keys` — wait, simpler: it uses `kid` as a filename in a keys directory. Construct the attack string and the fix.
3. **(core)** Your service must accept tokens from two issuers (yours and a partner's) with different algorithms. Sketch the verifier configuration so that a token cannot mix issuer A's claims with issuer B's key.
4. **(stretch)** Implement ES256 verification with `crypto/ecdsa` from a JWK-style (x, y) key. Where does the signature format (raw R‖S versus ASN.1) bite, and which encoding does JWS mandate?

### Common errors and pitfalls

- **"Encrypted token" language in design docs.** It teaches the whole team the wrong model. The token is **signed**; say so every time.
- **Trusting the header.** `alg`, `kid`, `jku`, `x5u` are attacker-controlled strings until the signature verifies. Key **URLs** from headers (`jku`/`x5u`) must never be fetched by a verifier — that is SSRF with an authentication bypass as a bonus.
- **Checking the signature and nothing else.** A beautifully signed token for a different audience, from a different issuer, expired last year, is still beautifully signed.
- **Long-lived access tokens "for convenience".** Lifetime is the blast-radius control you get for free; Chapter 11 prices the alternatives.

### Session summary


> ***Key points.***
>
> 
> - A JWT (JWS) is three base64url segments: header, claims, signature. **Signed, not encrypted** — anyone can read the claims; the signature proves origin and integrity only.
> - The verifier pins the algorithm and selects keys from its own set by `kid`; the token's header never chooses the method. This one discipline kills `alg=none` and RS256→HS256 confusion.
> - Verify the whole policy: signature, `exp`, `iss`, `aud` — each skipped check is a known vulnerability class.
> - Claims are public text. Identifiers and roles, never secrets.
> 


### Recommended videos

- **JWT Algorithm Confusion — When the Token Picks Its Own Lock** — Identity Expert, ≈7 min — https://www.youtube.com/watch?v=hP-EMtHid70 — Watch the RS256→HS256 swap walked through at 2:57 and the "one key argument" root cause at 2:06, then map each fix at 4:34 to a line of your verifier.
