## Chapter 18 — Network debugging clinic

### Objectives and time budget

**Session 18 of 24 · 2 hours (≈30 minutes theory, ≈90 minutes lab). Signature lab L18.**

By the end of this session you can:

- apply a fixed diagnostic method to an unknown network fault: reproduce, localise the layer, gather evidence with one tool per question, change one variable at a time;
- read the standard error surfaces as layer signals — name-resolution failure, connection refused, timeout, TLS verdicts — and state what each rules in and out;
- distinguish server-down, port-closed, filtered, wrong-address and wrong-interface from evidence rather than vibes;
- diagnose the six seeded faults of the clinic circuit, logging symptom → evidence → root cause → fix for each;
- write a personal debugging runbook you will actually use (it becomes Part B of the course project).

**Deliverable:** your network debugging runbook: the method, plus the six cases fully logged. Assessed as part of the Week 3 milestone.

### Theory

#### The method

Faults feel chaotic; diagnosis is a procedure. The method has four rules, and the clinic grades your adherence to them as much as your answers:

+ **Reproduce first.** A fault you cannot reproduce is a rumour. Note the exact client, URL, source machine and time. Half of "intermittent" faults become deterministic once the **vantage point** is fixed (Chapter 13).
+ **Localise the layer.** The journey (Chapter 13) is a checklist: name? address? route? connection? TLS? HTTP? Test in order and find the **first** stage that misbehaves — everything downstream of it is noise.
+ **One tool per question, one variable at a time.** Each probe answers a yes/no question about one layer (`getent`: does the system resolve it? `ss`: is anything listening, where? `curl -v`: what did the handshake say?). Change one thing, retest, record. Shotgun changes destroy the evidence you were collecting.
+ **Write it down as you go.** Symptom, evidence, hypothesis, test, result. The log is the deliverable; memory edits itself within the hour.

#### Error messages are layer signals

The client's error text is your first — often sufficient — localisation evidence. The working dictionary:


| **Surface** | **Meaning** | **Layer** |
| --- | --- | --- |
| `Could not resolve host` / `Name or service not known` (curl exit 6) | The **name** failed: DNS, hosts file, or a typo. No packet was ever sent. | Name |
| `Connection refused` (curl exit 7) | The address answered — with a refusal: nothing listens on that port **at that address**, or a firewall rejects actively. The host is up; the service/port/address combination is wrong. | Transport |
| `Connection timed out` (curl exit 28) | Packets leave, nothing returns: filtering that **drops**, a wrong route, a dead path. Silence is different evidence from refusal. | Internet / link |
| TLS verdicts (curl exit 60, Chapter 17) | The connection and channel exist; **identity** verification failed. Name the failed check from the message. | TLS |
| An HTTP status (4xx/5xx) | The entire network path **worked**. You are now debugging an application, with Week 4's tools. | Application |
| `Empty reply from server` (curl exit 52) | Connected, then the peer closed without answering: a process that accepts and dies, a protocol mismatch (speaking HTTP to an HTTPS port is the classic), or a middlebox interfering. | Transport/application boundary |


Note the diagnostic gold in `refused` vs `timeout`: a refusal is an **answer** (an RST came back — path exists, host exists, port closed), a timeout is **absence**. They point at disjoint cause sets, and conflating them doubles every investigation.

#### The usual suspects, by layer

Name: typo; wrong zone edited; stale cache (Session 16); `/etc/hosts` override forgotten (by you, in Session 16's lab — it happens to everyone exactly once); split-horizon surprise. Address/route: wrong IP in config; service bound to loopback while clients are remote (or to one interface of several); DHCP moved a Pi-class device. Transport: service not running; wrong port in the URL; listening on IPv6 only while clients dial IPv4 (or vice versa); firewall DROP vs REJECT. TLS: expired certificate; name mismatch after a rename; client clock wrong. Application: the service is up and answering — with the wrong thing (Session 19's territory).

Every one of these is in today's circuit. None requires genius; all require the method.

### Worked examples

Two of the circuit's fault classes, fully worked with captured evidence. (The remaining four you will diagnose yourself in the lab; their solutions live in the appendices, as worked reasoning, so the circuit stays honest.)

#### Worked example 18.1 — "Connection refused": port closed at a live address

Symptom: `curl http://127.0.0.1:19999/hello` fails instantly.

```
curl: (7) Failed to connect to 127.0.0.1 port 19999 after 0 ms: Couldn't connect to server
```

