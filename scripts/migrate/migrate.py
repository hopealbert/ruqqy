#!/usr/bin/env python3
"""Phase 6 data migrator: legacy Prisma database -> six Go service databases.

Reads the legacy single database (the live Neon neondb, read-only via the
Neon HTTPS SQL API, or a local Postgres copy of it) and writes into the
per-service databases, following docs/REBUILD-DATABASE-SCHEMA.md §7-§9:

    identity -> catalogue (reconcile only, no writes) -> commerce
    -> learning -> content (waitlist only; blog reconciled, not written)
    -> platform

Run order matters: learning needs the user/programme id maps, commerce
needs the programme map, platform needs the user map.

Idempotency: every migrated row gets a DETERMINISTIC id — UUIDv5 derived
from the legacy id (namespace per entity) — and every insert is
``ON CONFLICT (id) DO NOTHING`` (keyed tables: ``ON CONFLICT (key)``).
A second run therefore inserts 0 rows and changes nothing. Re-running
after the source changed is NOT supported: the source is frozen at
cutover; the migrator is a one-off, not a sync.

What is NOT migrated (schema doc §7.4): Auth.js ``Session`` rows (users
sign in again once); expired ``VerificationToken`` rows; ``Setting`` keys
with no counterpart (listed in the report, never invented).

Catalogue content (programmes/courses/lessons/documents/pathways) is
already in the catalogue service via its import command — the migrator
only RECONCILES it by slug/code and reports anything missing. Blog posts
are already in the content service via its import command — reconciled
by slug against content/blog/*.md, never duplicated. Site pages are
seeded by the content import, not migrated. Announcements, audit_log,
contact_submissions and outbox rows have no legacy source and are not
migrated.

Money: legacy Float -> NUMERIC(10,2), rounded half-up to 2dp.
Scores: carried over EXACTLY as stored; verify.py recomputes them
against the learning service's maths (it does not rewrite them).
Passwords: bcrypt hashes are portable and moved byte-for-byte.
Verification tokens: the legacy table already stores the SHA-256 hex
(src/lib/tokens.ts hashes before storing), so token_hash is copied
as-is; kind comes from the identifier prefix (verify:/reset:), and the
new identifier is the user's email address.

Usage:
    python3 migrate.py [--source postgres|neon] [--report PATH]
Environment:
    SOURCE_DATABASE_URL   legacy Postgres (default: local synthetic DB)
    NEON_SQL_HOST, NEON_CONN   (only with --source neon)
    TARGET_{IDENTITY,CATALOGUE,LEARNING,COMMERCE,CONTENT,PLATFORM}_URL
                          (defaults: local ruqqy_*_migrate DBs on :5433)
    REPO_ROOT             (default: repo root above scripts/)
Exit code: 0 on success (skips are reported, not fatal); non-zero on
any database error or on a catalogue/programme reference that cannot
be resolved for an order (that would leave money without a programme).

The report records, per table, `expected` = source rows minus rows
skipped by rule — the count verify.py checks the target against.
Unlike `inserted` (this run's delta), `expected` is identical on the
first run and on idempotent re-runs.
"""
import argparse
import hashlib
import json
import os
import subprocess
import sys
import tempfile
import uuid
from datetime import datetime, timezone
from decimal import Decimal, ROUND_HALF_UP

HERE = os.path.dirname(os.path.abspath(__file__))
REPO_ROOT = os.environ.get("REPO_ROOT") or os.path.abspath(os.path.join(HERE, "..", ".."))
sys.path.insert(0, HERE)

LOCAL = "postgresql://postgres@127.0.0.1:5433"
DEFAULT_SOURCE = f"{LOCAL}/ruqqy_legacy_synth"
TARGETS = {
    "identity": os.environ.get("TARGET_IDENTITY_URL", f"{LOCAL}/ruqqy_identity_migrate"),
    "catalogue": os.environ.get("TARGET_CATALOGUE_URL", f"{LOCAL}/ruqqy_catalogue_migrate"),
    "learning": os.environ.get("TARGET_LEARNING_URL", f"{LOCAL}/ruqqy_learning_migrate"),
    "commerce": os.environ.get("TARGET_COMMERCE_URL", f"{LOCAL}/ruqqy_commerce_migrate"),
    "content": os.environ.get("TARGET_CONTENT_URL", f"{LOCAL}/ruqqy_content_migrate"),
    "platform": os.environ.get("TARGET_PLATFORM_URL", f"{LOCAL}/ruqqy_platform_migrate"),
}

