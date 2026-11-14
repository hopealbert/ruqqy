# Channel Pulse — build plan (DRAFT, unapproved)

> Status: draft prepared 2026-11-14 ~17:20 UTC, revised ~17:37 UTC with the
> YouTube API facts verified (quota buckets, scopes, Analytics metrics)
> and the data model, API contract, frontend and Google Cloud checklist
> filled in. Nothing built, no code changed, no Google Cloud project
> created. Agreed scope only — see §1.

## 1. What the user asked for (agreed scope)

- 2026-11-14 16:27 (user): connect to their YouTube channel; YouTube's new
  "Research" tab shows videos in their niche blowing up; they want every video
  they make in line with what's working; "you give it the right name"; plus a
  tool to check the health of their channel.
- 2026-11-14 16:29 (user): a tool **on Ruqqy** where a user connects their
  YouTube channel(s) — plural, more than one per user. It analyses what's
  working in the niche, finds what closely or exactly mirrors their niche, and
  pulls **up to 5** very close to their content type. Plus the channel-health view.
- 2026-11-14 16:33 (user): **cache the results** so the tool does not hit the
  YouTube API on every call; **new channels less than 6 months old are
  prioritised** in the ranking.
- Working name (delegated by the user, given by Muse 16:27): **Channel Pulse**.
- The user's own channel is Human Empire (documentary channel, per the project
  script). The seed niche is derived from that channel's own videos.
- Reading of "up to 5": up to 5 matching **videos**. If the user meant 5
  channels, that is a one-line correction — flag it at approval time.

## 2. Honest limits (state these when scoping the build, do not hide them)

- **YouTube Studio's Research tab has NO public API.** Channel Pulse rebuilds
  the same job from public data: YouTube Data API v3 (search + video/channel
  stats) for breakout detection, YouTube Analytics API for channel health.
- **"Watched by my viewers" cannot be replicated.** Research's most useful
  filter is drawn from the connected channel's viewers' private watch history,
  which only YouTube holds. Channel Pulse matches on public signals instead:
  title/description/tag similarity to the user's own videos, outlier
  performance, and velocity. Say this plainly in the tool ("matched on public
  signals — not your viewers' watch history").
- **No search-volume number exists in any public API.** vidIQ-style search
  volume comes from their own user data. Channel Pulse ranks by relative
  performance, not by an absolute search-volume figure.
- **Quota is the real cost, not money.** The Data API is $0; there is no paid
  tier. Since 1 June 2026 the default quota is THREE separate buckets per
  Google Cloud project, reset at midnight Pacific Time (08:00 UTC in
  winter): **100 `search.list` calls/day** (its own bucket), **100
  `videos.insert` calls/day** (its own bucket), and **10,000 units/day for
  all other methods** (`videos.list`, `channels.list`,
  `playlistItems.list` = 1 unit per call, batched up to 50 IDs per call).
  Older guides say a search "costs 100 units out of the shared 10,000" —
  that was true before June 2026; the binding number is the same either
  way (~100 searches a day across ALL users), but the plan's budget in §6
  uses the current bucket model. More quota needs a Google compliance-audit
  request (2–4 weeks, not guaranteed). This is why the user's cache rule
  is load-bearing, not a nice-to-have.
- **The Analytics API is a second quota surface.** Each `reports.query`
  costs 1 unit of the project's quota (treat it as drawing from the same
  project pool in the conservative case — sources differ on whether it is
  shared or separate; verify on the Cloud Console Quotas page at setup).
  A health load is ~2–4 queries, so it is negligible either way.
  Analytics data is also **48–72 hours behind** (processing delay) — the
  health view never shows today. CTR is available as the `impressionsCtr`
  metric; retention is a separate Analytics report type and is v1-optional.
- **Connecting a channel needs Google OAuth with YouTube scopes**, on top of
  the Google sign-in Ruqqy already has. Scopes needed:
  `https://www.googleapis.com/auth/youtube.readonly` (view your YouTube
  account) and `https://www.googleapis.com/auth/yt-analytics.readonly`
  (view Analytics reports). Both are **sensitive scopes**: Google
  verification is needed before general users can connect. While the app is
  in Testing mode, only up to 100 listed test users can connect and their
  grants **expire after 7 days**, so the owner's token needs weekly
  re-consent until verification passes. **Both scopes are required together
  for Analytics calls** — `reports.query` fails with only
  `yt-analytics.readonly`. Service accounts do NOT work for YouTube APIs
  (except content owners); per-user OAuth is the only route. Adding scopes
  changes the OAuth consent screen; the user's own channel can be connected
  first while verification runs.

