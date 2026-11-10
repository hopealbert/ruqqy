## Chapter 24 — Synthesis: one request, fully explained (project workshop)

### Objectives and time budget

**Session 24 of 24 · 2 hours (≈25 minutes theory/review, ≈95 minutes workshop). Signature lab L27.**

By the end of this session you can:

- integrate the whole course on one artefact: trace a request to the local instrumented service **and** one to a public API, capturing evidence at every layer;
- assemble the course project — The Backend Field Kit, Parts A, B and C — and review it against its rubric before submission;
- merge your Session 9 playbook and Session 18 runbook into a single personal operations handbook, v1;
- state precisely how GO106 (services), GO202 (API design and security) and GO205 (deployment) will build on each strand of this course.

**Deliverables:** the course project submitted; operations handbook v1 committed to the coursework repository.

### The review map

Four weeks, one stack of competencies, each layer resting on the one before:


| **Week** | **Strand** | **What it installed — and who consumes it next** |
| --- | --- | --- |
| 1 | The shell | Fluency, pipelines, scripts with contracts. Consumed by: everything, daily, forever — and explicitly by GO205's deployment work. |
| 2 | Git & GitHub | The object model, reviewed graph change, protected workflow, the running-project repository. Consumed by: every later course's project work, starting GO103 next week. |
| 3 | The network | Layers, addressing, TCP/UDP, DNS, TLS, and the diagnostic method. Consumed by: GO106's service operation, GO202's security reasoning, GO205's production incidents. |
| 4 | HTTP & formats | Wire-level HTTP, methods/status as contracts, headers/cookies/CORS, caching, versions, JSON with its sharp edges. Consumed by: GO106 (building the REST service), GO202 (designing and securing APIs). |


The professional habit the course exists to install, stated once more because it is the whole point: **observe the wire, read the error, name the layer.** Every tool you now own is an observatory for some layer; every error message you met names its layer to anyone who reads it precisely.

### The project, assembled

**Part A — the working repository (10%).** Built in Session 12 and lived in since: README, Go `.gitignore`, templates, protected `main`, `docs/workflow-rules.md`, GO101's skeleton landed by PR, `tools/env-check.sh` maintained. Assessed by the structural audit (Chapter 12, Worked example 12.3 — run it again now, on the repository as it stands after four weeks, and fix what has drifted).

