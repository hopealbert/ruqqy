## Chapter 11 — Collaboration: pull requests, reviews and releases

### Objectives and time budget

**Session 11 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L11.**

By the end of this session you can:

- explain a pull request as a **proposed graph change under discussion** — not a merge button — and run the full cycle: propose, review, revise, approve, merge;
- write reviewable changes: small, single-purpose, described — and review others' changes for defects by reading;
- apply review etiquette on both sides of the conversation;
- use protected branches, required reviews and status checks to make the workflow structural rather than aspirational;
- write commit messages that explain **why** (imperative subject; conventional-commits format surveyed), and version finished work with semantic versioning, annotated tags and release notes.

**Deliverable:** a merged PR in your repository with a real review thread in it; `workflow-rules.md` — the review checklist you will apply to the running project all year.

### Theory

#### The pull request is a review unit

Mechanically, a PR says: "here is a branch; here is its diff against `main`; discuss; when satisfied, merge." Everything valuable about it is social machinery built on that mechanism: the change is **bounded** (one branch, one purpose), **inspectable** (the diff, rendered and commentable line by line), **discussable** (a thread attached to the proposal, preserved with the repository), and **gated** (merge is a separate, deliberate act, possibly requiring approvals and green checks). The merge is the least interesting moment of a PR's life.

This reframes your Chapter 8 skill: branches exist so changes can be **proposed**; the graph operation you already know is merely how an accepted proposal lands.

#### Writing reviewable changes

Review quality is mostly determined before the PR opens, by the author:

- **Small.** A 40-line diff gets read; a 900-line diff gets skimmed and approved — rubber-stamping is a size phenomenon before it is a character flaw. If a change is big, split it into a sequence of small PRs.
- **Single-purpose.** One bug, one feature, one refactor. Mixed changes make partial approval impossible and reverting (Session 9) surgical instead of trivial.
- **Described.** The PR description states what changed and **why**, how it was tested, and anything the reviewer should look at suspiciously. You are writing the first draft of the project's future archaeology (Session 9's blame trail ends here).
- **Self-reviewed.** Open your own diff before requesting review. A startling fraction of defects are visible to the author the moment the change is rendered as a proposal.

#### Reviewing: find defects by reading

The lab seeds a PR with three planted defects — a logic slip, a misleading name, a missing test — **found by reading, not tooling**. That is the job: tools (which GO104 and GO202 will add) catch style and known patterns; a reviewer catches **wrongness** — inverted conditions, edge cases the author did not consider, names that promise behaviour the code does not deliver, tests that assert the wrong thing. Review comments address the code, not the person; distinguish blocking findings from suggestions explicitly ("nit:" is the conventional prefix for the latter); approve when the change is **good enough to own jointly**, not when it is the code you would have written.

On the receiving side: a change request is information, not defeat. Respond to every thread — fix, or explain — push revisions as new commits on the same branch (the PR updates in place), and let the reviewer resolve their own threads.

#### Protection: making the workflow structural

Good intentions do not survive deadlines; settings do. On GitHub, **branch protection** for `main` can require: a pull request before merging, at least one approving review, status checks (automated tests/lint — from GO104 onward your repos will have something to check) to pass, and no direct pushes or force pushes. Session 12 applies exactly this to the running-project repository, so the workflow you practised today becomes the only available path tomorrow.

#### Messages, versions, tags

**Commit messages** are the project's memory. The conventions that earn their keep: an imperative subject of at most ~50 characters ("Add link expiry check", not "added stuff"); a body, when needed, explaining **why** — the diff already shows what; and a reference to the issue being addressed. The **conventional commits** format (`feat:`, `fix:`, `docs:`, `refactor:`, … as a subject prefix) is widely used to make history machine-skim-able and release notes generatable; know it, use the subset your team agrees, do not cargo-cult all of it.

**Semantic versioning** gives releases a comparable language: `MAJOR.MINOR.PATCH` — breaking change, new capability, fix. An **annotated tag** marks the commit that is a version: unlike a lightweight tag (a bare ref), an annotated tag is a full object with tagger, date and message — Chapter 7's fourth object type, earning its existence. **Release notes** are then drafted from the history between tags: the messages you wrote all along, edited into a story for users.

### Worked examples

#### Worked example 11.1 — An annotated tag, inspected

```sh
$ git tag -a v0.1.0 -m "First tagged state: README and notes"
$ git tag -l
v0.1.0
$ git show v0.1.0 | head -8
tag v0.1.0
Tagger: Ada <ada@example.com>
Date:   Mon Nov 9 22:05:36 2026 +0000

First tagged state: README and notes

commit 76f98d94ca13efc2c16c8fcb2577e3ea1f14604b
```

`git show` on an annotated tag displays the **tag object** first (tagger, date, message), then the commit it points at — two objects, one name. Tags are not pushed by a plain `git push`; publish with `git push origin v0.1.0` (or `--tags`), a deliberate separation worth noticing: branches flow continuously, versions are released on purpose.

#### Worked example 11.2 — Drafting release notes from history

Between two tags, the raw material is mechanical to gather:

```sh
$ git log v0.1.0..HEAD --oneline
```

Every line becomes a candidate note; the editing is human: group into "Added / Changed / Fixed", drop the noise ("fix typo", "wip"), promote the user-visible. Teams with conventional-commit discipline can generate the draft by prefix (`git log --grep '^feat'`); teams without it read and choose — one more place where message quality compounds.

#### Worked example 11.3 — A PR description that does its job

