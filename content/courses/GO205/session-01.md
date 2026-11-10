## Session 1 — Why Containers: Images, Containers, and the End of "Works on My Machine"

**Session 1 of 24 · about 2 hours (45 min theory / 75 min hands-on)**

**Objectives.** By the end of this session you can explain what an image and a container actually are — mechanically, not metaphorically — and predict which parts of a deployment problem containers solve and which they do not.

### Theory: the deployment problem

Every backend developer has lived some version of this scene. The service works on your laptop. You copy it to a server, and it fails: a library is missing, the library that is present is the wrong version, a configuration file points at a path that only exists on your machine, the runtime is older than the one you developed against. Nothing is wrong with your **code**; everything is wrong with the **environment** the code landed in. This is environment drift — the slow divergence between the machine you tested on and the machine that serves users — and for decades it was the single largest source of "but it worked yesterday" failures.

Containers attack drift at its root. Instead of shipping instructions for rebuilding your environment ("install these packages, create this user, copy these files") and hoping the server follows them identically, you ship the environment itself: a frozen, layered filesystem containing your binary and everything it needs, byte for byte the same on every machine that runs it. The promise is not that deployment becomes magic. The promise is that the artefact you tested is the artefact that runs.

That promise has precise boundaries, and knowing them is the difference between using containers and believing in them:

- Containers freeze the **userspace**: files, libraries, environment. They do not freeze the **kernel** — every container on a host shares that host's kernel.
- Containers do not fix bad configuration. They make configuration **explicit** (it must be supplied from outside the image), which is why Sessions 9 and 10 exist.
- Containers do not make state safe. A database in a container is still a database; Session 12 treats data as the one thing you cannot redeploy.

### Images, containers, registries

Three nouns carry the whole course. Keep them separate, because most beginner confusion comes from blurring them.

An **image** is an immutable, layered filesystem plus metadata (which process to start, which ports it claims, which environment defaults it carries). "Layered" is mechanical: an image is a stack of filesystem diffs. One layer adds the base operating system's files, the next adds your binary, the next sets a configuration file. Layers are content-addressed — identified by the hash of their contents — so identical layers are stored and transferred once, and shared between images. An image does nothing. It sits on disk like a class definition sits in source code.

A **container** is what happens when the kernel runs a process **from** an image: the image's filesystem becomes the process's root filesystem, and the process is placed inside a set of isolation boundaries described below. A container is a running (or stopped) process with an identity — like an object instantiated from a class. You can start many containers from one image; each has its own writable top layer for changes it makes while running, discarded when the container is removed.

A **registry** is a file server for images: it stores layers and the manifests that stack them, keyed by name and tag, and content-addressed by digest underneath. Docker Hub and the GitHub Container Registry (GHCR, which this course uses from Session 11 onwards) are registries. Pushing and pulling move layers, never running processes.

The **OCI specifications** (Open Container Initiative) standardise the image format and the runtime interface, which is why images built with Docker run under other runtimes unchanged. You are learning a format, not a vendor's product.

### A container is a process: namespaces and cgroups

Here is the fact the whole course rests on, and the correction to misconception 1 on the outline's list: **a container is not a lightweight virtual machine.** A virtual machine runs a whole second kernel on emulated hardware. A container is an ordinary Linux process that the kernel shows a **restricted view** of the system, plus **limits** on what it may consume. Two kernel mechanisms do the work.

**Namespaces** control what a process can see. Each namespace type isolates one resource:


| **Namespace** | **What the process sees as its own** |
| --- | --- |
| PID | A private process tree. Inside, the container's first process is PID 1; on the host it has an ordinary large PID. |
| NET | Private network interfaces, addresses, and ports. Two containers can both listen on port 8080 without colliding. |
| MNT | A private mount table — this is what makes the image's filesystem appear as the process's root. |
| UTS | A private hostname. The container can be called `api-1` while the host is called something else entirely. |
| IPC | Private inter-process communication (shared memory, message queues). |
| USER | A private mapping of user IDs — root inside the container can be an unprivileged user outside. |


**Cgroups** (control groups) control what a process may **use**: CPU time, memory, I/O bandwidth. Exceed the memory limit and the kernel kills a process in that cgroup — this is the origin of the famous `OOMKilled` container status you will meet in Session 6.

