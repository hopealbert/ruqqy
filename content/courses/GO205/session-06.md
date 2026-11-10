## Session 6 — Operating Containers Day to Day

**Session 6 of 24 · about 2 hours (35 min theory / 85 min hands-on)**

**Objectives.** By the end of this session you can debug a misbehaving container methodically — especially one with no shell in it — and manage logs, networks, and volumes correctly at the single-host level.

### Theory: the operations contract

Running containers is a small set of ideas, each with a sharp edge.

**Logs are stdout and stderr, full stop.** A containerised process writes logs to its standard streams; the runtime captures them (`docker logs`, with follow and tail options); log **drivers** forward them elsewhere (to journald, to files, to aggregators) at platform level. The application must never open its own log files inside the container — there is no durable "inside" to write to, and the moment logs are a file in a container's writable layer they are invisible to every tool in this paragraph. Your Go services already comply: `log/slog` to stdout (GO104's habit) is the container-native choice. `docker logs --tail 100 -f api` is your first diagnostic move, always.

**Networks are namespaces with names.** Containers on the default bridge can reach each other by IP but not reliably by name. A **user-defined network** gives its members DNS: a container named `db` on the same network is reachable as the hostname `db`, full stop. This is why `REDIS_ADDR=redis:6379` works inside the Session 7 stack — the service name is a DNS name on the shared network. Separately: `EXPOSE` documents a port; `-p 8080:8080` (`--publish`) binds a **host** port to a container port. Internal service-to-service traffic needs no publishing at all, and a database should almost never get a host port in production — publishing is attack surface with a command-line flag.

**Volumes outlive containers; containers do not outlive volumes' patience.** A container's writable layer is disposable by design. Data that must persist lives in a **named volume** (managed by Docker, referred to by name) or a **bind mount** (a host directory, visible and editable from both sides — the development tool, and the production footgun). Deleting a container deletes its layer, not its volumes. Deleting a volume is the irreversible verb; Session 12's backup discipline exists because `docker compose down -v` is one flag away from any tired operator.

#### Debugging without a shell

Your production image contains two binaries and no shell. `docker exec api sh` returns an error, by design, forever. So the debugging loop uses the host's vantage point:

+ `docker logs` — what the process said. First, always.
+ `docker inspect` — the full truth about configuration: environment, mounts, network memberships, state, exit code, the OOMKilled flag.
+ `docker ps -a` and exit codes — a container that "won't start" usually started and **exited**; the exit code and logs say why. 137 means killed by SIGKILL — classically the OOM killer collecting on the cgroup memory limit from Session 1.
+ `docker top` / host `ps` — the process from the host's PID namespace, proving it runs (or not) and as which uid.
+ `docker exec` into a **debug sidecar**: attach a tools container to the target's namespaces (`docker run --network container:api --pid container:api ...`) and inspect from a filesystem that has tools. Distroless publishes `debug` variants of its images for exactly this; stretch exercise 1 in the outline explores them.
+ Reproduce locally with the **same image digest**. The artefact is immutable; if it fails there and not here, the difference is supplied configuration, network, or data — and now you have a short list to interrogate.

### The broken-container set

Session 6's lab is a diagnosis exercise against the clock. Each failure below is one you will meet in the wild; each has a signature and a first check. Learn the signatures here so the lab is pattern-matching practice, not first exposure.


