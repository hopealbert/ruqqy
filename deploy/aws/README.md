# Ruqqy — ALL-IN-ONE AWS EC2 deployment (no Coolify)

Deploys EVERYTHING on ONE `t3.small` (2 vCPU, 2 GB RAM) in `eu-north-1`
(Stockholm), behind Caddy (TLS): the 6 Go services + gateway + the
Next.js frontend + one local Postgres 17 (all service databases AND
the legacy Prisma database). No Vercel frontend, no Neon for the live
database. Owner decision 2026-11-14.

Instance (already launched): `i-093a25410136210bf`, public IP
`16.192.218.208`, public DNS
`ec2-16-192-218-208.eu-north-1.compute.amazonaws.com`, Ubuntu 24.04,
30 GB gp3, security group 22/80/443 only. Run-rate ≈ $15–17/mo
(compute) + $2.40/mo (disk) ≈ **$18–20/mo**, ≈ $108–118 over the
6-month $100 credit + starter credits; after 14 May 2027 the account
must convert to Paid or it closes (AWS free-plan terms).

Region note: a Free-plan AWS account is locked to ONE assigned region
(here eu-north-1). London (eu-west-2) is blocked with a 403 SCP denial
until the account is upgraded to Paid AND "advanced features" are
activated — both one-way doors. Stockholm is fine: the database lives
on the box, so London's proximity advantage is gone; the only
cross-region traffic is the one-time data copy from Neon (London).

## 0. Prerequisites — what the parent agent must do first

This coordinator cannot use a browser, and outbound SSH from the
coordinator VM is BLOCKED by the runtime. Everything below that
touches the box happens in the EC2 Instance Connect browser terminal
(HTTPS). The two browser tasks below are the parent agent's job.

### A. GitHub repo access (the repo is PRIVATE)

`git clone https://github.com/hopealbert/ruqqy.git` will 404
without credentials. The repo is cloned over SSH with a **read-only
deploy key** generated ON the server (the private key never leaves
the box):

```sh
# On the server (Instance Connect terminal):
ssh-keygen -t ed25519 -N "" -f ~/.ssh/ruqqy-deploy -C "ruqqy-deploy"
cat ~/.ssh/ruqqy-deploy.pub
ssh-keyscan github.com >> ~/.ssh/known_hosts
```

Add the printed public key as a deploy key on the repo (GitHub →
repo Settings → Deploy keys → Add deploy key, read-only, no write
access). Then clone:

```sh
GIT_SSH_COMMAND="ssh -i ~/.ssh/ruqqy-deploy" git clone git@github.com:hopealbert/ruqqy.git ~/ruqqy/repo
```

The key is read-only and scoped to this one repo. A password-based
token (fine-grained PAT) was tried first and is NOT the route: the
GitHub password needed for sudo-mode confirmation was rejected
repeatedly, so the deploy key replaces it.

### B. The deploy/aws files (uncommitted in the coordinator's tree)

Until these files are committed and pushed, the clone above does NOT
contain them. Transfer each file into the Instance Connect terminal
with a quoted heredoc (no shell expansion, so `$` in content survives).
Do them in this order — `setup-server.sh` first (it installs the tools
the rest need), then the compose/Caddy/env files, then `deploy.sh` and
`smoke.sh`, then this README:

```sh
cd ~/ruqqy/repo/deploy/aws
cat > setup-server.sh <<'RUQQY_EOF'
<paste deploy/aws/setup-server.sh>
RUQQY_EOF
cat > docker-compose.yml <<'RUQQY_EOF'
<paste deploy/aws/docker-compose.yml>
RUQQY_EOF
cat > Caddyfile <<'RUQQY_EOF'
<paste deploy/aws/Caddyfile>
RUQQY_EOF
cat > env.template <<'RUQQY_EOF'
<paste deploy/aws/env.template>
RUQQY_EOF
cat > deploy.sh <<'RUQQY_EOF'
<paste deploy/aws/deploy.sh>
RUQQY_EOF
cat > smoke.sh <<'RUQQY_EOF'
<paste deploy/aws/smoke.sh>
RUQQY_EOF
chmod +x setup-server.sh deploy.sh smoke.sh
```

