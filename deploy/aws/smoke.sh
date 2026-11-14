#!/usr/bin/env bash
# Ruqqy all-in-one — end-to-end smoke test on the server.
# Run on the server (deploy.sh runs it automatically) or standalone:
#   bash deploy/aws/smoke.sh
# Two halves:
#   (a) FRONTEND, public via Caddy/TLS at https://<GATEWAY_HOST> — the
#       public pages are Go-backed since cutover group 1 (2026-11-14);
#       sign-in, dashboard and /api/me are still the legacy
#       Prisma/Auth.js paths (their flags are false until their groups).
#       Homepage / signin / blog / programmes render;
#       /dashboard redirects an anonymous visitor to /signin; /api/me
#       answers 200 {"signedIn":false} by design. Optional: with
#       SMOKE_ADMIN_USER/SMOKE_ADMIN_PASSWORD
#       set, a full legacy credentials sign-in is exercised (Auth.js
#       csrf flow) against the migrated admin user.
#   (b) GATEWAY, on the box only at http://127.0.0.1:8080 (it is
#       internal-only — Caddy does not route it). Full journey with a
#       fresh throwaway user: signup -> verify (token taken from the
#       identity container logs while the devMailer logs it; in the
#       Resend era the user is verified directly in the database —
#       Resend rejects example.com recipients and the token is stored
#       only as a hash) -> signin -> refresh -> me -> pricing -> free
#       checkout -> signin again (fresh enrolled[] claim for the board)
#       -> dashboard -> lesson complete -> score probe
#       (80/70/90/60 -> 76, pass) -> waitlist -> contact -> blog/boards.
# Auth endpoints are rate-limited to 5/min/IP (burst 10) at the
# gateway, so this script does NOT retry auth calls in a tight loop.
# Exits non-zero at the first failed check.
set -uo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
DEPLOY_DIR="$REPO_ROOT/deploy/aws"
COMPOSE_FILE="$DEPLOY_DIR/docker-compose.yml"
ENV_FILE="$DEPLOY_DIR/.env"

getenv() {
  awk -F= -v k="$1" '$1 == k { sub($1 "=", ""); print; exit }' "$ENV_FILE"
}

FRONTEND="https://$(getenv GATEWAY_HOST)"
GW="http://127.0.0.1:8080"
TS="$(date +%s)"
EMAIL="smoke-${TS}@example.com"
PASS="SmokePass1-${TS}"
LOG="${SMOKE_LOG:-$DEPLOY_DIR/smoke-${TS}.log}"
: > "$LOG"
echo "smoke test: frontend $FRONTEND, gateway $GW (log: $LOG)"

die() { echo "FAIL [$1] $2"; echo "see $LOG"; exit 1; }
J() { printf '%s' "$1" | jq -r "$2" 2>/dev/null; }

# step <name> <expected-status> <curl args...>: prints PASS + body on
# stdout (callers capture it), dies on unexpected status.
step() {
  local name="$1" want="$2"; shift 2
  local out code body
  out="$(curl -s -w '\n%{http_code}' "$@")"
  code="$(printf '%s' "$out" | tail -n1)"
  body="$(printf '%s' "$out" | sed '$d')"
  printf '%s\n' "$body" >> "$LOG"
  if [ "$code" = "$want" ]; then
    echo "PASS [$name] HTTP $code" >&2
    printf '%s' "$body"
  else
    echo "FAIL [$name] expected HTTP $want, got $code" >&2
    printf '%s\n' "$body" | tail -c 600 >&2
    exit 1
  fi
}

echo "== (a) frontend, public — public pages on Go (group 1) ==" >&2
BODY="$(step "homepage" 200 "$FRONTEND/")"
echo "$BODY" | grep -q "Ruqqy" || die "homepage" "expected 'Ruqqy' in homepage HTML"
step "signin page" 200 "$FRONTEND/signin" >/dev/null
step "blog page" 200 "$FRONTEND/blog" >/dev/null
step "programmes page" 200 "$FRONTEND/programmes" >/dev/null
step "programme page" 200 "$FRONTEND/programme/go-backend-development" >/dev/null
# Anonymous dashboard redirects to sign-in (307 or 303 or 302).
CODE="$(curl -s -o /dev/null -w '%{http_code}' "$FRONTEND/dashboard")"
case "$CODE" in 301|302|303|307|308) echo "PASS [dashboard anon] HTTP $CODE (redirect to signin)" >&2 ;; *) die "dashboard anon" "expected a redirect, got HTTP $CODE" ;; esac
BODY="$(step "legacy /api/me anon" 200 "$FRONTEND/api/me")"
echo "$BODY" | grep -q '"signedIn":false' || die "legacy /api/me anon" "expected signedIn:false in body"