| **Failure** | **Signature** | **Root cause and fix** |
| --- | --- | --- |
| Wrong port | Container healthy; host `curl` refused | The process listens on 8080, the publish maps 9090 — or nothing publishes the port at all. Fix the mapping; check `docker port`. |
| Missing env | Instant exit; logs show a config error | Fail-fast validation (Session 9's pattern) refusing to boot — the system working as designed. Supply the variable. |
| Crashing entrypoint | `exec ...: no such file or directory` | Session 3's lesson: a dynamic binary on an empty base, or a wrong path. `file` the binary. |
| DNS failure | Logs: `no such host` for `db` or `redis` | The containers are not on the same user-defined network, or the dependency runs under a different name. Inspect network membership. |
| OOM kill | Exit code 137; `OOMKilled: true` in inspect | The cgroup limit was hit. Raise the limit deliberately, or fix the memory growth — and say which you did, and why. |


Notice that two of the five "container problems" are not container problems at all — they are configuration and naming, wearing container clothes. That ratio persists throughout operations work, and it is the reason this course spends two full sessions (9 and 10) on supplying configuration well.

### Deepening: reading docker inspect like an operator

`docker inspect` returns a JSON array with one object per container, and most operators read none of it. The fields that earn their keep during an incident, in the order this session's loop reaches for them:


| `.State.Status` / `.State.ExitCode` / `.State.OOMKilled` | The lifecycle truth: running, exited (with the code — 137 decoded in this session), and whether the kernel's OOM killer was the executioner. |
| --- | --- |
| `.Config.Image` | The exact image reference the container was created from — compare with what you **believed** was deployed; Session 11's digest discipline starts here. |
| `.Config.Env` | The environment as supplied. Read it during config incidents — and notice that it is also readable by anyone with Docker access, which is Session 10's argument for file-delivered secrets, visible in one command. |
| `.NetworkSettings.Networks` | Which networks the container actually joined, and its addresses on each. The DNS-failure diagnosis lives here. |
| `.Mounts` | Volumes and bind mounts as realised — source, destination, read/write. "The data vanished" incidents are usually a mount that was not the mount you thought. |
| `.HostConfig.RestartPolicy` / `.HostConfig.Memory` | What restarts it, and the cgroup limits actually applied — as opposed to the ones the Compose file intended. |


And the log-driver footnote to the theory: `docker logs` only speaks to the `json-file` and `journald` drivers. A container on the `none` driver, or a remote driver that is down, produces the session's exercise-3 symptom — a healthy, writing process and an empty log — with the evidence sitting in `.HostConfig.LogConfig`. Inspect first is not a slogan; it is where the answers physically are.

### Guided lab: break, diagnose, fix

(Learner-machine; core lab 6.)

+ Your instructor materials (or a partner, or your own sabotage pass, sealed in an envelope until the clock starts) provide four containers exhibiting the failures above. For each: record the symptom, the first three checks you ran, the root cause, and the fix. Target: under ten minutes per container by the fourth.
+ Then the constructive half: create a user-defined network (`docker network create appnet`), run PostgreSQL on it with a named volume, run your service on the same network configured by service name, and prove the pair works with no ports published for the database. This exact shape returns, declared in YAML, in Session 7.
+ Write your **container-operations runbook**: the commands from this session in the order you actually reach for them, ending with the debugging checklist (logs → inspect → exit code → networks → namespaces sidecar).


> ***Guided lab.***
>
> 
> four diagnoses with root causes (not just fixes), a working two-container network with an unpublished database, and a runbook you have personally tested against the broken set. If any diagnosis ends at "restarted it and it worked", redo that container — you have hidden the cause, not found it.
> 


### Practice exercises

+ **(Core)** Core lab 6's runbook and diagnosis records.
+ **(Core)** Explain exit 137 to a junior in four sentences: what sent the signal, what set the limit that triggered it, which command reveals it after the fact, and the two legitimate responses (and when each is right).
+ **(Core)** A container's logs show it writing happily, but `docker logs` shows nothing since startup. Give two distinct mechanisms that produce this symptom and a check for each. (One involves where the process writes; the other involves a driver.)
+ **(Stretch)** Attach a debug sidecar to your production container sharing its network and PID namespaces; from the sidecar, list the target's processes and open its `/proc` entries. Write up what a sidecar can see — and reflect on what that implies for multi-tenant hosts.

### Common errors and pitfalls

- *Reaching for `docker exec` first.* On your own production image it fails, and on other images it teaches you the container's interior when the fault is usually in its inputs. Logs and inspect first; interiors last.
- **Publishing every port "to see if it works".** You have now made your development database a network service. Publish the API; keep dependencies on the internal network.
- **Bind-mounting source over a production image** to "hot-fix". The running artefact is no longer the image you tested; you have rebuilt the drift problem containers exist to kill. Rebuild, redeploy — Sessions 15 and 18 make that path fast enough to be the honest one.
- *Treating `docker logs` as infinite history.* Default drivers rotate or truncate per their settings; on a busy service, yesterday's error may already be gone. GO206 builds the real observability stack; for now, capture logs for any incident you intend to learn from.

### Session summary


> ***Key points.***
>
> 
> Operations is a discipline of vantage points: logs from the runtime, truth from inspect, processes from the host, interiors from a sidecar — because the production image deliberately contains no tools of its own. Ports are published deliberately, data lives in named volumes, and most "container failures" are configuration failures with good signatures. Next session, this hand-run topology becomes a declared file: Docker Compose.
> 


### Recommended videos

- **Docker Tutorial for Beginners [FULL COURSE in 3 Hours]** — TechWorld with Nana, about 2 h 50 min. Watch only the named segment: **Debugging a Container** at 57:15 — the methodical loop from this session, demonstrated. https://www.youtube.com/watch?v=3c-iBn73dDE
- **Docker Tutorial for Beginners: Images, Containers and Volumes Explained** — CodeFlow Daily, about 11 min. Port mapping at 4:43 and volumes at 6:07 — the two mechanics learners most often conflate. https://www.youtube.com/watch?v=bgjw_UWfTws
