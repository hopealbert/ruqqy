## Session 7 — Docker Compose: The Full Local Stack

**Session 7 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can model the Capstone's topology as a Compose stack whose startup is gated on **readiness**, not merely on process start — and prove that a cold `docker compose up` yields a working order placement.

### Theory: infrastructure as a declared file

Everything you did by hand in Session 6 — create a network, start PostgreSQL with a volume, start the API configured by service name — Compose does from a declarative YAML file: services, networks, named volumes, each named and versioned in git. The operational gain is not convenience; it is that the **topology becomes reviewable**. A `docker run` command lives in a shell history. A Compose file lives in a pull request.

Three ideas carry the session.

**Services are long-lived or one-shot.** Most services run servers. One — `migrate`, below — runs a job to completion and exits. Compose models both, and the distinction drives the dependency conditions.

*`depends_on` orders starts, not readiness.* This is misconception 6, the most expensive misunderstanding in the Compose world. `depends_on` guarantees the database container has **started** before the API container starts. A PostgreSQL process that has started is not yet accepting connections — it may be initialising a fresh data directory, replaying recovery, or still binding its socket. An API that connects immediately crashes, restarts, and (if you are lucky) eventually wins the race. The fix is to gate on the dependency's **healthcheck**: define the check that means "ready" (`pg_isready` for PostgreSQL, `redis-cli ping` for Redis), and depend with `condition: service_healthy`. For the one-shot migration job, the condition is `service_completed_successfully` — the API must not start until migrations have **finished**, successfully.

**Healthchecks are the same signal everywhere.** The `healthcheck` block below runs inside the service's own container (PostgreSQL's image ships `pg_isready`; Redis's ships its CLI — your distroless API image ships the Session 5 probe, though here Compose can also watch the API's own Docker health status from Session 4's `HEALTHCHECK`). Readiness gating, deploy gates (Session 18), and Kubernetes probes (Sessions 20–21) are one idea at three altitudes.

### Worked example: the Capstone stack

The pack's reference stack: the order API, PostgreSQL 17, Redis 8, and the migration job. (YAML syntax-verified during pack production; the run itself is your lab.)

```yaml
name: ordershop

services:
  db:
    image: postgres:17
    environment:
      POSTGRES_USER: orders
      POSTGRES_DB: orders
      # The postgres image reads the password from this file —
      # the secret never appears in the Compose file or the image.
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets:
      - db_password
    volumes:
      - db-data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U orders -d orders"]
      interval: 5s
      timeout: 3s
      retries: 10
    networks: [backend]

  redis:
    image: redis:8
    command: ["redis-server", "--appendonly", "yes"]
    volumes:
      - redis-data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 10
    networks: [backend]

  # One-shot job: runs the migrations to completion, then exits.
  # The API waits for service_completed_successfully, not just start.
  migrate:
    image: migrate/migrate:v4.18.3
    volumes:
      - ./migrations:/migrations:ro
    environment:
      # Assembled from the developer's untracked .env for local use;
      # in the deploy pipeline the URL is built from the secret store.
      DATABASE_URL: ${DATABASE_URL:?set DATABASE_URL in .env}
    command: ["-path", "/migrations", "-database", "${DATABASE_URL}", "up"]
    depends_on:
      db:
        condition: service_healthy
    networks: [backend]

  api:
    build:
      context: .
      dockerfile: Dockerfile
      args:
        VERSION: ${VERSION:-dev}
    image: ghcr.io/example/ordersvc:${VERSION:-dev}
    environment:
      ADDR: ":8080"
      APP_ENV: ${APP_ENV:-dev}
      REDIS_ADDR: redis:6379
      # The application reads its database URL from this file
      # (DATABASE_URL_FILE support, Session 10).
      DATABASE_URL_FILE: /run/secrets/db_url
    secrets:
      - db_url
    ports:
      - "8080:8080"
    depends_on:
      db:
        condition: service_healthy
      redis:
        condition: service_healthy
      migrate:
        condition: service_completed_successfully
    networks: [backend, frontend]

networks:
  backend:
  frontend:

volumes:
  db-data:
  redis-data:

secrets:
  db_password:
    file: ./secrets/db_password.txt
  db_url:
    file: ./secrets/db_url.txt
```

