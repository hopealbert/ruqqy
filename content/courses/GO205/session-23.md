## Session 23 — Capstone Deployment Sprint I: The Full Pipeline, For Real

**Session 23 of 24 · about 2 hours (30 min theory / 90 min hands-on)**

**Objectives.** Deliver the Capstone's GO205 milestone end-to-end through the pipeline this course built — CI gates, published image, scripted health-gated deploy, migrations as a release step, scripted smoke tests over HTTPS — with no manual shortcuts, and a completed release checklist as the record.

### Theory: the release checklist and the smoke test

Everything before this session built a mechanism. This session operates it **as a release**, which adds the layer mechanisms do not provide: a checklist that forces the questions in the right order. The course's pre-flight, in sequence:

+ **Gates green.** The CI run for the exact commit is green — all of Session 14's checks, required and passed.
+ **Image tagged and recorded.** The version tag exists; its digest is fetched from the registry and entered in the release record **before** deployment (Session 11: the digest is the identity; fetch it while calm).
+ **Configuration reviewed.** The diff of supplied configuration for this release (env files, secret files rotated or created) is written in the release notes — including "no configuration change" when that is the truth.
+ **Backup taken.** Session 12's `backup.sh`, run now, verified to exist with a plausible size. A release that migrates data without a fresh backup is a release one typo from a restore-to-yesterday.
+ **Rollback target known.** The previous release's version and digest, named in the record. Not "the previous one" — its exact identity, checked against what is currently live (`/version` answers; the record and the service must agree **before** you change anything).
+ **Migration step ready.** The migration command is part of the deploy sequence, run before the new code starts (Session 12), expand-and-contract confirmed for this release's changes.

The **smoke test** closes the loop after deployment. `/healthz` passing proves the service believes it can work; the smoke script proves a **user-visible behaviour** works through the **public** path — DNS, TLS, proxy, service, database, cache:

```sh
#!/usr/bin/env bash
# smoke.sh <base-url> — post-deploy smoke tests (Session 23).
# Goes beyond /healthz: it proves a real order can be placed and read
# back through the public path.
set -euo pipefail

BASE="${1:?usage: smoke.sh <base-url>}"
fail() { echo "SMOKE FAIL: $*" >&2; exit 1; }

curl -fsS "$BASE/healthz" | grep -q '"ok"' || fail "health check at $BASE/healthz"

ORDER="$(curl -fsS -X POST "$BASE/orders" \
    -H 'Content-Type: application/json' \
    -d '{"customer":"Smoke Test","item":"smoke-widget","qty":1,"unit_price_cents":100}')" \
    || fail "create order"
ID="$(printf '%s' "$ORDER" | sed -n 's/.*"id":\([0-9][0-9]*\).*/\1/p')"
[ -n "$ID" ] || fail "no order id in create response: $ORDER"

curl -fsS "$BASE/orders/$ID" | grep -q '"smoke-widget"' \
    || fail "fetch order $ID"

echo "SMOKE OK: order $ID created and fetched via $BASE"
```

This script's output from a real run exists — during pack production it was executed against the simulation deployment and printed `SMOKE OK: order 4 created and fetched` — and in the lab it runs against your live HTTPS endpoint, where its success line becomes a line in the release record. Note its hygiene: the smoke customer and item are unmistakably synthetic (Session 8's seed discipline), and the script creates exactly one order, named so operations can recognise and disregard it. Smoke data that pollutes analytics is a known self-inflicted wound; label yours.

