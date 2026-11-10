## Chapter 6 — Shell scripting for developers

### Objectives and time budget

**Session 6 of 24 · 2 hours (≈35 minutes theory, ≈85 minutes lab). Signature lab L5.**

By the end of this session you can:

- write a bash script with correct structure: shebang, comments, `chmod +x`, and a clear contract (inputs, outputs, exit status);
- use variables with quoting discipline, positional parameters (`$1`, `$#`, `$@`), conditionals, `for`/`while` loops and functions;
- explain `set -euo pipefail` flag by flag — and the important case where you deliberately do **not** use `-e`;
- treat exit codes and error messages as a script's public contract, and debug with `bash -x`;
- judge when a shell script is the wrong tool and the job belongs in a real language (in this programme: Go).

**Deliverable:** `env-check.sh` — a working, commented environment-check script, demonstrated passing on your machine. It is reused by the course project (Part A) and by the Semester 1 running project, so it is worth building properly.

### Theory

#### From commands you type to programs you keep

A shell script is a text file of commands the shell executes in order. Everything from Sessions 1–5 applies unchanged; scripting adds **reuse**, **decisions** and **consequences**. Three structural elements are non-negotiable:

+ The **shebang** — `#!/usr/bin/env bash` as the very first line — tells the kernel which interpreter runs the file when you execute `./script.sh`. Without it, direct execution is undefined behaviour across shells.
+ **Execute permission** — `chmod +x` (Chapter 2). A script you run as `bash script.sh` does not need it; a script you run as `./script.sh` does.
+ A **contract** — a header comment stating what the script does, what it expects, and what its exit statuses mean. Future you, at 2 a.m., is the audience.

#### Variables and quoting discipline

Assignment has **no spaces** around `=`: `name=value`. Reading is `$name` or `${name}` (the braces disambiguate: `${name}_suffix`). The discipline that prevents most script bugs:

