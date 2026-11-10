## Chapter 8 — Branching and merging

### Objectives and time budget

**Session 8 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L7.**

By the end of this session you can:

- explain a branch as a movable pointer and predict what `git switch` and `git merge` will do to the graph **before** running them;
- distinguish fast-forward from three-way merges and state the condition that produces each;
- explain what a merge commit is and read `git log --graph --oneline --all` fluently;
- dissect a conflict: read the markers as two labelled proposals against a common ancestor, resolve it, and complete the merge;
- abort a merge cleanly when a resolution goes wrong.

**Deliverable:** a practice repository whose history demonstrably contains all three merge shapes, with prediction-vs-outcome notes in `branching.md`.

### Theory

#### Branches are pointers; merging is graph surgery

From Chapter 7: a branch is a file containing a commit hash. Creating one is free; switching moves HEAD and rewrites the working tree to match the target snapshot; committing advances the current branch's pointer. Nothing is copied. The expense of branching in older systems (directory copies, server round-trips) is why their users branch rarely and merge in fear; in Git the cost model inverted, and the professional workflow — a short-lived branch per change, merged and deleted — follows from the arithmetic.

**Merging** branch B into your current branch asks: produce a state that contains both lines of work. Git answers with one of two shapes, determined entirely by the graph:

- **Fast-forward.** If your current commit is a direct ancestor of B (you have not diverged), there is nothing to combine: Git simply slides your branch pointer forward to B's commit. No new commit is created. The history stays a straight line.
- **Three-way merge.** If both branches have advanced since their common ancestor, Git compares three snapshots — ancestor, yours, theirs — and combines them: changes made on only one side are taken; changes made identically on both sides are taken once; only **overlapping, different** changes to the same lines need a human. The result is sealed in a **merge commit**: an ordinary commit object with **two parents**.

#### Conflict anatomy

A conflict is not corruption; it is Git declining to guess. When the same lines changed differently on both sides, Git leaves the file in a state that shows its working:

```
<<<<<<< HEAD
# My Task Manager
=======
# Task Manager Pro
>>>>>>> feature/title
```