## 3. Where it lives (fits the existing architecture, no new service for v1)

- **Platform service** (`services/platform/`) owns Channel Pulse: it already
  owns settings, the activity log and event fan-out, and holds runtime config
  in its settings table (same pattern as the `meta_pixels` list). It also
  already makes outbound HTTP calls (Meta CAPI in `capi.go`, Resend in
  `email.go`) — the YouTube client follows the same pattern (short timeout,
  never log a token or a response body containing one).
- **Identity service** (`services/identity/`) owns the OAuth link: it already
  has Google OAuth (env-gated `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET`,
  scope `openid email profile`, callback in `google.go`) and an
  `oauth_accounts` table (`user_id, provider, provider_account_id,
  access_token, refresh_token, expires_at`). Channel Pulse reuses that
  client and adds a second link flow requesting the YouTube scopes, storing
  tokens under provider `google-youtube` (separate row, so sign-in tokens
  are untouched). The OAuth callback lands on identity, which exchanges the
  code, stores the tokens, and redirects to the frontend page.
- **Token storage — decided, not deferred.** The existing Google sign-in
  tokens sit in `oauth_accounts` in plaintext. YouTube tokens are NOT stored
  that way: they grant channel data + Analytics access, so they are stored
  encrypted with **AES-256-GCM** (nonce prepended to the ciphertext,
  stored raw in new `BYTEA` columns `access_token_enc` /
  `refresh_token_enc`, added by an identity migration; the plaintext
  columns stay NULL for `google-youtube` rows). The key is a 32-byte random
  value generated on the box by `deploy.sh` into `.env` as
  `YOUTUBE_TOKEN_KEY` (same pattern as `JWT_SECRET` — generated on the
  server, never committed, never printed). Only the identity service holds
  the key and decrypts. **The platform service never sees a raw token:**
  it fetches a usable access token from identity over an internal endpoint
  (`GET /internal/youtube-token?user_id=…`, `INTERNAL_SERVICE_TOKEN`
  bearer, same pattern as identity loading `enrolled[]` from learning);
  identity refreshes the token first if it is expired, and the token never
  transits the gateway and is never logged. Disconnect deletes the row and
  also calls Google's revoke endpoint.
- **Gateway** (`services/gateway/routes.go`): add a user-authed group inside
  the existing platform group —
  `pulse := platform.Group("/channel-pulse", requireAuth, authed)` — the
  same middleware pair as the learning group and `POST /platform/events`
  (`requireAuth` + the per-user rate limit). No admin routes: admins do not
  see other users' tokens or runs. The channel-pulse settings keys
  (`channel_pulse_*`, §5) are admin-managed through the existing
  `PUT /admin/settings` closed key set (add the keys there).
- **Frontend**: one page, `/tools/channel-pulse` (new route dir
  `src/app/tools/channel-pulse/page.tsx`), linked from the dashboard, with
  BFF routes in `src/app/api/` that call the gateway server-side (the
  `gatewayFetch` pattern used by `src/app/api/me/route.ts`). Sections:
  connected channel(s), last research run + its age, the top 5, and the
  health panel. A "Refresh research" button forces a new run (subject to
  the per-user limit in §6). See §9 for the full frontend contract.

## 4. How the top 5 are found (open algorithms, Go-native)

No single "niche algorithm" exists; the parts are published and standard.

1. **Seed the niche from the user's own channel.** Take the connected
   channel's 20 most recent videos (from its uploads playlist —
   `channels.list` gives `contentDetails.relatedPlaylists.uploads`, then
   `playlistItems.list`, 1 unit per call) and build the niche profile from
   their titles + descriptions + tags. Extract the top TF-IDF terms as the
   seed keywords (up to 5 query phrases per run).
2. **Candidate search.** `search.list` on the seed queries (one call per
   query, from the 100-call/day bucket): `type=video`, `order=date`,
   `publishedAfter` = now − 90 days, `maxResults=25`. Search returns only
   snippets (no statistics) — fetch candidates' stats with batched
   `videos.list` (1 unit per call, up to 50 IDs per call) and their
   channels' ages/subscribers with batched `channels.list` (1 unit per
   call, up to 50 IDs). Dedupe by video ID across queries.
