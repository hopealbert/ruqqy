## Chapter 17 — TLS and HTTPS

### Objectives and time budget

**Session 17 of 24 · 2 hours (≈45 minutes theory, ≈75 minutes lab). Signature lab L17. Supports EO5.**

By the end of this session you can:

- state the two problems TLS solves (privacy, server identity) and the third it provides (integrity), and scope what it does **not** protect;
- explain symmetric vs asymmetric cryptography's roles — asymmetric for agreement and identity, symmetric for bulk data — and walk the TLS 1.3 handshake message by message;
- read a certificate: subject, issuer, validity window, SANs, and chain it to a root in the trust store;
- inspect a real service's chain with `openssl s_client` and `curl -v`, extracting chain, issuer, SANs, expiry and negotiated parameters;
- provoke the three classic verification failures — untrusted issuer, wrong host name, expired — and match each to its exact error message and cause;
- explain SNI, and why one IP address can serve many HTTPS sites.

**Deliverable:** `tls-inspection.md` — a full chain analysis of one real service, plus the three provoked failures with exact error text and cause.

### Theory

#### Two problems, solved together

A plain TCP connection (Session 15) has two defects. Anyone on the path can **read** it — and can **modify** it — and you cannot be sure who is on the other end: an IP address is a location, not an identity. TLS adds, on top of the connection: **confidentiality** (encryption), **integrity** (tamper evidence), and **authentication** of the server (and optionally the client) by certificate. HTTPS is simply HTTP carried over TLS — same messages, protected channel.

