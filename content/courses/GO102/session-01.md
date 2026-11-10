## Chapter 1 — The terminal and the shell

### Objectives and time budget

**Session 1 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab).**

By the end of this session you can:

- explain what a terminal, a shell and a kernel each are, and which of them you are actually talking to when you type;
- take any command line apart into command, options and arguments;
- move around the filesystem with `pwd`, `ls` and `cd`, using absolute and relative paths, `~`, `.` and `..`;
- get help from the system itself, with `man` pages and `--help`, instead of searching the web first;
- explain what an exit status is and read it with `$?`.

**Deliverable:** your course directory tree, and `session01-notes.md` recording ten commands and what each does.

### Theory

#### Three programs, not one

When you "open the terminal", three separate pieces of software cooperate, and confusing them causes real misunderstandings later (especially in Session 5, where you run a shell on a **different** machine through your terminal).

- The **terminal emulator** is a window. It draws characters, handles fonts, copy and paste, and scrollback. It runs no commands itself. Examples: GNOME Terminal, iTerm2, Windows Terminal, the terminal inside VS Code.
- The **shell** is a program that reads the lines you type, interprets them, and runs other programs on your behalf. In this programme the shell is **bash**. `zsh` (the macOS default) is an acceptable substitute; every script in this pack is bash.
- The **kernel** is the operating system core. It owns processes, files, memory and the network. The shell asks the kernel to start programs; programs ask the kernel for everything else.

Why this matters to a backend developer: your Go services will run on servers with no terminal window at all. The shell — reached over SSH — is the primary interface to those machines. The command line is not a nostalgic preference; on a production server it is the only interface there is.

```sh
$ echo $SHELL
/bin/bash
$ bash --version | head -1
GNU bash, version 5.2.21(1)-release (x86_64-pc-linux-gnu)
```

Some commands are not separate programs at all — the shell itself provides them, because they must change the shell's own state. `cd` is the classic case: a child process cannot change its parent's working directory, so the shell has to do it itself.

```sh
$ type cd
cd is a shell builtin
$ type ls
ls is hashed (/usr/bin/ls)
```

("Hashed" means the shell has remembered where it found `ls` last time, in `/usr/bin` — command lookup and `PATH` get their full treatment in Session 4.)

#### The anatomy of a command line

Every command line has the same grammar:

```
command  [options]  [arguments]
```

- The **command** is the program (or builtin) to run: `ls`, `cp`, `grep`.
- **Options** (flags) modify how it behaves. Short options use one dash and can be bundled: `ls -la` is `ls -l -a`. Long options use two dashes: `ls --all`. Some options take a value: `head -n 5 file`, `grep --file=patterns.txt`.
- **Arguments** are what the command acts on — usually files or text.

Options are conventions, not laws: most Unix tools follow them, a few famously do not, and the same letter can mean different things to different programs (`-r` is "recursive" to `cp` but "reverse" to `sort`). This is why the next skill — asking the tool itself — matters more than memorising flags.

#### Paths and the working directory

The filesystem is one tree, rooted at `/`. Every process has a **current working directory**, and the shell is a process, so your shell always has one. Paths come in two forms:

- **Absolute paths** start at the root: `/home/you/go102/week1`. They mean the same thing from anywhere.
- **Relative paths** are resolved from your working directory: `week1/notes.md`, `../week2`. `.` means "this directory", `..` means "the parent", and `~` is shorthand for your home directory (the shell expands it before the program runs).

Most beginner confusion at the command line is path confusion: a file "not existing" almost always means "not existing **by that name from here**". `pwd` and `ls` are the cure, and you will use them constantly.

#### Getting help from the system itself

Two built-in sources, in the order professionals reach for them:

+ `--help` — a compact usage summary most tools print. One screen, the common options, no prose.
+ `man <command>` — the manual page: complete, structured (NAME, SYNOPSIS, DESCRIPTION, OPTIONS, EXAMPLES, sometimes more), and occasionally terse to the point of hostility. Navigate with the arrow keys and `q` to quit; search inside with `/word`.

A useful habit: when a tutorial tells you to run a command with flags you do not recognise, read the one-line `--help` description of each flag before running it. It takes twenty seconds and converts cargo-culting into understanding.

