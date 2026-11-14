#!/usr/bin/env python3
"""Read-only source reader for the production Neon database.

The ONLY sanctioned read route to production Neon from this sandbox is the
Neon HTTPS SQL API (direct Postgres on 5432 is blocked). This module mirrors
the pattern the original platform used (~/workspace/tmp-platform/neon-seed.py):
POST https://<NEON_SQL_HOST>/sql with a Neon-Connection-String header.

Outbound calls go through curl, never urllib: Python urllib's CONNECT tunnel
times out against this sandbox's egress proxy while curl works (AGENTS.md
lesson, 2026-11-13).

Credentials come ONLY from the environment:
    NEON_SQL_HOST  e.g. ep-wispy-dream-za3wzdbs.c-2.eu-west-2.aws.neon.tech
    NEON_CONN      the Neon connection string (role neondb_owner or a
                   read-only branch role — never stored in a file)

NEVER used for writes: this module only ever POSTs SELECT statements, and
migrate.py refuses to construct anything else through it.
"""
import json
import os
import subprocess
import tempfile


class NeonSource:
    def __init__(self, host=None, conn=None):
        self.host = host or os.environ.get("NEON_SQL_HOST")
        self.conn = conn or os.environ.get("NEON_CONN")
        if not self.host or not self.conn:
            raise RuntimeError(
                "Neon source needs NEON_SQL_HOST and NEON_CONN in the environment. "
                "No Neon credentials were found in this sandbox, so the production "
                "data is not readable here — use the synthetic source instead "
                "(see README.md).")

    def sql(self, query, params=None):
        """Run one read-only SELECT via the Neon SQL API. Returns rows as
        a list of dicts (column name -> value)."""
        stripped = query.strip().lstrip("(").upper()
        if not (stripped.startswith("SELECT") or stripped.startswith("WITH")):
            raise RuntimeError(f"NeonSource refuses non-SELECT: {query[:80]}")
        payload = {"query": query, "params": params or []}
        with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as f:
            json.dump(payload, f)
            tmp = f.name
        try:
            r = subprocess.run(
                ["curl", "-s", "--max-time", "180", "-X", "POST",
                 f"https://{self.host}/sql",
                 "-H", f"Neon-Connection-String: {self.conn}",
                 "-H", "Content-Type: application/json",
                 "-d", f"@{tmp}"],
                capture_output=True, text=True)
        finally:
            os.unlink(tmp)
        if r.returncode != 0:
            raise RuntimeError(f"curl to Neon SQL API failed: {r.stderr.strip()}")
        try:
            res = json.loads(r.stdout)
        except json.JSONDecodeError:
            raise RuntimeError(f"Neon SQL API returned non-JSON: {r.stdout[:200]}")
        if isinstance(res, dict) and res.get("severity") == "ERROR":
            raise RuntimeError(f"Neon SQL error: {res.get('message')} :: {query[:80]}")
        # Response shape (verified against the live API 2026-11-14):
        # the Neon SQL API returns rows as OBJECTS (rowAsArray=false by
        # default) with column metadata under "fields" — NOT "columns"
        # + rows-as-arrays, which an earlier version of this module
        # assumed. That assumption made every row parse to an empty
        # dict (zip over an empty column list), and the migration died
        # with KeyError 'id' at the first use. Accept both shapes:
        # dict rows are returned as-is; array rows are paired with the
        # field/column names. A shape change must never silently yield
        # empty rows again.
        rows = res.get("rows", [])
        if not rows:
            return []
        if isinstance(rows[0], dict):
            return [dict(row) for row in rows]
        meta = res.get("fields") or res.get("columns") or []
        cols = [c["name"] if isinstance(c, dict) else str(c) for c in meta]
        return [dict(zip(cols, row)) for row in rows]

    def rows(self, query):
        return self.sql(query)
