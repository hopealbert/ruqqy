## Chapter 7 — The Git mental model

### Objectives and time budget

**Session 7 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L6.**

By the end of this session you can:

- explain Git as a content-addressed store of snapshots — blobs, trees, commits, tags — addressed by hash;
- describe the three areas (working tree, index, repository) and state precisely what `add`, `commit`, `status` and `diff` each move or compare;
- explain `HEAD` and branches as movable pointers to commits, and what a commit actually contains;
- inspect any object with `git cat-file` and verify a hand-drawn object graph against the real one;
- stage **part** of your work (including a preview of `git add -p`) so a commit contains exactly one idea.

**Deliverable:** `git-model.md` — the object-graph diagram of your own repository (at least five commits), with one paragraph explaining what the staging area is for.

### Theory

#### Why version control, and why this model matters

You already have a coursework repository (Session 1's three verbatim commands). Today you learn what those commands **did**. This matters beyond curiosity: every frightening Git situation — conflicts, lost work, detached HEADs — is a simple consequence of the model below, and every recovery in Session 9 is mechanical once the model is clear. Developers who memorise commands panic; developers who hold the model improvise correctly.

Git's core idea: **every commit is a complete snapshot of the whole project tree**, stored efficiently, and identified by a hash of its contents. Not a diff — a snapshot. (Storage reuses unchanged parts, which is why this is not as expensive as it sounds; see blobs below.)

#### The four object types

Everything in `.git/objects` is one of four types, each stored under the SHA-1 hash of its content (content-addressing: the name **is** the content's fingerprint — the same idea as Session 5's checksums, doing a different job).


| **Blob** | The contents of one file — just bytes. A blob does not know its own filename. |
| --- | --- |
| **Tree** | One directory: a list of (mode, type, hash, name) entries pointing at blobs and subtrees. This is where filenames live. |
| **Commit** | A tree hash (the snapshot), parent commit hash(es), author and committer with timestamps, and the message. |
| **Tag** (annotated) | A named pointer to a commit, with its own message — Session 11's releases. |


Consequences worth memorising: identical file contents anywhere in history are stored **once** (same hash, same blob). Renaming a file changes a tree, not a blob. And a commit's hash covers its tree, parents and message — change any of them and every descendant hash changes, which is why rewriting shared history is disruptive (Session 9).

#### The three areas


| **Area** | **What it is** | **Commands that touch it** |
| --- | --- | --- |
| Working tree | The files on disk that you edit. | your editor; `git restore` overwrites from the index |
| Index (staging area) | A single file (`.git/index`) holding the snapshot **proposed for the next commit**. | `git add` copies working-tree content in; `git commit` seals it |
| Repository | The object database and refs under `.git`. | `git commit` writes objects and moves the branch |


The index is the answer to the misconception this course is required to kill: **"the staging area is pointless ceremony."** Because the next commit is assembled in the index, you can commit **part** of your working tree — fix A staged, experimental B left on disk — producing small, reviewable, revertible history. `git add -p` goes further and stages individual **hunks** of one file. Professional history is written at the index, not at the commit.

The three `diff` directions map exactly onto the areas: `git diff` compares working tree → index (what you have **not** staged); `git diff --cached` compares index → HEAD (what the next commit **will** contain); `git diff HEAD` compares working tree → HEAD (everything).

#### HEAD and branches: pointers, all the way down

A **branch** is a file under `.git/refs/heads/` containing one commit hash — 41 bytes. Creating a branch is writing that file; that is why branches are nearly free in Git and expensive in systems that copy trees. **HEAD** is a pointer to "what you have checked out": usually a symbolic ref to a branch (`.git/HEAD` contains `ref: refs/heads/main`), so committing writes the commit, then advances the branch HEAD names. The notorious **detached HEAD** is simply HEAD pointing directly at a commit instead of a branch — commits made there are real but unlabelled, and unlabelled commits are what the reflog rescues (Session 9).

A commit, then, contains: a tree, its parents, authorship, and a message. It does **not** contain a branch name, a diff, or any notion of "the files that changed" — that is always computed by comparing trees.

### Worked examples

All output below is from a small practice repository with a `notes.txt` file; hashes will differ on your machine, shapes will not.

#### Worked example 7.1 — Reading a commit from the inside

```sh
$ git log --oneline
4a1fada extend notes
c15f6f6 add notes file
$ git cat-file -t HEAD
commit
$ git cat-file -p HEAD
tree f64c726418e3ceda816e7a7ec3e96be1554aa471
parent c15f6f614316b37a55d6803208c500cc0505bfd6
author Ada Learner <ada@example.com> 1794218520 +0000
committer Ada Learner <ada@example.com> 1794218520 +0000

extend notes
$ git cat-file -p HEAD^{tree}
100644 blob 2e7b5b23dcd20a6f009f2e3a4261c86784ddac34	notes.txt
```

There is the whole model in one screen: the commit names a **tree**; the tree names a **blob** and supplies the filename the blob lacks; the commit's `parent` chains history. `HEAD^{tree}` means "the tree of the commit HEAD points at". The blob's hash, `2e7b5b2…`, is the hash of the file's **contents** — run `git hash-object notes.txt` and compare.

#### Worked example 7.2 — One file, three areas, two diffs

With one line staged and a further line left unstaged in the same file:

```sh
$ git diff            # working tree -> index: what is NOT staged
diff --git a/notes.txt b/notes.txt
index eb66acc..0b15163 100644
--- a/notes.txt
+++ b/notes.txt
@@ -3,3 +3,4 @@ line two
 line three
 line four
 staged change
+unstaged change
$ git diff --cached   # index -> HEAD: what the next commit WILL contain
diff --git a/notes.txt b/notes.txt
index 2e7b5b2..eb66acc 100644
--- a/notes.txt
+++ b/notes.txt
@@ -2,3 +2,4 @@ task manager notes
 line two
 line three
 line four
+staged change
```

The two diffs **partition** the work: "staged change" appears in `--cached` (and as context in the first), "unstaged change" only in the first. Read the blob hashes in the `index` lines — `2e7b5b2` is the committed blob from Example 7.1, `eb66acc` the staged one, `0b15163` the working-tree version. Three versions of one file, three hashes, zero mystery.

### Guided lab

+ **Build five commits.** In your coursework repository, make five small commits (a notes file growing line by line is ideal). Use `git status` before every `add`, and `git diff --cached` before every commit — this pre-commit review is a professional habit, not a lab chore.
  

> ***Guided lab.***
>
> `git log --oneline` shows five commits with distinct, honest messages.


+ **Draw, then verify (L6).** On paper or in a diagram tool, draw your object graph: five commit boxes, each pointing to its tree, trees pointing at blobs, parents chained. Then verify every claim with `git cat-file -p` on the real hashes and correct the drawing. Save the final diagram plus a one-paragraph "what the staging area is for" as `git-model.md` and commit it.
  

> ***Guided lab.***
>
> Every hash in your diagram resolves with `cat-file`, and at least one blob is shared between two trees (an unchanged file) — find it and mark it.


+ **Partial staging.** Edit two widely separated places in one file. Run `git add -p` and stage only the first hunk (`y`/`n` per hunk; `s` splits). Prove with `git diff` and `git diff --cached` that the hunks are in different areas, then commit and confirm `git show` contains only the staged hunk.

+ **The clean status.** Finish with `git status` reporting a clean tree — and be able to explain, for each of the three areas, what "clean" asserts about it.

### Practice exercises

+ **(core)** Using only `cat-file`, answer for your own repository: how many distinct blobs exist in HEAD's tree? Which files share a blob (identical content)? What is the tree hash of the root commit, and how do you know it has no parent?
+ **(core)** Explain, in writing inside `git-model.md`, why `git commit --amend` changes the commit's hash even if you only edit the message. Which field of the commit object changed, and what happens to descendants? (Do not amend anything yet — Session 9 owns the consequences.)
+ **(core)** Stage a change, then run `git status` and annotate its output: for each line, name the two areas being compared. Repeat with an unstaged change in a **different** file so both sections appear at once.
+ **(stretch)** `git count-objects -v` reports your object database's size. Make ten commits each changing one line of a 1,000-line file and re-measure. Why did the repository **not** grow by 1,000 lines per commit? (Snapshots, but deduplicated — explain precisely.)
+ **(stretch)** `git hash-object -w` writes a blob without a commit. Write one, then construct by hand (with `git update-index --cacheinfo` or `git mktree`) a tree containing it. This is the plumbing layer every porcelain command is built on.

### Common errors and pitfalls

- **Committing the whole working tree by reflex** (`git add .; git commit`). The commit bundles the fix, the experiment and the debug print into one unreviewable lump. Stage deliberately; review `git diff --cached` before sealing.
- **"Git lost my file" — it was never staged or committed.** Git protects exactly what entered the object database. Untracked, unstaged work has no safety net; commit early on a branch rather than hoarding changes in the working tree.
- **Believing branches contain commits.** A branch is one hash in a small file; deleting a branch deletes the **label**, not the objects (Session 9 exploits this). Conversely, two branches can point at the same commit — that is normal, not corruption.
- *Reading `git diff` when you meant `--cached`.* After `git add`, plain `git diff` goes quiet and beginners conclude their change vanished. It moved areas. Know which comparison you are asking for.
- **Treating the hash as a version number.** Hashes are unordered content fingerprints: `4a1fada` is not "later than" `c15f6f6` in any arithmetic sense. Order comes from the parent chain, not the names.

### Session summary

Git is a content-addressed snapshot store: blobs hold contents, trees hold names, commits hold a tree plus parents plus a message, and hashes name everything by content. Work flows working tree → index → repository, and the index — far from ceremony — is what makes partial, reviewable commits possible. Branches and HEAD are pointers; commits contain no diffs; nothing here is magic, and Session 9's recoveries will all be corollaries.


> ***Key points.***
>
> 
> - Blob = contents, tree = directory listing, commit = tree + parents + message. Hash = content fingerprint.
> - Three areas: working tree, index, repository. `git diff` = worktree→index; `--cached` = index→HEAD.
> - A branch is a 41-byte file containing a hash. HEAD points at a branch (or, detached, at a commit).
> - `git cat-file -p <hash>` is the ground truth. When confused, inspect objects, not documentation.
> 


### Recommended videos

- **How Git Actually Works (Visually Explained)** — Under The Stack (≈9 min). https://www.youtube.com/watch?v=qE8P6YCxjOo — Watch 00:48–02:51 (blobs, the index, trees, commits) against the objects you inspect with `git cat-file` in the lab.
