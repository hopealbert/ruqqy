## Chapter 10 — GitHub and the remote workflow

### Objectives and time budget

**Session 10 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L10.**

By the end of this session you can:

- explain remotes and remote-tracking branches, and what `origin` actually is (a nickname, not a place);
- distinguish clone, fetch, pull and push as graph operations — in particular why **pull is fetch plus integrate**, and why fetch-first is the professional default;
- authenticate to GitHub over SSH with the key pair from Session 5 and prove the authentication works;
- explain a non-fast-forward rejection and resolve a two-clone divergence by fetching, inspecting and integrating;
- write a correct `.gitignore` for a Go project and prove it with `git status` and `git check-ignore`.

**Deliverable:** your coursework repository live on GitHub, cloned and pushed over SSH, with a verified `.gitignore`; `remotes.md` explaining fetch vs pull in your own words with one diagram.

### Theory

#### A remote is a bookmark; origin is a nickname

A **remote** is a name your repository keeps for another repository's URL. `origin` is the conventional name for the remote you cloned from — a convention so strong that tooling assumes it, but still just a string in `.git/config`. A repository can have several remotes (your fork, the upstream original, a colleague's), each with its own URL — for GitHub, usually the SSH form `git@github.com:<user>/<repo>.git`.

For every remote branch, your repository maintains a **remote-tracking branch** — `origin/main` — a read-only label recording where `origin`'s `main` was **the last time you asked**. It is a cache of someone else's state, updated only by `fetch` and `push`. Half of remote confusion dissolves once you hold this clearly: `origin/main` is not the remote's main; it is your **memory** of it, and it ages.

#### The four operations as graph synchronisation


| `git clone <url>` | Copy the repository, register the source as `origin`, create remote-tracking branches for all its branches, check out the default branch. The only operation that creates the relationship. |
| --- | --- |
| `git fetch` | Download new objects and move the remote-tracking labels to match the remote **now**. Touches nothing of yours: not your branches, not your working tree. Always safe, always free of surprises. |
| `git pull` | `fetch` + integrate: merge (default) or rebase the fetched branch into your current branch. Convenient, and capable of producing merges or conflicts you did not schedule. This is misconception 2's correction: pull is not "download the latest"; it is download **and change my branch**. |
| `git push` | Upload your objects and ask the remote to move its branch to your commit — accepted only if that move is a **fast-forward** on the remote (Chapter 8's shape). Otherwise: rejected, and correctly so — accepting would discard the other line of work. |


The fetch-first habit follows directly: `fetch`, then inspect (`git log HEAD..origin/main`, `git diff`, the graph), then integrate on purpose (`merge` or `rebase`), then `push`. You will do exactly this in the lab, under a manufactured divergence, until it is boring. Boring is the goal.

#### Authentication to GitHub over SSH

GitHub needs to know who is pushing. Over HTTPS that is a token typed or cached; over SSH it is Session 5's key pair: you register the **public** key on your GitHub account (Settings → SSH and GPG keys), and every push proves possession of the private key without transmitting it. `ssh -T git@github.com` is the acceptance test — GitHub answers with your username and (deliberately) no shell. From here on, this programme uses SSH remotes exclusively: one key, configured once, no token prompts.

Note what authentication is **not**: it is not encryption of the code in transit's only job — SSH also gives you that — and it is not authorisation. A registered key proves the account; repository permissions decide what the account may do.

#### .gitignore: the contract of what never enters history

`.gitignore` lists path patterns Git should not track: build outputs, local configuration, secrets. Rules that matter: patterns are matched per directory level (a root `.gitignore` applies everywhere below); a leading `/` anchors to the file's directory; `*` globs; a trailing `/` matches directories only; `!` negates. Two costs of getting it wrong: **under**-ignoring commits noise or, in the worst case, credentials (Session 9's disaster — a pushed secret must be **rotated**, since history remembers); **over**-ignoring silently swallows a file a teammate needs, surfacing weeks later as "works on my machine". The verification tools are `git status` (an ignored file simply never appears as untracked) and `git check-ignore -v <path>` (names the exact pattern and line responsible).

A Go project's starter set: the compiled binary/module outputs, `*.test`, coverage output, editor files (`.idea/`, `.vscode/` — a matter of team taste), local environment files (`.env`, `*.local`), and operating-system litter (`.DS_Store`). Session 12 puts this exact file into the running-project repository.

