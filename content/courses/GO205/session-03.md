## Session 3 — The Go Static Binary Advantage: Scratch and Distroless

**Session 3 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can produce a fully static Go binary, run it on scratch and distroless bases, and diagnose — from the error message alone — the three classic failures of empty images.

### Theory: what "static" actually buys you

When the Go toolchain links a binary with CGO enabled (the default when a C compiler is present), the result usually depends on the host's C library: at load time the dynamic linker must find `libc` and friends, or the program does not start. Build with `CGO_ENABLED=0` and the toolchain links everything — including the DNS resolver and user lookups, implemented in pure Go — into the binary itself. The result is **statically linked**: it makes syscalls directly and needs no other file on the system to run.

You do not have to take this on faith; it is checkable in one command, and this pack checked it during production. The same ordersvc source, built both ways:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ordersvc-static .
go build -o ordersvc-dynamic .
file ordersvc-static ordersvc-dynamic
ls -l ordersvc-static ordersvc-dynamic
ldd ordersvc-static
```

Real output (the pack's build, Go 1.27.3):

```text
ordersvc-static:   ELF 64-bit LSB executable, x86-64, statically linked, stripped
ordersvc-dynamic:  ELF 64-bit LSB executable, x86-64, dynamically linked,
                   interpreter /lib64/ld-linux-x86-64.so.2
-rwxr-xr-x  12988576  ordersvc-static
-rwxr-xr-x  18861791  ordersvc-dynamic
ldd ordersvc-static -> "not a dynamic executable"
```

Two facts to carry. First, the static binary is **smaller** here — stripping (`-s -w`) plus the absence of C interop outweighs the bundled resolver. Second, and decisive for containers: `not a dynamic executable` means the static binary can be the **only file** in its filesystem and still run. The dynamic one cannot: copy it alone into an empty image and the kernel refuses with the famously misleading `no such file or directory` — the file exists; its **interpreter** does not. That error is misconception 8 from the outline, and it has wasted more developer-hours than almost any other in container work. When you see it on an empty base, think "dynamic binary", not "missing file".

CGO's trade-offs, honestly stated: with `CGO_ENABLED=0`, DNS resolution uses Go's own resolver (which reads `/etc/resolv.conf` but may differ from the system resolver in exotic split-DNS setups), and `os/user` lookups read `/etc/passwd` directly rather than consulting system databases. For the overwhelming majority of services — including every service in this programme — those behaviours are fine, and the deployment win is enormous. If a dependency **requires** CGO (some SQLite drivers famously do), that is a genuine constraint to design around, not a reason to ship glibc everywhere by default.

### The empty bases: scratch and distroless

**scratch** is not an image so much as the absence of one: an empty filesystem. No shell, no coreutils, no libc — and, the two that bite, **no CA certificate bundle** and **no timezone database**, and no `/etc/passwd`. Whatever your process needs, you copy in explicitly, file by file.

**distroless** (Google's `gcr.io/distroless` family) is the curated middle path: the image contains essentially only the runtime support files — for `distroless/static`, the CA certificates and tzdata — plus a prepared `nonroot` user (uid 65534). No shell, no package manager, nothing to execute even if an attacker reaches your process. This course's production Dockerfile (Session 4) standardises on distroless; scratch remains the right answer when you want absolute control over every byte, and Session 3's lab builds both so you can compare with your own hands.

#### The three failures of empty images

Each is deterministic, and each has a one-file fix. Learn to read them on sight.

+ **TLS verification fails.** Your service calls an HTTPS API and dies with `x509: certificate signed by unknown authority`. Nothing is wrong with the certificate — your image contains no root CAs to verify it **against**. Fix: copy `ca-certificates.crt` in (scratch), or use distroless/static, which carries it.
+ **Times are wrong or zones are missing.** `time.LoadLocation("Europe/London")` errors, or every log line is UTC when it should not be. The binary contains no tzdata. Fix: copy `/usr/share/zoneinfo` in, or import `_ "time/tzdata"` in Go and embed it (GO101 taught the blank import; know both, prefer the image copy for services that also shell out — yours will not).
+ **Running as a named user fails.** `USER app` in a scratch image with no `/etc/passwd` cannot resolve `app`. Fix: copy in a one-line passwd file (the worked example below does exactly this), use a numeric `USER 65534`, or use distroless's prepared `nonroot`.

#### Worked example 1: the x509 failure, reproduced and fixed

This failure is not hypothetical, and you do not need Docker to meet it — the mechanism is "a process whose root pool lacks the CA that signed the server's certificate", reproducible anywhere. The probe program makes one HTTPS request with the system pool and prints the outcome:

```go
// Command tlsprobe makes one HTTPS request using the system certificate
// pool. On scratch (no CA certificates copied in) it fails with the exact
// x509 error this chapter teaches you to recognise and fix.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	url := "https://example.com/"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("request failed:", err)
		os.Exit(1)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64))
	fmt.Printf("GET %s -> %s (%d bytes read)\n", url, resp.Status, len(body))
}
```

During this pack's production, the probe was run against a local TLS server in two configurations (executed, real output):

```text
$ tlsprobe https://localhost:29117/        # root pool WITHOUT the signing CA
request failed: Get "https://localhost:29117/": tls: failed to verify
certificate: x509: certificate signed by unknown authority
exit: 1

