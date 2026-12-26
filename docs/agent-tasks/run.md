# Execution environment · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#execution-environment)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [RUN-01](run.md#run-01) | Constrain the isolated worker to declared inputs | [SCOPE-02](scope.md#scope-02) · [MAP-04](map.md#map-04) |
| [RUN-02](run.md#run-02) | Probe actual isolation before claiming readiness | [RUN-01](run.md#run-01) |
| [RUN-02a](run.md#run-02a) | Unify test skips and mandatory sandbox failures | [RUN-02](run.md#run-02) |
| [RUN-03](run.md#run-03) | Bind control results to the reserved attempt | [RUN-02](run.md#run-02) |
| [RUN-04](run.md#run-04) | Enforce and record per-attempt limits | [ENV-04a](env.md#env-04a) · [RUN-02](run.md#run-02) |
| [RUN-04a](run.md#run-04a) | Recover interrupted and abandoned attempts | [RUN-03](run.md#run-03) · [RUN-04](run.md#run-04) |
| [RUN-05](run.md#run-05) | Normalize failure causes before judging evidence | [MAP-04a](map.md#map-04a) · [RUN-04](run.md#run-04) |
| [RUN-06](run.md#run-06) | Execute supported repeat profiles from clean state | [MAP-06](map.md#map-06) · [ENV-03](env.md#env-03) · [ENV-03a](env.md#env-03a) · [RUN-04a](run.md#run-04a) |
| [RUN-06a](run.md#run-06a) | Reject disagreement or incomplete repeat evidence | [RUN-05](run.md#run-05) · [RUN-06](run.md#run-06) |

## RUN-01

**Constrain the isolated worker to declared inputs**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-01](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-02](scope.md#scope-02) · [MAP-04](map.md#map-04)<br>
**Direct handoff** [RUN-02](run.md#run-02)

**Inspect** [`verifier/sandbox/sandbox.go`](../../verifier/sandbox/sandbox.go) · [`verifier/sandbox/sandbox_test.go`](../../verifier/sandbox/sandbox_test.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Run an inert fixture under the actual unprivileged service identity and inventory its visible paths and environment.

**Design rule.** Prepare, execute, sign and publish with separate permissions. The worker receives only approved read-only inputs and fresh writable space.

**Work to deliver**

1. Validate mount and environment declarations.
2. Keep user homes, other jobs, credentials and external networking outside the worker.
3. Document service identity, shared-kernel limits and supported trust boundary.

**Acceptance cases**

- The fixture can read approved inputs and write its scratch directory.
- Source and tool writes are refused.
- Synthetic credential markers and a sibling job remain invisible.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./sandbox ./runner`.

**Review evidence.** Supply a sanitized visibility matrix, service identity and fixture logs.

**Rollback and recheck.** Suspend execution and restore the last validated worker policy. Resume only after the visibility test passes.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)

## RUN-02

**Probe actual isolation before claiming readiness**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-02](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [RUN-01](run.md#run-01)<br>
**Direct handoff** [CLI-02](cli.md#cli-02) · [RUN-02a](run.md#run-02a) · [RUN-03](run.md#run-03) · [RUN-04](run.md#run-04) · [CI-03](ci.md#ci-03)

**Inspect** [`verifier/sandbox/sandbox.go`](../../verifier/sandbox/sandbox.go) · [`verifier/sandbox/sandbox_test.go`](../../verifier/sandbox/sandbox_test.go) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/runner/controls.go`](../../verifier/runner/controls.go)

**Baseline.** Use a host where the Bubblewrap version command succeeds but an isolated true command cannot start.

**Design rule.** The shared Works probe must validate actual mounts, user permissions and network policy under the configured root.

**Work to deliver**

1. Return structured capability observations with original errors.
2. Run a bounded inert operation under the effective account.
3. Use the same readiness decision for worker startup and service capabilities.

**Acceptance cases**

- On a qualified host the probe completes.
- On a restricted host it records the specific blocked capability.
- A failed probe leaves execution unavailable without changing host policy.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./sandbox ./runner`.

**Review evidence.** Provide two capability reports and evidence that no workload started on the blocked host.

**Rollback and recheck.** Keep execution disabled while reverting the probe. Verify offline reads still work.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)

## RUN-02a

**Unify test skips and mandatory sandbox failures**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-02](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [RUN-02](run.md#run-02)<br>
**Direct handoff** [CI-03a](ci.md#ci-03a) · [CI-04](ci.md#ci-04)

**Inspect** [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go) · [`verifier/sandbox/sandbox_test.go`](../../verifier/sandbox/sandbox_test.go) · [`verifier/source/source_test.go`](../../verifier/source/source_test.go) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/poc/poc_test.go`](../../verifier/poc/poc_test.go)

**Baseline.** Reproduce the empty Checks slice in TestFailureAtALimitOfTheMachine on a restricted host.

**Design rule.** Optional tests may skip with a reason. ARGUS_REQUIRE_SANDBOX=1 must fail clearly when the required capability is absent.

**Work to deliver**

1. Replace version-only readiness tests with the shared capability result.
2. Guard empty observations before indexing.
3. Record environmental prerequisites and all skipped case names.

**Acceptance cases**

- The optional suite produces named skips without panic.
- The mandatory suite fails on an unavailable sandbox.
- A qualified host runs the intended cases without skipped prerequisites.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./sandbox ./runner`.

**Review evidence.** Attach test event counts, the guarded regression case and mandatory-mode logs.

**Rollback and recheck.** Revert the shared test adapter if necessary, retain the bounds guard and mark unavailable jobs blocked.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)

## RUN-03

**Bind control results to the reserved attempt**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-03](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [RUN-02](run.md#run-02)<br>
**Direct handoff** [RUN-04a](run.md#run-04a)

**Inspect** [`verifier/runner/controls.go`](../../verifier/runner/controls.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go)

**Baseline.** Observe the order of plan persistence, attempt reservation, isolation probe and two synthetic controls.

**Design rule.** Work starts only after durable reservation and exact control outcomes under the workload policy.

**Work to deliver**

1. Bind each control receipt to its attempt and plan.
2. Check the expected pass and expected failure plus isolation outcome.
3. Suppress workload launch on missing, inverted or contradictory controls.

**Acceptance cases**

- Both controls in the same policy admit one harmless fixture.
- A missing or mismatched control blocks it.
- No control receipt appears as claim evidence.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./sandbox ./runner`.

**Review evidence.** Provide the event sequence, two control receipts and a zero-launch failure case.

**Rollback and recheck.** Freeze admission and restore the previous control implementation. Verify both receipts and their bindings before resuming.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)

## RUN-04

**Enforce and record per-attempt limits**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-04](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-04a](env.md#env-04a) · [RUN-02](run.md#run-02)<br>
**Direct handoff** [RUN-04a](run.md#run-04a) · [RUN-05](run.md#run-05)

**Inspect** [`verifier/sandbox/sandbox.go`](../../verifier/sandbox/sandbox.go) · [`verifier/sandbox/sandbox_test.go`](../../verifier/sandbox/sandbox_test.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go)

**Baseline.** Run bounded toy fixtures with known output sizes and simulated resource counters.

**Design rule.** Every termination path must preserve observable limits, events and incomplete observations separately.

**Work to deliver**

1. Apply time, scratch, memory, task and stream bounds.
2. Capture start, finish, signal, exit, timeout, cancellation and truncation.
3. Associate attributable memory and task events with this attempt or mark their origin unknown.

**Acceptance cases**

- Exact-limit output is retained.
- Extra output is flagged and cannot yield a clean result.
- A deadline expires without a fictitious normal exit.
- Unavailable counters are distinguishable from zero.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./sandbox ./runner`.

**Review evidence.** Deliver a fixture-to-observation matrix including stdout and stderr boundaries.

**Rollback and recheck.** Stop affected worker classes and restore the last tested budget policy. Confirm limits with the bounded fixture.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)

## RUN-04a

**Recover interrupted and abandoned attempts**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-04](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [RUN-03](run.md#run-03) · [RUN-04](run.md#run-04)<br>
**Direct handoff** [CLI-03a](cli.md#cli-03a) · [RUN-06](run.md#run-06)

**Inspect** [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go) · [`verifier/sandbox/sandbox.go`](../../verifier/sandbox/sandbox.go) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go)

**Baseline.** Cancel a harmless long-running fixture after reservation and simulate restart before the final seal is written.

**Design rule.** A terminal attempt is sealed and consistent or explicitly unfinished. Recovery cannot publish unfinished data.

**Work to deliver**

1. Propagate cancellation and stop the process group.
2. Release reservations and remove only owned scratch.
3. Detect abandoned attempts at restart and expose their paths without silently rerunning them.

**Acceptance cases**

- Shutdown leaves no fixture descendants or slot leaks.
- A restart preserves evidence of unfinished work.
- Repeating cleanup cannot alter an unrelated job or a completed bundle.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./sandbox ./runner`.

**Review evidence.** Attach before-and-after resource counts, recovery logs and final directory inventory.

**Rollback and recheck.** Pause cleanup and quarantine incomplete work. Restore the previous worker and recheck all completed digests.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)

## RUN-05

**Normalize failure causes before judging evidence**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-05](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-04a](map.md#map-04a) · [RUN-04](run.md#run-04)<br>
**Direct handoff** [ENV-05](env.md#env-05) · [RUN-06a](run.md#run-06a) · [CLAIM-02](claim.md#claim-02) · [CI-04](ci.md#ci-04)

**Inspect** [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/harness/harness.go`](../../verifier/harness/harness.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go)

**Baseline.** Compare synthetic fixture logs for a missing program, denied resource, abnormal termination and completed failing check.

**Design rule.** Infrastructure failure must retain the affected operation and earliest cause. Only reliable observations decide research failures.

**Work to deliver**

1. Classify unavailable capabilities before interpreting exit status.
2. Normalize inconsistent or truncated reports to uncertain observations.
3. Keep a reliable failure visible alongside unrelated incomplete checks.

**Acceptance cases**

- Resource denial yields a named environment problem.
- Unknown termination prevents a clean result.
- A reliable failed check is retained even when another result is absent.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./source ./runner ./harness`.

**Review evidence.** Provide a cause-to-audit table showing the raw event, normalized state and reason.

**Rollback and recheck.** Restore the previous classifier and mark affected assessments for review. Keep original evidence intact.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)

## RUN-06

**Execute supported repeat profiles from clean state**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-06](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-06](map.md#map-06) · [ENV-03](env.md#env-03) · [ENV-03a](env.md#env-03a) · [RUN-04a](run.md#run-04a)<br>
**Direct handoff** [RUN-06a](run.md#run-06a)

**Inspect** [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/catalog/catalog.go`](../../verifier/catalog/catalog.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go)

**Baseline.** Inspect parts for a single-run catalog fixture and a repeat-enabled synthetic fixture.

**Design rule.** Each repeat uses the same immutable inputs with independent writable state. Historical v1 behavior remains reproducible.

**Work to deliver**

1. Declare repeat eligibility per profile revision.
2. Allocate fresh writable state for each pass.
3. Persist separate output records and identify both input manifests.

**Acceptance cases**

- A marker produced on the first run is absent at the start of the second.
- Both passes use identical source identities.
- A single-run profile retains its explicit restriction.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./sandbox ./runner`.

**Review evidence.** Share a benign two-run fixture with separate workspace observations and identical input digests.

**Rollback and recheck.** Remove repeat eligibility from affected new revisions. Verify the original single-run fixtures remain readable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)

## RUN-06a

**Reject disagreement or incomplete repeat evidence**

**Owner** Runtime engineer<br>
**Independent review** Isolation reviewer<br>
**Contract** [RUN-06](../../README.md#execution-environment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [RUN-05](run.md#run-05) · [RUN-06](run.md#run-06)<br>
**Direct handoff** [CLAIM-03](claim.md#claim-03) · [CI-03a](ci.md#ci-03a)

**Inspect** [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go) · [`verifier/gap/gap_test.go`](../../verifier/gap/gap_test.go)

**Baseline.** Compare two synthetic reports with identical check names but different states and ignored counts.

**Design rule.** Independent execution records and normalized agreement are required for the strongest verdict.

**Work to deliver**

1. Version the normalized observation comparison.
2. Report missing, altered and duplicated observations and reused output references.
3. Exercise each supported repeat-capable runner using benign parser fixtures.
4. Bind the normalized comparison to both records and exercise two fresh passes through each advertised runner on benign end-to-end fixtures.

**Acceptance cases**

- Two independently produced equal results can qualify.
- A missing second result, material difference or reused record blocks VERIFIED.
- An expensive single run carries the single-run exemption when otherwise positive.
- The two passes have separate workspaces and independently attributable output.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./sandbox ./runner`.

**Review evidence.** Attach agreement and disagreement reports and a runner-by-runner fixture matrix.

**Rollback and recheck.** Disable the affected comparison version and prevent automatic promotion. Revalidate stored single-run results.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Execution environment](#execution-environment--agent-tasks)
