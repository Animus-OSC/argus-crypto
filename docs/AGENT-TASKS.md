# Argus Crypto · Agent tasks

[Release requirements](../README.md#public-release-requirements) · [Available work](#available-work) · [Engineering cycle](#engineering-cycle) · [Task directory](#task-directory) · [Evidence record](#evidence-record) · [Acceptance](#acceptance)

**163 tasks cover 92 release requirements and six user demonstrations.** This is a work assignment guide. It makes no claim about completion. The [README](../README.md#public-release-requirements) defines the product contract. The [implementation specification](CRYPTO-VERIFIER-SPEC.md) describes the starting implementation.

Choose one task ID. Open its card, read the linked requirement in full, including the tables, and verify each direct input. Assign one owner and a different reviewer. A task can move independently of any unrelated task. The directory groups tasks by subject. Only the dependency links determine order.

## Available work

These eight cards have no engineering predecessors. Check for existing assignments and shared files before starting. In parallel, the repository owner can clear the separate [hosted runner dependency](agent-tasks/ci.md#ci-10a).

| Task | Deliverable | Owner |
| --- | --- | --- |
| [SCOPE-01](agent-tasks/scope.md#scope-01) | Define the offline operating boundary | Product engineer |
| [SCOPE-02](agent-tasks/scope.md#scope-02) | Separate build, reader and worker support | Product engineer |
| [SCOPE-03](agent-tasks/scope.md#scope-03) | Specify read-only access and public navigation | Product engineer |
| [SCOPE-04](agent-tasks/scope.md#scope-04) | Define the service capability matrix | Product engineer |
| [REF-01](agent-tasks/ref.md#ref-01) | Freeze the historical input inventory | Compatibility engineer |
| [DATA-03](agent-tasks/data.md#data-03) | Register the versioned document formats | Format maintainer |
| [CI-10](agent-tasks/ci.md#ci-10) | Make test evidence machine-readable | CI engineer |
| [CI-11](agent-tasks/ci.md#ci-11) | Define safe permissions and event boundaries | CI engineer |

**Suggested first assignment.** Give [REF-01](agent-tasks/ref.md#ref-01) to a compatibility engineer. The reviewer checks the archived inventory independently. The output unlocks the profile, evidence, historical reconstruction and result-language work without a live service.

## Engineering cycle

Apply this contract to **every** task, including documentation, reviews, infrastructure and release demonstrations. A card specifies the behavior, changes, checks, evidence and recovery for its own scope. The steps below describe one task from assignment to handoff.

| Step | Owner action | Required output |
| --- | --- | --- |
| 1 · Intake | Read the card, full requirement, current implementation and direct predecessor records. Resolve any conflict in favor of the release contract. | Task ID, owner, independent reviewer, base SHA, input digests, available host and allowed actions. |
| 2 · Isolate | Use a clean worktree and a task branch such as `task/ref-01`. Reserve the files to change. Keep unrelated edits, production keys and shared state outside it. | Write set, read-only inputs, test budget and safe rollback point. |
| 3 · Reproduce | Capture the baseline on the nominated fixture. Run the smallest case that exposes the gap. For a working behavior, write a characterization test and prove the control detects a wrong result. | Exact command, working directory, versions, expected and observed output, exit code and fixture identity. |
| 4 · Design | State the invariant, error model, compatibility impact and recovery path. Identify callers, affected formats, sensitive fields, concurrency and resource limits. | A reviewable change plan and positive, negative and boundary cases with expected results. |
| 5 · Implement | Make the smallest coherent change covering every numbered item. Keep tests and user-visible guidance with the behavior. For a proof-only task, generate the record from observed evidence. | Focused patch or evidence artifact, tests, updated examples and migration notes if needed. |
| 6 · Verify | Run every acceptance case, the card check and affected caller suites. Confirm controlled failure, recovery, no unintended writes and repeatability on fresh inputs. | Before and after results, counts, omissions, logs, artifact digests and residual limitations. |
| 7 · Inspect | Check the diff against the write set. Review compatibility, privacy, packaging and public statements. Rehearse rollback on a disposable copy and verify recovery. | Clean diff, documented rollback outcome and a small regression fixture. |
| 8 · Review | Give the independent reviewer the patch, evidence and reproduction commands. The reviewer repeats at least one success and one refusal on a clean checkout and checks every criterion. | Dated decision, identity, evidence links and any required changes. Reproduce and retest each finding before resubmission. |
| 9 · Integrate | Use the repository review process. Recheck the merged revision against the affected suites. Evidence-only work retains its tested build and requires no empty commit. | Pull request or evidence link, reviewed SHA, integrated SHA, rerun results and updated task record. |
| 10 · Hand off | Confirm the stored artifact can be retrieved. Supply exact input versions to direct consumers. Reopen affected work when inputs change or recovery is required. | Accepted handoff or an explicit blocker with owner, reason and retest condition. |

### Assignment rules

- **One card per assignment.** For a second agent taking over mid-task, include the last completed step, uncommitted changes and missing evidence. The new agent verifies the base and resumes at the first unverified step.
- **Shared files.** Parallel read-only analysis is safe. Serialize overlapping edits to README, schemas, the CLI dispatcher, gateway state and workflow files. Rebase on accepted changes and rerun affected checks before submission.
- **Dependencies.** An incoming link means the upstream artifact must be reviewed and available. Track only direct inputs. Follow the links recursively for earlier inputs. A letter suffix identifies another mandatory deliverable under the same requirement. The suffix has no ordering meaning.
- **Blocked work.** Preserve the failing control, raw result and owner action. Continue independent cards. A workaround that removes a limit, skips a required test or changes the fixture does not satisfy the card.
- **Scope changes.** If a new dependency is found, add both links and the reason before relying on it. Recheck the graph for cycles and verify that every task still reaches [ACC-08](agent-tasks/acc.md#acc-08).

### Agent assignment template

```text
Take task <ID> in docs/agent-tasks/<group>.md at <base SHA>.
Read docs/AGENT-TASKS.md and the full linked requirement in README.md.
Validate predecessor records <links> and reserve <write set>.
Work within <environment, budget and authorized actions>.
Complete all ten engineering steps. Use an independent reviewer <reviewer>.
Return the evidence record, patch or artifact, test transcripts, limits,
rollback outcome and next task IDs. State exactly what remains unverified.
If blocked, return the reproduction and the condition that clears the blocker.
```

### Boundaries and test environments

- **History.** Use the [pinned snapshot](https://github.com/Animus-OSC/argus-crypto/tree/735a9f869e0b773137da7f6d38fdeea232d5dc0e) for compatibility work. Treat its signed files as read-only. Test mutations on disposable copies. Keep current build identity separate from the recorded producer.
- **Tests.** Use prepared dependencies and the pinned toolchain. The suggested command is a starting regression check. New behavior always needs its own cases. A suite that starts no tests, panics, loses output or omits a required environment supplies no passing evidence. Record failures even when they predate this change.
- **Execution.** Use reviewed benign fixtures on isolated, unprivileged Linux workers with explicit resource limits. Treat submitted archives as inert data. No unreviewed workloads, weakened host policy, unbounded repetition or implicit downloads. A restricted machine may establish a refusal case. Only the [qualified job](agent-tasks/ci.md#ci-03a) can establish mandatory sandbox coverage.
- **Service.** Use loopback, disposable state, synthetic callers, test keys and simulated settlement. No production credentials, live transfers or public compute are needed. A disabled optional deployment still requires refusal, discovery and simulated coverage.
- **External actions.** Task assignments grant no authority to change account settings, contact outsiders, sign with production keys, spend money or publish. Require separate authorization and a protected operator for each applicable action. A rehearsal remains a rehearsal.

## Task directory

Open a group for its direct dependencies and individual cards. The rows below map every release requirement to its complete task set. The ACC group implements the unnumbered acceptance record.

| Subject | Requirements | Tasks | Review focus |
| --- | --- | --- | --- |
| [Release scope](agent-tasks/scope.md) | 5 | 7 | Integration QA |
| [Reference snapshot](agent-tasks/ref.md) | 3 | 5 | Archive maintainer |
| [Command line](agent-tasks/cli.md) | 10 | 13 | Shell integration tester |
| [Profiles and sources](agent-tasks/map.md) | 6 | 10 | Evidence reviewer |
| [Tools and resources](agent-tasks/env.md) | 5 | 8 | Worker operator |
| [Execution environment](agent-tasks/run.md) | 6 | 9 | Isolation reviewer |
| [Claims and verdicts](agent-tasks/claim.md) | 5 | 6 | Independent test engineer |
| [Bundles and formats](agent-tasks/data.md) | 6 | 10 | Compatibility reviewer |
| [Keys and trust](agent-tasks/trust.md) | 4 | 6 | Independent verifier maintainer |
| [Ledger and history](agent-tasks/led.md) | 5 | 7 | Publication reviewer |
| [Independent reproduction](agent-tasks/rep.md) | 5 | 7 | Independent operator |
| [HTTP and MCP](agent-tasks/api.md) | 5 | 11 | Client maintainer |
| [Orders and payment](agent-tasks/pay.md) | 7 | 15 | Reliability tester |
| [Operations and privacy](agent-tasks/ops.md) | 6 | 13 | Privacy and reliability reviewer |
| [Tests and CI](agent-tasks/ci.md) | 11 | 19 | Build reviewer |
| [Release files](agent-tasks/dist.md) | 3 | 8 | Distribution reviewer |
| [Acceptance record](agent-tasks/acc.md) | 6 roles | 9 | Independent release reviewer |

### Release scope

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [SCOPE-01](../README.md#release-scope) | Local use | [SCOPE-01](agent-tasks/scope.md#scope-01) · [SCOPE-01a](agent-tasks/scope.md#scope-01a) |
| [SCOPE-02](../README.md#release-scope) | Supported environments | [SCOPE-02](agent-tasks/scope.md#scope-02) |
| [SCOPE-03](../README.md#release-scope) | Public access | [SCOPE-03](agent-tasks/scope.md#scope-03) |
| [SCOPE-04](../README.md#release-scope) | Service boundary | [SCOPE-04](agent-tasks/scope.md#scope-04) |
| [SCOPE-05](../README.md#release-scope) | Meaning of a result | [SCOPE-05](agent-tasks/scope.md#scope-05) · [SCOPE-05a](agent-tasks/scope.md#scope-05a) |

### Reference snapshot

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [REF-01](../README.md#reference-snapshot) | Preservation | [REF-01](agent-tasks/ref.md#ref-01) · [REF-01a](agent-tasks/ref.md#ref-01a) |
| [REF-02](../README.md#reference-snapshot) | Coverage | [REF-02](agent-tasks/ref.md#ref-02) · [REF-02a](agent-tasks/ref.md#ref-02a) |
| [REF-03](../README.md#reference-snapshot) | Release catalog | [REF-03](agent-tasks/ref.md#ref-03) |

### Command line

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [CLI-01](../README.md#command-line) | `--help`, `--version`, `list` | [CLI-01](agent-tasks/cli.md#cli-01) |
| [CLI-02](../README.md#command-line) | Environment check | [CLI-02](agent-tasks/cli.md#cli-02) |
| [CLI-03](../README.md#command-line) | `run` and `poc` | [CLI-03](agent-tasks/cli.md#cli-03) · [CLI-03a](agent-tasks/cli.md#cli-03a) |
| [CLI-04](../README.md#command-line) | `verify-seal` | [CLI-04](agent-tasks/cli.md#cli-04) |
| [CLI-05](../README.md#command-line) | `ledger` and `ledger --check` | [CLI-05](agent-tasks/cli.md#cli-05) |
| [CLI-06](../README.md#command-line) | `scan` | [CLI-06](agent-tasks/cli.md#cli-06) |
| [CLI-07](../README.md#command-line) | `keygen` and `serve` | [CLI-07](agent-tasks/cli.md#cli-07) · [CLI-07a](agent-tasks/cli.md#cli-07a) |
| [CLI-08](../README.md#command-line) | Reproduction and comparison | [CLI-08](agent-tasks/cli.md#cli-08) |
| [CLI-09](../README.md#command-line) | Automation | [CLI-09](agent-tasks/cli.md#cli-09) · [CLI-09a](agent-tasks/cli.md#cli-09a) |
| [CLI-10](../README.md#command-line) | Process status | [CLI-10](agent-tasks/cli.md#cli-10) |

### Profiles and sources

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [MAP-01](../README.md#profiles-and-sources) | Identity | [MAP-01](agent-tasks/map.md#map-01) · [MAP-01a](agent-tasks/map.md#map-01a) |
| [MAP-02](../README.md#profiles-and-sources) | Review | [MAP-02](agent-tasks/map.md#map-02) · [MAP-02a](agent-tasks/map.md#map-02a) |
| [MAP-03](../README.md#profiles-and-sources) | Input validation | [MAP-03](agent-tasks/map.md#map-03) · [MAP-03a](agent-tasks/map.md#map-03a) |
| [MAP-04](../README.md#profiles-and-sources) | Source provenance | [MAP-04](agent-tasks/map.md#map-04) · [MAP-04a](agent-tasks/map.md#map-04a) |
| [MAP-05](../README.md#profiles-and-sources) | Scan review | [MAP-05](agent-tasks/map.md#map-05) |
| [MAP-06](../README.md#profiles-and-sources) | Extension boundary | [MAP-06](agent-tasks/map.md#map-06) |

### Tools and resources

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [ENV-01](../README.md#tools-and-resources) | Installation | [ENV-01](agent-tasks/env.md#env-01) |
| [ENV-02](../README.md#tools-and-resources) | Preparation | [ENV-02](agent-tasks/env.md#env-02) · [ENV-02a](agent-tasks/env.md#env-02a) |
| [ENV-03](../README.md#tools-and-resources) | Reuse | [ENV-03](agent-tasks/env.md#env-03) · [ENV-03a](agent-tasks/env.md#env-03a) |
| [ENV-04](../README.md#tools-and-resources) | Capacity | [ENV-04](agent-tasks/env.md#env-04) · [ENV-04a](agent-tasks/env.md#env-04a) |
| [ENV-05](../README.md#tools-and-resources) | Reference cases | [ENV-05](agent-tasks/env.md#env-05) |

### Execution environment

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [RUN-01](../README.md#execution-environment) | Isolation | [RUN-01](agent-tasks/run.md#run-01) |
| [RUN-02](../README.md#execution-environment) | Real checks of readiness | [RUN-02](agent-tasks/run.md#run-02) · [RUN-02a](agent-tasks/run.md#run-02a) |
| [RUN-03](../README.md#execution-environment) | Controls | [RUN-03](agent-tasks/run.md#run-03) |
| [RUN-04](../README.md#execution-environment) | Attempt lifetime | [RUN-04](agent-tasks/run.md#run-04) · [RUN-04a](agent-tasks/run.md#run-04a) |
| [RUN-05](../README.md#execution-environment) | Classification | [RUN-05](agent-tasks/run.md#run-05) |
| [RUN-06](../README.md#execution-environment) | Repeatability | [RUN-06](agent-tasks/run.md#run-06) · [RUN-06a](agent-tasks/run.md#run-06a) |

### Claims and verdicts

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [CLAIM-01](../README.md#claims-and-verdicts) | Traceability | [CLAIM-01](agent-tasks/claim.md#claim-01) |
| [CLAIM-02](../README.md#claims-and-verdicts) | Evidence policy | [CLAIM-02](agent-tasks/claim.md#claim-02) · [CLAIM-02a](agent-tasks/claim.md#claim-02a) |
| [CLAIM-03](../README.md#claims-and-verdicts) | Decision rules | [CLAIM-03](agent-tasks/claim.md#claim-03) |
| [CLAIM-04](../README.md#claims-and-verdicts) | Stable interpretation | [CLAIM-04](agent-tasks/claim.md#claim-04) |
| [CLAIM-05](../README.md#claims-and-verdicts) | Evidence of correctness | [CLAIM-05](agent-tasks/claim.md#claim-05) |

### Bundles and formats

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [DATA-01](../README.md#bundles-and-formats) | Contents | [DATA-01](agent-tasks/data.md#data-01) |
| [DATA-02](../README.md#bundles-and-formats) | Derivation | [DATA-02](agent-tasks/data.md#data-02) · [DATA-02a](agent-tasks/data.md#data-02a) |
| [DATA-03](../README.md#bundles-and-formats) | Formats | [DATA-03](agent-tasks/data.md#data-03) · [DATA-03a](agent-tasks/data.md#data-03a) |
| [DATA-04](../README.md#bundles-and-formats) | Evolution | [DATA-04](agent-tasks/data.md#data-04) |
| [DATA-05](../README.md#bundles-and-formats) | Reproducible validation | [DATA-05](agent-tasks/data.md#data-05) · [DATA-05a](agent-tasks/data.md#data-05a) |
| [DATA-06](../README.md#bundles-and-formats) | Packaging | [DATA-06](agent-tasks/data.md#data-06) · [DATA-06a](agent-tasks/data.md#data-06a) |

### Keys and trust

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [TRUST-01](../README.md#keys-and-trust) | Two verification levels | [TRUST-01](agent-tasks/trust.md#trust-01) |
| [TRUST-02](../README.md#keys-and-trust) | Trust decisions | [TRUST-02](agent-tasks/trust.md#trust-02) |
| [TRUST-03](../README.md#keys-and-trust) | Key lifecycle | [TRUST-03](agent-tasks/trust.md#trust-03) · [TRUST-03a](agent-tasks/trust.md#trust-03a) |
| [TRUST-04](../README.md#keys-and-trust) | Custody and recovery | [TRUST-04](agent-tasks/trust.md#trust-04) · [TRUST-04a](agent-tasks/trust.md#trust-04a) |

### Ledger and history

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [LED-01](../README.md#ledger-and-history) | Snapshot identity | [LED-01](agent-tasks/led.md#led-01) |
| [LED-02](../README.md#ledger-and-history) | Publication | [LED-02](agent-tasks/led.md#led-02) · [LED-02a](agent-tasks/led.md#led-02a) |
| [LED-03](../README.md#ledger-and-history) | Public view | [LED-03](agent-tasks/led.md#led-03) |
| [LED-04](../README.md#ledger-and-history) | Navigation | [LED-04](agent-tasks/led.md#led-04) · [LED-04a](agent-tasks/led.md#led-04a) |
| [LED-05](../README.md#ledger-and-history) | Corrections | [LED-05](agent-tasks/led.md#led-05) |

### Independent reproduction

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [REP-01](../README.md#independent-reproduction) | Three separate facts | [REP-01](agent-tasks/rep.md#rep-01) |
| [REP-02](../README.md#independent-reproduction) | Comparison contract | [REP-02](agent-tasks/rep.md#rep-02) · [REP-02a](agent-tasks/rep.md#rep-02a) |
| [REP-03](../README.md#independent-reproduction) | Normalization | [REP-03](agent-tasks/rep.md#rep-03) |
| [REP-04](../README.md#independent-reproduction) | Witness contributions | [REP-04](agent-tasks/rep.md#rep-04) |
| [REP-05](../README.md#independent-reproduction) | Evidence of use | [REP-05](agent-tasks/rep.md#rep-05) · [REP-05a](agent-tasks/rep.md#rep-05a) |

### HTTP and MCP

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [API-01](../README.md#http-and-mcp) | Published interface | [API-01](agent-tasks/api.md#api-01) · [API-01a](agent-tasks/api.md#api-01a) · [API-01b](agent-tasks/api.md#api-01b) |
| [API-02](../README.md#http-and-mcp) | Identical results | [API-02](agent-tasks/api.md#api-02) · [API-02a](agent-tasks/api.md#api-02a) |
| [API-03](../README.md#http-and-mcp) | Discovery | [API-03](agent-tasks/api.md#api-03) · [API-03a](agent-tasks/api.md#api-03a) |
| [API-04](../README.md#http-and-mcp) | Errors | [API-04](agent-tasks/api.md#api-04) · [API-04a](agent-tasks/api.md#api-04a) |
| [API-05](../README.md#http-and-mcp) | Integration | [API-05](agent-tasks/api.md#api-05) · [API-05a](agent-tasks/api.md#api-05a) |

### Orders and payment

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [PAY-01](../README.md#orders-and-payment) | Modes | [PAY-01](agent-tasks/pay.md#pay-01) · [PAY-01a](agent-tasks/pay.md#pay-01a) |
| [PAY-02](../README.md#orders-and-payment) | Terms | [PAY-02](agent-tasks/pay.md#pay-02) · [PAY-02a](agent-tasks/pay.md#pay-02a) |
| [PAY-03](../README.md#orders-and-payment) | Order identity | [PAY-03](agent-tasks/pay.md#pay-03) · [PAY-03a](agent-tasks/pay.md#pay-03a) |
| [PAY-04](../README.md#orders-and-payment) | Separate states | [PAY-04](agent-tasks/pay.md#pay-04) · [PAY-04a](agent-tasks/pay.md#pay-04a) |
| [PAY-05](../README.md#orders-and-payment) | Durability | [PAY-05](agent-tasks/pay.md#pay-05) · [PAY-05a](agent-tasks/pay.md#pay-05a) · [PAY-05b](agent-tasks/pay.md#pay-05b) |
| [PAY-06](../README.md#orders-and-payment) | Customer recovery | [PAY-06](agent-tasks/pay.md#pay-06) · [PAY-06a](agent-tasks/pay.md#pay-06a) |
| [PAY-07](../README.md#orders-and-payment) | Acceptance | [PAY-07](agent-tasks/pay.md#pay-07) · [PAY-07a](agent-tasks/pay.md#pay-07a) |

### Operations and privacy

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [OPS-01](../README.md#operations-and-privacy) | Isolation of services | [OPS-01](agent-tasks/ops.md#ops-01) · [OPS-01a](agent-tasks/ops.md#ops-01a) |
| [OPS-02](../README.md#operations-and-privacy) | Admission and capacity | [OPS-02](agent-tasks/ops.md#ops-02) · [OPS-02a](agent-tasks/ops.md#ops-02a) |
| [OPS-03](../README.md#operations-and-privacy) | Deployment | [OPS-03](agent-tasks/ops.md#ops-03) · [OPS-03a](agent-tasks/ops.md#ops-03a) · [OPS-03b](agent-tasks/ops.md#ops-03b) |
| [OPS-04](../README.md#operations-and-privacy) | Availability | [OPS-04](agent-tasks/ops.md#ops-04) · [OPS-04a](agent-tasks/ops.md#ops-04a) |
| [OPS-05](../README.md#operations-and-privacy) | Observability | [OPS-05](agent-tasks/ops.md#ops-05) · [OPS-05a](agent-tasks/ops.md#ops-05a) |
| [OPS-06](../README.md#operations-and-privacy) | Data handling | [OPS-06](agent-tasks/ops.md#ops-06) · [OPS-06a](agent-tasks/ops.md#ops-06a) |

### Tests and CI

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [CI-01](../README.md#tests-and-ci) | Clean build | [CI-01](agent-tasks/ci.md#ci-01) · [CI-01a](agent-tasks/ci.md#ci-01a) |
| [CI-02](../README.md#tests-and-ci) | Package coverage | [CI-02](agent-tasks/ci.md#ci-02) · [CI-02a](agent-tasks/ci.md#ci-02a) |
| [CI-03](../README.md#tests-and-ci) | Real execution | [CI-03](agent-tasks/ci.md#ci-03) · [CI-03a](agent-tasks/ci.md#ci-03a) |
| [CI-04](../README.md#tests-and-ci) | Restricted host | [CI-04](agent-tasks/ci.md#ci-04) |
| [CI-05](../README.md#tests-and-ci) | Compatibility | [CI-05](agent-tasks/ci.md#ci-05) · [CI-05a](agent-tasks/ci.md#ci-05a) |
| [CI-06](../README.md#tests-and-ci) | Repeatability | [CI-06](agent-tasks/ci.md#ci-06) |
| [CI-07](../README.md#tests-and-ci) | Service | [CI-07](agent-tasks/ci.md#ci-07) |
| [CI-08](../README.md#tests-and-ci) | Robustness | [CI-08](agent-tasks/ci.md#ci-08) · [CI-08a](agent-tasks/ci.md#ci-08a) |
| [CI-09](../README.md#tests-and-ci) | Release installation | [CI-09](agent-tasks/ci.md#ci-09) |
| [CI-10](../README.md#tests-and-ci) | Reporting | [CI-10](agent-tasks/ci.md#ci-10) · [CI-10a](agent-tasks/ci.md#ci-10a) · [CI-10b](agent-tasks/ci.md#ci-10b) |
| [CI-11](../README.md#tests-and-ci) | Workflow boundaries | [CI-11](agent-tasks/ci.md#ci-11) · [CI-11a](agent-tasks/ci.md#ci-11a) |

### Release files

| Requirement | Subject | Required tasks |
| --- | --- | --- |
| [DIST-01](../README.md#release-files) | Public distribution | [DIST-01](agent-tasks/dist.md#dist-01) · [DIST-01a](agent-tasks/dist.md#dist-01a) · [DIST-01b](agent-tasks/dist.md#dist-01b) · [DIST-01c](agent-tasks/dist.md#dist-01c) · [DIST-01d](agent-tasks/dist.md#dist-01d) · [DIST-01e](agent-tasks/dist.md#dist-01e) |
| [DIST-02](../README.md#release-files) | Repository experience | [DIST-02](agent-tasks/dist.md#dist-02) |
| [DIST-03](../README.md#release-files) | Contributions | [DIST-03](agent-tasks/dist.md#dist-03) |

## Evidence record

Keep workflow state separate from test results. Use `OPEN`, `ACTIVE`, `IN_REVIEW`, `ACCEPTED` or `BLOCKED` for assignment tracking. If a reviewer rejects a change, return it to `ACTIVE` and retain the earlier result. A merged patch alone cannot close the evidence record.

```yaml
task: REF-01
requirement: REF-01
state: OPEN
owner: null
reviewer: null
predecessor_records: []
base_commit: null
tested_commit: null
integrated_commit: null
build_and_archive_digests: []
environment_and_tool_versions: []
changed_paths: []
patch_or_artifact: null
cases:
  - assertion: null
    input_digest: null
    working_directory: null
    command: null
    expected: null
    observed: null
    exit_code: null
    status: NOT_RUN
    evidence_url: null
    evidence_digest: null
counts: {planned: null, executed: null, passed: null, failed: null, skipped: null}
limitations_and_omissions: []
rollback_and_recheck: null
blocking_reason_owner_and_retest: null
independent_replay_and_decision: null
reviewed_at_utc: null
post_integration_results: null
direct_handoffs: []
```

Use one case per assertion and environment. Preserve each attempt. Keep secrets and private submissions out of shared evidence. A public record points to sanitized outputs and identifies what was withheld. If a release input changes, reopen affected consumers, record why and repeat their checks against the new build.

**Acceptance status** follows the [README](../README.md#acceptance-record). Use `PASS`, `FAIL`, `BLOCKED` or `NOT_RUN`. Reserve `NOT_APPLICABLE` for the explicitly optional deployment with tested disabled behavior, accurate public scope and no unsupported discovery entry. Never exclude a whole mandatory card. A release row passes only after all linked assertions and suffixed tasks are accounted for on the candidate.

## Acceptance

[ACC-00](agent-tasks/acc.md#acc-00) binds task evidence to one build. The six role demonstrations use the same frozen candidate. Keep initial trials and final candidate evidence distinguishable.

| Role | Task | Result the reviewer checks |
| --- | --- | --- |
| Reader | [ACC-01](agent-tasks/acc.md#acc-01) | Download the kit, establish the publisher key, verify the reference bundle offline and explain why a valid bundle can contain an incomplete verdict. |
| Researcher | [ACC-02](agent-tasks/acc.md#acc-02) | Trace a headline to the exact source and its mapped evidence, reproduce an eligible profile, inspect a constrained run and compare results without losing the original verdict. |
| Contributor | [ACC-03](agent-tasks/acc.md#acc-03) | Submit a signed external result, retain an explained disagreement and retrieve both the original and the reviewed comparison from the public index. |
| Maintainer | [ACC-04](agent-tasks/acc.md#acc-04) | Rebuild both historical files byte for byte, check a new snapshot, demonstrate a rejected publication and recover the last verified version. |
| Integrator | [ACC-05](agent-tasks/acc.md#acc-05) | Read the same snapshot through HTTP and MCP, distinguish unavailable capabilities and recover a result that verifies locally using the published key. |
| Operator | [ACC-06](agent-tasks/acc.md#acc-06) | Demonstrate bounded execution, safe overload behavior, recovery after restart, key rotation, and simulated delivery after a lost response with no duplicate charge. |

### Decisions requiring separate evidence

- [CI-10a](agent-tasks/ci.md#ci-10a) records hosted worker availability. [Run 51996311878](https://github.com/Animus-OSC/argus-crypto/actions/runs/51996311878) had a billing-related startup failure. Recheck the current state. An owner resolves account access. Local work can continue.
- [REP-05a](agent-tasks/rep.md#rep-05a) needs a real external result from a distinct operator. A valid disagreement qualifies. Synthetic results remain labeled.
- [DIST-01d](agent-tasks/dist.md#dist-01d) fixes the candidate bytes and records protected signing. [CI-09](agent-tasks/ci.md#ci-09) installs those bytes. [CI-10b](agent-tasks/ci.md#ci-10b) checks actual hosted results for that revision.
- [ACC-07](agent-tasks/acc.md#acc-07) checks eligibility. Its decision records public-only checks as outstanding. It does not require the subsequent publication task to have passed already.
- [DIST-01e](agent-tasks/dist.md#dist-01e) requires explicit approval to distribute the exact reviewed files. [ACC-08](agent-tasks/acc.md#acc-08) verifies public access, bytes and all 92 final rows. Store final evidence separately so that publishing the decision cannot change the tested archives.

### Directory integrity

This edition contains 163 unique tasks, 307 direct prerequisite links and nine tasks without predecessors, including the owner check. Every task contributes to the final public verification. When editing, reconcile the README IDs, reverse links, counts and task headings. A missing reference, circular dependency, orphaned task or unsupported success claim requires correction.
