## Session 18 — Scripted Releases and the Rollback Drill

**Session 18 of 24 · about 2 hours (35 min theory / 85 min hands-on)**

**Objectives.** By the end of this session deployment is a boring, scripted, reversible act: versioned release directories, an atomic symlink switch, a health gate that refuses bad releases automatically — and a rollback you have executed under time pressure, not merely written.

### Theory: deployment as re-pointing

Session 16's layout contains this session's entire design. A release is deployed when its directory exists under `/opt/ordersvc/releases/<version>/`; it goes **live** when the `current` symlink points at it and the service restarts; it is **verified** when the health gate passes against the newly started process. Each property is load-bearing:

- **Atomicity.** `ln -sfn` replaces a symlink in one operation. There is no moment when the service's path is half-copied — the failure mode of "deploy by copying files over the running binary", which produces torn deployments, is designed out rather than disciplined away.
- **The old release still exists.** Rollback is not a rebuild, a checkout, or a redeploy (misconception 9): it is re-pointing `current` at the previous directory — an artefact that was built by the pipeline, verified when it was live, and untouched since. This is why Session 11 forbade `latest`: rollback must name its target **exactly**.
- **The health gate is the deploy's verdict.** The new release must pass its own `/healthz` — repeatedly, over up to fifteen seconds, because a Go service with migrations and connection pools is not instant — before the deploy is allowed to **succeed**. On failure the script restores the previous symlink, restarts, and exits non-zero. A deploy that leaves a broken release live and reports success is worse than no automation; the gate is what makes the script trustworthy enough to be boring.
- **Data compatibility bounds the whole design.** Rollback reverts code instantly; it reverts **data** never. If the new release's migration dropped a column the old code reads, re-pointing the symlink restores a binary that crashes on the current schema. Session 12's expand-and-contract discipline is what keeps the symlink trick legal: schema changes arrive in backward-compatible steps precisely so that "previous code + current data" is always a runnable combination. When it is not — a genuinely breaking data change — the honest procedure is a **forward** fix or a coordinated restore (Session 12), and the release notes (Session 11) are where that risk was supposed to be written down **before** deploy day.

#### The Makefile is the operational interface

