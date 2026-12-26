# Release files · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#release-files)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [DIST-01](dist.md#dist-01) | Bind release metadata to the source and version | [SCOPE-02](scope.md#scope-02) · [MAP-01a](map.md#map-01a) |
| [DIST-01a](dist.md#dist-01a) | Package a native binary and reproducible build recipe | [CLI-09a](cli.md#cli-09a) · [CLAIM-05](claim.md#claim-05) · [CI-01a](ci.md#ci-01a) · [DIST-01](dist.md#dist-01) |
| [DIST-01b](dist.md#dist-01b) | Assemble the offline verification and research kits | [REF-03](ref.md#ref-03) · [LED-02a](led.md#led-02a) · [LED-04a](led.md#led-04a) · [LED-05](led.md#led-05) · [REP-05a](rep.md#rep-05a) · [DIST-01](dist.md#dist-01) |
| [DIST-01c](dist.md#dist-01c) | Assemble the operator kit and release notes | [API-05a](api.md#api-05a) · [OPS-03b](ops.md#ops-03b) · [OPS-04a](ops.md#ops-04a) · [OPS-05a](ops.md#ops-05a) · [OPS-06a](ops.md#ops-06a) · [DIST-01](dist.md#dist-01) |
| [DIST-01d](dist.md#dist-01d) | Freeze and authenticate the candidate files | [CI-02a](ci.md#ci-02a) · [CI-03a](ci.md#ci-03a) · [CI-04](ci.md#ci-04) · [CI-05a](ci.md#ci-05a) · [CI-06](ci.md#ci-06) · [CI-07](ci.md#ci-07) · [CI-08](ci.md#ci-08) · [CI-08a](ci.md#ci-08a) · [CI-11a](ci.md#ci-11a) · [DIST-01a](dist.md#dist-01a) · [DIST-01b](dist.md#dist-01b) · [DIST-01c](dist.md#dist-01c) · [DIST-02](dist.md#dist-02) · [ACC-00](acc.md#acc-00) |
| [DIST-01e](dist.md#dist-01e) | Publish only the approved immutable candidate | [ACC-07](acc.md#acc-07) |
| [DIST-02](dist.md#dist-02) | Make every public entry point usable | [SCOPE-01a](scope.md#scope-01a) · [SCOPE-05a](scope.md#scope-05a) · [LED-04a](led.md#led-04a) · [DIST-03](dist.md#dist-03) |
| [DIST-03](dist.md#dist-03) | Prepare four contribution paths | [SCOPE-03](scope.md#scope-03) |

## DIST-01

**Bind release metadata to the source and version**

**Owner** Release engineer<br>
**Independent review** Distribution reviewer<br>
**Contract** [DIST-01](../../README.md#release-files) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-02](scope.md#scope-02) · [MAP-01a](map.md#map-01a)<br>
**Direct handoff** [DIST-01a](dist.md#dist-01a) · [DIST-01b](dist.md#dist-01b) · [DIST-01c](dist.md#dist-01c)

**Inspect** [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/schemas`](../../verifier/schemas)

**Baseline.** Read the current producer version and compare it with an intentionally different tag fixture.

**Design rule.** The candidate uses one source SHA, version and catalog identity across all deliverables.

**Work to deliver**

1. Define immutable package names, version consistency checks, candidate manifest and compatibility rules.
2. Make a mismatched tag, schema list or build identity prevent promotion.

**Acceptance cases**

- A consistent dry-run package set passes identity checks.
- A version collision refuses replacement of an existing artifact.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./seal ./ledger`.

**Review evidence.** Draft manifest, artifact naming examples and mismatch results.

**Rollback and recheck.** Discard the draft reference, preserve published tags and recheck historical identity.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release files](#release-files--agent-tasks)

## DIST-01a

**Package a native binary and reproducible build recipe**

**Owner** Release engineer<br>
**Independent review** Distribution reviewer<br>
**Contract** [DIST-01](../../README.md#release-files) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-09a](cli.md#cli-09a) · [CLAIM-05](claim.md#claim-05) · [CI-01a](ci.md#ci-01a) · [DIST-01](dist.md#dist-01)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`verifier/go.mod`](../../verifier/go.mod) · [`verifier/go.sum`](../../verifier/go.sum) · [`LICENSE`](../../LICENSE) · [`NOTICE`](../../NOTICE) · [`verifier/cmd/argus-verify`](../../verifier/cmd/argus-verify)

**Baseline.** Build the same revision in two clean supported environments, separately tracking cache provenance.

**Design rule.** Separate binary reproducibility from archive ordering, ownership and timestamps.

**Work to deliver**

1. Package Linux x86-64 CLI, license, notices, tested example, build commands, target, locks and software bill of materials.
2. Compare binary and archive digests and account for any differences before acceptance.
3. Include a source archive bound to the proposed tag, exact compiler version, build flags, dependency inventory and builder identity.

**Acceptance cases**

- Both installations report identical source and catalog identities.
- Missing notices, an undocumented byte change or an unpinned dependency fail the package check.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./seal ./ledger`.

**Review evidence.** Both build logs, SBOM, archive inventory and byte comparison.

**Rollback and recheck.** Withdraw candidate packages only and verify the previous archive remains retrievable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release files](#release-files--agent-tasks)

## DIST-01b

**Assemble the offline verification and research kits**

**Owner** Release engineer<br>
**Independent review** Distribution reviewer<br>
**Contract** [DIST-01](../../README.md#release-files) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-03](ref.md#ref-03) · [LED-02a](led.md#led-02a) · [LED-04a](led.md#led-04a) · [LED-05](led.md#led-05) · [REP-05a](rep.md#rep-05a) · [DIST-01](dist.md#dist-01)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/scripts/verify_seal.py`](../../verifier/scripts/verify_seal.py) · [`verifier/schemas`](../../verifier/schemas) · [`witnesses`](../../witnesses)

**Baseline.** Try to verify a reference result with only the proposed release contents.

**Design rule.** The offline kit carries its verification dependencies and the research data references a single coherent snapshot.

**Work to deliver**

1. Include public key material, verifier, compatibility table, local and core schemas, accepted and refused fixtures.
2. Package catalog, profiles, scripts, ledger, bundles, witness index and policy with declared optional inputs.

**Acceptance cases**

- A clean reader verifies the full archived inventory and follows a claim offline.
- An absent schema or changed referenced bundle prevents packaging.

**Regression check.** From the repository root, run `python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*` on the reference snapshot.

**Review evidence.** Kit manifest, offline read transcript and expected rejected fixture.

**Rollback and recheck.** Select the previous verification kit and compare its retained ledger against the historical hashes.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release files](#release-files--agent-tasks)

## DIST-01c

**Assemble the operator kit and release notes**

**Owner** Release engineer<br>
**Independent review** Distribution reviewer<br>
**Contract** [DIST-01](../../README.md#release-files) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-05a](api.md#api-05a) · [OPS-03b](ops.md#ops-03b) · [OPS-04a](ops.md#ops-04a) · [OPS-05a](ops.md#ops-05a) · [OPS-06a](ops.md#ops-06a) · [DIST-01](dist.md#dist-01)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`verifier/deploy`](../../verifier/deploy) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py) · [`docs/CRYPTO-VERIFIER-SPEC.md`](../../docs/CRYPTO-VERIFIER-SPEC.md)

**Baseline.** Inventory what a clean operator host needs for the supported deployment options.

**Design rule.** Ship only demonstrated features and spell out simulation, retention, limits and unsupported modes.

**Work to deliver**

1. Collect sanitized configuration, recovery guide, tested client, observability setup, interface schemas and compatibility notes.
2. Write precise changes, known limitations, support boundary, upgrade, rollback and deprecation notes.

**Acceptance cases**

- Operators can validate the example locally and identify every disabled capability.
- No credentials, private order data, misleading mainnet claim or untested support badge appear.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./seal ./ledger`.

**Review evidence.** Clean-install checklist, scanned archive inventory and reviewed notes.

**Rollback and recheck.** Withdraw the operator kit without invalidating the standalone verifier and revert documentation pointers.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release files](#release-files--agent-tasks)

## DIST-01d

**Freeze and authenticate the candidate files**

**Owner** Release engineer<br>
**Independent review** Authorized signer<br>
**Contract** [DIST-01](../../README.md#release-files) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CI-02a](ci.md#ci-02a) · [CI-03a](ci.md#ci-03a) · [CI-04](ci.md#ci-04) · [CI-05a](ci.md#ci-05a) · [CI-06](ci.md#ci-06) · [CI-07](ci.md#ci-07) · [CI-08](ci.md#ci-08) · [CI-08a](ci.md#ci-08a) · [CI-11a](ci.md#ci-11a) · [DIST-01a](dist.md#dist-01a) · [DIST-01b](dist.md#dist-01b) · [DIST-01c](dist.md#dist-01c) · [DIST-02](dist.md#dist-02) · [ACC-00](acc.md#acc-00)<br>
**Direct handoff** [CI-09](ci.md#ci-09)

> **Condition** Protected signing. Verify with disposable identities in rehearsal and obtain a separate protected signing record for the release.

**Inspect** [`.github/workflows`](../../.github/workflows) · [`LICENSE`](../../LICENSE) · [`NOTICE`](../../NOTICE)

**Baseline.** Inspect all candidate archive names, content digests, producer commit and builder identities.

**Design rule.** The signed checksum list covers immutable payloads. Keep detached signatures and later evidence outside their own digest inputs.

**Work to deliver**

1. Create the complete checksum manifest and provenance record on the approved build.
2. Exercise test signing locally and obtain authorized release signing separately from the protected publisher.
3. Provide an independent way to confirm the publisher fingerprint and document verification for each available attestation.
4. Build from a clean integrated commit after all source edits, regenerate every package on that commit and reconcile all earlier packaging trials against the final files.

**Acceptance cases**

- An independent reader verifies every archive against the approved identity.
- A substituted file, omitted package or self-referential manifest blocks promotion.

**Regression check.** Verify the signed manifest against a separately confirmed fingerprint on a second host and recompute all listed digests.

**Review evidence.** Protected signing record, authenticated manifest and independently verified digest list, without secrets.

**Rollback and recheck.** Reject the entire changed set and require a freshly identified candidate and verification after any byte change.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release files](#release-files--agent-tasks)

## DIST-01e

**Publish only the approved immutable candidate**

**Owner** Authorized publisher<br>
**Independent review** Release auditor<br>
**Contract** [DIST-01](../../README.md#release-files) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ACC-07](acc.md#acc-07)<br>
**Direct handoff** [ACC-08](acc.md#acc-08)

> **Condition** Publication gate. Require separate, explicit release authorization for these exact bytes before any public write.

**Inspect** [`.github/workflows`](../../.github/workflows) · [`README.md`](../../README.md) · [`LICENSE`](../../LICENSE) · [`NOTICE`](../../NOTICE)

**Baseline.** Compare the approved release identity, target commit, manifest and detached provenance with a private release preview.

**Design rule.** Only an authorized publisher can expose these bytes. Never rebuild during promotion or move a published tag.

**Work to deliver**

1. Rehearse promotion against a disposable destination and check collisions and interrupted uploads.
2. Obtain explicit publisher authorization for the exact tag, commit, manifest and destination.
3. Promote the verified files, release notes and candidate evidence links and record their public identities.

**Acceptance cases**

- Public retrieval yields exactly the authenticated archives and the tag identifies the accepted source.
- No permission, reused tag, incomplete upload or mismatched digest prevents promotion and any success claim.
- The GitHub Release has draft=false and prerelease=false, and the source archive resolves to the approved commit.

**Regression check.** Verify tag resolution, release visibility, download names and digests from an unauthenticated session.

**Review evidence.** Protected approval reference, tag resolution, immutable public URLs and read-back digests without credentials.

**Rollback and recheck.** Suspend the affected distribution under the incident procedure, restore the prior verified entry point and publish a linked correction without rewriting history.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release files](#release-files--agent-tasks)

## DIST-02

**Make every public entry point usable**

**Owner** Release engineer<br>
**Independent review** Distribution reviewer<br>
**Contract** [DIST-02](../../README.md#release-files) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-01a](scope.md#scope-01a) · [SCOPE-05a](scope.md#scope-05a) · [LED-04a](led.md#led-04a) · [DIST-03](dist.md#dist-03)<br>
**Direct handoff** [DIST-01d](dist.md#dist-01d)

**Inspect** [`README.md`](../../README.md) · [`verifier/README.md`](../../verifier/README.md) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Follow every navigation link from the public landing page and try the quick start in its declared working directory.

**Design rule.** Preserve the project identity, credits and evidence scope. Distinguish current functions from target requirements.

**Work to deliver**

1. Update links, installation, support policy, honest badges and three separate journeys for checking, rebuilding and rerunning.
2. Validate anchors, downloads and commands offline or against a staged release index.

**Acceptance cases**

- A first-time reader locates each guide and understands the expected verdict.
- A dangling link, missing working directory or exaggerated badge fails the check.

**Regression check.** From the repository root with the selected verifier on PATH, run `argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check`.

**Review evidence.** Link inventory, tested examples and staged landing-page review.

**Rollback and recheck.** Restore the earlier working links and verify the banner, release history and attribution.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release files](#release-files--agent-tasks)

## DIST-03

**Prepare four contribution paths**

**Owner** Release engineer<br>
**Independent review** Distribution reviewer<br>
**Contract** [DIST-03](../../README.md#release-files) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-03](scope.md#scope-03)<br>
**Direct handoff** [DIST-02](dist.md#dist-02)

**Inspect** [`witnesses/README.md`](../../witnesses/README.md) · [`.github`](../../.github) · [`README.md`](../../README.md)

**Baseline.** Compare contribution guidance with the actual information needed to review a safe submission.

**Design rule.** Public templates collect minimum context and route sensitive reports privately.

**Work to deliver**

1. Add templates for external runs, map corrections, reproducibility reports and profile changes.
2. Define evidence review, attribution, license, consent, omissions, private contact and appeal handling.

**Acceptance cases**

- A synthetic contributor can submit each type with clear expected and observed results.
- Private material is flagged for removal before publication, with a private channel offered.

**Regression check.** Have an independent reviewer classify a public correction and a private report using the templates.

**Review evidence.** Four completed fictional examples plus a reviewer checklist and verified private reporting link.

**Rollback and recheck.** Withdraw faulty templates and restore the working organization contribution and private reporting links.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Release files](#release-files--agent-tasks)
