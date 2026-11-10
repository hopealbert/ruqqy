## Session 21 — Kubernetes Networking and Configuration: Services, ConfigMaps, Secrets

**Session 21 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session the deployed Capstone workload has stable networking and externally supplied configuration — Sessions 9 and 10's discipline, re-expressed as cluster objects — and an order request completes end-to-end inside the cluster.

### Theory: stability in front of fluid pods

Pods are replaceable and their IPs are ephemeral (Session 20), so nothing may address a pod directly. A **Service** is the stable front: a name, a virtual IP, and a port, backed by whichever pods currently match its selector **and pass readiness**. Cluster DNS makes the name resolvable from any pod (`ordersvc`, or `ordersvc.<namespace>.svc.cluster.local` in full) — the same service-name-as-hostname experience Compose gave you in Session 7, now maintained by a controller watching pod health instead of a static file. The types, by reach:


| `ClusterIP` | The default. Reachable only inside the cluster. Where internal APIs live. |
| --- | --- |
| `NodePort` | Also opens a high port on every node. A blunt instrument; mostly a building block and a debugging aid. |
| `LoadBalancer` | Asks the cloud provider for a real external load balancer. The production front door where available. |


**Ingress** sits one level up: HTTP routing rules (hostnames, paths) into Services — Session 17's reverse proxy re-implemented as cluster objects by an ingress controller. This course treats Ingress at concept level (per the fundamentals scope): know what it is for, and that your Caddy instincts transfer.

#### Configuration as objects

