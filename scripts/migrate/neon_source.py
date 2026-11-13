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
        cols = [c["name"] for c in res.get("columns", [])]
        return [dict(zip(cols, row)) for row in res.get("rows", [])]

    def rows(self, query):
        return self.sql(query)