**Part B — the operations handbook (10%).** One collection, symptom-first: the pipelines library (Session 3's `pipelines.sh` with its questions), the Git recovery playbook (Session 9), the network debugging runbook (Session 18), the DNS drill record (Session 16), the TLS inspection record (Session 17). Today's merge task: deduplicate the playbook and runbook into one handbook with a single index page that routes by symptom ("I cannot connect", "my commit is lost", "the name does not resolve") to the right entry in under a minute. That index **is** the usability test: a handbook you cannot navigate under pressure is a diary.

**Part C — the request investigation report (15%).** The remainder of this chapter is its workshop. The report traces **two** targets end to end — the local field-kit service and one public API — and every claim cites captured tool output. No uncited assertions: that rule, from the project specification, is the difference between a report and a story.

#### What "fully explained" means, per layer

For each target, the report must contain, with evidence:

+ **Name.** How the host name resolved: the system's answer (`getent`), DNS facts (`dig`: records, TTL, answering server), any local override in play. For the local target: how `fieldkit.local` or `127.0.0.1` was made to work, and what that choice bypassed.
+ **Connection.** The address and port connected to; the TCP facts observable from your side (timing phases, connection state via `ss` during a held request); the bind posture of the server (`ss` on the local target; inference, labelled as inference, for the public one).
+ **TLS (public target, and the local TLS endpoint).** The chain diagram (leaf → intermediates → root location), issuer, SANs, expiry, negotiated version and cipher — from `openssl s_client` — plus the verification verdict and what would happen past the expiry date.
+ **Request/response.** A full transcript (`curl -v` or the mirror), annotated: method choice, each header's family and purpose (Chapter 20's field guide is your vocabulary), the status code defended (Chapter 19's tribunal standard).
+ **Caching.** The response's cache posture read from its headers; a prediction of second-request behaviour; the verification (conditional request, hit counter, or browser observation).
+ **Body.** The JSON analysed with `jq`: structure summary, types, and at least one precision or absence-vs-null observation (Chapter 23) — for the public API, whatever its payload offers; state explicitly if it offers neither.
+ **Timings.** The five-number breakdown with phases derived (Chapter 13), and one sentence per target naming its dominant phase and the layer that owns it.

#### A worked skeleton (local target, abbreviated)

To calibrate depth — this is a **skeleton**, showing evidence density, not a model answer:

> **Name:** `fieldkit.local` is not a DNS name in this environment. `dig fieldkit.local` returns NXDOMAIN from resolver 198.19.0.1, while `getent hosts fieldkit.local` returns 127.0.0.1 from an `/etc/hosts` entry added in Session 16. All local-target requests therefore resolve through the system path, and `dig` evidence is cited only to prove the override exists.
>
> **TLS:** `openssl s_client -connect 127.0.0.1:18443 -servername fieldkit.local` shows a one-link chain: leaf `CN=fieldkit.local`, issuer `CN=GO102 Lab CA`, SANs `DNS:fieldkit.local, DNS:localhost, IP:127.0.0.1`, valid 9 Nov 2026 – 11 Feb 2029; `Verification: OK` **only** when the Lab CA is supplied (`--cacert`), and exit 60 "unable to get local issuer certificate" otherwise — both transcripts attached. Negotiated: TLSv1.3, TLS_AES_128_GCM_SHA256, ALPN h2.
>
> **Request:** `GET /cache-etag` answered 200 with `Cache-Control: no-cache` and `ETag: "6ca717…"`; the conditional repeat returned 304 with no body (transcripts in Session 21's log). Prediction made before the repeat: revalidation required, body withheld if the tag matched — outcome matched.

Note the voice: claims, then the tool output that carries them, then the interpretation. Three sentences per layer is the density floor, not the ceiling.

### Guided lab — the workshop (L27)

+ **Trace target 1 (local).** Run the full evidence set against the field-kit service, including its TLS endpoint and one caching endpoint. Use `/slow` to make connection states photographable with `ss`. File every capture with a one-line caption as you go — unlabelled captures are unusable by Friday.
+ **Trace target 2 (public).** Choose a public API with a JSON response (your instructor's list, or one you use). On restricted networks, expect the path to include a proxy: name it in the report where the evidence shows it (a CONNECT in the transcript is evidence, not an embarrassment). If direct `openssl s_client` is blocked on your network, analyse the chain via the browser's certificate viewer and **label the substitution** — evidence provenance is part of the grade.
  

> ***Guided lab.***
>
> Both traces cover all seven report sections; every factual sentence in your draft can be pointed at a capture. Test: pick three sentences at random — each must have its output within one page.


+ **Self-review against the rubric.** Score your own Part C draft on the six rubric dimensions (correctness, code/script quality, tests-as-verification-habits, error handling, documentation, design judgement). For the two lowest dimensions, make one concrete improvement each before submission; record the before/after in the workshop notes.
+ **Handbook merge and index.** Merge playbook + runbook; write the symptom index; hand it to a peer (or your future self, via a timed drill): three symptoms, each located in under a minute.
  

> ***Guided lab.***
>
> Final checkpoint: Part A audit re-run and green; Part B indexed and drill-tested; Part C submitted with complete evidence for both targets. Your coursework repository's log shows the whole course, in order, in commits whose messages explain themselves.


### Practice exercises (post-course consolidation)

+ **(core)** Re-run Session 13's public timing trace and compare it with today's: what changed, and which layer owns the change? File the comparison as the first entry of your **continuing** operations log — the handbook is v1, not final.
+ **(core)** Choose the one misconception from the course list (Sessions 7–23) that cost **you** the most time. Write its one-page post-mortem: the belief, the experiment that killed it, the rule you now run instead. This page goes at the front of your handbook.
+ **(stretch)** Set two calendar entries now: the expiry date of the public certificate you analysed (minus 30 days), and a 90-day review of your handbook against whatever GO103/GO106 work has taught you since. The course's last lesson is that maintenance is scheduled, not remembered.

### Common errors and pitfalls (in synthesis work)

- **Narrative without exhibits.** A fluent story about a request, unsupported by output, fails the project's one rule. When a sentence has no capture, either capture it or cut the sentence.
- **Provenance blindness.** Evidence from a different machine, network or day than the claim it supports (the proxy that was in one path and not the other). Label every capture: where, when, which target.
- **Layer-skipping.** Reports that cover HTTP lovingly and hand-wave DNS/TLS with "it resolved and connected securely" fail the specification's "no layer skipped" clause — three evidenced sentences per layer is the floor set by the skeleton above.
- **The handbook as archive rather than instrument.** If the index cannot route a symptom in a minute, reorganise by symptom, not by session. Your future self under pressure is the user; design for them.

### Course summary

You arrived able to program; you leave able to **operate**: the shell as a first-class instrument, Git as a understood graph rather than a spellbook, the network as layers with names and evidence, HTTP and JSON as contracts you can read at the wire. The Backend Field Kit — repository, handbook, investigation report — is the proof and the toolkit: it stays in use through GO103's language work, GO106's service building, GO202's API design and GO205's deployments. Observe the wire, read the error, name the layer.


> ***Key points.***
>
> 
> - Project = A (repository, audited) + B (handbook, symptom-indexed) + C (investigation, every claim cited).
> - Seven sections per trace: name, connection, TLS, request/response, caching, body, timings.
> - Evidence discipline: captioned, provenanced, layer-complete. Narrative without exhibits is not a report.
> - The habit that outlives the course: observe the wire, read the error, name the layer.
> 


### Recommended videos

- **Networking Will Finally Make Sense After This** — Cloud Explainers (≈12 min). https://www.youtube.com/watch?v=cJp3jGulgiM — Re-watch the whole video as the course synthesis: every layer it names is one you have now measured yourself. (Same video as Session 13, re-watched with the full course behind you.)
