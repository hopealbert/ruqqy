## Session 2 — Your First Dockerfile for a Go Service

**Session 2 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can write a correct Dockerfile for an existing Go HTTP service and control the build context deliberately — knowing, for every line, what it puts into the image.

A note on worked examples throughout this course: they use ordersvc, the pack's teaching build of the Capstone order API — a small Go service with a PostgreSQL store, a Redis cache, and `/healthz` and `/version` endpoints. Every step you see performed on ordersvc, you perform on **your own** GO106 service for the graded deliverable. Nothing about the steps changes; only the binary's name does.

### Theory: a Dockerfile is a layer recipe

A Dockerfile is a script of instructions, executed top to bottom by the image builder. The crucial fact — the one that explains every caching and size behaviour you will meet this week — is that **each instruction produces one layer**: a filesystem diff containing exactly what that instruction changed. `FROM` establishes the starting stack (the base image's layers). `COPY` adds a layer with the copied files. `RUN` executes a command in a temporary container and keeps the filesystem changes as a layer. The final image is the stack of all of them, plus metadata from the instructions that do not touch the filesystem (`EXPOSE`, `ENV`, `ENTRYPOINT`, `CMD`).

The instructions you need today:


| **Instruction** | **What it does** |
| --- | --- |
| `FROM image:tag` | Sets the base image — the starting layer stack. Everything else builds on it. |
| `WORKDIR /path` | Sets (and creates) the working directory for later instructions and the running process. |
| `COPY src dst` | Copies files from the **build context** into the image, as a new layer. |
| `RUN command` | Executes a command at build time; the resulting filesystem changes become a layer. |
| `EXPOSE port` | Documents the port the process listens on. Metadata only — it publishes nothing by itself. |
| `CMD [...]` | The default command, overridable at `docker run` time. |
| `ENTRYPOINT [...]` | The command that always runs; `CMD` becomes its default arguments. |


`ENTRYPOINT` versus `CMD` confuses everyone once. The working rule for this course: a **service** image uses `ENTRYPOINT` for the binary (so the container **is** the service, and signals reach it — Session 16 leans on this) and `CMD` only when there are sensible default arguments. Whichever you use, use the JSON exec form (`["/ordersvc"]`), not the shell form (`/ordersvc`): the shell form inserts `/bin/sh -c` as PID 1, and your process never receives SIGTERM directly.

#### The build context and .dockerignore

When you run `docker build .`, the builder first receives the **build context**: the directory tree you pointed at, minus everything `.dockerignore` excludes. The context is not a formality. A context containing your `.git` directory, local build outputs, and — worst of all — a `.env` file ships all of it to the builder, and any of it can end up in a layer. Controlling the context is the first security act of the course, three sessions before "security" appears in a session title: `.dockerignore` is written **before** the first build, and `.env` and `secrets/` are in it from line one. Session 10 shows what happens when they are not.

#### Pinning the base image

`FROM golang:1.27.3-bookworm` pins two things: the Go toolchain version (1.27.3 — matching this programme's pin, so CI, your laptop, and the image all compile with the same compiler) and the Debian variant carrying it. A bare `golang` or `golang:latest` would silently change under you at the next pull. Session 5 completes the discipline by pinning to the image **digest** as well; for now, exact tags everywhere, `latest` nowhere.

### Worked example: Dockerfile v1 — correct, and deliberately naive

Here is a complete, working, single-stage Dockerfile for ordersvc. It is the right first Dockerfile and the wrong production Dockerfile, and this week's arc is understanding both halves of that sentence.

```dockerfile
# Session 2 — the first, deliberately naive Dockerfile.
# One stage: the build toolchain ships in the final image.
FROM golang:1.27.3-bookworm

WORKDIR /app
COPY . .
RUN go build -trimpath -o /app/ordersvc .

EXPOSE 8080
CMD ["/app/ordersvc"]
```

Line by line: the base image is the full Go toolchain on Debian — compiler, module cache tools, git, a shell, several hundred megabytes before your code arrives. `COPY . .` copies the entire (dockerignore-filtered) context. `RUN go build` compiles inside the image; `-trimpath` removes local filesystem paths from the binary, a reproducibility habit you keep all course. `CMD` runs the binary as PID 1.

Its `.dockerignore` — written first, as agreed:

```text
.git
.github
*.md
.env
secrets/
tmp/
bin/
ordersvc-static
ordersvc-dynamic
coverage.out
```

On your machine (this is a learner-machine listing: the build needs Docker), the session's loop is:

```sh
docker build -t ordersvc:v1 .
docker run -d --name api -p 8080:8080 \
  -e DATABASE_URL=postgres://... -e REDIS_ADDR=host.docker.internal:6379 \
  ordersvc:v1
curl localhost:8080/healthz
docker history ordersvc:v1   # one line per layer — read your recipe back
docker images ordersvc       # note the size; Session 3 exists because of it
```


> ***Guided lab.***
>
> 
> the API answers on the published port, `docker history` shows a layer for every instruction you wrote (plus the base image's own), and you can point at the exact layer in which the Go toolchain entered your production image — the problem Session 3 removes.
> 


### Deepening: ENTRYPOINT and CMD, the full matrix

Session 2 gave the working rule; here is the complete behaviour, because production postmortems are written about this table. The final process is determined by three inputs — the image's `ENTRYPOINT`, the image's `CMD`, and any arguments given to `docker run`:


| **ENTRYPOINT** | **CMD** | `docker run img X` | **What runs** |
| --- | --- | --- | --- |
| — | — |  | Nothing sensible; an image with neither has no default process. |
| — | `["/app"]` |  | `/app` |
| — | `["/app"]` | `X` = `/bin/true` | `/bin/true` — CMD is replaced wholesale. |
| `["/app"]` | — |  | `/app` |
| `["/app"]` | `["--serve"]` |  | `/app --serve` — CMD became default arguments. |
| `["/app"]` | `["--serve"]` | `X` = `--debug` | `/app --debug` — run arguments replace CMD, never ENTRYPOINT. |


Two corollaries. First, `--entrypoint` on `docker run` exists for the rare deliberate override (debugging an image whose entrypoint is broken); needing it routinely means the image's interface is wrong. Second, the shell forms (`CMD /app --serve`, no brackets) wrap everything in `/bin/sh -c`, which becomes PID 1 and **does not forward signals** the way your process expects — the graceful-shutdown code your Go service carries (ordersvc drains on SIGTERM) silently never runs. Exec form is not a style preference; it is how the process receives its lifecycle.

The remaining metadata instructions in one breath: `ENV` sets environment defaults **baked into the image** (Session 9 will forbid secrets here and keep only harmless defaults), `USER` names the runtime user (Session 3 makes it work on empty bases; Session 5 makes it mandatory), `WORKDIR` also becomes the process's working directory at run time — relative paths in your code resolve against it, a fact that has produced more than one "file not found in the container" mystery.

### Guided lab: containerise your own service

+ Take your GO106 REST service. Write `.dockerignore` **first**, including `.git`, `.env`, and any local output directories.
+ Write the single-stage Dockerfile by analogy with the worked example: pinned `golang` base, `WORKDIR`, `COPY . .`, one `RUN go build`, `EXPOSE` your service's port, exec-form `CMD`.
+ Build it, run it, and reach its API from the host with `curl`. If it needs configuration, pass it with `-e` flags — notice, and write down, that the configuration is supplied at **run** time, not baked at build time. That observation is the seed of Sessions 9 and 11.
+ Inspect: `docker history` and `docker image inspect`. Record the image's total size in your lab notes; the comparison table in Session 3 needs it.

### Practice exercises

+ **(Core)** Core lab 2: your committed Dockerfile v1 plus `.dockerignore`, with the image built and its API demonstrated. The commit message should state the base image's pinned tag.
+ **(Core)** Context audit: run `docker build` with a deliberately bloated context (add a 100 MB dummy file **not** covered by `.dockerignore`) and time the build's "sending build context" step; then ignore the file and repeat. Explain the difference in two sentences.
+ **(Core)** Layer archaeology: using `docker history`, identify which single instruction contributes the most bytes to your v1 image, and name the session in which this course removes it.
+ **(Stretch)** Rewrite v1 with `ENTRYPOINT` instead of `CMD`, then demonstrate the operational difference: `docker run yourimage` versus `docker run yourimage /bin/true` — what runs in each case, and why does the distinction matter for a service?

### Common errors and pitfalls

- *Building as root-of-everything with `COPY . .` and no `.dockerignore`.* The `.env` file that lands in a layer in this session becomes the leak you hunt in Session 10. Ignore files first, build second.
- *Shell-form `CMD /app/ordersvc`.* PID 1 becomes a shell; your Go process is its child; SIGTERM from `docker stop` goes to the shell and your graceful-shutdown code never runs. Exec form, always.
- *Treating `EXPOSE` as publishing.* `EXPOSE 8080` opens nothing. Publishing happens only with `-p` at run time (or in Compose). An image can `EXPOSE` a port nobody can reach — that is normal and often correct.
- *`FROM golang` with no tag.* You have pinned nothing; the next pull may bring a new Go minor version into a build you did not change. Pin the full version tag.

### Session summary


> ***Key points.***
>
> 
> A Dockerfile is a layer recipe: every instruction adds a layer, and the image is the stack. The build context is a security boundary controlled by `.dockerignore`. Version 1 — full toolchain, one stage — is correct and complete, and ships the entire compiler to production. Session 3 removes it, using the one trick Go makes possible: the static binary needs almost nothing else in the image at all.
> 


### Recommended videos

- **Docker Tutorial for Beginners: Images, Containers and Volumes Explained** — CodeFlow Daily, about 11 min. The image-anatomy segments (image vs container at 1:14, layers and caching at 3:23) map directly onto this session's recipe model. https://www.youtube.com/watch?v=bgjw_UWfTws