#### What GitHub adds

GitHub is a remote with a society attached: issues (tracked work), pull requests (Session 11 — proposed graph changes with review), Actions (automation on push), and access control. The Git layer underneath is exactly this chapter; nothing about fetch/push changes because a web UI exists. Keep the layers straight and GitHub outages, migrations and mirrors stay boring — it is, at the protocol level, another remote.

### Worked examples

The outputs below are real, captured on a two-clone simulation using a local bare repository as the stand-in remote. The mechanics, messages and graph behaviour are byte-identical to GitHub's; only the URL differs (`/path/remote.git` here, `git@github.com:…` there) — GitHub runs the same software on the other end of the same protocol.

#### Worked example 10.1 — Divergence and the non-fast-forward rejection

Clone A pushes a commit. Clone B, unaware, commits locally too and pushes:

```sh
$ git push origin main
To /tmp/remotesim/remote.git
 ! [rejected]        main -> main (non-fast-forward)
error: failed to push some refs to '/tmp/remotesim/remote.git'
hint: Updates were rejected because the tip of your current branch is behind
hint: its remote counterpart. If you want to integrate the remote changes,
hint: use 'git pull' before pushing again.
```

The rejection is Chapter 8's rule enforced by the remote: B's tip is not a descendant of the remote's tip, so accepting B's push would **delete** A's commit from the branch. Git refuses to lose work. Note the hint prescribes `pull`; you will instead do the same thing knowingly, in two steps.

#### Worked example 10.2 — Fetch, inspect, integrate, push

```sh
$ git fetch origin
From /tmp/remotesim/remote
   aecdc6c..76f98d9  main       -> origin/main
$ git log --oneline --graph --all
* f1c7cde B local commit
| * 76f98d9 Add notes
|/
* aecdc6c Initial README
$ git status -sb
## main...origin/main [ahead 1, behind 1]
```

Fetch moved only the memory (`origin/main` → `76f98d9`); B's branch is untouched, and the graph shows the truth: diverged, one each, common ancestor `aecdc6c`. Status condenses it: `[ahead 1, behind 1]`. Now integrate deliberately:

```sh
$ git merge origin/main
Merge made by the 'ort' strategy.
 notes.md | 1 +
 1 file changed, 1 insertion(+)
 create mode 100644 notes.md
$ git push origin main
push after merge: OK
```

The merge commit makes B's tip a descendant of both lines; the push is now a fast-forward on the remote and is accepted silently. (A rebase of B's commit onto `origin/main` would achieve the same acceptability with a linear graph — the choice is a team policy decision, formalised in Session 11; the non-negotiable part is **fetch and inspect before integrating**.)

#### Worked example 10.3 — Proving .gitignore

```sh
$ cat .gitignore
taskmanager
*.local
.env
$ git check-ignore -v .env app.local
.gitignore:3:.env	.env
.gitignore:2:*.local	app.local
$ git status --short
?? .gitignore
```

`check-ignore -v` names the file, line and pattern that caught each path — the difference between "Git is ignoring my file somehow" and a verifiable claim. And status shows only `.gitignore` itself as untracked: `.env` and `app.local` exist on disk but are invisible to Git, exactly as contracted.

### Guided lab

