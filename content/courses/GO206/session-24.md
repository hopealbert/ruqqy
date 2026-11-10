## Chapter 24 — Defense Preparation: Design Document, Demo, Walkthrough

### Objectives and time budget

By the end of this session you can:

- Assemble the Week 26 defense pack: design document, ADR set, demo script, self-assessment.
- Structure a design document an examiner can navigate: context, architecture, decisions with evidence, known limits.
- Rehearse a timed demo that includes one deliberate, live failure demonstration.
- Self-assess against the production-readiness checklist with the honesty the grading rewards.

Time budget: about 2 hours — 30 minutes theory, 90 minutes hands-on. This session ends with Weekly Milestone 4 and the course.

### Theory

#### The defense is an engineering review

Week 26's format — live demo, code walkthrough, design document, ADRs — is the senior-engineer job interview wearing academic dress, and it grades the same thing: can this person explain a system they built, justify its decisions against alternatives, and show evidence for its claims? Every chapter of this course was quietly aimed at it. The profile reports, change logs, load test report and shutdown proofs are not coursework debris; they are the defense's exhibits, and the examiners' questions will map to EO1–EO10 because the course was built backwards from them.

#### The design document's shape

Six sections, in the order an examiner reads:

1. **Context and goals** — what the system is for, its SLOs (Chapter 10), its stated capacity (Chapter 17).
2. **Architecture** — the components and their boundaries (GO203's layout, drawn and narrated), with the request's journey through them (Chapter 8's trace is the honest version of this diagram).
3. **Key decisions** — each with its ADR: the decision, the alternatives considered, the evidence that decided it. Your change logs and rejected optimisations (Chapter 14) are decision records already; promote the best of them.
4. **Evidence** — the pack's index: performance, reliability demonstrations, the load test, mapped to claims.
5. **Known limits** — the accepted gaps from Chapter 23, with their risk paragraphs. Written by you, before the examiners find them.
6. **Operations** — the runbook's summary and the alerting philosophy.

Length discipline: the document should be readable in twenty minutes. Appendices hold the artifacts; the document holds the argument.

#### Demo discipline

The demo is scripted, rehearsed, and timed — "I'll just explore the system live" is how defenses die. The script has three movements: the **happy path** (an order's journey, shown in the trace waterfall — the single most persuasive artifact you own), the **numbers** (the dashboard, the load test's capacity sentence, one profile), and the **failure** — one deliberate, live failure demonstration, rehearsed until it is boring: kill the inventory service, watch the breaker open and the degradation serve, restore it, watch recovery. Chapter 21's lab was the rehearsal space; this session turns it into a timed performance with a fallback (if the live failure misbehaves, the filed transcript is shown and the failure to demo is itself discussed honestly — examiners reward the recovery, not the luck).

#### Self-assessment, honestly

The final artifact is the checklist, self-scored. The grading asymmetry is deliberate and stated in the outline: the capstone needs ≥75% against the production-readiness checklist to graduate, and **an accepted, documented gap scores higher than an unexamined claim of completeness**. Self-assessment is where that asymmetry is banked: score the lines as the evidence supports, list every sub-bar item with a fix plan sized to the assessment week, and let the document's candour make the examiners' job easy. Inflated self-scores are the fastest way to lose a room that was otherwise persuaded.

### Worked example: the readiness arithmetic

`ch24-ex1` is the checker that walks an evidence-pack directory against the nineteen artifacts this course produces, session by session, and does the readiness arithmetic. Run against a pack with six artifacts still missing:

```text
MISSING  breaker-demo.md          circuit breaker failure demonstration record (S21)
MISSING  self-assessment.md       self-assessment against the checklist (S24)
(…13 PRESENT lines…)

13/19 artifacts present — evidence readiness 68.4% (graduation bar for the capstone: 75%)
verdict: BELOW THE BAR — the missing artifacts above are the fix list.
```

The tool's value is not the percentage; it is the **fix list** — a named, ordered set of producible artifacts, each traceable to the session that creates it. In the lab you run it against your real pack; every MISSING line either gets produced or gets its accept-with-risk paragraph in the self-assessment. Nothing reaches Week 26 as a surprise.

### Guided lab: assemble and rehearse

1. Finalise the design document and ADR index per the theory's shape; promote two change-log entries and the timeout-budget decision into full ADRs.
2. Write the demo script with timings: happy path (trace), numbers (dashboard, capacity, one profile), the live failure (breaker), recovery. Note the fallback for each live step.
3. Rehearse against the clock, twice: once for the script, once as a mock defense with questions drawn from EO1–EO10 (a partner or tutor examines; the questions you cannot answer become the week's fix list).
4. Complete the self-assessment with the checker's output attached; every item below the bar gets a named fix and a time estimate inside the assessment week.


> ***Guided lab.***
>
> 
> The defense pack is complete: design document, ADR set, demo script with timings and fallbacks, mock-defense record, and a self-assessment whose gaps are named with fixes. Milestone 4 is met — the course's work is done, and Week 26 has no surprises left to give you.
> 


### Practice exercises

1. **(core)** Write the design document's "known limits" entry for the gap you are most hoping the examiners do not find. (They find the ones you hide. Write it well.)
2. **(core)** Draft the three hardest questions an examiner could ask about your capstone's weakest chapter, and outline a two-minute answer to each, citing your exhibits.
3. **(core)** Time your demo's failure movement alone. If it exceeds four minutes, cut it to the transitions that matter and re-time.
4. **(stretch)** Record the rehearsal (screen capture). Watch it at 1.5× speed and list every sentence you would not want quoted back to you; fix the script, not the recording.

### Common errors and pitfalls

- **The demo as a tour.** Features are not the story; the journey, the numbers and the failure are. If a segment shows nothing deciding or proving, cut it.
- **ADRs written at the end, from memory, as justifications.** The change logs and rejected numbers are the contemporaneous record; the ADR promotes them. A decision with no considered alternative is a preference, and examiners can tell.
- **Defending the indefensible line.** When a question lands on a real gap, the winning move is the Chapter 23 paragraph: named, risk-assessed, with a fix. Arguing with evidence is how defenses are lost.
- **Rehearsing only the happy path.** The failure demo is the differentiator and the risk; it gets half the rehearsal time.

### Session summary

The defense pack turns six months of building into an argument: a design document structured for an examiner, decisions promoted from contemporaneous records, a demo that shows the journey, the numbers and a live failure, and a self-assessment honest enough to trust. The course ends where production work begins — with a system you can explain, evidence you can show, and limits you can name.


> ***Key points.***
>
> 
> - Examiners grade claims against exhibits. You have been filing exhibits all course.
> - The design document is an argument with an index, not a scrapbook.
> - Rehearse the failure until it is boring; prepare the fallback for when it is not.
> - Candour about gaps is a scoring strategy, not just a virtue.
> 


### Recommended videos

See the course video index for this session's verified recordings on engineering design documents and technical walkthroughs. This chapter stands alone without them.