Read it as two labelled proposals. Between `<<<<<<< HEAD` and `=======`: your current branch's version. Between `=======` and `>>>>>>> feature/title`: the incoming branch's version. (`git config merge.conflictStyle zdiff3` additionally shows the ancestor's version between the markers — worth enabling once you are fluent.) Resolving means editing the file to the **correct final content** — which may be either side, a combination, or something new — deleting every marker, staging the file, and committing to complete the merge. `git merge --abort` returns the whole operation to its pre-merge state, and is a legitimate, shame-free move whenever a resolution starts to sprawl.

Why "three-way" matters for reading conflicts: a line changed on only one side merges silently even if the **file** changed on both. Most merges of actively developed code are therefore automatic; conflicts concentrate exactly where two people made **semantic** claims on the same lines — which is why they deserve human attention rather than either-side reflexes.

#### Predicting with the graph

The professional habit this session installs: before every merge, sketch or print the graph (`git log --graph --oneline --all`), state aloud which shape will result and why, then run the merge and compare. Prediction turns surprises into information. If you cannot predict, you have found a gap in your Chapter 7 model — repair it now, on a practice repository, rather than in Session 9's disaster circuit or, worse, on the running project.

### Worked examples

One practice repository grows through all three shapes. README work happens on branches; `notes.txt` history is Chapter 7's.

#### Worked example 8.1 — Fast-forward: the pointer slides

```sh
$ git switch main
$ git merge feature/readme
Updating 4a1fada..32ce23b
Fast-forward
 README.md | 12 ++++++++++++
 1 file changed, 12 insertions(+)
 create mode 100644 README.md
```

`main` had not moved since `feature/readme` branched, so the merge is a pointer slide from `4a1fada` to `32ce23b`. Note what is absent: no merge commit, no "Merge" message. The graph before and after differs only in where the `main` label sits.

#### Worked example 8.2 — Three-way, clean: both sides moved, different lines

```sh
$ git merge feature/licence
Auto-merging README.md
Merge made by the 'ort' strategy.
 README.md | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
$ git log --graph --oneline --all | head -7
*   4c5c15c Merge branch 'feature/licence'
|\
| * 8c6804b change licence on branch
* | f4e4045 improve tagline on main
|/
* 32ce23b add readme on feature branch
```

Both branches changed README.md — but in different places (tagline vs licence line), so the three-way merge combined them without asking. The graph shows the diamond: divergence at `32ce23b`, two parallel commits, and the merge commit `4c5c15c` rejoining them with two parents. `ort` is simply the default merge strategy's name.

#### Worked example 8.3 — The engineered conflict, resolved

Both branches now edit the **same** line — the title:

```sh
$ git merge feature/title
Auto-merging README.md
CONFLICT (content): Merge conflict in README.md
Automatic merge failed; fix conflicts and then commit the result.
```

The file contains the markers shown in the theory section: `# My Task Manager` (HEAD) against `# Task Manager Pro` (feature/title), over a body both sides left alone. The correct resolution here is a **combination** neither side wrote: `# My Task Manager Pro`. Edit, remove every marker, then:

```sh
$ git add README.md
$ git commit            # completes the merge with the prepared message
$ git log --graph --oneline --all | head -12
*   4f7176a merge feature/title (combined title)
|\
| * c5f2fd4 retitle on branch
* | 531947d retitle on main
|/
*   4c5c15c Merge branch 'feature/licence'
```

The session's full history now contains all three shapes in one graph: a fast-forward at the base, a clean diamond, and a conflicted diamond — which is precisely the deliverable's checklist.

### Guided lab

Work in a **fresh** practice repository (`merge-lab`), not your coursework repo. For each merge: write the prediction in `branching.md` **first**.

+ **Fast-forward.** Commit on `main`; branch `feature/a`; two commits on the branch; switch back; predict; merge. Verify no merge commit exists (`git log --oneline` count).
+ **Clean three-way.** Branch `feature/b`; commit on the branch touching one file; commit on `main` touching another (or a distant part of the same file); predict; merge; verify the diamond with `--graph`.
+ **Engineered conflict.** Branch `feature/c`; both sides change the same first line differently; predict the conflict **message**; merge; resolve by combination; complete; graph it. Then repeat once more and this time resolve with `git merge --abort` halfway, confirming `git status` is clean and the graph unchanged.
  

> ***Guided lab.***
>
> branching.md contains three predictions written before their merges, each marked correct or corrected-in-red-ink; the practice history shows one fast-forward, one clean diamond, one conflicted diamond.


+ **Marker reading.** Re-open your conflicted file from step 3 (it is in the merge commit's parents). Identify, in writing: ancestor lines, HEAD proposal, incoming proposal, and the sentence you wrote as the resolution. If you cannot reconstruct the ancestor, enable `zdiff3` and redo a conflict to see it inline.

### Practice exercises

+ **(core)** A colleague merges and says "Git created a commit I didn't ask for." Using graph shapes, explain when Git creates a merge commit and when it does not, and how `--no-ff` changes the fast-forward case. Why might a team **require** `--no-ff` for feature branches?
+ **(core)** Two branches change the same file but different functions. Predict the outcome; then make it happen and verify. Now both change the same **line** to the **same** text. Predict again — most beginners get this one wrong — and verify.
+ **(core)** During a conflicted merge you realise the entire merge was a mistake (wrong branch). Recover without committing anything, and prove from `git status` and the graph that the repository is exactly as it was before `git merge` was typed.
+ **(stretch)** `git log --graph` on a repository with an **octopus** merge (three parents — create one by merging two branches at once). Why does Git refuse octopus merges when any conflict exists?
+ **(stretch)** Merge conflicts in **binary** files (two versions of an image) cannot be line-merged. Reproduce one and document the resolution workflow Git forces on you (`--ours`/`--theirs` checkout), and why Session 12's repository rules keep generated binaries out of Git entirely.

### Common errors and pitfalls

- **Resolving by deleting markers only.** If you remove `<<<<<<<`, `=======`, `>>>>>>>` but keep both sides' text concatenated, the file "resolves" and is wrong. A resolution is an editorial decision about final content; the markers are scaffolding, not the task.
- *`git add` on a file that still contains markers.* Git will happily commit them (it does warn in `git status` as `both modified` until staged). Grep for `<<<<<<<` before completing any merge; make it a reflex.
- **Merging in the wrong direction.** `git merge feature/x` merges **into your current branch**. Check `git branch --show-current` (or your prompt) before merging, especially after several switches.
- **Fear of --abort.** A merge in progress is a state, not a commitment. Aborting is free and total; struggling through a bad resolution to avoid "wasting" the merge is how broken trees get committed.
- **Long-lived branches.** The longer branches diverge, the more same-line collisions accumulate. This chapter's mechanics explain the workflow rule you will apply from Session 11: small branches, merged promptly.

### Session summary

Branches are movable pointers; merges are determined by graph shape. Ancestor → fast-forward, pointer slides, no commit. Diverged → three-way merge against the common ancestor, sealed in a two-parent merge commit; only same-line divergence needs you. Conflicts are labelled proposals, not damage, and `--abort` is always available. Predict before you merge, and the graph will never surprise you.


> ***Key points.***
>
> 
> - Fast-forward = your commit is an ancestor of theirs; Git slides the pointer. Otherwise: three-way merge, two parents.
> - Conflict markers: `<<<<<<< HEAD` yours, `=======`, `>>>>>>> branch` theirs. Resolution = final content, markers deleted, file staged, merge committed.
> - `git log --graph --oneline --all` before and after every merge. Predict, run, compare.
> - `git merge --abort` restores the pre-merge state exactly. Use it without hesitation.
> 


### Recommended videos

- **How Git Actually Works (Visually Explained)** — Under The Stack (≈9 min). https://www.youtube.com/watch?v=qE8P6YCxjOo — Watch 05:24–07:12 only: fast-forward merges, three-way merges and conflicts, animated against this chapter's graph shapes. (Same video as Session 7, different sections.)
