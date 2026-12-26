# Tests and CI · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#tests-and-ci)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [CI-01](ci.md#ci-01) | Reproduce the pinned clean build | [SCOPE-02](scope.md#scope-02) |
| [CI-01a](ci.md#ci-01a) | Verify an offline rebuild and standalone schema job | [DATA-05a](data.md#data-05a) · [CI-01](ci.md#ci-01) |
| [CI-02](ci.md#ci-02) | Inventory every package and test target | [CI-01](ci.md#ci-01) |
| [CI-02a](ci.md#ci-02a) | Detect missing tests and coverage regressions | [CI-02](ci.md#ci-02) · [CI-10](ci.md#ci-10) |
| [CI-03](ci.md#ci-03) | Qualify an isolated release worker | [ENV-04](env.md#env-04) · [RUN-02](run.md#run-02) · [CI-11](ci.md#ci-11) |
| [CI-03a](ci.md#ci-03a) | Require the complete Linux integration suite | [RUN-02a](run.md#run-02a) · [RUN-06a](run.md#run-06a) · [CI-02](ci.md#ci-02) · [CI-03](ci.md#ci-03) |
| [CI-04](ci.md#ci-04) | Prove graceful behavior on a restricted host | [CLI-02](cli.md#cli-02) · [RUN-02a](run.md#run-02a) · [RUN-05](run.md#run-05) |
| [CI-05](ci.md#ci-05) | Gate historical reads and verification | [CLI-05](cli.md#cli-05) · [DATA-04](data.md#data-04) |
| [CI-05a](ci.md#ci-05a) | Exercise trust changes and publication interruption | [TRUST-04a](trust.md#trust-04a) · [LED-02a](led.md#led-02a) · [LED-05](led.md#led-05) · [CI-05](ci.md#ci-05) |
| [CI-06](ci.md#ci-06) | Check reproduction comparisons under controlled conditions | [ENV-05](env.md#env-05) · [REP-03](rep.md#rep-03) |
| [CI-07](ci.md#ci-07) | Exercise transport and recovery end to end | [API-05a](api.md#api-05a) · [OPS-04a](ops.md#ops-04a) |
| [CI-08](ci.md#ci-08) | Check concurrency and deterministic regressions | [CI-02](ci.md#ci-02) |
| [CI-08a](ci.md#ci-08a) | Exercise parser and storage failures | [DATA-06a](data.md#data-06a) · [CI-02](ci.md#ci-02) |
| [CI-09](ci.md#ci-09) | Install exactly the candidate bytes | [DIST-01d](dist.md#dist-01d) |
| [CI-10](ci.md#ci-10) | Make test evidence machine-readable | None |
| [CI-10a](ci.md#ci-10a) | Establish hosted runner availability | Owner check |
| [CI-10b](ci.md#ci-10b) | Verify all required jobs on the candidate commit | [CI-09](ci.md#ci-09) · [CI-10a](ci.md#ci-10a) |
| [CI-11](ci.md#ci-11) | Define safe permissions and event boundaries | None |
| [CI-11a](ci.md#ci-11a) | Make manual repetition reproducible and bounded | [ENV-05](env.md#env-05) · [REP-03](rep.md#rep-03) · [CI-11](ci.md#ci-11) |

## CI-01

**Reproduce the pinned clean build**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-01](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-02](scope.md#scope-02)<br>
**Direct handoff** [CI-01a](ci.md#ci-01a) · [CI-02](ci.md#ci-02)

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`verifier/go.mod`](../../verifier/go.mod) · [`verifier/go.sum`](../../verifier/go.sum) · [`verifier/toolchains.json`](../../verifier/toolchains.json)

**Baseline.** Inventory an empty dependency cache and a fresh checkout at the recorded source SHA.

**Design rule.** Use GOTOOLCHAIN=local with the toolchain pinned by the build manifest. Keep download separate from compilation.

**Work to deliver**

1. Script module preparation, verification, formatting check, vet and the trimmed Linux CLI build.
2. Capture compiler identity, effective build flags, target and binary digest.

**Acceptance cases**

- A clean build reports the documented version and loads the catalog.
- A missing or inconsistent dependency fails with its name and does not edit go.mod or go.sum.

**Regression check.** From `verifier/` on a qualified test host, run `go mod verify && go vet ./...`.

**Review evidence.** Reproducible command log, environment, binary digest and clean worktree proof.

**Rollback and recheck.** Revert build recipe changes and rebuild using the previous pinned dependency set.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-01a

**Verify an offline rebuild and standalone schema job**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-01](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-05a](data.md#data-05a) · [CI-01](ci.md#ci-01)<br>
**Direct handoff** [DIST-01a](dist.md#dist-01a)

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`verifier/scripts/check_schemas.py`](../../verifier/scripts/check_schemas.py) · [`verifier/schemas`](../../verifier/schemas)

**Baseline.** Use a new checkout with only the prepared cache and approved schema inputs.

**Design rule.** Never depend on an adjacent Argus working copy or implicit network access.

**Work to deliver**

1. Run the isolated rebuild, schema checks and CLI help examples against those inputs.
2. Report dependency acquisition separately from execution.

**Acceptance cases**

- Disconnected rebuild and validation succeed with no writes to dependency locks.
- Removing the pinned schema set gives a named blocker instead of zero passing tests.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./gap ./harness ./jcs ./ledger ./receipt ./scan ./seal`.

**Review evidence.** Paired online preparation and offline execution reports for the same SHA.

**Rollback and recheck.** Restore the last build script, discard only the temporary cache and prove the offline error remains visible.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-02

**Inventory every package and test target**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-02](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-01](ci.md#ci-01)<br>
**Direct handoff** [CI-02a](ci.md#ci-02a) · [CI-03a](ci.md#ci-03a) · [CI-08](ci.md#ci-08) · [CI-08a](ci.md#ci-08a)

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`verifier/go.mod`](../../verifier/go.mod) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Compare the eight packages selected in the original workflow against all packages returned by the module.

**Design rule.** Every discovered package is assigned to a required job or an explicit optional environment.

**Work to deliver**

1. Discover packages in the verifier module and collect top-level test names and seed runs.
2. Reconcile the job selections with all 14 baseline packages and fail on unassigned future packages.

**Acceptance cases**

- A newly added test package is detected automatically.
- Removing gateway or source from all jobs breaks completeness even if selected tests pass.

**Regression check.** From `verifier/` on a qualified test host, run `go list ./...`.

**Review evidence.** Package-to-job matrix and a failed omission fixture.

**Rollback and recheck.** Restore the last matrix and verify the omission remains visible in the report.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-02a

**Detect missing tests and coverage regressions**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-02](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-02](ci.md#ci-02) · [CI-10](ci.md#ci-10)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Feed an interrupted runner test stream and a complete nested stream into the reporter.

**Design rule.** Subtests, skipped tests, fuzz seeds, unstarted tests and coverage denominators stay distinguishable.

**Work to deliver**

1. Match inventory to final events and publish per-package coverage with comparison to prior data.
2. Document exceptions with owner, explanation and required environment.

**Acceptance cases**

- An interrupted suite reports unstarted names and cannot be green.
- A fully accounted run matches raw package totals and identifies unavailable historical coverage honestly.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./gap ./harness ./jcs ./ledger ./receipt ./scan ./seal`.

**Review evidence.** Machine-readable reconciliation plus a sample coverage change explanation.

**Rollback and recheck.** Restore the prior reporter and retain the original event streams for reprocessing.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-03

**Qualify an isolated release worker**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-03](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-04](env.md#env-04) · [RUN-02](run.md#run-02) · [CI-11](ci.md#ci-11)<br>
**Direct handoff** [CI-03a](ci.md#ci-03a)

> **Condition** Resource gate. Use a dedicated Linux worker with enforced isolation and an agreed budget.

**Inspect** [`.github/workflows`](../../.github/workflows) · [`verifier/sandbox`](../../verifier/sandbox) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Record a harmless probe under the actual worker identity on a supported Linux host.

**Design rule.** The chosen environment must enforce the documented limits without global host policy changes.

**Work to deliver**

1. Define the worker image, resource and isolation settings, cleanup check and eligibility signal.
2. Bind privileged infrastructure to reviewed workflows and public inert test inputs only.

**Acceptance cases**

- Worker probes demonstrate the permitted sandbox and writable space.
- An incompatible worker fails readiness before workload admission.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./gap ./harness ./jcs ./ledger ./receipt ./scan ./seal`.

**Review evidence.** Sanitized worker inventory and both readiness results.

**Rollback and recheck.** Withdraw the unqualified image, restore the last verified image and recheck isolation.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-03a

**Require the complete Linux integration suite**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-03](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [RUN-02a](run.md#run-02a) · [RUN-06a](run.md#run-06a) · [CI-02](ci.md#ci-02) · [CI-03](ci.md#ci-03)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

> **Condition** Resource gate. Use the qualified Linux worker and the mandatory sandbox setting.

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`verifier/runner`](../../verifier/runner) · [`verifier/sandbox`](../../verifier/sandbox)

**Baseline.** Compare ordinary test results with the sandbox-required suite on the qualified worker.

**Design rule.** A skip in a mandatory environment cannot satisfy the release check.

**Work to deliver**

1. Run ARGUS_REQUIRE_SANDBOX=1 go test -count=1 -json ./... from verifier with bounded resources.
2. Schedule constrained task-limit cases on a compatible isolated worker and reconcile all events.

**Acceptance cases**

- All required tests run including real controls, cancellation and cleanup.
- Corrupt control state or absent isolation blocks the job and never becomes an accepted skip.

**Regression check.** From `verifier/` on a qualified test host, run `ARGUS_REQUIRE_SANDBOX=1 go test -count=1 -json ./...`.

**Review evidence.** Job URL, environment, complete raw test stream, exit and cleanup results.

**Rollback and recheck.** Revert the job definition while keeping release acceptance blocked until a qualifying rerun.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-04

**Prove graceful behavior on a restricted host**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-04](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-02](cli.md#cli-02) · [RUN-02a](run.md#run-02a) · [RUN-05](run.md#run-05)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go) · [`verifier/source/source_test.go`](../../verifier/source/source_test.go) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go) · [`verifier/sandbox/sandbox_test.go`](../../verifier/sandbox/sandbox_test.go)

**Baseline.** Reproduce the installed-but-unusable Bubblewrap case with an inert probe and an empty check list.

**Design rule.** Mandatory jobs must fail with the first actionable diagnostic. Optional local checks may skip explicitly.

**Work to deliver**

1. Exercise normal and required modes for unavailable namespaces, missing receipts and failed Git launch.
2. Guard every use of a missing first check and report the cause.

**Acceptance cases**

- A restricted host yields zero test panics and no spurious source mismatch.
- A supported host still executes the same tests instead of skipping them.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 -json ./sandbox ./source ./runner ./gateway`.

**Review evidence.** Paired restricted and supported transcripts including TestFailureAtALimitOfTheMachine.

**Rollback and recheck.** Revert the changed fixture, keep the strict requirement and confirm missing isolation is still visible.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-05

**Gate historical reads and verification**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-05](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-05](cli.md#cli-05) · [DATA-04](data.md#data-04)<br>
**Direct handoff** [CI-05a](ci.md#ci-05a)

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`.gitattributes`](../../.gitattributes) · [`verifier/ledger`](../../verifier/ledger) · [`verifier/seal`](../../verifier/seal)

**Baseline.** Check out the immutable reference twice using different line-ending policies.

**Design rule.** The source archive and every signed file must retain the historical bytes on both checkouts.

**Work to deliver**

1. Run both verifiers, compare inventories, regenerate reference outputs and compare raw bytes.
2. Test an unknown catalog, mismatched evidence and unsupported format against temporary copies.

**Acceptance cases**

- All 22 originals pass, the two historical digests match and the source remains clean.
- Any altered fixture is rejected at the documented boundary.

**Regression check.** From the repository root, run `python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*` on the reference snapshot.

**Review evidence.** Full compatibility report with the two hashes, receipt counts and rejected controls.

**Rollback and recheck.** Restore the last compatible reader and retain every original signed file unmodified.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-05a

**Exercise trust changes and publication interruption**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-05](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [TRUST-04a](trust.md#trust-04a) · [LED-02a](led.md#led-02a) · [LED-05](led.md#led-05) · [CI-05](ci.md#ci-05)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`verifier/ledger`](../../verifier/ledger) · [`verifier/seal`](../../verifier/seal) · [`.github/workflows`](../../.github/workflows)

**Baseline.** Run a new reader against an old signed snapshot with two dated trust policies.

**Design rule.** A trust status change cannot rewrite the original producer attribution or ledger.

**Work to deliver**

1. Exercise rotation, stale metadata and an interruption while preparing the next snapshot.
2. Check both current and archived URLs from a fresh reader.

**Acceptance cases**

- A failed update continues to serve one coherent prior snapshot.
- A retired or revoked signer is explained under the current policy without altering historical bytes.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./gap ./harness ./jcs ./ledger ./receipt ./scan ./seal`.

**Review evidence.** Before-and-after public manifests, trust statuses and rollback evidence.

**Rollback and recheck.** Select the last verified publication pointer and repeat the read tests.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-06

**Check reproduction comparisons under controlled conditions**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-06](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-05](env.md#env-05) · [REP-03](rep.md#rep-03)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

> **Condition** Resource gate. Keep repetition confined to controlled fixtures and approved worker budgets.

**Inspect** [`ledger/reproduce.sh`](../../ledger/reproduce.sh) · [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py) · [`.github/workflows/repeat-run.yml`](../../.github/workflows/repeat-run.yml)

**Baseline.** Run the same benign fixture with cold and warm prepared inputs and under a constrained budget.

**Design rule.** Comparison success and a positive verdict must remain separate outcomes.

**Work to deliver**

1. Test agreeing successful and negative runs, semantic disagreement, incompatible revision and invalid input.
2. Capture per-machine context while excluding generated fixtures from external witness counts.

**Acceptance cases**

- The same incomplete result yields agreement without promotion.
- Changed check identity or unusable evidence produces the designated non-success code.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./gap ./harness ./jcs ./ledger ./receipt ./scan ./seal`.

**Review evidence.** Case matrix of expected and actual verdicts, comparison states and exits.

**Rollback and recheck.** Revert the comparison job and retain the failing pair as a regression fixture.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-07

**Exercise transport and recovery end to end**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-07](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-05a](api.md#api-05a) · [OPS-04a](ops.md#ops-04a)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`verifier/gateway`](../../verifier/gateway) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py) · [`.github/workflows`](../../.github/workflows)

**Baseline.** Drive a test client from discovery through local delivery with a simulated provider.

**Design rule.** The result must survive a transport change without trusting a live payment network.

**Work to deliver**

1. Run read-only, overload and execution cases with HTTP and MCP clients.
2. Simulate a dropped response and a service restart, recover and verify the staged artifact offline.

**Acceptance cases**

- One stored order returns the same archive digest on each transport.
- Shortage, invalid inputs, duplicate submission and cancellation yield documented effects and charge counts.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./gap ./harness ./jcs ./ledger ./receipt ./scan ./seal`.

**Review evidence.** Sanitized request traces, simulated counters, recovered hashes and offline verdicts.

**Rollback and recheck.** Restore the previous isolated gateway image and reconcile staged orders without resubmitting them.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-08

**Check concurrency and deterministic regressions**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-08](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-02](ci.md#ci-02)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`verifier/gap/gap_test.go`](../../verifier/gap/gap_test.go) · [`verifier/gateway`](../../verifier/gateway) · [`verifier/runner`](../../verifier/runner)

**Baseline.** List shared state in job admission, provider simulation, publication and cleanup.

**Design rule.** Use a declared race-enabled toolchain and record the package list and test seed.

**Work to deliver**

1. Add bounded concurrent cases for simultaneous matching requests, shutdown and concurrent reads.
2. Run the race checker and deterministic property suite with one captured seed.

**Acceptance cases**

- No races, leaked workers or duplicate effects across repeated runs.
- A failing seed can be replayed alone with its input and exact build.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 -race ./gateway ./ledger ./gap ./runner`.

**Review evidence.** Race transcript, seed list, run counts and a recorded replay example.

**Rollback and recheck.** Withdraw the changed implementation and rerun the seed and race suite on the previous version.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-08a

**Exercise parser and storage failures**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-08](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-06a](data.md#data-06a) · [CI-02](ci.md#ci-02)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`verifier/harness`](../../verifier/harness) · [`verifier/jcs`](../../verifier/jcs) · [`verifier/scan`](../../verifier/scan) · [`verifier/ledger`](../../verifier/ledger) · [`verifier/runner`](../../verifier/runner)

**Baseline.** Select truncated streams, absent documents and interrupted writes in a private temporary workspace.

**Design rule.** Failure tests operate with bounded synthetic input and injected storage errors only.

**Work to deliver**

1. Cover read errors, disk refusal, partial writes, cancelled jobs and malformed local configuration.
2. Preserve failing inputs as versioned regression fixtures and define cleanup checks.

**Acceptance cases**

- The process exits with a stable cause, preserves the last complete result and leaves no orphaned workers.
- An empty stream cannot be treated as an executed plan.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./harness ./jcs ./ledger ./scan ./runner`.

**Review evidence.** Failure matrix, minimized fixtures and a post-run workspace inventory.

**Rollback and recheck.** Restore the prior error handler and compare the known-good fixture and prior snapshot digest.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-09

**Install exactly the candidate bytes**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-09](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DIST-01d](dist.md#dist-01d)<br>
**Direct handoff** [CI-10b](ci.md#ci-10b) · [ACC-01](acc.md#acc-01) · [ACC-02](acc.md#acc-02) · [ACC-03](acc.md#acc-03) · [ACC-04](acc.md#acc-04) · [ACC-05](acc.md#acc-05) · [ACC-06](acc.md#acc-06)

**Inspect** [`README.md`](../../README.md) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`.github/workflows`](../../.github/workflows)

**Baseline.** Use a fresh supported reader host with no compiler, repository checkout or saved credentials.

**Design rule.** Test each advertised install format from the immutable staged archive, never a local substitute.

**Work to deliver**

1. Authenticate the publisher and verify the manifest before unpacking.
2. Run the offline quick start, inspect a known negative verdict and test removal with user data preserved.

**Acceptance cases**

- The CLI reports the staged version and verifies the original fixture offline.
- An incomplete distribution or mismatched manifest cannot be installed as trusted.

**Regression check.** Execute the release quick start exactly as shipped on a clean reader host with development tools absent.

**Review evidence.** Archive digests, host inventory, installation transcript and removal diff.

**Rollback and recheck.** Quarantine the rejected candidate and reinstall the prior approved kit on the test host.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-10

**Make test evidence machine-readable**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-10](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [CI-02a](ci.md#ci-02a) · [ACC-00](acc.md#acc-00)

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`docs/CRYPTO-VERIFIER-SPEC.md`](../../docs/CRYPTO-VERIFIER-SPEC.md)

**Baseline.** Collect one pass, an early exit, an empty job and an infrastructure refusal as small reporter fixtures.

**Design rule.** Bind each event stream to a build, job URL, command, environment and evidence digest.

**Work to deliver**

1. Specify result schema and matching human summary with expected, observed, omitted and unstarted tests.
2. Reject mixed revisions, missing job identity and ambiguous totals.
3. Require tool versions, command exit status, duration, log references, per-omission reasons and separate counts for top-level tests, subtests and fuzz seeds.

**Acceptance cases**

- A passing fixture reconciles with raw events.
- A job with no actual test steps is blocked and a truncated stream remains incomplete.
- Deleting each required field in turn invalidates the report.

**Regression check.** Reconcile reporter totals against a saved `go test -json` stream with one failed subtest.

**Review evidence.** Reporter schema, fixtures and a validated pass and failure summary.

**Rollback and recheck.** Keep the raw streams and restore the last reader that preserves all observed states.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-10a

**Establish hosted runner availability**

**Owner** CI coordinator<br>
**Independent review** Repository owner<br>
**Contract** [CI-10](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [CI-10b](ci.md#ci-10b)

> **Condition** External dependency. The repository owner handles account access. Verify fresh hosted evidence before clearing the hold.

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml)

**Baseline.** Inspect the latest hosted job and the annotation of run 51996311878, where GitHub reported a billing lock.

**Design rule.** Only the account owner can resolve billing. An agent may verify runner availability without handling payment data.

**Work to deliver**

1. Record the observed external dependency and owner action separately from code changes.
2. Check an authorized new run for an allocated worker, real step output, SHA and test execution. Keep local work independent.

**Acceptance cases**

- Only an actual worker transcript clears the blocker.
- A queued, empty or billing-blocked run cannot count as passing CI.

**Regression check.** Check the hosted run page for a worker name, executed steps and per-test output on the expected commit.

**Review evidence.** Current job link, revision and non-sensitive status. Leave BLOCKED while allocation is unavailable.

**Rollback and recheck.** Cancel no unrelated jobs. Reinstate the hold if the next run cannot obtain a worker.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-10b

**Verify all required jobs on the candidate commit**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-10](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-09](ci.md#ci-09) · [CI-10a](ci.md#ci-10a)<br>
**Direct handoff** [ACC-07](acc.md#acc-07)

**Inspect** [`.github/workflows`](../../.github/workflows)

**Baseline.** Collect every job and attempt for the frozen candidate SHA and artifact identity.

**Design rule.** A rerun supersedes only documented attempts on the same inputs. A local result cannot replace missing hosted evidence.

**Work to deliver**

1. Compare the signed-off expected job set with actual completed jobs and verified reports.
2. Reconcile skipped, failed, cancelled, empty or stale jobs with explicit blocking status.
3. Require fresh execution on the candidate for every job qualified earlier. Compare the candidate-specific job set against all CI requirements, including sandbox and compatibility results.

**Acceptance cases**

- The candidate has evidence for every required job and installation test.
- A superficially successful run that lacks a required suite remains blocked.

**Regression check.** Compare the job inventory to executed tests, raw events, final status and artifact identity for the same commit.

**Review evidence.** Commit-scoped CI index, job links, normalized counts and omissions.

**Rollback and recheck.** Invalidate the affected index on a new commit or missing report and preserve the prior evidence.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-11

**Define safe permissions and event boundaries**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-11](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [CI-03](ci.md#ci-03) · [CI-11a](ci.md#ci-11a)

**Inspect** [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) · [`.github/workflows/repeat-run.yml`](../../.github/workflows/repeat-run.yml)

**Baseline.** Review event triggers, permissions, pinned action revisions and access to publisher credentials.

**Design rule.** Contributor content is inert during validation. Publishing and isolated execution have separate authority.

**Work to deliver**

1. Define least-privilege jobs for source checks, data-only witness intake and protected release publication.
2. Validate reviewed action pins and credential scope using a synthetic pull request event.

**Acceptance cases**

- Contributor jobs have no signing or payment credentials and cannot publish a release.
- A missing action pin or inappropriate permission blocks workflow validation.

**Regression check.** Review effective permissions and event conditions for an untrusted pull request and a protected release separately.

**Review evidence.** Event-to-permission table and safe synthetic workflow results.

**Rollback and recheck.** Reinstate the previous restricted configuration and disable the unverified publishing path.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)

## CI-11a

**Make manual repetition reproducible and bounded**

**Owner** CI engineer<br>
**Independent review** Build reviewer<br>
**Contract** [CI-11](../../README.md#tests-and-ci) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-05](env.md#env-05) · [REP-03](rep.md#rep-03) · [CI-11](ci.md#ci-11)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

> **Condition** Resource gate. Validate dispatch with a stub. Any real repeat needs separate authorization and budget.

**Inspect** [`.github/workflows/repeat-run.yml`](../../.github/workflows/repeat-run.yml) · [`ledger/reproduce.sh`](../../ledger/reproduce.sh)

**Baseline.** Inventory the global policy change and base64 log transport in the existing manual workflow.

**Design rule.** A repeat uses a qualified worker with explicit resource limits and a reviewed profile. Avoid system-wide policy changes.

**Work to deliver**

1. Validate the profile, resource budget and tool availability before admission.
2. Replace log-encoded bundles with checked artifacts, checksums, retention and a comparison summary.

**Acceptance cases**

- A small reviewed fixture uploads a valid archive and no private fields.
- An unsupported task or absent Mathlib is reported before execution with no policy changes.

**Regression check.** Use an inert dispatch fixture to confirm the profile, enforced budget, archive identity and expiry.

**Review evidence.** Manual workflow record with the input, resource budget, archive hash and negative preflight.

**Rollback and recheck.** Disable the new repeat entry and keep prior published evidence readable without relaxing host policy.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tests and CI](#tests-and-ci--agent-tasks)
