# Development build and release gaps

**Release decision pending.** This branch distributes an unsigned development reader for Linux x86-64. Its archive is the original 0.1.0 snapshot. No historical signature covers the new executable or authorizes its publisher today. Keep the source revision, archived producer and proposed distribution separate.

The table describes working code and the limits of its tests. It grants no task a reviewed acceptance status. The [task directory](AGENT-TASKS.md) maps every requirement to a reviewer and to the evidence required for acceptance.

| Area | Available for review | Still required for the public release |
|---|---|---|
| SCOPE, REF | [Reader](READER-KIT.md), [reference checks](REFERENCE-CATALOG.md) and a searchable single-file HTML view. The kit reads files without an account or a running service. | Independently authenticated acquisition and evidence from the supported native environments. |
| CLI, MAP, ENV | [CLI](../verifier/cmd/argus-verify/README.md) exposes build identity, catalog revisions, JSON replies and environment diagnostics. | Verify prepared inputs and all supported platform and tool combinations on qualified hosts. |
| RUN, CLAIM | Isolation checks distinguish missing prerequisites from a recorded failure. A missing check list no longer permits indexing a missing element. | Mandatory isolation and resource-limit coverage, independent review of the claim maps and execution evidence. |
| DATA, TRUST | [Offline compatibility](OFFLINE-EVIDENCE.md), malformed schema fixtures, dual seal checks and a [public key directory](KEY-STATUS.md). | A current authenticated key policy, independently reviewed custody, protected signing and recovery under the real issuer. [Local rotation](DISTRIBUTION.md) uses two disposable keys only. |
| LED, REP | [Immutable snapshots](SNAPSHOTS.md), offline comparison, [contribution checks](../witnesses/README.md) and issue templates. | Publication of the [reviewed history](HISTORY.md), independent reproductions and real witness records. Copies do not count as new observations. |
| API, OPS | [Read-only gateway](../verifier/deploy/READ-ONLY.md), local client and automated HTTP and MCP checks for the pinned ledger. | The [service kit](READER-OPERATIONS.md) supports offline backup, withdrawal and restoration. Validate the service under a real supervisor, review privacy and retention controls, measure overload and test production alerts. |
| PAY | [Simulation](../verifier/deploy/SIMULATED-ORDERS.md) records orders, shared receipts, ambiguous outcomes, recovery and disputes on a private loopback server. | The simulator copies historical bytes. It cannot establish durable execution, reconciliation or delivery for new jobs. Live transactions are outside this build. |
| CI, DIST | [Reproducible build and checks](BUILD-AND-TEST.md), package inventory, test summaries, checksum list, SBOM and [disposable Linux tests](LOCAL-LINUX.md). | Successful hosted and mandatory worker checks on the accepted revision, independent evidence review and approved signed distribution. |
| ACC | [Acceptance validator](ACCEPTANCE.md) reconciles the exact manifest with 92 requirements, six role demonstrations and 163 assignments. | Record independent decisions with observed results and evidence for the actual release bytes. An empty index remains on hold. |

## Rollback and support

The development archive is relocatable. Extract each build into a fresh directory and preserve the previously authenticated build. Use a private copy of the snapshot store for validation. Keep simulated order stores separate. Downgrading a process does not migrate an order store. Restore a previous verified snapshot only with the matching verifier and configuration. Stop the test process, discard disposable state and retain sanitized reports for review.

Use the [organization's private reporting policy](https://github.com/Animus-OSC/.github/blob/main/SECURITY.md) for sensitive issues. Public reports should contain the build identity, expected and observed behavior and redacted diagnostics. Never attach secrets, bearer credentials, private order records or unreviewed archives.
