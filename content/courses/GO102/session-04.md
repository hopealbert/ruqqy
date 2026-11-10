## Chapter 4 — Processes, environment and shell configuration

### Objectives and time budget

**Session 4 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab).**

By the end of this session you can:

- explain what a process is — PID, parent, state — and read `ps` output fluently, including the STAT column;
- run processes in the foreground and background, list jobs, and move processes between them;
- send signals (`TERM`, `KILL`, `HUP`, `STOP`/`CONT`) and choose the right one;
- distinguish shell variables from environment variables, export deliberately, and explain what a child process inherits;
- explain how `PATH` resolution works, repair a broken `PATH`, and write a documented personal startup file.

**Deliverables:** your documented startup file, committed; `processes.md` explaining three process states you observed yourself.

### Theory

#### A process is a program, running

A **program** is a file on disk. A **process** is that program loaded into memory and executing, with its own memory, open files, environment and identity. The kernel gives each process a **process ID** (PID) and records its **parent** (PPID) — the process that started it. Every process except PID 1 descends from another; when a parent dies, the orphan is adopted by PID 1 (or a nearby subreaper). Your shell is a process; every command you run is (usually) its child.

`ps` reports the process table. The columns you will actually use:


| `PID` / `PPID` | The process and its parent. Process tools address processes by PID. |
| --- | --- |
| `%CPU` / `%MEM` | Share of CPU time and of physical memory (RSS is the absolute resident size). |
| `TTY` | The controlling terminal; `?` means none — daemons and services live here. |
| `STAT` | State: `R` running/runnable, `S` sleeping (waiting for something — the normal state of most processes), `D` uninterruptible sleep (usually disk I/O), `T` stopped, `Z` zombie (finished, parent has not collected its exit status). Modifiers: `+` foreground, `l` multithreaded, `s` session leader. |
| `START` / `TIME` | When it started / total CPU time consumed. A process with huge TIME is burning CPU; one with none is waiting. |
| `COMMAND` | The command line. Your first clue to what a process **is**. |


#### Foreground, background, jobs

A **foreground** process owns your terminal: it reads your keystrokes, and Ctrl+C / Ctrl+Z reach it. Appending `&` starts a process in the **background** instead — the shell immediately returns a prompt and tracks the process as a **job**. `jobs` lists your shell's jobs, `fg %1` brings job 1 forward, `bg %1` resumes it in the background, and Ctrl+Z suspends the foreground process (state `T`) so you can do exactly that. Background is a property of how the shell manages the process, not of the process itself.

Two survival tools: `nohup command &` makes a process ignore the hangup signal so it survives your terminal closing, and `disown` removes a job from the shell's table for the same purpose. Your Go services will eventually run under a supervisor (GO205), but the mental model is this one.

#### Signals: the kernel's doorbell

A **signal** is a short message the kernel delivers to a process: "terminate", "stop", "your terminal went away". Programs can catch most signals and react — a well-behaved server catches `TERM` and shuts down cleanly, closing connections and flushing state. Two cannot be caught:


| **Signal** | **Number** | **Meaning and use** |
| --- | --- | --- |
| `TERM` | 15 | Default of `kill`. A polite request: shut down. The process may take seconds, or refuse by ignoring it. Always try this first. |
| `KILL` | 9 | `kill -9`. Uncatchable, immediate, brutal: no cleanup, no flush, sockets left to time out. The last resort — its overuse corrupts data and masks bugs. |
| `HUP` | 1 | "Hangup" — sent when the terminal closes. Many daemons instead treat it as "reload your configuration". |
| `INT` | 2 | What Ctrl+C sends. Interrupt the foreground process. |
| `STOP` / `CONT` | 19 / 18 | Freeze / resume a process (Ctrl+Z sends `TSTP`, a catchable cousin of STOP). |


`kill` sends signals by PID; `pkill` by name pattern. Learn the professional sequence: identify the PID (`pgrep -a`, `ps`), send `TERM`, **wait**, escalate to `KILL` only if it survives — and say why in your notes. `kill -9` as a first resort is the operational equivalent of pulling the plug.

#### Variables: shell-local vs environment