The worked example below makes the namespace idea concrete with evidence you can reproduce in thirty seconds — no Docker required, because namespaces are a kernel feature, not a Docker feature.

#### Worked example: the same binary in three worlds

The program `whoami` prints the identity of the process it runs in: its PID, its parent's PID, its hostname, its user and group IDs, its working directory, and how many environment variables it can see. It uses only `os` package calls — the same calls your services make.

```go
// Command whoami prints the identity of the process it runs in — the same
// binary shows a different world on the host and inside a container.
package main

import (
	"fmt"
	"os"
)

func main() {
	host, err := os.Hostname()
	if err != nil {
		host = "(unknown: " + err.Error() + ")"
	}
	wd, err := os.Getwd()
	if err != nil {
		wd = "(unknown)"
	}
	fmt.Printf("pid:       %d\n", os.Getpid())
	fmt.Printf("ppid:      %d\n", os.Getppid())
	fmt.Printf("hostname:  %s\n", host)
	fmt.Printf("uid/gid:   %d/%d\n", os.Getuid(), os.Getgid())
	fmt.Printf("workdir:   %s\n", wd)
	fmt.Printf("env vars:  %d\n", len(os.Environ()))
}
```

Run normally, it reports an unremarkable process. Output captured during this pack's production (your numbers will differ; the shape will not):

```text
pid:       72831
ppid:      72830
hostname:  htch-runtime
uid/gid:   0/0
workdir:   .../codecheck/ch01-whoami
env vars:  56
```

Now run the identical binary inside a fresh PID namespace, using `unshare`, the util-linux tool that starts a process with new namespaces — the same primitive container runtimes build on:

```sh
unshare -p -f --mount-proc ./whoami
```

```text
pid:       1
ppid:      0
hostname:  htch-runtime
uid/gid:   0/0
env vars:  56
```

Read that output carefully. The process believes it is PID 1 — the root of its own process tree — and that it has no parent (PPID 0). On the host, the very same process has an ordinary five-digit PID. Nothing about the binary changed; the kernel simply shows it a different PID namespace. This is not virtualisation. It is the same kernel, the same scheduler, the same process — wearing blinders. A container runtime (Docker, containerd) does exactly this, for all namespace types at once, plus cgroup limits, plus the image as the root filesystem.

The UTS namespace is just as quick to prove:

```sh
unshare -u -f sh -c 'hostname container-7f3a; ./whoami'
```

```text
pid:       73005
ppid:      73004
hostname:  container-7f3a
```

The hostname is `container-7f3a` inside the namespace and unchanged outside it. When Session 7's Compose stack gives services names like `db` and `redis` that resolve as hostnames, and when Kubernetes names pods, you are looking at this mechanism with tooling wrapped around it.

### Why Go is unusually container-friendly

A container image must contain everything the process needs at runtime. For an interpreted or VM-based stack that is a lot: a language runtime, standard libraries, every dependency, often a package manager's worth of supporting files — and each of those files is both bulk and attack surface. A Go program, by contrast, compiles to a **single native binary**. Built the way Session 3 teaches (static linking, `CGO_ENABLED=0`), that binary needs **nothing else in the filesystem at all**: no interpreter, no shared libraries, not even a shell. The smallest possible image for a Go service is your binary plus the two or three support files Session 3 adds deliberately — and nothing else. Every session that follows exploits this fact; it is why the production image in Session 4 ends up measured in tens of megabytes while doing everything the Session 2 image does in hundreds.

### Deepening: what an image actually is, on disk

When you `docker pull`, what arrives is not a monolith. An image in a registry is three kinds of object, all content-addressed:

+ A **manifest**: a small JSON document listing the image's configuration object and its ordered layer digests. The manifest's own digest is what Session 11 calls the image's identity — when two environments agree on the manifest digest, they agree on everything.
+ A **configuration object**: another JSON document — the default command, environment, exposed ports, user, and the **history** of how the image was built, including one entry per layer (and, the Session 10 trap, the build arguments recorded along the way).
+ The **layers themselves**: compressed tar archives of filesystem diffs, shared globally — if two images contain the same layer digest, the registry (and your disk) stores it once.

