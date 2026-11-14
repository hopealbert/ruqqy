#!/usr/bin/env python3
"""Verify a Phase 6 migration dry run.

Checks, against the source and the six target databases:
  1. Row counts per table are at least the expected counts — from
     reports/expected-counts.json in a dry run, or derived from the
     migration report migrate.py just wrote in a production deploy
     (source rows minus rows skipped by rule; see load_expected).
     Counts are a FLOOR, not an exact match: rows created after the
     migration (smoke-test users, live sign-ups, orders, scores) make
     the target larger than the source, and that is normal on any
     re-run after the first deploy. A count BELOW the expected number
     still fails (a migrated row was lost). The surplus is reported
     so it stays visible.
  2. Spot check 1 — bcrypt: every MIGRATED user's password_hash in
     the target is byte-identical to the source passwordHash, and
     every source user is present in the target. Target-only users
     (created after the migration) are skipped, not failed.
  3. Spot check 2 — scores: every SOURCE course_scores row is present
     in the target and recomputes identically under the learning
     service's maths (services/learning/scores.go:
     weighted = (ex*20 + qu*15 + pr*35 + exm*30)/100, rounded to 2dp;
     pass is judged on the UNROUNDED total, so 69.996 rounds to 70.00
     but does not pass), and the stored values equal the source values.
     Target-only scores are skipped, not failed.
  4. Spot check 3 — enrolments resolve: every enrolment's user_id exists
     in identity.users and programme_id in catalogue.programmes; same
     resolution check for session_progress (lesson), course_scores
     (course) and orders (user, programme).
  5. Idempotency snapshot: --snapshot writes per-table counts + a
     per-row hash set; --compare re-reads them and fails only if a row
     was LOST or CHANGED by the second run. Rows ADDED between the two
     runs (live writes while the site is up) are reported and tolerated,
     so a deploy is not failed by a sign-up landing mid-migration.

Usage:
    python3 verify.py [--source postgres|neon] [--snapshot FILE] [--compare FILE]
                      [--report FILE]
    --report defaults to reports/migration-report-prod.json and is only
    read when reports/expected-counts.json is absent (production).
Exit code 0 only when every check passes.
"""
import argparse
import hashlib
import json
import math
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

LOCAL = "postgresql://postgres@127.0.0.1:5433"
TARGETS = {
    "identity": os.environ.get("TARGET_IDENTITY_URL", f"{LOCAL}/ruqqy_identity_migrate"),
    "catalogue": os.environ.get("TARGET_CATALOGUE_URL", f"{LOCAL}/ruqqy_catalogue_migrate"),
    "learning": os.environ.get("TARGET_LEARNING_URL", f"{LOCAL}/ruqqy_learning_migrate"),
    "commerce": os.environ.get("TARGET_COMMERCE_URL", f"{LOCAL}/ruqqy_commerce_migrate"),
    "content": os.environ.get("TARGET_CONTENT_URL", f"{LOCAL}/ruqqy_content_migrate"),
    "platform": os.environ.get("TARGET_PLATFORM_URL", f"{LOCAL}/ruqqy_platform_migrate"),
}
TABLES = {
    "identity": ["users", "oauth_accounts", "verification_tokens", "staff_permissions"],
    "catalogue": ["programmes", "courses", "lessons", "course_documents",
                  "programme_documents", "pathways"],
    "learning": ["enrolments", "session_progress", "milestone_progress", "course_scores"],
    "commerce": ["discount_codes", "orders", "pricing_settings"],
    "content": ["blog_posts", "waitlist_signups", "site_pages"],
    "platform": ["settings", "activity_events"],
}