What TLS does **not** protect (misconception 8's correction): the fact of the connection itself. Observers still see the endpoints' IP addresses, timing, sizes, and — classically — the server name (below). TLS hides content, not existence; the padlock certifies the **channel to a named server**, not the honesty of whoever runs it.

#### Two kinds of cryptography, two jobs

- **Symmetric** encryption: one shared key encrypts and decrypts. Fast — suitable for bulk data. Problem: both ends need the same key, agreed without an eavesdropper learning it.
- **Asymmetric**: a key **pair** — public encrypts/verifies, private decrypts/signs. Solves distribution and identity, at far higher computational cost.

TLS uses each where it belongs: asymmetric cryptography (in practice, ephemeral Diffie–Hellman key exchange, e.g. X25519) lets both sides **derive** a shared secret over a public channel — the mathematics ensures an observer who recorded everything still cannot compute it — and certificates (asymmetric signatures) authenticate **whose** secret-sharing you are doing. The resulting symmetric **session keys** then encrypt the actual data, with fresh keys per connection: **forward secrecy** means that stealing the server's private key tomorrow does not decrypt today's recorded traffic, because the session keys were ephemeral. (Your lab capture states `Server Temp Key: X25519` — that mechanism, on the wire.)

#### The TLS 1.3 handshake

Over the established TCP connection (Session 13's appconnect phase):

+ **ClientHello** — the client offers versions, cipher suites, its key-exchange share, and **SNI**: the host name it wants (see below).
+ **ServerHello** — the server chooses parameters and returns its key share. From the two shares, both sides derive session keys; **everything after this point is encrypted** (a TLS 1.3 improvement over 1.2 — fewer messages, and most of them protected).
+ The server sends its **certificate** and a **CertificateVerify** — a signature proving it holds the certificate's private key — then **Finished**, a check value over the whole handshake.
+ The client **verifies**: chain to a trusted root, name matches, not expired, signature valid. Then its own **Finished**, and HTTP begins.

Total cost: one round trip of handshake after TCP's one — the number Session 13's timings and Session 22's version comparison revolve around. TLS 1.2 needed two, and exposed more metadata; where this chapter's outputs differ from a 1.2 capture, that is why.

#### Certificates and the chain of trust

A certificate is a signed statement: "this public key belongs to the holder of these names", signed by an issuer (a **certificate authority**, CA). Fields you will read in the lab: **subject** (whose — the Common Name is legacy; the **Subject Alternative Names**, SANs, are authoritative: the DNS names and IPs the certificate is valid for), **issuer**, **validity window** (notBefore/notAfter), the public key, and the signature.

Trust is chained: the server presents its **leaf** certificate plus **intermediates**; each is signed by the next; the chain must terminate at a **root** already in the client's **trust store** (shipped with the OS/browser). Verification fails — loudly, by design — if any link's signature does not check, the name you asked for is not in the leaf's SANs, a certificate is expired, or no chain reaches a trusted root. "Self-signed" means the leaf is its own issuer and appears in no trust store: not **weak encryption** (the channel is just as encrypted) but **unproven identity**. SNI completes the picture: because the certificate must be chosen **before** encryption starts, the client names its target host in the cleartext ClientHello — which is how one IP serves many HTTPS sites, each with its own certificate, and also why the server name is classically visible to observers (Encrypted Client Hello is closing that leak, still rolling out).

### Worked examples

The lab environment for this chapter is the pack's TLS rig: the field-kit server presenting a certificate for `fieldkit.local`, issued by a locally created "GO102 Lab CA", plus a second server presenting a certificate for the **wrong** name. Certificate facts:

```
subject=CN = fieldkit.local
issuer=CN = GO102 Lab CA
notBefore=Nov  9 21:39:38 2026 GMT
notAfter=Feb 11 21:39:38 2029 GMT
X509v3 Subject Alternative Name:
    DNS:fieldkit.local, DNS:localhost, IP Address:127.0.0.1
```

#### Worked example 17.1 — s_client: the chain, from the horse's mouth

```sh
$ openssl s_client -connect 127.0.0.1:18443 -servername fieldkit.local </dev/null
CONNECTED(00000003)
---
Certificate chain
 0 s:CN = fieldkit.local
   i:CN = GO102 Lab CA
   a:PKEY: rsaEncryption, 2048 (bit); sigalg: RSA-SHA256
   v:NotBefore: Nov  9 21:39:38 2026 GMT; NotAfter: Feb 11 21:39:38 2029 GMT
---
Server Temp Key: X25519, 253 bits
---
SSL handshake has read 1360 bytes and written 380 bytes
Verification: OK
---
New, TLSv1.3, Cipher is TLS_AES_128_GCM_SHA256
```

Everything the theory promised, observable: a chain of length one leaf (the root — the Lab CA — is **not** sent; roots never are, they must already be trusted), the ephemeral key type (X25519 — forward secrecy in the field), the verdict `Verification: OK` (this client was given the Lab CA to trust, via `-CAfile`), and the negotiated suite `TLS_AES_128_GCM_SHA256` under TLSv1.3. Against public services, the same command (on an unrestricted network) shows two- or three-link chains to familiar roots — identical reading, bigger cast; see the expected-pattern note in the lab.

#### Worked example 17.2 — curl -v on HTTPS: verification succeeding

```
* Connected to fieldkit.local (127.0.0.1) port 18443
* ALPN: curl offers h2,http/1.1
* TLSv1.3 (OUT), TLS handshake, Client hello (1):
* TLSv1.3 (IN), TLS handshake, Server hello (2):
* TLSv1.3 (IN), TLS handshake, Certificate (11):
* TLSv1.3 (IN), TLS handshake, CERT verify (15):
* TLSv1.3 (IN), TLS handshake, Finished (20):
```

The handshake transcript in Chapter 13's X-ray format: the parenthesised numbers are the handshake message types, `CERT verify (15)` is the server's proof of private-key possession, and Session 22 will pick up the ALPN line (`curl offers h2,http/1.1`) — version negotiation happens here, inside this handshake.

#### Worked example 17.3 — The three provoked failures

**Untrusted issuer** (connect without giving curl the Lab CA):

```
curl: (60) SSL certificate problem: unable to get local issuer certificate
```

The chain ends at an issuer the client has no reason to trust. Exit code 60 — curl's TLS-verdict family. **Wrong host name** (the certificate is for `other.local`, the URL says `fieldkit.local`, CA trusted this time):

```
curl: (60) SSL: no alternative certificate subject name matches target host name 'fieldkit.local'
```

Same exit code, different sentence, different cause — the **identity** check failed, not the chain. **Expired** behaves as the first family with its own wording (`certificate has expired`); the pack's rig keeps its certs valid, so the lab's expiry specimen is your instructor's short-lived certificate — the matching exercise is identical. And the anti-pattern, for completeness: `curl -k` skips verification and the request succeeds — which is precisely the danger (misconception 9): `-k` is a diagnostic that proves the **channel** works while identity is broken; it is never a fix, and in a script it converts a security control into a comment.

### Guided lab

+ **Anatomy drill.** With `openssl x509 -in <cert> -noout -subject -issuer -dates -ext subjectAltName` (against the rig's certificates, then any certificate you can export from your browser), fill the facts table for three certificates: your lab leaf, its issuer's certificate, and one public site's leaf.
  

> ***Guided lab.***
>
> You can state, for each: who it names (SANs, not CN), who signed it, and the exact expiry instant — and whether you would trust it from your laptop, and why.


+ **Chain inspection (L17).** `openssl s_client` against the rig's good endpoint; save the full output to `tls-inspection.md`. Diagram the chain: leaf → Lab CA root, annotating where the root was found (not on the wire). Then run the same inspection against a public HTTPS service if your network permits direct TLS (in restricted sandboxes, note the proxy artefact you meet instead — a CONNECT tunnel — and analyse the rig's output as your primary evidence, labelling the public part as instructor-verified pattern).

+ **Provoked failures (L17).** Produce all three failures against the rig (untrusted; wrong-host; your instructor's expired specimen) and record each one's **exact** first line. For each, write the cause in one sentence that does not contain the word "SSL" — name the verification step that failed.

+ **The trust store.** Locate your system's CA bundle (`/etc/ssl/certs` on most Linux distributions; `security` tooling/keychain on macOS) and count its roots (`grep -c 'BEGIN CERTIFICATE'` the bundle). Find one root's name you recognise and one you do not. Reflect, in two sentences of the deliverable, on what it means that your machine trusts all of them equally.


> ***Guided lab.***
>
> tls-inspection.md contains: a chain diagram with the root's location marked; a facts table for the service you inspected; three failures with exact error text and correctly named causes; the expiry date of your chosen public service, circled as the operations task it becomes before that date.


### Practice exercises

+ **(core)** A user reports "the site says not secure" and a screenshot shows the wrong-host error for `www.example.com` while `example.com` works. Diagnose from the certificate model: what are the two likely certificate configurations that produce exactly this split, and the one-line fix class for each?
+ **(core)** Why does an expired certificate on a **test** server still matter if "nobody important uses it"? Answer in terms of user behaviour training (what reflex does clicking through teach?) — misconception 9 in operational form.
+ **(core)** From Worked example 17.1's output alone: what is the leaf's signature algorithm, its key type and size, and the session's forward-secrecy position? Cite the output lines.
+ **(stretch)** Revocation: a CA must be able to **un**-vouch for a certificate before expiry. Research CRL vs OCSP (and OCSP stapling) and summarise, in four sentences, why browsers in practice soft-fail revocation checks — and what that implies about what expiry dates are really doing.
+ **(stretch)** SNI and virtual hosting: explain why plain HTTP could host many sites per IP from the start (which later header does the job) while HTTPS needed a handshake extension. Session 20's `Host` header completes this thought — write the joint explanation now, revisit it then.

### Common errors and pitfalls

- **Reading the CN and stopping.** Since years, verifiers use SANs exclusively; a certificate "for" the right CN with the wrong SAN set fails. Inspect `-ext subjectAltName`, always.
- **"The certificate is invalid" as a complete diagnosis.** Verification is a sequence of distinct checks (chain, name, dates, signature, revocation posture) with distinct messages. Quote the message; it names the failed check, as Worked example 17.3's pair shows.
- *`-k` / "click through" as remediation.* Both disable the only thing TLS adds over a bare encrypted pipe: identity. Fix the chain, the name, or the clock; never the verifier.
- **Clock skew.** Certificate validity is judged against the **client's** clock. A machine with a wildly wrong clock fails every site with "expired/not yet valid" — check `date` before doubting the internet (Session 18 keeps this in its runbook for exactly this reason).
- **Expiry surprise.** Certificates are operations tasks with a date. Any service you own needs its `notAfter` in a calendar with an alarm **before** it — the lab's deliverable makes you practise on someone else's date.

### Session summary

TLS wraps a TCP connection into a private, tamper-evident channel to an **authenticated** server. Ephemeral key exchange derives per-session symmetric keys with forward secrecy; certificates — signed name-to-key statements, chained leaf → intermediate → root in the client's trust store — provide the identity. Verification is a checklist with distinct, quotable failures; SNI names the target early so one address can serve many sites. What it never hides: that a connection exists, between which addresses, and (classically) to which name.


> ***Key points.***
>
> 
> - Asymmetric = agreement + identity; symmetric = the data. Ephemeral keys = forward secrecy.
> - Verify: chain to a trusted root, name in SANs, within dates, signature valid. Each failure has its own sentence — quote it.
> - `openssl s_client` shows the chain and the verdict; `curl` exit 60 is the TLS family.
> - `-k` and click-through are diagnostics, never fixes. Expiry is a calendar entry, not a surprise.
> 


### Recommended videos

- **Transport Layer Security, TLS 1.2 and 1.3 (Explained by Example)** — Hussein Nasser (duration not stated on the video page). https://www.youtube.com/watch?v=AlE5X1NlHgg — The worked handshake examples; compare the TLS 1.3 message flow with your `openssl s_client` capture, message by message.
- **DNS, TLS and HTTP/3 Explained: What Happens When You Type a URL** — CodeFlow Daily (≈10 min). https://www.youtube.com/watch?v=GjWOqYPPB2c — Watch 2:54–4:40 for TLS 1.2 vs 1.3 and certificate chains as a visual recap of this chapter. (Also used in Session 22, different sections.)
