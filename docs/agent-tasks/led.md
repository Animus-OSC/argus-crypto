# Ledger and history · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#ledger-and-history)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [LED-01](led.md#led-01) | Bind snapshot identity to all publication inputs | [REF-01a](ref.md#ref-01a) · [MAP-01a](map.md#map-01a) · [TRUST-03](trust.md#trust-03) |
| [LED-02](led.md#led-02) | Preflight complete ledger candidates away from readers | [DATA-02a](data.md#data-02a) · [TRUST-03a](trust.md#trust-03a) · [LED-01](led.md#led-01) |
| [LED-02a](led.md#led-02a) | Switch snapshots atomically and rehearse rollback | [LED-02](led.md#led-02) |
| [LED-03](led.md#led-03) | Reconcile check counts and evidence links in both views | [REF-02](ref.md#ref-02) · [CLAIM-03](claim.md#claim-03) · [LED-01](led.md#led-01) |
| [LED-04](led.md#led-04) | Make history searchable by stable identities | [LED-03](led.md#led-03) |
| [LED-04a](led.md#led-04a) | Test public navigation offline and by keyboard | [LED-04](led.md#led-04) |
| [LED-05](led.md#led-05) | Record corrections as linked immutable events | [REF-02a](ref.md#ref-02a) · [LED-03](led.md#led-03) |

## LED-01

**Bind snapshot identity to all publication inputs**

**Owner** Ledger engineer<br>
**Independent review** Publication reviewer<br>
**Contract** [LED-01](../../README.md#ledger-and-history) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01a](ref.md#ref-01a) · [MAP-01a](map.md#map-01a) · [TRUST-03](trust.md#trust-03)<br>
**Direct handoff** [LED-02](led.md#led-02) · [LED-03](led.md#led-03)

**Inspect** [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go) · [`verifier/schemas`](../../verifier/schemas) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Compare two builds of the same reference bundles in different directory orders. Identify which inputs the existing ledger header leaves unbound.

**Design rule.** Give each snapshot a stable manifest identity outside closed v1. Preserve one official result per profile, signer and source snapshot, with separate immutable IDs for additional attempts.

**Work to deliver**

1. Bind source revision, catalog and policy revisions, producer build, approved keys and renderer version.
2. Sort the bundle identities and bind generated file digests without a circular self-reference.
3. Index other attempts, signers and profile revisions by their own references.

**Acceptance cases**

- Reordering inputs produces an identical manifest.
- Changing the renderer, policy or a generated file changes the identity or invalidates the candidate.
- An additional attempt remains addressable without becoming a second official entry.

**Regression check.** From the repository root with the selected verifier on PATH, run `argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check`.

**Review evidence.** Two reproducible manifests, an independently recomputed digest list and an example linking an additional attempt.

**Rollback and recheck.** Restore the previous manifest selection and compare every referenced file digest with its retained copy.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Ledger and history](#ledger-and-history--agent-tasks)

## LED-02

**Preflight complete ledger candidates away from readers**

**Owner** Ledger engineer<br>
**Independent review** Publication reviewer<br>
**Contract** [LED-02](../../README.md#ledger-and-history) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-02a](data.md#data-02a) · [TRUST-03a](trust.md#trust-03a) · [LED-01](led.md#led-01)<br>
**Direct handoff** [CLI-05](cli.md#cli-05) · [LED-02a](led.md#led-02a) · [OPS-01](ops.md#ops-01)

**Inspect** [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go)

**Baseline.** Exercise Build and the ledger check command on a disposable valid tree and on copies with one input omitted or duplicated. Record the state of the existing output.

**Design rule.** A candidate remains private until every expected input, both generated views and the manifest validate together under the chosen policy.

**Work to deliver**

1. Create a fresh staging location and verify the complete expected input list before rendering.
2. Recheck source consistency, profile recognition, signer policy and official uniqueness.
3. Regenerate JSON and Markdown, reopen all files and compare the final manifest.

**Acceptance cases**

- Clean input produces a complete candidate with reproducible views.
- Missing files, unknown profiles, mixed source revisions, unapproved keys or duplicate official entries each identify the offending input.
- A mismatched generated view prevents promotion.

**Regression check.** From the repository root with the selected verifier on PATH, run `argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check`.

**Review evidence.** Acceptance and refusal table with path, reason, candidate ID and unchanged current snapshot digest for every refusal.

**Rollback and recheck.** Discard only rejected staging data and check that the previous snapshot still passes full offline verification.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Ledger and history](#ledger-and-history--agent-tasks)

## LED-02a

**Switch snapshots atomically and rehearse rollback**

**Owner** Ledger engineer<br>
**Independent review** Publication reviewer<br>
**Contract** [LED-02](../../README.md#ledger-and-history) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [LED-02](led.md#led-02)<br>
**Direct handoff** [OPS-04a](ops.md#ops-04a) · [CI-05a](ci.md#ci-05a) · [DIST-01b](dist.md#dist-01b)

**Inspect** [`verifier/ledger`](../../verifier/ledger) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Create two verified disposable snapshots and pause publication between file writes while a reader requests JSON and Markdown.

**Design rule.** Readers resolve one immutable snapshot identity for the entire read. Changing the current pointer must expose only complete verified snapshots.

**Work to deliver**

1. Persist and close the staged snapshot before switching a single current reference.
2. Protect activation against competing publishers and pin read links to a snapshot ID.
3. Provide a checked restore operation for a retained eligible snapshot and record each switch.

**Acceptance cases**

- Interrupt before and after the switch and restart with a complete old or new identity.
- Concurrent readers never combine files from two IDs.
- Rollback restores the specified prior digest with the newer snapshot still inspectable.

**Regression check.** From the repository root with the selected verifier on PATH, run `argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check`.

**Review evidence.** Reader traces from an interrupted switch and a complete publish, restore and recheck transcript.

**Rollback and recheck.** Stop new promotions, select the previous eligible verified identity and validate both views through their normal read paths.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Ledger and history](#ledger-and-history--agent-tasks)

## LED-03

**Reconcile check counts and evidence links in both views**

**Owner** Ledger engineer<br>
**Independent review** Publication reviewer<br>
**Contract** [LED-03](../../README.md#ledger-and-history) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-02](ref.md#ref-02) · [CLAIM-03](claim.md#claim-03) · [LED-01](led.md#led-01)<br>
**Direct handoff** [SCOPE-05a](scope.md#scope-05a) · [LED-04](led.md#led-04) · [LED-05](led.md#led-05)

**Inspect** [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go) · [`ledger/LEDGER.md`](../../ledger/LEDGER.md)

**Baseline.** Compare the plan and reported checks for 000013 with the historical row. Capture the existing rendering as a read-only regression fixture.

**Design rule.** Build the new machine and human views from one projection with separate planned, reported, passed, failed, skipped, uncertain and missing counts.

**Work to deliver**

1. Join plan and observed records by stable check identity while preserving unexpected or repeated observations.
2. Populate both views from the projection and distinguish absent values from zero.
3. Link exact source, profile, bundle, verification instructions, assessment, exceptions and available witness comparisons.

**Acceptance cases**

- The new 000013 row reads 5 planned / 0 reported / 0 passed.
- Partial and unexpected reports retain their own counts without inventing passes.
- All row targets resolve or show explicit unavailability and the original rendering keeps its digest.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger`.

**Review evidence.** Paired JSON and Markdown snapshots for 000013 and a partial run, link report and unchanged historical hashes.

**Rollback and recheck.** Withdraw the new projection and point readers to the labeled historical rendering until both views reconcile.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Ledger and history](#ledger-and-history--agent-tasks)

## LED-04

**Make history searchable by stable identities**

**Owner** Ledger engineer<br>
**Independent review** Publication reviewer<br>
**Contract** [LED-04](../../README.md#ledger-and-history) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [LED-03](led.md#led-03)<br>
**Direct handoff** [LED-04a](led.md#led-04a) · [REP-05](rep.md#rep-05)

**Inspect** [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`docs`](../../docs)

**Baseline.** Locate a claim shared by multiple profiles and try to navigate directly to its signer, run and source revision using the current static output.

**Design rule.** Search and filters operate on a specified snapshot and preserve durable references to immutable records through refresh and sharing.

**Work to deliver**

1. Index note, claim, run, exact profile revision, signer and commit.
2. Intersect verdict, support type and reproduction filters with search results.
3. Link revision comparisons to the two immutable inputs and serialize the selected filters.

**Acceptance cases**

- Direct lookup resolves each identity type and disambiguates repeated claims.
- Opening a shared filtered link reproduces the same matching IDs.
- A missing revision reports unavailability and a valid empty filter returns zero rows.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger`.

**Review evidence.** Identity lookup fixture, expected intersections, and direct links for a repeat claim and a revision comparison.

**Rollback and recheck.** Disable a faulty index, retain direct links to immutable records and verify a known claim remains reachable from its snapshot.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Ledger and history](#ledger-and-history--agent-tasks)

## LED-04a

**Test public navigation offline and by keyboard**

**Owner** Ledger engineer<br>
**Independent review** Publication reviewer<br>
**Contract** [LED-04](../../README.md#ledger-and-history) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [LED-04](led.md#led-04)<br>
**Direct handoff** [DIST-01b](dist.md#dist-01b) · [DIST-02](dist.md#dist-02)

**Inspect** [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`docs`](../../docs)

**Baseline.** Open the current downloadable ledger without a network connection and inspect the widest row in a narrow viewport using keyboard navigation alone.

**Design rule.** Core reading and evidence navigation remain available offline. Reading or filtering a snapshot never submits an execution request.

**Work to deliver**

1. Package local navigation assets and mark external-only resources.
2. Make controls focusable, label verdicts in text and keep tables readable on narrow screens.
3. Distinguish empty, unavailable and stale data with the last known snapshot identity.

**Acceptance cases**

- At a narrow width, keyboard users can find and inspect a run and return to results.
- With networking disabled, local rows and bundled evidence still open.
- No read, filter or comparison action invokes the runner and each missing-data state has distinct text.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger`.

**Review evidence.** Offline navigation log, keyboard focus order, narrow-screen capture and execution request counter fixed at zero.

**Rollback and recheck.** Serve the last verified static download and verify direct local links and text verdicts while interactive navigation is disabled.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Ledger and history](#ledger-and-history--agent-tasks)

## LED-05

**Record corrections as linked immutable events**

**Owner** Ledger engineer<br>
**Independent review** Publication reviewer<br>
**Contract** [LED-05](../../README.md#ledger-and-history) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-02a](ref.md#ref-02a) · [LED-03](led.md#led-03)<br>
**Direct handoff** [CI-05a](ci.md#ci-05a) · [DIST-01b](dist.md#dist-01b)

**Inspect** [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go) · [`docs`](../../docs)

**Baseline.** Model a superseded result and a revised headline set on a disposable snapshot. Compare what a replacement row would lose.

**Design rule.** Apply corrections as append-only events. Rebuild both directions of the link in the current index while preserving the historical bytes and observations.

**Work to deliver**

1. Require reason, date, reviewer, affected IDs and links to replacement evidence.
2. Distinguish withdrawn, superseded, disputed and permitted withholding notices.
3. Show coverage changes by added, removed and reclassified headline IDs with a stated reason.

**Acceptance cases**

- Old and new records resolve to each other without changing the original digest.
- An unfavorable result remains visible in history and a withheld artifact has the permitted disposition.
- An unreviewed, dangling or unexplained coverage change is refused.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger`.

**Review evidence.** Correction event, two-way link checks, coverage delta and original snapshot digest comparison.

**Rollback and recheck.** Append a reviewed counter-correction for a mistaken event, rebuild the index and confirm both events and the initial observation remain reachable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Ledger and history](#ledger-and-history--agent-tasks)
