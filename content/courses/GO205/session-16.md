## Session 16 — The VPS: Provisioning and a First Real Deployment

**Session 16 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can provision a cloud VPS to a sane baseline and run the Capstone API on it under systemd — restart-safe, reboot-safe, and documented as a layout rather than a memory.

### Theory: one machine, your problem

A VPS is a single virtual machine rented by the month: a kernel and filesystem that are **yours to administer entirely**. No platform team patches it, no scheduler heals it, no load balancer fronts it. That is simultaneously its weakness (Session 19 opens with the limits) and its pedagogical strength: every layer between "binary exists" and "service is up" is visible, because you build each one. This course deploys the static Go binary **directly** under systemd rather than under Docker on the server — one of two legitimate choices (Compose on the server is the other, and Session 22 weighs them) — chosen here because it makes the operating system's service machinery, rather than another abstraction, the thing you learn.

**Baseline provisioning**, in the order the lab performs it:

+ **A non-root deploy user** (`ordersvc` runs the service; a separate human login administers). Root SSH is disabled; authentication is by key only.
+ **A firewall with three holes:** SSH (22), HTTP (80), HTTPS (443) — `ufw` makes this four commands, and everything else is closed by default. Every additional open port from here on is a decision with a name attached.
+ **The service layout** — the directory contract every later session relies on:
  