if [ "${SMOKE_ADMIN_USER:-}" != "" ] && [ "${SMOKE_ADMIN_PASSWORD:-}" != "" ]; then
  echo "== (a2) frontend legacy credentials sign-in (admin) ==" >&2
  JAR="/tmp/smoke-admin-cookies-${TS}.txt"
  CSRF="$(curl -s -c "$JAR" "$FRONTEND/api/auth/csrf" | jq -r '.csrfToken // empty')"
  [ -n "$CSRF" ] || die "admin csrf" "no csrf token from $FRONTEND/api/auth/csrf"
  # The CSRF cookie is Secure (__Host-, NEXTAUTH_URL is https) and curl
  # will not send a Secure cookie over plain http — so present it
  # explicitly on the callback, the same way the session cookie below
  # is presented. Without it Auth.js answers ?error=MissingCSRF and
  # sets no session cookie, while still returning a 302.
  CSRF_COOKIE="$(awk '$6 ~ /csrf-token/ {print $6 "=" $7}' "$JAR" | tail -n 1)"
  [ -n "$CSRF_COOKIE" ] || die "admin csrf" "no csrf cookie in jar"
  CODE_AND_LOC="$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' -c "$JAR" \
    -H "Cookie: $CSRF_COOKIE" \
    -H 'Content-Type: application/x-www-form-urlencoded' \
    --data-urlencode "csrfToken=$CSRF" \
    --data-urlencode "identifier=$SMOKE_ADMIN_USER" \
    --data-urlencode "password=$SMOKE_ADMIN_PASSWORD" \
    --data-urlencode "callbackUrl=$FRONTEND/dashboard" \
    "$FRONTEND/api/auth/callback/credentials")"
  CODE="${CODE_AND_LOC%% *}"
  LOC="${CODE_AND_LOC#* }"
  case "$CODE" in 301|302|303|307|308) echo "PASS [admin signin] HTTP $CODE" >&2 ;; *) die "admin signin" "expected a redirect, got HTTP $CODE" ;; esac
  case "$LOC" in *error=*) die "admin signin" "callback redirected to error page: $LOC" ;; esac
  # The session cookie is Secure (NEXTAUTH_URL is https on the box), and
  # curl will not send a Secure cookie over plain http — so when the
  # frontend is reached over http (loopback verification), present the
  # cookie as an explicit header instead of relying on the jar.
  COOKIE="$(awk '$6 ~ /authjs\.session-token/ {print $6 "=" $7}' "$JAR" | tail -n 1)"
  [ -n "$COOKIE" ] || die "admin session" "no session cookie in jar after sign-in"
  BODY="$(step "admin session" 200 -H "Cookie: $COOKIE" "$FRONTEND/api/auth/session")"
  echo "$BODY" | grep -q "$SMOKE_ADMIN_USER" || die "admin session" "admin username not in session response"
  rm -f "$JAR"
fi

echo "== (b) gateway, loopback — full journey ==" >&2
BASE="$GW"
echo "== public reads (no auth) ==" >&2
step "healthz" 200 "$BASE/healthz" >/dev/null
BODY="$(step "programmes" 200 "$BASE/api/v1/catalogue/programmes")"
echo "$BODY" | grep -q "go-backend-development" || die "programmes" "go-backend-development missing"
step "programme" 200 "$BASE/api/v1/catalogue/programmes/go-backend-development" >/dev/null
BODY="$(step "blog" 200 "$BASE/api/v1/content/blog")"
echo "$BODY" | grep -q "your-first-week-of-go" || die "blog" "expected post missing"
step "page faq" 200 "$BASE/api/v1/content/pages/faq" >/dev/null
step "boards" 200 "$BASE/api/v1/content/boards" >/dev/null

