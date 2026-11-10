## Session 19 — Kubernetes: What Problem It Solves (Concepts and a First Cluster)

**Session 19 of 24 · about 2 hours (50 min theory / 70 min hands-on)**

**Objectives.** By the end of this session you can explain Kubernetes' purpose and core architecture in plain terms — and, just as important, name the limits of your current VPS setup that make an orchestrator worth its complexity. Then you will stand up a local cluster and explore it with `kubectl`.

### Theory: start from what one server cannot do

Your Capstone runs on one VPS under systemd. Be precise about what that gives you, because Kubernetes is the answer to a specific list of lacks:


| **One VPS + systemd** | **What is missing** |
| --- | --- |
| Restarts a crashed process | If the **machine** dies, everything on it is down until a human rebuilds it elsewhere |
| Runs the services you installed | No **scheduling**: nothing decides where workloads should run across several machines |
| One copy of each service | No **self-healing at the workload level**: nothing maintains "two copies of the API, always" as a fact |
| Manual, scripted scaling — install on a bigger box | No elastic response to load across machines |
| You wire services by hand | No built-in service discovery, load balancing, or configuration objects as platform features |


Kubernetes is a **cluster operating layer** that supplies exactly those: you declare the desired state of workloads; controllers work continuously to make reality match. That loop — **declarative desired state plus reconciliation** — is the single idea from which everything else in Week 4 follows. You do not tell Kubernetes "start a container"; you submit an object saying "two replicas of this image should exist", and when a node dies or a pod crashes, the reconciliation loop notices the gap between desired (2) and actual (1) and closes it. Your deploy script's health gate pursues the same end by procedure; Kubernetes pursues it by architecture — at the price of running the architecture.

#### The architecture, as a mental model