Transfer this README last, with a DIFFERENT delimiter typed at the
prompt — `cat > README.md <<'RUQQY_DOC_EOF'`, paste this file, then
type `RUQQY_DOC_EOF` to close. It cannot be pasted with `RUQQY_EOF`:
this file itself contains bare `RUQQY_EOF` lines (the terminators
above), and a heredoc ends at the first such line.

Heredoc safety (the rule for every paste): the delimiter used to
paste a file must not appear as a bare line inside that file. Every
file was checked: none of the six files above contains a bare
`RUQQY_EOF` line, and this README contains no bare `RUQQY_DOC_EOF`
line. The delimiter is always quoted (`<<'RUQQY_EOF'`), so nothing
inside is expanded. Keep the files self-contained: they do not fetch
anything from the coordinator VM.

### C. A two-line change to the repo's root Dockerfile

The frontend image build needs a reachable legacy database
(`next build` runs generateStaticParams, which queries it through
Prisma), but the root `Dockerfile` declares no `DATABASE_URL` build
arg. Apply this patch to the cloned repo BEFORE building (working
tree only — it is a supporting change for review, not committed):

```diff
 # ---- Build ------------------------------------------------------------------
 ...
 ARG NEXT_PUBLIC_META_PIXEL_ID
 ENV NEXT_PUBLIC_META_PIXEL_ID=$NEXT_PUBLIC_META_PIXEL_ID
-RUN npm run build
+ARG DATABASE_URL
+# Build-time database URL: `next build` runs generateStaticParams,
+# which queries the legacy database through Prisma. Passed as a build
+# arg by the AWS deploy (docker-compose.yml); when absent, the build
+# behaves exactly as before.
+RUN DATABASE_URL="${DATABASE_URL}" npm run build
```

Without this, the frontend image build fails (Prisma has no
DATABASE_URL at build time). The change is backwards-compatible:
Coolify/Vercel builds that pass no DATABASE_URL arg behave as today.

### D. The Neon branch source (already done)

Branch `cutover-2026-11-14` exists on project `ruqqy`
(source only — the live database moves to the box). Its connection
values are in `~/workspace/tmp-probe/neon-branch.env` (0600) on the
coordinator VM: 8 lines, pooled host for the six service URLs and the
direct host for `NEON_SQL_HOST` / `NEON_CONN`.

## 1. Server setup (Instance Connect terminal)

```sh
cd ~/ruqqy/repo
bash deploy/aws/setup-server.sh
```

Installs Docker + compose, Go 1.27.4, **postgresql-client-18**
(from PGDG — Neon is PostgreSQL 18 and Ubuntu 24.04 ships client 16,
which cannot dump a PG 18 server), python3, git, curl, jq, and a
2 GB swap file (the t3.small has 2 GB RAM; the Next.js build spikes
past it — see §3). Log out and back in (or `newgrp docker`) before
running docker without sudo for the first time.

## 2. Fill in .env on the server (0600, never committed)

```sh
cd ~/ruqqy/repo
cp deploy/aws/env.template deploy/aws/.env && chmod 600 deploy/aws/.env
```

Then add the two Neon source lines. They live in the coordinator's
`~/workspace/tmp-probe/neon-branch.env` — the parent agent types
them into the terminal (never into chat). **Do NOT append them
blindly**: `env.template` already contains empty `NEON_SQL_HOST=` and
`NEON_CONN=` lines, and `deploy.sh`'s reader takes the FIRST match —
an appended duplicate would be ignored and the migration would see
empty values. Delete the empty lines first, then append the real
ones:

```sh
sed -i '/^NEON_SQL_HOST=/d; /^NEON_CONN=/d' deploy/aws/.env
cat >> deploy/aws/.env <<'RUQQY_EOF'
NEON_SQL_HOST=<branch SQL-API host, e.g. ep-xxxx.c-2.eu-west-2.aws.neon.tech>
NEON_CONN=<connection string to the branch's neondb database>
RUQQY_EOF
```

Verify afterwards that each key appears exactly once with a value:
`grep -c '^NEON_SQL_HOST=.' deploy/aws/.env` and
`grep -c '^NEON_CONN=.' deploy/aws/.env` must both print `1`.

`deploy.sh` generates `POSTGRES_PASSWORD`, `JWT_SECRET`,
`INTERNAL_SERVICE_TOKEN` and `AUTH_SECRET` itself
(`openssl rand -hex 32`) when they are empty in `.env`. Check
`GATEWAY_HOST`, `FRONTEND_URL` and `CORS_ORIGIN` still hold the EC2
public DNS name (`ec2-16-192-218-208.eu-north-1.compute.amazonaws.com`).

