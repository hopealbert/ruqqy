## Checkpoint quizzes

Four weekly quizzes, ten questions each. Answer all questions before reading the key; the explanations say **why**, including why the tempting wrong answers are wrong.

### Week 1 — API design (Chapters 1–6)

1. A client retries a `POST /orders` after a timeout and creates two orders. Which **pair** of mechanisms is the complete fix?
2. A request is syntactically valid JSON, addressed to an existing order, but asks to cancel an already-delivered order. Status code?
3. Why does the error body use a `type` URI per error kind instead of only an HTTP status?
4. A stored product record contains `cost_pence`, which must never be API-visible. Name the two mechanisms that jointly guarantee it.
5. Offset pagination over a live table shows a customer the same order twice. What happened, and what does cursor pagination do differently?
6. In the composite cursor `(created_at, id)`, what failure does the `id` component prevent?
7. Your OpenAPI document and the running server disagree about a response field. Which one is wrong, and what is the name of the failure mode?
8. kin-openapi rejected the schema `type: [string, "null"]` for `next_cursor`. What contract shape replaced it, and why is it arguably better?
9. oapi-codegen printed a warning when fed the 3.1 contract. What did it say, and what are the team's two honest options?
10. A list endpoint must reject `sort=cost_pence`. Where does that rejection belong and why is silently ignoring it worse?

#### Answer key — Week 1

1. **Idempotency key + uniqueness constraint.** The key lets the server recognise the retry (replay the stored response); the unique constraint on `client_ref` makes duplicates impossible even if key handling has a bug. Either alone has a hole.
2. **422.** Well-formed, addressed correctly, semantically impossible for the resource's state (Chapter 2's catalogue: `order.invalid_state`).
3. Status codes are ~dozens and shared by everything; the `type` URI is **your** stable, per-kind identifier clients can branch on without parsing prose (RFC 9457).
4. A response **DTO** that has no such field (projection), and — for field-selection endpoints — an allow-list that cannot name it. Filtering a serialised entity is one rename away from leaking.
5. A row inserted before the current offset shifted every subsequent row by one (offset drift). Cursors anchor to the last seen row's key values, so inserts before the anchor cannot shift the walk.
6. Skipped/duplicated rows when several rows share one `created_at`. Ties are normal at second/ms precision; the unique `id` makes the ordering total.
7. Neither is "wrong" in the abstract — the **gap** is the defect (contract drift). Whichever is treated as truth, the other must be brought back into agreement and a check (generation, contract test) must keep them there.
8. `next_cursor` as an **optional string, absent on the last page**. Absence-versus-null is one less ambiguity for clients in every language.
9. That OpenAPI 3.1 is not yet fully supported by the generator and a downgrade to 3.0.x is recommended. Options: keep 3.1 as the contract of record and generate against a documented 3.0 rendering, or adopt 3.0.x until tooling matures — either written down, neither ignored.
10. At the boundary, as an explicit 400 with a problem body. Silently ignoring it returns unsorted data the client believes is sorted — a wrong answer served confidently.

### Week 2 — Identity (Chapters 7–12)

1. A login endpoint performs no password verification when the email does not exist. What attack does the timing difference enable, and what are the two countermeasures from Chapter 8?
2. Why must session cookies carry `HttpOnly`, and what attack class does `SameSite` narrow?
3. A JWT's payload decodes in any browser tool. State precisely what the signature does and does not guarantee.
4. An attacker changes a token's header to `alg: none` and strips the signature. Which three independent checks in the Chapter 10/11 verifiers each stop this?
5. Why are refresh tokens stored as hashes in this course's design?
6. A rotated refresh token is presented a second time. What does the server conclude and do, and why is the response so severe?
7. After logout, a stolen access token still works for up to 15 minutes. Name the mechanism that closes the window and its cost.
8. bcrypt at cost 12 versus argon2id in the course's benchmarks: what was actually being compared, and why must you re-measure on your own hardware?
9. A public SPA and a server-side web app both need login. Sessions or JWTs for each — and the deciding property?
10. `GET /v1/orders` must keep working for a year beside `/v2`. What may v2 change, what may it never change, and which headers announce the retirement?

#### Answer key — Week 2

1. Account enumeration (response-time oracle). Countermeasures: run a **dummy hash verification** for unknown users (equalised work) and return a uniform response.
2. `HttpOnly` keeps the ID out of JavaScript's reach (XSS cannot steal what it cannot read). `SameSite` narrows cross-site sending of the cookie — the CSRF surface.
3. The signature guarantees **integrity and issuer authenticity**: the payload was issued by the key holder and not altered. It does **not** guarantee confidentiality — payloads are readable by anyone holding the token.
4. (a) The verifier's algorithm is pinned/`WithValidMethods([HS256])` — `none` is not in the set; (b) the keyfunc refuses non-HMAC methods for an HMAC key; (c) even a parsed token fails signature verification with an empty signature. Defence in depth by construction.
5. A database/Redis leak then yields unusable hashes instead of live tokens — the same reason passwords are hashed (Chapter 8), applied to token material.
6. Either the legitimate client was compromised or an attacker replayed a stolen token; the design cannot tell which, so the **entire family is revoked** and the user re-authenticates. Severity is the point: reuse becomes a detection signal.
7. The `jti` denylist (checked on each request, entries living only until token expiry). Cost: a store lookup per request and shared state — the statelessness tax, paid consciously.
8. Two password-hashing configurations' **latency** under this VM's throttled CPU — the lesson is the calibration procedure (measure, target ~250–500 ms, record), not the absolute numbers, which do not transfer.
9. Either can work for both; the deciding property is **revocation and session control needs** versus **stateless scale**: the course's rule — first-party web products default to server-side sessions; JWTs where cross-service stateless verification dominates.
10. v2 may **add** (fields, endpoints, optional parameters); it may never remove, rename, or retype what v1 clients use. Retirement is announced with `Deprecation`, `Sunset` and `Link: rel="successor-version"` headers, with a published date.

