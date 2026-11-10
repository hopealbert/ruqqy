## Session 8 — Compose Workflows: One Command to a Working System

**Session 8 of 24 · about 2 hours (35 min theory / 85 min hands-on)**

**Objectives.** By the end of this session the stack is a developer tool rather than a deployment diagram: a clean clone becomes a working, seeded system with one command, and each workflow variant (development, testing) is an override or a profile rather than a forked file.

### Theory: one base truth, layered variations

Compose reads more than one file. `docker compose up` automatically merges `compose.yaml` with `compose.override.yaml` when both exist; `-f` flags add more, in order. The **merge rules** are the skill: scalar values in the later file replace the base; lists such as ports and volumes append (with nuances per field); mappings merge key by key. The discipline this enables is the session's core stance — **the base file is the production-shaped truth, and every variation for a lesser environment is a visible delta on top of it.** The moment a team copies `compose.yaml` to `compose.dev.yaml` and edits the copy, the two files begin to drift, and every environment-parity claim in this course (Session 9) dies quietly.

**Profiles** are the second mechanism: a service tagged with a profile starts only when that profile is activated. Optional, heavy, or purpose-specific components — a test runner, a mail catcher, an admin UI — live in the same file without taxing the default workflow.

**Seeding** is the third. An empty database is not a working system; a developer (or a grader, per the project acceptance criteria) needs representative data. The seed strategy here is deliberate: migrations first (the schema is a release artefact, Session 12), then seed rows as a follow-on migration in development only:

```sql
-- 000002_seed_dev_orders.up.sql
-- Development seed data only — never run against production.
INSERT INTO orders (customer, item, qty, total_cents) VALUES
    ('Aisha', 'USB-C cable', 2, 2598),
    ('Ben',   'notebook',    1,  499),
    ('Chen',  'desk lamp',   1, 3499);
```

