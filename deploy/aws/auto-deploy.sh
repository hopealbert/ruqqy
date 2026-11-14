#!/usr/bin/env bash
# Ruqqy — automatic deploy on the EC2 box.
#
# Runs from cron every 10 minutes (see README §9). It pulls origin/main;
# if HEAD moved, it runs deploy/aws/deploy.sh. If that deploy fails, it
# rolls back to the previous HEAD, re-deploys that, and records the
# broken SHA so it is not retried until a newer commit arrives.
#
# Deploys CODE ONLY. It never touches .env, the API_* flags, or any data
# beyond what deploy.sh itself does (idempotent migrations/imports).
# deploy.sh's exit code is the gate: 0 means the stack is up AND the
# smoke test passed; anything else means the deploy failed. A build
# failure never touches the running containers (deploy.sh builds before
# it starts anything), so the dangerous case — a build that succeeds
# but fails the smoke test — is exactly what the rollback covers.
#
# Known limit: this does NOT wait for GitHub CI (go.yml / security.yml).
# The box has no credential that can read CI status for the private
# repo, and adding one (a token or an SSH key for the Actions runner)
# is a trust decision for the owner. The smoke test + rollback is the
# operative gate: broken code gets replaced by the last good build.
# If CI gating is wanted later, see README §9.
set -u

REPO_DIR="/home/ubuntu/ruqqy/repo"
KEY="/home/ubuntu/.ssh/ruqqy-deploy"
LOG="/home/ubuntu/auto-deploy.log"
BLOCKED_FILE="/home/ubuntu/.auto-deploy-blocked-sha"
LOCK="/home/ubuntu/.auto-deploy.lock"

log() { echo "$(date -u '+%Y-%m-%dT%H:%M:%SZ') $*" >> "$LOG"; }

export GIT_SSH_COMMAND="ssh -i $KEY"
cd "$REPO_DIR" || { log "FAIL: cannot cd to $REPO_DIR"; exit 1; }

# One run at a time — cron may overlap a slow deploy.
exec 9>"$LOCK"
if ! flock -n 9; then log "SKIP: another auto-deploy is running"; exit 0; fi

BRANCH="$(git rev-parse --abbrev-ref HEAD)"
if [ "$BRANCH" != "main" ]; then
  log "FAIL: repo is on branch $BRANCH, expected main — manual recovery needed"
  exit 1
fi
if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
  log "FAIL: tracked files modified on the box — refusing to pull over local edits"
  exit 1
fi

git fetch origin main --quiet || { log "FAIL: git fetch failed"; exit 1; }
LOCAL="$(git rev-parse HEAD)"
REMOTE="$(git rev-parse origin/main)"
if [ "$LOCAL" = "$REMOTE" ]; then
  log "OK: up to date at ${LOCAL:0:7}"
  # Record the live SHA even when nothing deployed this run. The
  # marker answers "what is live", and without this a run that starts
  # on a pre-marker copy of this script (bash buffers the file before
  # git pull swaps it) would never write it — as happened on the
  # 2026-11-14 e192ae4 deploy. Local == remote only because a prior
  # auto-deploy succeeded for this SHA (never pull by hand on the box).
  echo "$LOCAL" > "$HOME/.auto-deploy-deployed-sha"
  exit 0
fi
if [ -f "$BLOCKED_FILE" ] && [ "$(cat "$BLOCKED_FILE")" = "$REMOTE" ]; then
  log "SKIP: ${REMOTE:0:7} is a known-bad deploy (see log); waiting for a newer commit"
  exit 0
fi

PREV="$LOCAL"
log "DEPLOY: ${PREV:0:7} -> ${REMOTE:0:7}"
git pull --ff-only origin main --quiet || { log "FAIL: git pull --ff-only failed"; exit 1; }
if bash deploy/aws/deploy.sh >> "$LOG" 2>&1; then
  log "OK: deployed ${REMOTE:0:7} (deploy.sh + smoke passed)"
  echo "$REMOTE" > "$HOME/.auto-deploy-deployed-sha"
  rm -f "$BLOCKED_FILE"
  exit 0
fi

log "FAIL: deploy of ${REMOTE:0:7} failed — rolling back to ${PREV:0:7}"
echo "$REMOTE" > "$BLOCKED_FILE"
git reset --hard --quiet "$PREV" || { log "FAIL: rollback reset failed — site may still run the broken build; manual recovery needed (README §8)"; exit 1; }
if bash deploy/aws/deploy.sh >> "$LOG" 2>&1; then
  log "OK: rolled back to ${PREV:0:7} and re-deployed (smoke passed)"
  echo "$PREV" > "$HOME/.auto-deploy-deployed-sha"
  exit 0
fi
log "FAIL: rollback deploy of ${PREV:0:7} also failed — manual recovery needed (README §8)"
exit 1
