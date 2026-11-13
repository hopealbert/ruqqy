# scripts/ — notes

## `gen_specs.py` — DO NOT RUN BLINDLY

`gen_specs.py` generates the OpenAPI specs in `docs/api/` from the
plan and schema docs. It must NOT be run as a plain regeneration:
`docs/api/identity.yaml`, `catalogue.yaml`, `learning.yaml` and
`commerce.yaml` carry hand-applied resolutions from Phases 1–4
(and `platform.yaml` / `content.yaml` from Phase 5) that the
generator does not know about — regenerating overwrites them.
Before ever running the generator again, fold those resolutions
into its inputs first (or update the specs by hand, as Phases 3–5
did). The per-spec header comments say the same.