Developers should not memorise script paths; the project root offers `make deploy`, `make rollback`, `make smoke` (Session 23's target), `make image`. The Makefile computes the version once — `git describe --tags --always --dirty`, a tag when HEAD is tagged, else the commit — and passes it everywhere: the binary stamp, the image name, the deploy argument. One computation, every consumer agreeing (the Session 15 wire, completed).

### Worked example: deploy.sh and rollback.sh

```sh
#!/usr/bin/env bash
# deploy.sh <version> — health-gated release switch (Session 18).
set -euo pipefail

VERSION="${1:?usage: deploy.sh <version>}"
APP_ROOT="${APP_ROOT:-/opt/ordersvc}"
TARGET="$APP_ROOT/releases/$VERSION"
RESTART_CMD="${RESTART_CMD:-systemctl restart ordersvc}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8080/healthz}"

[ -x "$TARGET/ordersvc" ] || {
    echo "deploy: $TARGET/ordersvc is missing or not executable" >&2
    exit 1
}

PREVIOUS=""
if [ -L "$APP_ROOT/current" ]; then
    PREVIOUS="$(basename "$(readlink "$APP_ROOT/current")")"
fi

echo "deploy: $PREVIOUS -> $VERSION"
ln -sfn "$TARGET" "$APP_ROOT/current"
# Remember where we came from: rollback.sh reads exactly this.
printf '%s\n' "$PREVIOUS" > "$APP_ROOT/.previous-release"

echo "deploy: restarting service"
$RESTART_CMD

echo "deploy: health gate $HEALTH_URL"
for _ in $(seq 1 15); do
    if curl -fsS "$HEALTH_URL" >/dev/null 2>&1; then
        echo "deploy: healthy — release $VERSION is live"
        exit 0
    fi
    sleep 1
done

echo "deploy: HEALTH GATE FAILED for $VERSION" >&2
if [ -n "$PREVIOUS" ]; then
    echo "deploy: restoring previous release $PREVIOUS" >&2
    ln -sfn "$APP_ROOT/releases/$PREVIOUS" "$APP_ROOT/current"
    printf '%s\n' "$VERSION" > "$APP_ROOT/.previous-release"
    $RESTART_CMD || true
fi
exit 1
```

Details that matter. `set -euo pipefail` — the script dies on the first unexpected failure rather than deploying **through** an error (the exam rubric's error-handling dimension, in three flags). The pre-flight `[ -x ... ]` check refuses to switch to a release that is not there. `.previous-release` is a one-line state file written **before** the health gate runs, so even a failed deploy leaves rollback's information correct — note the failure branch rewrites it to the **failed** version, making the two releases toggle cleanly: rollback from a bad state returns to the good one, and a second rollback (roll-forward) returns to the release you were testing. `rollback.sh` is the same shape minus the pre-flight novelty: read `.previous-release`, verify the target still exists, switch, restart, gate, report.

#### Executed evidence: the drill, rehearsed in simulation

These scripts were not merely written for this pack; they were **run** during its production, against a faithful local simulation of the Session 16 layout (real release directories holding real stamped static builds, a starter script standing in for `systemctl` — the `RESTART_CMD` seam exists precisely so the logic is testable without a server; on the VPS the default `systemctl restart ordersvc` applies). The observed sequence:

+ Deploy `v1.4.1` → health gate passes; `/version` answers `{"version":"v1.4.1"}`.
+ Deploy `v1.4.2` → healthy; `/version` now `v1.4.2`. The smoke script (Session 23) against the live port: `SMOKE OK: order 4 created and fetched`.
+ `rollback.sh` → `v1.4.1` live again; a second rollback → `v1.4.2` (the toggle, as designed).
+ Deploy a deliberately broken release `v9.9.9-broken` (a binary that exits on a configuration error): the script prints `deploy: HEALTH GATE FAILED for v9.9.9-broken`, then `deploy: restoring previous release v1.4.2`, and exits 1. Afterwards `current` points at `v1.4.2`, and the service answers `/version` and `/healthz` as the good release.

Every claim in the theory section above — atomic switch, gate verdict, automatic restoration, toggle semantics — is a behaviour observed in that run, and the lab reproduces it on your VPS with the real supervisor.

### Deepening: rollback.sh in full, and the drill log's shape

```sh
#!/usr/bin/env bash
# rollback.sh — re-point `current` at the previous release (Session 18).
# Not a redeploy: the previous artefact was built and verified earlier;
# we only move the symlink and restart. Running rollback twice rolls
# forward again — the two releases toggle.
set -euo pipefail

APP_ROOT="${APP_ROOT:-/opt/ordersvc}"
RESTART_CMD="${RESTART_CMD:-systemctl restart ordersvc}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8080/healthz}"
STATE="$APP_ROOT/.previous-release"

[ -s "$STATE" ] || { echo "rollback: no previous release recorded" >&2; exit 1; }
TARGET_VERSION="$(cat "$STATE")"
[ -x "$APP_ROOT/releases/$TARGET_VERSION/ordersvc" ] || {
    echo "rollback: release $TARGET_VERSION no longer exists on disk" >&2
    exit 1
}

CURRENT_VERSION="$(basename "$(readlink "$APP_ROOT/current")")"
echo "rollback: $CURRENT_VERSION -> $TARGET_VERSION"
ln -sfn "$APP_ROOT/releases/$TARGET_VERSION" "$APP_ROOT/current"
printf '%s\n' "$CURRENT_VERSION" > "$STATE"

echo "rollback: restarting service"
$RESTART_CMD

for _ in $(seq 1 15); do
    if curl -fsS "$HEALTH_URL" >/dev/null 2>&1; then
        echo "rollback: healthy — release $TARGET_VERSION is live"
        exit 0
    fi
    sleep 1
done
echo "rollback: release $TARGET_VERSION did not become healthy" >&2
exit 1
```

Read the failure branches as carefully as the happy path: rollback **refuses** to invent a target (no state file, no rollback — the operator must name a version and use `deploy.sh`, which is the honest interface for "go to that specific release"); it refuses to point at a directory that no longer exists (Appendix E's retention failure, caught before the switch rather than after); and note the one asymmetry with `deploy.sh` — a failed rollback does not auto-restore, because at that point both directions are suspect and the next decision belongs to a human reading journals, not to a script nesting its own recovery. Automation has a depth limit; this line is where the course draws it, deliberately.

The drill log's shape (the deliverable), filled from the pattern of the pack's executed simulation — yours will carry your VPS's real numbers:


> 
> **Rollback drill — [date].** Releases involved: live v1.4.2 → target v1.4.1. Fault injected: release v9.9.9-broken (exits on configuration error at boot). Detection: health gate during `deploy.sh` — automatic, no human detection time. Gate behaviour: `HEALTH GATE FAILED`, previous release restored by the script, exit 1. Manual drill (timed): `make rollback` executed at T+0; `/healthz` green through the public HTTPS path at T+[your seconds]; `/version` witness: v1.4.1. Roll-forward: second rollback returned v1.4.2, healthy. Fumbles: [the honest line — a forgotten `daemon-reload`, a wrong terminal, none]. Data note: no migration accompanied the broken release; expand-and-contract status of current schema: compatible with both versions.
> 


### Guided lab: the timed drill

(VPS lab; core lab 18.)

+ Implement `deploy.sh` / `rollback.sh` and the Makefile targets for your Capstone, following the worked example. Deploy two successive real versions through the script; record `/version` after each.
+ The drill: with a partner timing (or a stopwatch and honesty), deliberately break the live service using a prepared bad release (a binary with an invalid configuration requirement is ideal — it fails exactly as production failures do, at boot). Start the clock at detection; run `make rollback`; stop the clock when `/healthz` is green on the previous release through the **public HTTPS path** (Session 17), not just locally.
+ Log the drill in the runbook: time to restore, what the health gate caught, what you fumbled. The Week 3 milestone grades this log; a suspiciously perfect first drill is less credible than a timed, fumbled, improving one.
+ Repeat once, aiming to halve the fumble time — the scripts do not change; the operator does.


> ***Guided lab.***
>
> 
> two scripted deploys, a timed rollback drill with a written log, and a broken release demonstrably refused by the health gate (auto-restored, non-zero exit). Week 3's checkpoint is now within reach: pipeline, server, proxy, scripts — the live deployment, complete.
> 


### Practice exercises

+ **(Core)** Core lab 18: deploy/rollback scripts plus the drill log.
+ **(Core)** State-file critique: `.previous-release` holds exactly one generation. Describe a realistic sequence in which that is insufficient (two bad releases in a row will do), and extend the design — a small history file, or timestamped records — without giving up the toggle's simplicity for the common case. Implement your extension.
+ **(Core)** The health gate polls for 15 seconds. A release whose dependency (the database) is briefly down at deploy time fails the gate and rolls back — arguably correctly. Argue both readings, then state the policy you would encode for the Capstone, distinguishing "service unhealthy" from "service not yet given a fair chance".
+ **(Stretch)** Stretch exercise 4 (outline): graduate the drill to blue/green — two units (Session 16's stretch), two ports, Caddy switching upstream on deploy; rollback becomes a proxy edit. Compare honestly: what did the symlink design already give you, and what does blue/green actually add?

### Common errors and pitfalls

- **Deploy scripts that copy files into place.** Torn states, un-reproducible binaries, no clean previous. Directories plus a symlink, or accept that rollback is a hope.
- **A gate that checks the wrong process.** The health URL must reach the **new** release — checking a load-balanced or proxied endpoint that still routes to the old one gates nothing. In this course's layout the gate hits the service's own port directly; the **smoke** check (Session 23) is the one that goes through the public path.
- **Restart commands that cannot fail loudly.** `$RESTART_CMD || true` appears exactly once in the script — in the failure-recovery branch, where pressing on is correct. Everywhere else, a failed restart must fail the deploy.
- **Practising rollback for the first time during an incident.** The drill exists because the first execution of any procedure teaches the procedure. Incident time is for executing rehearsed motions, and Week 3's milestone wants the rehearsal log, timestamps and all.

### Session summary


> ***Key points.***
>
> 
> Releases are directories; going live is a symlink; the health gate decides whether the deploy happened; rollback re-points to the previous known-good artefact — legal because migrations are expand-and-contract, and provable because you drilled it under a clock. Week 3 closes with the full path — commit, gates, published image, scripted deploy, HTTPS, rollback — operating end to end. Week 4 asks the dangerous question: is one server enough, and what exactly would Kubernetes add?
> 


### Recommended videos

- **CI/CD With GitHub Actions Tutorial: Build, Test and Deploy Automatically** — CodeFlow Daily, about 12 min. Its opening minutes on why manual deployment fails are this session's motivation; the pipeline it builds is the one your deploy script now extends to the server. https://www.youtube.com/watch?v=K4FKwdNMDyI
