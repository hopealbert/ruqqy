## Session 17 — Reverse Proxy and TLS: Caddy in Front, nginx Compared

**Session 17 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session the Capstone is reachable over HTTPS through Caddy with an automatically obtained certificate, and you can explain — precisely, in both directions — what the proxy does for the service and what the service must know about the proxy.

### Theory: one public face

The Go service listens on `:8080`, speaks plain HTTP, and (Session 3's irony) is perfectly capable of terminating TLS itself. It should not, for reasons that accumulate into the reverse proxy's job description:

- **TLS termination in one place.** Certificates, renewal, cipher policy, and the HTTP→HTTPS redirect live at the edge, once, for every service behind it — not re-implemented per binary.
- **One public face for several services.** The proxy routes by hostname and path: the API today, the GO204 worker's admin surface or a second service tomorrow, each on its own internal port, all behind one 443.
- **Edge behaviour that is not application logic:** request size limits, timeouts, gzip, access logging in a uniform format, and (in larger setups) rate limiting — configured declaratively, changed without a code release.
- **Blast-radius placement.** The proxy is the component exposed to the internet's background radiation of scans and probes; the application sits behind it on loopback, unreachable except through the proxy's rules. (On this course's single VPS, `127.0.0.1:8080` binding plus the firewall makes that literal: port 8080 is not open publicly at all.)

**TLS via ACME, operationalised.** GO102 taught TLS as a protocol; here it is a supply chain. Let's Encrypt issues short-lived certificates to anyone who proves control of a domain — the HTTP-01 challenge: the CA fetches a token from `http://your-domain/.well-known/acme-challenge/...`, and only the machine that answers for the domain can serve it. Caddy performs this dance automatically on first request for a hostname, stores the certificate, and renews it before expiry, forever, without a cron job or a calendar reminder. The operational contrast with the classical nginx + Certbot path is the session's comparison deliverable: Certbot obtains the same certificates, but renewal is a timer **you** install, a hook **you** write to reload nginx, and an expiry **you** discover — classically via a monitoring alert or a user report, at day 90 minus epsilon.

**What the application must know:** it is behind a proxy. The client it sees is Caddy; the real client arrives in `X-Forwarded-For`, the original scheme in `X-Forwarded-Proto`, the host in `Host` (passed through). Any code that logs client IPs, builds absolute URLs, or enforces scheme-based rules must read the forwarded headers — and trust them **only** because the app is unreachable except via the proxy (if anything else can reach `:8080`, those headers are forgeable; the loopback binding is part of the security model, not a detail).

### Worked examples: the same job, two dialects

Caddy's entire configuration for this course's deployment:

```text
# /etc/caddy/Caddyfile — Caddy obtains and renews the TLS certificate
# automatically via ACME. Nothing certificate-related appears here.
orders.example.com {
	reverse_proxy 127.0.0.1:8080

	encode gzip

	log {
		output file /var/log/caddy/ordersvc.log
		format json
	}
}
```

The hostname is the configuration: Caddy sees `orders.example.com`, knows it must serve HTTPS for it, obtains the certificate, redirects HTTP to HTTPS, proxies to the loopback service, compresses responses, and logs in JSON. Four intentions, eleven lines.

The nginx equivalent — equivalent in outcome, not in operational cost:

```nginx
# The nginx equivalent of the Caddyfile, for comparison (Session 17).
# Certificates come from Certbot: /etc/letsencrypt/live/<domain>/.
# Renewal is a separate cron/systemd timer you must not forget.
server {
    listen 80;
    server_name orders.example.com;
    location / {
        return 301 https://$host$request_uri;
    }
}

server {
    listen 443 ssl;
    server_name orders.example.com;

    ssl_certificate     /etc/letsencrypt/live/orders.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/orders.example.com/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

The annotation exercise (the deliverable's comparison note) reads the diff honestly: nginx's headers must each be set by hand (Caddy's `reverse_proxy` sets the forwarded set by default — which is why its file is shorter, not because it does less); nginx needs the certificate **paths**, Certbot's directory layout, and the reload hook; Caddy needs a DNS name that resolves to the host and ports 80/443 open. Neither is "better" in the abstract — nginx's ecosystem, tuning depth, and familiarity are real assets (stretch exercise 7 has you run both). The course's choice of Caddy is a TCO argument for small teams, and Session 22's platform judgment is exactly the skill of re-making such choices with open eyes.

**Verification status:** both configurations are statically reviewed, standard, minimal forms (neither binary exists in the pack's build sandbox; the configs are learner-machine artefacts). The ACME flow they rely on is exercised for real in the lab, where your domain makes it non-theoretical.

### Deepening: the ACME dance, step by step, and the headers table

HTTP-01, the challenge Caddy performs on your behalf, in sequence: (1) Caddy, seeing a hostname it has no certificate for, asks the CA (Let's Encrypt by default) for a certificate for that name. (2) The CA replies with a challenge token and asks Caddy to prove control of the name by serving a specific response at `http://<name>/.well-known/acme-challenge/<token>`. (3) Caddy serves it — this is why port 80 must be open and DNS must already point at this host **before** the first HTTPS request succeeds. (4) The CA fetches the URL from the public internet; satisfied that whoever controls the name controls this server, it issues the certificate (90-day validity). (5) Caddy stores it, serves it, and — the operational miracle — repeats the whole dance automatically at roughly two-thirds of the certificate's life, forever. Every failure in the session's exercise 3 is one of these steps breaking: DNS (step 3's precondition), a blocked port 80 (step 4), or rate limits earned by failing steps 1–4 repeatedly against the production CA (the cure includes testing against Let's Encrypt's **staging** environment, which issues untrusted certificates with generous limits).

The headers the proxy sets — Caddy's `reverse_proxy` defaults against nginx's manual list, so the comparison note can be exact:


| **Header** | **Caddy default** | **nginx (as configured in this pack)** |
| --- | --- | --- |
| `Host` | Passed through from the client | `proxy_set_header Host $host` — set explicitly |
| `X-Forwarded-For` | Set/appended automatically | `$proxy_add_x_forwarded_for` — set explicitly |
| `X-Forwarded-Proto` | Set automatically | `$scheme` — set explicitly |
| `X-Forwarded-Host` | Set automatically | Not set in the pack's config — a real divergence worth one line in your note |


Same destination, different bookkeeping: Caddy's brevity is defaults chosen for exactly this use case; nginx's explicitness is a wider tool being aimed. Neither is a trick — and now your annotation can say so with evidence instead of folklore.

### Guided lab: HTTPS, end to end

(VPS lab; core lab 17.)

+ Point a DNS name at the VPS (a subdomain of a domain you control, or a public fallback naming service that maps a hostname to your server's IP — the outline sanctions either; the certificate must be real, which means the name must resolve publicly).
+ Install Caddy, install the Caddyfile above with your hostname, and reload. First request: watch the certificate arrive (`journalctl -u caddy`, then `curl -v https://your-name/healthz` and read the handshake — issuer Let's Encrypt, your hostname, dates).
+ Verify the whole path: place and fetch an order over HTTPS; confirm the application's log shows the **forwarded** client address, not `127.0.0.1`; confirm plain HTTP redirects.
+ Annotate the nginx configuration (printed above) line by line: what each header does, what breaks if `X-Forwarded-Proto` is omitted (absolute URLs and secure-cookie logic are the classic casualties), and where renewal lives. This annotation is the comparison-note deliverable, half a page.


> ***Guided lab.***
>
> 
> a real certificate on a real name, HTTPS order flow working end-to-end, HTTP redirecting, the app reading forwarded headers correctly, and the comparison note written. Week 3's deployment is now genuinely public-facing — what remains is making its changes boring: Session 18.
> 


### Practice exercises

+ **(Core)** Core lab 17: Caddy in front with a real certificate, plus the half-page Caddy-vs-nginx note.
+ **(Core)** Header forensics: from the application side, capture (in a test build or via logging) the request headers with and without the proxy. Tabulate what the proxy adds, rewrites, and preserves — and identify which header a rate-limiter should key on, and why the naive choice is wrong behind a proxy.
+ **(Core)** Failure reading: a user reports "the site's certificate expired overnight" on a Caddy deployment. Give three mechanisms that can produce this **despite** automatic renewal (DNS moved; port 80 blocked to the CA; rate limits from repeated failed issuances) and the first log line you would look for in each case.
+ **(Stretch)** Stretch exercise 7 (outline): build the nginx + Certbot equivalent side by side on the same host (second hostname), and compare renewal behaviour across a forced renewal (`certbot renew --dry-run` vs Caddy's managed lifecycle). Report operational differences only — no benchmarks.

### Common errors and pitfalls

- **Binding the app to all interfaces "so the proxy can reach it".** Loopback binding plus same-host proxy is the design; a publicly reachable `:8080` bypasses TLS, the proxy's logging, and its header hygiene in one mistake — and makes forwarded headers forgeable.
- *Trusting `X-Forwarded-For` from the open internet.** The header is evidence only when the **only* path to the app is through your proxy. The two pitfalls above are the same pitfall seen from two sides.
- *Testing with `curl -k`.* The flag that skips verification also skips the lesson: if the chain does not verify cleanly, the deployment is not done, and `-k` is how broken deployments learn to hide.
- **Forgetting the firewall when ACME fails.** HTTP-01 needs port 80 **reachable by the CA** — Session 16's `ufw` already allows it; the failure mode appears when a cloud provider's outer firewall does not. Two firewalls, one symptom, classic half-hour.

### Session summary


> ***Key points.***
>
> 
> The reverse proxy is the system's public face: TLS termination with automatic ACME certificates, one hostname routing to loopback services, edge behaviour kept out of application code. Caddy collapses the certificate lifecycle into the config file's hostname; nginx + Certbot achieves the same with explicit paths and a renewal duty you own. The application, bound to loopback, reads forwarded headers and trusts them because nothing else can reach it. Deployment is now public, live, and manual — Session 18 scripts it.
> 


### Recommended videos

- **Caddy: Everyone Says It's the EASIEST… I Tested It** — Christian Lempa, about 24 min. **Configure Reverseproxy** at 07:43 and **How HTTPS-01 works** at 09:34 — this session's lab, performed live. https://www.youtube.com/watch?v=AjWonyr8nxI
