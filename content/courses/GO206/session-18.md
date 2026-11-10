## Chapter 18 — Keeping Performance: Budgets and Regression Discipline

### Objectives and time budget

By the end of this session you can:

- Turn measurements into a written performance budget tied to the SLOs.
- Wire the benchmark suite into CI so results are archived and compared, with the right epistemic status: alarms, not verdicts.
- Add a short smoke load test that runs routinely against a Compose environment.
- State how benchmark evidence is used in code review — and how it is misused.

Time budget: about 2 hours — 40 minutes theory, 80 minutes hands-on. This session ends with Weekly Milestone 3.

### Theory

#### From findings to standing practice

Weeks of measurement decay in a month if they live in one engineer's head and a folder of screenshots. The conversion into practice has three artifacts. A **performance budget**: the numbers the system has promised — p99 per endpoint, from Chapter 17's evidence, adjacent to Chapter 10's SLOs — written in the repo where a reviewer can cite it. A **benchmark suite that runs in CI**, archiving every run so any later state can be benchstat-compared against any earlier one. And a **smoke load test**: short, cheap, frequent — not a capacity measurement but a tripwire that notices when the knee moves.

#### CI numbers are alarms, not verdicts

Chapter 13's lesson applies with force in CI: shared runners are noisy neighbours, and a CI benchmark delta of 8% with ±30% spread is weather. Used correctly, CI benchmarking is change **detection**: run with fixed `-count`, archive the raw output, compare against a committed baseline with benchstat, and surface the comparison in the pull request for a human to judge. The failure mode to design against is the auto-blocking gate on a noisy metric, which teaches a team to re-run until green and then to ignore the job entirely. The job's output is a question — "did this change intend to cost 40% more allocations?" — and questions are what review is for.

#### Budgets in review

The budget's power in review is that it converts taste into arithmetic. "This serialiser is slower" becomes "this change moves order serialisation from 1.09 µs to 1.6 µs (benchstat attached) against a budget that assumes the Chapter 14 figure; the endpoint's p99 headroom absorbs it / does not absorb it." Either conclusion can be right; the budget forces the reasoning into the open, where Chapter 24's examiners will later look for it.

### Worked example: the Makefile and the workflow

The example (`ch18-ex1`) is the capstone's discipline in miniature. The Makefile's `bench` target runs the suite with the course-standard flags and archives the raw output under a timestamp, so baselines accumulate:

```make
BENCH_DIR := bench-results

bench:
	mkdir -p $(BENCH_DIR)
	go test -bench . -count=6 -benchtime=200000x -run '^$$' . | tee $(BENCH_DIR)/$$(date +%Y%m%d-%H%M%S).txt

smoke:
	@test -n "$$TARGET_URL" || (echo "set TARGET_URL, e.g. http://127.0.0.1:8082/orders"; exit 1)
	echo "POST $$TARGET_URL" | vegeta attack -rate=20 -duration=10s | vegeta report
```

Verified run of `make bench` in the sandbox (tail):

```text
BenchmarkSerialiseManual-4      200000    219.0 ns/op    96 B/op    1 allocs/op
BenchmarkSerialiseManual-4      200000    328.5 ns/op    96 B/op    1 allocs/op
BenchmarkSerialiseManual-4      200000    274.5 ns/op    96 B/op    1 allocs/op
PASS
ok  codecheck/ch18ex1  2.124s
bench-results/20261109-221557.txt
```

Note the manual serialiser at 219–329 ns/op here against Chapter 13's 2.6 µs median on the same machine earlier in the day: identical code, an order of magnitude apart, because the machine's other tenants changed. Keep this pair of numbers — it is the single most persuasive exhibit for why CI results are alarms and why comparisons are same-session or they are nothing.

The CI job (GitHub Actions, running in the learner's repository on GO205's pipelines — reproduced in the example folder as `performance.yml`) checks out the change, runs the same benchmark command, installs benchstat, compares against the committed baseline, and uploads the raw results as an artifact. It does not fail the build on a delta; it posts the comparison where reviewers will see it.

### Guided lab: budgets and CI for the capstone

1. Add the Makefile targets (`bench`, `smoke`) to the capstone, pointing at its real benchmark packages and load assets.
2. Write the performance budget into the repo: per-endpoint p99 targets and the sustainable rate, each traced to Chapter 17's report; place it beside the SLO document.
3. Add the CI job to the capstone's existing workflow set: benchmarks on Go-changing pull requests, benchstat comparison against the committed baseline, results archived as artifacts.
4. Run one full cycle locally: baseline, a deliberate no-op change, the comparison — and record in the evidence pack what the comparison said about a change that did nothing.


> ***Guided lab.***
>
> 
> Milestone 3 evidence is complete: baselines and two change logs (S13–15), load test report v1 (S17), the budget document, and a CI job whose archived output you have actually read. The no-op comparison is filed — knowing what "nothing changed" looks like is what makes "something changed" legible.
> 


### Practice exercises

1. **(core)** Write the budget lines for two endpoints of your capstone, each citing its evidence source (report section, dashboard figure). A budget line without a source is a wish.
2. **(core)** A CI comparison shows +35% time, ±40% spread, p = 0.3, and +0% allocations. Write the review comment you would leave, and the action you would take.
3. **(core)** Design the smoke test's failure response: it pages nobody — so what, concretely, happens when it degrades three runs in a row?
4. **(stretch)** Add a scheduled (nightly) workflow that runs the smoke load test against a freshly composed stack and files the report as an artifact; describe what trend you would graph from a month of them.

### Common errors and pitfalls

- **Auto-blocking merges on CI benchmark deltas.** Noise becomes policy, policy becomes re-run-until-green, and the signal dies. Archive, compare, surface — humans judge.
- **A budget nobody can find.** If it is not in the repo beside the SLOs, it does not exist at review time.
- **Smoke tests that only run when remembered.** The tripwire's value is routine: scheduled or per-merge, with the reports kept.
- **Baselines that silently rot.** When a deliberate optimisation lands, the baseline is re-taken and committed **in the same change**, with the benchstat comparison in the description — otherwise every later comparison measures two changes at once.

### Session summary

Performance is kept the way correctness is kept: written budgets, automated repetition, archived evidence, and humans judging comparisons in review. Week 3 closes with the capstone measured, budgeted, and watched. Week 4 makes it survive.


> ***Key points.***
>
> 
> - Budget = SLO-adjacent numbers in the repo, each traced to evidence.
> - CI benchmarks are alarms for humans, never auto-verdicts.
> - Same code, same machine, tenfold difference across a day: comparisons are same-session or nothing.
> 


### Recommended videos

- **Why Your Go Benchmarks Are Lying** — Kemal Akkoyun (GopherCon UK), second half: continuous benchmarking in CI at Netflix and Go-project scale, and statistical change detection — this chapter at production size. (Course video index.)