- **Nodes** are machines (in this course, your laptop pretending, via kind; in production, VMs or bare metal). **Worker nodes** run workloads; **control-plane** nodes run the platform's brain.
- The **control plane**'s parts, at the depth this course needs: the **API server** (the front door — every object is created, read, and watched through it; `kubectl` talks to nothing else), **etcd** (the cluster's store of desired and observed state), the **scheduler** (decides which node a new pod lands on), and **controllers** (the reconciliation loops, one per object kind, each endlessly comparing desired with actual).
- A **Pod** is the atomic unit of work: one or more containers that share a network namespace (one IP, `localhost` between them) and can share volumes. Pods are mortal and are not restarted — they are **replaced**. Anything that must survive names something above the pod.
- Above pods, the vocabulary the next two sessions use: **Deployment** (maintains N pod replicas of a template, rolls changes), **Service** (a stable network name and load-balancing in front of a shifting set of pods), **ConfigMap** / **Secret** (configuration and sensitive values as objects — Sessions 9–10 with cluster plumbing), **Ingress** (HTTP routing into the cluster — Session 17's proxy job, as an object).

Everything is an object in YAML, applied with `kubectl apply -f`, inspected with `kubectl get` / `describe`. If that rhythm feels like Compose grown up — services declared in YAML, names resolving by DNS — the resemblance is real, and Sessions 20–21 exploit it deliberately. The differences are the point of Session 22: cluster scope, reconciliation, and a control plane you must also operate (or rent, as managed Kubernetes).

**Local clusters:** `kind` (Kubernetes in Docker) runs a real, disposable cluster as containers on your machine — the course's lab platform. Minikube is the sanctioned alternative. Neither is a toy: the API, scheduler, and controllers are the genuine article; only the "hardware" is pretend, which is exactly the right trade for learning the object model.

### Deepening: kind's trick, and the kubectl verb map

kind (Kubernetes in Docker) deserves one honest paragraph, because it recycles everything you know: each "node" in your cluster is a **container** on your machine running the node's components, and the cluster is a small society of containers pretending to be machines. Session 1's lesson applies recursively — the nodes are processes with namespaces; the pods inside them are processes again. This is not a cheat for learning purposes: the API server, scheduler, and controllers are the genuine upstream binaries, and every object behaviour you observe (scheduling, reconciliation, probes) is the production behaviour. What kind cannot teach is equally worth naming: real machine failure, real networking between hosts, cloud load balancers, and cluster upgrades under load. The course's scope statement (fundamentals) is precisely the set kind teaches faithfully.

The verb map for the week's work — `kubectl` addresses **objects through the API server**, always in the pattern verb + resource + name, with `-o yaml`/`-o wide` and `describe` as the universal magnifiers:


| `get` | List or fetch objects; `-w` watches the reconciliation loop work in real time. |
| --- | --- |
| `describe` | One object, human-expanded, **including its events** — the scheduler's and controllers' explanations live here; it is the first command of every debugging session in Week 4. |
| `apply -f` | Declare desired state from a file (create or update); the course's only sanctioned write path, because the file is in git. |
| `delete` | Remove an object — or, on a pod owned by a Deployment, demonstrate why ownership matters. |
| `logs` | A pod's container stdout/stderr — Session 6's contract, honoured by the platform. |
| `rollout` | `status`, `history`, `undo` — the Deployment revision machinery of Session 20. |


### Guided lab: a cluster of one's own

(Learner-machine; core lab 19.)

+ Install `kind` and `kubectl`; create the cluster (`kind create cluster`) and point `kubectl` at it (`kubectl cluster-info`).
+ Explore with intent — record the answers in your exploration notes (the deliverable):
  ```sh
  kubectl get nodes            # how many machines pretend to exist?
  kubectl get pods -A          # the cluster's own machinery, as pods
  kubectl get namespaces
  kubectl describe node        # what the scheduler thinks a node offers
  ```
  Find the control plane's components running as pods in `kube-system` and map each to the theory above.
+ Run a throwaway workload and watch reconciliation from the outside:
  ```sh
  kubectl create deployment hello --image=nginx:alpine --replicas=2
  kubectl get pods -w          # watch them schedule and start
  kubectl delete pod <one of them>
  kubectl get pods             # a replacement exists. You asked for 2; you have 2.
  ```
+ Delete the deployment and confirm the cluster returns to quiet. Nothing here is graded on the workload — the **observation** is the deliverable: you have seen desired state defend itself.


> ***Guided lab.***
>
> 
> a running local cluster; exploration notes naming nodes, namespaces, and the `kube-system` machinery in your own words; and a witnessed pod replacement — the reconciliation loop observed, not described. If your notes define a pod as "a small VM", revisit Session 1 before continuing: a pod is containers, and containers are processes, all the way down.
> 


### Practice exercises

+ **(Core)** Core lab 19: cluster creation plus exploration notes.
+ **(Core)** Limits inventory: complete the theory table for the **Capstone as it stands** — for each missing capability, write one sentence on the concrete incident it would have prevented or the growth it would unblock; write "not yet a real risk" where that is the truth. Session 22's decision exercise grades this honesty.
+ **(Core)** Object vocabulary drill: match five scenarios to the smallest sufficient object — "keep three copies of the API running" / "give the API one stable DNS name" / "supply a non-secret setting" / "supply the database URL" / "route `orders.example.com` into the cluster". One of the five is this session's survey-level object only; say which, and what Session 21 adds to it.
+ **(Stretch)** Break the loop: cordon the only node (`kubectl cordon`) and create a deployment. Observe the pods' state, read the scheduler's complaint via `kubectl describe pod`, then uncordon and watch the state heal. Write up what "pending" means, mechanically.

### Common errors and pitfalls

- **Installing Kubernetes to solve a one-server problem.** The lab cluster is for learning the model. The platform decision comes in Session 22, with evidence; enthusiasm in Session 19 is data, not a decision.
- **Thinking in containers instead of pods.** `kubectl` rarely addresses containers directly; the pod is the unit of scheduling, networking, and death. Manifests, logs, and debugging all hang off pods.
- **Expecting pods to be repaired.** A crashed container inside a pod may restart in place (that is the kubelet's job); a lost pod is **replaced** — new name, new IP. Designs that memorise pod identities break; Services (Session 21) exist precisely because pod identity is fluid.
- *Treating `kubectl apply` as a deployment pipeline.** It is a door, not a process: no gates, no records, no rollback discipline by itself. Sessions 20–23 keep the course's delivery habits (versioned images, health evidence, rollback) **around* the cluster, not replaced by it.

### Session summary


> ***Key points.***
>
> 
> Kubernetes answers a specific list of single-server lacks — scheduling, workload-level self-healing, scaling, discovery — with one mechanism: declared desired state, reconciled continuously by controllers, through objects (Pod, Deployment, Service, ConfigMap, Secret, Ingress) stored via the API server. The price is operating the platform itself. Next session puts the Capstone on it and watches the loop defend two replicas.
> 


### Recommended videos

- **Kubernetes Tutorial for Beginners: Pods, Services and Deployments Explained** — CodeFlow Daily, about 12 min. Pods at 2:23, Services at 3:34, Deployments and rolling updates at 4:46 — the vocabulary of the next three sessions, visualised. https://www.youtube.com/watch?v=bFFXmeGjrcQ
- **Docker and Kubernetes — Full Course for Beginners** — Amigoscode & TechWorld with Nana (freeCodeCamp.org), a full course of about 4 hours. For this session, only the Minikube and `kubectl` fundamentals segments (from about 3:24:23). https://www.youtube.com/watch?v=Wf2eSG3owoA
