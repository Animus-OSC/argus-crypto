# Bundles and formats · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#bundles-and-formats)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [DATA-01](data.md#data-01) | Specify the bundle inventory by outcome | [REF-01](ref.md#ref-01) |
| [DATA-02](data.md#data-02) | Derive the same documents from fresh and archived inputs | [CLAIM-03](claim.md#claim-03) · [DATA-01](data.md#data-01) |
| [DATA-02a](data.md#data-02a) | Preserve precise verification failure categories | [DATA-02](data.md#data-02) · [DATA-03](data.md#data-03) |
| [DATA-03](data.md#data-03) | Register the versioned document formats | None |
| [DATA-03a](data.md#data-03a) | Specify extension contracts outside closed v1 documents | [DATA-03](data.md#data-03) |
| [DATA-04](data.md#data-04) | Make format upgrades reversible | [REF-01a](ref.md#ref-01a) · [DATA-03a](data.md#data-03a) · [DATA-05a](data.md#data-05a) |
| [DATA-05](data.md#data-05) | Resolve schema inputs in a standalone checkout | [DATA-03](data.md#data-03) |
| [DATA-05a](data.md#data-05a) | Pin the complete schema regression corpus | [REF-01](ref.md#ref-01) · [DATA-05](data.md#data-05) |
| [DATA-06](data.md#data-06) | Enforce consistent archive and inventory limits | [DATA-01](data.md#data-01) |
| [DATA-06a](data.md#data-06a) | Verify archive transport and atomic extraction | [DATA-02](data.md#data-02) · [DATA-06](data.md#data-06) |

## DATA-01

**Specify the bundle inventory by outcome**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-01](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01](ref.md#ref-01)<br>
**Direct handoff** [DATA-02](data.md#data-02) · [DATA-06](data.md#data-06)

**Inspect** [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go) · [`docs/CRYPTO-VERIFIER-SPEC.md`](../../docs/CRYPTO-VERIFIER-SPEC.md)

**Baseline.** Diff the file lists of a completed run, a diagnostic profile and blocked 000013.

**Design rule.** Presence depends on runner, execution state and format. A control receipt cannot represent workload completion.

**Work to deliver**

1. Define required, conditional and forbidden files per outcome.
2. Connect the writer and reader to the same inventory rules.
3. Document which evidence belongs to a repeat, recount and unfinished attempt.

**Acceptance cases**

- Validate all archived inventories offline.
- An absent required execution record or unexpected repeat file is reported.
- A blocked harness cannot acquire a synthetic workload receipt.

**Regression check.** From the repository root, run `python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*` on the reference snapshot.

**Review evidence.** File matrix plus fixture-based acceptance and refusal results.

**Rollback and recheck.** Reinstate the prior inventory reader for its declared version and rerun all 22 checks.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-02

**Derive the same documents from fresh and archived inputs**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-02](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLAIM-03](claim.md#claim-03) · [DATA-01](data.md#data-01)<br>
**Direct handoff** [DATA-02a](data.md#data-02a) · [DATA-06a](data.md#data-06a) · [TRUST-01](trust.md#trust-01)

**Inspect** [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go)

**Baseline.** Compare Execute, Assess and Verify on the same benign stored observations. Capture any dependency on current host state.

**Design rule.** One deterministic derivation computes the plan, results, audit, conditional receipt and verdict from recorded inputs.

**Work to deliver**

1. Route both paths through the same versioned derivation.
2. Compare exact required bytes and required absences.
3. Bind run, profile, commit and verdict to the corresponding statement.

**Acceptance cases**

- Two offline derivations produce identical files despite a new working directory, clock and locale.
- A test-signed fixture with a contradictory derived summary is rejected.
- A genuine negative result remains verifiable.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Per-document digest pairs for historical and synthetic fixtures, with failing field references.

**Rollback and recheck.** Restore the previous derivation version and retain all original evidence for replay.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-02a

**Preserve precise verification failure categories**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-02](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-02](data.md#data-02) · [DATA-03](data.md#data-03)<br>
**Direct handoff** [CLI-04](cli.md#cli-04) · [LED-02](led.md#led-02) · [REP-02](rep.md#rep-02)

**Inspect** [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/seal/seal.go`](../../verifier/seal/seal.go) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go)

**Baseline.** Capture current diagnostics for a missing file, unexpected file, changed digest, wrong schema and unknown catalog revision.

**Design rule.** Return structured reason codes with the failing path or field. Distinguish valid but unrecognized profiles from rejected evidence.

**Work to deliver**

1. Wrap inventory, decoding, derivation and catalog errors at their source.
2. Expose safe diagnostics through the CLI adapter.
3. Keep verification status separate from the workload verdict.

**Acceptance cases**

- Table-test each category with one isolated input change.
- A valid unknown profile is flagged and excluded from official publication.
- A valid FAILED result verifies successfully.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Diagnostic matrix with codes, exit values and sanitized messages.

**Rollback and recheck.** Revert the diagnostic adapter without relaxing existing rejection behavior. Rerun the refusal matrix.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-03

**Register the versioned document formats**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-03](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [DATA-02a](data.md#data-02a) · [DATA-03a](data.md#data-03a) · [DATA-05](data.md#data-05) · [API-01](api.md#api-01)

**Inspect** [`verifier/schemas`](../../verifier/schemas) · [`verifier/go.mod`](../../verifier/go.mod) · [`verifier/go.sum`](../../verifier/go.sum) · [`verifier/scripts/check_schemas.py`](../../verifier/scripts/check_schemas.py)

**Baseline.** Inventory the six local schemas and the audit plan, audit result and control receipt schemas from the pinned Argus module.

**Design rule.** Each document type resolves to exactly one versioned schema, digest, source revision and tested example.

**Work to deliver**

1. Build a registry of the local and pinned core schema files.
2. Describe ordering, required fields, lengths, limits and nullability.
3. Associate each bundle filename and request type with its validator.

**Acceptance cases**

- Resolve all nine reference document types offline after preparation.
- Reject duplicate schema IDs and missing files.
- A control receipt validates only under the core contract, a workload receipt under its own.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Registry, dependency revision and one accepted and rejected example per format.

**Rollback and recheck.** Restore the prior registry and verified dependency pins. Recheck the known document examples.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-03a

**Specify extension contracts outside closed v1 documents**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-03](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-03](data.md#data-03)<br>
**Direct handoff** [CLI-09](cli.md#cli-09) · [DATA-04](data.md#data-04) · [TRUST-03](trust.md#trust-03) · [REP-01](rep.md#rep-01)

**Inspect** [`verifier/schemas`](../../verifier/schemas) · [`docs`](../../docs)

**Baseline.** Compare new metadata needs with the closed v1 properties and identify incompatible additions.

**Design rule.** Use separately versioned contracts for new objects with explicit links to original digests.

**Work to deliver**

1. Publish schemas for snapshots, comparisons, witness indexes, trust records, CLI output, gateway results and order states.
2. Define omitted versus null fields and terminal states.
3. Give each contract a minimal example, rejection example and consumer test.

**Acceptance cases**

- Validate every example under the registered schema version.
- Unknown versions, missing source bindings and extra v1 fields fail.
- Round-trip supported documents without dropping meaningful values.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Format-to-consumer table and compatibility test output covering every extension.

**Rollback and recheck.** Withdraw unsupported version advertisements and keep the last supported readers available.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-04

**Make format upgrades reversible**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-04](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01a](ref.md#ref-01a) · [DATA-03a](data.md#data-03a) · [DATA-05a](data.md#data-05a)<br>
**Direct handoff** [CI-05](ci.md#ci-05)

**Inspect** [`verifier/schemas`](../../verifier/schemas) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/ledger`](../../verifier/ledger) · [`docs`](../../docs)

**Baseline.** Load an archived v1 specimen, a supported extension and an unrecognized future version through each relevant reader.

**Design rule.** Dispatch on a recognized version before interpreting its fields. Conversion creates a new artifact retaining the original digest.

**Work to deliver**

1. Publish producer and reader compatibility pairs.
2. Record converter identity, source hash, output hash and data loss when conversion is offered.
3. Keep the unconverted source and refuse unsupported migrations.

**Acceptance cases**

- Old readers can still open original examples.
- New readers identify unsupported versions explicitly.
- After rollback, byte comparisons on the v1 fixture remain exact.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Compatibility matrix, refusal sample and reversible conversion exercise or documented no-conversion policy.

**Rollback and recheck.** Disable the new reader or converter, select the archived documents and verify both historical ledger hashes.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-05

**Resolve schema inputs in a standalone checkout**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-05](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-03](data.md#data-03)<br>
**Direct handoff** [DATA-05a](data.md#data-05a)

**Inspect** [`verifier/scripts/check_schemas.py`](../../verifier/scripts/check_schemas.py) · [`verifier/go.mod`](../../verifier/go.mod) · [`verifier/go.sum`](../../verifier/go.sum) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Run the schema checker in an isolated clone without a sibling core checkout. Record the generic BLOCKED response.

**Design rule.** Locate pinned core material through verified preparation or an explicit verified path. Offline validation must never download packages.

**Work to deliver**

1. Replace the implicit repository-parent lookup with explicit resolution and pin checks.
2. Package the exact test dependency list and offline installation procedure.
3. Name the missing file, package or version in diagnostics.

**Acceptance cases**

- A prepared standalone checkout validates without network access.
- A wrong core revision, absent schema or mismatched Python package returns BLOCKED with the exact item.
- The caller's working directory does not change selection.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Clean-host transcript, core revision, resolved schema hashes and dependency version report.

**Rollback and recheck.** Restore the last verified preparation manifest and confirm mismatched inputs still block.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-05a

**Pin the complete schema regression corpus**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-05](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01](ref.md#ref-01) · [DATA-05](data.md#data-05)<br>
**Direct handoff** [DATA-04](data.md#data-04) · [TRUST-01](trust.md#trust-01) · [CI-01a](ci.md#ci-01a)

**Inspect** [`verifier/scripts/check_schemas.py`](../../verifier/scripts/check_schemas.py) · [`verifier/schemas`](../../verifier/schemas) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Run the schema checker with archived bundles, ledger and four request documents as inert JSON.

**Design rule.** Keep historical counts stable and report new cases under distinct groups. A missing specimen cannot lower the expected total.

**Work to deliver**

1. Record the nine reference type counts and unique invalid case identifiers.
2. Verify every expected document and rejection independently.
3. Separate blocked preparation from validation failure and emit machine-readable totals.

**Acceptance cases**

- Accept 180 reference documents and reject the original 507 invalid variants.
- A missing entire bundle, a removed request or a skipped rejection fails reconciliation.
- New fixtures change only extension counts.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Versioned corpus manifest, execution command and per-type totals with zero unexplained omissions.

**Rollback and recheck.** Revert corpus extensions and repeat the original 180 and 507 checks in isolation.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-06

**Enforce consistent archive and inventory limits**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-06](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-01](data.md#data-01)<br>
**Direct handoff** [DATA-06a](data.md#data-06a)

**Inspect** [`verifier/seal/seal.go`](../../verifier/seal/seal.go) · [`verifier/scripts/verify_seal.py`](../../verifier/scripts/verify_seal.py) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py)

**Baseline.** Compare writer, archive transport and offline reader policies on an empty package and small valid test archives.

**Design rule.** Honor v1 ceilings of 256 listed artifacts and 16 MiB each. Specify total bytes, compressed size, count and path limits separately.

**Work to deliver**

1. Declare byte units and whether metadata counts toward each limit.
2. Validate names, duplicate members, file types and decoded byte budgets before publication or extraction.
3. Reject unsupported JSON values and stored names consistently.

**Acceptance cases**

- Exercise just below, at and above each defined limit using bounded fixtures.
- Duplicate members, links, special files, ambiguous paths and malformed JSON are rejected.
- Every original v1 bundle stays readable.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Cross-reader limit table and test results including the exact first refusal reason.

**Rollback and recheck.** Disable incompatible archive import and keep the previously verified direct-directory path available.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)

## DATA-06a

**Verify archive transport and atomic extraction**

**Owner** Format maintainer<br>
**Independent review** Compatibility reviewer<br>
**Contract** [DATA-06](../../README.md#bundles-and-formats) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-02](data.md#data-02) · [DATA-06](data.md#data-06)<br>
**Direct handoff** [REP-04](rep.md#rep-04) · [CI-08a](ci.md#ci-08a)

**Inspect** [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Compare an archived bundle directory with its local pack and unpack round trip. Interrupt a second copy mid-stream.

**Design rule.** Extract inert files into a fresh temporary directory. Only verified complete inventory can become a visible result.

**Work to deliver**

1. Use bounded extraction and exact binary writes.
2. Recheck seal, inventory and derived evidence before promotion.
3. Clean failed temporary output without touching an existing destination.

**Acceptance cases**

- Round-trip empty streams, LF and CRLF fixture bytes unchanged.
- An interrupted archive or failed destination write leaves no accepted partial result.
- An existing output remains unchanged.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./jcs ./receipt ./seal`.

**Review evidence.** Archive and restored inventory digests, interrupted-transfer report and destination tree comparison.

**Rollback and recheck.** Stop promoting candidate archives, discard only incomplete temporary trees and reverify the previous destination.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Bundles and formats](#bundles-and-formats--agent-tasks)
