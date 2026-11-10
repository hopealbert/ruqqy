## Chapter 24 — Threat-model the capstone; milestone integration and exam briefing

**Objectives.** Run a lightweight threat model for the capstone; integrate all course controls into the milestone deliverable. **Time budget:** 2 hours — theory ≈35 minutes, worked example and lab ≈85 minutes.

### Theory

#### Why model threats at all

Every preceding chapter answered a **known** question: BOLA, mass assignment, token theft, stuffing. Threat modelling is the discipline for the questions nobody has asked yet about **your** system: given its actual components, data flows and trust boundaries, what could an attacker want, where would they stand to get it, and which of your controls — honestly assessed — stops them? The output is not a binder; it is a short table of threats, each with a mitigation or an explicitly accepted risk, that the next engineer can re-run when the system changes.

**STRIDE** is the mnemonic checklist, one category per element of your diagram:


| **Spoofing** | Pretending to be someone/something else | Authentication (Ch. 8–12); token verification pinned and tested (Ch. 10–11, 23) |
| --- | --- | --- |
| **Tampering** | Modifying data or code in transit/at rest | TLS (Ch. 18); signed tokens; integrity of audit store (Ch. 22) |
| **Repudiation** | Denying an action you performed | Audit events with subject, object, time (Ch. 22) |
| **Information disclosure** | Reading what you should not | Authorisation (Ch. 13–14); DTOs (Ch. 19); existence-hiding 404s |
| **Denial of service** | Making it unavailable | Rate limits and caps (Ch. 4, 20, 21); timeouts; backoff asymmetry |
| **Elevation of privilege** | Gaining rights you should not have | Function-level authorisation (Ch. 14, 20 API5); mass-assignment defences (Ch. 19) |


The **method** fits on an index card — the "lite" the chapter title promises, sized for one service and one sitting: (1) draw the system — components, data flows, and **trust boundaries** (the lines where unauthenticated becomes authenticated, user data becomes internal, your network meets a third party); (2) walk each element with STRIDE and write candidate threats in plain sentences ("an attacker who steals a refresh token can…"); (3) for each, name the existing mitigation and **the evidence it works** (a test or transcript — this course has produced them chapter by chapter), or record the gap; (4) disposition every gap: fix now, or accept with a reason and an owner. A threat model that ends without dispositions is a worry list.

Two habits make it valuable rather than theatrical. Threats are stated **against the diagram you actually have**, not a generic web app — the capstone's Redis token store, its gateway position, its IdP branch are its real attack surface. And the model is **re-run on change**: a new integration is a new data flow across a boundary, which is exactly the moment Chapter 20's API10 questions get asked with the diagram open.

### Worked example 24.1 — the capstone, modelled

The capstone's elements: **clients** (browser storefront, mobile app) → **gateway/TLS termination** → **API service** (Gin: auth, orders, products) → **PostgreSQL** (users, orders), **Redis** (sessions, refresh families, rate counters, denylist), **IdP** (delegated login, branch), **upstream supplier API** (consumed server-side). Trust boundaries: internet↔gateway; API↔data stores (internal network); API↔IdP and API↔supplier (third parties).


| **Cat.** | **Threat (against this diagram)** | **Mitigation + evidence** |
| --- | --- | --- |
| S | Stolen access token replayed against the API | 15-minute lifetime; denylist on logout bounds the window — Ch. 11 transcripts |
| S | Refresh-token theft reused after rotation | Family revocation on reuse detection — Ch. 11 reuse transcript kills the whole family |
| T | Request tampered between gateway and API | Internal hop inside the deployment boundary; policy stated in Ch. 18 note |
| T | Attacker edits another customer's order | Ownership enforced in the service layer — Ch. 13 attack suite |
| R | Customer denies placing a large order | `order.placed` audit event with subject, IP, request ID — Ch. 22 schema |
| I | Profile endpoint leaks credential material | Response DTOs; no hash field exists to leak — Ch. 19 fixed transcript |
| I | Old API version still exposes pre-fix endpoints | Route↔contract diff in CI; zombie-route test — Ch. 20 |
| D | Credential stuffing floods login | Per-IP limits + progressive delays — Ch. 21/22 transcripts |
| D | Export endpoint exhausts workers | Caps + per-account limit on expensive class — Ch. 21 table |
| E | Customer calls staff refund function | Policy matrix binding + service check — Ch. 14 matrix; API5 sweep transcript |
| E | Profile update promotes attacker to admin | Request DTO has no role field — Ch. 19 attack replayed, no effect |


