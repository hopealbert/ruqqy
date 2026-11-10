## Session 4 — Multi-Stage Builds and Layer Caching

**Session 4 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can separate the build environment from the runtime image with a multi-stage build, and make rebuilds fast through deliberate layer ordering and BuildKit cache mounts — with timings to prove it.

### Theory: only artefacts cross stages

Session 2's image shipped the compiler because the build and the runtime shared one filesystem. A **multi-stage** Dockerfile gives each phase its own `FROM`, its own filesystem — and allows exactly one kind of transfer between them: an explicit `COPY --from=<stage>` of named artefacts. Nothing else crosses. Not the source, not the module cache, not the toolchain, not the shell history of the build. This is the direct refutation of misconception 5: a multi-stage build does not "copy the source into the final image"; the source **cannot** reach the final image unless you write a line that carries it, and you will not.

The pattern this course standardises on:

- **Build stage** — the pinned `golang` image. Downloads modules, compiles, stamps the version, and leaves its outputs in `/out`.
- **Runtime stage** — `gcr.io/distroless/static-debian12:nonroot` (Session 3's reasoning). Copies the binaries in, declares the user, the port, the healthcheck, and the entrypoint. Total contents: two binaries plus the base's support files.

#### Layer caching: invalidation flows downhill

The builder caches each layer by the inputs that produced it. The rule that governs everything: **if a layer's inputs change, that layer and every layer after it rebuild; layers before it are reused.** A `COPY` layer's inputs are the files copied — change any one of them and the cache misses.

This single rule dictates Dockerfile layout. Source files change on every commit; `go.mod` and `go.sum` change rarely. So the naive order — copy everything, then `go mod download`, then build — throws away the expensive module-download layer every time a `.go` file changes. The deliberate order copies **only the manifests first**, downloads modules into a cacheable layer, and copies the source afterwards. Your one-line fix in a handler now rebuilds exactly what it should: the compile layer, nothing upstream of it.

**BuildKit cache mounts** extend the idea below the layer level. `--mount=type=cache,target=/go/pkg/mod` (and the Go build cache at `/root/.cache/go-build`) persists those directories **between builds** without baking them into any layer — they are builder-side storage, mounted for the duration of the `RUN`. Even when the layer cache misses (a dependency bump, a clean CI machine with a warm cache service), the compiler reuses previously downloaded modules and previously compiled packages. In CI, Session 15 wires the same mounts to the `type=gha` cache so the warmth survives ephemeral runners.

**Reproducibility** is the third leg: `-trimpath` strips your local directory layout from the binary, the toolchain is pinned by the base image tag, and the version is injected explicitly. Same inputs, same image digest — the property Session 11's promotion discipline depends on.

### Worked example: the production Dockerfile

This is the course's standard Dockerfile — the one Compose builds in Session 7 and CI publishes in Session 15:

```dockerfile
# syntax=docker/dockerfile:1

# ---------- Build stage: the toolchain lives and dies here ----------
FROM golang:1.27.3-bookworm AS build
WORKDIR /src

# Dependency manifests first: this layer is cached until they change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# CGO_ENABLED=0 is the whole ballgame: a fully static binary that can
# run on an empty base image. -trimpath removes local paths; -s -w
# strips the symbol table and debug info.
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags "-s -w -X main.buildVersion=${VERSION}" \
      -o /out/ordersvc .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags "-s -w" \
      -o /out/healthprobe ./cmd/healthprobe

# ---------- Runtime stage: almost nothing ----------
# distroless/static already carries CA certificates and tzdata, and
# provides the nonroot user (uid 65534) — the two things scratch lacks.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ordersvc /ordersvc
COPY --from=build /out/healthprobe /healthprobe

EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/healthprobe", "http://127.0.0.1:8080/healthz"]
ENTRYPOINT ["/ordersvc"]
```

Notes the comments do not repeat. The `ARG VERSION` is declared **after** the manifest copy on purpose: changing the version argument invalidates only the compile layers, never the download layer — argument placement is cache placement. The second binary, `healthprobe`, is Session 5's subject (a scratch-and-distroless image has no `curl` or shell for a conventional healthcheck; the probe is a tiny Go program built for exactly that job). `VERSION` flows from the Makefile (Session 18) or CI (Session 15) — one stamping mechanism, three consumers: the tag, the binary, and the `/version` endpoint.

**Verification status of this listing (honesty note, applying course-wide):** the Dockerfile is written for your machine — the pack's build sandbox has no Docker, so the build itself is a learner-machine step. Everything the Dockerfile would ship, however, was built and run during production: the two static binaries compile with exactly these flags, report their stamped version (`{"version":"v1.4.2"}` from a live run), and serve the Capstone API against real PostgreSQL and Redis. The artefact side is proven; the image assembly is yours to run in the lab.

### Deepening: the binary testifies — embedded build information

A Go binary carries its own provenance. `go version -m` reads the build information the toolchain embeds: the compiler version, the module and every dependency **with content hashes**, and the build settings. Real output for the pack's static ordersvc build (executed during production; hashes abbreviated in print only):

```text
ordersvc-static: go1.27.3
	path	codecheck/ordersvc
	mod	codecheck/ordersvc	(devel)
	dep	github.com/jackc/pgx/v5	v5.12.0	h1:hWwax8YiGT0YiN50U1oIDn5kgR7KC2tG3rmavwpPkxY=
	dep	github.com/redis/go-redis/v9	v9.23.0	h1:/TTVdJa8BRNsybwwGGnmiYktHNlUXtbOQxlWpHBPL3s=
	...
	build	-trimpath=true
	build	CGO_ENABLED=0
	build	GOARCH=amd64
	build	GOOS=linux
```

Read what this gives operations. A binary found running **anywhere** — a server, a container, a colleague's laptop — can be interrogated: which compiler, which dependencies at which exact versions, static or not (`CGO_ENABLED` is printed), trimmed or not. When a vulnerability is announced in a dependency, `go version -m` on the deployed binary answers "are we exposed?" without a rebuild or a repository hunt — Session 5's scanning has a binary-level counterpart. It also disciplines reproducibility claims: two builds with identical `go version -m` output and identical source are the same program in every way that matters, and the settings lines (`-trimpath=true`, `CGO_ENABLED=0`) are checkable rather than asserted. Session 11's digest remains the artefact's identity — but when a digest is all you have and the artefact is a bare binary on a VPS (Session 16's layout), this embedded testimony is how the binary corroborates its own record.

### Guided lab: convert, then measure

(Learner-machine; core lab 4.)

+ Convert your service's Dockerfile to the two-stage form above. Build cold (`docker build --no-cache`) and record the time and final image size.
+ Touch one line in one source file. Rebuild and record again; read the build output and note which layers reported `CACHED`.
+ Reorder deliberately wrongly — `COPY . .` before the module download, as in v1 — and repeat the one-line-change rebuild. Compare. Restore the correct order.
+ Verify the final image's poverty: `docker history`, and attempt `docker run --rm --entrypoint /bin/sh yourimage` — there is no shell to find. List (from the Dockerfile, not the image) every file the runtime stage contains.


> ***Guided lab.***
>
> 
> recorded cold and warm timings for both orderings, a final image within a few megabytes of the distroless base plus your binary, and a runtime stage whose complete file list you can recite. The deliverable is the Dockerfile plus the timing table — numbers, not impressions.
> 


### Practice exercises

+ **(Core)** Core lab 4's deliverables: production multi-stage Dockerfile with cache mounts, plus cold/warm timings for correct and incorrect instruction ordering.
+ **(Core)** Cache reasoning: starting from the worked example, state precisely which layers rebuild when (a) only `main.go` changes; (b) a new dependency is added to `go.mod`; (c) only `VERSION` changes; (d) only a README changes. One of the four should rebuild **nothing** that matters — which, and what makes it so?
+ **(Core)** A teammate proposes merging the two compile `RUN`s (ordersvc and healthprobe) into one to "save a layer". Explain when they would be right and when the split build wins, in terms of the invalidation rule.
+ **(Stretch)** Stretch exercise 3 (outline): measure a UPX-compressed variant of the binary — size, startup time, memory behaviour — and write the argument for or against adopting it for the Capstone image. Measurement first, opinion second.

### Common errors and pitfalls

- **Copying the source before the manifests.** The single most common Dockerfile performance bug in Go projects; it converts every keystroke into a full module download. Manifests, download, source — in that order, always.
- **Assuming cache mounts put files in the image.** They do not; a cache mount is invisible in the final layers. If a build works only because a cache mount smuggled a file in, it will fail on a cold builder — which is why the lab measures a `--no-cache` build too.
- *Forgetting that `.dockerignore` is part of the build's inputs.* Adding a huge directory to the context (or un-ignoring one) changes `COPY . .` layers and busts caches in ways that look mysterious until you diff the context.
- **Pinning the runtime stage loosely** (`FROM distroless/static` with no variant or version discipline). The runtime base deserves the same rigour as the toolchain; Session 5 adds digest pinning and scanning on top.

### Session summary


> ***Key points.***
>
> 
> Multi-stage builds separate making the artefact from running it; only named artefacts cross. Layer caching rewards one discipline: order instructions from least to most volatile, manifests before source, and let BuildKit cache mounts keep the module and build caches warm across builds. The result is the course's standard image — small, static, non-root, and reproducible. Session 5 audits it like an adversary would.
> 


### Recommended videos

- **Multi-Stage Docker Builds: Smaller, More Secure Images (step by step)** — jacar.es (Javier Cañete), about 3 min. The single-stage vs multi-stage comparison, shown on a Go service. https://www.youtube.com/watch?v=qm_uDi638sU
- **Docker Tutorial for Beginners: Images, Containers and Volumes Explained** — CodeFlow Daily, about 11 min. The layers-and-caching segment at 3:23 is this session's mental model in motion. https://www.youtube.com/watch?v=bgjw_UWfTws