```
Title: Add env-check.sh as the project environment gate

What: Adds tools/env-check.sh (from GO102 Session 6) and a README
section describing it as the first step of project setup.

Why: New clones currently discover missing tools one failure at a
time, mid-build. The check reports everything at once and exits
non-zero, so documentation and (later) CI can gate on it.

Test: Ran on a clean VM image: all PASS, exit 0. Ran with Go
removed from PATH: FAIL lines for go only, exit 1.
```

Title a reviewer can triage from a list; what/why separated; test evidence stated, including a failure-mode test. This exact PR is the one Session 12 lands on the running-project repository.

### Guided lab (L11)

Work with your second clone as "the reviewer" (or a partner's repository, if your cohort pairs up — the mechanics are identical; the social practice is better with a human).

+ **Open the PR.** On a feature branch of your coursework repo, make one small, single-purpose change (adding `workflow-rules.md` itself is a fine candidate). Push the branch; open the PR with a description in Worked example 11.3's shape.
+ **Review the seeded PR.** Your instructor's repository (or the second clone, seeded by your partner) contains a PR with three planted defects. Review **by reading**: find all three, comment each on its line with the defect's consequence, and conclude with "Request changes". If you find only two, reread the diff as its future maintainer, not its proof-reader.
+ **Revise and approve.** As author of your own PR, respond to a review round (your partner/instructor leaves at least one blocking and one nit comment): push a revision commit, reply to each thread, re-request review. As reviewer of the seeded PR's revision, verify the fixes and approve.
+ **Merge and tag.** Merge the approved PR (merge commit — you can now read its graph shape and explain why it exists). Then tag the resulting `main` as `v0.1.0` with an annotated tag, push the tag, and draft five-line release notes from `git log` since the repository began.
  

> ***Guided lab.***
>
> Your repository shows: one merged PR containing a review thread with at least one change request and one revision; one annotated tag `v0.1.0` on GitHub; release notes drafted from the history.


+ **Write the rules (deliverable).** `workflow-rules.md`: the checklist you will apply as author and as reviewer on the running project — your own words, informed by what the seeded defects taught you. Commit it to the coursework repo (through a PR, naturally).

### Practice exercises

+ **(core)** Rewrite three bad commit messages from your own early history (do not actually rewrite the history — write the improved messages in your notes) applying: imperative subject ≤ 50 chars, why in the body. What information did each original fail to preserve?
+ **(core)** A PR arrives with 1,400 changed lines across 30 files mixing a refactor, a feature and a fix. Write the review comment you would leave as a senior reviewer: constructive, specific, and asking for a split — name the three PRs it should become.
+ **(core)** Given a change list since `v0.1.0` (instructor-provided or invented from your repo), decide the next version number under semver for three scenarios: (a) only fixes; (b) a new backward-compatible endpoint; (c) a changed response format. Justify each in one sentence.
+ **(stretch)** GitHub **CODEOWNERS**: research what it does and draft one for the running-project repository's future shape (docs, tools, root config). Who must review a change to `tools/env-check.sh`, under your file?
+ **(stretch)** Compare merge-commit vs squash-merge vs rebase-merge as PR landing strategies in a table: graph shape produced, Session 9 revert implications, archaeology (`blame`/`log`) implications. Recommend one for a solo-but-disciplined project and defend it.

### Common errors and pitfalls

- **The self-merged mega-PR.** Big, unreviewed, landed by its author: every protection this chapter builds, bypassed by the person it was built for. If a change "cannot" be split, that is information about the change's design.
- **Review as proofreading.** Comments only about formatting while a logic slip sails through. Style belongs to tools; the human reads for wrongness: conditions, edges, names, missing cases, wrong tests.
- **Fix-up commits nobody can follow.** Revisions pushed as "fix", "fix2", "oops" pollute the archaeology. Either write honest revision messages or squash on merge — decide as a team, but decide.
- **Tagging casually.** A tag is a promise: this commit **is** version X. Lightweight tags on random commits, moved tags, and versions that do not follow the semver contract all destroy the promise's value. Annotated, immutable, deliberate.
- **Approving to be kind.** An approval is a signature: you now co-own the change's behaviour in production. Approve when you would defend it at 2 a.m., or request changes — both are respect; a reflexive approval is neither.

### Session summary

A pull request is a bounded, described, discussable proposal to change the graph; review is defect-hunting by reading, conducted with etiquette on both sides; protection rules turn the workflow from intention into structure. Commit messages are the project's memory, written in imperative whys, and semantic versions with annotated tags turn selected commits into releases whose notes the history drafts for you. Next session, all of this becomes concrete: the running-project repository itself.


> ***Key points.***
>
> 
> - PR = proposal + discussion + gate. The merge is the boring part; the review is the value.
> - Authors: small, single-purpose, described, self-reviewed. Reviewers: read for wrongness, separate blocking from nits, approve only what you'd co-own.
> - Protection on `main`: PR required, review required, checks required, no direct or force pushes.
> - Messages explain **why**; versions are MAJOR.MINOR.PATCH; tags are annotated and immutable.
> 


### Recommended videos

- **Git Tutorial for Beginners: Mastering Git Essentials (the 80/20 of Git)** — Donn Felker (watch 1:25:59–1:35:18). https://www.youtube.com/watch?v=JOIL6gof2BA&t=3383s — Creating a pull request, reviewing and merging it on GitHub, then pulling the result — the full cycle of this chapter on a real repository. (Same course as Session 10, different sections.)