- **Quote every expansion** — `"$name"`, `"$@"`, `"$(command)"` — unless you deliberately want word-splitting. Unquoted, a variable containing spaces or globs explodes into multiple arguments (Chapter 1's quoting seed, now with consequences).
- **Single quotes** are literal: `'$HOME'` is dollar-H-O-M-E. **Double quotes** allow expansion. Choose per intent.
- Command substitution `$(...)` captures a command's stdout: `today=$(date +%F)`. The legacy backtick form exists in old scripts; write `$(...)`.

Positional parameters address the script's own arguments: `$0` the script's name, `$1`, `$2`, … its arguments, `$#` their count, `"$@"` all of them, each preserved as a separate word. `shift` discards `$1` and renumbers. Argument-count checks (`[ $# -ne 2 ]`) with a usage message are the script equivalent of input validation — GO103 will call this the same habit in Go.

#### Conditionals, loops, functions

Tests use `[ ... ]` (POSIX form) or `[[ ... ]]` (bash form: safer with unset variables and pattern matching; this pack uses `[[ ]]` in new code and `[ ]` where portability matters). String tests: `=`, `!=`, `-z` (empty), `-n` (non-empty). Numeric: `-eq -ne -lt -le -gt -ge` — note that `<` inside `[ ]` means redirection, which is why the letter forms exist. File tests: `-e` exists, `-f` file, `-d` directory, `-x` executable — Chapter 2's world, testable.

Loops: `for x in list; do … done`, `for f in *.log` (glob expansion does the listing), `while read -r line; do … done < file` for line-wise processing. Functions are defined `name() { …; }`, take their own positional parameters, and return status with `return n`. Functions plus a `main`-style flow at the bottom is as much structure as a shell script should carry; past ~200 lines or any real data structures, you have outgrown the medium (see the boundary below).

#### set -euo pipefail — and the deliberate exception

Unexamined scripts fail silently and continue, compounding damage. Four settings harden them:


| `set -e` | Exit at the first command that fails (with honourable exceptions: conditions, `&&`/`\|\|` lists). Stops error cascades — and makes genuinely-optional failures fatal if you forget to guard them with `\|\| true`. |
| --- | --- |
| `set -u` | Error on expanding an **unset** variable. Turns typos and empty variables into immediate, loud failures — remember Chapter 4's `rm -rf $DIR/` horror: with `-u`, an empty `DIR` never reaches `rm`. |
| `set -o pipefail` | A pipeline's status is the **last failing** stage's, not the last stage's. Without it, `failing-cmd \| head` reports success — Chapter 3's pipelines, made honest. |
| `set -x` | Not a hardening flag but the debugger: trace every command (after expansion) to stderr. Run `bash -x script.sh`, or toggle inside with `set -x` / `set +x` around a suspicious region. |


**The deliberate exception:** the worked example below uses `set -u` but **not** `set -e`. An environment **check** must run every check and report all failures — exiting at the first one would defeat its purpose. Instead it counts failures and converts the count into the exit status at the end. Knowing when **not** to apply a rule, and being able to say why, is the difference between discipline and ritual. (The script also omits `pipefail`: its pipelines are guarded by the checks themselves. In your own scripts, default to all three unless you can articulate the exception, as here.)

#### Exit codes are the contract

A script's outputs are its stdout report **for humans** and its exit status **for machines**: callers, cron, CI and other scripts branch on the number, never on parsing prose. Conventions: 0 = success; 1 = the script's own "checks failed / invalid result"; 2 = usage error (wrong arguments), inherited from Unix practice; anything else, documented in the header. Error messages go to **stderr** (Chapter 3) so stdout stays machine-clean.

#### The honest boundary

Shell is glue: orchestrating programs, files and processes. It is the wrong tool for complex data structures, heavy text parsing beyond `awk`'s reach, arithmetic precision, concurrency, or anything needing tests and types. This programme's answer to "this script is becoming a program" is Go — GO103 starts next block. A 30-line script is an asset; a 600-line one is a liability with a shebang.

### Worked examples

#### Worked example 6.1 — env-check.sh, in full

This is the session's build: a script that verifies a machine is ready for the programme — Go present and new enough, Git present and configured, the Week 3–4 tools (`curl`, `dig`, `jq`, `openssl`) present, and TCP port 8080 free for the field-kit server. It is printed in full because it is a deliverable you will adapt, not a fragment.

```sh
#!/usr/bin/env bash
# env-check.sh — GO102 Session 6: verify this machine is ready for the
# Go Backend Engineering Curriculum. Prints a pass/fail report and exits
# non-zero if anything required is missing.
set -u

failures=0

pass() { printf 'PASS  %s\n' "$1"; }
fail() { printf 'FAIL  %s\n' "$1"; failures=$((failures + 1)); }

# check_tool NAME — passes when NAME resolves on PATH, printing its version.
# Tools disagree about how to report a version (--version, version, -v),
# so try each in turn and take the first that answers.
check_tool() {
  local name="$1" ver=""
  if command -v "$name" >/dev/null 2>&1; then
    ver="$("$name" --version 2>/dev/null | head -n 1)"
    [ -z "$ver" ] && ver="$("$name" version 2>/dev/null | head -n 1)"
    [ -z "$ver" ] && ver="$("$name" -v 2>&1 | head -n 1)"
    pass "$name found: $ver"
  else
    fail "$name not found on PATH"
  fi
}

echo "== GO102 environment check =="

# Go: present, and at least the programme's pinned minor line.
if command -v go >/dev/null 2>&1; then
  goversion="$(go version | awk '{print $3}')"
  pass "go found: $goversion"
  case "$goversion" in
    go1.2[7-9]*|go1.[3-9]*) pass "go version is current enough ($goversion)" ;;
    *) fail "go version $goversion is older than the programme pin (go1.27)" ;;
  esac
else
  fail "go not found on PATH"
fi

check_tool git
check_tool curl
check_tool dig
check_tool jq
check_tool openssl

# Git identity: commits need a name and email.
if [ -n "$(git config --global user.name 2>/dev/null)" ] && \
   [ -n "$(git config --global user.email 2>/dev/null)" ]; then
  pass "git identity configured ($(git config --global user.name))"
else
  fail "git identity missing: set user.name and user.email"
fi

# Port check: the field-kit server needs 8080 free (or already ours).
if ss -tln 2>/dev/null | grep -q ':8080 '; then
  fail "port 8080 is already in use"
else
  pass "port 8080 is free"
fi

echo "=============================="
if [ "$failures" -gt 0 ]; then
  echo "RESULT: $failures check(s) failed"
  exit 1
fi
echo "RESULT: all checks passed"
```

Line-by-line, the decisions worth stealing:

- `command -v name` tests resolvability on `PATH` without running the tool — the right existence probe (better than `which`, which is an external command with its own quirks).
- `check_tool` hides the version-report mess: tools genuinely disagree (`--version`, `version`, `dig -v` writes to stderr), so the function tries each spelling and takes the first non-empty answer. **This** is what functions are for in shell: quarantining irregularity.
- The Go version test uses a `case` pattern rather than string comparison, because versions are not numbers (`go1.9` > `go1.27` lexically). GO103 will meet this again as semver discipline (Session 11).
- Every check is independent; failures accumulate in a counter; the final block converts the counter into the contract: exit 0, or exit 1 with a count.
- `>/dev/null 2>&1` silences probes whose output is noise here — Chapter 3's redirection, used with intent.

#### Worked example 6.2 — The script running: pass, then fail

On a correctly set-up machine (this capture is from the pack's own verification run; tool versions will differ on yours, verdicts should not):

```sh
$ ./env-check.sh
== GO102 environment check ==
PASS  go found: go1.27.3
PASS  go version is current enough (go1.27.3)
PASS  git found: git version 2.43.0
PASS  curl found: curl 8.5.0 (x86_64-pc-linux-gnu) libcurl/8.5.0 OpenSSL/3.0.13 zlib/1.3 brotli/1.1.0 zstd/1.5.5 libidn2/2.3.7 libpsl/0.21.2 (+libidn2/2.3.7) libssh/0.10.6/openssl/zlib nghttp2/1.59.0 librtmp/2.3 OpenLDAP/2.6.10
PASS  dig found: DiG 9.18.39-0ubuntu0.24.04.8-Ubuntu
PASS  jq found: jq-1.7
PASS  openssl found: OpenSSL 3.0.13 30 Jan 2024 (Library: OpenSSL 3.0.13 30 Jan 2024)
PASS  git identity configured (Ada Learner)
PASS  port 8080 is free
==============================
RESULT: all checks passed
$ echo $?
0
```

Now break the machine — remove Go from `PATH` for one run — and the contract holds: the report keeps going, exactly one `FAIL` appears, and the exit status tells the truth to any caller:

```sh
$ PATH=/usr/bin:/bin ./env-check.sh; echo "exit: $?"
== GO102 environment check ==
FAIL  go not found on PATH
PASS  git found: git version 2.43.0
...
RESULT: 1 check(s) failed
exit: 1
```

(The `dig` and `openssl` version strings print empty in that stripped-`PATH` run — the version **probe** relies on tools the stripped path hides, a wart recorded honestly here: the check verdicts were still correct. Spotting such warts in your own scripts, in review, is Session 11's skill arriving early.)

### Guided lab

Build the script in stages; run it after each stage. Do not type it all and debug the whole.

+ **Stage 1 — skeleton.** Shebang, header comment, `set -u`, a `pass`/`fail` pair, one real check (Git identity). `chmod +x`, run, deliberately unset your Git name in a subshell context (`git config --global --unset user.name` — restore it afterwards!) and watch the FAIL path fire.
  

> ***Guided lab.***
>
> Both paths verified: pass on your real config, fail when the identity is removed — and the exit status differs accordingly.


+ **Stage 2 — functions.** Add `check_tool` exactly as in the worked example and call it for `git`. Then for all five tools. If a version string comes out empty, debug **that tool's** spelling with `bash -x ./env-check.sh 2>&1 | head -40` before continuing.

+ **Stage 3 — version logic.** Add the Go block with its `case`. Test the pattern logic against fake strings by extracting it into a scratch script fed `go1.25.0`, `go1.27.3`, `go1.30.0`.

+ **Stage 4 — port and report.** Add the `ss`-based port check (Session 15 will explain every flag; today, treat it as a supplied probe) and the final report block. Full run: all PASS, exit 0.

+ **Debugging rounds.** Your instructor supplies two broken variants (typical specimens: missing quote so a `[ -z … ]` test misfires; `failure` vs `failures` typo that `set -u` catches in one variant and plain bash silently ignores in the other). For each: reproduce, form a hypothesis, use `bash -x` to test it, fix minimally, re-run both variants' full behaviour.
  

> ***Guided lab.***
>
> Final checkpoint: `./env-check.sh; echo $?` prints your machine's all-pass report and `0`; the stripped-PATH sabotage run prints a FAIL and `1`; you can explain — aloud — why the script uses `set -u` but not `set -e`.


### Practice exercises

+ **(core)** Extend `env-check.sh` with two checks of your own that this programme will thank you for: free disk space on your home filesystem above 2 GB (`df`), and `~/.ssh/id_ed25519.pub` present with the right permissions. Follow the existing style; both must affect the exit status.
+ **(core)** Write `backup-notes.sh`: takes one directory argument (usage error, exit 2, if missing), creates a timestamped tarball of it under `~/backups` (Chapter 5), prints the tarball's checksum, exits 0. It must quote every expansion and pass `bash -n`.
+ **(core)** A script currently does `cd $1; rm -rf *.tmp`. List every failure mode this chapter gives you the vocabulary for (there are at least four) and rewrite it defensively.
+ **(stretch)** Add a `--quiet` flag to `env-check.sh`: with it, PASS lines are suppressed and only failures plus the RESULT line print — stdout stays empty on total success. Argue in a comment whether quiet mode should change the exit contract (it should not — say why in the comment).
+ **(stretch)** Time to meet `shellcheck` if it is installed (`shellcheck env-check.sh`): fix or consciously justify every finding. If it is not installed, use `bash -n` plus a read-through against this chapter's pitfalls list and note the difference in what each catches (syntax vs practice).

### Common errors and pitfalls

- *Spaces around `=`.* `name = value` runs a command called `name` with arguments `=` and `value`. Assignment is `name=value`, no spaces — the single most common beginner script error, and `bash -x` exposes it instantly.
- **Unquoted expansions.** `cp $file $dest` with `file="my notes.txt"` copies two wrong things or fails. Quote: `cp "$file" "$dest"`. If you take one habit from this chapter, it is this one.
- *`[ $x = y ]` with empty `x`.* Becomes `[ = y ]` — a syntax error at runtime. Quote the variable (`[ "$x" = y ]`) or use `[[ ]]`, which tolerates it. This is the bug `set -u` converts into an early, clear death.
- *Assuming `set -e` catches pipeline failures.* Without `pipefail`, `risky | tee log` "succeeds" whenever `tee` does. Set all three flags; grep your scripts for the trio when reviewing.
- **Testing output text instead of exit status.** `if [ "$(cmd)" = "OK" ]` breaks when the tool changes its wording or locale. The contract is the number: `if cmd; then …`.
- *Forgetting `local`.* Function variables are global by default; a helper that assigns `name` silently overwrites the caller's. `local name` inside functions, always.

### Session summary

Scripts turn your session skills into durable tools. Structure (shebang, permissions, contract comment), quoting discipline, functions for irregularity, `set -euo pipefail` as the default hardening — with articulated exceptions — and exit status as the machine-facing contract: these five habits separate scripts that survive contact with reality from scripts that silently do the wrong thing. `env-check.sh` is your first keeper: it gates the running project from Session 12 onward.


> ***Key points.***
>
> 
> - `#!/usr/bin/env bash`, `chmod +x`, header comment stating the contract — every script, every time.
> - Quote every expansion. `local` in every function. `$?` and documented exit codes are the API.
> - `set -euo pipefail` by default; a checker that must report **all** failures uses `-u`, counts failures, and converts the count to the exit status itself.
> - `bash -x` before guessing. Trace output shows expansions as they actually happened.
> - Past ~200 lines or real data structures: rewrite in Go (Block 2), do not embroider the script.
> 


### Recommended videos

- **The Complete Bash Scripting Course - Full Length Guide to learning the Bash Shell** — Dave Eddy (long-form course; watch selected sections). https://www.youtube.com/watch?v=Sx9zG7wa4FA — Watch the sections on exit codes, functions and error handling; compare his quoting discipline with `env-check.sh` line by line.
