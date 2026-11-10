## Session 20 — Kubernetes Workloads: Pods and Deployments

**Session 20 of 24 · about 2 hours (40 min theory / 80 min hands-on)**

**Objectives.** By the end of this session the Capstone API runs on your local cluster as a Deployment — and you have watched it do the two things that justify its existence: replace a deleted pod, and stall a bad rollout instead of completing it.

### Theory: Deployments, ReplicaSets, and the template

A **Deployment** object carries three load-bearing pieces: a **pod template** (the pod to make: containers, image, ports, configuration, probes), a **replica count** (how many), and a **selector** (which pods count as its own — matched by **labels**, the key-value tags that are the cluster's universal glue: selectors select by label, Services route by label, and nothing refers to anything by name where a label will do).

Between the Deployment and its pods sits a **ReplicaSet** — the controller whose entire job is "N pods matching this template exist". You rarely write one; the Deployment creates and manages ReplicaSets, one per template revision, which is how rollouts work: a template change creates a **new** ReplicaSet, and the Deployment shifts replicas from old to new under the **strategy** — for this course, `RollingUpdate` with `maxUnavailable: 0` and `maxSurge: 1`: never drop below the desired count; bring one new pod up, prove it ready, retire one old. Compare Session 18: the health gate, expressed as a controller's arithmetic.

Two probes complete the pod's contract, and they are Session 5's health idea at cluster altitude — with the distinction GO206 will deepen, stated here in its operational form: the **readiness probe** decides whether the pod receives traffic (fail → removed from the Service's endpoints, not killed); the **liveness probe** decides whether the container is restarted (fail → the kubelet restarts it). Wiring both to `/healthz` is correct for a service whose health endpoint verifies its dependencies for readiness; think before making a dependency outage trigger **restarts** via liveness — a database blip must not become a pod massacre — and know that this nuance is a deliberate exam topic.

**Resources** are the cgroup idea (Session 1) wearing YAML: **requests** (what the scheduler reserves for the pod; placement arithmetic uses these) and **limits** (the ceiling the kubelet enforces; exceed memory and the pod is OOMKilled — Session 6's exit 137, now with a manifest author). Setting both from measurement, not vibes, is the production habit; the values below are sane starting points for this service class.

### Worked example: deployment.yaml

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ordersvc
  labels:
    app: ordersvc
spec:
  replicas: 2
  selector:
    matchLabels:
      app: ordersvc
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 0
      maxSurge: 1
  template:
    metadata:
      labels:
        app: ordersvc
    spec:
      containers:
        - name: ordersvc
          image: ghcr.io/example/ordersvc:v1.4.2 # digest pin in real use
          ports:
            - containerPort: 8080
          env:
            - name: ADDR
              value: ":8080"
          envFrom:
            - configMapRef:
                name: ordersvc-config
            - secretRef:
                name: ordersvc-secrets
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
            limits:
              cpu: "500m"
              memory: "256Mi"
          readinessProbe:
            httpGet:
              path: /healthz
              port: 8080
            initialDelaySeconds: 2
            periodSeconds: 5
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 10
```

Syntax-verified as YAML during pack production; the cluster run is the lab. Read it as Session 9 translated: literal, non-sensitive settings inline (`ADDR`) and in the ConfigMap; everything else by reference (`envFrom` the ConfigMap and Secret of Session 21); the image identified by the pipeline's version tag — the comment marks where the digest discipline of Session 11 lands in real use. Note what is **absent**: no database, no Redis. The lab runs the API against backing services as simple in-cluster deployments (Session 21's lab makes the request path work); production-grade data on Kubernetes is deliberately beyond this course's fundamentals scope, and pretending otherwise would be the session's one dishonesty.

### Deepening: revisions, ReplicaSets, and rollout history

The Deployment's bookkeeping, visible with two commands the lab will use. Each template change increments the Deployment's **revision** and creates a new ReplicaSet; the old ReplicaSet is scaled to zero but **kept** — its pods are gone, its record remains, and `kubectl rollout history deployment/ordersvc` lists the revisions. `rollout undo` is then not a redeploy: it re-applies the previous template (a new revision copying the old one's content), and the Deployment shifts replicas back under the same strategy arithmetic. The parallel with Session 18 is exact and worth stating once, plainly: the symlink design keeps **release directories** on disk and re-points; Kubernetes keeps **ReplicaSets** in etcd and re-points. Both refuse to rebuild during a rollback; both bound their history (ReplicaSets by `revisionHistoryLimit`, release directories by your retention policy — Session 11's exercise made you size it).

One mechanical subtlety separates competent operators from lucky ones: a rollout is triggered by a **template** change only. Editing the replica count scales; editing the image, the env, or an annotation rolls. This is why Session 21's pitfall — ConfigMap edits not restarting pods — has its standard remedy: change a template annotation (a "restarted-at" timestamp is the conventional choice) so the controller performs a proper rolling replacement, rather than deleting pods by hand and hoping the replacement picks up new configuration evenly. It also explains a classic confusion: `kubectl apply` of an unchanged manifest during an incident changes **nothing**, however hard you type it. Desired state was already that; the loop had already converged. Debugging belongs in `describe` and `logs`, not in re-applying.

### Guided lab: two failure observations

(Learner-machine, local cluster; core lab 20.)

+ Apply the Deployment (with Session 21's ConfigMap/Secret applied first, or minimal stand-ins your instructor provides). `kubectl get pods -w` until both replicas are `Running` and `READY 1/1` — readiness, not just existence.
+ **Observation 1 — self-healing.** Delete one pod by name. Watch the ReplicaSet replace it to restore the count, and note the new pod's name and age: replacement, not resurrection.
+ **Observation 2 — the stalled rollout.** Edit the image to a tag that does not exist (`v9.9.9-nope`), apply, and watch `kubectl rollout status deployment/ordersvc`: new pods fail with `ImagePullBackOff`, the rollout **stalls**, and — the point — the old replicas keep serving, because `maxUnavailable: 0` forbids trading working pods for broken promises. Roll back with `kubectl rollout undo` and record how the Deployment's revision history made that a single fact rather than a rebuild. (The parallel with Session 18 is intentional and worth one sentence in your notes: same discipline, controller instead of script.)
+ Record both observations with the exact `kubectl` outputs (the deliverable).


> ***Guided lab.***
>
> 
> two healthy replicas; a deleted pod replaced; a bad rollout stalled with service intact, then undone. Your notes can state, from evidence, what a Deployment guarantees — and what it does not (it never promised the **image** was good; it promised the **count and the process**).
> 


### Practice exercises

+ **(Core)** Core lab 20: the Deployment manifest plus the two failure-observation notes.
+ **(Core)** Strategy arithmetic: with `replicas: 4`, `maxSurge: 1`, `maxUnavailable: 0`, walk a rollout step by step — pods old/new at each stage, and the minimum available count throughout. Then state the user-visible difference if `maxUnavailable` were 1.
+ **(Core)** Probe judgment: your `/healthz` fails when Redis is down. Argue the readiness/liveness wiring for (a) this API, (b) a stateless token-validation service, in four lines each — GO206 will grade the depth; this session grades that the distinction is load-bearing in your reasoning at all.
+ **(Stretch)** Stretch exercise 6 (outline): add the HPA manifest from the pack's materials (CPU target 70%, 2–5 replicas) and generate load against the service; observe scaling decisions in `kubectl get hpa`. Manifest only, no tuning — the observation is the exercise.

### Common errors and pitfalls

- **Selector/template label mismatch.** The Deployment's `matchLabels` must match the template's labels exactly, or the API server rejects the object — a kindness, since the alternative is a controller adopting strangers' pods.
- *`kubectl edit` as a workflow.* Live edits evaporate at the next `apply` and leave no record. Manifests live in git (Session 21's set joins the repository); the cluster is applied **from** the record, never edited **as** the record.
- **Requests set to fantasy numbers.** Absurd requests starve the scheduler (pods Pending while nodes idle); absent limits invite the noisy neighbour to eat the node. Both numbers come from watching the real workload — GO206's load work feeds exactly this.
- **Assuming a completed rollout means a working service.** `rollout status` proves pods became ready **by the probe's definition**. If the probe is shallow, the proof is shallow — Session 5's warning, at cluster scale.

### Session summary


> ***Key points.***
>
> 
> A Deployment declares a pod template and a count; ReplicaSets maintain the count; rolling updates shift revisions under surge/availability arithmetic that refuses to trade working pods for unproven ones; probes wire the service's own health into traffic and restart decisions; labels are the glue. You watched it heal a deletion and stall a bad image — reconciliation, observed twice. Session 21 gives those pods stable networking and supplied configuration.
> 


### Recommended videos

- **Kubernetes Tutorial for Beginners: Pods, Services and Deployments Explained** — CodeFlow Daily, about 12 min. The YAML walkthrough at 6:03 and labels/selectors at 7:26 are this session's manifest, narrated; scaling and self-healing at 8:34 is the lab's observation 1. https://www.youtube.com/watch?v=bFFXmeGjrcQ