## 3. Deploy

```sh
bash deploy/aws/deploy.sh
```

Order inside the script (build order matters — the frontend image
build needs the legacy database, so Postgres and the legacy copy come
before `next build`):

0. generate the four secrets (server only, never printed);
1. build the 7 Go images (~10–20 min first build);
2. start local Postgres, wait for `pg_isready`;
3. per-service migrations — each `cmd/migrate` creates its database
   via the `/postgres` maintenance DB and applies its migrations;
4. catalogue + content imports (1 programme, 12 courses, 288 lessons,
   60 documents, 15 pathways, 3 blog posts, 4 site pages);
5. legacy-database copy: `pg_dump` of the branch's `neondb`
   (`--no-owner --no-privileges`, Neon PG 18 ↔ pg_dump 18) piped
   into local `ruqqy_legacy`. Skipped on re-runs once populated —
   to force a fresh copy, drop the database and re-run;
6. build the frontend image. `next build` runs
   `prisma generate && next build` against `ruqqy_legacy` (the build
   container runs on the host network and reaches the loopback-mapped
   Postgres at 127.0.0.1:5432). **Expected: ~5–15 min on this 2 GB
   box, with the 2 GB swap active.** Total deploy: ~25–45 min;
7. `up -d`; 8. readiness poll (frontend via Caddy/TLS + gateway
   `/healthz` + each service `/ready` on loopback); 9. `smoke.sh`.

Step 7 in earlier versions (Neon data migration, `migrate.py`
`--source neon` twice + `verify.py`) was REMOVED 2026-11-14:
cutover is complete, both cutover branches are deleted, and the box
Postgres is the source of truth. It failed every deploy after the
branch deletion, because its source-host probe could not answer.

Every step is idempotent; on failure, fix and re-run. Rerunning
after a failure never re-does completed work (migrations, imports
and legacy restore all no-op when already applied).

## 4. What the smoke test checks

- Frontend, public (`https://ec2-16-192-218-208.eu-north-1.compute.amazonaws.com`):
  homepage / signin / blog / programmes / programme pages render
  from `ruqqy_legacy` (all 23 `API_*` flags `false` — the old
  Prisma/Auth.js paths); anonymous `/dashboard` redirects to
  `/signin`; `/api/me` answers 401. With `SMOKE_ADMIN_USER` /
  `SMOKE_ADMIN_PASSWORD` set, a full legacy credentials sign-in is
  exercised (Auth.js csrf flow) against the migrated admin user.
- Gateway, on the box only (`http://127.0.0.1:8080`): the full
  journey — signup → verify (token read from identity container
  logs) → signin → refresh → `/me` → pricing → free checkout (201)
  → dashboard → lesson complete → score probe 80/70/90/60 → 76/pass
  → waitlist → contact → boards/blog. Admin endpoints are checked
  when `SMOKE_ADMIN_*` are set.

## 5. DNS + cutover (owner/team — after this deploy is verified)

| Host | Type | Value | TTL |
|---|---|---|---|
| `ruqqy.com` | A | `16.192.218.208` | 300 |
| `api.ruqqy.com` | A | `16.192.218.208` | 300 |

Once both resolve, on the server:

1. In `deploy/aws/.env`: `GATEWAY_HOST=ruqqy.com`,
   `FRONTEND_URL=https://ruqqy.com`,
   `CORS_ORIGIN=https://ruqqy.com`.
   (NEXTAUTH_URL follows GATEWAY_HOST — it is built from it in the
   compose file.)
2. Replace `Caddyfile` with the two-host form (shown as a comment
   inside Caddyfile): `ruqqy.com → frontend:3000`,
   `api.ruqqy.com → gateway:8080`. Restart caddy
   (`docker compose -f deploy/aws/docker-compose.yml restart caddy`;
   Caddy fetches both certificates).
