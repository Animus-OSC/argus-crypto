# Acceptance record · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#acceptance-record)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [ACC-00](acc.md#acc-00) | Define the evidence index and validate status transitions | [CI-10](ci.md#ci-10) |
| [ACC-01](acc.md#acc-01) | Reader verifies the kit without an account | [CI-09](ci.md#ci-09) |
| [ACC-02](acc.md#acc-02) | Researcher traces a claim and compares two attempts | [CI-09](ci.md#ci-09) |
| [ACC-03](acc.md#acc-03) | Contributor submits an independently signed observation | [CI-09](ci.md#ci-09) |
| [ACC-04](acc.md#acc-04) | Maintainer restores a verified snapshot | [CI-09](ci.md#ci-09) |
| [ACC-05](acc.md#acc-05) | Integrator compares the same result across clients | [CI-09](ci.md#ci-09) |
| [ACC-06](acc.md#acc-06) | Operator rehearses overload and recovery | [CI-09](ci.md#ci-09) |
| [ACC-07](acc.md#acc-07) | Decide candidate eligibility from independent evidence | [CI-10b](ci.md#ci-10b) · [ACC-01](acc.md#acc-01) · [ACC-02](acc.md#acc-02) · [ACC-03](acc.md#acc-03) · [ACC-04](acc.md#acc-04) · [ACC-05](acc.md#acc-05) · [ACC-06](acc.md#acc-06) |
| [ACC-08](acc.md#acc-08) | Confirm the published release from a clean account-free host | [DIST-01e](dist.md#dist-01e) |

## ACC-00

**Define the evidence index and validate status transitions**

**Owner** Acceptance coordinator<br>
**Independent review** Independent release reviewer<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-10](ci.md#ci-10)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`README.md`](../../README.md) · [`docs/CRYPTO-VERIFIER-SPEC.md`](../../docs/CRYPTO-VERIFIER-SPEC.md) · [`.github/workflows`](../../.github/workflows)

**Baseline.** Extract the 92 stable IDs from the target specification and import one complete, one incomplete and one stale report.

**Design rule.** Every assertion must resolve to the tested build, bytes and environment. An acceptance result cannot overwrite a historical verdict.

**Work to deliver**

1. Define a versioned record for requirements, task evidence and all six user demonstrations.
2. Implement checks for duplicate, missing or foreign IDs, unresolvable evidence, reviewer identity, timestamps, applicability and candidate identity.
3. Generate readable and machine views of the same index with a separate change history.

**Acceptance cases**

- An untouched negative research result can support a passing preservation test.
- Missing reports, omitted tasks, silent skips or a disabled feature still in discovery cannot count as accepted.
- Changing one candidate digest invalidates affected rows and requires a new decision.

**Regression check.** Validate a complete sample matrix, remove one row, then change one archive identity. Neither altered index may pass.

**Review evidence.** Schema, fixture index and reconciliation report, including an intentionally refused index.

**Rollback and recheck.** Restore the last valid index version, retain refused inputs privately and replay reconciliation.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)

## ACC-01

**Reader verifies the kit without an account**

**Owner** Independent reader<br>
**Independent review** Documentation reviewer<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-09](ci.md#ci-09)<br>
**Direct handoff** [ACC-07](acc.md#acc-07)

**Inspect** [`README.md`](../../README.md) · [`verifier/scripts/verify_seal.py`](../../verifier/scripts/verify_seal.py) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Give an independent reader only the staged download page and a separate way to confirm the publisher identity.

**Design rule.** An offline check must keep publisher, bundle signer and research verdict distinct.

**Work to deliver**

1. Have the reader verify archive provenance, disconnect and verify an intact reference bundle with the intended key.
2. Capture the explanation of an incomplete result and repeat with a damaged disposable copy and an untrusted key.

**Acceptance cases**

- The intact bundle is accepted offline and the reader locates its unsupported claim.
- The changed file fails integrity and the other key cannot obtain the same trust decision.

**Regression check.** Run the documented Python verification command from the unpacked kit, with no repository or compiler on the host.

**Review evidence.** Reader transcript, tested OS and interpreter, identities, archive digests and refused outputs.

**Rollback and recheck.** Quarantine the bad kit, correct guidance or packaging and repeat with a clean reader environment.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)

## ACC-02

**Researcher traces a claim and compares two attempts**

**Owner** Reproduction operator<br>
**Independent review** Evidence reviewer<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-09](ci.md#ci-09)<br>
**Direct handoff** [ACC-07](acc.md#acc-07)

> **Condition** Resource gate. Verify the approved procedure and budget with the worker owner.

**Inspect** [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/catalog`](../../verifier/catalog) · [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py)

**Baseline.** Select a reviewed eligible procedure with documented inputs, a headline and a constrained observation.

**Design rule.** A constrained attempt stays visible even when a capable worker later succeeds.

**Work to deliver**

1. Trace the headline to the recorded source, mapping and exact check evidence.
2. Use the prepared candidate on an approved isolated worker within budget, preserve both attempts and compare them offline.
3. Explain every omitted observation and each material difference in context.

**Acceptance cases**

- A comparable case reports agreement independently of the underlying verdict.
- Missing resources retain the actual limits and absent checks. A changed procedure is flagged as incomparable.

**Regression check.** Replay the documented comparison from the two saved records offline and compare exit status with the original report.

**Review evidence.** Researcher trace, report digests, recorded resource limits and reproducible offline comparison.

**Rollback and recheck.** Remove only temporary staging views, preserve all evidence and repeat the demonstration with corrected inputs.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)

## ACC-03

**Contributor submits an independently signed observation**

**Owner** Contribution tester<br>
**Independent review** Witness maintainer<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-09](ci.md#ci-09)<br>
**Direct handoff** [ACC-07](acc.md#acc-07)

**Inspect** [`witnesses/README.md`](../../witnesses/README.md) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/ledger`](../../verifier/ledger)

**Baseline.** Use a consented external record and a separately labeled synthetic disagreement in the candidate index.

**Design rule.** Independent evidence needs an identifiable independent operator. A generated example cannot establish independence.

**Work to deliver**

1. Review the external record as inert files with a human reviewer and document consent and attribution.
2. Retrieve the original, the comparison and any correction through the anonymous candidate view.
3. Exercise the disagreement and rejection path without posting a fictional public submission.

**Acceptance cases**

- Both valid records and the reason for disagreement remain discoverable after review.
- A duplicate cannot count twice and an invalid submission cannot change the index.

**Regression check.** Resolve both sides of the reviewed comparison as an anonymous reader and compare the identifiers to the original submission.

**Review evidence.** Submission receipt, independent reviewer decision, durable references and an annotated disagreement fixture.

**Rollback and recheck.** Withdraw a faulty listing with a linked correction, restore the previous index and verify both original identifiers.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)

## ACC-04

**Maintainer restores a verified snapshot**

**Owner** Ledger maintainer<br>
**Independent review** Recovery reviewer<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-09](ci.md#ci-09)<br>
**Direct handoff** [ACC-07](acc.md#acc-07)

**Inspect** [`ledger/ledger.json`](../../ledger/ledger.json) · [`ledger/LEDGER.md`](../../ledger/LEDGER.md) · [`verifier/ledger`](../../verifier/ledger)

**Baseline.** Start with the original catalog and both published SHA-256 expectations in a disposable publication directory.

**Design rule.** Readers must see one complete verified snapshot across updates and failed switches.

**Work to deliver**

1. Rebuild both historical files with the archived renderer and compare bytes.
2. Stage and verify a fresh view, try an invalid candidate and interrupt a switch.
3. Recover the previous state, validate links and compare what concurrent readers received.

**Acceptance cases**

- Historical digests match and both valid versions can be retrieved by immutable identity.
- Rejected or interrupted publication leaves a complete prior version and an actionable diagnostic.

**Regression check.** From the historical snapshot, run `sha256sum ledger/ledger.json ledger/LEDGER.md` and compare against both fixed README values.

**Review evidence.** Both digest pairs, switch journal, reader traces and recovery transcript.

**Rollback and recheck.** Point the staging reader at the previous verified manifest, confirm both digests and preserve the failed candidate separately.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)

## ACC-05

**Integrator compares the same result across clients**

**Owner** Integration tester<br>
**Independent review** Independent client maintainer<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-09](ci.md#ci-09)<br>
**Direct handoff** [ACC-07](acc.md#acc-07)

**Inspect** [`verifier/gateway`](../../verifier/gateway) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Provide an independent client with staged interface documentation, trusted public information and a fixed snapshot ID.

**Design rule.** Capabilities are negotiated per mode and both transports return one stored artifact identity.

**Work to deliver**

1. Use HTTP and a supported MCP client to inspect, fetch and locally verify the same stored result.
2. Compare claim limits and digest after decoding and test refusal of an unavailable operation.
3. Recover the existing result after a simulated dropped response.

**Acceptance cases**

- The independently checked result has identical bytes and trust information on both transports.
- A disabled tool is absent from discovery. An ineligible profile remains visible with a reason. Neither direct request starts work or incurs a charge.

**Regression check.** Repeat the same profile lookup and artifact retrieval with both documented clients in read-only mode.

**Review evidence.** Sanitized exchange transcripts, client versions and matching offline verification receipts.

**Rollback and recheck.** Restore the prior client contract and verify that old retrieval links still resolve against the known snapshot.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)

## ACC-06

**Operator rehearses overload and recovery**

**Owner** Operations tester<br>
**Independent review** Service reliability reviewer<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-09](ci.md#ci-09)<br>
**Direct handoff** [ACC-07](acc.md#acc-07)

**Inspect** [`verifier/deploy`](../../verifier/deploy) · [`verifier/gateway`](../../verifier/gateway) · [`verifier/sandbox`](../../verifier/sandbox)

**Baseline.** Start a disposable supported deployment with synthetic jobs, throwaway identities and the simulated provider only.

**Design rule.** Process restart, lost replies and rotation must preserve existing evidence, caller isolation and order identity.

**Work to deliver**

1. Fill the declared queue, record refusal behavior and recover after interrupting an in-flight order.
2. Reconcile a lost response, retrieve the original artifact and rotate a test identity.
3. Restore the backup and compare health, retention and resource counters with the declared limits.

**Acceptance cases**

- One simulated settlement and a single retrievable result survive restart. The previous result can still be checked.
- Overload starts no excess work, an unauthorized request discloses nothing and uncertain state prevents a second settlement.

**Regression check.** Reconcile admitted jobs, issued receipts, simulated settlements and recovered digests by order ID after a second restart.

**Review evidence.** Sanitized resource series, service logs, order history, delivery digest, rotation and restore records.

**Rollback and recheck.** Drain the test queue, restore the prior configuration and verify read-only service and simulated balances.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)

## ACC-07

**Decide candidate eligibility from independent evidence**

**Owner** Release coordinator<br>
**Independent review** Independent release approver<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-10b](ci.md#ci-10b) · [ACC-01](acc.md#acc-01) · [ACC-02](acc.md#acc-02) · [ACC-03](acc.md#acc-03) · [ACC-04](acc.md#acc-04) · [ACC-05](acc.md#acc-05) · [ACC-06](acc.md#acc-06)<br>
**Direct handoff** [DIST-01e](dist.md#dist-01e)

> **Condition** Independent approval. A positive decision alone cannot publish files.

**Inspect** [`README.md`](../../README.md) · [`.github/workflows`](../../.github/workflows)

**Baseline.** Load the frozen candidate manifest, signed-off job inventory and all requirement and demonstration records.

**Design rule.** Every applicable assertion must pass on the same candidate. Authorization to distribute is a separate decision.

**Work to deliver**

1. Reconcile every engineering task and all six demonstrations against the 92 requirements on staged bytes.
2. Require an independent reviewer for each result, verified access to evidence and documented disabled behavior for any optional exclusion.
3. Issue a dated go or hold decision identifying the exact proposed public files and pending publication checks.

**Acceptance cases**

- A complete candidate can be proposed for approval with publication checks explicitly outstanding.
- One stale digest, hidden failure, missing independent run or absent hosted job yields a hold with affected IDs.

**Regression check.** Replay the full acceptance decision after removing one hosted run. The expected result is a hold.

**Review evidence.** Reviewed pre-publication matrix, digest list, decision and named owners for any blocking conditions.

**Rollback and recheck.** Invalidate the decision after a changed input, retain the prior record and require affected checks again.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)

## ACC-08

**Confirm the published release from a clean account-free host**

**Owner** Independent release tester<br>
**Independent review** Release approver<br>
**Contract** [Acceptance record](../../README.md#acceptance-record) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DIST-01e](dist.md#dist-01e)<br>
**Direct handoff** Final acceptance record

> **Condition** Publication gate. Use only the approved release channel for the final evidence index.

**Inspect** [`README.md`](../../README.md) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/scripts/verify_seal.py`](../../verifier/scripts/verify_seal.py)

**Baseline.** Use only the actual public release page, an independent trust reference and a fresh reader environment.

**Design rule.** The final acceptance record binds every applicable requirement to the public bytes and keeps the historical ledger unchanged.

**Work to deliver**

1. Resolve the published tag and every archive, verify the manifest and compare downloaded digests to the reviewed candidate.
2. Repeat the documented quick start offline and validate access to all public evidence, including the external comparison.
3. Have a second reviewer reconcile all 92 rows and six demonstrations, publish the detached final index through an authorized channel and verify its public read-back.

**Acceptance cases**

- Every public identity resolves and every applicable acceptance row has verified evidence on the released build.
- A missing public object, stale status, unsigned substitution or broken recovery link prevents final acceptance.

**Regression check.** Fetch each file again from its public URL on another clean host and check against the accepted manifest.

**Review evidence.** Independently reviewed final index, dated public retrieval report, matched digests and supported installation transcript.

**Rollback and recheck.** Mark the release affected, retain the signed evidence, direct readers to the last verified release and require a corrected version and fresh acceptance.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Acceptance record](#acceptance-record--agent-tasks)