# Deterministic id namespaces (UUIDv5). Stable across runs and machines,
# so a re-run maps every legacy row to the same new UUID. New rows created
# by the services after cutover use UUIDv7 — a different version nibble,
# so the two populations cannot collide by construction of the version bits.
NS = {e: uuid.uuid5(uuid.NAMESPACE_URL, f"https://ruqqy.academy/migrate/{e}")
      for e in ["user", "oauth_account", "verification_token", "staff_permission",
                "discount_code", "order", "enrolment", "session_progress",
                "milestone_progress", "course_score", "waitlist_signup",
                "activity_event"]}


def new_id(entity, old_id):
    return str(uuid.uuid5(NS[entity], f"{entity}:{old_id}"))


# ---------------------------------------------------------------------------
# psql helpers (stdlib only; no psycopg in this sandbox)
# ---------------------------------------------------------------------------

def psql(url, sql_text=None, input_data=None):
    cmd = ["psql", url, "-v", "ON_ERROR_STOP=1", "-q", "-t", "-A"]
    if sql_text is not None:
        cmd += ["-c", sql_text]
    r = subprocess.run(cmd, input=input_data, capture_output=True, text=True)
    if r.returncode != 0:
        raise RuntimeError(f"psql failed on {url.split('/')[-1]}: {r.stderr.strip()}")
    return r.stdout.strip()


def psql_count(url, table):
    return int(psql(url, f"SELECT count(*) FROM {table}"))


def read_json_rows(url, query):
    """Run a SELECT and return rows as dicts, one JSON object per line."""
    out = psql(url, f"SELECT row_to_json(t)::text FROM ({query}) t")
    rows = []
    for line in out.splitlines():
        line = line.strip()
        if line:
            rows.append(json.loads(line))
    return rows


class PostgresSource:
    def __init__(self, url):
        self.url = url

    def rows(self, query):
        return read_json_rows(self.url, query)


# ---------------------------------------------------------------------------
# SQL literal escaping
# ---------------------------------------------------------------------------

def lit(v):
    if v is None:
        return "NULL"
    if isinstance(v, bool):
        return "TRUE" if v else "FALSE"
    if isinstance(v, (int, float)):
        return repr(v)
    if isinstance(v, (dict, list)):
        return "'" + json.dumps(v, ensure_ascii=False).replace("'", "''") + "'"
    return "'" + str(v).replace("'", "''") + "'"


def money(v):
    """Legacy Float -> NUMERIC(10,2), half-up."""
    return str(Decimal(str(v)).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP))


def run_batch(url, stmts, label):
    """Run a list of statements in one transaction; return rows inserted
    (count delta is measured by the caller)."""
    if not stmts:
        return
    sql = "BEGIN;\n" + "\n".join(stmts) + "\nCOMMIT;\n"
    with tempfile.NamedTemporaryFile("w", suffix=".sql", delete=False) as f:
        f.write(sql)
        tmp = f.name
    try:
        r = subprocess.run(["psql", url, "-v", "ON_ERROR_STOP=1", "-q", "-f", tmp],
                           capture_output=True, text=True)
    finally:
        os.unlink(tmp)
    if r.returncode != 0:
        raise RuntimeError(f"batch {label} failed on {url.split('/')[-1]}: {r.stderr.strip()}")


# ---------------------------------------------------------------------------
# Settings routing (the only mapping that exists — see README.md)
# ---------------------------------------------------------------------------

PLATFORM_SETTINGS_KEYS = {"meta_pixel_id", "meta_capi_token",
                          "meta_test_event_code", "resend_api_key", "support_email"}