3. **Rebuild the frontend** with the public gateway URL, so the
   browser-side Google button (and any future browser call) resolves:
   `docker compose -f deploy/aws/docker-compose.yml build frontend`
   with `NEXT_PUBLIC_GATEWAY_URL=https://api.ruqqy.com` passed as a
   build arg (add it to the frontend build args, then restart the
   frontend). This is required because `gatewayUrl()` in
   `src/lib/api/client.ts` prefers `NEXT_PUBLIC_GATEWAY_URL` over
   `GATEWAY_URL`: until now it is deliberately unset, so the Next.js
   server calls the gateway in-network at `http://gateway:8080`.
4. Re-run `bash deploy/aws/smoke.sh` (the frontend checks now hit
   `https://ruqqy.com`; the gateway journey still runs on loopback).
5. The flag switch itself (per-group `API_*` flips) is a SEPARATE
   decision — do not flip any flag as part of this deployment.
   The legacy-write freeze also belongs to the cutover window:
   writes to live `neondb` after the branch was taken are NOT in
   `ruqqy_legacy` or in the migrated service databases; the window
   must cover the delta, or the migration must be re-run from a
   fresh branch.

## 6. After verification — delete the Neon cutover branch

**Do this in the Neon console once this deploy is verified working
(and not before).** The branch must not linger: its env file was
generated through an online file tool, so the branch role password
may have passed through that site. Deleting the branch retires that
password. The live `neondb` (primary branch) is unaffected — the
migrator only ever READ the branch copy.

Separately, consider **rotating the production `neondb_owner`
password** (the branch inherited it at fork time, so the same
password also passed through that online tool). That is a user
decision, not done here: rotating it breaks the live site's
`DATABASE_URL` in Vercel until that variable is updated to match,
so it must be done together with the Vercel edit, in one sitting.

## 7. Costs, limits and known gaps

- Run-rate ≈ **$18–20/mo** (t3.small ~$15–17 + 30 GB gp3 $2.40),
  inside the $100 AWS credit + earnable starter credits until
  14 May 2027. Egress is the only variable cost (100 GB/mo free;
  API JSON + pages are far below it at launch traffic).
- Memory: the stack idles at ~1 GB (Postgres ~200 MB, 7 Go services
  ~180 MB, frontend ~300 MB, Docker/OS ~250 MB). Hermes (if added
  later) fits on this box with the hosted/API model and browser
  tools OFF — it wants 1 GB on its own. Do not enable Hermes
  browser tools (Playwright/Chromium) here.
- The frontend build-arg `DATABASE_URL` is recorded in the built
  image's history (`docker history ruqqy-frontend:prod`). It never
  lands in a file; the password is server-local. Rotate it after
  cutover if that exposure is a concern (change `POSTGRES_PASSWORD`
  in `.env` and re-run `deploy.sh` — the migrator and restores are
  idempotent, but the legacy copy must be re-restored after the
  password changes; the service databases keep their data).
- Email verification by real email is PROVEN (2026-11-14): Resend is
  wired (key in the box .env, EMAIL_FROM=hello@ruqqy.com) and a real
  signup mail was Delivered from hello@ruqqy.com. In this Resend era
  `smoke.sh` verifies its throwaway user directly in the identity
  database when no log token appears — Resend rejects example.com
  recipients (422) and the token is stored only as a hash, so the log
  is the only other token source and it is gone. Test data only.
- Google sign-in: OFF by design (no client id/secret; runbook §5
  cookie-domain decision still open — the frontend and the gateway
  will share `.ruqqy.com` once DNS is set).
- The `capstone.graded` outbox gap and the `GET /admin/contact`
  gap from Phase 6 are unchanged by this deployment.
- The migrated admin user (`admin`) exists in `identity.users`
  from the migration, but its password lives only in the local
  `.env` on the coordinator VM. To exercise admin endpoints in the
  smoke test, pass it in (never print it):
  `SMOKE_ADMIN_USER=admin SMOKE_ADMIN_PASSWORD='<from local .env>' bash deploy/aws/smoke.sh`
- Do NOT run `npm run db:seed` on the box: the restored legacy
  database already contains the users, orders and settings — the
  seed would duplicate them.
- Do NOT run `docker compose down -v`: the `-v` removes the
  `pgdata` volume — the entire database. Plain `down` keeps it.

## 8. Rollback / teardown

- Stop the stack: `docker compose -f deploy/aws/docker-compose.yml down`
  (the `pgdata` volume and the Neon branch are untouched by `down`).
