## Chapter 9 — History: inspecting, undoing and recovering

### Objectives and time budget

**Session 9 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature labs L8, L9.**

By the end of this session you can:

- choose the correct undo tool for each level of commitment — working tree, index, local commit, shared commit — and state what each one destroys;
- explain `reset` (soft/mixed/hard), `restore`, `commit --amend` and `revert`, and why `revert` is the only history-safe inverse for shared work;
- use the reflog as a safety net to recover commits that no branch points at;
- perform archaeology with `blame`, `log -S` and `log -G`;
- run a `git bisect` to find the commit that introduced a defect, manually and scripted with `bisect run`.

**Deliverable:** `recovery-playbook.md` — symptom → tool → exact commands, written from recoveries you personally performed in the disaster circuit.

### Theory

#### The undo spectrum

Every undo question is really "how committed is the thing I want to undo?" The levels, from least to most committed, each with its tool:


| **State of the work** | **Tool** | **What it destroys** |
| --- | --- | --- |
| Edited, unstaged | `git restore <file>` | The edits. Irrecoverable — they were never stored. |
| Staged, uncommitted | `git restore --staged <file>` | Nothing: the change returns to the working tree, unstaged. |
| Committed, not pushed | `git reset` / `--amend` | See below — the commits leave the branch; objects survive. |
| Committed and shared | `git revert <commit>` | Nothing: a **new** commit applies the inverse change. |


`reset` moves the current branch pointer to an earlier commit, with three modes deciding the fate of the difference: `--soft` leaves everything staged (the commits dissolve back into the index); `--mixed` (the default) leaves changes in the working tree, unstaged; `--hard` **discards** the changes from index and working tree. The commits themselves are not deleted — they become unreferenced objects, which is where the reflog comes in.

`--amend` replaces the tip commit with a corrected one (message, content, or both). The replacement has a new hash, so **amend only commits nobody else has based work on**. The golden rule of rewriting: *history you alone hold is clay; history you have shared is concrete — use `revert`.*

#### The reflog: Git's memory of where pointers have been

Every time HEAD or a branch moves — commit, reset, merge, switch — Git appends to the **reflog**: `hash HEAD@{n}: action: detail`. Entries survive for 90 days by default. Since objects outlive their branch labels, a "lost" commit is almost always just an **unlabelled** commit, and the reflog holds its hash. Recovery is: find the hash, pin a branch on it (`git branch rescued <hash>`), done. This single mechanism is the antidote to Git fear (misconception 3 in the course design): deletion in Git is mostly **dereferencing**, and dereferencing is reversible.

#### Archaeology: blame and pickaxe

`git blame <file>` annotates each line with the commit, author and date that last touched it — for understanding **why** a line exists, not for shaming (the commit message is the explanation; blame is the index into it). `git log -S "text"` (the **pickaxe**) lists commits where the count of `text` changed — "when did this string enter or leave the codebase?" `-G` does the same with a regex over the diff. These two answer, in seconds, questions that otherwise become afternoon-long folklore expeditions.

#### Bisect: binary search over history

Given a known-good commit and a known-bad commit and a test that distinguishes them, `git bisect` checks out the midpoint, you run the test and say `good` or `bad`, and the range halves each step: ~10 steps for 1,000 commits. With `git bisect run ./test.sh`, the test's exit status (0 good, non-zero bad, 125 = skip) drives the search unattended. Bisect converts "it broke sometime last month" from a week of archaeology into an afternoon of arithmetic — provided your commits are small and each one builds, which is yet another dividend of Chapter 7's staging discipline.

### Worked examples

#### Worked example 9.1 — The reset disaster and the reflog rescue

Scenario: an accidental commit ("wip (accidental)") was thrown away with `git reset --hard HEAD~1`. The log now ends at the merge:

```sh
$ git log --oneline
4f7176a merge feature/title (combined title)
531947d retitle on main
```

The work looks gone. It is not. The reflog remembers:

```sh
$ git reflog
4f7176a HEAD@{0}: reset: moving to HEAD~1
3d99b54 HEAD@{1}: commit: wip (accidental)
4f7176a HEAD@{2}: commit (merge): merge feature/title (combined title)
531947d HEAD@{3}: commit: retitle on main
$ git branch rescued 3d99b54
$ git log --oneline rescued | head -3
3d99b54 wip (accidental)
4f7176a merge feature/title (combined title)
```

Read the reflog top-down as a diary: at `HEAD@{1}` the commit was **created**; at `HEAD@{0}` the reset moved away from it. Pinning a branch on `3d99b54` makes the commit a first-class citizen again — from here it can be merged, cherry-picked, or inspected at leisure. Nothing was recovered from a backup; it was never deleted.

#### Worked example 9.2 — Revert: undoing shared history, forward

A commit already pushed (`add temporary line`) must be undone. Rewriting it would rewrite every clone; instead:

```sh
$ git revert --no-edit HEAD
[main 58841e1] Revert "add temporary line"
 Date: Mon Nov 9 21:48:36 2026 +0000
 1 file changed, 1 deletion(-)
$ git log --oneline | head -3
58841e1 Revert "add temporary line"
30434a7 add temporary line
4f7176a merge feature/title (combined title)
```

Both commits remain in history — the audit trail shows the line arriving **and** being withdrawn, with the revert commit explaining itself. This is why revert is the shared-history tool: collaborator clones fast-forward cleanly onto it.

#### Worked example 9.3 — Scripted bisect

