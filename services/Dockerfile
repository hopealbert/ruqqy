# syntax=docker/dockerfile:1
#
# Ruqqi Academy Go services — one image per service, selected by build arg.
#   docker build -f services/Dockerfile --build-arg SERVICE=gateway -t ruqqi-gateway .
#   docker build -f services/Dockerfile --build-arg SERVICE=identity --build-arg PORT=8081 -t ruqqi-identity .
# Valid SERVICE values: gateway, identity, catalogue, learning, commerce,
# content, platform. The build context must be the repository root so that
# go.work, shared/ and services/ are all visible.
#
# Runtime base: gcr.io/distroless/static-debian12:nonroot — a minimal
# static image with no shell, run as the nonroot user. The binary is
# statically linked (CGO_ENABLED=0), so it needs nothing else at runtime.

ARG SERVICE=gateway
ARG PORT=8080

# ---- Build ----------------------------------------------------------------
FROM golang:1.27.3-bookworm AS builder
ARG SERVICE
WORKDIR /src
# Copy the whole workspace: go.work lists all eight modules, and the go
# command errors if a `use` directory is missing, so a single-service
# copy does not build. go.work.sum is required for checksum verification
# in workspace mode. (Coordinator fix, Phase 0 verification.)
COPY go.work go.work.sum ./
COPY shared/ ./shared/
COPY services/ ./services/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/app ./services/${SERVICE}

# ---- Runtime --------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot
ARG PORT
ENV PORT=${PORT}
EXPOSE ${PORT}
COPY --from=builder /out/app /app
USER nonroot
ENTRYPOINT ["/app"]