Executed during pack production against the real schema, these three rows are also the restore-verification set in Session 12: backup, destroy, restore, and it is Aisha, Ben, and Chen whose survival proves the round trip. Seed data that is **known** is test data; keep it small, stable, and obviously synthetic (no real customer names, ever — that way lies Session 10's audit).

#### The one-command promise, stated as a bar

The outline names it plainly: **clone, one command, working system** is a quality bar, not a convenience. Every element that breaks it — an undocumented `.env` to hand-write, a secret file nobody said to create, a manual migration step — is a defect in the workflow, of the same seriousness as a failing test. The deliverable's README command list is the contract: if a step is needed and not in the three commands, the workflow is unfinished.

### Worked example: the development override and test profile

```yaml
# Development overrides — applied automatically by `docker compose up`.
# Never used in production: production runs the base file alone.
services:
  db:
    ports:
      - "5432:5432" # reach the database from host tools while developing

  api:
    develop:
      watch:
        - action: rebuild
          path: .
          ignore:
            - secrets/
            - tmp/

  # `docker compose --profile test run --rm test` — the stack plus the
  # full test suite, from a clean checkout, with one command.
  test:
    image: golang:1.27.3-bookworm
    profiles: ["test"]
    working_dir: /src
    volumes:
      - .:/src
    command: ["go", "test", "./..."]
    depends_on:
      db:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks: [backend]
```

Three deltas, each with a reason that would be wrong in production. The database gains a host port — for **your** tools (`psql`, a GUI) on **your** machine; the base file's refusal to publish it stands everywhere else. The API gains a `develop.watch` rule: editing source rebuilds the image automatically (Compose's file-watch; bind-mounting source into a production-shaped image would defeat Session 4's artefact discipline, so watch-and-rebuild is the honest loop — slightly slower, never lying about what is running). The `test` service exists only under its profile: it bind-mounts the checkout into a stock `golang` container — note that **test tooling** is allowed a bind mount precisely because it ships nothing — and runs the suite against the stack's own healthy database and Redis. That profile is also the shape of stretch exercise 5's CI job (Session 14): the same one-command tests, running on a pull request.

### Deepening: merge rules, field by field

Session 8's exercise asks you to reason about one merge; here is the reference the reasoning uses. When the same service appears in base and override:


| **Replace** | `image`, `build`, `command`, `entrypoint`, `healthcheck`, scalar `environment` values by key — the later file wins outright. |
| --- | --- |
| **Append / merge** | `ports`, `volumes`, `expose`, `networks` — entries combine (ports append, which is how the exercise's two host ports both end up live). |
| **Merge by key** | `depends_on` (mapping form), `labels`, `environment`/`env_file` contents — unioned per key, later file winning conflicts. |
| **Override-only traps** | `profiles` are additive in effect (a service with any profile never starts by default); `develop.watch` exists only where declared; removing a base behaviour usually means overriding it explicitly — Compose has no "delete this key" syntax, a fact that shapes how base files should be written (keep dev-only temptations out of the base entirely). |


The design consequence deserves one sentence of emphasis: because deletion is not expressible, **the base file must contain only what every environment wants**, and anything questionable (a published database port, a bind mount) is born in the override or not at all. Session 7's base file was written to that rule — its refusal to publish the database is what makes the override's single `ports:` block a complete and honest delta.

### Guided lab: the three commands

(Learner-machine; core lab 8.)

+ Write the override and test profile for your Capstone stack by analogy. Add the seed migration.
+ From a **fresh clone** of the repository in a clean directory (this detail matters — your working copy hides a dozen assumptions), execute your README's commands and nothing else. Time the path from `git clone` to a placed order.
+ Run the test profile against the stack. Then deliberately break one thing the README glossed over — remove the `.env`, or the secrets file — and note how far a new developer gets before the error stops making sense. Fix the **documentation or the defaults**, not just your copy.

The three commands your README should need, in substance:

```sh
cp .env.example .env        # and create the two files under secrets/
docker compose up --build   # the whole system, seeded, health-gated
docker compose --profile test run --rm test   # the suite, when you want it
```


> ***Guided lab.***
>
> 
> a stranger-path clone reaches a working, seeded order placement using only the documented commands; the test profile runs green against the live stack; and every undocumented step you discovered has been eliminated or documented. Your command list is the deliverable's evidence.
> 


### Practice exercises

+ **(Core)** Core lab 8: base + override + test profile, seed data, README command list — demonstrated from a clean clone.
+ **(Core)** Merge reasoning: the base file publishes `8080:8080` for the API; a teammate's override adds `9090:8080`. State exactly which host ports reach the API under plain `docker compose up`, and the merge rule that decides it.
+ **(Core)** Design the seeding policy for a stack with three kinds of data — schema, reference data the app requires (say, a country list), and demo data. Which mechanism carries each, and which must never reach production? Defend the boundary.
+ **(Stretch)** Add a second profile, `tools`, with a one-shot database admin service (for example `pg_dump` against the stack, writing to a bind-mounted `backups/`). It pre-stages Session 12 — document its command as the fourth README entry.

### Common errors and pitfalls

- **Forking the Compose file per environment.** Overrides exist precisely to prevent the drift. If a variation cannot be expressed as an override delta, that is a design smell worth a conversation, not a copy-paste.
- **Watch/rebuild loops that ignore the secrets directory** — or fail to. A watch rule without `ignore` for `secrets/` and output directories rebuilds on every secret rotation and every artefact write, and the loop teaches developers to disable the tooling. The example's ignore list is load-bearing.
- **Seed data in the application's boot path.** Seeding from `main()` couples data to code releases and runs on production by accident eventually. Migrations carry seeds in development; the application binary stays innocent.
- *`.env.example` drifting from `.env`.* The example file is part of the workflow contract; when a variable is added, the example changes in the same commit (Session 9's configuration reference makes this checkable).

### Session summary


> ***Key points.***
>
> 
> The base Compose file stays the production-shaped truth; overrides express development deltas (a published database port, watch-and-rebuild); profiles carry optional purposes (the test suite); migrations carry seed data. The bar is one command from clone to a working, seeded system — and a README whose commands are the whole truth. Next: what flows **into** the running stack — configuration, supplied per environment.
> 


### Recommended videos

- **Docker Compose Explained: Run Multi-Container Apps With One File** — CodeFlow Daily, about 13 min. The `.env` handling at 7:46 and volumes at 6:32 are this session's supporting mechanics. https://www.youtube.com/watch?v=pcTAWDbXMY0