- To re-run from scratch: drop the six local service
  databases + `ruqqy_legacy` (`psql -h 127.0.0.1 -U postgres -d
  postgres -c "DROP DATABASE <name>"` with `PGPASSWORD` from
  `.env`), then re-run `deploy.sh` — but there is NO Neon migration
  step any more (removed 2026-11-14, cutover complete), so a
  from-scratch rebuild restores from a Postgres backup, not from
  Neon. Never re-migrate from Neon production: the box holds live
  data (signups, orders, scores) that Neon does not.
- The live Vercel site is a legacy fallback now, not the live site:
  the box serves ruqqy.com with all 23 `API_*` flags `true`, and the
  Vercel frontend still talks to the old Neon `neondb`.
- Backups: the first Postgres backup was taken 2026-11-14
  (`~/backups/2026-11-14/`, all 7 databases, verified by restoring
  each dump into a scratch database). Take a fresh one before any
  major change: `docker compose exec -T postgres pg_dump -U
  postgres -d <db> | gzip > ~/backups/<date>/<db>.sql.gz`, then
  record bytes + SHA256 in `~/backups/<date>/manifest.txt`.

## 9. Continuous deployment (auto-deploy)

Every push to `main` deploys itself to this box, with an automatic
rollback if the deploy fails.

- **How it works:** `deploy/aws/auto-deploy.sh` runs from the
  `ubuntu` user's crontab every 10 minutes. It fetches `origin/main`
  (deploy key); if HEAD moved it pulls (`--ff-only`) and runs
  `deploy.sh`. `deploy.sh`'s exit code is the gate — 0 means the
  stack is up *and* the smoke test passed.
- **Rollback:** if the deploy fails, the script records the broken
  SHA in `~/.auto-deploy-blocked-sha`, resets `main` to the previous
  HEAD, and re-runs `deploy.sh` on that. The broken SHA is never
  retried; the next *newer* commit deploys normally. If the rollback
  itself fails, the log says so loudly and a human must recover
  (see §8). A build failure never touches the running containers
  (`deploy.sh` builds before it starts anything).
- **What it never does:** touch `.env`, flip any `API_*` flag, run
  `db:seed`, or `down -v`. It deploys code only; the cutover (flag
  flips) stays a separate, human decision.
- **Logs:** `/home/ubuntu/auto-deploy.log` (one line per run, plus
  the full `deploy.sh` output for deploys). Check it after any push:
  `tail -20 /home/ubuntu/auto-deploy.log`. The SHA the stack is
  actually running is recorded in
  `~/.auto-deploy-deployed-sha` (written on every successful
  deploy or rollback, and on up-to-date runs too — a run that starts
  on a pre-marker copy of the script otherwise never writes it, as
  on the 2026-11-14 e192ae4 deploy) — that is the answer to "what is
  live?", not `git rev-parse HEAD`.
- **Never `git pull` on the box by hand before running this
  script.** The script pulls itself; a manual pull first makes it
  see nothing to deploy (that is exactly how the first proof run
  was missed on 2026-11-14: the box was pulled to f26f1c3, then the
  script correctly reported "up to date" and deployed nothing).
- **Pause / disable:** comment out the cron line (`crontab -e`),
  or `crontab -r` to remove the whole crontab. The box then only
  deploys when someone runs `deploy.sh` by hand.
- **Install (once):** pull the repo, then add the cron line —
  `*/10 * * * * /bin/bash /home/ubuntu/ruqqy/repo/deploy/aws/auto-deploy.sh`
  — with `crontab -l` read first so an existing crontab is kept.
  Verify with `crontab -l` and a manual no-op run:
  `bash deploy/aws/auto-deploy.sh` (it should log `OK: up to date`).
- **Known limit — no CI gate:** the script does not wait for the
  GitHub CI workflows (`go.yml`, `security.yml`) before deploying.
  The box has no credential that can read CI status for the private
  repo. The smoke test + rollback is the operative gate, and a
  commit whose tests fail but whose smoke test passes will still go
  live. To add a CI gate, the owner must provide a credential the
  box (or an Actions runner with SSH access to the box) can use to
  check the commit's check-runs — a trust decision, not yet taken.
- **Possible refinement (not done):** skip deploys whose diff touches
  only docs (`docs/**`, `*.md`) — today every push rebuilds the
  stack, which costs a few minutes of box CPU per docs-only push.