#### Exit status: the shell's return value

Every program that finishes reports an **exit status**: a number from 0 to 255. Zero means success. Non-zero means failure, and the specific number carries meaning defined by the program (you will meet `curl`'s exit codes in Week 3 and `grep`'s in Session 3). The shell stores the last command's status in the special variable `$?`.

This is not trivia. Exit status is how scripts make decisions (Session 6), how CI systems decide whether your build passed, and how the marker of this course's practical exams will check your work. Shells do not raise exceptions; they return numbers.

#### Quoting, briefly

The shell rewrites your line before any program sees it: it splits on spaces, expands `*` patterns and `$variables`, and removes quotes. One consequence to learn now: anything with spaces — a file name, a sentence — must be quoted to survive as one argument.

```sh
$ touch my notes.txt     # creates TWO files: my  and  notes.txt
$ touch "my notes.txt"   # creates ONE file: my notes.txt
```

Full quoting discipline is Session 3 and Session 6 material; for now, quote anything containing a space.

### Worked examples

#### Worked example 1.1 — Orientation: where am I, what is here

```sh
$ pwd
/home/you/go102
$ ls -la
total 0
drwxrwx---  3 root root 100 Nov  9 21:58 .
drwxrwxrwt 21 root root 860 Nov  9 21:58 ..
drwxrwx---  3 root root  60 Nov  9 21:58 course
-rw-rw----  1 root root   0 Nov  9 21:58 notes.md
-rw-rw----  1 root root   0 Nov  9 21:58 session01-notes.md
$ ls -l course
total 0
drwxrwx--- 2 root root 40 Nov  9 21:58 week1
```

Read the long listing column by column (Session 2 takes it apart fully): permissions, link count, owner, group, size in bytes, modification time, name. Two entries are special: `.` is the directory itself and `..` its parent — they exist in every directory, which is why `cd ..` always works. The `-a` flag is what makes hidden files (names starting with `.`) appear; without it, `ls` skips them.

#### Worked example 1.2 — Reading exit status

```sh
$ true
$ echo $?
0
$ false
$ echo $?
1
$ ls /definitely/not/here
ls: cannot access '/definitely/not/here': No such file or directory
$ echo $?
2
```

`true` and `false` are real programs that exist purely to return 0 and 1. Note two things. First, `$?` is overwritten by **every** command — including the `echo` that reads it, which is why scripts capture it into a variable immediately when it matters. Second, failure has flavours: `false` fails with 1, `ls` on a missing path with 2. Humans read the error message; programs read the number. Both were produced.

#### Worked example 1.3 — Asking the tool

```sh
$ ls --help | head -8
Usage: ls [OPTION]... [FILE]...
List information about the FILEs (the current directory by default).
Sort entries alphabetically if none of -cftuvSUX nor --sort is specified.

Mandatory arguments to long options are mandatory for short options too.
  -a, --all                  do not ignore entries starting with .
  -A, --almost-all           do not list implied . and ..
```

(The machine this was captured on trims the listing; yours will show the same text.) `head` limits the output to the first lines — you will build pipelines like this deliberately in Session 3. For the full manual: `man ls`. On macOS some tools are BSD variants with thinner `--help`; `man` is the reliable route there.

### Guided lab

Work through these steps in order. Create everything under a fresh directory, for example `~/go102`.

+ **Build the course tree.**
  ```sh
  mkdir -p ~/go102/week1 ~/go102/week2 ~/go102/week3 ~/go102/week4
  mkdir -p ~/go102/coursework
  cd ~/go102
  ls -R | head -20
  ```
  

> ***Guided lab.***
>
> You should see the four week directories and `coursework`, listed by `ls -R` (recursive). If `mkdir -p` complained, you mistyped a path — read the error, fix the path, rerun.


+ **Navigation drills.** From `~/go102`, reach `week3` four ways: `cd week3`; `cd ~/go102/week3`; `cd ../week3` (from `week2`); `cd -` (back to the previous directory). After each, prove where you are with `pwd`.

