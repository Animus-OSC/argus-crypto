# Reference snapshot · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#reference-snapshot)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [REF-01](ref.md#ref-01) | Freeze the historical input inventory | None |
| [REF-01a](ref.md#ref-01a) | Rebuild historical ledgers across verifier upgrades | [REF-01](ref.md#ref-01) |
| [REF-02](ref.md#ref-02) | Reconcile the headline coverage denominator | [REF-01](ref.md#ref-01) |
| [REF-02a](ref.md#ref-02a) | Track the disposition of uncovered claims | [REF-02](ref.md#ref-02) |
| [REF-03](ref.md#ref-03) | Publish the profile compatibility table | [REF-01a](ref.md#ref-01a) · [REF-02a](ref.md#ref-02a) · [MAP-01a](map.md#map-01a) |

## REF-01

**Freeze the historical input inventory**

**Owner** Compatibility engineer<br>
**Independent review** Archive maintainer<br>
**Contract** [REF-01](../../README.md#reference-snapshot) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** No predecessor<br>
**Direct handoff** [SCOPE-05](scope.md#scope-05) · [REF-01a](ref.md#ref-01a) · [REF-02](ref.md#ref-02) · [MAP-01](map.md#map-01) · [DATA-01](data.md#data-01) · [DATA-05a](data.md#data-05a) · [TRUST-03](trust.md#trust-03)

**Inspect** [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Build a disposable inventory from commit 735a9f869e0b773137da7f6d38fdeea232d5dc0e. Compare both ledger hashes to the README.

**Design rule.** Reference inputs are read-only. Expected values live outside the bytes under test.

**Work to deliver**

1. Bind the archived public key, catalog, upstream commit and file list to the fixture ID.
2. Count seals, artifacts, controls, run receipts, checks, Git tree references and quote locations independently.
3. Record the two expected file digests in regression tests.

**Acceptance cases**

- Assert 22 seals, 464 artifacts, 44 controls and 21 run receipts, with the omission at 000013.
- Reconcile 91 tree references to 23 trees, 73 quotes and one limit against pinned source metadata.
- An incomplete disposable copy must fail with the missing path.

**Regression check.** From the repository root, run `python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*` on the reference snapshot.

**Review evidence.** Sorted inventory, reproducible counts and two independent digest comparisons.

**Rollback and recheck.** Remove the candidate inventory only and verify the historical tree remains clean.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Reference snapshot](#reference-snapshot--agent-tasks)

## REF-01a

**Rebuild historical ledgers across verifier upgrades**

**Owner** Compatibility engineer<br>
**Independent review** Archive maintainer<br>
**Contract** [REF-01](../../README.md#reference-snapshot) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01](ref.md#ref-01)<br>
**Direct handoff** [REF-03](ref.md#ref-03) · [DATA-04](data.md#data-04) · [LED-01](led.md#led-01)

**Inspect** [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go)

**Baseline.** Simulate a new reader version in TestPublishedLedger. Build currently takes tool identity from the running binary.

**Design rule.** Choose the authenticated historical producer, archived catalog and renderer as a unit. Track the checking build outside the rendered files.

**Work to deliver**

1. Resolve the fixture renderer from a versioned compatibility table.
2. Rebuild both views from the archived bundles into a new directory.
3. Report the first unsupported producer or mismatched output.

**Acceptance cases**

- Both rebuilt files match the published bytes under the new reader.
- A changed renderer version fails before publishing.
- Repeat with a different working directory and no network.

**Regression check.** From the repository root with the selected verifier on PATH, run `argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check`.

**Review evidence.** Producer versus reader versions, matching digest pair and clean directory diff.

**Rollback and recheck.** Restore the prior reader and renderer selection. Check the original outputs again.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Reference snapshot](#reference-snapshot--agent-tasks)

## REF-02

**Reconcile the headline coverage denominator**

**Owner** Compatibility engineer<br>
**Independent review** Archive maintainer<br>
**Contract** [REF-02](../../README.md#reference-snapshot) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01](ref.md#ref-01)<br>
**Direct handoff** [REF-02a](ref.md#ref-02a) · [MAP-02a](map.md#map-02a) · [LED-03](led.md#led-03)

**Inspect** [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go)

**Baseline.** Group archived headline claims by profile and claim ID. Compare their support types to actual assessment states.

**Design rule.** Report eligible claims, observed confirmations and total headlines independently. A profile outcome never substitutes for a claim count.

**Work to deliver**

1. Compute eligibility from each archived mapping.
2. Count distinct note IDs independently of runs.
3. Publish a machine-readable cross-tab outside the historical ledger.

**Acceptance cases**

- Reconcile 31 checked of 59 with 34 eligible, 24 record-only and one unformalized.
- Confirm 17 quick profiles include record-only evidence and three eligible gaps belong to 000013.
- Dropping one headline must fail the baseline assertion.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./ledger ./seal`.

**Review evidence.** Cross-tab with claim IDs and independent totals, including the two 000007 procedures.

**Rollback and recheck.** Revert the derived counter and verify the archived denominator still reads 59.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Reference snapshot](#reference-snapshot--agent-tasks)

## REF-02a

**Track the disposition of uncovered claims**

**Owner** Compatibility engineer<br>
**Independent review** Archive maintainer<br>
**Contract** [REF-02](../../README.md#reference-snapshot) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-02](ref.md#ref-02)<br>
**Direct handoff** [REF-03](ref.md#ref-03) · [LED-05](led.md#led-05)

**Inspect** [`verifier/ledger`](../../verifier/ledger) · [`docs`](../../docs)

**Baseline.** List the 27 NOT_CHECKED claims and one BEYOND_CHECKS headline from the fixture.

**Design rule.** Each gap remains traceable to its original profile revision, even if the new map renames or retires a claim.

**Work to deliver**

1. Record a reason, owner, review reference and remaining limitation or replacement evidence per gap.
2. Show additions, removals and changed support as a revision diff.
3. Require review for any denominator or method change.

**Acceptance cases**

- All 28 original gaps resolve to a disposition.
- An unexplained deletion and a record silently marked checked both fail.
- A documented replacement links back to the old evidence.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./ledger ./seal`.

**Review evidence.** Gap register and a reviewed before-and-after coverage report.

**Rollback and recheck.** Withdraw the candidate mapping revision and rebuild from the previous approved register.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Reference snapshot](#reference-snapshot--agent-tasks)

## REF-03

**Publish the profile compatibility table**

**Owner** Compatibility engineer<br>
**Independent review** Archive maintainer<br>
**Contract** [REF-03](../../README.md#reference-snapshot) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01a](ref.md#ref-01a) · [REF-02a](ref.md#ref-02a) · [MAP-01a](map.md#map-01a)<br>
**Direct handoff** [DIST-01b](dist.md#dist-01b)

**Inspect** [`verifier/catalog`](../../verifier/catalog) · [`verifier/ledger`](../../verifier/ledger) · [`docs`](../../docs)

**Baseline.** Compare archived profile identities with the current catalog and flag missing or reused identities.

**Design rule.** Key rows by profile and revision. Distinguish note, procedure, observation and support status.

**Work to deliver**

1. Generate archived ID, current revision, prerequisites, availability, last verified evidence and replacement or retirement reason.
2. Give extended procedures their own pinned inputs, review and result links.
3. Report totals for profiles, notes, claims and attempts separately.

**Acceptance cases**

- Cover all 22 archived profiles across 21 notes.
- Keep the two 000007 procedures separate.
- Refuse a full-profile label backed only by a quick run or an unexplained retirement.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./ledger ./seal`.

**Review evidence.** Generated compatibility table and a link check for every archived result.

**Rollback and recheck.** Select the last approved catalog and regenerate the table. Check all original IDs resolve.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Reference snapshot](#reference-snapshot--agent-tasks)
