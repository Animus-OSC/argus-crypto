# Command line · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#command-line)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [CLI-01](cli.md#cli-01) | Expose the installed build and offline catalog | [ENV-04](env.md#env-04) |
| [CLI-02](cli.md#cli-02) | Add a read-only readiness command | [ENV-03](env.md#env-03) · [ENV-03a](env.md#env-03a) · [ENV-04a](env.md#env-04a) · [RUN-02](run.md#run-02) |
| [CLI-03](cli.md#cli-03) | Validate destinations before creating any attempt | [MAP-03a](map.md#map-03a) |
| [CLI-03a](cli.md#cli-03a) | Make interrupted run reservations recoverable | [CLI-03](cli.md#cli-03) · [RUN-04a](run.md#run-04a) |
| [CLI-04](cli.md#cli-04) | Separate signature verification from research verdicts | [DATA-02a](data.md#data-02a) · [TRUST-03a](trust.md#trust-03a) |
| [CLI-05](cli.md#cli-05) | Make ledger check mode deterministic and read-only | [CLI-04](cli.md#cli-04) · [LED-02](led.md#led-02) |
| [CLI-06](cli.md#cli-06) | Expose scan coverage and exit status | [MAP-05](map.md#map-05) |
| [CLI-07](cli.md#cli-07) | Prevent accidental key replacement or disclosure | [SCOPE-01](scope.md#scope-01) |
| [CLI-07a](cli.md#cli-07a) | Report readiness separately for enabled service capabilities | [OPS-04](ops.md#ops-04) |
| [CLI-08](cli.md#cli-08) | Expose preparation and comparison results separately | [CLI-02](cli.md#cli-02) · [CLI-04](cli.md#cli-04) · [CLI-10](cli.md#cli-10) · [REP-03](rep.md#rep-03) |
| [CLI-09](cli.md#cli-09) | Define one versioned command result envelope | [CLI-01](cli.md#cli-01) · [DATA-03a](data.md#data-03a) |
| [CLI-09a](cli.md#cli-09a) | Check command parity and argument failures | [CLI-03a](cli.md#cli-03a) · [CLI-05](cli.md#cli-05) · [CLI-06](cli.md#cli-06) · [CLI-07](cli.md#cli-07) · [CLI-07a](cli.md#cli-07a) · [CLI-08](cli.md#cli-08) · [CLI-09](cli.md#cli-09) |
| [CLI-10](cli.md#cli-10) | Lock run and comparison exit semantics | [REP-02a](rep.md#rep-02a) |

## CLI-01

**Expose the installed build and offline catalog**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-01](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-04](env.md#env-04)<br>
**Direct handoff** [CLI-09](cli.md#cli-09)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Capture the current help, version and list output with network unavailable.

**Design rule.** Preserve existing invocations and version identification. Provide a documented detailed inventory without requiring a worker.

**Work to deliver**

1. Expose build target, revision and supported schema versions.
2. Include profile revision, pinned commit, level, expected coverage, checks, tools, CPU, memory, tasks and deadlines.
3. Keep output stable across repeated invocations.

**Acceptance cases**

- Help and version work without an account or network.
- The catalog lists all eligible revisions with units and explicit unknowns.
- Archived list invocations remain valid.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Provide golden help output and a representative detailed inventory compared with the catalog manifest.

**Rollback and recheck.** Restore legacy output with the detailed view disabled. Confirm existing list consumers still parse the original format.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-02

**Add a read-only readiness command**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-02](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-03](env.md#env-03) · [ENV-03a](env.md#env-03a) · [ENV-04a](env.md#env-04a) · [RUN-02](run.md#run-02)<br>
**Direct handoff** [CLI-08](cli.md#cli-08) · [CI-04](ci.md#ci-04)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Select a profile with an absent tool, a constrained host and an unsupported platform in separate fixtures.

**Design rule.** Readiness combines tool, capacity and isolation observations without launching a harness or modifying system policy.

**Work to deliver**

1. Connect the documented command to the shared probes.
2. Report required, detected and effective values plus remaining downloads.
3. Distinguish ready, blocked and unsupported with actionable diagnostics.

**Acceptance cases**

- A prepared host reports ready.
- A missing cache reports the named item and performs no acquisition.
- An incompatible platform reports unsupported.
- All three cases leave the harness call count at zero.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Share the three readiness transcripts and before-and-after cache inventories.

**Rollback and recheck.** Withdraw the readiness command from help if inaccurate. Keep runtime admission checks mandatory.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-03

**Validate destinations before creating any attempt**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-03](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-03a](map.md#map-03a)<br>
**Direct handoff** [CLI-03a](cli.md#cli-03a)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/poc/poc.go`](../../verifier/poc/poc.go)

**Baseline.** Use temporary source, output and scratch paths to exercise common-parent, existing-output and overlapping-directory cases.

**Design rule.** Output must be new and outside the source and per-attempt temporary directories. A shared parent is allowed.

**Work to deliver**

1. Resolve and validate path relationships before workload launch.
2. Reserve output exclusively.
3. Keep catalog and local fixture inputs distinct and reject conflicting input representations.

**Acceptance cases**

- New sibling output and scratch locations are accepted.
- Output in a source or attempt directory is refused.
- Two callers cannot overwrite one destination.
- A malformed local request starts no work.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Attach the path matrix and unchanged digest of a pre-existing sentinel file.

**Rollback and recheck.** Restore the previous command parser and disable creation for ambiguous paths. Confirm existing output files remain unchanged.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-03a

**Make interrupted run reservations recoverable**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-03](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-03](cli.md#cli-03) · [RUN-04a](run.md#run-04a)<br>
**Direct handoff** [CLI-09a](cli.md#cli-09a)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go)

**Baseline.** Request two synthetic runs of the same profile within a single clock second using different destinations.

**Design rule.** Automatic IDs remain unique under concurrency. Each reserved attempt is discoverable before the workload starts.

**Work to deliver**

1. Generate bounded collision-resistant IDs compatible with existing validation.
2. Retain supported explicit IDs with collision checks.
3. Surface the reserved path and incomplete state on interruption.

**Acceptance cases**

- Concurrent requests yield distinct default IDs.
- An explicit collision leaves the earlier reservation untouched.
- Cancellation after reservation reports the attempt path and no false completion.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Provide concurrent ID samples and a transcript mapping the interruption to its retained attempt.

**Rollback and recheck.** Pause affected reservations and retain existing IDs. Resume only after duplicate creation and interrupted paths pass regression tests.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-04

**Separate signature verification from research verdicts**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-04](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-02a](data.md#data-02a) · [TRUST-03a](trust.md#trust-03a)<br>
**Direct handoff** [CLI-05](cli.md#cli-05) · [CLI-08](cli.md#cli-08)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/scripts/verify_seal.py`](../../verifier/scripts/verify_seal.py)

**Baseline.** Verify the archived FAILED bundle using the reference public key and compare the original verdict with command status.

**Design rule.** File integrity, signer trust, evidence consistency, profile recognition and recorded outcome must remain separate.

**Work to deliver**

1. Require exactly one trust mode.
2. Show recognized and unfamiliar profiles without silently claiming approval.
3. Label self-contained integrity checks and unavailable verification levels accurately.

**Acceptance cases**

- An authentic FAILED result exits 0 with FAILED visible.
- A refused bundle exits 2.
- Missing or contradictory trust flags are rejected.
- Integrity-only never claims an authenticated publisher.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Provide a trust-mode and exit-code matrix with a redacted unfamiliar-profile example.

**Rollback and recheck.** Restore the earlier human renderer and retain strict flag checks. Verify the known-negative reference bundle again.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-05

**Make ledger check mode deterministic and read-only**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-05](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-04](cli.md#cli-04) · [LED-02](led.md#led-02)<br>
**Direct handoff** [CLI-09a](cli.md#cli-09a) · [CI-05](ci.md#ci-05)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go)

**Baseline.** Compare two independently generated ledgers. Remove one generated file and compare diagnostics when both files differ.

**Design rule.** Check mode never writes the target and uses a defined first-failure order.

**Work to deliver**

1. Use stable output ordering and path-specific errors.
2. Separate input refusal from a mismatch of derived files.
3. Test check mode on a read-only directory and a missing destination.

**Acceptance cases**

- Identical files return 0.
- Missing or changed output returns 1 with a stable first path.
- Invalid inputs return 2.
- File bytes and timestamps remain unchanged in check mode.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify ./ledger`.

**Review evidence.** Supply the two file checksums, return codes and read-only directory metadata comparison.

**Rollback and recheck.** Retain read-only validation and restore the previous renderer. Confirm both historical file hashes.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-06

**Expose scan coverage and exit status**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-06](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-05](map.md#map-05)<br>
**Direct handoff** [CLI-09a](cli.md#cli-09a)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/scan/scan.go`](../../verifier/scan/scan.go) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Run the scan command on small clean, informational, review-required and unreadable fixtures.

**Design rule.** Counts and diagnostics must expose both review-required and informational findings with matching locations.

**Work to deliver**

1. Report path, line, class and reason for each category.
2. Show examined and excluded counts.
3. Map fixture outcomes to documented process statuses.

**Acceptance cases**

- Clean and informational-only scans return 0.
- A finding requiring review returns 1 with the exact line.
- An unreadable input returns 2 with no clean summary.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify ./scan`.

**Review evidence.** Hand off fixture text, expected findings and shell status for each case.

**Rollback and recheck.** Restore legacy display and keep review-required exits unchanged. Confirm clean and unreadable cases still differ.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-07

**Prevent accidental key replacement or disclosure**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-07](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-01](scope.md#scope-01)<br>
**Direct handoff** [CLI-09a](cli.md#cli-09a)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/seal/seal.go`](../../verifier/seal/seal.go) · [`verifier/seal/seal_test.go`](../../verifier/seal/seal_test.go)

**Baseline.** Use disposable paths with an existing public output, existing private output and a failing second write.

**Design rule.** Generation never overwrites existing files and never prints private material on any path.

**Work to deliver**

1. Reserve destinations exclusively and enforce private permissions.
2. Handle partial writes without deleting pre-existing files.
3. Expose only safe public identity and paths in diagnostics.

**Acceptance cases**

- Fresh generation creates a usable disposable key pair.
- Either existing output or a path collision fails without replacement.
- Captured logs contain no secret bytes.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Share permission checks, redacted logs and sentinel digest comparisons without including any keys.

**Rollback and recheck.** Disable generation on inconsistent storage and preserve pre-existing files. Verify existing public evidence offline.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-07a

**Report readiness separately for enabled service capabilities**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-07](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [OPS-04](ops.md#ops-04)<br>
**Direct handoff** [CLI-09a](cli.md#cli-09a)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Compare service startup for a read-only snapshot, an unavailable worker and a simulated settlement provider.

**Design rule.** Service readiness is scoped to declared capabilities. An unavailable dependency must not advertise a working feature.

**Work to deliver**

1. Validate the full configuration and requested mode.
2. Check required dependencies before reporting each capability ready.
3. Keep read-only startup independent of execution keys, worker and payment facilities.

**Acceptance cases**

- Invalid configuration returns a precise refusal.
- Verified read-only data remains available without worker dependencies.
- A failed simulated dependency prevents readiness for the affected operation.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Provide startup and readiness reports for each configuration with disabled operations listed.

**Rollback and recheck.** Restore the last approved read-only configuration and verify that every compute method is unavailable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-08

**Expose preparation and comparison results separately**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-08](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-02](cli.md#cli-02) · [CLI-04](cli.md#cli-04) · [CLI-10](cli.md#cli-10) · [REP-03](rep.md#rep-03)<br>
**Direct handoff** [CLI-09a](cli.md#cli-09a)

**Inspect** [`ledger/reproduce.sh`](../../ledger/reproduce.sh) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Compare an archived INCOMPLETE entry with itself and observe that agreement returns zero.

**Design rule.** A comparison status cannot stand in for a run verdict. Existing bundles must be comparable offline.

**Work to deliver**

1. Document preparation, repetition and comparison entry points.
2. Verify both inputs before claiming trusted agreement.
3. Return execution, verification, comparability and agreement separately with stable input and report paths.
4. Replace the empty limit fallback in ledger/reproduce.sh with explicit refusal if the required enforcement is unavailable.

**Acceptance cases**

- Matching negative outcomes show agreement without promotion.
- Different comparable results return 1.
- Invalid or incompatible input returns 2 with distinct reasons.
- A self-comparison adds no execution.
- With an unavailable enforcer stub the wrapper exits 2 with an actionable reason, zero workload starts and no comparison.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Share shell and structured reports for agreement, disagreement, incompatibility and invalid input.

**Rollback and recheck.** Withdraw the combined wrapper if it obscures outcomes. Confirm direct offline verification and comparison remain usable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-09

**Define one versioned command result envelope**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-09](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-01](cli.md#cli-01) · [DATA-03a](data.md#data-03a)<br>
**Direct handoff** [CLI-09a](cli.md#cli-09a) · [API-02](api.md#api-02)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/schemas`](../../verifier/schemas) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Capture current command output for successful execution, rejected flags and a synthetic interruption.

**Design rule.** Machine mode emits exactly one versioned JSON object to stdout. Diagnostics and progress use stderr.

**Work to deliver**

1. Define typed operation, build, assigned ID, outcome, reason codes, retry guidance, artifacts, warnings and exit status.
2. Render both views from one outcome.
3. Document unknown and absent values and the supported flag syntax.

**Acceptance cases**

- The schema accepts successful, rejected and interrupted examples.
- Each stdout stream parses as exactly one object without ANSI controls.
- The reported exit code equals the process status.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Provide the schema, three golden command transcripts and stream separation assertions.

**Rollback and recheck.** Disable the new output flag while preserving existing human invocations. Confirm existing CLI tests remain green.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-09a

**Check command parity and argument failures**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-09](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-03a](cli.md#cli-03a) · [CLI-05](cli.md#cli-05) · [CLI-06](cli.md#cli-06) · [CLI-07](cli.md#cli-07) · [CLI-07a](cli.md#cli-07a) · [CLI-08](cli.md#cli-08) · [CLI-09](cli.md#cli-09)<br>
**Direct handoff** [SCOPE-01a](scope.md#scope-01a) · [SCOPE-05a](scope.md#scope-05a) · [DIST-01a](dist.md#dist-01a)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`ledger/reproduce.sh`](../../ledger/reproduce.sh) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Enumerate documented flags against parser behavior for every supported command and output mode.

**Design rule.** An option error must have the same meaning in human and machine modes with no unintended action.

**Work to deliver**

1. Add a subprocess matrix for valid, missing, duplicate and unsupported options.
2. Compare normalized outcomes across both renderers.
3. Test interrupted operations and early failures before run allocation.

**Acceptance cases**

- Duplicate and missing values exit 2 with specific reasons.
- A rejected request has no invented run or verdict.
- All documented examples match their observed output.
- Shutdown produces one final machine result.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Hand off the command-by-mode matrix and the failing-argument regression corpus.

**Rollback and recheck.** Restore the prior argument parser and keep ambiguous invocations refused. Recheck backward-compatible shell examples.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)

## CLI-10

**Lock run and comparison exit semantics**

**Owner** CLI engineer<br>
**Independent review** Shell integration tester<br>
**Contract** [CLI-10](../../README.md#command-line) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REP-02a](rep.md#rep-02a)<br>
**Direct handoff** [CLI-08](cli.md#cli-08)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/cmd/argus-verify/main_test.go`](../../verifier/cmd/argus-verify/main_test.go) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Exercise exitCode and finish with constructed assessments, uncertain audits and a pre-execution refusal.

**Design rule.** Process status is operation-specific. Evaluate explicit positive and negative verdicts before residual audit uncertainty.

**Work to deliver**

1. Centralize the run and local fixture exit mapping.
2. Represent pre-assessment errors without a fabricated verdict.
3. Document independent command statuses for run, verification and comparison.

**Acceptance cases**

- Both positive verdicts return 0.
- FAILED and OVERCLAIMED return 1.
- Residual UNCERTAIN returns 4.
- Ordinary incomplete, missing prerequisites and refusals return 2.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./cmd/argus-verify`.

**Review evidence.** Provide a truth table of input assessment, audit state, observed process status and displayed outcome.

**Rollback and recheck.** Revert changed status handling and verify the historical shell contract against the fixed fixture table.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Command line](#command-line--agent-tasks)
