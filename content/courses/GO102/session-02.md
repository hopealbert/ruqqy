## Chapter 2 — Filesystem fluency and permissions

### Objectives and time budget

**Session 2 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab). Signature lab L1.**

By the end of this session you can:

- describe the filesystem as a single tree and use the standard directories (`/etc`, `/var`, `/home`, `/usr`, `/tmp`) without hesitation;
- copy, move, rename, create and delete files and directories fluently and safely with `cp`, `mv`, `mkdir -p` and `rm`;
- read any `ls -l` permission string, convert between rwx and octal notation in both directions, and set permissions with `chmod` (symbolic and octal) and ownership with `chown`;
- explain hard links vs symbolic links, and prove the difference with inode numbers;
- search the tree with `find` by name, type, size and age, and inspect files with `head`, `tail`, `less`, `wc`, `stat`, `du` and `file`.

**Deliverable:** a completed permissions worksheet — eight `chmod` cases, each predicted before it was run — and your lab log, committed.

### Theory

#### One tree, standard places

Everything on a Linux system lives in one tree under `/`. There are no drive letters; additional disks are **mounted** onto directories inside the same tree. The directories a backend developer actually meets:


| `/etc` | Configuration for the system and its services. Where a config file lives when a tutorial says "edit the config". |
| --- | --- |
| `/var` | Variable data: `/var/log` (logs — Session 3's raw material), caches, spool, and on many systems the data of databases and web roots. |
| `/home` | Users' home directories. Your work lives under `/home/<you>` (or `/Users/<you>` on macOS). |
| `/usr` | The bulk of installed software: `/usr/bin`, `/usr/local/bin` (locally installed tools — remember `ls is hashed (/usr/bin/ls)`). Read-only in spirit. |
| `/tmp` | Scratch space for temporary files. May be wiped at reboot; never keep anything precious here. |
| `/proc`, `/sys` | Not real files: windows into the kernel. Session 4 reads process information that ultimately comes from `/proc`. |


#### The permission model

Every file has an **owner** (a user), a **group**, and nine permission bits: read, write, execute — for each of owner, group, and everyone else ("other"). `ls -l` prints them as a ten-character string: one file-type character, then three triplets.

```
-rwxr-x---   1  root  nogroup  30  Nov  9 21:47  run.sh
└┬┘└┬┘└┬┘└┬┘
 │  │  │  └─ other: ---  (nothing)
 │  │  └──── group: r-x  (read, execute)
 │  └─────── owner: rwx (read, write, execute)
 └────────── type: - regular file (d = directory, l = link)
```

The same nine bits are written in **octal**: each triplet is a three-bit number — read = 4, write = 2, execute = 1, added together. `rwxr-x---` = 7, 5, 0 = mode **750**. Fluency target: read `-rw-r-----` and immediately say "640: owner reads and writes, group reads, others get nothing".

What the bits **mean** differs for directories, and this trips everyone:

- On a **file**: read = view contents, write = modify, execute = run as a program.
- On a **directory**: read = list names, write = create/delete/rename entries, execute = **traverse** — reach the files inside at all. A directory with read but no execute shows you names you cannot open; execute without read lets you open files whose names you already know. Services fail in production over exactly this: the classic is a web server user that cannot traverse a directory on the path to the file it serves.

`chmod` changes bits, in symbolic form (`chmod +x run.sh`, `chmod go-w file`, `chmod u=rw,go= file`) or octal form (`chmod 640 file`). `chown` changes owner/group and usually needs `sudo`. New files get their default mode from the process's **umask** — why fresh files are typically `644` and directories `755`.

Why a backend developer cares: your service will run as some user, read config and certificates, write logs and uploads, and bind ports. Half of "it works on my machine" deployment bugs are this table, encountered at 2 a.m. The other half is Session 3's logs and Week 3's networking.

#### Links: two kinds of "another name"

- A **hard link** is a second directory entry pointing at the same **inode** — the same underlying file data, with a link count. There is no "original": delete one name and the data survives while any name remains. Hard links cannot span filesystems and (for safety) cannot point at directories.
- A **symbolic link** (symlink) is a small file whose content is a path. It can point anywhere, including across filesystems and at directories — and it can dangle, pointing at something that no longer exists.

```sh
$ stat -c "%n %a %F" w1demo/*
w1demo/link.txt  777 symbolic link
w1demo/notes.txt 660 regular file
w1demo/run.sh    770 regular file
w1demo/sub       2770 directory
```

Note the symlink's own mode is always `777` and meaningless — access is governed by the target's permissions. `file` identifies types by content, not by name:

```sh
$ ln -s notes.txt w1demo/link.txt; file w1demo/*
w1demo/notes.txt: ASCII text
w1demo/run.sh:    Bourne-Again shell script, ASCII text executable
w1demo/link.txt:  symbolic link to notes.txt
```

#### Deleting is forever

`rm` unlinks. There is no trash can, no undo, and on a busy system the freed blocks are reused quickly. The safety habits are part of the skill: `rm -i` when learning, `ls` the exact pattern before `rm` with the same pattern, and never — ever — run a recursive delete against a path built from a variable you have not printed first. Session 6 turns this into script discipline.

### Worked examples

#### Worked example 2.1 — chmod, predicted then verified

Starting state:

```sh
$ ls -la w1demo
total 8
drwxrws--- 1 root nogroup   36 Nov  9 21:47 .
drwxrws--- 1 root nogroup 2092 Nov  9 21:47 ..
-rw-rw---- 1 root nogroup    6 Nov  9 21:47 notes.txt
-rw-rw---- 1 root nogroup   30 Nov  9 21:47 run.sh
drwxrws--- 1 root nogroup    0 Nov  9 21:47 sub
```

**Case: make the script executable.** Prediction: `chmod +x` adds execute for everyone who already has any access — owner and group here. Result:

```sh
$ chmod +x w1demo/run.sh
$ ls -l w1demo/run.sh
-rwxrwx--- 1 root nogroup 30 Nov  9 21:47 w1demo/run.sh
$ ./w1demo/run.sh
demo
```

**Case: tighten two files in octal.** Prediction: `640` = `rw- r-- ---`; `750` = `rwx r-x ---`.

```sh
$ chmod 640 w1demo/notes.txt; chmod 750 w1demo/run.sh; ls -l w1demo
total 12
lrwxrwxrwx 1 root nogroup  9 Nov  9 21:47 link.txt -> notes.txt
-rw-r----- 1 root nogroup  6 Nov  9 21:47 notes.txt
-rwxr-x--- 1 root nogroup 30 Nov  9 21:47 run.sh
drwxrws--- 1 root nogroup  0 Nov  9 21:47 sub
```

(The `s` in `drwxrws---` is the setgid bit on the directory — new files inherit the directory's group. You do not need it yet; noticing it is enough. The leading `l` and the `-> notes.txt` are how `ls` shows a symlink.)

#### Worked example 2.2 — Hard links share an inode; symlinks share nothing

```sh
$ ln w1demo/notes.txt w1demo/hard.txt; ls -li w1demo
total 16
964770 -rw-r----- 2 root nogroup  6 Nov  9 21:47 hard.txt
964804 lrwxrwxrwx 1 root nogroup  9 Nov  9 21:47 link.txt
964770 -rw-r----- 2 root nogroup  6 Nov  9 21:47 notes.txt
964785 -rwxr-x--- 1 root nogroup 30 Nov  9 21:47 run.sh
964766 drwxrws--- 1 root nogroup  0 Nov  9 21:47 sub
```

The first column is the inode number. `hard.txt` and `notes.txt` are the **same file** (inode 964770, link count 2): edit through either name and both change; the 6 bytes are stored once. The symlink has its own inode (964804) and stores only the text "notes.txt" — which is also why its size shows as 9.

#### Worked example 2.3 — find and friends

```sh
$ find w1demo -type f -name "*.txt"
w1demo/notes.txt
w1demo/hard.txt
$ du -sh w1demo; wc -l w1demo/notes.txt
12K	w1demo
1 w1demo/notes.txt
$ head -c 40 w1demo/notes.txt
hello
```

Three habits to copy: `find` predicates compose (`-type f -name "*.txt"`, and equally `-size +1M`, `-mmin -60` for "modified in the last hour"); the `*.txt` is **quoted** so the shell does not expand it first — `find` must do the matching, recursively; and `head -c` reads bytes, `-n` reads lines — know which you mean.

### Guided lab

+ **File surgery.** In a scratch directory, build this with `mkdir -p`, `touch`, `cp`, `mv`: `lab/{docs,src,logs}` with two files in each. Then: rename `docs` to `documentation`; copy (not move) the whole tree to `lab-backup`; verify with `ls -R` that both trees match.
  

> ***Guided lab.***
>
> `lab-backup/documentation`, `lab-backup/src` and `lab-backup/logs` all exist with the same files as the originals.


+ **The permissions worksheet (deliverable).** For each mode below: first **write down** the rwx string you predict, then run `chmod` on a test file and check with `ls -l`: 600, 644, 664, 700, 750, 755, 444, 000. For 444 and 000, also try to append to the file as its owner and record what happens (and why root, if you are root, ignores the lesson).

+ **Make it run.** Write a one-line script (`echo "it runs"`), try to execute it, read the error, fix it with `chmod +x`, run it again. Record the exact error message — it returns in Session 5 and Session 6.

+ **find drills.** Against your `~/go102` tree: all files modified in the last 24 hours (`-mtime -1`); all directories; anything larger than 1 MB (`-size +1M`); all `*.md` files, printing only their names into a sorted list.

+ **Inspect.** Pick the largest file you found and examine it with `file`, `stat`, `wc`, `head` and `tail`. In your lab log, write what each tool told you that the others did not.


> ***Guided lab.***
>
> Worksheet complete with predictions written **before** each run; you can convert 750, 640 and 664 to rwx strings from memory, and explain — out loud, without notes — why a directory needs execute permission before anything inside it can be reached.


### Practice exercises

+ **(core)** A web server runs as user `www-data`. Your site directory is owned by you with mode `750`, and the files are `640`. The server returns 403 for every page. Explain precisely which bit is missing, and give the minimal `chmod` that fixes it without opening the files to everyone.
+ **(core)** Predict, then verify: create a file, note its inode with `ls -i`, create a hard link and a symlink to it, then delete the original name. Which links still work, and why?
+ **(core)** Using `find`, produce a list of every `.log` file under `/var/log` (or your coursework tree if you lack permission) modified in the last 7 days, newest first — you may combine `find` with `ls` options; a pipe to `sort` is allowed but Session 3 will show you the cleaner way.
+ **(stretch)** Create a directory with mode `111` (execute only) containing a file whose name you know. Demonstrate that you can read the file but cannot list the directory. Then create the `333` case and demonstrate the opposite problem.
+ **(stretch)** Research with `man chmod`: what does `chmod g+s` do on a directory (you saw the `s` in this chapter's listing), and when is that exactly what a shared project directory wants?

### Common errors and pitfalls

- *`Permission denied` running your own script.* The execute bit is missing — the file exists and is readable, but the kernel will not run it. Fix: `chmod +x script.sh`, or run it as `bash script.sh` (which sidesteps the bit and is a useful diagnostic: if that works, it was permissions).
- **chmod 777 as a reflex.** It "works", and it also makes the file writable by every process and user on the machine. For a private key file, SSH will **refuse** to use it for exactly this reason (Session 5). Learn to compute the minimal mode instead.
- *`rm -rf` on the wrong path.* The delete is instant and silent. Print the path first (`echo rm -rf $DIR/`), or while learning, use `rm -ri`. A variable that is empty turns `rm -rf $DIR/` into `rm -rf /` — Session 6's `set -u` exists because of this exact accident.
- **Thinking a symlink copies the file.** Delete the target and the symlink dangles: `ls` shows it, opening it fails with `No such file or directory`. Check targets with `ls -l` or `readlink -f`.
- **Octal slips.** `chmod 750` and `chmod 0750` are the same; `chmod 75` is **not** — it is parsed as 075 → `rwxr-x` for... no: modes are right-aligned triplets, so `75` means `0075` = `---rwxr-x`. If a result surprises you, translate each triplet separately.

### Session summary

The filesystem is one tree with standard places; you now move through it fluently. Permissions are nine bits — owner/group/other × read/write/execute — readable as rwx strings and writable as three octal digits, with subtly different meanings on directories: execute is permission to reach inside. Hard links are extra names for one inode; symlinks are path-valued files that can dangle. Deletion is permanent, so it is done deliberately.


> ***Key points.***
>
> 
> - r=4, w=2, x=1 per triplet; 640 = `rw-r-----`, 750 = `rwxr-x---`. Compute the minimal mode; never reach for 777.
> - Directory execute = traverse. Most "the server can't read my file" bugs are a missing `x` on a directory above the file.
> - Hard link = same inode, same data. Symlink = a file containing a path. `ls -li` proves which you have.
> - `rm` has no undo. Look before you delete; quote your globs for `find`.
> 


### Recommended videos

- **Episode 05 | Linux for Beginners: Linux File Permissions Explained (rwx, chmod & stat)** — I2PS Engineering (≈7 min). https://www.youtube.com/watch?v=xzbJcvRZFvg — Watch how each rwx triplet maps to one octal digit before you start the predict-then-verify worksheet.