+ **Man-page questions.** Using only `man ls` and `ls --help`, answer in your notes: Which flag sorts by modification time? Which flag shows sizes in human-readable units? Which flag lists one entry per line? (Answers: `-t`, `-h`, `-1` — verify them against the pages, do not trust this parenthesis.)

+ **Exit-status hunt.** Run five commands of your choosing, one of which must fail. After each, record the command and its `$?` in `session01-notes.md`.

+ **Initialise the coursework repository (use only — Git is taught in Week 2).** Run these three commands verbatim inside `~/go102/coursework`; understanding comes in Session 7.
  ```sh
  git init
  git add .
  git commit -m "Coursework repository initialised"
  ```
  If Git asks who you are, set your identity once — you will meet this again properly in Session 7:
  ```sh
  git config --global user.name "Your Name"
  git config --global user.email "you@example.com"
  ```

+ **Write the deliverable.** In `~/go102/coursework/session01-notes.md`, record ten commands you used today, one line each: the command, and in your own words what it does. Commit the file with the same three-command pattern (add, commit) — verbatim is fine.


> ***Guided lab.***
>
> Final checkpoint: `ls ~/go102` shows `week1`–`week4` and `coursework`; `session01-notes.md` exists inside `coursework` with ten commands; you can state, without notes, the difference between a terminal, a shell and a kernel.


### Practice exercises

+ **(core)** Repeat Worked example 1.2, but predict each exit status aloud **before** pressing Enter. Then find a command that fails with a status other than 1 or 2, and record what the number means (its `--help` or man page will usually say).
+ **(core)** Create a directory whose name contains a space, put a file in it, and list it — first without quotes (watch it fail), then with. Write one sentence in your notes explaining what the shell did differently.
+ **(core)** Using only `man`, find out what `ls -d` does and why `ls -d */` is a common idiom. Demonstrate both in a directory with subdirectories.
+ **(stretch)** Find three shell builtins using `type` (candidates: `cd`, `echo`, `export`, `history`). For one of them, explain why it **must** be a builtin and could not be an external program.
+ **(stretch)** `man man` — read the section on how manual pages are organised into numbered sections. Why does `man printf` sometimes show you the C library function instead of the command, and how do you ask for the command's page?

### Common errors and pitfalls

- *`No such file or directory` for a file you can "see".* You are not where you think you are. Run `pwd`, then `ls`, then use the name exactly as `ls` prints it — including case. Linux names are case-sensitive: `Notes.md` and `notes.md` are different files.
- *Typing the `$` prompt into the command.* Transcripts in this pack (and everywhere) show a leading `$` to mark the prompt. Do not type it; `bash: $: command not found` is the tell-tale.
- *`cd` into a file.* `cd notes.md` fails with `Not a directory`. `cd` only accepts directories; use `cat` or your editor to look **into** a file (Session 2).
- *Reading `$?` after another command ran.* Every command overwrites it. `ls missing; echo done; echo $?` reports the status of the second `echo`'s predecessor — always capture immediately.
- **Spaces in names without quotes.** The shell splits first and asks questions later. Quote the whole path: `cd "week 1"` — or better, name your own directories without spaces, as this course does.

### Session summary

The terminal is a window; the shell is the program that interprets your lines; the kernel does the real work. Command lines have a stable grammar — command, options, arguments — and the system itself documents every tool via `--help` and `man`. Every command reports success or failure as a number, 0 or non-zero, readable in `$?`. Paths are absolute or relative to your working directory, and most beginner grief is path confusion, cured by `pwd` and `ls`.


> ***Key points.***
>
> 
> - Terminal ≠ shell ≠ kernel. The shell (bash) is your interface to servers; learn it properly.
> - `man` and `--help` are the primary documentation. Check them before searching.
> - Exit status: 0 = success, non-zero = failure, each program defines its own codes. `$?` reads the last one — immediately, or not at all.
> - `.` is here, `..` is the parent, `~` is home. Quote anything containing a space.
> 


### Recommended videos

- **Every Linux Command You Actually Need** — Cloud Explainers (≈11 min). https://www.youtube.com/watch?v=BcaoTwHAoPQ — Watch the ten command groups; notice how pipes (5:17), permissions (6:21) and processes (7:45) — this week's coming topics — appear as one fluent vocabulary.
