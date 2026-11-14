#!/usr/bin/env python3
"""Build the synthetic legacy source database for the Phase 6 dry run.

Creates (drops first) the local Postgres database ``ruqqy_legacy_synth``
on 127.0.0.1:5433, applies legacy_schema.sql (the Prisma-shaped tables),
and inserts synthetic rows that mirror the LIVE shape:

  * 1 programme (go-backend-development), 12 courses (GO101-GO206),
    288 lessons (24 per course, titles from src/data/curriculum.json),
    60 course documents (5 kinds x 12 courses)
  * 5 users: the admin (ADMIN, access=true), 3 learners, 1 OAuth-only user
  * 2 discount codes, 2 orders (1 COMPLETED, 1 PENDING_PAYMENT)
  * session/milestone progress, 3 course scores (incl. the 80/70/90/60 -> 76
    probe and the 69.996 -> 70.00-but-not-passed edge case)
  * 8 activity events (incl. waitlist signups, one duplicate, one malformed,
    one with an unknown user) and 7 settings (incl. one with no counterpart)
  * 3 verification tokens (1 expired), 2 Google OAuth accounts, 4 grants
    (incl. 1 bogus permission and 1 unknown programme, both skipped)

The bcrypt hash is generated fresh with bcryptjs (cost 12) and stored in
the source DB; verify.py compares it byte-for-byte with the migrated row.

Writes reports/expected-counts.json: the source counts the migrator must
reproduce (after the documented skips/dedups).

Usage:
    python3 synthetic_source.py [--db-url URL] [--repo-root PATH]
Defaults: postgres://postgres@127.0.0.1:5433/ruqqy_legacy_synth, repo root
is the grandparent of this script's directory.
"""
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO_ROOT = os.path.abspath(os.path.join(HERE, "..", ".."))
sys.path.insert(0, HERE)

DEFAULT_DB = "postgresql://postgres@127.0.0.1:5433/ruqqy_legacy_synth"


def psql(db_url, sql, input_data=None):
    cmd = ["psql", db_url, "-v", "ON_ERROR_STOP=1", "-q", "-t", "-A"]
    if sql is not None:
        cmd += ["-c", sql]
    r = subprocess.run(cmd, input=input_data, capture_output=True, text=True)
    if r.returncode != 0:
        raise RuntimeError(f"psql failed: {r.stderr.strip()}\nSQL: {str(sql)[:200]}")
    return r.stdout.strip()


def lit(v):
    if v is None:
        return "NULL"
    if isinstance(v, bool):
        return "TRUE" if v else "FALSE"
    if isinstance(v, (int, float)):
        return repr(v)
    return "'" + str(v).replace("'", "''") + "'"


def bcrypt_hash(password):
    r = subprocess.run(
        ["node", "-e",
         "const b=require('bcryptjs');"
         "b.hash(process.argv[1],12).then(h=>process.stdout.write(h))",
         password],
        capture_output=True, text=True, cwd=REPO_ROOT)
    if r.returncode != 0 or not r.stdout.startswith("$2"):
        raise RuntimeError(f"bcryptjs hash failed: {r.stderr.strip()}")
    return r.stdout.strip()


