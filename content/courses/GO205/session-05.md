## Session 5 — Image Hygiene: Size, Security, and Operability

**Session 5 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session you can audit an image against a written standard, remediate or explicitly accept every finding, and give a container a working health signal — including on a base image with no shell in it.

### Theory: attack surface is what you ship

Every file in an image is a file an attacker can use if they ever get code execution in your container. The Session 2 image shipped a compiler, a shell, package tools, and several hundred megabytes of Debian — a workshop, handed to whoever breaks in. The Session 4 image ships two Go binaries and a minimal support set. That difference **is** the security argument for minimal images, and it is also where the outline's misconception 2 needs its correction: **smaller is not automatically secure.** A tiny image built on an outdated base, or carrying a binary with a known-vulnerable dependency, is small **and** vulnerable. Size shrinks the surface; **scanning, pinning, and updating** are the discipline that keeps it clean. This session installs that discipline:

- **Scan every image** with Trivy (this course's tool; Docker Scout is equivalent) and read the output honestly: severities count **known, catalogued** vulnerabilities in packages and libraries. A CRITICAL with a fixed version available is work to do. A finding in a package your code never executes is a different conversation — but it must be a conversation, recorded, not a shrug.
- **Pin by digest.** A tag is a mutable name; a digest (`image@sha256:...`) is the content's hash. Pin the base images you build on by digest, and update them deliberately — scan, bump, re-scan — rather than accidentally.
- **Run as non-root, with less.** The image already declares `USER nonroot`. At run time, least privilege continues: `--read-only` root filesystem where the service allows it, `--cap-drop ALL` unless a capability is demonstrably needed. These are flags, but the thinking is the skill: what does **this** process actually require?
- **Give the container a health signal.** An orchestrator — today Docker's own status, later Compose and Kubernetes — can only act on a sick container if something reports sickness. That is `HEALTHCHECK` plus the application's `/healthz`.

#### The healthcheck problem on empty images

A conventional healthcheck is a shell one-liner with `curl` or `wget`. Your production image has neither — no shell exists to run one. There are three honest solutions: use a base with a tool built in (you gave that up on purpose), let the **orchestrator** probe from outside (Compose and Kubernetes do exactly this, Sessions 7, 20, 21 — and it is the better default there), or ship a purpose-built probe program **inside** the image. This course teaches the third for standalone Docker `HEALTHCHECK`, because it works everywhere Docker runs and because writing it is twenty lines of Go you already know.

#### Worked example: healthprobe

```go
// Command healthprobe is a tiny HTTP checker designed to be copied into a
// scratch image as its HEALTHCHECK program: exit 0 only on HTTP 200.
package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	url := "http://127.0.0.1:8080/healthz"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("unhealthy:", err)
		os.Exit(1)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		fmt.Println("unhealthy: status", resp.Status)
		os.Exit(1)
	}
	fmt.Println("healthy")
}
```

The contract is the exit code: 0 means healthy, anything else means not. The Dockerfile wires it in (already present in Session 4's production file):

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/healthprobe", "http://127.0.0.1:8080/healthz"]
```

The probe is a real program with real behaviour — executed during this pack's production against the live ordersvc (it lives in the ordersvc module at `cmd/healthprobe`, so the production build compiles the very code printed here):

```text
$ healthprobe http://127.0.0.1:18205/healthz
healthy

$ healthprobe http://127.0.0.1:18205/healthz   # service stopped
unhealthy: Get "http://127.0.0.1:18205/healthz": dial tcp 127.0.0.1:18205:
connect: connection refused
```

Note what `/healthz` itself checks in ordersvc: it pings PostgreSQL **and** Redis with a two-second budget and returns 503 (`db unreachable` / `redis unreachable`) if either fails, 200 `{"status":"ok"}` only when both answer. A health endpoint that merely returns "the process is up" is a liveness signal; one that verifies the dependencies the next request will need is a **readiness** signal. GO206 deepens this distinction properly; for this course, the deploy and rollback gates of Session 18 rely on `/healthz` meaning "able to serve", and ordersvc is built to that contract.

#### Reading a scan honestly

Trivy's workflow in the lab is: `trivy image yourimage` — a table of vulnerabilities by severity, each naming the package, the installed version, and the fixed version where one exists. Your remediation loop per finding, in order: (1) is there a fixed version? update the base image or dependency; (2) is the vulnerable component actually present in your **final** image (build-stage findings are not shipped findings — Trivy scans what you point it at, so point it at the runtime image); (3) if no fix exists and the component truly ships, record an explicit acceptance with a reason and a review date in the scan-and-remediation report. What you may not do is lower the severity in your head because the deadline is near. The Week 1 milestone grades this report: static binary, non-root, pinned bases, **no findings unaddressed** — "addressed" includes a written acceptance; it does not include silence.

### Deepening: the image standard, written out

Session 5's deliverable includes a half-page standard; here is the course's own, as the model to adapt — every clause traceable to a session:


> 
> **Project image standard (GO205 reference).** (1) Bases are pinned by exact tag in the Dockerfile and by digest for release builds; `latest` appears nowhere. (2) Runtime images are scratch- or distroless-class; the only files beyond the base are the service binary, its health probe, and deliberately copied support files (CA bundle, tzdata, passwd) where the base lacks them. (3) Binaries are fully static (`CGO_ENABLED=0`), built with `-trimpath`, version-stamped by the pipeline. (4) Services run as a named non-root user (or its numeric UID); the image declares `USER`; CI fails a build that omits it. (5) Every service image carries a health mechanism: an in-image probe for `HEALTHCHECK`, and an application `/healthz` that verifies the dependencies the next request needs. (6) Images are scanned on every release build; CRITICAL/HIGH findings with available fixes block release; anything else unaddressed is recorded in the scan-and-remediation report with a reason and a review date. (7) No secret material in any layer, build argument, or `ENV` — verified by scanner and by `.dockerignore` review. (8) Base images are re-scanned monthly and bumped deliberately; a bump is a release, with the same gates.
> 


Two properties make a standard like this work rather than decorate. It is **checkable** — every clause has a mechanical or documentary test a reviewer can perform in minutes (the Week 1 milestone does exactly that). And it is **short enough to be remembered in an argument** — when a deadline pressures a clause, the team is renegotiating a named rule in the open, not discovering that no rule existed.

On reading scanner output, one more discipline: severity is a property of the **vulnerability**, not of **your exposure**. A CRITICAL in a library function your service never calls, in a package your final image does not contain, ranks below a HIGH in your TLS stack that every request traverses. Triage order: ships in the runtime image? reachable by your code paths? fix available? — then severity breaks ties. The remediation report's accepted-findings lines are where this reasoning is written down; "accepted, low reachability, review at next base bump" is a professional sentence, and the milestone grades it as one.

### Guided lab: audit your image

(Learner-machine; core lab 5.)

+ Install Trivy and scan your Session 4 image. Save the full output; it is the "before" half of your report.
+ Work the findings: bump base digests, update dependencies (`go get -u`, rebuild, rescan). Watch the count fall — and notice how much smaller the minimal image's report is than a scan of your Session 2 image. Scan that too; the contrast is the lesson.
+ Add `/healthz` to your service if it lacks one (with dependency checks, following the contract above), build the healthprobe in as a second binary, and add the `HEALTHCHECK`.
+ Run the container with `--read-only` and `--cap-drop ALL`; fix what the service legitimately needs (a writable `/tmp` is the usual case — mount a tmpfs for it rather than dropping the read-only flag). Then stop its database and watch `docker ps` report the container `(unhealthy)`.


> ***Guided lab.***
>
> 
> a scan-and-remediation report in which every original finding is fixed or explicitly accepted with a reason; the container demonstrably flips to unhealthy when its dependency dies; and the half-page **image standard** for the project — base pinning, non-root, scanning cadence, health contract — written down. That standard is the Week 1 milestone's yardstick.
> 


### Practice exercises

+ **(Core)** Core lab 5's report and image standard, committed.
+ **(Core)** Digest discipline: pin both stages of your Dockerfile by digest (`docker buildx imagetools inspect` finds them), rebuild, and show the build is reproducible — then write two sentences on what a digest pin does **not** protect you from.
+ **(Core)** Threat-model the Session 2 image in five bullet points: an attacker with code execution inside it can do what, that they cannot do inside the Session 4 image? Name the specific tools/files that make each point true.
+ **(Stretch)** Stretch exercise 2 (outline): add image signing with cosign to your local workflow — sign the image, verify it, and write the paragraph you would add to the image standard. (Session 15 revisits signing in the pipeline.)

### Common errors and pitfalls

- **Scanning the build stage and panicking** — or worse, scanning only the build stage and relaxing. Scan the artefact you ship.
- **Treating "0 CRITICAL" as "secure".** The scanner knows catalogued vulnerabilities in recognised packages. It says nothing about your code, your configuration, or a secret baked into a layer (Trivy has a secret scanner — Session 10 uses it — but the habit is not to put the secret there).
- **A healthcheck that always passes.** If the probe ignores non-200 statuses, or `/healthz` never checks anything, the HEALTHCHECK is decoration. The lab's stop-the-database step exists to prove the signal is real.
- **Running as root "temporarily" in the final image.** Temporary root ships. The uid is part of the image standard, and the Week 1 checkpoint checks it.

### Session summary


> ***Key points.***
>
> 
> Hygiene is a loop, not a property: pin digests, scan, remediate or record acceptance, repeat as bases age. Least privilege is expressed in the image (non-root user, minimal contents) and at run time (read-only filesystem, dropped capabilities). And a container earns its place in automation only with an honest health signal — on an empty base, a twenty-line Go probe provides it. Week 1 closes here: your image is production-grade. Week 2 puts it in a system.
> 


### Recommended videos

- **Trivy demo — container vulnerability scanner** — OtherDevOpsGene, about 4 min. The short version: image scan at 3:06, with Dockerfile analysis and secret scanning before it. https://www.youtube.com/watch?v=5MPbWzxWLLk
- **Docker Healthchecks and Restart Policies (step by step)** — jacar.es (Javier Cañete), about 3 min. A container forced unhealthy on purpose at 0:52 — exactly the state your HEALTHCHECK must be able to report. https://www.youtube.com/watch?v=lqutLTaUUuE
- **Complete Trivy Tutorial — End-to-End DevSecOps Security Scanning Guide** — Shubham Gour, about 1 h 40 min. Go deep on reading results at 15:15–20:12; the secret-scanning segment returns in Session 10. https://www.youtube.com/watch?v=gaUJfn54UPA