### Week 3 — Delegation and browsers (Chapters 13–18)

1. An authenticated customer reads another customer's order by changing the ID. Name the vulnerability class, its OWASP rank, and the layer where the fix belongs.
2. Why does the not-yours case answer 404 rather than 403 on owner-scoped resources?
3. The route-permission matrix in Chapter 14 is **generated**. What two inputs does it join, and what test keeps it honest?
4. "Our login is OAuth2." Correct the sentence.
5. In the authorisation-code + PKCE flow, which value never appears in the authorize request, and what attack does the challenge/verifier pair defeat?
6. An ID token and an access token arrive at your API. Which do you accept as a bearer token, and which check kills the other?
7. Your JWKS verifier works for months, then all provider logins fail in one minute. Most likely cause, and the missing mechanism?
8. A preflight from an unlisted origin returns 403, but the same origin's actual GET returns 200 with no CORS headers. Explain both halves — who enforces what?
9. `Cache-Control: no-store` matters most on which responses, and why is it absent from most starter header packs?
10. A secret was committed in March and "removed" in April. Repository is now private. State the correct remediation order.

#### Answer key — Week 3

1. BOLA/IDOR — OWASP API #1. The fix belongs in the **service layer**, where the object is loaded, with the principal a mandatory parameter.
2. 403 confirms the object exists and invites enumeration; 404 makes "not yours" indistinguishable from "does not exist" (existence hiding).
3. The live route table (`engine.Routes()`) joined with the permission bindings. The honesty test fails on any route lacking a binding (deny by default, mechanically).
4. OAuth2 is a delegated **authorisation** framework; login (authentication) is standardised by OpenID Connect on top of it.
5. The `code_verifier` — only its S256 hash (the challenge) travels in the authorize request. The pair defeats authorisation-code interception: an intercepted code is useless without the verifier only the initiating client holds.
6. The access token (audience = your API). The ID token dies on the **audience check**: its `aud` is the client, not your API.
7. Provider key rotation: tokens now carry a `kid` your cache does not hold. The missing mechanism is **refetch the JWKS once on unknown kid**.
8. Preflight is a question the **server** answers (this middleware refuses strangers). The actual request is executed by the server regardless; the **browser** enforces reading rights by withholding a headerless response from scripts. CORS is a browser mechanism, not a server access control.
9. Authenticated and sensitive responses (account data, tokens, orders) — anything a shared/browser cache must never persist. Starter packs focus on HTML-facing headers and omit it; for APIs it is the highest-value one.
10. Revoke and rotate the secret **first** (it is public — history, clones and caches retain it), then rewrite history for hygiene if desired, then add prevention (scanning, fail-fast config).

### Week 4 — Abuse and assurance (Chapters 19–24)

1. One endpoint binds the request JSON into the stored user record and returns that record. Name both API3 halves demonstrated and the single root cause.
2. Why is a response DTO an "allow-list by construction" while field-scrubbing is a denylist?
3. A webhook fetcher takes customer URLs. List the SSRF defence stack in check order.
4. Your route table and contract disagree by one route. Which OWASP category, and what is the route most likely to be?
5. A limiter keys per-account limits on the `X-User-Id` header. Demolish it in one sentence.
6. Fixed-window limiters allow a 2× burst at the boundary. Show the arithmetic in one line.
7. Progressive login delays reach 1s at failure #4, then a correct password arrives. What happens to the counter and why is that the right asymmetry?
8. An audit log line contains the attempted **password**. Which rule was broken, and what grep-based test catches the class?
9. govulncheck reports a vulnerability in a module your code requires but does not call. Priority and handling?
10. In STRIDE, a refund denial ("I never approved that refund") maps to which category, and which chapter's artefact answers it?

#### Answer key — Week 4

1. Mass assignment (writes: `is_admin` settable) and excessive data exposure (reads: `password_hash` returned). Root cause: the storage representation used as the API representation.
2. A DTO contains only the fields it defines — a new sensitive entity field is absent **by default**. Scrubbing starts from everything and removes a list; the first forgotten field leaks.
3. HTTPS only → host allow-list (where possible) → resolve and reject private/loopback/link-local addresses → no (or re-checked) redirects → tight timeout and response caps.
4. API9, improper inventory management. Most likely a "temporary" debug/diagnostic route that outlived its session.
5. The key is client-supplied, so the attacker rotates the header and every request looks like a fresh account — the limit limits only the honest.
6. N requests at the end of window k plus N at the start of window k+1 = 2N requests inside an arbitrarily small interval, all within budget.
7. The counter resets on success: punishment tracks **failure streaks** (attack signal), while a legitimate user who finally remembers the password is instantly forgiven.
8. The never-log-credentials rule. The lab's redaction test: run the attack suite and grep the logs for the payloads' secrets; any hit is a defect.
9. Lower than a **called** vulnerability, but recorded: note why it is unreachable today, what change would make it reachable, and let the recurring scan keep the decision honest. Upgrade when cheap.
10. Repudiation. Chapter 22's audit events: `order.refunded` with subject, role, amount, reason code and request ID make the action attributable.