def load_expected(report_path):
    """Expected target row counts for the count check.

    Preferred source: reports/expected-counts.json, written by the
    synthetic dry-run source (synthetic_source.py) — a dry run keeps
    using it unchanged.

    Production fallback: the migration report migrate.py just wrote.
    migrate.py records, per migrated table, `expected` = source rows
    minus rows skipped by rule. Unlike `inserted` (this run's delta,
    0 on an idempotent re-run), `expected` is the same on the first
    run and on re-runs, so both verify invocations in deploy.sh read
    the first run's report. Catalogue tables and blog posts are
    reconcile-only, so their expected counts come from the report's
    reconcile sections (legacy source counts / blog file list).
    Tables with no expected count in either place (catalogue.pathways,
    catalogue.programme_documents and content.site_pages, populated by
    the stage-4 imports rather than the migrator) are NOT checked here
    — they are covered by the snapshot/compare step instead — and are
    listed when skipped so the gap is visible, not silent.
    The returned numbers are a FLOOR: the count check requires the
    target to hold at least `expected` rows (see the module docstring),
    because rows created after the migration legitimately grow the
    target beyond the source.
    Returns (expected_dict, source_label).
    """
    manifest_path = os.path.join(HERE, "reports", "expected-counts.json")
    if os.path.exists(manifest_path):
        manifest = json.load(open(manifest_path))
        return dict(manifest["expected_target"]), str(manifest["source"])
    if not os.path.exists(report_path):
        raise SystemExit(
            "FAIL: no reports/expected-counts.json and no migration report "
            f"at {report_path} — run migrate.py first (or synthetic_source.py "
            "for a dry run).")
    rep = json.load(open(report_path))
    expected, no_expected = {}, []
    for k, v in rep.get("tables", {}).items():
        if "expected" in v:
            expected[k] = v["expected"]
        else:
            no_expected.append(k)
    recon = rep.get("catalogue_reconcile") or {}
    src = recon.get("source") or {}
    for src_key, table in (("programmes", "catalogue.programmes"),
                           ("courses", "catalogue.courses"),
                           ("lessons", "catalogue.lessons"),
                           ("documents", "catalogue.course_documents")):
        if src_key in src:
            expected[table] = src[src_key]
    blog = rep.get("blog_reconcile") or {}
    if isinstance(blog.get("files"), list):
        expected["content.blog_posts"] = len(blog["files"])
    skipped_tables = [f"{svc}.{t}" for svc, tables in TABLES.items()
                      for t in tables if f"{svc}.{t}" not in expected]
    if no_expected:
        print(f"  NOTE {len(no_expected)} report table(s) predate the "
              f"`expected` field — re-run migrate.py to check them: "
              f"{', '.join(no_expected)}")
    if skipped_tables:
        print("  NOTE count check skips (no expected count in the report; "
              "covered by the snapshot/compare step instead): "
              + ", ".join(skipped_tables))
    return expected, (f"migration report {report_path} "
                      f"(source: {rep.get('source')})")


def psql(url, sql):
    r = subprocess.run(["psql", url, "-v", "ON_ERROR_STOP=1", "-q", "-t", "-A", "-c", sql],
                       capture_output=True, text=True)
    if r.returncode != 0:
        raise RuntimeError(f"psql failed: {r.stderr.strip()}")
    return r.stdout.strip()


def rows(url, query):
    out = psql(url, f"SELECT row_to_json(t)::text FROM ({query}) t")
    return [json.loads(l) for l in out.splitlines() if l.strip()]


def count(url, table):
    return int(psql(url, f"SELECT count(*) FROM {table}"))