echo "== auth journey ==" >&2
step "signup" 201 -X POST "$BASE/api/v1/identity/auth/signup" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"name\":\"Smoke Test\",\"password\":\"$PASS\"}" >/dev/null
# Verification link is logged by the identity devMailer while no Resend
# key is configured. In the Resend era (since 2026-11-14) the service
# sends real mail, so no log line appears — and Resend rejects
# example.com recipients (422), so a throwaway smoke address can never
# receive the link. The token is stored only as a hash, so it cannot be
# recovered from the database either. The email-send path itself is
# proven separately (real signup mail, Delivered in Resend); for the
# smoke journey, mark the throwaway user verified directly in the
# identity database instead. Test data only — never a real user.
TOKEN=""
for i in $(seq 1 10); do
  TOKEN="$(docker compose -f "$COMPOSE_FILE" logs --no-log-prefix --tail=200 identity 2>/dev/null \
    | grep "dev email (not sent)" | grep "$EMAIL" | tail -1 \
    | grep -oE 'token=[A-Za-z0-9_.-]+' | cut -d= -f2 | head -1)"
  [ -n "$TOKEN" ] && break
  sleep 3
done
if [ -n "$TOKEN" ]; then
  echo "PASS [verify token] found in identity logs" >&2
  step "verify-email" 200 -X POST "$BASE/api/v1/identity/auth/verify-email" \
    -H 'Content-Type: application/json' \
    -d "{\"token\":\"$TOKEN\"}" >/dev/null
else
  echo "note: no verification link in identity logs (Resend mode) — verifying smoke user directly in the identity database" >&2
  ROWS="$(docker compose -f "$COMPOSE_FILE" exec -T postgres psql -U postgres -d ruqqy_identity -t -A \
    -v ON_ERROR_STOP=1 \
    -c "UPDATE users SET email_verified_at = now() WHERE email = '$EMAIL' AND email_verified_at IS NULL;")"
  [ "$ROWS" = "UPDATE 1" ] || die "verify token" "direct DB verification updated '$ROWS' (expected UPDATE 1) for $EMAIL"
  echo "PASS [verify token] smoke user verified directly in the database (Resend mode)" >&2
fi
BODY="$(step "signin" 200 -X POST "$BASE/api/v1/identity/auth/signin" \
  -H 'Content-Type: application/json' \
  -d "{\"identifier\":\"$EMAIL\",\"password\":\"$PASS\"}")"
ACCESS="$(J "$BODY" '.data.access_token // .access_token')"
REFRESH="$(J "$BODY" '.data.refresh_token // .refresh_token')"
[ -n "$ACCESS" ] && [ "$ACCESS" != "null" ] || die "signin" "no access token in response"
[ -n "$REFRESH" ] && [ "$REFRESH" != "null" ] || die "signin" "no refresh token in response"
echo "PASS [signin] access + refresh tokens received" >&2
step "refresh" 200 -X POST "$BASE/api/v1/identity/auth/refresh" \
  -H 'Content-Type: application/json' \
  -d "{\"refresh_token\":\"$REFRESH\"}" >/dev/null
AUTH=(-H "Authorization: Bearer $ACCESS")
BODY="$(step "me" 200 "${AUTH[@]}" "$BASE/api/v1/identity/me")"
echo "$BODY" | grep -q "$EMAIL" || die "me" "email not in response"

echo "== free checkout + learning ==" >&2
BODY="$(step "pricing" 200 "$BASE/api/v1/commerce/programmes/go-backend-development/pricing")"
echo "$BODY" | grep -q '"price":0' || die "pricing" "expected price 0 in body"
BODY="$(step "checkout" 201 -X POST "$BASE/api/v1/commerce/checkout/complete" \
  "${AUTH[@]}" -H "Idempotency-Key: smoke-$TS" -H 'Content-Type: application/json' \
  -d '{"programme_slug":"go-backend-development"}')"
echo "$BODY" | grep -q '"total":0' || echo "note: checkout body did not contain \"total\":0 verbatim — check $LOG" >&2
# The programme board gates on the JWT enrolled[] claim, which identity
# loads at signin/refresh — the access token issued before checkout does
# not know about the enrolment yet. Sign in again so the new token
# carries the programme; without this the board check below returns 403
# for a user who demonstrably just enrolled.
BODY="$(step "signin post-checkout" 200 -X POST "$BASE/api/v1/identity/auth/signin" \
  -H 'Content-Type: application/json' \
  -d "{\"identifier\":\"$EMAIL\",\"password\":\"$PASS\"}")"