STAFF_PERMISSIONS = {"MANAGE_USERS", "MANAGE_COURSES", "MANAGE_PRICING",
                     "MANAGE_SETTINGS", "DEV_BACKEND", "DEV_FRONTEND"}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--source", choices=["postgres", "neon"], default="postgres")
    ap.add_argument("--report", default=os.path.join(HERE, "reports", "migration-report.json"))
    args = ap.parse_args()

    if args.source == "neon":
        from neon_source import NeonSource
        source = NeonSource()
        print("source: Neon SQL API (read-only)")
    else:
        src_url = os.environ.get("SOURCE_DATABASE_URL", DEFAULT_SOURCE)
        source = PostgresSource(src_url)
        print(f"source: Postgres {src_url}")

    report = {"source": args.source, "tables": {}, "notes": [],
              "unmapped_settings": [], "blog_reconcile": {},
              "catalogue_reconcile": {}}
    now = datetime.now(timezone.utc)

    def table(name, source_n, inserted, rule_skipped, notes=None):
        # `rule_skipped` counts source rows the migrator deliberately did
        # NOT attempt (unknown user, expired token, unmapped setting...).
        # It must NOT include rows already present from an earlier run:
        # every insert is ON CONFLICT DO NOTHING, so on an idempotent
        # re-run `inserted` is 0 while the rows are still there. `expected`
        # — the rows that must be in the target after ANY successful run —
        # is therefore source minus rule-skips, and is identical on the
        # first run and on re-runs. Call sites pass
        # len(source) - len(stmts): every generated INSERT statement is a
        # row that must exist. verify.py reads `expected` when no
        # expected-counts.json manifest exists (production deploys, where
        # the manifest — written only by the synthetic dry-run source —
        # never exists).
        report["tables"][name] = {"source": source_n, "inserted": inserted,
                                  "skipped": rule_skipped,
                                  "expected": source_n - rule_skipped,
                                  "notes": notes or []}
        print(f"  {name}: source={source_n} inserted={inserted} skipped={rule_skipped}")

    # -- Load the whole legacy source (small: pre-traction product) ---------
    users = source.rows('SELECT * FROM "User"')
    perms = source.rows('SELECT * FROM "StaffPermission"')
    accounts = source.rows('SELECT * FROM "Account"')
    vtokens = source.rows('SELECT * FROM "VerificationToken"')
    programmes = source.rows('SELECT * FROM "Programme"')
    courses = source.rows('SELECT * FROM "Course"')
    lessons = source.rows('SELECT * FROM "Lesson"')
    docs = source.rows('SELECT * FROM "CourseDocument"')
    sprog = source.rows('SELECT * FROM "SessionProgress"')
    mprog = source.rows('SELECT * FROM "MilestoneProgress"')
    scores = source.rows('SELECT * FROM "CourseScore"')
    settings = source.rows('SELECT * FROM "Setting"')
    discounts = source.rows('SELECT * FROM "DiscountCode"')
    orders = source.rows('SELECT * FROM "Order"')
    events = source.rows('SELECT * FROM "ActivityEvent"')

    user_by_id = {u["id"]: u for u in users}
    user_map = {u["id"]: new_id("user", u["id"]) for u in users}
    prog_by_id = {p["id"]: p for p in programmes}
    course_by_id = {c["id"]: c for c in courses}
    lesson_by_id = {l["id"]: l for l in lessons}
    disc_by_id = {d["id"]: d for d in discounts}

    # -- 1. IDENTITY -------------------------------------------------------
    print("== identity ==")
    before = psql_count(TARGETS["identity"], "users")
    stmts = []
    for u in users:
        if u["role"] not in ("USER", "ADMIN"):
            report["notes"].append(f"user {u['id']}: unknown role {u['role']!r}, skipped")
            continue
        # Migrated users keep the access they had on the legacy system.
        # The legacy sign-in never gated on email verification, and a
        # credentials-created account carries no emailVerified stamp —
        # copying NULL would make identity sign-in 403 them with "email
        # not verified" (identity checks EmailVerifiedAt on sign-in).
        # So a user with no legacy stamp is verified at migration time.
        verified = lit(u["emailVerified"]) if u["emailVerified"] is not None else "now()"
        stmts.append(
            "INSERT INTO users (id, email, username, name, password_hash, role,"
            " access, email_verified_at, image, created_at, updated_at) VALUES ("
            f"{lit(user_map[u['id']])}, {lit(u['email'])}, {lit(u['username'])},"
            f" {lit(u['name'])}, {lit(u['passwordHash'])}, {lit(u['role'])},"
            f" {lit(bool(u['access']))}, {verified}, {lit(u['image'])},"
            f" {lit(u['createdAt'])}, {lit(u['updatedAt'])})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["identity"], stmts, "users")
    n = psql_count(TARGETS["identity"], "users") - before
    table("identity.users", len(users), n, len(users) - len(stmts))

    before = psql_count(TARGETS["identity"], "oauth_accounts")
    stmts, skipped = [], []
    for a in accounts:
        if a["userId"] not in user_map:
            skipped.append(f"account {a['id']}: unknown user {a['userId']}")
            continue
        exp = f"to_timestamp({int(a['expires_at'])})" if a.get("expires_at") else "NULL"
        stmts.append(
            "INSERT INTO oauth_accounts (id, user_id, provider, provider_account_id,"
            " access_token, refresh_token, expires_at) VALUES ("
            f"{lit(new_id('oauth_account', a['id']))}, {lit(user_map[a['userId']])},"
            f" {lit(a['provider'])}, {lit(a['providerAccountId'])},"
            f" {lit(a.get('access_token'))}, {lit(a.get('refresh_token'))}, {exp})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["identity"], stmts, "oauth_accounts")
    n = psql_count(TARGETS["identity"], "oauth_accounts") - before
    table("identity.oauth_accounts", len(accounts), n, len(accounts) - len(stmts), skipped)

    before = psql_count(TARGETS["identity"], "verification_tokens")
    stmts, skipped = [], []
    for t in vtokens:
        ident = t["identifier"]
        if ident.startswith("verify:"):
            kind, uid = "email_verification", ident[len("verify:"):]
        elif ident.startswith("reset:"):
            kind, uid = "password_reset", ident[len("reset:"):]
        else:
            skipped.append(f"token {ident}: unknown prefix, skipped")
            continue
        if uid not in user_by_id:
            skipped.append(f"token {ident}: unknown user, skipped")
            continue
        if datetime.fromisoformat(str(t["expires"]).replace("Z", "+00:00")) <= now:
            skipped.append(f"token {ident}: expired, skipped")
            continue
        stmts.append(
            "INSERT INTO verification_tokens (id, identifier, token_hash, kind,"
            " expires_at) VALUES ("
            f"{lit(new_id('verification_token', ident + ':' + t['token']))},"
            f" {lit(user_by_id[uid]['email'])}, {lit(t['token'])}, {lit(kind)},"
            f" {lit(t['expires'])}) ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["identity"], stmts, "verification_tokens")
    n = psql_count(TARGETS["identity"], "verification_tokens") - before
    table("identity.verification_tokens", len(vtokens), n, len(vtokens) - len(stmts), skipped)

    # Staff grants need the programme map, which lives in the TARGET
    # catalogue DB (content already imported there). Resolve it first.
    cat_progs = read_json_rows(TARGETS["catalogue"], "SELECT id, slug FROM programmes")
    cat_prog_by_slug = {r["slug"]: r["id"] for r in cat_progs}

    before = psql_count(TARGETS["identity"], "staff_permissions")
    stmts, skipped = [], []
    for p in perms:
        if p["userId"] not in user_map:
            skipped.append(f"grant {p['id']}: unknown user {p['userId']}")
            continue
        if p["permission"] not in STAFF_PERMISSIONS:
            skipped.append(f"grant {p['id']}: unknown permission {p['permission']!r}")
            continue
        prog_uuid = None
        if p.get("programmeId"):
            src_prog = prog_by_id.get(p["programmeId"])
            if src_prog is None:
                skipped.append(f"grant {p['id']}: unknown programme {p['programmeId']}")
                continue
            prog_uuid = cat_prog_by_slug.get(src_prog["slug"])
            if prog_uuid is None:
                skipped.append(f"grant {p['id']}: programme slug {src_prog['slug']!r}"
                               " not in target catalogue")
                continue
        stmts.append(
            "INSERT INTO staff_permissions (id, user_id, permission, programme_id)"
            f" VALUES ({lit(new_id('staff_permission', p['id']))},"
            f" {lit(user_map[p['userId']])}, {lit(p['permission'])}, {lit(prog_uuid)})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["identity"], stmts, "staff_permissions")
    n = psql_count(TARGETS["identity"], "staff_permissions") - before
    table("identity.staff_permissions", len(perms), n, len(perms) - len(stmts), skipped)

    # -- 2. CATALOGUE: reconcile only, NEVER write -------------------------
    print("== catalogue (reconcile only) ==")
    cat_courses = read_json_rows(TARGETS["catalogue"], "SELECT id, code FROM courses")
    cat_lessons = read_json_rows(
        TARGETS["catalogue"], "SELECT id, course_id, number FROM lessons")
    cat_docs = read_json_rows(
        TARGETS["catalogue"], "SELECT course_id, kind FROM course_documents")
    cat_course_by_code = {r["code"]: r["id"] for r in cat_courses}
    cat_lesson_by_key = {(r["course_id"], r["number"]): r["id"] for r in cat_lessons}
    cat_doc_keys = {(r["course_id"], r["kind"]) for r in cat_docs}
    course_map = {}
    lesson_map = {}
    missing = {"programmes": [], "courses": [], "lessons": [], "documents": []}
    for p in programmes:
        if p["slug"] not in cat_prog_by_slug:
            missing["programmes"].append(p["slug"])
    for c in courses:
        if c["code"] in cat_course_by_code:
            course_map[c["id"]] = cat_course_by_code[c["code"]]
        else:
            missing["courses"].append(c["code"])
    for l in lessons:
        cid = course_map.get(l["courseId"])
        if cid and (cid, l["number"]) in cat_lesson_by_key:
            lesson_map[l["id"]] = cat_lesson_by_key[(cid, l["number"])]
        else:
            missing["lessons"].append(
                f"{course_by_id.get(l['courseId'], {}).get('code', '?')}#{l['number']}")
    for d in docs:
        cid = course_map.get(d["courseId"])
        if not cid or (cid, d["kind"]) not in cat_doc_keys:
            missing["documents"].append(
                f"{course_by_id.get(d['courseId'], {}).get('code', '?')}/{d['kind']}")
    recon = {
        "source": {"programmes": len(programmes), "courses": len(courses),
                   "lessons": len(lessons), "documents": len(docs)},
        "target": {"programmes": len(cat_progs), "courses": len(cat_courses),
                   "lessons": len(cat_lessons), "documents": len(cat_docs)},
        "missing_in_target": {k: v[:20] for k, v in missing.items()},
        "missing_counts": {k: len(v) for k, v in missing.items()},
    }
    report["catalogue_reconcile"] = recon
    print(f"  catalogue: source {recon['source']} target {recon['target']} "
          f"missing {recon['missing_counts']} (no writes)")

    # -- 3. COMMERCE --------------------------------------------------------
    print("== commerce ==")
    before = psql_count(TARGETS["commerce"], "discount_codes")
    stmts, skipped = [], []
    for d in discounts:
        prog_uuid = None
        if d.get("programmeId"):
            src_prog = prog_by_id.get(d["programmeId"])
            if src_prog is None:
                skipped.append(f"discount {d['code']}: unknown programme, scope kept NULL")
            else:
                prog_uuid = cat_prog_by_slug.get(src_prog["slug"])
        stmts.append(
            "INSERT INTO discount_codes (id, code, type, value, programme_id, active,"
            " expires_at, max_redemptions, redeemed_count, created_at) VALUES ("
            f"{lit(new_id('discount_code', d['id']))}, {lit(d['code'])}, {lit(d['type'])},"
            f" {lit(d['value'])}, {lit(prog_uuid)}, {lit(bool(d['active']))},"
            f" {lit(d.get('expiresAt'))}, {lit(d.get('maxRedemptions'))},"
            f" {lit(d['redeemedCount'])}, {lit(d['createdAt'])})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["commerce"], stmts, "discount_codes")
    n = psql_count(TARGETS["commerce"], "discount_codes") - before
    table("commerce.discount_codes", len(discounts), n, len(discounts) - len(stmts), skipped)

    # Redeemed-count cross-check (report only — the stored counter is kept).
    completed_refs = {}
    for o in orders:
        if o["status"] == "COMPLETED" and o.get("discountCodeId"):
            completed_refs[o["discountCodeId"]] = completed_refs.get(o["discountCodeId"], 0) + 1
    for d in discounts:
        actual = completed_refs.get(d["id"], 0)
        if actual != d["redeemedCount"]:
            report["notes"].append(
                f"discount {d['code']}: stored redeemed_count={d['redeemedCount']} but "
                f"{actual} COMPLETED order(s) reference it (counter kept as stored)")

    before = psql_count(TARGETS["commerce"], "orders")
    stmts, skipped = [], []
    order_map = {}
    for o in orders:
        if o["userId"] not in user_map:
            skipped.append(f"order {o['id']}: unknown user {o['userId']}")
            continue
        src_prog = prog_by_id.get(o["programmeId"])
        prog_uuid = cat_prog_by_slug.get(src_prog["slug"]) if src_prog else None
        if prog_uuid is None:
            raise RuntimeError(
                f"order {o['id']}: programme {o['programmeId']} has no target "
                "programme — refusing to migrate money without a programme")
        disc_uuid = None
        if o.get("discountCodeId"):
            if o["discountCodeId"] in disc_by_id:
                disc_uuid = new_id("discount_code", o["discountCodeId"])
            else:
                skipped.append(f"order {o['id']}: unknown discount code, left NULL")
        order_map[o["id"]] = new_id("order", o["id"])
        stmts.append(
            "INSERT INTO orders (id, user_id, programme_id, subtotal,"
            " discount_code_id, discount_amount, total, currency, status,"
            " idempotency_key, created_at) VALUES ("
            f"{lit(order_map[o['id']])}, {lit(user_map[o['userId']])}, {lit(prog_uuid)},"
            f" {money(o['subtotal'])}, {lit(disc_uuid)}, {money(o['discountAmount'])},"
            f" {money(o['total'])}, {lit(o['currency'])}, {lit(o['status'])}, NULL,"
            f" {lit(o['createdAt'])}) ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["commerce"], stmts, "orders")
    n = psql_count(TARGETS["commerce"], "orders") - before
    table("commerce.orders", len(orders), n, len(orders) - len(stmts), skipped)

    # -- 4. LEARNING --------------------------------------------------------
    print("== learning ==")
    # Enrolments: COMPLETED orders first (order_id = earliest such order),
    # then User.access=true for every target programme (order_id NULL).
    enrol_keys = {}  # (user_uuid, prog_uuid) -> order_uuid | None
    for o in sorted(orders, key=lambda x: str(x["createdAt"])):
        if o["status"] != "COMPLETED" or o["userId"] not in user_map:
            continue
        src_prog = prog_by_id.get(o["programmeId"])
        prog_uuid = cat_prog_by_slug.get(src_prog["slug"]) if src_prog else None
        if prog_uuid is None:
            continue
        key = (user_map[o["userId"]], prog_uuid)
        enrol_keys.setdefault(key, order_map.get(o["id"]))
    access_derived = 0
    for u in users:
        if not u["access"]:
            continue
        for prog_uuid in cat_prog_by_slug.values():
            key = (user_map[u["id"]], prog_uuid)
            if key not in enrol_keys:
                enrol_keys[key] = None
                access_derived += 1
    before = psql_count(TARGETS["learning"], "enrolments")
    stmts = []
    for (user_uuid, prog_uuid), order_uuid in sorted(enrol_keys.items()):
        eid = str(uuid.uuid5(NS["enrolment"], f"enrolment:{user_uuid}:{prog_uuid}"))
        stmts.append(
            "INSERT INTO enrolments (id, user_id, programme_id, order_id, granted_by)"
            f" VALUES ({lit(eid)}, {lit(user_uuid)}, {lit(prog_uuid)},"
            f" {lit(order_uuid)}, NULL) ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["learning"], stmts, "enrolments")
    n = psql_count(TARGETS["learning"], "enrolments") - before
    table("learning.enrolments", len(enrol_keys), n, len(enrol_keys) - len(stmts),
          [f"{access_derived} derived from User.access=true (order_id NULL)"])

    before = psql_count(TARGETS["learning"], "session_progress")
    stmts, skipped = [], []
    for s in sprog:
        if s["userId"] not in user_map:
            skipped.append(f"session_progress {s['id']}: unknown user")
            continue
        lid = lesson_map.get(s["lessonId"])
        if lid is None:
            skipped.append(f"session_progress {s['id']}: unknown lesson {s['lessonId']}")
            continue
        stmts.append(
            "INSERT INTO session_progress (id, user_id, lesson_id, completed_at)"
            f" VALUES ({lit(new_id('session_progress', s['id']))},"
            f" {lit(user_map[s['userId']])}, {lit(lid)}, {lit(s['completedAt'])})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["learning"], stmts, "session_progress")
    n = psql_count(TARGETS["learning"], "session_progress") - before
    table("learning.session_progress", len(sprog), n, len(sprog) - len(stmts), skipped)

    before = psql_count(TARGETS["learning"], "milestone_progress")
    stmts, skipped = [], []
    for m in mprog:
        if m["userId"] not in user_map:
            skipped.append(f"milestone {m['id']}: unknown user")
            continue
        stmts.append(
            "INSERT INTO milestone_progress (id, user_id, milestone_key, done, updated_at)"
            f" VALUES ({lit(new_id('milestone_progress', m['id']))},"
            f" {lit(user_map[m['userId']])}, {lit(m['milestoneKey'])},"
            f" {lit(bool(m['done']))}, {lit(m['updatedAt'])})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["learning"], stmts, "milestone_progress")
    n = psql_count(TARGETS["learning"], "milestone_progress") - before
    table("learning.milestone_progress", len(mprog), n, len(mprog) - len(stmts), skipped)

    before = psql_count(TARGETS["learning"], "course_scores")
    stmts, skipped = [], []
    for s in scores:
        if s["userId"] not in user_map:
            skipped.append(f"score {s['id']}: unknown user")
            continue
        cid = course_map.get(s["courseId"])
        if cid is None:
            skipped.append(f"score {s['id']}: unknown course {s['courseId']}")
            continue
        stmts.append(
            "INSERT INTO course_scores (id, user_id, course_id, exercises, quizzes,"
            " project, exam, weighted_total, passed, updated_at) VALUES ("
            f"{lit(new_id('course_score', s['id']))}, {lit(user_map[s['userId']])},"
            f" {lit(cid)}, {lit(s['exercises'])}, {lit(s['quizzes'])},"
            f" {lit(s['project'])}, {lit(s['exam'])}, {lit(s['weightedTotal'])},"
            f" {lit(bool(s['passed']))}, {lit(s['updatedAt'])})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["learning"], stmts, "course_scores")
    n = psql_count(TARGETS["learning"], "course_scores") - before
    table("learning.course_scores", len(scores), n, len(scores) - len(stmts), skipped)

    # -- 5. CONTENT: waitlist from ActivityEvent; blog reconciled -----------
    print("== content ==")
    before = psql_count(TARGETS["content"], "waitlist_signups")
    seen, stmts, skipped = {}, [], []
    for e in sorted(events, key=lambda x: str(x["createdAt"])):
        if e["type"] != "waitlist_signup":
            continue
        meta = e.get("metadata") or {}
        if isinstance(meta, str):
            try:
                meta = json.loads(meta)
            except json.JSONDecodeError:
                meta = {}
        email = (meta.get("email") or "").strip().lower()
        programme = (meta.get("programme") or "").strip()
        if not email or not programme:
            skipped.append(f"waitlist event {e['id']}: missing email/programme, skipped")
            continue
        key = (email, programme)
        if key in seen:
            skipped.append(f"waitlist event {e['id']}: duplicate {key}, kept earliest")
            continue
        seen[key] = e["createdAt"]
        wid = str(uuid.uuid5(NS["waitlist_signup"], f"waitlist:{email}:{programme}"))
        stmts.append(
            "INSERT INTO waitlist_signups (id, email, programme, created_at) VALUES ("
            f"{lit(wid)}, {lit(email)}, {lit(programme)}, {lit(e['createdAt'])})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["content"], stmts, "waitlist_signups")
    n = psql_count(TARGETS["content"], "waitlist_signups") - before
    table("content.waitlist_signups", len(seen) + len(skipped), n,
          len(seen) + len(skipped) - len(stmts), skipped)

    # Blog reconcile: files (authoring format) vs target rows. No writes.
    blog_dir = os.path.join(REPO_ROOT, "content", "blog")
    file_slugs = {}
    for fn in sorted(os.listdir(blog_dir)):
        if not fn.endswith(".md"):
            continue
        text = open(os.path.join(blog_dir, fn), encoding="utf-8").read()
        parts = text.split("---", 2)
        fm = {}
        if len(parts) >= 3:
            for line in parts[1].splitlines():
                if ":" in line:
                    k, v = line.split(":", 1)
                    fm[k.strip()] = v.strip().strip('"')
        if fm.get("slug"):
            file_slugs[fm["slug"]] = fn
    db_posts = read_json_rows(TARGETS["content"],
                              "SELECT slug, status FROM blog_posts")
    db_by_slug = {r["slug"]: r["status"] for r in db_posts}
    blog_recon = {
        "files": sorted(file_slugs),
        "in_db": sorted(db_by_slug),
        "in_files_not_db": sorted(set(file_slugs) - set(db_by_slug)),
        "in_db_not_files": sorted(set(db_by_slug) - set(file_slugs)),
        "non_published_in_db": sorted(s for s, st in db_by_slug.items()
                                      if st != "published"),
    }
    report["blog_reconcile"] = blog_recon
    print(f"  blog: {len(file_slugs)} files, {len(db_by_slug)} rows, "
          f"files-not-in-db={blog_recon['in_files_not_db']}, "
          f"db-not-in-files={blog_recon['in_db_not_files']} (no writes)")

    # -- 6. PLATFORM: settings + full activity log --------------------------
    print("== platform ==")
    before = psql_count(TARGETS["platform"], "settings")
    stmts = []
    for s in settings:
        key, value = s["key"], s["value"]
        if key == "programme_currency":
            continue  # handled below, in commerce.pricing_settings
        if key in PLATFORM_SETTINGS_KEYS:
            stmts.append(
                "INSERT INTO settings (key, value) VALUES ("
                f"{lit(key)}, {lit(value)}) ON CONFLICT (key) DO NOTHING;")
        else:
            report["unmapped_settings"].append({"key": key, "value": value})
    run_batch(TARGETS["platform"], stmts, "settings")
    n = psql_count(TARGETS["platform"], "settings") - before
    table("platform.settings", len(settings), n, len(settings) - len(stmts),
          [f"unmapped: {[u['key'] for u in report['unmapped_settings']]}"])

    before = psql_count(TARGETS["commerce"], "pricing_settings")
    currency = next((s["value"] for s in settings if s["key"] == "programme_currency"),
                    "USD")
    psql(TARGETS["commerce"],
         "INSERT INTO pricing_settings (key, value) VALUES ('currency', "
         f"{lit(currency.upper())}) ON CONFLICT (key) DO NOTHING;")
    n = psql_count(TARGETS["commerce"], "pricing_settings") - before
    table("commerce.pricing_settings", 1, n, 0,
          [f"from Setting programme_currency={currency!r}"])

    before = psql_count(TARGETS["platform"], "activity_events")
    stmts, skipped = [], []
    for e in events:
        user_uuid = user_map.get(e["userId"]) if e.get("userId") else None
        if e.get("userId") and user_uuid is None:
            skipped.append(f"event {e['id']}: unknown user {e['userId']}, kept NULL")
        meta = e.get("metadata")
        meta_sql = "NULL" if meta is None else lit(meta)
        stmts.append(
            "INSERT INTO activity_events (id, event_id, user_id, type, metadata,"
            " created_at) VALUES ("
            f"{lit(new_id('activity_event', e['id']))},"
            f" {lit(new_id('activity_event', e['id']))}, {lit(user_uuid)},"
            f" {lit(e['type'])}, {meta_sql}::jsonb, {lit(e['createdAt'])})"
            " ON CONFLICT (id) DO NOTHING;")
    run_batch(TARGETS["platform"], stmts, "activity_events")
    n = psql_count(TARGETS["platform"], "activity_events") - before
    table("platform.activity_events", len(events), n, len(events) - len(stmts), skipped)

    # -- Report --------------------------------------------------------------
    report["id_mapping"] = ("deterministic UUIDv5 per legacy id; "
                            "namespaces ruqqy.academy/migrate/<entity>")
    os.makedirs(os.path.dirname(args.report) or ".", exist_ok=True)
    with open(args.report, "w") as f:
        json.dump(report, f, indent=2)
    print(f"\nreport written: {args.report}")
    if report["notes"]:
        print("notes:")
        for note in report["notes"]:
            print(f"  - {note}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
