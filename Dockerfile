# syntax=docker/dockerfile:1
#
# Production image for the Ruqqy platform (Next.js + Prisma).
# Used by Coolify (and any Docker host). Multi-stage: the runtime image
# carries only the standalone server bundle, static assets, the content
# files, and the Prisma CLI pieces the entrypoint needs to apply
# migrations and (optionally) run the seed.

# ---- Dependencies -----------------------------------------------------------
FROM node:24-bookworm-slim AS deps
WORKDIR /app
RUN apt-get update \
  && apt-get install -y --no-install-recommends openssl ca-certificates \
  && rm -rf /var/lib/apt/lists/*
COPY package.json package-lock.json ./
COPY prisma ./prisma
RUN npm ci

# ---- Build ------------------------------------------------------------------
FROM node:24-bookworm-slim AS builder
WORKDIR /app
RUN apt-get update \
  && apt-get install -y --no-install-recommends openssl ca-certificates \
  && rm -rf /var/lib/apt/lists/*
COPY --from=deps /app/node_modules ./node_modules
COPY . .
ENV NEXT_TELEMETRY_DISABLED=1
# The Meta pixel ID is read at build time. In Coolify, set it as a build-time
# environment variable (or a docker-compose build arg); a redeploy is needed
# to change it, exactly as on Vercel.
ARG NEXT_PUBLIC_META_PIXEL_ID
ENV NEXT_PUBLIC_META_PIXEL_ID=$NEXT_PUBLIC_META_PIXEL_ID
# The public gateway URL is baked into the browser bundle at build time
# (gatewayUrl() prefers it over GATEWAY_URL). Set by the AWS deploy
# (deploy/aws/docker-compose.yml build args, README §5); when absent,
# browser-side calls resolve through the server-side GATEWAY_URL.
ARG NEXT_PUBLIC_GATEWAY_URL
ENV NEXT_PUBLIC_GATEWAY_URL=$NEXT_PUBLIC_GATEWAY_URL
ARG DATABASE_URL
# Build-time database URL: `next build` runs generateStaticParams,
# which queries the legacy database through Prisma. Passed as a build
# arg by the AWS deploy (deploy/aws/docker-compose.yml); when absent,
# the build behaves exactly as before.
RUN DATABASE_URL="${DATABASE_URL}" npm run build

# ---- Runtime ----------------------------------------------------------------
FROM node:24-bookworm-slim AS runner
WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3000 \
    HOSTNAME=0.0.0.0
RUN apt-get update \
  && apt-get install -y --no-install-recommends openssl ca-certificates \
  && rm -rf /var/lib/apt/lists/* \
  && groupadd -g 1001 nodejs \
  && useradd -u 1001 -g nodejs -m nextjs

# Standalone server bundle (includes the traced runtime node_modules and the
# generated Prisma client).
COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static
COPY --from=builder /app/public ./public
# Content files: programme documents are read from disk at runtime, and the
# seed imports the catalogue from here.
COPY --from=builder /app/content ./content
# Catalogue metadata the seed reads alongside the content files.
COPY --from=builder /app/src/data ./src/data
# Prisma schema, migrations and seed script.
COPY --from=builder /app/prisma ./prisma
# The full dependency tree. The app itself runs from the traced standalone
# bundle above; the complete node_modules is here so the Prisma CLI (whose
# own dependency tree is wide) can run `migrate deploy` in the entrypoint
# and an operator can run the seed inside the container — see
# README-DEPLOY.md. Reliability is worth the larger image on a VPS.
COPY --from=builder /app/node_modules ./node_modules

COPY docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod +x docker-entrypoint.sh && chown -R nextjs:nodejs /app
USER nextjs
EXPOSE 3000
ENTRYPOINT ["./docker-entrypoint.sh"]
CMD ["node", "server.js"]
