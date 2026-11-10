## Session 15 — CD Foundations: Building and Publishing Images in CI

**Session 15 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session CI produces the release artefact itself: on every merge to `main` (and on every version tag) the pipeline builds the multi-stage image and publishes it to GHCR under Session 11's convention — tagged by version or commit, stamped to match, never `latest`.

### Theory: the pipeline is the only path to production artefacts

Sessions 13–14 made CI a **judge**. This session makes it the **factory**, and the organisational rule is the point: **if an image did not come out of this pipeline, it does not go to production.** Not because local builds are incompetent — because they are unauditable. The pipeline build has a run page: the commit, the workflow file as merged, the logs, the resulting digest. A laptop build has a memory. When Session 24's evidence pack traces an image to its source, it follows pipeline runs, not recollections.

The mechanics are three actions deep. `docker/setup-buildx-action` provisions Buildx, the builder that understands Session 4's cache mounts and multi-platform builds. `docker/login-action` authenticates to GHCR — with the workflow's own `GITHUB_TOKEN`, which is why this workflow's permissions add `packages: write` to Session 13's read-only default, and why no personal access token exists anywhere in the design (Session 10's least-privilege, applied to the factory itself). `docker/build-push-action` builds the production Dockerfile and pushes, with **layer caching through the GitHub Actions cache** (`cache-from/to: type=gha`) — the ephemeral runner starts cold, but the cache service hands it Session 4's warm layers, and `mode=max` exports every intermediate layer so the next run inherits the full warmth.

**Tagging is computed, not typed** (Session 11's pitfall, mechanised): a push of tag `v1.4.2` publishes `v1.4.2`; a push to `main` publishes `sha-<short-commit>`. The same computed version is passed as the `VERSION` build argument, so the binary's internal stamp, the image tag, and the git ref are one value from one computation — the `/version` endpoint can then corroborate any deployment, as Sessions 16–18 will repeatedly ask it to. And the rule with no exceptions, again: *`latest` is never among the outputs*, because a mutable tag cannot be a rollback target, a pin, or an audit answer.

**Provenance** is the honest footnote: the workflow record plus the digest gives you "this image came from this commit through this pipeline run". Signed attestations (cosign, stretch exercises 2) strengthen it cryptographically; the course's milestone requires the record, and names the upgrade.

### Worked example: release.yaml

```yaml
name: Release image

# Branch merges produce sha-<short> tags; version tags (v1.4.2) produce
# release tags. `latest` is never published — a mutable tag cannot be
# rolled back to, pinned, or audited.
on:
  push:
    branches: [main]
    tags: ["v*"]

permissions:
  contents: read
  packages: write # the workflow's own token may publish to GHCR

jobs:
  image:
    name: Build and publish the image
    runs-on: ubuntu-latest
    steps:
      - name: Check out the repository
        uses: actions/checkout@v4

      - name: Set up Buildx
        uses: docker/setup-buildx-action@v3

      - name: Log in to GHCR
        uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Compute the version tag
        id: tags
        run: |
          if [ "$GITHUB_REF_TYPE" = "tag" ]; then
            VERSION="$GITHUB_REF_NAME"
          else
            VERSION="sha-$(git rev-parse --short HEAD)"
          fi
          echo "version=$VERSION" >> "$GITHUB_OUTPUT"
          echo "tags=ghcr.io/${{ github.repository }}:$VERSION" >> "$GITHUB_OUTPUT"

      - name: Build and push
        uses: docker/build-push-action@v6
        with:
          context: .
          push: true
          tags: ${{ steps.tags.outputs.tags }}
          build-args: |
            VERSION=${{ steps.tags.outputs.version }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
```

Read the trigger once more: `branches: [main]` **and** `tags: ["v*"]`. Pull requests notably do **not** publish — the CI workflow judges them; only merged code and cut releases become artefacts. That asymmetry is a security boundary as much as a workflow choice: publishing credentials (`packages: write`) never ride on unmerged code.

**Verification status:** valid YAML (parse-checked during pack production); the tagging shell is plain POSIX and was reviewed line by line; the Docker build it drives is Session 4's verified-artefact Dockerfile. The end-to-end run — Buildx on GitHub's runners, GHCR push — is learner-side, and the lab performs it.

### Deepening: the GHCR package, and provenance's ladder

What exists after the lab's first successful run, on the registry side: a **package** named for the repository, holding **versions** — one per pushed manifest — each with its tags and its digest. The package page is an audit surface: the version tagged `v1.0.0` shows its digest, its creation time, and its link to the repository; the workflow run that produced it is one click of cross-reference away via the commit. Package visibility and permissions deserve their one decision: GHCR packages are private by default for new packages in many configurations and inherit repository access when linked — for this course's clusters (Session 20 pulls the image into kind), a **public** package or an image-pull secret is required, and the lab's environment makes that choice explicitly rather than discovering it as an `ImagePullBackOff` (Appendix E lists the symptom for a reason).

**Provenance** climbs a ladder, and the course is explicit about which rung it requires. Rung one (required): the **record** — workflow run + commit + digest, reproducible by any auditor. Rung two (stretch, Session 11): **signing** — cosign signs the digest; verification at promotion converts "the registry says so" into "the holder of the key said so". Rung three (named, not taught): **attestations and SBOMs** — build-push-action can emit a software bill of materials and SLSA-style provenance statements, which pair with Session 5's scanning to answer "what is inside this image?" from the artefact itself. Climb as your threat model and auditors require; the milestone grades rung one done **completely**, which most real teams have not achieved, over rung three done partially.

### Guided lab: first published image

(Repository + registry work; core lab 15.)

+ Add `release.yaml` to the Capstone repository. Merge a trivial change to `main` and watch the run: note where the minutes go (checkout, cache restore, build, push) — the `type=gha` cache should make the **second** run visibly faster than the first.
+ In GHCR, find the published package and its `sha-` tag. Pull it locally; capture its digest from the registry and from `docker images --digests`; confirm they agree.
+ Run the pulled image (against your Compose stack's database and Redis) and query `/version`: the stamp must equal the tag's version string. Three witnesses — git ref, image tag, binary stamp — one value.
+ Cut a release: tag the commit `v1.0.0` (or your project's next version), push the tag, and verify the versioned image appears. This is the image Session 23 deploys.
+ Confirm the negative: search the package's tags for `latest`. Its absence is a graded observation, not an oversight.


> ***Guided lab.***
>
> 
> GHCR holds a `sha-` image from a merge and a versioned image from a tag; digests verified locally; `/version` corroborates the tag; no `latest` exists. The Capstone now has a factory. Week 3's remaining sessions give its products somewhere to live.
> 


### Practice exercises

+ **(Core)** Core lab 15: the image-publishing pipeline, with the Capstone's images in GHCR under the agreed tags.
+ **(Core)** Audit the permissions diff between `ci.yaml` and `release.yaml`: exactly one scope differs. State it, state why the CI workflow must **not** have it, and describe the attack it would enable on a pull request from a fork.
+ **(Core)** Cache economics: from three consecutive runs, tabulate durations with `cache-from` disabled (one run) and enabled. Compute the annualised saving at your team's push frequency — and the condition (hint: `mode=max`) that makes the export worth its upload time.
+ **(Stretch)** Add a provenance step: emit the image digest to the run's summary page and as a workflow artefact (`release-record.txt`: version, digest, commit, run URL) — the raw material of Session 23's release checklist, generated rather than remembered.

### Common errors and pitfalls

- **Publishing from pull requests** "so reviewers can try the image". Review the code; merge to publish. Credentials and unmerged code must never share a workflow run.
- **Hand-tagging a hotfix image.** The emergency image built locally at midnight bypasses every gate this week built. The pipeline is fast enough — minutes — that the honest path is also the quick one; Session 18's drills assume artefacts with provenance.
- *Forgetting that `tags:` and `build-args:` are separate wires.* Tag the image `v1.4.2` but stamp the binary `dev`, and `/version` will contradict the deployment record at the worst possible moment. One computed value feeds both.
- **Cache poisoning by over-sharing.** The `type=gha` cache is scoped to the repository's refs by the platform; the pitfall is exporting caches from **untrusted** builds (PRs from forks) into the main cache. Keep publish/cache-export on merged code, as the worked example does.

### Session summary


> ***Key points.***
>
> 
> CD completes the factory: merged code and version tags — and nothing else — trigger a Buildx build of the production Dockerfile, published to GHCR with a computed immutable tag, a matching in-binary version stamp, warm layer caches, and a token scoped to exactly one extra permission. `latest` is never published; every artefact has a run page for a birth certificate. Next: the server it all ships to.
> 


### Recommended videos

- **CI/CD With GitHub Actions Tutorial: Build, Test and Deploy Automatically** — CodeFlow Daily, about 12 min. The deploy/publish segment at 8:51 and the secrets handling at 7:32 bookend this session's mechanics. https://www.youtube.com/watch?v=K4FKwdNMDyI