def compute_score(ex, qu, pr, xm):
    """Port of services/learning/scores.go ComputeScore."""
    raw = (ex * 20 + qu * 15 + pr * 35 + xm * 30) / 100
    return math.floor(raw * 100 + 0.5) / 100, raw >= 70


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--source", choices=["postgres", "neon"], default="postgres")
    ap.add_argument("--snapshot", default=None)
    ap.add_argument("--compare", default=None)
    ap.add_argument("--report",
                    default=os.path.join(HERE, "reports", "migration-report-prod.json"),
                    help="migration report to derive expected counts from when "
                         "reports/expected-counts.json is absent (production)")
    args = ap.parse_args()
    failures, passes = [], []

    def check(name, ok, detail=""):
        (passes if ok else failures).append(name)
        print(f"  {'PASS' if ok else 'FAIL'} {name} {detail}")

    expected, source_label = load_expected(args.report)
    print(f"== counts (source: {source_label}) ==")
    print("== (floor: target must hold at least the expected rows; "
          "rows created after migration are tolerated) ==")
    for key, want in sorted(expected.items()):
        svc, table = key.split(".", 1)
        got = count(TARGETS[svc], table)
        detail = f"(got {got}, want at least {want})"
        if got > want:
            detail += f" [+{got - want} row(s) created after migration]"
        check(f"count {key}", got >= want, detail)

    # -- Source reads (for the spot checks) --------------------------------
    if args.source == "neon":
        from neon_source import NeonSource
        src = NeonSource()
        src_users = {r["id"]: r for r in src.rows('SELECT * FROM "User"')}
        src_scores = src.rows('SELECT * FROM "CourseScore"')
        src_courses = {r["id"]: r for r in src.rows('SELECT * FROM "Course"')}
    else:
        src_url = os.environ.get("SOURCE_DATABASE_URL", f"{LOCAL}/ruqqy_legacy_synth")
        src_users = {r["id"]: r for r in rows(src_url, 'SELECT * FROM "User"')}
        src_scores = rows(src_url, 'SELECT * FROM "CourseScore"')
        src_courses = {r["id"]: r for r in rows(src_url, 'SELECT * FROM "Course"')}

    print("== spot check 1: bcrypt hashes byte-identical ==")
    tgt_users = rows(TARGETS["identity"],
                     "SELECT email, password_hash FROM users ORDER BY email")
    src_by_email = {u["email"]: u for u in src_users.values()}
    tgt_by_email = {t["email"]: t for t in tgt_users}
    ok = True
    compared, skipped = 0, 0
    # Every MIGRATED user must be present with an identical hash.
    for email, s in src_by_email.items():
        t = tgt_by_email.get(email)
        if t is None:
            print(f"  source user {email} missing from target"); ok = False
        elif (s["passwordHash"] or None) != t["password_hash"]:
            print(f"  hash mismatch for {email}"); ok = False
        else:
            compared += 1
    # Target-only users were created after the migration (smoke tests,
    # live sign-ups) — skip them, do not fail on them.
    for t in tgt_users:
        if t["email"] not in src_by_email:
            print(f"  target-only user {t['email']} "
                  "(created after migration — skipped)")
            skipped += 1
    check("bcrypt round-trip (migrated users)", ok,
          f"({compared} compared, {skipped} newer skipped)")

    print("== spot check 2: scores recompute under learning maths ==")
    tgt_scores = rows(TARGETS["learning"],
                      "SELECT * FROM course_scores ORDER BY user_id, course_id")
    # Map target course uuid -> source code, via the catalogue service DB.
    cat_courses = {r["id"]: r["code"] for r in
                   rows(TARGETS["catalogue"], "SELECT id, code FROM courses")}
    code_to_cat_id = {code: cid for cid, code in cat_courses.items()}
    tgt_users_by_id = {r["id"]: r["email"] for r in
                       rows(TARGETS["identity"], "SELECT id, email FROM users")}
    tgt_user_id_by_email = {email: uid for uid, email in tgt_users_by_id.items()}
    tgt_by_key = {(r["user_id"], r["course_id"]): r for r in tgt_scores}
    ok = True
    compared, skipped = 0, 0
    # Every SOURCE score must be present in the target and match.
    for s in src_scores:
        src_user = src_users.get(s["userId"])
        src_course = src_courses.get(s["courseId"])
        if src_user is None or src_course is None:
            print(f"  source score references unknown user/course "
                  f"{s.get('userId')}/{s.get('courseId')}"); ok = False
            continue
        email, code = src_user["email"], src_course["code"]
        tid = tgt_user_id_by_email.get(email)
        cid = code_to_cat_id.get(code)
        t = tgt_by_key.get((tid, cid)) if tid and cid else None
        if t is None:
            print(f"  source score {email}/{code} missing from target"); ok = False
            continue
        compared += 1
        if (t["exercises"], t["quizzes"], t["project"], t["exam"]) != \
           (s["exercises"], s["quizzes"], s["project"], s["exam"]):
            print(f"  components differ for {email}/{code}"); ok = False
        if t["weighted_total"] != s["weightedTotal"] or t["passed"] != s["passed"]:
            print(f"  stored total/pass differs for {email}/{code}"); ok = False
        recomputed, passed = compute_score(t["exercises"], t["quizzes"],
                                           t["project"], t["exam"])
        if recomputed != t["weighted_total"] or passed != t["passed"]:
            print(f"  recompute mismatch for {email}/{code}: stored "
                  f"{t['weighted_total']}/{t['passed']} vs recomputed "
                  f"{recomputed}/{passed}"); ok = False
        else:
            print(f"  {email}/{code}: {t['exercises']}/{t['quizzes']}/"
                  f"{t['project']}/{t['exam']} -> {t['weighted_total']} "
                  f"passed={t['passed']} (recomputed identically)")
    # Target-only scores were created after the migration (smoke tests,
    # live scores) — skip them, do not fail (or crash) on them.
    src_keys = {(src_users[s["userId"]]["email"],
                 src_courses[s["courseId"]]["code"])
                for s in src_scores
                if s["userId"] in src_users and s["courseId"] in src_courses}
    for t in tgt_scores:
        email = tgt_users_by_id.get(t["user_id"])
        code = cat_courses.get(t["course_id"])
        if (email, code) not in src_keys:
            print(f"  target-only score {email}/{code} "
                  "(created after migration — skipped)")
            skipped += 1
    # The two named probes, explicitly.
    check("score probes present", len(tgt_scores) >= len(src_scores),
          f"({len(tgt_scores)} target scores, {len(src_scores)} source scores)")
    check("spot check 2 overall", ok, f"({compared} compared, {skipped} newer skipped)")

    print("== spot check 3: enrolments / progress / scores resolve ==")
    id_users = {r["id"] for r in rows(TARGETS["identity"], "SELECT id FROM users")}
    cat_progs = {r["id"] for r in rows(TARGETS["catalogue"], "SELECT id FROM programmes")}
    cat_lessons = {r["id"] for r in rows(TARGETS["catalogue"], "SELECT id FROM lessons")}
    cat_course_ids = set(cat_courses)
    enrol = rows(TARGETS["learning"], "SELECT * FROM enrolments")
    check("enrolments resolve to real users+programmes",
          all(e["user_id"] in id_users and e["programme_id"] in cat_progs for e in enrol),
          f"({len(enrol)} enrolments)")
    sp = rows(TARGETS["learning"], "SELECT * FROM session_progress")
    check("session_progress resolves to real users+lessons",
          all(s["user_id"] in id_users and s["lesson_id"] in cat_lessons for s in sp),
          f"({len(sp)} rows)")
    check("course_scores resolve to real users+courses",
          all(s["user_id"] in id_users and s["course_id"] in cat_course_ids
              for s in tgt_scores))
    ords = rows(TARGETS["commerce"], "SELECT * FROM orders")
    check("orders resolve to real users+programmes",
          all(o["user_id"] in id_users and o["programme_id"] in cat_progs for o in ords),
          f"({len(ords)} orders)")
    # Every COMPLETED order produced exactly one enrolment with its order id.
    enrol_by_order = {e["order_id"] for e in enrol if e.get("order_id")}
    completed = [o for o in ords if o["status"] == "COMPLETED"]
    check("every COMPLETED order has an enrolment",
          all(o["id"] in enrol_by_order for o in completed),
          f"({len(completed)} completed orders)")
    pending = [o for o in ords if o["status"] != "COMPLETED"]
    check("no enrolment from a non-COMPLETED order",
          all(o["id"] not in enrol_by_order for o in pending))

    # -- Snapshot / compare (idempotency) -----------------------------------
    # A snapshot is a per-row hash set per table. --compare fails only
    # when a row present at snapshot time is LOST or CHANGED afterwards;
    # rows ADDED in between (live writes while the site is up — a
    # sign-up landing between the two runs, for example) are reported
    # and tolerated. A row changed between snapshot and compare still
    # fails the run: its old hash is missing from the new set, so it
    # reads as lost. That is a safe abort (deploy.sh stops before the
    # stack starts); retry on the next push.
    snap = {}
    for svc, tables in TABLES.items():
        for t in tables:
            rs = rows(TARGETS[svc], f"SELECT * FROM {t} ORDER BY 1")
            hashes = sorted(hashlib.md5(
                json.dumps(r, sort_keys=True, default=str).encode()).hexdigest()
                for r in rs)
            snap[f"{svc}.{t}"] = {"count": len(rs), "rows": hashes}
    if args.snapshot:
        json.dump(snap, open(args.snapshot, "w"), indent=2)
        print(f"snapshot written: {args.snapshot}")
    if args.compare:
        old = json.load(open(args.compare))
        lost, added_notes = [], []
        for k, cur in snap.items():
            prev = old.get(k)
            if prev is None or "rows" not in prev:
                lost.append(f"{k} (no usable prior snapshot — rerun --snapshot)")
                continue
            prev_rows, cur_rows = set(prev["rows"]), set(cur["rows"])
            n_lost = len(prev_rows - cur_rows)
            n_added = len(cur_rows - prev_rows)
            if n_lost:
                lost.append(f"{k}: {n_lost} row(s) lost or changed")
            if n_added:
                added_notes.append(f"{k}: +{n_added} row(s) added after migration")
        check("idempotency: no migrated row lost or changed by 2nd run",
              not lost,
              ("; ".join(lost) if lost else
               f"({len(snap)} tables checked"
               + (f"; {'; '.join(added_notes)}" if added_notes else
                  ", no additions") + ")"))

    print(f"\n{len(passes)} passed, {len(failures)} failed")
    if failures:
        print("FAILURES:")
        for f in failures:
            print(f"  - {f}")
        return 1
    print("VERIFY OK")
    return 0


if __name__ == "__main__":
    sys.exit(main())