3. **Similarity — TF-IDF + cosine** (pure Go, no outside model). Compare each
   candidate's title/description/tags against the niche profile. Embeddings
   would be more accurate but are Python in practice; TF-IDF is the Go-native
   choice.
4. **Outlier score — views ÷ channel median.** For each candidate video:
   `outlier = views / median views of that channel's 20 most recent videos`
   (same uploads-playlist read as the seed, 1 unit per channel). This is the
   published definition (YouTube's own Research screenshots show multipliers
   of 4x–132x; the open-source reference in §11 defines it the same way). A
   video at 10x its channel's normal is blowing up even on a small channel.
   **Note on the earlier brief:** the research brief said "z-score". This
   plan uses views ÷ median instead, deliberately: it is the multiplier
   Research itself shows ("12×"), it is robust to skewed view counts (a
   single viral video does not drag the baseline the way a mean does), and
   it is legible to the user. A z-score variant is a documented
   alternative, not the default.
5. **Velocity — views per day since publish**, plus views-to-subscriber ratio
   (lets a small channel outrank a big one).
6. **Recency decay** — boost fades ~5% per day (published formula:
   rank by `zScore × recency boost`, floor 0.3×).
7. **New-channel boost (user's rule).** Channel age from
   `channels.list snippet.publishedAt`. Channels created < 6 months ago get a
   ranking boost. Proposed default: ×1.5 on the final score (tunable; confirm
   at approval — the user said "prioritise", not by how much).
8. **Final score (proposed defaults, tunable).** Raw components are on
   wildly different scales (similarity ∈ [0,1], outlier can be 100×), so
   each is normalised to [0,1] before weighting:
   - `sim` = cosine similarity, as-is.
   - `outlier_n = min(log2(max(outlier, 1)) / 5, 1)` — 2× → 0.2, 32× → 1.0.
   - `velocity_n = min(log10(viewsPerDay + 1) / 6, 1)` — 1,000 views/day → 0.5,
     1,000,000/day → 1.0.
   - `recency = max(0.95 ^ days_since_publish, 0.3)`.
   - `score = 0.35·sim + 0.30·outlier_n + 0.20·velocity_n + 0.15·recency`,
     then ×1.5 if the channel is < 6 months old (cap the displayed score
     at 1.5). Return the top 5 with the score broken down per item
     (similarity, outlier multiplier, velocity, recency, new-channel flag),
     so the user can see *why* each one ranked.
9. **Known approximation (v1).** The channel median is taken over the 20
   most recent videos regardless of format — Shorts and long-form are mixed
   in one median, because the API has no reliable Shorts/long-form flag
   (duration < 60s is only a rough proxy). Flag this in the tool's "how this
   works" line; a format split is a v1.1 refinement, not a v1 blocker.

## 5. Data model (platform DB `ruqqy_platform` + identity DB `ruqqy_identity`)

New golang-migrate migrations, following the existing numbered-file
pattern (`services/platform/migrations/000003_*.up.sql` /
`.down.sql`, `services/identity/migrations/000003_*.up.sql` /
`.down.sql`). UUIDv7 PKs, no cross-service FKs (same rules as
`docs/REBUILD-DATABASE-SCHEMA.md`).

### Identity — `oauth_accounts` (extend, do not replace)

```sql
ALTER TABLE oauth_accounts
  ADD COLUMN access_token_enc BYTEA,   -- AES-256-GCM, nonce prepended, for provider='google-youtube'
  ADD COLUMN refresh_token_enc BYTEA;  -- plaintext columns stay NULL for google-youtube rows
```

### Platform — `youtube_channels` (one row per connected channel)

```sql
CREATE TABLE youtube_channels (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id           UUID NOT NULL,              -- identity.users.id (NO FK)
  youtube_channel_id TEXT NOT NULL,             -- UC… (from channels.list mine=true)
  title           TEXT NOT NULL,
  handle          TEXT,                         -- @handle, from forHandle lookup
  thumbnail_url   TEXT,
  scopes          TEXT[] NOT NULL DEFAULT '{}', -- scopes granted at connect
  connected_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_used_at    TIMESTAMPTZ,
  UNIQUE (user_id, youtube_channel_id)
);
CREATE INDEX youtube_channels_user_idx ON youtube_channels (user_id);
```

### Platform — `channel_pulse_runs` (one cached run per user + channel)

```sql
CREATE TABLE channel_pulse_runs (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL,
  youtube_channel_id TEXT NOT NULL,             -- the connected channel the run is FOR
  seed_queries    TEXT[] NOT NULL,              -- the 5 queries this run used
  top5            JSONB NOT NULL,               -- the 5 results with per-item score breakdown
  candidate_count INT NOT NULL DEFAULT 0,       -- candidates scored (for the "how this works" line)
  searches_used   INT NOT NULL DEFAULT 0,       -- search-bucket calls this run spent
  units_used      INT NOT NULL DEFAULT 0,       -- 10,000-unit-bucket units this run spent
  run_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at      TIMESTAMPTZ NOT NULL,         -- run_at + TTL (default 24h, see §6)
  UNIQUE (user_id, youtube_channel_id)          -- one cached run per channel; a refresh replaces it
);
CREATE INDEX channel_pulse_runs_user_idx ON channel_pulse_runs (user_id, expires_at DESC);
```

### Platform — `channel_pulse_health` (one cached snapshot per channel)

```sql
CREATE TABLE channel_pulse_health (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL,
  youtube_channel_id TEXT NOT NULL,
  period_start    DATE NOT NULL,                -- 28-day window start
  period_end      DATE NOT NULL,                -- 28-day window end (data is 48–72h behind)
  current         JSONB NOT NULL,               -- {views, watch_minutes, subscribers_gained, avg_view_duration_s, impressions, impressions_ctr}
  previous        JSONB NOT NULL,               -- the prior 28 days, same shape
  top_videos      JSONB NOT NULL DEFAULT '[]',  -- top 5 by views in the window
  source          TEXT NOT NULL DEFAULT 'analytics', -- 'analytics' or 'public' (fallback, §8)
  fetched_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at      TIMESTAMPTZ NOT NULL,         -- fetched_at + 24h
  UNIQUE (user_id, youtube_channel_id)
);
```

### Platform — `channel_pulse_quota` (daily ledger, one row per date)

```sql
CREATE TABLE channel_pulse_quota (
  day            DATE PRIMARY KEY,              -- UTC date; resets at midnight Pacific (08:00 UTC winter)
  searches_used  INT NOT NULL DEFAULT 0,       -- out of the 100-call search bucket
  units_used     INT NOT NULL DEFAULT 0,       -- out of the 10,000-unit bucket
  runs           INT NOT NULL DEFAULT 0,
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
```
Every run writes its spend here in the same transaction as the cached
run (so the ledger can never drift from what was actually spent).

### Platform settings keys (add to the closed set in `PUT /admin/settings`)

- `channel_pulse_enabled` (bool, default true) — kill-switch for the tool.
- `channel_pulse_ttl_hours` (int, default 24) — cache TTL.
- `channel_pulse_refresh_limit_per_day` (int, default 1) — forced refreshes
  allowed per user per day.
- `channel_pulse_searches_per_run` (int, default 5) — seed queries per run.
- `channel_pulse_new_channel_boost` (decimal, default 1.5) — §4 step 7.

## 6. Caching and quota (the user's rule, made concrete)

- One cached run per (user, connected channel): the `channel_pulse_runs`
  row holds the top 5 + the candidate count + scores + `run_at` +
  `expires_at` (§5).
- **Proposed TTL: 24 hours** (`channel_pulse_ttl_hours`, admin-tunable).
  Opening the tool serves the cached run; it only calls YouTube again when
  the cache is older than 24h or the user hits Refresh. (TTL was not set by
  the user — confirm 24h, or pick 12h/7d.)
- **Per-user refresh limit: 1 forced refresh per user per day**
  (`channel_pulse_refresh_limit_per_day`, admin-tunable). A TTL-expired
  automatic refresh does not count against it — only the explicit Refresh
  button does. This is what stops one user eating the shared search bucket.
- **Quota budget per run (corrected for the June 2026 bucket model):**
  up to 5 seed searches (5 calls from the 100-call search bucket) + 1
  batched `videos.list` (up to 50 candidate IDs, 1 unit) + 1 batched
  `channels.list` (up to 50 channel IDs, 1 unit) + up to ~20
  `playlistItems.list` calls (one per distinct candidate channel, to get
  its 20 most recent videos for the median, 1 unit each) ≈ **5 search
  calls + ~22 units**. That is ~**20 runs a day platform-wide** on the
  search bucket (5 searches each) — the binding constraint is the search
  bucket, not the 10,000-unit pool, which a run barely touches. The
  `playlistItems.list` trick (a channel's uploads playlist for 1 unit
  instead of a search) is why the seed profile and the channel medians
  cost almost nothing.
- **When the quota runs out:** serve the cached run with a "quota low —
  showing results from <date>" banner instead of failing. If no cached run
  exists, return 429 with error code `QUOTA_EXHAUSTED` and the reset time
  (midnight Pacific, 08:00 UTC in winter) and a plain-language message.
  The quota ledger (§5) is checked *before* any YouTube call in a run,
  so a run never starts that it cannot finish. Health loads are cached
  24h too (§5) and cost ~2–4 units, so they never drive exhaustion.
- **What a run never does:** it never calls `search.list` to find a
  channel by handle — `channels.list` with `forHandle` costs 1 unit.
  It never pages a search past the first page (each extra page is another
  search-bucket call).

## 7. API contract (all under `/api/v1/platform/channel-pulse/`, JWT required)

Gateway group: `pulse := platform.Group("/channel-pulse", requireAuth,
authed)` in `services/gateway/routes.go`. Responses use the platform
envelope `{"data": {...}}`; errors use `{"error": {"code": "...",
"message": "..."}}` (the same shape identity returns). Hand-add the
paths to `docs/api/platform.yaml` — **never regenerate it** with
`scripts/gen_specs.py` (its header forbids regeneration; it would
overwrite the Phase 5 resolutions).

### OAuth link (identity service — the only place tokens are handled)

- `GET /api/v1/identity/auth/youtube` — starts the Google OAuth flow
  with scopes `youtube.readonly` + `yt-analytics.readonly`, `state` =
  a signed nonce carrying the Ruqqy user ID and the return URL.
  Returns a 302 to Google. (Mirrors the existing Google sign-in flow in
  `services/identity/google.go`, which requests `openid email profile`.)
- `GET /api/v1/identity/auth/youtube/callback?code=…&state=…` — exchanges
  the code, stores the encrypted tokens under provider `google-youtube`
  (§3), then 302s to `/tools/channel-pulse?connected=1` (or
  `?error=denied` if the user refused). No JSON body; the frontend reads
  the query param. Gateway: add both routes to the identity group in
  `services/gateway/routes.go`, mirroring the existing
  `/auth/google` and `/auth/google/callback` routes.

### Platform endpoints

- `GET /channel-pulse/channels`
  → `{"data": [{"id": "<youtube channel id>", "title": "Human Empire", "handle": "@humanempire", "thumbnail_url": "…", "connected_at": "2026-11-14T…", "scopes": ["youtube.readonly", "yt-analytics.readonly"]}]}`
  Empty array when nothing is connected.
- `DELETE /channel-pulse/channels/:id` — disconnects: revokes the token
  at Google, deletes the `oauth_accounts` row and the cached runs/health
  for that channel. → `{"data": {"disconnected": true}}`.
- `GET /channel-pulse/research?channel_id=<id>`
  Serves the cached run; never calls YouTube.
  → `{"data": {"channel_id": "…", "run_at": "…", "expires_at": "…", "cached": true, "stale": false, "seed_queries": ["…"], "candidate_count": 87, "quota": {"searches_used_today": 12, "searches_remaining": 88}, "top5": [{"video_id": "…", "title": "…", "channel_id": "…", "channel_title": "…", "channel_age_days": 142, "is_new_channel": true, "published_at": "…", "views": 48200, "subscribers": 3100, "outlier": 12.4, "velocity_per_day": 3200, "similarity": 0.81, "score": 1.12, "why": {"similarity": 0.81, "outlier": 0.72, "velocity": 0.58, "recency": 0.9, "new_channel_boost": 1.5}}]}}`
  `stale: true` when `expires_at` has passed (the next refresh will
  re-run). No cached run → `{"data": {"cached": false, "top5": []}}`
  (the frontend shows "Run research" instead of failing).
- `POST /channel-pulse/research/refresh` — body
  `{"channel_id": "<id>"}`. Forces a new run (checks the quota ledger
  first, then the per-user refresh limit). Success → the same shape as
  above with `cached: false`. Errors: `429 QUOTA_EXHAUSTED` (with
  `reset_at`, midnight Pacific), `429 REFRESH_LIMIT` (per-user daily
  limit hit), `404 NO_CHANNEL` (that channel is not connected),
  `502 YOUTUBE_UNAVAILABLE` (YouTube errored; the old cache is served
  if one exists).
- `GET /channel-pulse/health?channel_id=<id>`
  Serves the cached health snapshot (§8); never calls YouTube directly.
  → `{"data": {"channel_id": "…", "source": "analytics", "period": {"start": "2026-10-17", "end": "2026-11-13"}, "current": {"views": 18200, "watch_minutes": 96400, "subscribers_gained": 240, "avg_view_duration_s": 318, "impressions": 141000, "impressions_ctr": 0.064}, "previous": {"views": 15400, "watch_minutes": 81200, "subscribers_gained": 190, "avg_view_duration_s": 301, "impressions": 118000, "impressions_ctr": 0.058}, "top_videos": [{"video_id": "…", "title": "…", "views": 9200, "watch_minutes": 41000}], "fetched_at": "…", "expires_at": "…"}}`
  `source: "public"` when Analytics was not granted (see §8).

## 8. Channel health view

From the YouTube Analytics API (`youtubeAnalytics.reports.query`,
dimensions `day` or `video`, metrics `views, estimatedMinutesWatched,
averageViewDuration, subscribersGained, impressions, impressionsCtr`):
views, watch time, subscribers gained, average view duration,
impressions and impressions CTR — last 28 days vs the previous 28
days, plus the top 5 videos by views in the window. The panel needs ~3
`reports.query` calls (one for the current 28 days, one for the previous
28, one for the top videos — several metrics per query cost the same as
one), each 1 unit. **Data is 48–72 hours behind** — the panel labels its end date
so the user never mistakes it for today. Retention curve is a separate
Analytics report type; it is v1-optional (note it as a refinement, do
not promise it in v1). If Analytics is not granted (the user connected
with only the Data scope, or the token was revoked), fall back to
public Data API stats only (subs, total views, recent video
performance from `channels.list` + `videos.list`) and label the panel
"public stats only".

## 9. Frontend (`/tools/channel-pulse`)

- **Route:** `src/app/tools/channel-pulse/page.tsx` (new top-level tools
  section, linked from the dashboard; add a Menu entry in Phase D — the
  Menu is role-adaptive, so the entry shows for signed-in users only).
  **Access:** any signed-in user. This is a creator tool, not course
  content — it is NOT gated on enrolment. Admins see only their own
  channels; there is no admin view of other users' Channel Pulse data.
- **BFF routes** in `src/app/api/` (server-side `gatewayFetch`, the
  `src/app/api/me/route.ts` pattern): `GET /api/channel-pulse/channels`,
  `GET /api/channel-pulse/research?channel_id=…`,
  `POST /api/channel-pulse/research/refresh`,
  `GET /api/channel-pulse/health?channel_id=…`. The browser never calls
  the gateway directly and never sees a token.
- **Sections on the page:**
  1. Connected channels — a card per channel (thumbnail, title, handle,
     connected date) + a "Connect a channel" button (a link to
     `/api/v1/identity/auth/youtube`; the callback returns here with
     `?connected=1`). A per-channel "Disconnect" button.
  2. Research — the top 5 as cards (thumbnail, title, channel + "new
     channel" badge when < 6 months old, views, outlier multiplier
     "12.4× its channel's normal", and the score breakdown from §4 so the
     user sees *why* each one ranked). Above the list: the run's age
     ("Results from 3 hours ago"), the seed queries it used, and a
     "Refresh research" button (disabled with a note when the per-user
     daily limit or the quota is hit). A "How this works" line, in plain
     words: "Matched on public signals — title, description and tags
     against your own videos, plus how far each video beats its own
     channel's normal. Not your viewers' watch history."
  3. Health — the 28-day cards (views, watch time, subs gained, average
     view duration, impressions, CTR) each with the previous-28-day delta,
     plus the top-5 videos table. Labelled with its end date ("Data to
     11 Nov — YouTube reports run 2–3 days behind") and its source
     ("Analytics" or "public stats only").
- **Empty states (do not fail, do not show a spinner forever):** no channel
  connected → the connect CTA and a one-line explanation; channel
  connected but no run yet → "Run research" (counts as the day's refresh);
  quota exhausted and no cache → the 429 message with the reset time.

## 10. Google Cloud setup (user-side checklist — the user does this)

Channel Pulse needs a Google Cloud project that the USER owns (ideally
under the Google account that owns the Human Empire channel). Steps, in
order — none of them is code:

1. Create a Google Cloud project (https://console.cloud.google.com).
2. In API Library, enable **YouTube Data API v3** AND **YouTube
   Analytics API**.
3. Configure the **OAuth consent screen**: app name Ruqqy, user support
   email, and add the two scopes — `youtube.readonly` and
   `yt-analytics.readonly` (both are *sensitive*; the consent screen
   will say verification is required). Leave the app in **Testing**
   for v1: the owner connects first; general users wait for verification.
4. Create an **OAuth 2.0 Client ID** (type: Web application). Authorized
   redirect URIs:
   - `https://ruqqy.com/api/v1/identity/auth/youtube/callback` (live)
   - `http://localhost:8080/api/v1/identity/auth/youtube/callback` (dev)
5. Reuse the existing Google sign-in client if it is already a Web
   application client — one client, two scope sets, is the plan's
   recommendation (the same `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET`
   the identity service already reads). If the sign-in client cannot take
   the extra scopes, create a second client and add
   `YOUTUBE_CLIENT_ID` / `YOUTUBE_CLIENT_SECRET` instead — decide at
   build time from what the existing client allows.
6. Check **APIs & Services → Quotas**: confirm the three buckets
   (100 search calls/day, 100 video uploads/day, 10,000 units/day) and
   that both APIs are listed. (Quota is shared across all Ruqqy users —
   this is the project's quota, not per user.)
7. Optional, later: request a quota extension via Google's Audit and
   Quota Extension form (2–4 weeks, not guaranteed). **Not needed for
   v1** — the cache + refresh limit are designed to live inside 100
   searches a day.

## 11. Open-source reference (verified 2026-11-14)

- **ahmedmostafa147/youtube-studio** (MIT, created 2026-10-19) —
  https://github.com/ahmedmostafa147/youtube-studio — "free, open-source
  vidIQ / TubeBuddy alternative": keyword research, SEO checker, competitor
  outliers, channel analytics, off the free YouTube API. Its outlier
  definition (video views ÷ the channel's median for recent videos) and
  its quota discipline are the closest published match to Channel Pulse.
  Borrow the definitions and the quota discipline; do **not** copy its
  shape — it is a single-user desktop tool, while Channel Pulse is
  multi-user on Ruqqy (per-user OAuth, server-side cache, shared quota
  ledger).
- Research-tab background: announced at Made on YouTube 2026-09-23, in
  experiment from August 2026; outlier multipliers 4x–132x in screenshots —
  https://outlierkit.com/resources/youtube-research-tab-outliers-2026/

## 12. Build order (plan-first, as the user works)

- **Phase A — Decisions from the user** (all in one approval): confirm
  top-5 = videos (not channels); confirm the 24h cache TTL; confirm the
  ×1.5 new-channel boost; confirm the 1-refresh-per-user-per-day limit;
  confirm the "public signals only" honesty line; Google Cloud project —
  whose account holds it (§10), and whether YouTube scopes go through
  Google verification now or the user's channel connects first (Testing
  mode, §2). If the user meant 5 channels instead of 5 videos, that is a
  one-line correction at this point.
- **Phase B — Spec.** Hand-add the §7 paths to `docs/api/platform.yaml`
  (never regenerate it) and the identity OAuth routes to
  `docs/api/identity.yaml`. Write the two migrations (§5). No code yet.
- **Phase C — Backend.** Identity: YouTube OAuth link flow + AES-256-GCM
  token storage + the internal token endpoint. Platform: YouTube client,
  seed-profile builder, TF-IDF scorer, the §4 ranking function, the cache
  + quota ledger, the health fetcher. Unit tests for the scorer (fixed
  fixtures: a candidate at 12× its channel median must outrank one at
  1.1×; a < 6-month channel must beat an identical older one by ×1.5).
  Verify live on the box before the frontend lands.
- **Phase D — Frontend.** The `/tools/channel-pulse` page (§9) + BFF
  routes + the dashboard Menu entry. Verify live with the user's own
  Human Empire channel connected.
- **Phase E — Ship.** To the user first (their Human Empire channel),
  then open it to other Ruqqy users once Google verification (if pursued)
  or the Testing-mode limits allow.

## 13. What is NOT in v1

- No search-volume figure (no API provides it). No "watched by my viewers"
  filter (private to YouTube). No auto-posting, no Shorts-specific scoring,
  no competitor-channel tracking beyond the candidates a run surfaces.
