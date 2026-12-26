# Claims and verdicts · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#claims-and-verdicts)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [CLAIM-01](claim.md#claim-01) | Trace a headline from source to assessment | [MAP-02a](map.md#map-02a) · [MAP-03a](map.md#map-03a) |
| [CLAIM-02](claim.md#claim-02) | Reconcile every parsed observation with the plan | [MAP-06](map.md#map-06) · [RUN-05](run.md#run-05) |
| [CLAIM-02a](claim.md#claim-02a) | Require all supporting evidence and retain exceptions | [MAP-05](map.md#map-05) · [CLAIM-02](claim.md#claim-02) |
| [CLAIM-03](claim.md#claim-03) | Implement the ordered verdict contract | [RUN-06a](run.md#run-06a) · [CLAIM-02a](claim.md#claim-02a) |
| [CLAIM-04](claim.md#claim-04) | Keep limitations and diagnostic variants explicit | [CLAIM-01](claim.md#claim-01) · [CLAIM-03](claim.md#claim-03) |
| [CLAIM-05](claim.md#claim-05) | Prove verdict invariants with deterministic regression tests | [CLAIM-04](claim.md#claim-04) |

## CLAIM-01

**Trace a headline from source to assessment**

**Owner** Assessment engineer<br>
**Independent review** Independent test engineer<br>
**Contract** [CLAIM-01](../../README.md#claims-and-verdicts) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-02a](map.md#map-02a) · [MAP-03a](map.md#map-03a)<br>
**Direct handoff** [CLAIM-04](claim.md#claim-04)

**Inspect** [`verifier/gap/gap.go`](../../verifier/gap/gap.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go)

**Baseline.** Trace one direct observation and one archived measurement through the current ledger.

**Design rule.** Every headline must expose the method and origin of every supporting observation.

**Work to deliver**

1. Join claim ID, pinned quote and line, review revision, plan, checks and exemptions.
2. Distinguish execution, formal statement, recount, record and human review.
3. Link the evidence chain in new views without rewriting old files.

**Acceptance cases**

- The reader can follow each method to its source.
- A recount of a stored timing stays labeled as a recount.
- A missing reference produces a visible gap.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./harness ./gap`.

**Review evidence.** Hand off two trace examples and a missing-reference diagnostic.

**Rollback and recheck.** Restore the earlier view and preserve the original claim map. Confirm historical rendering remains byte-identical.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Claims and verdicts](#claims-and-verdicts--agent-tasks)

## CLAIM-02

**Reconcile every parsed observation with the plan**

**Owner** Assessment engineer<br>
**Independent review** Independent test engineer<br>
**Contract** [CLAIM-02](../../README.md#claims-and-verdicts) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-06](map.md#map-06) · [RUN-05](run.md#run-05)<br>
**Direct handoff** [CLAIM-02a](claim.md#claim-02a)

**Inspect** [`verifier/harness/harness.go`](../../verifier/harness/harness.go) · [`verifier/harness/harness_test.go`](../../verifier/harness/harness_test.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go)

**Baseline.** Feed synthetic reports containing duplicate checks, skipped cases, missing output and mismatched closing summaries.

**Design rule.** Neither a successful exit code nor a partial set of results establishes a complete pass.

**Work to deliver**

1. Account for every declared and observed check with multiplicity.
2. Validate terminal summary and exit consistency.
3. Retain unknown, ignored, skipped and unplanned observations.

**Acceptance cases**

- A complete matching report passes.
- Empty output with exit zero stays incomplete.
- Duplicates and contradictory summaries are identified.
- A skipped case keeps its reason.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./harness ./gap`.

**Review evidence.** Supply a parser fixture table for each supported format including normalized counts.

**Rollback and recheck.** Revert the parser version and withhold affected summaries. Replay the known compatible fixture corpus.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Claims and verdicts](#claims-and-verdicts--agent-tasks)

## CLAIM-02a

**Require all supporting evidence and retain exceptions**

**Owner** Assessment engineer<br>
**Independent review** Independent test engineer<br>
**Contract** [CLAIM-02](../../README.md#claims-and-verdicts) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-05](map.md#map-05) · [CLAIM-02](claim.md#claim-02)<br>
**Direct handoff** [CLAIM-03](claim.md#claim-03)

**Inspect** [`verifier/gap/gap.go`](../../verifier/gap/gap.go) · [`verifier/gap/gap_test.go`](../../verifier/gap/gap_test.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go)

**Baseline.** Use one claim with two required checks and a fixture containing several exceptions at the same location.

**Design rule.** Each checked claim requires all mapped observations. Every exception retains its own context and disclosure status.

**Work to deliver**

1. Evaluate every referenced observation.
2. Preserve type, origin, location, count, disclosure and reason for each exception.
3. Keep incomplete, failed, contradicted and out-of-scope claim statuses distinguishable.

**Acceptance cases**

- Both mapped checks pass to produce CHECKED.
- One missing observation gives NOT_CHECKED.
- A failed supporting stage gives CHECK_FAILED.
- Repeated exemptions remain countable.
- CONTRADICTED names the exact rule and observation, a disclosed BEYOND_CHECKS links the source limitation and stored-only evidence remains NOT_CHECKED.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./harness ./gap`.

**Review evidence.** Provide an evidence-to-claim decision table and complete exception inventory.

**Rollback and recheck.** Restore the prior evaluation policy and hold affected new assessments. Verify v1 claim results are unchanged.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Claims and verdicts](#claims-and-verdicts--agent-tasks)

## CLAIM-03

**Implement the ordered verdict contract**

**Owner** Assessment engineer<br>
**Independent review** Independent test engineer<br>
**Contract** [CLAIM-03](../../README.md#claims-and-verdicts) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [RUN-06a](run.md#run-06a) · [CLAIM-02a](claim.md#claim-02a)<br>
**Direct handoff** [CLAIM-04](claim.md#claim-04) · [DATA-02](data.md#data-02) · [LED-03](led.md#led-03) · [API-02](api.md#api-02)

**Inspect** [`verifier/gap/gap.go`](../../verifier/gap/gap.go) · [`verifier/gap/gap_test.go`](../../verifier/gap/gap_test.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go)

**Baseline.** Construct overlapping synthetic reasons with a reliable failed check, a missing resource and an incomplete headline.

**Design rule.** Select one verdict using the README precedence and preserve all reasons independently of the audit state.

**Work to deliver**

1. Apply the reliable-failure rule and recount-only exception.
2. Resolve overclaim, environment and incomplete cases before positive outcomes.
3. Preserve the audit, per-claim results, exemptions and explanations separately.

**Acceptance cases**

- A reliable failure takes priority over a separate missing result.
- A recount-only headline contradiction yields OVERCLAIMED.
- Missing resources outrank ordinary incompleteness.
- Only a complete clean repeat qualifies for VERIFIED.
- With no higher reason, empty plans, empty headlines, unexpected observations, unexplained findings and uncertain audits each yield INCOMPLETE.
- An undisclosed excess claim yields OVERCLAIMED.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./harness ./gap`.

**Review evidence.** Share all six verdict fixtures and the full overlap matrix with expected reason sets.

**Rollback and recheck.** Revert to the last reviewed decision policy and block publication of disputed outputs. Replay archived cases.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Claims and verdicts](#claims-and-verdicts--agent-tasks)

## CLAIM-04

**Keep limitations and diagnostic variants explicit**

**Owner** Assessment engineer<br>
**Independent review** Independent test engineer<br>
**Contract** [CLAIM-04](../../README.md#claims-and-verdicts) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLAIM-01](claim.md#claim-01) · [CLAIM-03](claim.md#claim-03)<br>
**Direct handoff** [CLAIM-05](claim.md#claim-05)

**Inspect** [`verifier/gap/gap.go`](../../verifier/gap/gap.go) · [`verifier/gap/gap_test.go`](../../verifier/gap/gap_test.go) · [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go)

**Baseline.** Compare disclosed and undisclosed limits and inspect the two archived 000007 procedures.

**Design rule.** Disclosure explains a boundary without converting an untested claim into a checked claim.

**Work to deliver**

1. Render limited headlines separately from checked ones.
2. Link related diagnostic procedures with distinct identities.
3. Keep witness, billing and presentation metadata outside verdict calculation.

**Acceptance cases**

- A disclosed BEYOND_CHECKS permits only the qualified outcome when other conditions hold.
- An explicit missing check stays incomplete.
- The original failure and the diagnostic result remain separately addressable.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./harness ./gap`.

**Review evidence.** Provide paired explanation snapshots and a metadata-only invariance test.

**Rollback and recheck.** Restore the prior renderer and retain separate procedure identities. Verify both archived results against their original seals.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Claims and verdicts](#claims-and-verdicts--agent-tasks)

## CLAIM-05

**Prove verdict invariants with deterministic regression tests**

**Owner** Assessment engineer<br>
**Independent review** Independent test engineer<br>
**Contract** [CLAIM-05](../../README.md#claims-and-verdicts) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLAIM-04](claim.md#claim-04)<br>
**Direct handoff** [SCOPE-05a](scope.md#scope-05a) · [DIST-01a](dist.md#dist-01a)

**Inspect** [`verifier/gap/gap_test.go`](../../verifier/gap/gap_test.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go) · [`verifier/harness/harness_test.go`](../../verifier/harness/harness_test.go)

**Baseline.** Inventory TestVerifiedImpliesItsDefinition and existing examples of incomplete or overlapping outcomes.

**Design rule.** The test oracle must independently assert every required property of VERIFIED without relying on the production verdict function.

**Work to deliver**

1. Retain the seeded 200000-input exercise and deterministic replay metadata.
2. Add missing controls, absent stages, duplicate output, mixed failures, resource events and mismatched repeats.
3. Record reduced failing cases as regression fixtures.

**Acceptance cases**

- All six outcomes have explicit expected cases.
- Each violated precondition prevents VERIFIED.
- Repeating a recorded seed reproduces the same generated case.
- No test requires a quota of successes.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gap ./runner ./harness`.

**Review evidence.** Attach seed, iteration count, case identifiers and a standalone minimized fixture.

**Rollback and recheck.** Withdraw any unreliable generated oracle while keeping fixed regression cases. Rerun the archived deterministic test set.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Claims and verdicts](#claims-and-verdicts--agent-tasks)