Read the topology off the file: only the API publishes a port and sits on the `frontend` network; the database and Redis live on `backend` alone, reachable by service name from the API and the migration job, unreachable from your host (Session 8's override relaxes that for development, deliberately). Secrets arrive as **files** mounted at `/run/secrets/...` — the `POSTGRES_PASSWORD_FILE` and `DATABASE_URL_FILE` conventions are Session 10's subject arriving early, by design: the stack never carries a literal credential. The two interpolated values (`DATABASE_URL` for the migration job, `VERSION`, `APP_ENV`) come from an untracked `.env` beside the file — and `${DATABASE_URL:?...}` makes Compose **refuse to start** rather than start with an empty database URL. Fail-fast, at every layer of this course.

The migration files themselves (GO201's `golang-migrate` format) define the `orders` table the API serves — executed against a real PostgreSQL during pack production, up and down:

```sql
-- 000001_create_orders.up.sql
CREATE TABLE orders (
    id          bigserial PRIMARY KEY,
    customer    text        NOT NULL,
    item        text        NOT NULL,
    qty         int         NOT NULL CHECK (qty > 0),
    total_cents int         NOT NULL CHECK (total_cents >= 0),
    created_at  timestamptz NOT NULL DEFAULT now()
);
```

### Deepening: interpolation, project names, and the merged truth

Three Compose mechanics the lab leans on without naming. **Interpolation:** Compose substitutes `${VAR}` from the shell environment and the project's `.env` file before parsing; the `${VAR:?message}` form makes a missing variable a hard error with your message attached (the migrate service uses it), `${VAR:-default}` supplies a fallback (the `VERSION` and `APP_ENV` lines), and `${VAR:?}` is the difference between "configuration was supplied" and "configuration was empty" — an empty `DATABASE_URL` would otherwise sail through parsing and fail inside the migration tool with a worse message. Prefer `:?` for anything the stack cannot honestly default.

**Project naming:** the top-level `name: ordershop` fixes the project name, which prefixes the networks and volumes Compose creates (`ordershop_backend`, `ordershop_db-data`). Without it, the directory name decides — and two checkouts of the same repository in different directories become different projects with different volumes, a classic "my data disappeared" that is really "my data is in the other project's volume". Session 11's two-environment lab depends on the name being deliberate: distinct projects, `ordershop-staging` and `ordershop-prod`, are created by overriding the name per project — same file, isolated state.

**The merged truth:** `docker compose config` prints the file as Compose actually sees it — interpolated, overridden, normalised. When behaviour surprises you, stop reading your YAML and read its output: it is the difference between the configuration you wrote and the configuration you have, and it settles arguments with `depends_on` forms and port merges (Session 8) in one command.

### Guided lab: cold start, proven

(Learner-machine; core lab 7.)

+ Assemble the stack for **your** Capstone: `compose.yaml`, `migrations/`, `secrets/` (development-only values, in untracked files your `.gitignore` already covers), and a `.env` for interpolation.
+ From a clean state (`docker compose down -v` — feel the danger of that `-v`; Session 12 returns to it), run `docker compose up --build` and watch the **order**: database starting → healthy → migrations running → completed → API starting. `docker compose ps` during the first seconds tells the story.
+ Prove the system, not the containers: place an order through the published port, fetch it back twice (the API's teaching build reports `"source":"db"` then `"source":"cache"` — the Redis layer, visible end-to-end).
+ Remove the healthcheck conditions (plain `depends_on`) and cold-start five times. Record how often the API crash-loops before winning the race. Restore the conditions. You have now measured misconception 6 instead of nodding at it.


> ***Guided lab.***
>
> 
> a cold `docker compose up` from a clean checkout produces a working order placement with zero manual steps and zero crash-loops, and your notes contain the failure rate of the ungated variant. "It started eventually" is not the bar; "it starts deterministically" is.
> 


### Practice exercises

+ **(Core)** Core lab 7: the Capstone `compose.yaml` (development form) with health-gated startup, demonstrated cold.
+ **(Core)** Draw the dependency graph of the stack (four services, three condition types across the edges) and state, for each edge, the precise event that satisfies it.
+ **(Core)** Your API's `/healthz` pings the database and Redis. Explain why the **API** is nevertheless not given a healthcheck-gated dependent in this stack — who consumes the API's health here, and who consumes it in Sessions 18 and 20?
+ **(Stretch)** Add the GO204 worker component to the stack in its existing form. Decide its dependency conditions (does it need migrations completed? Redis healthy? Both?) and defend each edge in two sentences.

### Common errors and pitfalls

- *Long-form vs short-form `depends_on`.* The list form (`depends_on: [db]`) carries no condition. The gate only exists in the mapping form with `condition:` spelled out — the difference is invisible in `docker compose config` output unless you look for it.
- **Healthchecks that check the wrong thing.** `pg_isready` against the wrong user/database, or a Redis `ping` before the server has loaded its dataset, reports readiness you do not have. Test the gate by breaking the dependency, not by reading the YAML.
- **Publishing the database port in the base file** "for debugging". That is what override files are for (Session 8). The base file is the production-shaped truth.
- *Secrets as plain `environment:` values in a committed Compose file.* The stack above carries file references and one interpolated URL from an untracked `.env` — copy that pattern exactly. Session 10 audits what happens when teams do not.

### Session summary


> ***Key points.***
>
> 
> Compose turns a hand-run topology into a reviewed file. Its central subtlety is readiness: `depends_on` orders starts; healthchecks with `condition: service_healthy` and one-shot jobs with `service_completed_successfully` gate them. Secrets enter as files, credentials never appear as literals, and a cold start must be deterministic — measured, not hoped. Session 8 turns this stack into a one-command developer workflow.
> 


### Recommended videos

- **Docker Compose Explained: Run Multi-Container Apps With One File** — CodeFlow Daily, about 13 min. `depends_on` and health checks at 10:11 — this session's readiness gating, shown on a web + PostgreSQL + Redis stack like ours. https://www.youtube.com/watch?v=pcTAWDbXMY0
- **Docker Healthchecks and Restart Policies (step by step)** — jacar.es (Javier Cañete), about 3 min; the Compose healthcheck segment is the YAML you just wrote, animated. https://www.youtube.com/watch?v=lqutLTaUUuE