A shell variable (`NAME=ada`) exists only inside your current shell. An **environment variable** is one marked for export: it is copied into every child process at start. Children get a **copy** — they cannot modify yours, and changes they make die with them. This one-way inheritance explains a hundred mysteries: why a setting "didn't stick" (you set it in a subshell), and why programs you run cannot change your `PATH` for you.

Three consequences to internalise:

- `PATH` is an environment variable holding a colon-separated list of directories. When you type `ls`, the shell searches them **in order** and runs the first match. No match: `command not found`, exit status 127. An empty entry or `.` in `PATH` means "current directory" — a security hazard, which is why it is not there by default (and why you run your scripts as `./run.sh`).
- A child that changes directory does not affect your shell — the reason `cd` must be a builtin (Chapter 1), and the reason "activate" scripts for toolchains must be **sourced** (`. ./activate`) rather than executed.
- Programs read their configuration from the environment (`HOME`, `USER`, `LANG`, and application-specific variables). Twelve-factor services (GO106 onward) are configured almost entirely this way.

#### Startup files

When bash starts as a **login** shell it reads `~/.profile` (via `/etc/profile`); interactive non-login shells read `~/.bashrc`. Terminal emulators usually start login shells on macOS and non-login on Linux — the practical rule: put your interactive configuration (aliases, prompt, `PATH` additions) in `~/.bashrc`, and have `~/.profile` source it. **Scripts do not read either** (remember Session 1's shell-invocation lesson): a script that works interactively but fails from cron is usually missing a variable your startup file provided.

Your startup file is code that runs at every login. Keep it fast, guarded (only set things that exist), and commented — it is this session's deliverable precisely because a documented one is debuggable and a mysterious one is not.

### Worked examples

#### Worked example 4.1 — Watching a process live and end it politely

```sh
$ sleep 240 &
$ ps -o pid,ppid,stat,etime,cmd -p 106324
    PID    PPID STAT     ELAPSED CMD
 106324  106310 S          00:00 sleep 240
$ kill -TERM 106324
$ ps -p 106324
$ echo $?
1
```

Read the snapshot: PID 106324, parent 106310 (the shell), state `S` — sleeping, exactly as a `sleep` should be. After `TERM`, the process exits; a subsequent `ps -p` finds nothing and itself exits 1, which is how you **test** for a process in scripts. (`ps aux` on a real machine shows the same columns at system scale, plus `?` TTYs for daemons and `R` states for whatever is actively running; take a snapshot of your own machine in the lab and annotate three STAT values.)

#### Worked example 4.2 — Export, or the child sees nothing

```sh
$ NAME=ada
$ bash -c 'echo "NAME=[$NAME]"'
NAME=[]
$ export NAME
$ bash -c 'echo "NAME=[$NAME]"'
NAME=[ada]
```

Same shell, same variable — the child (`bash -c` starts a fresh bash) sees it only after `export`. Note that the child's `echo` proves inheritance happens at process start: nothing you do inside the child can reach back and change the parent's `NAME`.

#### Worked example 4.3 — Breaking and fixing PATH

```sh
$ PATH=/nonexistent
$ ls
bash: ls: command not found
$ echo $?
127
$ PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
$ ls /tmp > /dev/null; echo $?
0
```

Exit 127 is the shell's "command not found" status — worth memorising alongside "126 = found but not executable". Two subtleties: `echo` still worked with a broken `PATH` because it is a builtin; and the recovery required **knowing** a sane default `PATH` — write it in your notes today, not during the incident.

### Guided lab

+ **Process census.** Run `ps aux` and save the output to `ps-snapshot.txt`. Identify: PID 1; your shell; the highest-%CPU process; one process with TTY `?`; one with STAT containing `Z` if any exist. In `processes.md`, explain three STAT codes you actually observed, in your own words.
  

> ***Guided lab.***
>
> processes.md names three states with the actual lines from your snapshot as evidence.


+ **Job control drills.** Start `sleep 300` in the foreground; suspend it (Ctrl+Z); list jobs; resume it in the background; start a second `sleep` directly with `&`; bring the first forward; terminate it with Ctrl+C. Record the job numbers and states (`T`, running) at each step.

+ **Signal discipline.** Start `sleep 300 &`, note its PID, send `TERM`, and verify with `ps -p` that it is gone. Repeat with a process that **ignores** TERM — your instructor's variant is `bash -c 'trap "" TERM; sleep 300'` — observe that it survives, then escalate to `KILL` and note the STAT/behaviour difference. Write the sequence into `processes.md` as your personal runbook entry.

+ **Environment experiments.** Predict, then run: set a variable, open a **new terminal** — is it there? Export it in shell A, check in a child of A, then in terminal B. Conclude in one sentence each: what export controls, and what it does not.

+ **Write your startup file.** Add to `~/.bashrc` (each line commented): a `PATH` addition for a personal `~/bin` directory; three aliases you will genuinely use (for example `ll`, `gs` for git status, `..` for `cd ..`); a prompt that shows the current directory (and, as a placeholder comment, the Git branch — Session 7 will supply the real thing). Open a fresh shell and verify each line took effect.
  

> ***Guided lab.***
>
> A new terminal shows your prompt, resolves your aliases, and `echo $PATH` includes your `~/bin`. Every line of the file carries a comment a stranger could follow.


### Practice exercises

+ **(core)** A colleague says "the server is slow". Using only `ps` output fields, describe how you would distinguish "one process is consuming the CPU" from "many processes are waiting on disk" (which STAT and column tell you?).
+ **(core)** Why does `kill 106324` and `kill -TERM 106324` send the same signal, while `kill -9` is different in kind, not just degree? Answer in terms of what the **process** is allowed to do in each case.
+ **(core)** Your startup file sets `export EDITOR=vim` — but a script you run still opens `nano`. Give two distinct explanations consistent with this chapter, and a test for each.
+ **(stretch)** `pgrep -a sleep` vs `ps aux | grep sleep`: run both while several sleeps run. What does the `grep` pipeline show that `pgrep` does not, and why does it matter when the next step is `kill`?
+ **(stretch)** Investigate `$$` and `$!` in the bash manual. Use them to write a two-command sequence that starts a background `sleep`, prints its PID, and waits for it with `wait`, reporting its exit status.

### Common errors and pitfalls

- *Reaching for `kill -9` first.* The process never cleans up: lock files remain, sockets hang in TIME_WAIT, databases recover instead of closing. TERM first, wait, then KILL — and if you find yourself KILLing regularly, the bug is in the process, not the signal.
- **Killing the wrong PID.** PIDs are reused, and `pkill sleep` matches every sleep on the machine — including, in shared environments, other people's. Identify first (`pgrep -a`), kill precisely, verify after.
- **Expecting a child to configure your shell.** A script that ends with `export PATH=…` changed **its own** environment and exited. To change your shell, the file must be sourced (`. file`) — which is also why sourcing untrusted files is dangerous: they run **as** your shell.
- **Believing background means detached.** Close the terminal and a plain `cmd &` usually dies with it (`HUP`). For survival you need `nohup` or `disown` — or, in production, a supervisor rather than either.
- **Zombie panic.** A `Z` process is already dead; it consumes no CPU or memory beyond a table entry. You cannot kill it — you signal or restart its **parent**, which is failing to collect it. The zombie is a symptom; the parent is the bug.

### Session summary

A process is a running program with a PID, a parent, a state and an environment. You inspect with `ps`, manage with jobs and signals — TERM politely, KILL as the uncatchable last resort — and configure through variables that only reach children when exported. `PATH` is an ordered search list whose failure mode is exit 127, and your startup file is the code that shapes every shell you open; it deserves comments.


> ***Key points.***
>
> 
> - STAT tells the story: `R` running, `S` sleeping (normal), `D` disk-bound, `T` stopped, `Z` zombie — blame the parent for zombies.
> - Signals: TERM (15, polite, catchable) before KILL (9, uncatchable, no cleanup). Identify the PID first; verify after.
> - Variables are shell-local until `export`; children inherit a copy at birth and can never write back.
> - Exit 127 = command not found; check `PATH`. Exit 126 = not executable; check permissions (Chapter 2).
> 


### Recommended videos

- **Linux Processes For Complete Beginners (In 9 Minutes)** — StackMonsters (≈9 min). https://www.youtube.com/watch?v=yDuMaZAn44k — Watch the signals section at 3:01–3:59 (SIGTERM vs SIGKILL) and the STAT/zombie section at 7:35–8:35 against your own `ps` snapshot.