ACCESS="$(J "$BODY" '.data.access_token // .access_token')"
[ -n "$ACCESS" ] && [ "$ACCESS" != "null" ] || die "signin post-checkout" "no access token in response"
AUTH=(-H "Authorization: Bearer $ACCESS")
step "dashboard" 200 "${AUTH[@]}" "$BASE/api/v1/learning/dashboard" >/dev/null
BODY="$(step "lesson 1" 200 "${AUTH[@]}" "$BASE/api/v1/catalogue/courses/go101/lessons/1")"
LESSON_ID="$(J "$BODY" '.data.id // .data.lesson.id // .data.lesson_id // .id // empty')"
[ -n "$LESSON_ID" ] || { echo "$BODY" | tail -c 400 >&2; die "lesson 1" "could not extract lesson id"; }
echo "PASS [lesson 1] id $LESSON_ID" >&2
step "complete lesson" 201 -X POST "${AUTH[@]}" "$BASE/api/v1/learning/sessions/$LESSON_ID/complete" >/dev/null
BODY="$(step "course go101" 200 "${AUTH[@]}" "$BASE/api/v1/catalogue/courses/go101")"
COURSE_ID="$(J "$BODY" '.data.id // .id // empty')"
[ -n "$COURSE_ID" ] || { echo "$BODY" | tail -c 400 >&2; die "course go101" "could not extract course id"; }
BODY="$(step "score probe" 201 -X POST "${AUTH[@]}" "$BASE/api/v1/learning/scores" \
  -H 'Content-Type: application/json' \
  -d "{\"course_id\":\"$COURSE_ID\",\"exercises\":80,\"quizzes\":70,\"project\":90,\"exam\":60}")"
echo "$BODY" | grep -qE '"weighted_?[Tt]otal": ?76(\.0+)?' || die "score probe" "weightedTotal 76 not in response: $BODY"
echo "$BODY" | grep -qE '"passed": ?true' || die "score probe" "passed:true not in response"
echo "PASS [score probe] 80/70/90/60 -> 76, pass" >&2

echo "== content + platform ==" >&2
step "waitlist" 201 -X POST "$BASE/api/v1/content/waitlist" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"programme\":\"go-backend-development\"}" >/dev/null
step "contact" 201 -X POST "$BASE/api/v1/platform/contact" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"Smoke Test\",\"email\":\"$EMAIL\",\"message\":\"smoke test contact\"}" >/dev/null
step "programme board (enrolled)" 200 "${AUTH[@]}" "$BASE/api/v1/content/boards/go-backend-development" >/dev/null
step "scores list" 200 "${AUTH[@]}" "$BASE/api/v1/learning/scores" >/dev/null

if [ "${SMOKE_ADMIN_USER:-}" != "" ] && [ "${SMOKE_ADMIN_PASSWORD:-}" != "" ]; then
  echo "== admin (optional, SMOKE_ADMIN_* set) ==" >&2
  ABODY="$(step "admin signin" 200 -X POST "$BASE/api/v1/identity/auth/signin" \
    -H 'Content-Type: application/json' \
    -d "{\"identifier\":\"$SMOKE_ADMIN_USER\",\"password\":\"$SMOKE_ADMIN_PASSWORD\"}")"
  ATOK="$(J "$ABODY" '.data.access_token // .access_token')"
  [ -n "$ATOK" ] && [ "$ATOK" != "null" ] || die "admin signin" "no access token"
  AAuth=(-H "Authorization: Bearer $ATOK")
  step "admin users" 200 "${AAuth[@]}" "$BASE/api/v1/identity/admin/users" >/dev/null
  step "admin overview" 200 "${AAuth[@]}" "$BASE/api/v1/platform/admin/overview" >/dev/null
fi

echo >&2
echo "SMOKE OK — frontend live at $FRONTEND (public pages + auth on Go; authed/admin still legacy); smoke user $EMAIL enrolled, lesson completed, score 76 pass." >&2
