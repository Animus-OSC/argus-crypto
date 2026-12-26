# Profiles and sources · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#profiles-and-sources)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [MAP-01](map.md#map-01) | Give every profile an immutable revision | [REF-01](ref.md#ref-01) |
| [MAP-01a](map.md#map-01a) | Bind a build to its complete catalog | [MAP-01](map.md#map-01) |
| [MAP-02](map.md#map-02) | Make pin updates explicit and non-destructive | [MAP-01](map.md#map-01) |
| [MAP-02a](map.md#map-02a) | Record a reviewable map revision | [REF-02](ref.md#ref-02) · [MAP-01a](map.md#map-01a) · [MAP-02](map.md#map-02) |
| [MAP-03](map.md#map-03) | Validate catalog identities and evidence references | [MAP-01](map.md#map-01) |
| [MAP-03a](map.md#map-03a) | Enforce the reviewed profile boundary at every entry point | [SCOPE-04](scope.md#scope-04) · [MAP-03](map.md#map-03) |
| [MAP-04](map.md#map-04) | Account for every input in the source manifest | [SCOPE-01](scope.md#scope-01) · [MAP-01](map.md#map-01) |
| [MAP-04a](map.md#map-04a) | Keep operational Git failures distinct from mismatches | [MAP-04](map.md#map-04) |
| [MAP-05](map.md#map-05) | Publish scan coverage and review every suppression | [MAP-03](map.md#map-03) |
| [MAP-06](map.md#map-06) | Qualify runner extensions against the pinned core | [MAP-01a](map.md#map-01a) · [MAP-03](map.md#map-03) |

## MAP-01

**Give every profile an immutable revision**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-01](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01](ref.md#ref-01)<br>
**Direct handoff** [MAP-01a](map.md#map-01a) · [MAP-02](map.md#map-02) · [MAP-03](map.md#map-03) · [MAP-04](map.md#map-04) · [ENV-02](env.md#env-02)

**Inspect** [`verifier/catalog/catalog.go`](../../verifier/catalog/catalog.go) · [`verifier/catalog/catalog_test.go`](../../verifier/catalog/catalog_test.go)

**Baseline.** Compare two byte-distinct copies with the same profile ID and observe what Known reports.

**Design rule.** The exact stored bytes identify a revision. A stable public ID names its lineage.

**Work to deliver**

1. Expose existing digest calculation in catalog metadata.
2. Record the commit, trees, level, checks, scripts, claims, rules and resource declarations.
3. Retain raw profile bytes for verification.

**Acceptance cases**

- An unchanged checkout gives the same revision.
- A whitespace-only change yields a different revision under the same ID.
- All 22 archived profiles remain recognizable with their original catalog.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Hand off a before-and-after identity table and a byte-comparison test.

**Rollback and recheck.** Revert metadata exposure and confirm archived profile bytes still match the original fixture.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-01a

**Bind a build to its complete catalog**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-01](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-01](map.md#map-01)<br>
**Direct handoff** [REF-03](ref.md#ref-03) · [MAP-02a](map.md#map-02a) · [MAP-06](map.md#map-06) · [ENV-04](env.md#env-04) · [LED-01](led.md#led-01) · [DIST-01](dist.md#dist-01)

**Inspect** [`verifier/catalog`](../../verifier/catalog) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go)

**Baseline.** Enumerate embedded profiles and scripts in two different filesystem orders.

**Design rule.** One deterministic, versioned manifest identifies the exact profiles and scripts in each binary.

**Work to deliver**

1. Sort identities by stable ID and path.
2. Resolve reviewed script versions and digests.
3. Embed and expose the manifest identity outside closed historical records.

**Acceptance cases**

- Two clean builds yield the same catalog digest.
- A changed script with a stale pin blocks packaging.
- A revised input with a reviewed pin changes the build inventory.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Supply two matching manifest outputs and the single-item change diff.

**Rollback and recheck.** Restore the preceding binary and matching catalog as a pair. Verify the reported inventory.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-02

**Make pin updates explicit and non-destructive**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-02](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-01](map.md#map-01)<br>
**Direct handoff** [MAP-02a](map.md#map-02a)

**Inspect** [`verifier/scripts/pin_profiles.py`](../../verifier/scripts/pin_profiles.py) · [`verifier/catalog/catalog_test.go`](../../verifier/catalog/catalog_test.go) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Prepare disposable profiles A and B with stale pins and request a check for A only.

**Design rule.** Selection, preview and write have distinct behavior. No invocation silently repins unrelated profiles.

**Work to deliver**

1. Resolve selected IDs before computing edits.
2. Show exact changed fields with source revision.
3. Require explicit bulk selection for a catalog-wide write and document migration.

**Acceptance cases**

- Check-only identifies stale A and leaves both files unchanged.
- An explicit update changes only A.
- An ambiguous quote or unknown ID leaves the selection intact.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Provide the command transcript and file digests before check, rejection and update.

**Rollback and recheck.** Restore the prior pinning utility and the prior profile set. Confirm no published evidence was touched.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-02a

**Record a reviewable map revision**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-02](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-02](ref.md#ref-02) · [MAP-01a](map.md#map-01a) · [MAP-02](map.md#map-02)<br>
**Direct handoff** [CLAIM-01](claim.md#claim-01)

**Inspect** [`verifier/catalog`](../../verifier/catalog) · [`verifier/scripts/pin_profiles.py`](../../verifier/scripts/pin_profiles.py) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Change one synthetic quote, its headline flag and its evidence while keeping the same stable ID.

**Design rule.** A review must identify the exact old and new revisions and survive later catalog updates.

**Work to deliver**

1. Produce a field diff for quotes, line numbers, support, exclusions, evidence, runner and limits.
2. Capture author, reviewer, assistance and rationale in a versioned review record.
3. Link the record to both profile revisions.

**Acceptance cases**

- Each changed field appears in the review.
- An unreviewed procedure change cannot enter a published catalog.
- The old assessment remains addressable.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Provide a synthetic revision pair, review record and a rejected stale approval.

**Rollback and recheck.** Withdraw the candidate mapping, restore the last approved manifest and verify the historical review link.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-03

**Validate catalog identities and evidence references**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-03](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-01](map.md#map-01)<br>
**Direct handoff** [MAP-03a](map.md#map-03a) · [MAP-05](map.md#map-05) · [MAP-06](map.md#map-06)

**Inspect** [`verifier/catalog/catalog.go`](../../verifier/catalog/catalog.go) · [`verifier/catalog/catalog_test.go`](../../verifier/catalog/catalog_test.go) · [`verifier/schemas/crypto-profile-v1.schema.json`](../../verifier/schemas/crypto-profile-v1.schema.json)

**Baseline.** Build a table of invalid synthetic profiles with duplicate IDs, empty stages and references to missing checks.

**Design rule.** Validation must fail before reservation or execution. Preserve the closed v1 format.

**Work to deliver**

1. Validate unique stage and claim names and normalized IDs.
2. Check runner options, scripts, pins, quote coordinates and mandatory evidence or explicit gaps.
3. Report the offending profile and field.

**Acceptance cases**

- Every archived profile still decodes.
- An ambiguous ID, missing script, stale hash or unknown check fails validation.
- An empty check set never reaches a runner.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Share the invalid-input table and expected field diagnostics with the schema reviewer.

**Rollback and recheck.** Keep invalid revisions unpublished. Revert validator changes and verify the last accepted catalog.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-03a

**Enforce the reviewed profile boundary at every entry point**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-03](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-04](scope.md#scope-04) · [MAP-03](map.md#map-03)<br>
**Direct handoff** [CLI-03](cli.md#cli-03) · [CLAIM-01](claim.md#claim-01) · [API-03a](api.md#api-03a)

**Inspect** [`verifier/catalog/catalog.go`](../../verifier/catalog/catalog.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go)

**Baseline.** Compare the CLI and gateway handling of an unknown ID and an unexpected field in a catalog request.

**Design rule.** A caller selects approved metadata. Only operator-controlled configuration can provide local runtime locations.

**Work to deliver**

1. Use a shared catalog resolver.
2. Reject additional command, source, path or environment fields on catalog requests.
3. Verify quote text and tree identity before starting the harness.

**Acceptance cases**

- Approved input reaches the synthetic runner exactly once.
- A missing quote or changed tree leaves the harness count at zero.
- A rejected request creates no billable work.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Provide a resolver test matrix with executor and payment call counters.

**Rollback and recheck.** Remove affected profiles from live eligibility and verify read-only catalog access still works.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-04

**Account for every input in the source manifest**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-04](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-01](scope.md#scope-01) · [MAP-01](map.md#map-01)<br>
**Direct handoff** [MAP-04a](map.md#map-04a) · [ENV-03](env.md#env-03) · [RUN-01](run.md#run-01)

**Inspect** [`verifier/source/source.go`](../../verifier/source/source.go) · [`verifier/source/source_test.go`](../../verifier/source/source_test.go) · [`verifier/scripts/fetch_source.py`](../../verifier/scripts/fetch_source.py) · [`verifier/runner/run.go`](../../verifier/runner/run.go)

**Baseline.** Use a tiny pinned repository where the main document references one file outside its folder.

**Design rule.** Prepared inputs and verified inputs must cover the same declared dependency set.

**Work to deliver**

1. Enumerate required trees, linked files and dependency manifests.
2. Resolve the pinned commit and check file bytes and working state.
3. Record a stable inventory before either overlay or copy execution.

**Acceptance cases**

- Clean copy and overlay inputs have matching manifests.
- A changed linked dependency or undeclared file blocks execution.
- A missing required tree identifies its path.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Attach the synthetic repository manifest, declared references and both execution-mode comparisons.

**Rollback and recheck.** Restore the prior source selection and invalidate derived caches. Recheck the archived manifests offline.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-04a

**Keep operational Git failures distinct from mismatches**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-04](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-04](map.md#map-04)<br>
**Direct handoff** [RUN-05](run.md#run-05)

**Inspect** [`verifier/source/source.go`](../../verifier/source/source.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/source/source_test.go`](../../verifier/source/source_test.go)

**Baseline.** Compare an actual wrong commit with a mocked Git failure and an unavailable isolated process.

**Design rule.** A mismatch requires a completed comparison. A failed attempt to inspect a file must retain the originating error.

**Work to deliver**

1. Classify source operations and wrap their typed causes.
2. Retain bounded diagnostics for Git, permissions, storage and isolation failures.
3. Propagate the first cause into the new run summary.

**Acceptance cases**

- Wrong commit reports a mismatch.
- An unreadable object reports acquisition failure and the affected operation.
- Subsequent skipped work cannot replace the first cause.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Hand off paired summaries for wrong input and failed inspection.

**Rollback and recheck.** Restore the previous display adapter while retaining raw diagnostics. Block unclassified attempts from publication.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-05

**Publish scan coverage and review every suppression**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-05](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-03](map.md#map-03)<br>
**Direct handoff** [CLI-06](cli.md#cli-06) · [CLAIM-02a](claim.md#claim-02a)

**Inspect** [`verifier/scan/scan.go`](../../verifier/scan/scan.go) · [`verifier/scan/blank.go`](../../verifier/scan/blank.go) · [`verifier/scan/scan_test.go`](../../verifier/scan/scan_test.go) · [`verifier/gap/gap.go`](../../verifier/gap/gap.go) · [`verifier/gap/gap_test.go`](../../verifier/gap/gap_test.go)

**Baseline.** Scan a mixed-language fixture containing code, lookalikes in comments, an ignored folder and an unsupported extension.

**Design rule.** Coverage accounts for examined, excluded, unsupported and unreadable inputs. A suppression matches an exact scope and count.

**Work to deliver**

1. Record scanner version, language and coverage categories.
2. Validate rule prefix, class, expected occurrences and rationale.
3. Propagate unmatched findings and stale rules into assessment.

**Acceptance cases**

- Comments and strings remain inert with original line offsets.
- A genuine skipped check is listed.
- Changed counts, unexplained findings and incomplete reads prevent an unqualified verdict.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./scan ./catalog`.

**Review evidence.** Provide a line-numbered fixture and a before-and-after suppression report.

**Rollback and recheck.** Restore the earlier rule set and keep newly unexplained files flagged until reviewed.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)

## MAP-06

**Qualify runner extensions against the pinned core**

**Owner** Catalog maintainer<br>
**Independent review** Evidence reviewer<br>
**Contract** [MAP-06](../../README.md#profiles-and-sources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-01a](map.md#map-01a) · [MAP-03](map.md#map-03)<br>
**Direct handoff** [RUN-06](run.md#run-06) · [CLAIM-02](claim.md#claim-02)

**Inspect** [`verifier/go.mod`](../../verifier/go.mod) · [`verifier/go.sum`](../../verifier/go.sum) · [`verifier/catalog/catalog_test.go`](../../verifier/catalog/catalog_test.go) · [`verifier/harness/harness_test.go`](../../verifier/harness/harness_test.go) · [`verifier/receipt`](../../verifier/receipt) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** List supported runner kinds, reviewed scripts and receipt operations against the current pinned Argus core.

**Design rule.** Every newly advertised extension must have versioned fixtures and a defined core compatibility boundary.

**Work to deliver**

1. Maintain an explicit runner and receipt capability matrix.
2. Require reviewed parser and script changes with golden synthetic outputs.
3. Compare audit finalization and receipt decoding before and after any proposed core update.

**Acceptance cases**

- Known pass, fail, skip and malformed outputs yield their expected states for each registered kind.
- An unknown kind is refused.
- An unexplained change in a historical result blocks the core update.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./source`.

**Review evidence.** Supply the capability matrix, pinned module checksums and reviewed result diff.

**Rollback and recheck.** Restore both dependency files and the approved extension registry. Verify archived receipts with the retained build.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Profiles and sources](#profiles-and-sources--agent-tasks)