This anatomy explains several things that otherwise look like magic. `docker history` is readable because the configuration object carries the build history. Pulls are fast for similar images because unchanged layers never re-download. And `docker inspect` on an image showing a password is not a Docker bug — the configuration object faithfully recorded what a build step told it. You will use `docker buildx imagetools inspect <image>` in Session 11 to read a manifest's digest from the registry's side; read one this week as well, and find the layer list inside your own v1 image.

### Guided lab: first contact with Docker

Work on your own machine, where Docker is installed. (The pack's production sandbox has no Docker; every command in this lab is written for your machine and is part of core lab 1.)

+ Verify the installation and note the client/server split:
  ```sh
  docker version
  docker info | head -20
  ```
+ Run a throwaway container and look at it from three angles:
  ```sh
  docker run -d --name web -p 8081:80 nginx:alpine
  docker ps
  docker inspect web        # the full state, as JSON
  docker logs web
  docker exec web ps aux    # the process view from INSIDE
  ps aux | grep nginx       # ... and the same processes from the HOST
  ```
+ Compare: inside the container, nginx is PID 1 and almost alone. On the host, the same processes have ordinary PIDs and sit among everything else. You are watching the PID namespace from both sides — the same effect the `whoami` demo showed, now with real tooling.
+ Clean up completely and notice what survives:
  ```sh
  docker rm -f web
  docker images             # the image is still here; the container is not
  ```


> ***Guided lab.***
>
> 
> `docker ps` shows nothing running, `docker images` still lists what you pulled, and you can state, in one sentence each, what the image, the container, and the registry each are. If any of the three sentences uses the word "machine", redo the theory section — none of them is a machine.
> 


### Practice exercises

+ **(Core)** Write the deliverable inspection note: one page, your own words, defining image, container, registry, layer, and namespace, with one concrete example of each from the lab. (Core lab 1's evidence.)
+ **(Core)** Prediction drill: before running it, write down what `docker exec web cat /proc/1/cmdline` and host-side `ps` will disagree about, and why. Then run both and check your prediction.
+ **(Core)** Start two containers from the same image (`docker run -d --name a nginx:alpine`, then the same with `b`). Write a file inside `a` (`docker exec a touch /tmp/mine`). Show that `b` cannot see it, and explain which mechanism guarantees that.
+ **(Stretch)** Using `unshare` only — no Docker — reproduce the container illusion for a shell: new PID, mount, and UTS namespaces, a hostname of your choice, and `chroot` into an extracted image filesystem of your choice. Note every step Docker would have done for you.

### Common errors and pitfalls

- **"A container is a small VM."** It is a process with namespaces and cgroups on a shared kernel. The practical consequences: containers do not isolate kernel exploits, and a Linux container cannot run on a Windows kernel without a Linux VM quietly underneath (which is exactly what Docker Desktop does).
- **Deleting the container and expecting the image to be gone** (or the reverse). Containers and images have separate lifecycles; `docker rm` and `docker rmi` are different verbs for a reason.
- *Assuming `docker exec` will always be available for debugging.* Session 6 shows why: a minimal production image has no shell to exec into. The debugging habits you build this week must not depend on it.

### Session summary


> ***Key points.***
>
> 
> An image is an immutable layered filesystem; a container is a process run from that image inside namespaces (what it sees) and cgroups (what it may use); a registry stores and serves images. There is no virtual machine anywhere in the story. Go's single static binary is the ideal container citizen — the rest of this course is about cashing that in.
> 


### Recommended videos

- **Docker Explained: Containers Are Just Linux Processes (Namespaces & Cgroups)** — Nikhil Kumar (TechiNik), about 6 min. Namespaces at 2:17 and cgroups at 3:24 — the two mechanisms this session rests on. https://www.youtube.com/watch?v=2MksZ58EEYc
- **Docker Tutorial for Beginners: Images, Containers and Volumes Explained** — CodeFlow Daily, about 11 min. Watch the opening segments now (image vs container at 1:14 and 2:18); later segments return in Sessions 2, 4 and 6. https://www.youtube.com/watch?v=bgjw_UWfTws