Eleven rows, each traceable to a chapter's evidence — that traceability is the difference between a threat model and a brainstorming session. The gaps the exercise surfaces for a real deployment (WAF positioning, backup integrity, the supplier API's own compromise — API10) go into the review with owners and dates; in this course's capstone they are recorded as accepted-for-scope with GO205's deployment material named as their home.

### Guided lab — run the model, ship the milestone

1. Draw your capstone as built (not as planned): every component, store and third party from the running system, with trust boundaries marked. Diff it against Worked example 24.1's list and explain every delta.
2. STRIDE-walk each element in a timed pass (ten minutes per element, no more). Write threats as attacker sentences; merge duplicates; you should land between ten and twenty.
3. Complete the table: mitigation + **evidence pointer** (chapter, test or transcript) or gap. Gaps get dispositions and owners. Accepted risks are written in the same table — an accepted risk recorded is engineering; unrecorded, it is negligence waiting for a date.


> ***Guided lab.***
>
> Pick any row at random: you can open the evidence it cites within one minute. If you cannot, the row is a claim, not a control.


4. Assemble the milestone: the security review document now contains the OWASP sweep (Ch. 19–20), the permission matrix (Ch. 14), the rate-limit table (Ch. 21), the audit schema (Ch. 22), and this threat model — one coherent document, cross-referenced, ready for the milestone review.

**Deliverable:** the capstone threat model and the integrated milestone security review — the artefact the capstone milestone of this course's project is assessed against.

### Practice exercises

1. **(core)** Add the capstone's **password-reset email** flow to the diagram. STRIDE it: find at least one threat in three different categories and give each a mitigation or a disposition.
2. **(core)** A new feature arrives: "staff can impersonate a customer to debug their cart". Threat-model just this feature — which categories light up, and what audit/policy controls make it shippable (or argue it is not shippable).
3. **(core)** Your threat table claims TLS mitigates tampering between gateway and API, but the deployment runs them in different trust zones. Rewrite the row honestly and state the fix options with their costs.
4. **(stretch)** Re-run the model for a **multi-tenant** version of the capstone (many shops, one platform). Which rows change category or severity, which new boundary appears, and which Chapter 13/14 mechanisms carry the tenant rule?

### Common errors and pitfalls

- **Modelling a generic system.** "Attackers might hack the database" is not a threat; "a customer token replayed from logs the attacker read via the debug endpoint" is. Diagram first, specifics always.
- **Mitigations without evidence.** Every control in this course produced a transcript or a test. The model cites them; unverifiable controls are listed as gaps until they produce evidence.
- **One-and-done modelling.** The document's value decays with every feature. Tie re-runs to change: new integration, new role, new data store — model again, briefly.
- **Risk acceptance by silence.** A gap nobody wrote down was not accepted; it was missed. The table's disposition column is where engineering judgement lives.

### Session summary


> ***Key points.***
>
> 
> - Threat modelling: diagram the real system with trust boundaries → STRIDE-walk each element → threats as attacker sentences → mitigation **with evidence** or a dispositioned gap.
> - The capstone's model traces every row to a chapter's control and its transcript — the course's security story on one page.
> - Re-run on change; accept risks in writing, with owners; never by silence.
> - The milestone deliverable is one integrated review: OWASP sweep, permission matrix, rate-limit table, audit schema, threat model.
> 


### Recommended videos

- **Microsoft Threat Modeling Tool Tutorial: STRIDE Step by Step** — Evoluguard Academy, ≈10 min — https://www.youtube.com/watch?v=hBkmvuqnRqM — Watch the trust-boundary step (2:37) and the triage states (4:20) before the lab; its e-commerce example and its "threat the tool can't name" segment (6:58, an SSRF importer — your Chapter 20) mirror the capstone exercise closely. The tool is optional; the method transfers to paper unchanged.
