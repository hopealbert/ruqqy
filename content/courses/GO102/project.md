// GO102 — Course project specification: The Backend Field Kit.

## Course project — The Backend Field Kit

**Weight: 35% of the course grade. Assembled across all four weeks; submitted in Session 24.**

The project is deliberately a toolkit you keep: every part is reused later in the programme (the repository hosts the Semester 1 running project; the handbook is your operations reference; the investigation method is GO106/GO202/GO205's diagnostic baseline).

### Part A — The working repository (10% of course grade)

The Semester 1 running-project repository (task manager with a link-shortener module), built in Session 12 and maintained since.

**Requirements.**

+ Live on GitHub, cloned/pushed over SSH (Session 10).
+ `main` protected: pull request required, one approval required, direct and force pushes blocked — with evidence (the refused-push message) filed in the repository's docs or the submission notes.
+ README with purpose, setup (executable by a stranger, including running `tools/env-check.sh`), run instructions and layout.
+ Go `.gitignore` (Session 10 starter set), proven with `git check-ignore` for at least `.env` and the built binary.
+ `.github/` templates: pull-request template (what/why/how-tested) and bug-report template (including the env-check environment block); a feature-request template.
+ `docs/workflow-rules.md` — the Session 11 review checklist.
+ GO101's CLI skeleton landed through a pull request (unmodified in transit), plus the foundation PR — two merged PRs minimum, each with a complete description and a review thread containing at least one substantive comment round.
+ `tools/env-check.sh` — the Session 6 script, maintained for this project (header names the project), exiting 0 on a correctly set-up machine and non-zero otherwise.
+ Annotated tag `v0.1.0` on `main` with release notes drafted from history.

**Acceptance criteria.** The structural audit (Chapter 12, Worked example 12.3) passes in full when re-run at submission; both PRs are inspectable; env-check's failure path is demonstrable (a stripped-`PATH` or missing-tool run captured in the submission notes).

### Part B — The operations handbook (10% of course grade)

A single `docs/handbook/` collection in the coursework repository, written symptom-first for a future self under pressure.

**Contents (all five required).**

+ **Pipelines library** — Session 3's `pipelines.sh`, six one-liners, each with its question (Session 3 deliverable, final form).
+ **Git recovery playbook** — Session 9's six recoveries in symptom → tool → commands form, each traceable to the learner's own disaster-circuit hashes.
+ **Network debugging runbook** — Session 18's method and six clinic cases: symptom → evidence → root cause → fix → verification.
+ **DNS drill record** — Session 16's drills: records with answering server and TTL, the TTL countdown table, a CNAME chain, the resolution-chain diagram.
+ **TLS inspection record** — Session 17's chain analysis and the three provoked failures with exact error texts.

**Plus:** a symptom index page routing at least eight symptoms ("my commit is lost", "the name does not resolve", "connection refused", "certificate error"…) to entries; the index must be usable in under a minute per symptom (Session 24's drill).

**Acceptance criteria.** All five parts present; playbooks reproduce their fixes when spot-checked (the assessor may re-run one recovery and one pipeline verbatim); entries are exact (commands copy-pasteable) and symptom-first.

### Part C — The request investigation report (15% of course grade)

A written, evidence-backed account of one HTTP request's complete life, for **two** targets: the pack's field kit server (including its TLS endpoint) and one public API.

**Required sections, per target:** (1) Name — resolution evidence (`getent`, `dig`, overrides). (2) Connection — address/port, timings phases, connection evidence. (3) TLS — chain diagram, issuer, SANs, expiry, negotiated version/cipher, verification verdict (public target and local TLS endpoint). (4) Request/response — full annotated transcript: method justified, headers by family, status code defended. (5) Caching — posture read from headers, second-request behaviour predicted then verified. (6) Body — `jq` analysis: structure, types, one precision or absence-vs-null observation (or an explicit statement that the payload offers neither). (7) Timings — the five-number breakdown, phases derived, dominant phase named per target.

**The evidence rule.** Every factual claim cites captured tool output included in the report. Captures are captioned with target, tool and context (including any proxy in path or instrument substitution, e.g. a browser certificate viewer where direct TLS was blocked). No layer skipped or hand-waved; inferences are labelled as inferences.

**Acceptance criteria.** Both targets traced end to end; all seven sections present per target; the evidence rule holds under spot-checking (three randomly chosen claims traceable to their captures).

### Rubric (applies across Parts A–C; Part C weighted heaviest on correctness and documentation)


| **Dimension** | **Full marks look like** | **Below standard looks like** |
| --- | --- | --- |
| Correctness | Commands, diagnoses and protocol claims are right and verified; the repository passes its audit; report claims match their captures. | Plausible-sounding but wrong or unverified claims; audit items failing; captures that do not support the text. |
| Code quality | Scripts quoted safely, hardened as Session 6 teaches, commented; commit messages explain **why**; handbook entries copy-pasteable. | Unquoted expansions, silent-failure scripts, "fix"/"wip" messages, prose-only procedures. |
| Tests / verification habits | Predict-then-verify throughout: predictions logged before experiments, checksums checked, env-check's failure path demonstrated. | Results reported without predictions; success paths only; verification asserted rather than shown. |
| Error handling | Failure modes anticipated in scripts (non-zero exits, clear messages); recovery procedures correct and calm; provoked failures documented with exact texts. | Scripts that fail silently; recoveries that "worked" without a mechanism; error messages paraphrased. |
| Documentation | Symptom-first, exact, followable cold; the index routes in under a minute; provenance labelled on every capture. | Chronological diary style; uncaptioned outputs; steps that require the author's memory. |
| Design | Repository structure, caching policies and format/protocol choices argued from trade-offs and the learner's own measurements. | Choices by taste or imitation; measurements absent or contradicting the argument unnoticed. |


**Pass standard.** The project contributes 35% toward the course's 70% pass mark. A project scoring below half its marks triggers the remediation path: revise the failed parts against this rubric and the stuck map (appendices), and resubmit before Block 2 ends.

### Reference solution outline

There is no single model answer; assessors work from this outline of what a complete submission contains:

- **Part A:** a repository structurally identical in kind to Chapter 12's target tree; two (or more) merged PRs with the Session 11 description shape; protection refusal evidence; `v0.1.0` tag with notes; env-check passing and failing captures.
- **Part B:** five documents as specified plus the index; the Git playbook's six entries keyed to real hashes from the learner's circuit; the runbook's six cases each closing with the original client command succeeding.
- **Part C:** seven sections × two targets; the local trace typically features the `/etc/hosts` override, the Lab CA chain and a manual 304; the public trace typically features a multi-link chain, a CDN/shared cache posture and at least one number that surprised the learner, explained.
