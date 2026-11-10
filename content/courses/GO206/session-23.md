## Chapter 23 — The Hardening Pass: Production-Readiness Sweep

### Objectives and time budget

By the end of this session you can:

- Audit a complete system against a production-readiness checklist, line by line, with evidence per line.
- Close gaps in priority order — or accept them explicitly, in writing, with the risk named.
- Write a runbook that an operator can execute at 3 a.m.: symptom, dashboard, checks, actions.
- Deliver capstone v1.0: the hardened system, tagged, with its evidence pack complete.

Time budget: about 2 hours — 30 minutes theory, 90 minutes hands-on (the sprint).

### Theory

#### Checklist-driven review is a professional method

Everything this course built now gets audited as a **system**. The checklist is not a vibe; it is the ten exit outcomes restated as checkable properties of **this** capstone, plus the operational basics earlier courses established. Each line is answered one of three ways: **evidenced** (the artifact exists and is current — a dashboard JSON, a test record, a rule file), **fixed during the sweep**, or **accepted** (the gap is real, the risk is named, the decision is written down). The fourth answer — unexamined — is the only failing one, a rule that returns in Chapter 24's grading: an accepted, documented gap scores higher than an unexamined claim of completeness.

The sweep's order matters: work it in the order an incident would. Observability first (can we see?), then alerting (would we know?), then the failure patterns (does it degrade as designed?), then lifecycle (can we deploy and stop it safely?), then the paperwork (could a stranger operate it?). Priority inside the sweep goes to gaps that are invisible until they hurt: the alert that never fired in anger, the backup never restored, the pprof endpoint quietly public since a debugging session in March.

#### Fail fast: configuration as the sweep's first exhibit

The worked example is the sweep's most mechanical line, promoted to a full example because it fails so often: configuration validated at startup, **all** problems reported at once, exit non-zero before traffic. A service that boots with a malformed database URL and discovers it on the first request has moved a deploy-time error into user traffic — and, worse, into the incident timeline, where it masquerades as an outage.

#### What a runbook is

Chapter 10's alerts each promised a `runbook#…` anchor; this session pays the debt. A runbook entry is written for a tired operator who does not know the system: **symptom** (the alert's own words), **first look** (the dashboard and the two queries), **checks** (the discriminating questions, in order, with the expected answers), **actions** (the mitigations, in the order to try them, each reversible where possible), **escalation** (when to stop and call whom). It is not a design document (that's Chapter 24), not a tutorial, and not a place for theory: every sentence should shorten the incident. Five entries — the five likeliest incidents for this system — is the deliverable's size: for the capstone those are, typically, downstream inventory failure, database saturation, queue backlog growth, a bad deploy's error spike, and the certificate/config class of self-inflicted wound.

### Worked example: fail fast, all at once

`ch23-ex1` validates the service's environment — port range, a `postgres://` database URL, Redis address present, log level in the known set, token secret of at least 32 characters — collecting every problem before deciding. Run with an empty environment:

```text
invalid configuration (5 problems):
  - PORT must be a number between 1 and 65535
  - DATABASE_URL must be a postgres:// URL
  - REDIS_ADDR is required
  - LOG_LEVEL must be one of debug|info|warn|error
  - TOKEN_SECRET must be at least 32 characters
exit code: 1
```

Run with a valid environment, the same binary proceeds — and note what its success line does with the secret:

```text
config ok: port=8080 db=postgres://… redis=127.0.0.1:6379 level=info secret=REDACTED(32 chars)
exit code: 0
```

Two disciplines in one small program: report **all** problems in one pass (an operator fixing one-at-a-time across five deploys is a process failure, not a configuration failure), and treat even the **success** output as a log line — the secret's length is operational information; its value is not, anywhere, ever (Chapter 2's redaction rule, at the last place it could leak).

### Guided lab: the hardening sprint

1. Print the checklist (the course project's acceptance list, Section 8 of the outline, is its skeleton). Work it line by line against the running capstone, marking each line evidenced / fix-now / accept-with-risk.
2. Fix in priority order. The usual first hour's haul: an unvalidated config, an alert never test-fired, pprof reachable where it should not be, a dashboard not committed, a README describing last month's architecture.
3. Write the runbook's five entries, each anchored from its alert (Chapter 10) and each ending at a mitigation you have personally executed in this environment at least once.
4. Tag the result: capstone **v1.0**, with the evidence pack complete beside it.


> ***Guided lab.***
>
> 
> v1.0 is tagged; the checklist shows no unexamined lines; the runbook's five entries each name a dashboard, checks in order, and actions you have run. This is the course project's core submission.
> 


### Practice exercises

1. **(core)** Write the runbook entry for "order API p99 alert firing" for your capstone, complete in the chapter's format, in under a page.
2. **(core)** Take one gap you are tempted to mark "fine" and write its accept-with-risk paragraph properly: the risk, who bears it, the trigger that would reopen the decision.
3. **(core)** A checklist line reads "backups exist". Rewrite it into three checkable lines, at least one of which involves a restore.
4. **(stretch)** Run the sweep against a **partner's** capstone (or a fresh clone of your own in a clean environment): lines that only pass on your machine, with your shell history, are findings — list them as reproducibility gaps.

### Common errors and pitfalls

- **Checklist theatre.** Ticking from memory in an afternoon. Every line wants an artifact or a live check; the sweep's hours are the point.
- **The runbook written by the system's author, for the system's author.** If an entry requires knowledge it does not state, it fails its only reader. Test it: could the Chapter 9 version of you execute it?
- **Accepting gaps silently.** An unnamed risk is not accepted; it is pending discovery by an incident. The written paragraph is short and it is the whole job.
- **Hardening as the last day.** v1.0's tag is a snapshot, not a state of grace; Chapter 24's defense will probe the accepted gaps first, as it should.

### Session summary

The hardening pass converts a course's worth of mechanisms into one audited system: checklist lines evidenced, fixed or honestly accepted; configuration failing fast; a runbook that shortens real incidents. Capstone v1.0 is tagged. One session remains: learning to defend it.


> ***Key points.***
>
> 
> - Every checklist line: evidenced, fixed, or accepted in writing. Unexamined is the only failure.
> - Validate all configuration at startup; report all problems; exit before traffic.
> - A runbook is symptom → dashboard → checks → actions, executable by a stranger.
> 


### Recommended videos

See the course video index for this session's verified recordings on production-readiness reviews. This chapter stands alone without them.