def build(db_url):
    base = "postgresql://postgres@127.0.0.1:5433/postgres"
    psql(base, "DROP DATABASE IF EXISTS ruqqy_legacy_synth")
    psql(base, "CREATE DATABASE ruqqy_legacy_synth")
    with open(os.path.join(HERE, "legacy_schema.sql")) as f:
        psql(db_url, None, input_data=f.read())

    curriculum = json.load(open(os.path.join(REPO_ROOT, "src/data/curriculum.json")))["courses"]
    pw_hash = bcrypt_hash("SyntheticPass123!")
    stmts = []

    prog_id = "c" + "a" * 24
    stmts.append(
        f"INSERT INTO \"Programme\" VALUES ({lit(prog_id)}, 'go-backend-development',"
        f" 'Go Backend Development', 'The flagship programme.', 0, TRUE, 1,"
        f" '2026-11-10 09:00:00+00', '2026-11-10 09:00:00+00');")

    course_ids, lesson_ids = {}, {}
    for i, meta in enumerate(curriculum):
        cid = "c" + f"{i+1:024x}"
        course_ids[meta["code"]] = cid
        stmts.append(
            f"INSERT INTO \"Course\" VALUES ({lit(cid)}, {lit(meta['code'])},"
            f" {lit(meta['code'].lower())}, {lit(meta['title'])},"
            f" {lit(meta.get('description') or '')}, {lit(meta.get('topics') or '')},"
            f" {meta['semester']}, {meta['block']}, {lit(meta.get('slot') or 'A')},"
            f" {i+1}, {lit(prog_id)}, TRUE, '2026-11-10 09:00:00+00', '2026-11-10 09:00:00+00');")
        for s in meta["sessions"]:
            lid = "c" + f"{i+1:02d}{s['no']:022d}"
            lesson_ids[(meta["code"], s["no"])] = lid
            stmts.append(
                f"INSERT INTO \"Lesson\" VALUES ({lit(lid)}, {lit(cid)}, {s['no']},"
                f" {lit(s['title'])}, 'Synthetic lesson body.', '[]'::jsonb, TRUE);")
        for k, (kind, title) in enumerate([
                ("overview", "Course overview"), ("quizzes", "Checkpoint quizzes"),
                ("project", "Course project"), ("exam", "Final exam & marking scheme"),
                ("appendices", "Appendices & exercise solutions")]):
            did = "c" + f"d{i+1:02d}{k:022d}"
            stmts.append(
                f"INSERT INTO \"CourseDocument\" VALUES ({lit(did)}, {lit(cid)},"
                f" {lit(kind)}, {lit(title)}, 'Synthetic document body.', {k}, TRUE);")

    # Users: admin, learner1 (completed order), learner2 (pending only),
    # learner3 (access grant, staff), oauth-only.
    users = [
        ("c" + "1" * 24, "Administrator", "admin@example.local", "admin", pw_hash,
         "ADMIN", True, "2026-11-10 09:00:00+00"),
        ("c" + "2" * 24, "Learner One", "learner1@example.com", "learner1", pw_hash,
         "USER", False, "2026-11-10 10:00:00+00"),
        ("c" + "3" * 24, "Learner Two", "learner2@example.com", "learner2", pw_hash,
         "USER", False, "2026-11-11 10:00:00+00"),
        ("c" + "4" * 24, "Learner Three", "learner3@example.com", "learner3", pw_hash,
         "USER", True, "2026-11-11 11:00:00+00"),
        ("c" + "5" * 24, "OAuth Only", "oauthonly@example.com", None, None,
         "USER", False, "2026-11-12 09:00:00+00"),
    ]
    # learner2 is unverified (emailVerified NULL).
    for uid, name, email, uname, ph, role, access, created in users:
        verified = "NULL" if uid.endswith("3" * 24) else lit(created)
        stmts.append(
            f"INSERT INTO \"User\" VALUES ({lit(uid)}, {lit(name)}, {lit(email)},"
            f" {lit(uname)}, {lit(ph)}, {lit(role)}, {lit(access)}, {verified}, NULL,"
            f" {lit(created)}, {lit(created)});")

    # Staff grants: learner3 MANAGE_COURSES scoped to Go + MANAGE_SETTINGS;
    # admin DEV_BACKEND; plus 1 bogus permission and 1 unknown programme (skipped).
    grants = [
        ("c" + "6" * 24, users[3][0], "MANAGE_COURSES", prog_id),
        ("c" + "7" * 24, users[3][0], "MANAGE_SETTINGS", None),
        ("c" + "8" * 24, users[0][0], "DEV_BACKEND", None),
        ("c" + "9" * 24, users[3][0], "BOGUS_PERM", None),
        ("c" + "a" * 24, users[3][0], "MANAGE_COURSES", "c" + "f" * 24),
    ]
    for gid, uid, perm, pid in grants:
        stmts.append(
            f"INSERT INTO \"StaffPermission\" VALUES ({lit(gid)}, {lit(uid)},"
            f" {lit(perm)}, {lit(pid)}, '2026-11-12 10:00:00+00');")

    # OAuth accounts (google) for learner1 and the OAuth-only user.
    for aid, uid, paid in [("c" + "b" * 24, users[1][0], "google-sub-learner1"),
                           ("c" + "c" * 24, users[4][0], "google-sub-oauthonly")]:
        stmts.append(
            f"INSERT INTO \"Account\" VALUES ({lit(aid)}, {lit(uid)}, 'oauth', 'google',"
            f" {lit(paid)}, NULL, NULL, 1790000000, 'Bearer', 'openid email profile',"
            f" NULL, NULL);")

    # Verification tokens: token column already holds the SHA-256 hex
    # (src/lib/tokens.ts hashes before storing). 1 valid verify, 1 valid
    # reset, 1 expired verify (skipped by the migrator).
    import hashlib
    for ident, raw, expires in [
            (f"verify:{users[2][0]}", "raw-verify-token-learner2", "2999-01-01 00:00:00+00"),
            (f"reset:{users[1][0]}", "raw-reset-token-learner1", "2999-01-01 00:00:00+00"),
            (f"verify:{users[3][0]}", "raw-expired-token-learner3", "2020-01-01 00:00:00+00")]:
        stmts.append(
            f"INSERT INTO \"VerificationToken\" VALUES ({lit(ident)},"
            f" {lit(hashlib.sha256(raw.encode()).hexdigest())}, {lit(expires)});")

    # Discount codes + orders.
    disc1, disc2 = "c" + "d" * 24, "c" + "e" * 24
    stmts.append(
        f"INSERT INTO \"DiscountCode\" VALUES ({lit(disc1)}, 'WELCOME10', 'PERCENT', 10,"
        f" {lit(prog_id)}, TRUE, '2999-01-01 00:00:00+00', 100, 1, '2026-11-10 12:00:00+00');")
    stmts.append(
        f"INSERT INTO \"DiscountCode\" VALUES ({lit(disc2)}, 'EXPIRED20', 'PERCENT', 20,"
        f" {lit(prog_id)}, TRUE, '2020-01-01 00:00:00+00', NULL, 0, '2026-11-10 12:00:00+00');")
    order1 = "c" + "11" * 12
    order2 = "c" + "22" * 12
    stmts.append(
        f"INSERT INTO \"Order\" VALUES ({lit(order1)}, {lit(users[1][0])}, {lit(prog_id)},"
        f" 0, {lit(disc1)}, 0, 0, 'USD', 'COMPLETED', '2026-11-11 12:00:00+00');")
    stmts.append(
        f"INSERT INTO \"Order\" VALUES ({lit(order2)}, {lit(users[2][0])}, {lit(prog_id)},"
        f" 0, NULL, 0, 0, 'USD', 'PENDING_PAYMENT', '2026-11-12 12:00:00+00');")

    # Session progress: learner1 GO101 1-3, learner2 GO101 1, + 1 unknown lesson.
    sp = [(users[1][0], lesson_ids[("GO101", 1)]), (users[1][0], lesson_ids[("GO101", 2)]),
          (users[1][0], lesson_ids[("GO101", 3)]), (users[2][0], lesson_ids[("GO101", 1)]),
          (users[1][0], "c" + "0" * 24)]
    for i, (uid, lid) in enumerate(sp):
        stmts.append(
            f"INSERT INTO \"SessionProgress\" VALUES ({lit('c' + f'sp{i:023d}')},"
            f" {lit(uid)}, {lit(lid)}, '2026-11-12 10:00:00+00');")

    # Milestones: learner1 two, one done=false.
    for i, (key, done) in enumerate([("go101-week-2", True), ("go101-week-4", False)]):
        stmts.append(
            f"INSERT INTO \"MilestoneProgress\" VALUES ({lit('c' + f'mp{i:023d}')},"
            f" {lit(users[1][0])}, {lit(key)}, {lit(done)}, '2026-11-12 10:00:00+00');")

    # Scores: 80/70/90/60 -> 76 pass; 69.98/70/70/70 -> 70.00 NOT passed
    # (raw 69.996; pass is judged on the unrounded total); 50s -> 50 fail.
    scores = [(users[1][0], "GO101", 80, 70, 90, 60, 76, True),
              (users[2][0], "GO101", 69.98, 70, 70, 70, 70, False),
              (users[1][0], "GO102", 50, 50, 50, 50, 50, False)]
    for i, (uid, code, e, q, p, x, tot, passed) in enumerate(scores):
        stmts.append(
            f"INSERT INTO \"CourseScore\" VALUES ({lit('c' + f'sc{i:023d}')},"
            f" {lit(uid)}, {lit(course_ids[code])}, {e}, {q}, {p}, {x}, {tot},"
            f" {lit(passed)}, '2026-11-12 10:00:00+00');")

    # Activity events: signup/verified/progress/score/checkout + waitlist.
    # One waitlist duplicate (same email+programme), one malformed (no email),
    # one with an unknown userId.
    events = [
        ("c" + "e1" + "0" * 22, users[1][0], "SIGNUP", None),
        ("c" + "e2" + "0" * 22, users[1][0], "EMAIL_VERIFIED", None),
        ("c" + "e3" + "0" * 22, users[1][0], "SESSION_COMPLETED",
         {"lesson": "GO101-1"}),
        ("c" + "e4" + "0" * 22, users[1][0], "SCORE_SAVED", {"course": "GO101"}),
        ("c" + "e5" + "0" * 22, users[1][0], "CHECKOUT_COMPLETED", {"programme": "go-backend-development"}),
        ("c" + "e6" + "0" * 22, None, "waitlist_signup",
         {"email": "waiter1@example.com", "programme": "go-backend-development"}),
        ("c" + "e7" + "0" * 22, None, "waitlist_signup",
         {"email": "waiter2@example.com", "programme": "facebook-ads-mastery"}),
        ("c" + "e8" + "0" * 22, None, "waitlist_signup",
         {"email": "waiter1@example.com", "programme": "go-backend-development"}),
        ("c" + "e9" + "0" * 22, None, "waitlist_signup", {"programme": "go-backend-development"}),
        ("c" + "ea" + "0" * 22, "c" + "0" * 24, "SIGNIN", None),
    ]
    for eid, uid, typ, meta in events:
        stmts.append(
            f"INSERT INTO \"ActivityEvent\" VALUES ({lit(eid)}, {lit(uid)}, {lit(typ)},"
            f" {lit(json.dumps(meta)) if meta is not None else 'NULL'}::jsonb,"
            f" '2026-11-12 10:00:00+00');")

    # Settings: currency + 5 known platform keys + 1 with no counterpart.
    settings = [
        ("programme_currency", "USD"),
        ("support_email", "megaman9237@yahoo.com"),
        ("meta_pixel_id", "123456789012345"),
        ("meta_capi_token", "synthetic-capi-token"),
        ("meta_test_event_code", "TEST12345"),
        ("resend_api_key", "re_synth_test_key"),
        ("legacy_banner_text", "Enrol now - synthetic legacy key, no counterpart"),
    ]
    for k, v in settings:
        stmts.append(f"INSERT INTO \"Setting\" VALUES ({lit(k)}, {lit(v)});")

    psql(db_url, None, input_data="\n".join(stmts))

    expected = {
        "source": "synthetic (ruqqy_legacy_synth)",
        "users": 5, "staff_permissions": 5, "oauth_accounts": 2,
        "verification_tokens": 3, "programmes": 1, "courses": 12,
        "lessons": 288, "course_documents": 60,
        "session_progress": 5, "milestone_progress": 2, "course_scores": 3,
        "discount_codes": 2, "orders": 2, "activity_events": 10,
        "settings": 7,
        "expected_target": {
            "identity.users": 5, "identity.oauth_accounts": 2,
            "identity.verification_tokens": 2, "identity.staff_permissions": 3,
            "commerce.discount_codes": 2, "commerce.orders": 2,
            "commerce.pricing_settings": 1,
            "learning.enrolments": 3, "learning.session_progress": 4,
            "learning.milestone_progress": 2, "learning.course_scores": 3,
            "content.waitlist_signups": 2,
            "platform.settings": 5, "platform.activity_events": 10,
            "catalogue.programmes": 1, "catalogue.courses": 12,
            "catalogue.lessons": 288, "catalogue.course_documents": 60,
            "catalogue.pathways": 15, "content.blog_posts": 3,
        },
        "notes": [
            "staff_permissions 5 -> 3: BOGUS_PERM skipped, unknown programme skipped.",
            "verification_tokens 3 -> 2: expired token skipped.",
            "session_progress 5 -> 4: unknown lesson skipped.",
            "enrolments 3 = learner1 via COMPLETED order + admin via access + learner3 via access.",
            "waitlist_signups 2: duplicate (waiter1/go) deduped, malformed (no email) skipped.",
            "platform.settings 5 = the 5 known keys; programme_currency -> commerce.pricing_settings; legacy_banner_text unmapped.",
            "activity_events 10 -> 10: unknown-user row kept with user_id NULL.",
        ],
    }
    manifest = os.path.join(HERE, "reports", "expected-counts.json")
    os.makedirs(os.path.dirname(manifest), exist_ok=True)
    with open(manifest, "w") as f:
        json.dump(expected, f, indent=2)
    print(f"synthetic source built: {db_url}")
    print(f"expected counts written: {manifest}")
    for k in ["users", "courses", "lessons", "orders", "activity_events", "settings"]:
        print(f"  {k}: {expected[k]}")


if __name__ == "__main__":
    import argparse
    ap = argparse.ArgumentParser()
    ap.add_argument("--db-url", default=DEFAULT_DB)
    ap.add_argument("--repo-root", default=REPO_ROOT)
    args = ap.parse_args()
    REPO_ROOT = args.repo_root
    build(args.db_url)