A practice repository has ten commits; a check script (`./test.sh`, exiting non-zero when the project's status wording is wrong — concretely, a file that should contain the word "open") began failing somewhere in the range. `git bisect run` drives itself:

```sh
$ git bisect start HEAD HEAD~9
$ git bisect run ./test.sh
Bisecting: 4 revisions left to test after this (roughly 2 steps)
[077463c…] commit 5: notes
running './test.sh'
Bisecting: 2 revisions left to test after this (roughly 1 step)
[26c90c4…] commit 7: tweak status wording
running './test.sh'
Bisecting: 0 revisions left to test after this (roughly 0 steps)
[1948954…] commit 6: notes
running './test.sh'
26c90c456704ed4dccc87bcad6d108f35f519831 is the first bad commit
    commit 7: tweak status wording
     check.sh | 2 +-
     1 file changed, 1 insertion(+), 1 deletion(-)
$ git bisect reset
```

Three checkouts for a ten-commit range (log₂10 ≈ 3.3), and the culprit is named with its diff statistics — commit 7 changed `check.sh` itself, altering what "correct" meant. (That the breakage is in the **test fixture** is the kind of finding bisect regularly produces in real life; the tool finds where behaviour changed, judgement decides where the bug lives.)

#### Worked example 9.4 — Blame as an index into intent

```sh
$ git blame --date=short notes.txt
^c15f6f6 (Ada Learner 2026-11-09 1) task manager notes
^c15f6f6 (Ada Learner 2026-11-09 2) line two
^c15f6f6 (Ada Learner 2026-11-09 3) line three
4a1fadae (Ada Learner 2026-11-09 4) line four
```

Lines 1–3 arrived with the root commit (`^` marks the boundary), line 4 with `4a1fada` — whose message ("extend notes") and diff are one `git show 4a1fada` away. Blame's output is a set of pointers to explanations, and the explanations live in commit messages: one more reason Session 11 will police message quality.

### Guided lab — the disaster-recovery circuit (L8)

Work in a **copy** of your practice repository. Six seeded mishaps; for each: state the symptom, choose the tool, recover, and record the playbook entry immediately. Your instructor seeds the exact commits; the recoveries are:

+ **Committed secret-shaped file.** A file containing `API_KEY=…` was committed two commits ago but never pushed. Remove it from history's tip **and** the index of history (instructor demonstrates `git filter-repo` awareness; your recovery: amend/soft-reset path as seeded), add the pattern to `.gitignore` (formalised in Session 10), and state the rule: a pushed secret is **rotated**, not merely removed.
+ **Wrong-branch commit.** A commit landed on `main` that belongs on a feature branch. Recover by branching at the commit, then resetting `main` back — using the reflog to prove nothing was lost.
+ **Bad merge.** A merged branch broke the tree. Undo with `git revert -m 1 <merge>` (the `-m` selects the parent line to keep) and explain why a plain revert refuses a merge commit.
+ **Lost commit after hard reset.** Worked example 9.1, performed by you, timed.
+ **Mangled working file.** Unstaged edits destroyed a file's good state. `git restore` — after first proving with `git stash` that there is a safer two-step when any doubt exists.
+ **Wrong message.** The tip commit's message says the opposite of what it does. `--amend` (unpushed), with the hash change observed and explained.

Then the **bisect hunt** (L9): reproduce Worked example 9.3 manually first (`bisect start/bad/good` by hand for three steps) before running the scripted version.


> ***Guided lab.***
>
> recovery-playbook.md holds six entries in symptom → tool → commands form, each initialled with the mishap's hash evidence; your manual bisect and scripted bisect name the same first-bad commit.


### Practice exercises

+ **(core)** A reset was run yesterday; the branch it removed was never written down. Reconstruct, from reflog alone, a written timeline of the last six HEAD movements in your practice repo, with hashes. At which entry would each of today's recoveries begin?
+ **(core)** Explain to a fictional teammate why `git push --force` after an amend is safe on **your own unshared feature branch** and a firing offence on `main`, using the object model (what happens to other clones' graphs).
+ **(core)** Use `log -S` on your practice repository to find when a chosen word (for example "Pro") entered and left the README across all branches. Report commits and interpret each.
+ **(stretch)** `git stash` in depth: stash with `-u` and `--keep-index`; apply vs pop; convert a stash into a branch (`git stash branch`). Write the playbook entry for "I need to switch branches but my tree is dirty and unfinished".
+ **(stretch)** Your reflog expires entries after 90 days and `git gc` eventually prunes unreferenced objects. Design the experiment that proves the grace period exists on your machine, and state what this implies for how **promptly** a rescue must happen.

### Common errors and pitfalls

- *`git reset --hard` as a universal undo.** It discards **uncommitted* work permanently — the one common operation in this chapter whose losses the reflog cannot heal, because the discarded edits were never objects. When in doubt, `git stash` first, or commit to a scratch branch.
- **Amending or rebasing pushed commits.** You create a parallel history; every collaborator's next pull becomes a conflict festival. Shared = revert. (Session 10 shows the rejection this eventually causes.)
- *Reverting a merge without `-m`.* Git refuses ("is a merge but no -m option was given") because "undo a merge" is ambiguous until you say which parent's line is the mainline you are keeping. The refusal is the lesson.
- **Hunting the reflog too late, or in the wrong clone.** Reflogs are local and per-clone, and entries expire. The rescue happens on the machine where the work was lost, soon.
- **Blame as accusation.** The author column is who **last touched** a line — often a reformatter, not the decision-maker. Follow through to the commit message before drawing conclusions about intent.

### Session summary

Undo is a spectrum indexed by commitment level: restore for the working tree, restore --staged for the index, reset/amend for your private commits, revert for shared ones. Objects outlive labels, so the reflog — Git's local diary of pointer movements — rescues nearly everything that was ever committed. Blame and the pickaxe turn history into an indexed archive, and bisect turns "it broke last month" into a logarithmic search with a scripted driver.


> ***Key points.***
>
> 
> - Working tree → `git restore`; index → `restore --staged`; private history → `reset`/`--amend`; shared history → `git revert` (merges need `-m 1`).
> - `--hard` discards uncommitted work forever. Everything **committed** is reflog-recoverable for ~90 days.
> - `git reflog` → find the hash → `git branch rescued <hash>`. That is the whole rescue.
> - `git bisect run ./test.sh` — exit status is the oracle; small, buildable commits make it fast.
> 


### Recommended videos

- **How to Undo Mistakes With Git Using the Command Line** — Tobias Günther (Tower) (≈30 min). https://www.youtube.com/watch?v=lX9hsdsAeTk — Watch the reflog section at 23:59 and "recovering deleted commits" at 24:38 before the disaster circuit; compare his undo taxonomy with this chapter's spectrum table.
