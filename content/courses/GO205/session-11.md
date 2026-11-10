## Session 11 — Build Once, Promote the Same Artefact: Versioning and Release Units

**Session 11 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can define a release as an immutable image plus its supplied configuration, tag and publish it under a convention that survives audits, and promote the identical digest between environments without rebuilding anything.

### Theory: what a release actually is

Session 9 froze the artefact and moved variance into supplied configuration. This session draws the conclusion: a **release** is a pair — one immutable image, identified by digest; one set of supplied configuration, identified by environment — and **promotion** is the act of pointing a higher environment at the same digest with its own configuration. Nothing is rebuilt between staging and production. Nothing **may** be rebuilt: the moment a "rebuild for prod" step exists, staging's test results stop describing production's binary, and every gate in Week 3 certifies an artefact that never ships.

**Identity: digests are truth, tags are names.** An image digest (`sha256:...`) is the hash of the image's content manifest — change one byte anywhere and it is a different digest. A tag (`v1.4.2`, `sha-9f31c2`, `latest`) is a mutable pointer a registry lets you move. Both are necessary: digests for verification, tags for humans. The convention this course enforces:

- Every published image carries an **immutable** tag: the semantic version on a release (`v1.4.2`), the commit-derived tag (`sha-<short>`) on an ordinary merge. Immutable by policy — the registry is never asked to move them, and release tooling refuses to overwrite.
- `latest` is **never published** (misconception 3). It names "whatever was pushed most recently", which cannot be pinned, cannot be rolled back to with certainty, and cannot be audited. A deployment that references `latest` has no answer to "what is running?" — and Session 18's rollback depends on that answer being exact.
- The digest is recorded at release time (runbook, release record, Session 23's checklist) and the running service **corroborates** it: ordersvc's `/version` returns the version stamped into the binary at build time by the same pipeline that computed the tag — two independent witnesses agreeing.

**Registries are the artefact's home.** GHCR (the GitHub Container Registry) hosts this course's images: it authenticates with GitHub identity, scopes packages to repositories, and stores the layers content-addressed. Publishing is Session 15's automation; this session performs it by hand once, so the automation is never magic.

**Release notes are a habit, not a document type.** Each release records: version, digest, source commit, configuration changes relative to the previous release (not code changes — the changelog has those), and the rollback target. Five lines, written at release time, that Session 24's evidence pack assembles without archaeology.

#### Why rebuilding per environment destroys testing (the argument, once, in full)

Testing's value is evidence about **the artefact that will run**. A pipeline that compiles staging's binary from source, tests it, then compiles production's binary from the same source produces two binaries that differ in build timestamp, path stamps (without `-trimpath`), module cache states, and — in the worst week of your life — the dependency version a floating tag resolved to on Tuesday versus Friday. The evidence transfers only if the artefacts are identical, and identity is a hash, not a hope. Hence this course's whole chain: deterministic builds (Session 4), digest identity (this session), publish once (Session 15), promote and deploy the digest (Sessions 16–18).

### Worked example: publish and promote, by hand

Local build and publish (learner-machine; the tagging arithmetic is the lesson):

```sh
VERSION=v1.4.2
docker build --build-arg VERSION=$VERSION -t ghcr.io/example/ordersvc:$VERSION .
docker push ghcr.io/example/ordersvc:$VERSION
docker buildx imagetools inspect ghcr.io/example/ordersvc:$VERSION | grep -i digest
```

The promotion itself is deliberately anticlimactic. The staging Compose project and the production-like project reference the same image; only their supplied configuration differs (Session 9's lab, hardened into a procedure):

```sh
# staging project.env:  VERSION=v1.4.2  APP_ENV=staging  (staging secrets)
# prod-like project.env: VERSION=v1.4.2  APP_ENV=prod     (prod secrets)
docker compose pull api        # in each project: the same digest arrives
docker manifest inspect ...    # or: record `docker images --digests`
```

Verification is the step nobody may skip: capture the digest in each environment (`docker images --digests`, or the registry's record) and show the strings are **equal**. During pack production the equivalent binary-side verification ran for real: static builds stamped `v1.4.1` and `v1.4.2` through `-X main.buildVersion` answered `{"version":"v1.4.1"}` and `{"version":"v1.4.2"}` respectively from `/version` in the deploy simulation — the stamp is not metadata **about** the artefact; it is **in** the artefact, and Session 18's drills trust it as the witness of which release is live.

### Deepening: a release record, filled in

The habit, made concrete — a model record for the promotion the lab performs (values illustrative of form; yours will carry real digests):


> 
> **Release v1.4.2 — ordersvc.** Image: `ghcr.io/example/ordersvc:v1.4.2`, digest `sha256:9f2c…e41a` (record the full string in the real record). Source commit: `a1b2c3d` (tag `v1.4.2` on `main`). Pipeline: Release workflow run linked; CI quality run green for the same commit. Binary witness: `/version` → `v1.4.2` in staging and production-like. Configuration changes vs v1.4.1: Application settings unchanged; the only supplied difference between environments remains `APP_ENV` and the secret files. Database: migration 000003 applied in staging; production migration pending this promotion, expand-only, rollback-compatible. Rollback target: v1.4.1, digest `sha256:77bd…09c3`, release directory retained on the server. Notes: none.
> 


Ninety seconds to write, and it answers every question the next incident will ask: what is running (digest), where it came from (commit + run), what changed besides code (configuration), what the data did (migration, with its compatibility class), and where safety lies (the rollback target, named exactly). Teams that keep these records discover their mean time to **understanding** — usually the bulk of an incident — collapsing; teams that reconstruct them from registry archaeology and shell history pay the difference at 3 a.m. Session 23's checklist embeds this record in the release procedure so it is written **during**, never after.

### Guided lab: same digest, two environments

(Learner-machine; core lab 11.)

+ Tag and push your Capstone image to GHCR under both conventions: a version tag and a `sha-` tag. Record both digests from the registry's view.
+ Stand up two Compose projects (staging / production-like) referencing the image by tag, differing only in `.env` and secret files. `pull` in both; capture `docker images --digests` in both.
+ Write the comparison evidence into your release notes for this release: the two digest strings, equal, character for character.
+ Draft the project's **tagging-and-promotion convention note** (the deliverable): which tags exist, who may create them, what promotion means operationally, and the standing rule on `latest`.


> ***Guided lab.***
>
> 
> a demonstrated same-digest promotion with the digests recorded, plus the convention note. If any step between the two environments involved the word "build", the lab is not finished — find it and remove it.
> 


### Practice exercises

+ **(Core)** Core lab 11's promotion demonstration and convention note.
+ **(Core)** Incident reasoning: production is misbehaving; staging, on "the same code", is fine. List the hypotheses that survive **after** you have verified identical digests in both environments, and the first check for each. (Identical digests kill a whole class of theories — name the class.)
+ **(Core)** A registry allows 10 GB of storage. Design the retention policy: which tags/digests are kept, which are garbage-collected, and what must **never** be collected given Session 18's rollback design. Put numbers on it using your image sizes from Week 1.
+ **(Stretch)** Stretch exercise 2 revisited at the convention level: extend the note with image signing (cosign) — what gets signed (the digest, never the tag), where verification happens in the promotion path, and what a failed verification blocks.

### Common errors and pitfalls

- **Promoting by rebuilding with a different tag.** `docker build -t ...:prod` from the same source is a **new artefact wearing the release's clothes**. Promotion moves pointers; it never invokes a compiler.
- **Recording the tag as the release's identity.** Tags move — by accident, by malice, by a helpful cleanup. The digest is the identity; the tag is the current name for it. Release records carry both, audits check the digest.
- **Version-stamping by hand.** If a human types the version into a build command, a human will eventually stamp `v1.4.2` onto `v1.4.3`'s code. The version flows from git (tag or describe output) through the Makefile/CI — one source, mechanically propagated (Session 15 completes this).
- **Treating configuration changes as "not a release".** A new digest is a release; a new database URL in production is also a release — of the configuration half. Both go in the release record, or the rollback in Session 18 reverts the code and leaves the breaking configuration in place.

### Session summary


> ***Key points.***
>
> 
> A release is an immutable digest plus supplied configuration. Promotion re-points an environment at the same digest — no rebuild, ever — and the digest, recorded at release time and corroborated by the running binary's own version stamp, is the identity every audit and rollback trusts. Tags are for humans; `latest` is for nobody. Next, the one part of the system that is **not** an artefact: its data.
> 


### Recommended videos

- **Docker Tutorial for Beginners [FULL COURSE in 3 Hours]** — TechWorld with Nana, about 2 h 50 min. The **Private Docker Repository** segment at 2:04:36 — pushing to and pulling from a registry — is this session's publishing mechanics. https://www.youtube.com/watch?v=3c-iBn73dDE
