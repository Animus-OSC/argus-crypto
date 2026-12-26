# Release scope · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#release-scope)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [SCOPE-01](scope.md#scope-01) | Define the offline operating boundary | None |
| [SCOPE-01a](scope.md#scope-01a) | Prove local use without a service | [CLI-09a](cli.md#cli-09a) |
| [SCOPE-02](scope.md#scope-02) | Separate build, reader and worker support | None |
| [SCOPE-03](scope.md#scope-03) | Specify read-only access and public navigation | None |
| [SCOPE-04](scope.md#scope-04) | Define the service capability matrix | None |
| [SCOPE-05](scope.md#scope-05) | Define the language of evidence | [REF-01](ref.md#ref-01) |
| [SCOPE-05a](scope.md#scope-05a) | Check the same limitations across user surfaces | [SCOPE-05](scope.md#scope-05) · [CLI-09a](cli.md#cli-09a) · [CLAIM-05](claim.md#claim-05) · [LED-03](led.md#led-03) · [API-02a](api.md#api-02a) |

## SCOPE-01

**Define the offline operating boundary**

**Owner** Product engineer<br>
**Independent review** Integration QA<br>
**Contract** [SCOPE-01](../../README.md#release-scope) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [CLI-07](cli.md#cli-07) · [MAP-04](map.md#map-04) · [ENV-01](env.md#env-01)

**Inspect** [`README.md`](../../README.md) · [`verifier/README.md`](../../verifier/README.md) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Inventory every command on an empty host and on a prepared host without credentials.

**Design rule.** Separate acquisition, local verification, execution, comparison and paid calls by capability.

**Work to deliver**

1. Document files read, binaries required, writes, network and account needs for each operation.
2. Specify how a prepared installation reports an absent input without downloading it.

**Acceptance cases**

- A reader can find the complete offline path with no wallet or service configuration.
- Removing one prerequisite identifies it and leaves the workspace unchanged.

**Regression check.** From the repository root, run `python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*` on the reference snapshot.

**Review evidence.** A capability table plus a clean-room transcript with the missing input case.

**Rollback and recheck.** Restore the earlier support table and replay both offline examples.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release scope](#release-scope--agent-tasks)

## SCOPE-01a

**Prove local use without a service**

**Owner** Product engineer<br>
**Independent review** Integration QA<br>
**Contract** [SCOPE-01](../../README.md#release-scope) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-09a](cli.md#cli-09a)<br>
**Direct handoff** [DIST-02](dist.md#dist-02)

**Inspect** [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/scripts`](../../verifier/scripts) · [`verifier/cmd/argus-verify`](../../verifier/cmd/argus-verify)

**Baseline.** Start from the prepared kit, with empty account settings and a test log of connection attempts.

**Design rule.** Network denial is an observation to test, never a reason to skip verification.

**Work to deliver**

1. Automate list, offline verification, regeneration, one approved local fixture and comparison.
2. Record each exit, read, write and attempted connection separately.

**Acceptance cases**

- The entire prepared flow works with zero external requests.
- A missing dependency blocks only the operations requiring it.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./ledger`.

**Review evidence.** A network-free transcript and output digests tied to the kit.

**Rollback and recheck.** Revert the harness and repeat offline inventory and ledger verification.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release scope](#release-scope--agent-tasks)

## SCOPE-02

**Separate build, reader and worker support**

**Owner** Product engineer<br>
**Independent review** Integration QA<br>
**Contract** [SCOPE-02](../../README.md#release-scope) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [ENV-01](env.md#env-01) · [ENV-04](env.md#env-04) · [RUN-01](run.md#run-01) · [CI-01](ci.md#ci-01) · [DIST-01](dist.md#dist-01)

**Inspect** [`verifier/go.mod`](../../verifier/go.mod) · [`verifier/toolchains.json`](../../verifier/toolchains.json) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md) · [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml)

**Baseline.** Compare the documented Go baseline with the pinned CI build and worker features.

**Design rule.** A successful script invocation proves support only for that interpreter and operation.

**Work to deliver**

1. Define a support row per OS image, architecture, interpreter, compiler and isolation policy.
2. Capture observed versions, passive versus execution support and explicit unsupported cases.

**Acceptance cases**

- Linux x86-64 has distinct reader, builder and worker entries.
- A Python-only host cannot inherit executor support from successful signature verification.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./ledger`.

**Review evidence.** Versioned platform matrix with reproducible inventory commands and pass criteria.

**Rollback and recheck.** Restore the last measured matrix and retract untested claims.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release scope](#release-scope--agent-tasks)

## SCOPE-03

**Specify read-only access and public navigation**

**Owner** Product engineer<br>
**Independent review** Integration QA<br>
**Contract** [SCOPE-03](../../README.md#release-scope) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [API-01](api.md#api-01) · [OPS-01](ops.md#ops-01) · [DIST-03](dist.md#dist-03)

**Inspect** [`ledger/LEDGER.md`](../../ledger/LEDGER.md) · [`witnesses/README.md`](../../witnesses/README.md) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go)

**Baseline.** Trace a note from the public summary to the source, bundle and witness guidance without a login.

**Design rule.** Public data has an immutable version and is usable without compute privileges.

**Work to deliver**

1. Define the public fields, stable links and downloadable snapshot contract.
2. Describe empty history, stale data, withdrawn evidence and a correction route.

**Acceptance cases**

- A newcomer can reach the evidence and private reporting channel with no account.
- A missing worker cannot make the retained snapshot unreadable.

**Regression check.** From the repository root, run `python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*` on the reference snapshot.

**Review evidence.** Anonymous journey trace with a keyless static fixture and expected error views.

**Rollback and recheck.** Restore links to the previous verified snapshot and check its manifest.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release scope](#release-scope--agent-tasks)

## SCOPE-04

**Define the service capability matrix**

**Owner** Product engineer<br>
**Independent review** Integration QA<br>
**Contract** [SCOPE-04](../../README.md#release-scope) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [MAP-03a](map.md#map-03a) · [API-01](api.md#api-01) · [PAY-01](pay.md#pay-01) · [OPS-06](ops.md#ops-06)

**Inspect** [`verifier/deploy/gateway.json`](../../verifier/deploy/gateway.json) · [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Compare example configuration, catalog entries and mode descriptions with tool discovery.

**Design rule.** Read-only, local free, simulation and paid capabilities must be independently declared.

**Work to deliver**

1. List each mode, eligible requests, caller authority, resource envelope, external effects and recovery duties.
2. Document disabled behavior and segregate optional live claims.

**Acceptance cases**

- A dry run discloses simulation, with public program submissions disabled.
- A real-money configuration missing required settings refuses admission, with no fallback.

**Regression check.** Compare the documented mode matrix against discovery and startup behavior with all production settings absent.

**Review evidence.** Reviewed feature matrix with explicit default and optional modes.

**Rollback and recheck.** Restore simulation-only defaults and verify the public catalog exposes no disabled operations.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release scope](#release-scope--agent-tasks)

## SCOPE-05

**Define the language of evidence**

**Owner** Product engineer<br>
**Independent review** Integration QA<br>
**Contract** [SCOPE-05](../../README.md#release-scope) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01](ref.md#ref-01)<br>
**Direct handoff** [SCOPE-05a](scope.md#scope-05a)

**Inspect** [`README.md`](../../README.md) · [`verifier/README.md`](../../verifier/README.md) · [`docs/CRYPTO-VERIFIER-SPEC.md`](../../docs/CRYPTO-VERIFIER-SPEC.md)

**Baseline.** Read a valid signed failure, an incomplete pass and one disclosed limit as a new user.

**Design rule.** File validity, evidence, method, operator independence and human review require separate labels.

**Work to deliver**

1. Define a shared vocabulary with a short result explanation and disclosure of human or model assistance.
2. Identify which claims each view can make on the basis of available evidence.
3. Exclude claims of security certification, note authorship and complete equivalence between formal statements and prose.

**Acceptance cases**

- A failed research check still has a valid signature label.
- A recount does not appear as a fresh measurement and a single run never claims independence.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./ledger`.

**Review evidence.** Approved sample output for all six verdicts with the evidence categories annotated.

**Rollback and recheck.** Restore the previous wording and retain limitations in every supported view.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release scope](#release-scope--agent-tasks)

## SCOPE-05a

**Check the same limitations across user surfaces**

**Owner** Product engineer<br>
**Independent review** Integration QA<br>
**Contract** [SCOPE-05](../../README.md#release-scope) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-05](scope.md#scope-05) · [CLI-09a](cli.md#cli-09a) · [CLAIM-05](claim.md#claim-05) · [LED-03](led.md#led-03) · [API-02a](api.md#api-02a)<br>
**Direct handoff** [DIST-02](dist.md#dist-02)

**Inspect** [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go)

**Baseline.** Render a sealed case through terminal, machine output, download and both service transports.

**Design rule.** Every view must preserve the same claim identity and material limitations.

**Work to deliver**

1. Add a parity fixture and per-view expectations for trust, method, issuer, audit, gaps and witnesses.
2. Compare semantic fields after transport decoding.

**Acceptance cases**

- The same exception and review status appear in all representations.
- Omitting one limitation from a single view fails the parity test.
- Each view explicitly limits conclusions on security, authorship and formalization. Removing any one limit fails that view.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./ledger`.

**Review evidence.** Cross-view comparison with a deliberately incomplete rendering rejected.

**Rollback and recheck.** Revert the view adapter and confirm the signed bytes stay unchanged.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release scope](#release-scope--agent-tasks)