**ConfigMaps** hold non-secret configuration as key-value data; **Secrets** hold sensitive values in the same shape. Both inject into pods as environment variables (Session 20's `envFrom` — the application's loader cannot tell the difference, which is the point: Sessions 9–10's code does not change) or as mounted files (the `_FILE` pattern works here too, and is the better choice for the database URL). Session 9's reference table maps to these objects one-for-one; the migration of a value from ConfigMap to Secret when it is reclassified remains a YAML move, not a code change.

And the sentence this session exists to make unforgettable (misconception 11): **a Kubernetes Secret is base64-encoded, not encrypted.** The encoding is a transport format, visible to anyone who can read the object: `kubectl get secret -o yaml` plus a base64 decode is the whole "attack". Real protection comes from layers this course names honestly and does not pretend to master in one session: etcd encryption at rest (a cluster configuration), RBAC (who may read Secrets at all — the operative control), and external secret stores with an operator syncing them (the production pattern, named for your further study). Treat Secrets as **configuration plumbing with access control**, and the Capstone's posture stays sound; treat them as a vault, and it does not.

### Worked examples: the three objects

```yaml
apiVersion: v1
kind: Service
metadata:
  name: ordersvc
spec:
  type: ClusterIP
  selector:
    app: ordersvc
  ports:
    - name: http
      port: 80
      targetPort: 8080
```

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: ordersvc-config
data:
  APP_ENV: "prod"
  REDIS_ADDR: "redis:6379"
```

```yaml
# Kubernetes Secrets are base64-encoded, NOT encrypted (Session 21).
# This file carries a placeholder only — real values are created with
# kubectl create secret or a secrets operator, never committed.
apiVersion: v1
kind: Secret
metadata:
  name: ordersvc-secrets
type: Opaque
stringData:
  DATABASE_URL: "REPLACE-ME-not-a-real-credential"
```

All three YAML syntax-verified during pack production. Details to internalise: the Service's `selector` matches the Deployment's pod labels — that single shared word `ordersvc` is the entire routing table. The ConfigMap's `REDIS_ADDR: redis:6379` resolves because a Redis Service of that name exists in the lab cluster — DNS by service name, again. The Secret uses `stringData` (write-only convenience: the API server encodes it on apply) and — in the repository — **never the real value**: the committed file is a placeholder with a comment explaining why, and the real Secret is created imperatively or by an operator. A committed real Secret is Session 10's git leak wearing cluster clothes, base64 and all.

### Deepening: names, and the three ways configuration enters a pod

Cluster DNS names, completely: a Service `ordersvc` in the same namespace resolves as `ordersvc`; from another namespace, `ordersvc.<namespace>`; the fully qualified form is `ordersvc.<namespace>.svc.cluster.local`. Pods resolve Services, never each other (by design — Session 20's fluidity), and the search domains in a pod's `/etc/resolv.conf` are what make the short forms work — supplied by the platform, exactly as Docker's embedded DNS supplied them in Session 7. When a name fails in-cluster, the debugging order is: does the Service exist, does it have endpoints (`kubectl get endpoints`), and only then DNS itself — in practice the endpoints are empty (a selector/readiness problem wearing a DNS costume) far more often than DNS is broken.

Configuration enters a pod three ways, and the choice is a design act: (1) **environment variables** via `env`/`envFrom` — simplest, visible in `kubectl describe pod`, fixed at pod start, and (for Secrets) exposed in the process environment with Session 10's caveats; (2) **mounted files** — ConfigMap/Secret as a volume; files update in place when the object changes (the application must re-read them, which most do not), permissions are set by the mount, and the `_FILE` convention from the VPS layout transfers unchanged; (3) **downward API / arguments** — niche, for identity metadata rather than configuration proper. The course's Capstone uses (1) in the lab for legibility and exercise 4 converts the database URL to (2) — the same graduation the VPS layout made in Session 16, for the same reason: the highest-value credential gets the delivery with the smallest exposure shape, and the application's loader cannot tell the difference. That indifference is the architecture working: delivery is a platform decision, revisited per platform, while the code's contract (`DATABASE_URL` or its `_FILE`) never changes.

### Guided lab: an order, in-cluster

(Learner-machine, local cluster; core lab 21.)

+ Apply ConfigMap, Secret (with a **lab-grade** database credential created via `kubectl create secret`, not committed), Service, and the Session 20 Deployment. Provide PostgreSQL and Redis as simple single-pod in-cluster deployments with Services (explicitly a lab convenience — say so in your notes).
+ From a throwaway pod (`kubectl run probe --rm -it --image=busybox -- sh`) resolve `ordersvc` by DNS and call `/healthz` through the Service — not a pod IP.
+ Complete the order flow: `kubectl port-forward svc/ordersvc 18080:80`, then place and fetch an order from your host through the forward. The full path — your curl, the Service, a ready pod, the database — has now run inside the cluster.
+ Decode your own Secret from the cluster (`kubectl get secret ordersvc-secrets -o jsonpath=...` then base64) and write the one paragraph your future team needs: what protects this value in **this** cluster (kind: your laptop's disk and your user account), and what would protect it in a managed cluster.


> ***Guided lab.***
>
> 
> DNS by service name works, an order completes end-to-end in-cluster, and the Secret's protection paragraph is written from the decode you performed on your own object — not from documentation memory.
> 


### Practice exercises

+ **(Core)** Core lab 21's three manifests (values redacted in git) plus the working in-cluster request.
+ **(Core)** Choose the Service type for three consumers: (a) the GO204 worker calling the API inside the cluster; (b) a developer's laptop reaching a staging API; (c) the public internet reaching production. Justify each — and name what sits in front for (c) in the architecture this course would actually deploy today.
+ **(Core)** ConfigMap or Secret, with reasons: `APP_ENV`; the database URL; a third-party API key with a rate limit; a feature-flag set; the TLS certificate for an internal service. One of the five has a genuinely argued both-ways answer — identify it and argue both ways.
+ **(Stretch)** Convert the Secret delivery from `envFrom` to a mounted file plus `DATABASE_URL_FILE`, mirroring the VPS layout exactly. List what changed (manifest only? code? neither?) and what the conversion buys in the `/proc` exposure terms of Session 10.

### Common errors and pitfalls

- **Committing real Secrets "because they are encoded".** The paragraph you wrote in the lab exists to prevent exactly this commit. Placeholders in git; values via `kubectl create secret` or an operator.
- **Selector drift.** Rename a label in the Deployment, forget the Service: traffic stops while every pod is healthy — the Session 6 class of failure ("configuration wearing container clothes") at cluster scale. The checksum is `kubectl get endpoints ordersvc`: empty means the selector matches nothing ready.
- **Assuming ConfigMap edits restart pods.** They do not (env-injected values are fixed at pod start; mounted files update, eventually, and most apps never re-read). A configuration change is a rollout: touch the template (a restarted-at annotation is the common nudge) and let Session 20's strategy do it safely.
- **Reaching for NodePort as the production answer.** It exposes the service on every node at a memorable port with no TLS, no routing, and no manners. ClusterIP inside, Ingress or LoadBalancer at the edge.

### Session summary


> ***Key points.***
>
> 
> Services give fluid pods a stable name and address, routed by label selector and readiness; cluster DNS makes service names the addressing scheme, exactly as in Compose. ConfigMaps and Secrets supply configuration and sensitive values to an unchanged loader — with Secrets understood as base64 plumbing under access control, never encryption. The Capstone now runs on a cluster. Session 22 asks the adult question: should it?
> 


### Recommended videos

- **Kubernetes Tutorial for Beginners: Pods, Services and Deployments Explained** — CodeFlow Daily, about 12 min. Services at 3:34 and the YAML walkthrough at 6:03 frame this session's objects. https://www.youtube.com/watch?v=bFFXmeGjrcQ
- **Docker and Kubernetes — Full Course for Beginners** — Amigoscode & TechWorld with Nana (freeCodeCamp.org), about 4 hours in full. Watch only **Config Map and Secret** at 3:12:51 — this session's objects used inside a worked project. https://www.youtube.com/watch?v=Wf2eSG3owoA