+ **GitHub account and key.** Create the account if needed; add your Session 5 public key (Settings → SSH and GPG keys → New SSH key — paste the `.pub` file's single line). Verify from your terminal: `ssh -T git@github.com` answers with your username. Record the expected output shape in `remotes.md` (GitHub refuses shell access by design; the greeting **is** the success signal).
  

> ***Guided lab.***
>
> `ssh -T git@github.com` greets you by username. If it asks about authenticity, that is Session 5's first-connection prompt — verify, then accept.


+ **Publish the coursework repo.** Create an empty repository on GitHub (no README — your history already has one), add it as `origin` with its SSH URL, and push: `git remote add origin git@github.com:<you>/go102-coursework.git`, `git push -u origin main`. The `-u` sets the **upstream** — the default remote branch your `pull`/`push` refer to — which is why later pushes need no arguments.

+ **Two-clone divergence (L10).** Clone your own repository a second time into a scratch directory. Reproduce Worked example 10.1 exactly: commit in clone A, push; commit different content in clone B, push, collect the rejection. Then resolve it the professional way (fetch, graph, merge, push) — and once more on a fresh divergence using `git pull` instead, comparing the outcome graphs. Write up the difference in `remotes.md`.

+ **The ignore file.** Add the Go `.gitignore` starter set to your coursework repo; create decoy files (`.env`, a dummy binary named as your project, an `*.local` file) and prove each is ignored via `check-ignore -v` and `status`. Commit the `.gitignore`.


> ***Guided lab.***
>
> Your coursework repository is browsable on GitHub with history intact; both clones agree on the final graph; `.env` sits on your disk, ignored, uncommitted, and proven so.


### Practice exercises

+ **(core)** In `remotes.md`, draw the graph for Worked example 10.2 at three instants: before fetch, after fetch, after merge — labelling `main`, `origin/main` in both clones and the remote's `main`. One diagram per instant; arrows for every pointer move, named by the command that moved it.
+ **(core)** `git remote -v` shows two lines per remote (fetch and push). Construct a scenario in this programme where the two URLs should **differ**, and one where a second remote (`upstream`) earns its place. (Session 11's fork workflow is fair game as a forward pointer — describe, do not build.)
+ **(core)** A teammate's push is rejected as non-fast-forward and they ask whether `--force` is "the fix". Write the two-paragraph answer you would want to receive: what force would do to the remote graph, and the exact fetch-inspect-integrate sequence instead.
+ **(stretch)** `git fetch --prune`: a branch was deleted on GitHub but your `origin/<branch>` label lingers. Explain, from the remote-tracking model, why fetch alone keeps it and what prune changes; demonstrate on your simulation or GitHub repo.
+ **(stretch)** Upstream tracking deep-dive: `git branch -vv` shows each branch's upstream and ahead/behind counts. Cause a branch to have **no** upstream, observe how bare `git push` behaves, and document the `push.default` setting that governs it.

### Common errors and pitfalls

- **Pulling as a reflex.** Blind `git pull` on a diverged branch manufactures merge commits (or conflicts) at moments not of your choosing. Fetch, look, **then** integrate. Pull is a convenience for the already-understood case.
- *Believing `origin/main` is live.* It is a cached label, stale the moment a teammate pushes. Any sentence beginning "but origin/main says…" must be preceded by a fetch.
- **Force-pushing shared branches.** `--force` tells the remote to discard its graph position. On `main` this rewrites every collaborator's baseline (Session 9's concrete). Force has legitimate uses on **personal** branches; `push --force-with-lease` (which refuses if the remote moved unexpectedly) is the only acceptable spelling there.
- **HTTPS remote with a password prompt that never works.** GitHub no longer accepts account passwords for Git operations — the prompt wants a personal access token. Switching the remote to SSH (`git remote set-url origin git@github.com:…`) ends the whole category of problem, and is this programme's standard.
- **Ignoring files already tracked.** `.gitignore` only affects **untracked** files; a committed `.env` stays tracked until `git rm --cached` removes it from the index — and from history only with Session 9's heavier machinery. Ignore first, commit second.

### Session summary

A remote is a named URL; `origin/main` is your cached memory of its state, refreshed by `fetch` — the only routine operation that changes nothing of yours. Pull is fetch plus integration; push is accepted only as a fast-forward, and its rejection is Git protecting the other line of work. SSH keys from Session 5 authenticate you to GitHub with nothing typed and nothing reusable in transit, and `.gitignore` — proven with `check-ignore`, not hoped — keeps secrets and build noise out of history from the start.


> ***Key points.***
>
> 
> - fetch = update your memory (`origin/*`). pull = fetch + integrate into your branch. push = accepted only if fast-forward.
> - Rejected push? Fetch, draw the graph, integrate (merge or rebase), push again. Never force a shared branch.
> - `ssh -T git@github.com` is the authentication acceptance test; SSH remotes only, from here on.
> - `.gitignore` ignores only the untracked; verify with `git check-ignore -v` and `git status`.
> 


### Recommended videos

- **Git Tutorial for Beginners: Mastering Git Essentials (the 80/20 of Git)** — Donn Felker (≈1 h 58 in total; watch 1:21:12–1:32:38). https://www.youtube.com/watch?v=JOIL6gof2BA&t=3383s — Remotes, `git remote add`, pushing, then fetch vs pull at 1:31:45–1:32:38, matching this chapter's fetch-first doctrine.