| `/opt/ordersvc/releases/<version>/` | One directory per deployed release, containing that release's binary. Never edited after deployment. |
| --- | --- |
| `/opt/ordersvc/current` | A symlink to the live release directory. The only thing a deploy changes (Session 18). |
| `/etc/ordersvc/ordersvc.env` | The environment file (root-owned, 0600): non-secret configuration plus **paths** to secret files. |
| `/etc/ordersvc/db_url` | The database URL itself, as a file (Session 10's delivery), 0600. |
| `/var/lib/ordersvc` | The only writable path the service is granted. |


+ **systemd as the supervisor.** The unit file declares how the service starts, as whom, with what environment, what happens when it dies (`Restart=on-failure`), and what it may touch (the sandboxing directives). journald collects its stdout/stderr — Session 6's logs contract, served by the OS: `journalctl -u ordersvc -f` is the server's `docker logs`.

#### The unit, annotated

```ini
[Unit]
Description=Capstone order API (ordersvc)
Documentation=https://example.com/ordersvc-runbook
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=ordersvc
Group=ordersvc
WorkingDirectory=/opt/ordersvc/current
ExecStart=/opt/ordersvc/current/ordersvc
EnvironmentFile=/etc/ordersvc/ordersvc.env
Restart=on-failure
RestartSec=2s
# Hardening: the service needs its binary, its env file, and the
# network — nothing else.
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/ordersvc

[Install]
WantedBy=multi-user.target
```

The lines that carry operational meaning: `ExecStart` points through the `current` symlink — this single indirection is what makes Session 18's deploys atomic and its rollbacks a symlink's width. `Restart=on-failure` with a two-second delay is the self-healing a single machine can honestly offer: crash, restart, log — and a crash **loop** stays visible in the journal rather than silent. The hardening block is least privilege in OS dialect: `ProtectSystem=strict` mounts the filesystem read-only except the one granted path; `NoNewPrivileges` forecloses setuid surprises; `PrivateTmp` gives the process its own `/tmp`. These directives cost nothing at runtime and are checked by the Session 24 readiness review.

The env file it reads:

```sh
# /etc/ordersvc/ordersvc.env — owned by root, mode 0600.
# Non-secret configuration may live here; the database URL arrives as a
# file (Session 10) so the credential itself is never in this file.
ADDR=:8080
APP_ENV=prod
REDIS_ADDR=127.0.0.1:6379
DATABASE_URL_FILE=/etc/ordersvc/db_url
```

**Verification status:** the unit passed `systemd-analyze verify` during pack production (clean once the `ExecStart` path existed — the checker verifies the binary path resolves, itself a small lesson), and the binary it starts is the verified static build whose live behaviour — boot summary with redacted database host, `/healthz`, order placement — was exercised end-to-end. Running systemd itself needs a real init system: the lab's VPS (or local VM fallback, which the outline sanctions as identical-steps).

Note the deployment **source**: the binary in a release directory is the artefact of Session 15's pipeline — downloaded from GHCR's package (or the image's binary extracted) — never compiled on the server. A compiler on a production host is attack surface and provenance fog at once; the server's job is to **run** artefacts, and `go version` has no business answering there.

### Deepening: the provisioning runbook

The lab's steps, as the runbook entry they become (commands for a current Ubuntu LTS; run as an admin user with `sudo`, recorded verbatim in your project runbook):

```sh
# 1. Users: a human admin exists already (the provider's); add the service account.
sudo useradd --system --home /opt/ordersvc --shell /usr/sbin/nologin ordersvc

# 2. SSH hygiene (edit /etc/ssh/sshd_config, then restart ssh):
#    PasswordAuthentication no · PermitRootLogin no · PubkeyAuthentication yes
sudo systemctl restart ssh

# 3. Firewall: default-deny, three holes.
sudo ufw default deny incoming
sudo ufw allow 22/tcp && sudo ufw allow 80/tcp && sudo ufw allow 443/tcp
sudo ufw enable && sudo ufw status

# 4. The layout (Session 16's table, created).
sudo mkdir -p /opt/ordersvc/releases /etc/ordersvc /var/lib/ordersvc
sudo chown ordersvc:ordersvc /var/lib/ordersvc

# 5. Configuration and the secret file (note the modes).
sudo install -m 0600 -o root ordersvc.env /etc/ordersvc/ordersvc.env
sudo install -m 0640 -o root -g ordersvc db_url /etc/ordersvc/db_url

# 6. The unit, then the two commands every unit change requires.
sudo install -m 0644 ordersvc.service /etc/systemd/system/ordersvc.service
sudo systemctl daemon-reload
sudo systemctl enable --now ordersvc
```

Everything here is learner-machine material — the pack's sandbox has no VPS — but its **form** is the lesson: provisioning written as a re-runnable record, not a memory. Two lines repay attention. The service account is created with a `nologin` shell: it exists to **own and run**, never to be logged into — your human admin is a different identity, and the audit trail keeps them separate. And the two files' permissions differ for a mechanical reason worth understanding rather than copying. The **env file** is read by systemd itself (as root, before privileges drop), so `0600 root` is correct and tightest. The **database URL file** is opened by the service process, running as `ordersvc` — it must be readable by that account: owner `root`, group `ordersvc`, mode `0640` (or owned by `ordersvc` at `0600`; pick one standard and write it down). Get it wrong in one direction and the service fails its first boot with a permission error in the journal — the benign outcome. Get it wrong in the other (`0644`) and Session 10's audit finds a world-readable credential. Session 24's review verifies the modes on disk against the runbook's claim.

### Guided lab: provision, install, prove survival

(VPS or local VM; core lab 16.)

+ Provision: create the deploy and service users, install your SSH key, disable password and root login, enable `ufw` with 22/80/443, and record every step in the runbook **as you do it** — provisioning from notes is next term's rebuild; provisioning from memory is a future incident.
+ Create the layout (table above). Place the pipeline-built binary as release `v1.0.0` (or your current version); point `current` at it; write the env file and the `db_url` secret file with correct ownership and 0600 permissions.
+ Install the unit; `systemctl daemon-reload`; `systemctl enable --now ordersvc`. Verify: the boot summary in `journalctl -u ordersvc` (redaction intact), `/healthz` answering on `:8080`, an order placed and fetched.
+ Prove survival, twice: `kill` the process and watch `Restart=on-failure` bring it back (journal shows the exit and the restart); then reboot the machine and confirm the service returns unaided (`WantedBy=multi-user.target` earning its line).


> ***Guided lab.***
>
> 
> the API is live under systemd, survives a kill and a reboot without human touch, runs as the service user with the hardened unit, and its layout on disk matches the documented table exactly. If any step of reaching this state lives only in your head, the runbook is the deliverable that is not finished.
> 


### Practice exercises

+ **(Core)** Core lab 16: provisioning and systemd installation, with the unit and env-file layout documented.
+ **(Core)** Restart policy reasoning: `on-failure` versus `always` versus `on-abnormal` for (a) this API, (b) a one-shot migration job, (c) a worker that exits 0 when its queue drains. Justify each in two lines, including what a crash **loop** looks like under your choice and how an operator notices.
+ **(Core)** The firewall currently opens 22 to the world. Write the hardening note: key-only auth's remaining risks, and two further restrictions (source-IP allowlisting; a non-standard port — with the honest label "obscurity, not security"; fail2ban). Pick the one you would actually apply and defend it.
+ **(Stretch)** Stretch exercise 4 pre-stage: add a **second** unit (`ordersvc-green`) on port 8081 with its own release symlink, so Session 18's rollback can become a proxy-switched blue/green. No proxy changes yet — Caddy arrives next session.

### Common errors and pitfalls

- **Running the service as root "to avoid permission errors".** The errors are information: they name exactly the paths the service needs. Grant those (the layout table is sized so there are two) and keep the hardening.
- **Editing the live release's binary in place.** Releases are immutable the moment they deploy; a patched-in-place binary has no version, no provenance, and no rollback. New version, new directory, symlink switch.
- **EnvironmentFile with loose permissions.** The env file points at secrets and shapes the service; root-owned 0600, and the actual credential is not in it at all — it is in the file the env file **names**.
- *Forgetting `daemon-reload`.* systemd caches units; an edited unit that "does nothing" is usually an un-reloaded one. The command is part of every unit change, forever.

### Session summary


> ***Key points.***
>
> 
> A VPS is one machine, administered whole: key-only access, a three-port firewall, a documented directory contract (versioned releases, a `current` symlink, root-owned config, file-delivered secrets), and a hardened systemd unit that restarts the service on failure and returns it after reboot. The binary arrives from the pipeline; the server compiles nothing. Next: a public face — TLS, terminated by a reverse proxy.
> 


### Recommended videos

- **Systemd Services & Cron Jobs in Linux — Automation & Scheduling Tutorial** — Dheeraj Choudhary (Dheeraj Tech Insights), about 25 min. **Creating Custom Services** at 11:00 is this session's unit-file anatomy, taught on a live system. https://www.youtube.com/watch?v=-XBm66IgjAY
