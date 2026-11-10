## Session 22 — The Kubernetes Reality Check: Platforms Chosen on Purpose

**Session 22 of 24 · about 2 hours (50 min theory / 70 min hands-on)**

**Objectives.** By the end of this session you can evaluate VPS + systemd, Docker Compose on a host, and Kubernetes against real constraints — team size, traffic shape, operational appetite — and defend a choice in writing, in the form of an Architecture Decision Record.

### Theory: total cost of ownership is the argument

Every platform in this course **works**. The Capstone has now run three ways: composed on one host (Week 2), as a binary under systemd behind Caddy (Week 3), and as a Deployment on a cluster (this week). The engineering question was never "which can run it?" but "what does each cost to **own**?" — and ownership costs are paid in the currency small teams have least of: operator attention at bad hours.

Price each platform honestly:


| **Cost / capability** | **VPS + systemd** | **Compose host** | **Kubernetes** |
| --- | --- | --- | --- |
| Machines | 1 (a bigger one, eventually) | 1 | Several, plus a control plane (or a managed bill) |
| Who heals a dead process | systemd | Compose restart policy | Controllers |
| Who heals a dead **machine** | You, from backups | You, from backups | The cluster — workloads reschedule |
| Scaling to 3 copies | Manual: 2nd machine, proxy split | Manual, same | `replicas: 3` |
| Operational knowledge required | Linux + systemd | Docker + Compose | All of Week 4, plus upgrades, plus etcd's feelings |
| Failure modes you must debug | Yours | Yours + Docker's | Yours + the platform's, in layers |
| Monthly floor (typical small setup) | One small VPS | One small VPS | Managed control plane + several nodes |


The table's honest reading cuts **both** ways, which is the session's point. Kubernetes genuinely buys machine-level healing, elastic replicas, and a uniform object model that pays compound interest at scale and team size — and it charges a standing tax: upgrades, platform debugging, a larger security surface, and concepts that every on-call human must hold. For a solo SaaS with steady traffic, that tax buys insurance against risks the business does not yet have, paid with the scarcest resource it does. For a team expecting spiky traffic across services, refusing Kubernetes on "simplicity" grounds can be its own false economy — hand-rolled scaling and healing are also a platform, just an undocumented one with a team of one author. Misconception 10 is the failure to **run this calculation at all** — adopting the orchestrator as a default rather than a decision.

**What this course deliberately did not teach** (so the ADR argues from a true map): Helm packaging, operators, service meshes, multi-cluster anything, cluster upgrades performed live, production etcd care. The fundamentals suffice to **evaluate** and to **operate at small scale**; the list is your further-study agenda, and naming it in the ADR is a strength, not a confession.

