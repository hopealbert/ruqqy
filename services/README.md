# Ruqqi Academy — Go services (Phase 0)

Monorepo layout for the backend rebuild (see `../docs/REBUILD-BACKEND-PLAN.md`).

## Layout

```
go.work                  # Go workspace: shared + all seven modules
shared/                  # shared module — stdlib only, no Gin, no services
  apierr/                # {"data": ...} / {"error": {...}} envelope + error codes
  logging/               # structured JSON slog logger, request-id helpers
  config/                # env loader (Get with default, MustGet)
  auth/                  # HS256 JWT verify, bearer parsing, test principal
services/
  gateway/               # Gin — routing, JWT verify, rate limit, CORS, request-id
  identity/              # :8081 — users, auth, grants (skeleton)
  catalogue/             # :8082 — programmes, courses, lessons (skeleton)
  learning/              # :8083 — enrolments, progress, scores (skeleton)
  commerce/              # :8084 — orders, discounts, pricing (skeleton)
  content/               # :8085 — blog, pathways, pages, waitlist (skeleton)
  platform/              # :8086 — settings, activity, events (skeleton)
```

Module paths are `github.com/hopealbert/ruqqiacademy/<path>`, e.g.
`github.com/hopealbert/ruqqiacademy/shared` and
`github.com/hopealbert/ruqqiacademy/services/gateway`. Each service
`go.mod` carries a `replace` for `shared` so it also builds standalone
outside the workspace.

## Run the gateway locally

```sh
export GOTMPDIR=$HOME/workspace/tmp-go GOCACHE=$HOME/workspace/tmp-go/cache
export GOMODCACHE=$HOME/go/pkg/mod
export PATH=$HOME/workspace/tools/go/bin:$PATH

go build ./...            # from the repo root, builds the whole workspace
go vet ./...
gofmt -l shared services  # must print nothing

# Gateway alone (services not built yet: proxied routes answer 501).
go run ./services/gateway
curl localhost:8080/healthz
# {"data":{"status":"ok","service":"gateway"}}

# A single service skeleton:
PORT=8081 go run ./services/identity
curl localhost:8081/health   # {"data":{"status":"ok","service":"identity"}}
curl localhost:8081/ready    # 503 until a database exists
```

## Configuration (gateway)

| Var | Default | Notes |
| --- | --- | --- |
| `PORT` | `8080` | Gateway listen port |
| `JWT_SECRET` | — (unset) | When set, Bearer tokens must be valid HS256 JWTs. When unset, only `Authorization: Bearer test` is accepted (test principal, sub `test-user`); anything else gets 401. Dev only — never unset in production. |
| `CORS_ORIGIN` | `http://localhost:3000` | Allowed origin, credentials allowed |
| `UPSTREAM_IDENTITY` … `UPSTREAM_PLATFORM` | `http://localhost:8081` … `8086` | Per-service upstream base URLs |

Service skeletons read `PORT` only (defaults 8081–8086 in service order
identity, catalogue, learning, commerce, content, platform).

## Provisional choices (Phase 0)

- **Rate limiting is in-memory** (token bucket per key, in the gateway
  process): public routes 600/min/IP, authenticated routes 300/min/user,
  auth endpoints 5/min/IP with burst 10. This is correct only with a
  single gateway replica — see `REBUILD-BACKEND-PLAN.md` decision 5.
  Move to Redis when a second gateway replica is needed.
- **Test-token auth when `JWT_SECRET` is unset** (see table above).
  Real JWT verification is HS256 via `shared/auth`; the full auth
  workflow (signup, refresh rotation, Google OAuth) lands with the
  identity service in Phase 1.
- **Unreachable upstreams answer 501 `NOT_IMPLEMENTED`** with the
  standard error envelope. The gateway never leaks dial errors.
- **`/ready` answers 503** on every service skeleton until a database
  connection exists (Phase 1+). No service touches any database in
  Phase 0.