Method applied. Reproduce: yes, deterministic, 0 ms — **instant** failure is itself evidence (nothing waited on a network). Localise: name stage is skipped (an IP literal was used — Chapter 16's lesson in reverse: no resolution to blame); connection stage refuses. Evidence, one tool per question: is anything listening on 19999?

```sh
$ ss -tln | grep 19999        # (no output)
$ ss -tln | grep 18080
LISTEN 0  0  127.0.0.1:18080  0.0.0.0:*
```

Root cause: the service is on 18080; the URL's port is wrong (or the service on 19999 was never started — `ss` cannot distinguish intent, but it settles the fact). Fix: correct port / start the service; verify by the original client succeeding. Total elapsed method: four steps, no guessing. Note what refused **excluded**: DNS, routing, TLS, the application — one error sentence pruned four layers.

#### Worked example 18.2 — The IPv6-only listener

Seeded fault: the service was started bound to `[::1]` (IPv6 loopback) only. The evidence pair:

```sh
$ ss -tln | grep 18099
LISTEN 0  0  [::1]:18099  *:*
$ curl -sS http://127.0.0.1:18099/hello
curl: (7) Failed to connect to 127.0.0.1 port 18099 … Couldn't connect to server
```

The client symptom is **identical** to Example 18.1's — refused — but `ss` disagrees about the cause: something **is** listening, just not at any IPv4 address. Same symptom, different layer detail, different fix (rebind to `127.0.0.1` or dual-stack `[::]`). This pair is the clinic in miniature: *the client error localises the layer; only server-side evidence (`ss`, logs, config) names the cause.* A diagnostician who only ever looks from the client side will conflate these two forever.

(The third posture — bound to `127.0.0.1` while clients connect via the machine's LAN address — produces the same refused-from-remote pattern and the same `ss` reading: LISTEN on loopback only. On this pack's build sandbox, an intercepting proxy muddies the client-side attempt against the external address, so the circuit teaches it from the `ss` evidence — as, in production, you usually must, since the failing client is rarely yours to instrument.)

### Guided lab — the fault circuit (L18)

Six stations. At each you receive only a symptom card ("the client cannot connect", with a client command). Rules: follow the method; log every step in the runbook format; no fix is complete until the **original client command** succeeds; you may inspect the server machine freely — real incidents allow it, and the skill is knowing what to look at.

+ **Station 1 — the forgotten override.** A name resolves (system) to 127.0.0.1 while DNS says otherwise. Evidence available: `getent` vs `dig` (Session 16's split personality, weaponised).
+ **Station 2 — wrong interface.** The service listens on loopback; the client connects via the LAN address. Evidence: `ss` bind column.
+ **Station 3 — wrong port.** The URL names a plausible-but-wrong port. Evidence: Example 18.1's pattern.
+ **Station 4 — expired certificate.** The TLS endpoint presents your instructor's short-lived certificate. Evidence: exit 60's sentence and `openssl s_client`'s dates.
+ **Station 5 — IPv6 only.** Worked example 18.2's fault, reseeded on a different port.
+ **Station 6 — the drop.** A firewall rule silently discards traffic to the service's port: the client **times out** rather than refusing. Evidence: the timeout/refusal distinction, `ss` proving the service healthy locally, and a control test to an adjacent open port.


> ***Guided lab.***
>
> Runbook complete for all six: each entry has symptom, the evidence that localised the layer, the evidence that named the cause, the fix, and the verification. At least four of six root causes correct on first diagnosis is the milestone standard; all six understood after review.


### Practice exercises

+ **(core)** A report says: "API calls fail from the office but work from home; ping to the server succeeds." Localise with the dictionary: which layers are **exonerated** by the evidence given, which remain suspect, and what is your first probe (and from where)?
+ **(core)** Your service's clients suddenly get exit 60 with "certificate has expired" — but the certificate has two months left, and only **some** clients fail. Using Chapter 17's clock insight, write the two competing hypotheses and the one command per client that separates them.
+ **(core)** A colleague "fixed" a refused connection by moving the service to the port the client was using — which happened to be another team's service port on a different machine. Explain the two faults they have now, in runbook format.
+ **(stretch)** Design a fault of your own for a partner, in the clinic's style: symptom card, seeded cause in a layer of your choice, and a model solution log. Swap and diagnose. (Designing a fair fault teaches the method faster than solving three.)
+ **(stretch)** The runbook as a script: sketch (in comments only) how `env-check.sh`'s structure from Session 6 could grow a `netcheck` mode — given a URL, run the layer tests in order and print the first failing stage. Which checks are automatable, and which inherently need a human (and why)?

### Common errors and pitfalls

- **Changing three things, then declaring a fix.** Which of the three was it? You will meet this fault again and know nothing more than before. One variable, one retest, one log line.
- **Starting at the layer you last studied.** Recency is not evidence. The checklist order — name, route, connection, TLS, HTTP — exists because upstream failures mimic every downstream symptom.
- **Trusting one vantage point.** "Works from my machine" tests your path, your cache, your `/etc/hosts`. Reproduce from the affected client or it did not happen.
- **Reading "refused" as "down".** Refused means the host **answered**; down-and-filtered is silence (timeout). The dictionary table is worth memorising verbatim.
- **Fixing the client to match a broken server (or vice versa) without recording it.** The next engineer inherits a matched pair of wrongs. The runbook entry — cause named, fix chosen deliberately — is what makes a workaround a decision instead of an accident.

### Session summary

Diagnosis is a method, not a talent: reproduce from the right vantage point, localise to the first failing layer with the error dictionary, name the cause with server-side evidence, change one variable, verify with the original client, and write it all down. Refusal vs timeout, `dig` vs `getent`, LISTEN's bind column, exit 60's sentences — Week 3's vocabulary becomes, in this session, a procedure. Your runbook is now a project deliverable, and Week 4 will extend it upward into HTTP itself.


> ***Key points.***
>
> 
> - Reproduce → localise the layer → one tool per question → one change at a time → verify → log.
> - Refused = answered, port closed there. Timeout = silence, path or filter. Exit 6 = name. Exit 60 = identity. A status code = the network **worked**.
> - Client errors localise layers; server-side evidence (`ss`, logs, config) names causes.
> - The log is the deliverable: symptom → evidence → cause → fix → verification.
> 


### Recommended videos

- **A Basic Kubernetes Debugging Kit: curl, jq, openssl, and Other Best Friends** — Joe Thompson, KubeCon + CloudNativeCon talk (duration not stated on the video page). https://www.youtube.com/watch?v=QtXHkzLtqZE — A worked example of one-tool-per-question debugging at production scale: the dig, openssl and curl segments model this chapter's method with the same toolkit you used today.