**The "boring technology" argument**, stated fairly: every organisation has a limited budget of novelty it can absorb at once. Spend it on the thing that differentiates the product. Delivery platforms are rarely that thing — until scale makes them so, at which point the migration itself is the project, undertaken with evidence in hand (Session 19's limits inventory, revisited with numbers).

#### The ADR form

An Architecture Decision Record is one page: **context** (the forces), **decision** (the choice), **consequences** (what it costs and buys, including the negative space — what you are explicitly not doing), and **revisit triggers** (the observable conditions under which the decision reopens: "when p95 traffic exceeds X", "when the team reaches Y on-call engineers", "when a second region is required"). The revisit triggers are what separate an ADR from an opinion: they make the decision falsifiable by the future.

### Deepening: the Capstone's ADR, written out

A model — not the answer, but the shape of a passing one, at the length the deliverable expects. Your facts will differ; your structure should not.


> 
> **ADR-001: Production platform for the order system.** **Status:** accepted, Session 22. **Context.** The order system serves a small, steady customer base from one product surface. Team: one developer-operator (the author), no dedicated operations staff; the same person is the on-call. Measured facts from this course: deploy time via the pipeline ≈ 4 minutes end to end; rollback drill restoration under 1 minute; single-host headroom measured at roughly 20× current p95 traffic; the system's state is one PostgreSQL database and a disposable cache. Kubernetes was operated for two sessions (kind) and its fundamentals are understood; no team member has operated a production cluster. **Decision.** Production remains on the VPS: systemd units behind Caddy, scripted releases, per Sessions 16–18. The Kubernetes manifests are maintained in the repository as the migration down payment. **Consequences.** Accepted: a host failure is an outage measured in restore time (mitigated by off-host backups and a restore-tested runbook; RTO ≈ 45 minutes by drill evidence); scaling beyond one host is a project, not a setting. Avoided: control-plane operations, cluster upgrade duty, and a standing platform tax in the scarcest currency the project has — one operator's attention. Gained by the rejected alternative, honestly recorded: machine-level self-healing and elastic replicas, neither of which maps to a present risk in the limits inventory. **Revisit triggers.** (1) p95 traffic exceeds 40% of the single host's measured capacity for five consecutive days; (2) a second independently scaling service ships; (3) host-failure RTO of 45 minutes becomes contractually unacceptable to a customer; (4) the operating team reaches three engineers, changing the attention arithmetic. Any trigger firing reopens this ADR by writing ADR-002.
> 


Note what the model does that weak ADRs do not: it cites **measurements taken during the course** (deploy time, drill time, headroom), it prices the rejected alternative's benefits honestly rather than strawmanning them, and its triggers are events a calendar or a dashboard can detect. If your ADR concludes Kubernetes, the same structure carries it — the triggers then point the other way (cost ceilings, complexity budgets), and the context must name the spike or the team shape that pays the tax willingly.

### Guided lab: three scenarios and one real decision

(Structured writing exercise; core lab 22.)

+ **Scenario A — solo SaaS on a budget.** One developer, paying customers in the dozens, steady diurnal traffic, the developer is the on-call. Recommend a platform; defend it against the strongest counter-argument (which you must state yourself, fairly).
+ **Scenario B — a team expecting traffic spikes.** Six engineers, a product launch expected to multiply traffic by fifty for a week, then settle at five times baseline. Recommend; defend; name the first component you would **not** put on the new platform and why.
+ **Scenario C — an internal tool.** Forty employees, business hours only, embarrassingly simple availability needs, an ops-averse team. Recommend; defend; state the total monthly cost ceiling your recommendation implies.
+ **The Capstone's own ADR** (the deliverable): apply the same form to the system you have actually built and operated for four weeks. It may well conclude "the VPS" — several excellent Capstones will — but it must conclude it **against** the alternatives with your own operating evidence: deploy times, drill results, the limits inventory updated by experience.


> ***Guided lab.***
>
> 
> three scenario recommendations with stated counter-arguments, and the Capstone ADR with context, decision, consequences, and at least two measurable revisit triggers. An ADR whose consequences list contains no costs is marketing; rewrite it.
> 


### Practice exercises

+ **(Core)** Core lab 22: the three scenarios plus the Capstone ADR.
+ **(Core)** Revisit-trigger design: for each scenario, write the trigger that would flip your recommendation — as a measurable condition, not a mood ("when we cannot deploy during business hours without downtime risk" is nearly measurable; sharpen it).
+ **(Core)** Cost the Capstone's three platforms for one year at your provider's prices: VPS, a Compose host with headroom, and a minimal managed-Kubernetes footprint. Attach the numbers to the ADR as an appendix table. (Estimates labelled as estimates are evidence; vibes are not.)
+ **(Stretch)** Interview the future: write the migration sketch for the day the Capstone's trigger fires — what moves first, what deliberately stays on the VPS longest, and which Week 4 artefacts (manifests, probes, the ADR itself) were the down payment. Two pages maximum.

### Common errors and pitfalls

- **Deciding by résumé.** "We should run Kubernetes because the team wants to learn it" is a legitimate **training** goal wearing an architecture costume. If learning is the goal, write that in the ADR's context and price it honestly.
- **Comparing your best case against their worst.** Every platform fails somehow; the ADR compares **your** likely failures under each, with your team, at your scale.
- **Revisit triggers that cannot fire observably.** "When we outgrow it" fires at 3 a.m. during the incident that proves it. Triggers name numbers and owners.
- **Treating the ADR as permanent.** It is a decision **record**, superseded by later ADRs when triggers fire. Writing ADR-002 that replaces ADR-001 with reasons is the system working.

### Session summary


> ***Key points.***
>
> 
> Platforms are chosen on total cost of ownership — operator attention, failure modes, scaling shape, team size — not on capability, since all three platforms here demonstrably work. The ADR captures context, decision, consequences, and measurable revisit triggers; for many real backends its honest conclusion is the boring one, defended properly. Two sessions remain: run the finished pipeline end-to-end for the Capstone milestone, then prove the operating evidence and close the course.
> 


### Recommended videos

- **Kubernetes Tutorial for Beginners: Pods, Services and Deployments Explained** — CodeFlow Daily, about 12 min. The segment **When not to use Kubernetes** at 9:50 is this session's argument in miniature — watch it before writing Scenario A. https://www.youtube.com/watch?v=bFFXmeGjrcQ