$ SSL_CERT_FILE=ca.pem tlsprobe https://localhost:29117/   # CA supplied
GET https://localhost:29117/ -> 200 ok (64 bytes read)
exit: 0
```

`SSL_CERT_FILE` stands in for "the CA bundle the image provides": on a real scratch image there is no bundle at all until your Dockerfile copies one, and Go's pool is correspondingly empty. Same binary, same server, same certificate — the only variable is whether the roots were **present**. In the lab you will reproduce this inside an actual scratch container; the error text will be identical.

#### Worked example 2: the scratch Dockerfile

```dockerfile
# syntax=docker/dockerfile:1
# Session 3 variant: same build stage, scratch runtime.
# Everything the binary needs must be copied in deliberately.
FROM golang:1.27.3-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags "-s -w -X main.buildVersion=${VERSION}" \
      -o /out/ordersvc .
# A passwd file so the process can run as a named non-root user.
RUN printf 'app:x:65534:65534::/nonexistent:/usr/sbin/nologin\n' > /out/passwd

FROM scratch
# Without these two lines: x509 failures on HTTPS calls, and UTC-only
# timestamps with wrong local times.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=build /out/passwd /etc/passwd
COPY --from=build /out/ordersvc /ordersvc
EXPOSE 8080
USER app
ENTRYPOINT ["/ordersvc"]
```

Every line of the final stage answers one of the three failures or the non-root requirement (a course-wide rule from this session on: services never run as root — a compromised root process in a container is root on a shared kernel's doorstep; Session 5 formalises it). The build stage already introduces two habits Session 4 develops fully: building with `CGO_ENABLED=0` under a named stage, and stamping the version into the binary with `-X main.buildVersion` — the mechanism your `/version` endpoint, your CI tags, and your rollback drills all read back later.

The distroless variant of the same image is the same build stage with a final stage of `FROM gcr.io/distroless/static-debian12:nonroot`, copies of just the binary, `USER nonroot:nonroot`, and the same entrypoint — no cert, tzdata, or passwd copies, because the base carries them.

### Deepening: the two CGO trade-offs, examined

**DNS.** With CGO enabled, Go's resolver defers to the system's — honouring `nsswitch.conf`, mDNS, and whatever order the host's libraries implement. With `CGO_ENABLED=0`, the pure Go resolver reads `/etc/resolv.conf` and speaks DNS itself. The observable differences arise at the edges: hosts files are honoured by both (the Go resolver reads `/etc/hosts` directly); exotic system configurations (LDAP-backed hosts, split resolvers chosen per-domain by systemd-resolved's link logic) may diverge. Inside a container, `/etc/resolv.conf` is supplied by the runtime — which is why name resolution inside your Compose stack (Session 7) behaves identically under the static build: the file exists, the Go resolver reads it, the embedded DNS answers service names. The one environment where this session's advice inverts is a binary that must resolve through the host's **system** policy on a workstation — a CLI tool's problem, not a service's.

**Users.** `os/user.Current()` under CGO asks the system databases; under pure Go it parses `/etc/passwd` itself. On scratch, with no passwd file, lookups fail — one more reason the worked example copies a one-line passwd in (or uses distroless's prepared entry). Note the asymmetry the security review cares about: a **numeric** `USER 65534` needs no file at all, which is why numeric UIDs are the most portable form of the non-root rule.

**A third path for tzdata**, promised in the theory: importing `_ "time/tzdata"` embeds the timezone database **in the binary** (a few hundred kilobytes). It travels with the artefact — no image copy to forget — and is the right choice for a CLI or a binary distributed outside your own images. Inside this course's images the Dockerfile copy is preferred for services, because the file is shared by everything in the image and visible to inspection; know both, and be able to say why you chose.

### Guided lab: three images, one service

(Learner-machine lab; core lab 3.)

+ Add the scratch Dockerfile above (as `Dockerfile.scratch`) and a distroless variant to your GO106 service's repository, adapted to your binary's name.
+ Build all three — v1 (Session 2), scratch, distroless — and tabulate: image size, what's inside (`docker run --rm yourimage ls` will fail instructively on the minimal ones; use `docker history` and `docker image inspect` instead), and whether the service starts.
+ Break it on purpose: remove the CA-certificates copy from the scratch variant, add a call to any HTTPS endpoint to your service if it lacks one (the probe above is enough), rebuild, and capture the x509 error verbatim in your notes. Restore the line.
+ Set a non-root `USER` on all minimal variants and prove the process runs as that uid (`docker exec` will not help you on scratch — read `/proc` from the host side: `docker top`, or inspect the process on the host).


> ***Guided lab.***
>
> 
> a completed comparison table (v1 / scratch / distroless) with real sizes from your builds, the x509 error captured and fixed, and every minimal image running its process as a non-root user. Expect the minimal images to land in the tens of megabytes against v1's hundreds — your exact numbers are the deliverable.
> 


### Practice exercises

+ **(Core)** Core lab 3's comparison table, committed with the two new Dockerfiles.
+ **(Core)** Error reading: a colleague's scratch container loops with `exec /ordersvc: no such file or directory`. Write the three questions you ask (or checks you run) in order, and the fix each answer implies. One of the checks is a single command on the build machine from this session's worked example.
+ **(Core)** Explain, in at most six sentences, why `CGO_ENABLED=0` changes the DNS behaviour of your binary, and name one situation in which that could matter.
+ **(Stretch)** Build the same service with `-ldflags "-s -w"` and without, and with `CGO_ENABLED` on and off: four binaries, four sizes, four `file` outputs. Present the matrix and argue — for a CPU-bound internal tool rather than a public API — whether the conclusions change.

### Common errors and pitfalls

- *`no such file or directory` for a file that demonstrably exists.* It is the interpreter that is missing: a dynamically linked binary on an empty base. Check with `file` and `ldd` before touching the Dockerfile.
- **Disabling TLS verification "to fix" the x509 error.** `InsecureSkipVerify: true` makes the error vanish and the security property with it. The fix is one copied file. Any occurrence of that identifier in a codebase is a finding (Session 5's scan looks for its cousins).
- *Running as root because `USER` "didn't work".* It did not work because there was no passwd entry — a one-line file — or because a numeric uid was needed. Root is not the fallback; it is the failure.
- *Copying the entire `/etc/ssl` directory or the whole build filesystem "to be safe".* Deliberate copies are the discipline of this session: each file in the final image should have a sentence explaining why it is there.

### Session summary


> ***Key points.***
>
> 
> `CGO_ENABLED=0` produces a binary that needs nothing — and an empty image provides nothing, including CA roots, tzdata, and users. Scratch plus three deliberate copies, or distroless with them built in: either way the production image shrinks from hundreds of megabytes to tens, and every remaining file is there on purpose. Next session separates build from runtime properly with multi-stage builds, and makes rebuilds fast.
> 


### Recommended videos

- **Multi-Stage Docker Builds: Smaller, More Secure Images (step by step)** — jacar.es (Javier Cañete), about 3 min. A Go HTTP server taken to a minimal final stage; compare its last stage with this session's scratch build — same idea, which Session 4 formalises. https://www.youtube.com/watch?v=qm_uDi638sU
