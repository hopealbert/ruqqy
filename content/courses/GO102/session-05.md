## Chapter 5 — Working with remote machines and files

### Objectives and time budget

**Session 5 of 24 · 2 hours (≈40 minutes theory, ≈80 minutes lab).**

By the end of this session you can:

- explain SSH at the level of its moving parts: client, server (`sshd`), and why key authentication beats passwords;
- generate an Ed25519 key pair, protect the private key correctly, and read a key fingerprint;
- explain what `~/.ssh/known_hosts` protects you from, and why the first-connection prompt must not be auto-accepted blindly;
- move files both ways with `scp` and `sftp`, and run a single command on a remote host without opening a session;
- create and extract `tar`/`gzip` archives, and verify any file's integrity with `sha256sum` — including recognising a failed verification.

**Deliverable:** `remote-workflow.md` — your own connect → transfer → verify runbook, written to be followed cold.

### Theory

#### The shell, on another machine

Until now your shell ran programs on your own machine. Professional backend work happens on machines you cannot touch: cloud instances, servers in a rack, containers. **SSH** (Secure Shell) is the protocol that gives you a shell on a remote machine, encrypted end to end, with the remote machine's identity verified and yours authenticated. Port 22 is its standard port (ports are formalised in Session 14; today, "the door number SSH listens on" is enough).

The moving parts:

- The **client** (`ssh`, `scp`, `sftp` on your machine) initiates the connection.
- The **server** (`sshd`, listening on the remote machine) accepts it, proves its identity with a **host key**, and authenticates you.
- Two different key pairs are involved, and keeping them straight matters: the **host key** identifies the machine to you; your **user key** identifies you to the machine.

#### Keys vs passwords

Password authentication sends a shared secret over the encrypted channel on every login: it can be guessed, phished, and brute-forced by bots that scan the entire internet for port 22. Key authentication uses asymmetric cryptography: your **private key** never leaves your machine. The server holds your **public key** (in `~/.ssh/authorized_keys` on the server side) and issues a challenge that only the holder of the private key can answer. Nothing reusable crosses the wire, and automated guessing gets nothing to guess at.

Consequences that follow immediately:

- The private key file is a credential in itself. Its permissions must be `600` — SSH clients **refuse** to use a key that other users can read, a refusal that will look like a mysterious failure until you recognise it (Chapter 2's permission model, earning its keep).
- The public key is safe to share — you will publish yours to GitHub in Session 10.
- A **passphrase** on the private key encrypts it at rest, so a stolen laptop does not equal stolen servers. An **agent** (`ssh-agent`) holds the decrypted key in memory so you type the passphrase once per session, not once per connection.

The demonstration video for this chapter opens by showing the same traffic in Wireshark twice: once over telnet, where every keystroke is readable, and once over SSH, where it is noise. That contrast is the entire argument for the protocol.

#### known_hosts: remembering who a machine claims to be

On first connection, SSH shows the server's host-key fingerprint and asks whether to trust it. If you accept, the key is recorded in `~/.ssh/known_hosts`. On every later connection the presented key is compared: if it **changed**, SSH refuses with a loud warning. That warning means one of three things — the server was legitimately rebuilt, an administrator rotated keys, or someone is impersonating the server (a man-in-the-middle). The professional response is to verify the new fingerprint through a separate channel (the cloud console, a colleague) before deleting the old entry with `ssh-keygen -R hostname`. Reflexively deleting it destroys the very protection the mechanism exists to provide. Verification is shallow here on purpose: the full chain-of-trust treatment is Session 17's, for TLS — the same idea in a different protocol.

#### Moving files and packaging them

`scp` copies files over SSH with path syntax `user@host:/remote/path`; `-r` recurses into directories. `sftp` provides an interactive session (and scriptable batch mode) when a conversation with the remote filesystem is easier than one-shot copies. Both ride the same authentication as `ssh` — if `ssh` works, they work.

`tar` bundles a tree of files into one archive (preserving permissions and links, which is why it is the Unix standard and `zip` is the interchange format); `gzip` compresses. Together, `tar czf backup.tar.gz dir/` — the flags are `c` create, `z` gzip, `f` file. Extract with `x` in place of `c`; list with `t`. In Week 4 you will meet this again: release artefacts, log bundles and backups are tarballs all the way down.

#### Checksums: proving a file is the file

A **checksum** (here, a SHA-256 hash) is a fixed-length fingerprint of a file's contents: change one byte anywhere and the hash changes completely. Publishers ship a `.sha256` file next to downloads so you can verify integrity — the file that arrived is byte-for-byte the file that was published. `sha256sum -c` automates the comparison and reports per file. This is not paranoia: truncated downloads, corrupted mirrors and tampered artefacts are all real, and Session 9's disaster circuit includes a committed-secret mishap whose **detection** habit starts here. Hashing returns in Session 21, where an `ETag` turns out to be this same idea wearing an HTTP hat.

### Worked examples

#### Worked example 5.1 — Generating a key pair

```sh
$ ssh-keygen -t ed25519 -C "learner@example.com" -f ./demo-key
Generating public/private ed25519 key pair.
Your identification has been saved in ./demo-key
Your public key has been saved in ./demo-key.pub
The key fingerprint is:
SHA256:4H0LrrLVejT+e9UwCRY1bYUjduG7/YghBEUFN5Rziu4 learner@example.com
The key's randomart image is:
+--[ED25519 256]--+
|         .++*+++o|
|         . .Bo=.o|
|      . .  + B.+ |
|     . o .. . +. |
|      . . S.o   .+ |
|       oo+..  .o.|
|      .oooo ... .|
|    .. oo E..o ..|
|    .oo. .oo. . .|
+----[SHA256]-----+
$ ls -l demo-key demo-key.pub
-rw------- 411 demo-key
-rw-r----- 101 demo-key.pub
```

Anatomy: `-t ed25519` selects the modern key type (prefer it over RSA for new keys); `-C` is a comment label — conventionally your email — embedded in the public key; `-f` chooses the file (in real use, accept the default `~/.ssh/id_ed25519`). Two files result: the private key, mode `600`, 411 bytes — never shared, never committed, never emailed; and the public key, 101 bytes, designed to be given away. The **fingerprint** (`SHA256:4H0L…`) is a hash of the public key — the short identifier humans compare when verifying identity. Your keys will of course have different values; the shapes will match exactly. (In this pack's lab the key was generated in a scratch directory; yours belongs in `~/.ssh`.)

#### Worked example 5.2 — The connection, as it will appear on your machine

Sandbox environments cannot demonstrate a real remote login, so this transcript is the **expected pattern** — every learner machine produces this shape on first connection to a new host:

```sh
$ ssh ada@192.0.2.10
The authenticity of host '192.0.2.10 (192.0.2.10)' can't be established.
ED25519 key fingerprint is SHA256:Ab3dEf…(the host's fingerprint)…
Are you sure you want to continue connecting (yes/no/[fingerprint])? yes
Warning: Permanently added '192.0.2.10' (ED25519) to the list of known hosts.
ada@192.0.2.10's password:            ← only if key auth is not yet installed
```

Once your public key is installed on the server (via `ssh-copy-id ada@192.0.2.10`, which appends it to the server's `~/.ssh/authorized_keys`), no password prompt appears — you are simply in. Two one-shot forms to know today: `ssh ada@host "systemctl status"` runs a single command remotely and returns its output, and `scp notes.md ada@host:/home/ada/` / `scp ada@host:/var/log/app.log ./` copy in each direction.

#### Worked example 5.3 — Archive, checksum, verify, corrupt, verify again

```sh
$ tar czf w1demo.tar.gz w1demo
$ sha256sum w1demo.tar.gz > w1demo.tar.gz.sha256
$ sha256sum -c w1demo.tar.gz.sha256
w1demo.tar.gz: OK
```

Now the instructive failure — one byte appended to a copy of the archive:

```sh
$ sha256sum -c corrupt.sha256
w1demo.tar.gz: FAILED
sha256sum: WARNING: 1 computed checksum did NOT match
$ echo $?
1
```

Three observations. The verdict word is part of the machine-checked output: scripts test the **exit status** (0 vs 1), not the text. The warning goes to stderr, the per-file verdict to stdout (Chapter 3's stream separation, in the wild). And the check cannot tell you **what** changed — one appended byte and a wholly different file produce the same verdict. Integrity, not diagnosis.

### Guided lab

+ **Key generation.** Generate your real key pair at the default location: `ssh-keygen -t ed25519 -C "your email"`. Choose a passphrase. Verify: `ls -l ~/.ssh` shows the private key at `600`; `cat ~/.ssh/id_ed25519.pub` shows a single line beginning `ssh-ed25519`. Add the key to an agent: `eval "$(ssh-agent -s)"` then `ssh-add`.
  

> ***Guided lab.***
>
> `ssh-add -l` lists your key's fingerprint, and it matches the fingerprint printed by ssh-keygen.


+ **Connect.** Connect to the course sandbox host — or, where none is available, to a second local user account via `ssh <otheruser>@localhost` if an SSH server is installed, or to any VM you run. Accept the host key deliberately: read the fingerprint prompt and articulate what accepting means before typing `yes`.

+ **Transfer both ways.** `scp` a file up; `ls` it remotely via `ssh host "ls -l"`; create a file remotely; `scp` it down; diff the round trip. Then repeat one transfer with `sftp` interactively.

+ **Package and prove.** Tar up your `~/go102/week1` directory with a checksum file; copy both to the remote host; verify remotely (`sha256sum -c`); then corrupt the remote copy with `echo x >> file` and verify again to watch it fail. Record both verdicts in `remote-workflow.md`.

+ **Write the runbook (deliverable).** `remote-workflow.md`: numbered steps for connect → transfer → verify, the fingerprint lecture in two sentences, the private-key rules, and the corruption experiment's two outputs. Write it for a future self who has forgotten everything.


> ***Guided lab.***
>
> You can state, unprompted: which file must never leave your machine; what changed-host-key warnings mean; and the exact command sequence that proves a downloaded file is intact.


### Practice exercises

+ **(core)** A teammate sends you their **private** key "so you can log in as them". Explain two distinct reasons this is wrong — one about identity, one about revocation — and what you would set up instead (`authorized_keys` entries per person).
+ **(core)** After copying your laptop, SSH suddenly reports `WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!` for a server you use daily. List the benign and hostile explanations, and the exact verification step you take before using `ssh-keygen -R`.
+ **(core)** `scp -r` a directory tree to a host, then `tar` the same tree locally, `scp` the single tarball, and compare wall-clock behaviour and file counts on arrival. When is each approach correct?
+ **(stretch)** `ssh -L 8080:localhost:80 host` is a **local port forward**. Predict what it does in the vocabulary of this chapter (doors and connections), then verify with your instructor's host or a local sshd. Port forwarding returns in anger in GO205.
+ **(stretch)** Read `man ssh_config` and write a `~/.ssh/config` entry giving your course host a short alias, its user and its key file, so that `ssh course` alone connects. Note which chapter's concept (environment? defaults? per-host state?) the config file most resembles.

### Common errors and pitfalls

- *`Permissions 0644 for 'id_ed25519' are too open` / `UNPROTECTED PRIVATE KEY FILE`.* SSH refuses a group/world-readable private key. Fix: `chmod 600 ~/.ssh/id_ed25519`. This is a protection, not pedantry — thank it and move on.
- *`Permission denied (publickey)`.* The server did not accept your key. Usual causes, in order: the public key is not in the server's `authorized_keys`; you offered the wrong key (check with `ssh -v` which identities were offered — your first `ssh -v` output is a gift; read it); permissions on the server side (`.ssh` must be `700`, `authorized_keys` `600`).
- **Deleting the known_hosts entry to silence a warning.** You removed the lock because the alarm annoyed you. Verify the fingerprint out-of-band first; rotate your own access if the change is unexplained.
- **Committing a private key to Git.** It happens constantly in industry and is a reportable incident: the key must be treated as compromised (revoke and regenerate), not merely deleted from the latest commit — Session 9 explains why Git history makes "deleted" meaningless. Your `.gitignore` (Session 10) will list key patterns by name.
- **Extracting tarballs blind.** `tar tzf` lists contents **before** `tar xzf` extracts. Archives can contain absolute paths and `../` entries; look before you unpack anything you did not create.

### Session summary

SSH gives you an authenticated, encrypted shell on a remote machine. Identity runs on two key pairs — the host's and yours — with fingerprints as the human-compared identifiers, `known_hosts` as your memory of hosts, and `authorized_keys` as the server's list of admitted users. Private keys stay private, at mode 600, optionally passphrase-sealed and agent-held. Files move with `scp`/`sftp`, trees travel as tarballs, and `sha256sum -c` proves integrity with an exit status scripts can trust.


> ***Key points.***
>
> 
> - Public key: share freely; publish it to servers and GitHub. Private key: never leaves your machine, mode `600`, passphrase on.
> - A changed host key is a security event until verified otherwise — check the fingerprint through a second channel.
> - `scp user@host:path` both ways; `tar czf`/`xzf` for trees; `sha256sum -c` verdicts: OK = identical, FAILED = do not use.
> - `ssh -v` is your first diagnostic when authentication fails: it shows exactly which keys were offered and refused.
> 


### Recommended videos

- **secure shell (ssh) tutorial - installing and using ssh. setting up ssh keys on the server** — BlueMonkey4n6 (≈28 min). https://www.youtube.com/watch?v=BUKGu3JOeKM — Watch the telnet-vs-SSH Wireshark contrast at 00:22–07:15 for why encryption matters, then key fingerprints, `ssh-keygen` and `ssh-copy-id` at 10:10–20:40.
