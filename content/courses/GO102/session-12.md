## Chapter 12 — The running-project repository (Block 1 milestone build)

### Objectives and time budget

**Session 12 of 24 · 2 hours (≈30 minutes theory, ≈90 minutes lab). Signature lab L12.**

By the end of this session you can:

- make repository-structure decisions that age well: README as the front door, `docs/`, what stays out of Git and why;
- set up the Semester 1 running-project repository — the **task manager with a link-shortener module** — to professional standard on GitHub;
- configure branch protection on `main`, issue and PR templates, and labels;
- land the project's first real content — GO101's CLI skeleton and your `env-check.sh` — through your own pull-request process, unassisted;
- state the "definition of ready to code" checklist this repository now enforces.

**Deliverable (the milestone):** the running-project repository, live and protected, with the first PR merged. Together with GO101's skeleton, this completes GO102's contribution to the Block 1 milestone.

### Theory

#### Structure decisions that age well

A repository is a long-lived piece of infrastructure; the running project will live in this one for 26 weeks, and the Semester 2 capstone will mirror its shape. Decisions that age well are boring on purpose:

- **README as the front door.** The first screen a visitor (teammate, marker, future you) sees: what this is, how to set it up, how to run it, where the docs live. Placeholders written honestly today beat polish postponed forever.
- *`docs/` for everything that is not code-adjacent.* Your handbook material (the course project's Part B) lives there in the coursework repo; the running project keeps its own `docs/` for design notes and its copy of `workflow-rules.md`.
- **Generated files stay out.** Binaries, coverage output, local env files: excluded by `.gitignore` (Session 10) — because they are reproducible, because they churn diffs into noise, and because binaries in history are forever (Chapter 7's object store keeps them; Chapter 9's rescues preserve them).
- **Licence at awareness level.** A public repository without a licence is, legally, all-rights-reserved by default. Choosing one (MIT and Apache-2.0 are the common permissive defaults; your programme work may stay private, in which case note the decision rather than making it by accident) is a one-line act of professionalism.
- **Tools live in the repo.** `tools/env-check.sh` is versioned with the project it checks: when the project's requirements change, the gate changes in the same commit history. Tooling that lives "on someone's laptop" does not survive the laptop.

#### Branch strategy for a solo-but-disciplined project

The strategy mirrors professional teams, scaled to one author wearing two hats (author and reviewer — Session 11's hats, both still worn):

- `main` is always working: every commit on it passed review and, from GO104 onward, automated checks.
- All work happens on short-lived feature branches (`feature/<topic>`, `fix/<topic>`), merged by pull request, deleted after merging.
- No direct pushes to `main` — enforced by protection, not by willpower, because willpower is not a control.
- Releases are annotated tags on `main` (Session 11), starting at `v0.1.0` when the CLI skeleton lands.

Why keep the ceremony when working alone? Because the reviewer-hat catches real defects (Session 11's seeded PR was not a parable), because the running project's history is **assessed evidence** in this programme, and because habits formed solo become the defaults you carry into teams.

#### Templates and the definition of ready

**Issue templates** make work requests complete at birth: a bug template asks for reproduction steps, expected vs actual, environment; a feature template asks for the problem, the proposal, acceptance criteria. **PR templates** pre-load the description structure of Worked example 11.3 (what / why / test). Templates are small markdown files in `.github/` — the repository documenting its own workflow, in the repository.

The **"definition of ready to code"** is the session's closing checklist — the state this repository must be in before feature work (GO103 onward) begins in earnest: protected `main`; templates in place; `env-check.sh` green on your machine; README's setup section sufficient for a stranger to reach a running skeleton; first PR merged through the full process. Today you build to that definition, item by item.

### Worked examples

#### Worked example 12.1 — The target structure

```
taskmanager/
├── README.md                  ← front door: purpose, setup, run, layout
├── LICENSE                    ← chosen deliberately (see theory)
├── .gitignore                 ← Go starter set (Session 10)
├── .github/
│   ├── pull_request_template.md
│   └── ISSUE_TEMPLATE/
│       ├── bug_report.md
│       └── feature_request.md
├── docs/
│   └── workflow-rules.md      ← your Session 11 checklist
├── tools/
│   └── env-check.sh           ← Session 6, maintained as the project gate
└── (GO101's CLI skeleton, landed by PR)
    ├── go.mod                 ← module …/taskmanager, go 1.27
    ├── cmd/…                  ← owned by GO101/GO103 — structure agreed, code theirs
    └── internal/…
```

Every entry is defensible in one sentence; if you cannot produce the sentence for a file, the file is in the wrong place. (The `go.mod` declares Go 1.27 — the programme pin, set properly by GO101's own sessions; GO102's concern is that it is committed, protected and reviewed like everything else.)

#### Worked example 12.2 — The two templates that matter most

PR template (`.github/pull_request_template.md`):

```markdown
## What
<!-- One or two sentences: what does this change do? -->

## Why
<!-- The problem or motivation. Link the issue: Closes # -->

## How tested
<!-- Commands run and results, including one failure-mode test. -->
```

Bug template (`.github/ISSUE_TEMPLATE/bug_report.md`), front-matter plus prompts:

```markdown
---
name: Bug report
about: Something behaves incorrectly
labels: bug
---
**What happened**
**What I expected**
**Steps to reproduce** (exact commands)
**Environment** (OS, `go version`, output of `tools/env-check.sh`)
```

Note the last line: the bug template **consumes** env-check's report. This is tooling composing — the environment gate you built in Session 6 becomes the standard environment statement for every future bug report, in this repo and, from next semester, the capstone's.

#### Worked example 12.3 — The milestone audit

The Week 2 milestone is assessed against a structural checklist; run it against your own repository before submission:

```sh
$ git ls-remote --heads origin            # branches exist remotely
$ git check-ignore -v .env taskmanager    # ignore contract holds
$ ./tools/env-check.sh; echo "exit: $?"   # the gate passes (from the repo root copy)
$ git log --oneline --graph --all | head  # first PR's merge shape is visible
```

plus three web checks on GitHub: protection rule on `main` (PR required, approval required, direct pushes blocked — test it by attempting a direct push and collecting the refusal), templates offered when opening a new issue/PR, and the merged PR's review thread readable. A checklist you run yourself, before an assessor does, is the professional version of proofreading.

### Guided lab (L12)

+ **Create and populate.** Create `taskmanager` on GitHub (private or public per programme instruction; empty — no template README). Clone it, and on a branch named `chore/repository-foundation`, add: README skeleton (purpose, setup-with-placeholders, run, layout), LICENSE, the `.gitignore` starter set, both templates, `docs/workflow-rules.md` (copied from your coursework repo), and `tools/env-check.sh` (copied; adjust its header comment to name this project).
  

> ***Guided lab.***
>
> `git status` shows exactly the intended set — no binaries, no `.env`, nothing accidental. If anything extra appears, your ignore contract or your staging discipline has a hole; find it now.


+ **Protection before content.** On GitHub, protect `main`: require a pull request, require one approval, dismiss stale approvals on new pushes, block force pushes. Prove the rule: attempt a direct push to `main` from a scratch clone and save the refusal message in your lab notes.

+ **Land the foundation by PR.** Open the PR for `chore/repository-foundation` using your own template (fill every section honestly — the "how tested" is Worked example 12.3's audit). Self-review the rendered diff. Merge it.

+ **Land GO101's skeleton by PR.** Take GO101's initial CLI skeleton exactly as that course delivered it, on `feature/cli-skeleton`, and land it through a second PR. Do not "tidy" GO101's code in transit — the seam between the courses is a contract: GO102 supplies repository and workflow; GO101 supplies the code.
  

> ***Guided lab.***
>
> Two PRs merged, both with descriptions in template shape; `main` contains the foundation and the skeleton; a direct push to `main` is refused by GitHub, and you have the refusal text to prove it.


+ **Tag the milestone.** Annotated-tag the resulting `main` as `v0.1.0` ("Block 1 milestone: repository and CLI skeleton"), push the tag, draft the release notes from the two PRs' descriptions.

### Practice exercises

+ **(core)** Write the README's setup section for real: starting from `git clone`, the exact commands a new machine needs (including running `tools/env-check.sh` first) to reach the skeleton running. Test it in a fresh clone in a different directory, following only your text.
+ **(core)** A teammate proposes committing the compiled `taskmanager` binary "so people can run it without Go". Write the repository-policy answer (two or three sentences) citing object-store permanence and Session 11's release mechanism as the correct channel.
+ **(stretch)** Labels with intent: design the repository's label set (type: bug/feature/chore; status: ready/in-progress/blocked; size: S/M/L) and write the one-paragraph guide in `docs/` for choosing them. Restraint is graded: more than ~12 labels is a smell.
+ **(stretch)** Draft the `feature_request.md` template to match the bug template's discipline, including an "acceptance criteria" section — and connect it, in your notes, to how GO103 will consume issues as work.

### Common errors and pitfalls

- **Initialising on GitHub with a template README, then fighting the first push.** Two unrelated root commits cannot fast-forward. Create the remote empty and push your history into it (Session 10) — or, if it happened, merge with `--allow-unrelated-histories` once, knowingly.
- **Protection configured after the first direct pushes.** The rule protects the future only. Set it before content lands (the lab's order is deliberate), and treat any unprotected window as an incident to note, not to hide.
- **Copying env-check.sh and letting it drift.** Two copies diverge silently. The coursework original is the draft; the running project's copy is the maintained one — state that in both headers, or keep one and reference it. Divergence discovered at the capstone is a self-inflicted wound.
- **"Placeholder" README sections that lie.** A setup section nobody has executed is fiction. Mark unexecuted steps as unverified, or execute them (Exercise 1). Documentation honesty is a rubric dimension of the project, not a nicety.

### Session summary

The running-project repository now exists as professional infrastructure: a front-door README, an ignore contract, templates that make issues and PRs complete at birth, a protected `main` that admits change only through reviewed pull requests, your environment gate versioned in `tools/`, and GO101's skeleton landed through that very process. Week 2 closes with workflow as structure; Week 3 changes subject entirely — to the network this repository's software will eventually serve over.


> ***Key points.***
>
> 
> - Structure: README (front door), `docs/`, `.github/` templates, `tools/` — every file defensible in one sentence.
> - Strategy: `main` always working; short-lived branches; PR-only admission; protection enforces it, willpower doesn't.
> - The seam: GO101 supplies code, GO102 supplies repository, workflow and environment gate. Neither "tidies" the other's half in transit.
> - Milestone test: two merged PRs, protection proven by a refused push, `v0.1.0` tagged, env-check green.
> 


### Recommended videos

- **Git Tutorial for Beginners: Mastering Git Essentials (the 80/20 of Git)** — Donn Felker (watch 1:16:26–1:21:12). https://www.youtube.com/watch?v=JOIL6gof2BA&t=3383s — The `.gitignore` section, including building one with gitignore.io, as you assemble the repository files. (Same course as Sessions 10–11, different sections.)