Versioning the release: this sprint cuts the Capstone's **v1.0** (or your project's next honest number) as a git tag, which is what makes Session 15's pipeline publish the release tag rather than a `sha-` one. The release is **announced and recorded** in the project's release notes (Session 11's five lines) as part of the sprint, not reconstructed at the milestone review.

### Deepening: the checklist as a fillable artefact

Print it, copy it into the release record, and answer every line with evidence — a link, a digest, a filename — never a bare tick:


> 
> **Release checklist — [project] [version].** ☐ CI quality run for commit `[sha]`: green (run link). ☐ Release workflow run: published (run link). ☐ Image digest recorded from the registry: `sha256:…` ☐ Tag, digest, and binary stamp are one value (stamp source: pipeline computation). ☐ Configuration diff vs previous release written (or "none"). ☐ Migration step identified; expand-and-contract class confirmed (or "no migration"). ☐ Fresh backup taken: filename, size, timestamp; storage location off-host confirmed. ☐ Rollback target named exactly: version + digest; release directory present on the server. ☐ Current live version witnessed **before** deploy (`/version` output pasted). ☐ Deploy executed by script; health gate verdict pasted. ☐ Smoke test via the public HTTPS path: output pasted. ☐ Post-deploy `/version` agrees with the record. ☐ Release notes entry written (Session 11's five lines). ☐ Announcement made in the project's channel/record.
> 


Two of the lines repay defence, because teams cut them first. **Witnessing the current version before deploy** catches the quiet catastrophe where the server is not running what everyone believes it is running — every subsequent step would then be evidence about a fiction. And **the configuration diff** is the line that forces Session 11's "a config change is also a release" from slogan into record: if the diff section is empty by default rather than by examination, the checklist has already failed at its real job, which is making a human look, once, at the whole change — code, config, data — before the machine performs it.

### Guided lab: the full release

(VPS lab; core lab 23.)

+ Cut the version tag; confirm the pipeline publishes the versioned image; record the digest from the registry.
+ Work the pre-flight checklist in writing — every item answered with evidence (links, digests, the backup's filename and size), not ticks from memory.
+ Deploy via the pipeline's artefact and Session 18's script: fetch the image's binary into `releases/<version>/`, run the migration step, `make deploy`, watch the health gate's verdict.
+ Run `make smoke` against the public HTTPS endpoint. Paste the `SMOKE OK` line into the release record.
+ Verify `/version` through the public path and compare with the record: tag, digest, and stamp — three witnesses, agreeing (Session 15's lab, now as a production act).


> ***Guided lab.***
>
> 
> Capstone release live on the VPS entirely via the pipeline and scripts — a human typed no `scp`, edited no file on the server, and compiled nothing there. The completed checklist and smoke output are filed with the release record. Any manual shortcut taken "just this once" restarts the lab; the milestone being proven is precisely that none are needed.
> 


### Practice exercises

+ **(Core)** Core lab 23: the full release with checklist and smoke evidence.
+ **(Core)** Checklist critique: run a blameless review of your own checklist — which item would have caught the last real failure you know of (yours, or a public postmortem you have read)? Which item is ceremony — performed but incapable of failing? Strengthen one, delete none (justify each deletion candidate in the review instead).
+ **(Core)** Smoke-test design: extend `smoke.sh` by two checks that matter for **your** Capstone beyond the order flow (an authenticated endpoint; the GO204 worker's visible effect). Keep the script under a minute and its data unmistakably synthetic; explain each addition's failure meaning in one line.
+ **(Stretch)** Automate the checklist's first three items into a `make release-preflight` target that prints the evidence block (CI status via `gh`, digest via the registry API, current live version) ready to paste into the release record. The human still judges; the machine gathers.

### Common errors and pitfalls

- *Deploying the `sha-` image "because the tag build is still running".** The milestone's claim is a **release*: the version tag is the identity the defense will trace. Wait the minutes.
- **Checklist from memory after the fact.** A checklist reconstructed post-release proves the author can write, not that the checks gated anything. The artefact is timestamped evidence produced **during** the release.
- *Smoke tests against `localhost`.* That path skips DNS, TLS, and the proxy — three of the layers users actually traverse. The public URL is the only honest target, which is why `make smoke`'s default argument is the HTTPS endpoint.
- **Skipping the backup because "this release has no migration".** Schemas are not the only data risk; the backup is cheap, timestamped, and Session 24 will restore from one as a drill. Take it every release; the habit is the control.

### Session summary


> ***Key points.***
>
> 
> A release is a procedure, not an event: pre-flight evidence (gates, digest, configuration diff, fresh backup, named rollback target, migration readiness), a scripted health-gated deploy of the pipeline's versioned artefact, and a smoke test through the public path proving user-visible behaviour. The Capstone's milestone release is live, with the paperwork to prove how it got there. Session 24 attacks it — rotation, restore, rollback — and assembles the evidence pack that closes the course.
> 


### Recommended videos

- **CI/CD With GitHub Actions Tutorial: Build, Test and Deploy Automatically** — CodeFlow Daily, about 12 min. One final viewing of the full arc — workflow at 4:58, tests at 6:18, publish at 8:51 — as the checklist's first three items made visible. https://www.youtube.com/watch?v=K4FKwdNMDyI
