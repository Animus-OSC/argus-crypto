# Operations and privacy · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#operations-and-privacy)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [OPS-01](ops.md#ops-01) | Serve verified snapshots without an execution stack | [SCOPE-03](scope.md#scope-03) · [LED-02](led.md#led-02) |
| [OPS-01a](ops.md#ops-01a) | Separate execution from signing and payment custody | [TRUST-04](trust.md#trust-04) |
| [OPS-02](ops.md#ops-02) | Calculate per-profile admission budgets | [PAY-01](pay.md#pay-01) · [OPS-01a](ops.md#ops-01a) |
| [OPS-02a](ops.md#ops-02a) | Account for worker ownership and cancellation | [OPS-02](ops.md#ops-02) |
| [OPS-03](ops.md#ops-03) | Install a reproducible Linux service and proxy | [PAY-05](pay.md#pay-05) · [OPS-02a](ops.md#ops-02a) |
| [OPS-03a](ops.md#ops-03a) | Align timeouts and drain in-flight jobs | [PAY-05b](pay.md#pay-05b) · [OPS-03](ops.md#ops-03) |
| [OPS-03b](ops.md#ops-03b) | Rehearse upgrades, rollback, backup and restore | [PAY-07a](pay.md#pay-07a) · [OPS-03a](ops.md#ops-03a) |
| [OPS-04](ops.md#ops-04) | Report readiness independently for each capability | [API-03a](api.md#api-03a) · [PAY-01a](pay.md#pay-01a) |
| [OPS-04a](ops.md#ops-04a) | Rehearse degraded operation and snapshot recovery | [LED-02a](led.md#led-02a) · [PAY-05b](pay.md#pay-05b) · [OPS-04](ops.md#ops-04) |
| [OPS-05](ops.md#ops-05) | Instrument job, delivery and settlement outcomes | [PAY-04](pay.md#pay-04) · [OPS-02a](ops.md#ops-02a) · [OPS-06](ops.md#ops-06) |
| [OPS-05a](ops.md#ops-05a) | Publish measured operating limits and alerts | [OPS-03a](ops.md#ops-03a) · [OPS-05](ops.md#ops-05) |
| [OPS-06](ops.md#ops-06) | Define privacy rules and enforce redaction | [SCOPE-04](scope.md#scope-04) |
| [OPS-06a](ops.md#ops-06a) | Review public contributions and withdraw private material | [PAY-06a](pay.md#pay-06a) |

## OPS-01

**Serve verified snapshots without an execution stack**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-01](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-03](scope.md#scope-03) · [LED-02](led.md#led-02)<br>
**Direct handoff** [API-03](api.md#api-03)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go)

**Baseline.** Start the current New and Serve path with a valid public snapshot but no execution key, scratch directory or sandbox and identify the unconditional dependencies.

**Design rule.** A reader owns only a validated snapshot and public verification material. It never starts a worker, opens an order store or loads private credentials.

**Work to deliver**

1. Separate reader startup and configuration from execution startup.
2. Route HTTP and MCP reads through a shared verified generation and remove all write handlers from the reader.
3. Preserve local offline inspection without a running service.

**Acceptance cases**

- Start a reader from a read-only volume with outbound access blocked and exercise discovery, catalog and ledger.
- Reject an unverified initial snapshot.
- Confirm disabled execution requests cannot start a worker.
- The root, health and both ledger views work with no payment, signing or execution dependency.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Process dependency inventory and local transcripts for a fresh reader and an offline client.

**Rollback and recheck.** Revert the reader binary and mount the last compatible verified snapshot, then compare published generation IDs.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-01a

**Separate execution from signing and payment custody**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-01](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [TRUST-04](trust.md#trust-04)<br>
**Direct handoff** [OPS-02](ops.md#ops-02)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/deploy/argus-gateway.service`](../../verifier/deploy/argus-gateway.service)

**Baseline.** Trace the current handoff of s.key to runner.Config and record the process identity and directories used for simulated jobs.

**Design rule.** Dedicated workers receive only approved task descriptions and bounded inputs. The signing and payment components alone own their respective credentials.

**Work to deliver**

1. Define a narrow worker request and evidence response contract with no shell, arbitrary checkout or general job endpoint.
2. Allocate distinct identities and per-job scratch with resource limits.
3. Validate collected evidence in the trusted component before signing and clean scratch on every terminal path.

**Acceptance cases**

- Use inert fixtures to verify worker configuration contains no keys, payment payloads or other job files.
- Reject an unrecognized task kind before launch.
- Terminate a worker and observe cleanup without publishing partial evidence.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Process and mount inventory, handoff schema and cleanup trace for isolated jobs.

**Rollback and recheck.** Stop new workers, drain or mark active jobs interrupted and confirm that trusted services and public reads remain available.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-02

**Calculate per-profile admission budgets**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-02](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-01](pay.md#pay-01) · [OPS-01a](ops.md#ops-01a)<br>
**Direct handoff** [API-03a](api.md#api-03a) · [OPS-02a](ops.md#ops-02a)

**Inspect** [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/deploy/gateway.json`](../../verifier/deploy/gateway.json) · [`verifier/deploy/argus-gateway.service`](../../verifier/deploy/argus-gateway.service)

**Baseline.** Compare the deployment defaults of 2G and 768 tasks with the declared needs of the catalog and the single max_seconds budget.

**Design rule.** Admission checks the actual worker class, resource envelope and remaining authorization lifetime. Long work outside the supported contract stays unavailable.

**Work to deliver**

1. Define versioned class limits for memory, tasks, scratch, preparation, execution and finalization.
2. Publish concurrency, queue depth, wait deadline and quota defaults.
3. Compute conservative eligibility and a specific refusal reason before reservation and again before dispatch.

**Acceptance cases**

- With a synthetic capacity table, admit an exact-fit short job and refuse memory, task and time overruns independently.
- Reject insufficient authorization life including settlement margin.
- A long profile remains discoverable without an execution offer.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Per-profile eligibility table with current limits, threshold tests and reasons for every exclusion.

**Rollback and recheck.** Restore the last measured class configuration and suppress any profile whose limits no longer fit.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-02a

**Account for worker ownership and cancellation**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-02](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [OPS-02](ops.md#ops-02)<br>
**Direct handoff** [API-04a](api.md#api-04a) · [OPS-03](ops.md#ops-03) · [OPS-05](ops.md#ops-05)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Exercise the existing single slot and per-client limiter with two simultaneous local callers and a disconnect.

**Design rule.** The default one-worker, zero-wait configuration rejects excess work immediately. Every admitted job has one owner, a deadline and an explicit release condition.

**Work to deliver**

1. Attach a reservation reference, cancellation policy and deadline to accepted work.
2. Apply quotas consistently at the trusted client boundary and enforce the published queue cap.
3. Reclaim capacity exactly once on timeout, cancellation, interruption and completion.

**Acceptance cases**

- Two competing submissions yield one reservation and a bounded refusal.
- Exercise client quota exhaustion and cancellation at the deadline.
- Verify no leaked slots and immediate eligibility of the next permitted job.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Deterministic occupancy timeline with owner references, release reasons and maximum observed depth.

**Rollback and recheck.** Stop admission, drain valid reservations, clear only proven abandoned leases and verify an empty queue.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-03

**Install a reproducible Linux service and proxy**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-03](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-05](pay.md#pay-05) · [OPS-02a](ops.md#ops-02a)<br>
**Direct handoff** [OPS-03a](ops.md#ops-03a)

**Inspect** [`verifier/deploy/argus-gateway.service`](../../verifier/deploy/argus-gateway.service) · [`verifier/deploy/Caddyfile`](../../verifier/deploy/Caddyfile) · [`verifier/deploy/gateway.json`](../../verifier/deploy/gateway.json) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md) · [`verifier/deploy/Dockerfile`](../../verifier/deploy/Dockerfile)

**Baseline.** On a clean disposable Linux host, inspect the service write paths and compare the scratch-only permission with durable order storage requirements.

**Design rule.** Each supported installation exposes only intended routes, uses explicit service identities and keeps durable data separate from temporary job files.

**Work to deliver**

1. Document prerequisites, immutable binary or image identity, local configuration validation and startup order.
2. Provision narrowly writable storage with independent scratch cleanup and verify proxy body limits and forwarded identity policy.
3. Run each advertised service and image combination in isolation and label every untested alternative experimental.

**Acceptance cases**

- Install from a clean image and complete reader and dry-run smoke checks through the local proxy.
- Restart after scratch cleanup and recover a stored fixture.
- Missing storage blocks affected service readiness while public data remains readable.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Clean-host manifest, validated service and proxy settings and pass or experimental status for each combination.

**Rollback and recheck.** Stop the candidate service, restore prior unit and proxy configuration and verify data paths and read-only smoke checks.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-03a

**Align timeouts and drain in-flight jobs**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-03](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-05b](pay.md#pay-05b) · [OPS-03](ops.md#ops-03)<br>
**Direct handoff** [OPS-03b](ops.md#ops-03b) · [OPS-05a](ops.md#ops-05a)

**Inspect** [`verifier/deploy/argus-gateway.service`](../../verifier/deploy/argus-gateway.service) · [`verifier/deploy/Caddyfile`](../../verifier/deploy/Caddyfile) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py)

**Baseline.** Compare the 300-second stop setting with the allowed 900-second execution limit, preparation and settlement margins, proxy response timeout and client deadline.

**Design rule.** The timeout chain either allows safe completion and persistence or gives the caller a durable recovery path. Shutdown cannot silently orphan an order.

**Work to deliver**

1. Validate budget relationships across application, authorization, proxy, client and supervisor.
2. On shutdown reject new work, finish or durably interrupt owned jobs and flush state.
3. Recover interrupted execution and uncertain settlement on startup before reopening admission.

**Acceptance cases**

- Use a controlled clock near the longest supported deadline.
- Request a graceful stop while running and while finalizing.
- Force termination in a disposable instance and confirm bounded restart, accurate status and no duplicate attempt.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Timeout calculation sheet and shutdown transcripts with order and reservation state before and after restart.

**Rollback and recheck.** Revert to conservative supported durations, keep new admission paused and reconcile outstanding jobs before reopening.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-03b

**Rehearse upgrades, rollback, backup and restore**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-03](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-07a](pay.md#pay-07a) · [OPS-03a](ops.md#ops-03a)<br>
**Direct handoff** [DIST-01c](dist.md#dist-01c)

**Inspect** [`verifier/deploy/README.md`](../../verifier/deploy/README.md) · [`verifier/deploy/argus-gateway.service`](../../verifier/deploy/argus-gateway.service) · [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go)

**Baseline.** Make a disposable installation with one pending payment, one delivered result, one expired order and a named public snapshot.

**Design rule.** Maintenance preserves commitments, duplicate prevention, recovery rights and deletion history across version and storage changes.

**Work to deliver**

1. Write an operator procedure for quiescing writes, consistent backup, key references, schema compatibility and migration checks.
2. Practice upgrade and rollback with a compatible reader and an explicit stop condition for irreversible migrations.
3. Restore privately on a clean host and reconcile pending transactions before enabling any sender.

**Acceptance cases**

- Verify the restored snapshot identity, byte-identical delivery and pending order reference.
- Confirm an expired order stays inaccessible and no provider call occurs during restore.
- Reject an incompatible backup before replacing active data.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Maintenance transcript with measured downtime, restore duration, data inventory and compatibility decision.

**Rollback and recheck.** Keep the old instance quiescent, switch back only after comparing durable revisions and check for a single active writer.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-04

**Report readiness independently for each capability**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-04](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-03a](api.md#api-03a) · [PAY-01a](pay.md#pay-01a)<br>
**Direct handoff** [CLI-07a](cli.md#cli-07a) · [OPS-04a](ops.md#ops-04a)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Record the current health response with the worker, publisher, order store and fake payment dependency each unavailable in turn.

**Design rule.** Liveness reports process reachability. Readiness exposes the verified snapshot identity and freshness separately from execution, signing, storage and settlement.

**Work to deliver**

1. Define a versioned health response with bounded probes, timestamps and safe reason codes.
2. Distinguish disabled, degraded and unavailable dependencies.
3. Use the same readiness decisions in discovery and admission without making a payment or signing research data during a probe.

**Acceptance cases**

- Fail each dependency independently and compare health with actual admission.
- Keep reads working on the last verified snapshot during payment failure.
- A reader with no valid snapshot fails readiness without a misleading success.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Dependency fault matrix comparing probes, advertised capabilities and observed request outcomes.

**Rollback and recheck.** Disable affected admissions, restore the last known healthy routing rules and verify read and execution states separately.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-04a

**Rehearse degraded operation and snapshot recovery**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-04](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [LED-02a](led.md#led-02a) · [PAY-05b](pay.md#pay-05b) · [OPS-04](ops.md#ops-04)<br>
**Direct handoff** [CI-07](ci.md#ci-07) · [DIST-01c](dist.md#dist-01c)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Interrupt a test publisher before replacement, then simulate failure of storage and the provider separately while reading the active generation.

**Design rule.** Publication failure preserves the last verified generation with visible age. A revoked generation cannot silently return as a fallback.

**Work to deliver**

1. Assign operators able to pause execution, revoke a release and restore an approved snapshot.
2. Document escalation, affected order handling, cache refresh and explicit conditions for resumption.
3. Rehearse independent recovery of publishing, order storage and settlement with test doubles.

**Acceptance cases**

- Compare snapshot digest and age before and after a failed publish.
- Block new affected orders, preserve recoverable pending records and continue public reads.
- Restore an approved generation and reject a revoked candidate.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Incident timeline with operator responsibilities, generation IDs, readiness transitions and restoration checks.

**Rollback and recheck.** Keep degraded mode active, return to an allowed verified generation or fail closed and verify no affected orders are admitted.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-05

**Instrument job, delivery and settlement outcomes**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-05](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-04](pay.md#pay-04) · [OPS-02a](ops.md#ops-02a) · [OPS-06](ops.md#ops-06)<br>
**Direct handoff** [OPS-05a](ops.md#ops-05a)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Compare the current completed-run log and integer seconds field with a refused job, an interrupted run and a failed download.

**Design rule.** Every transition is observable once with stable low-cardinality categories. Logs and metrics obey the same privacy policy.

**Work to deliver**

1. Count accepted, rejected, blocked, queued, completed and interrupted work by bounded reasons.
2. Measure queue, preparation, execution, wall and CPU time separately with units, peak memory and task count.
3. Track verification, storage and delivery failures and pending settlement count and age.

**Acceptance cases**

- Use fixed clocks and a known event sequence to check units, totals and queue gauges.
- Replay a transition and confirm no duplicate completion.
- Private identifiers and raw inputs never become metric labels.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Metric dictionary, sanitized event samples and assertions tying counters to the order history.

**Rollback and recheck.** Disable the affected exporter, preserve durable state transitions and verify the service continues without emitting private data.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-05a

**Publish measured operating limits and alerts**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-05](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [OPS-03a](ops.md#ops-03a) · [OPS-05](ops.md#ops-05)<br>
**Direct handoff** [DIST-01c](dist.md#dist-01c)

**Inspect** [`verifier/deploy/README.md`](../../verifier/deploy/README.md) · [`verifier/deploy/gateway.json`](../../verifier/deploy/gateway.json) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Compare archived harness durations with an end-to-end request timeline and list unmeasured service overhead.

**Design rule.** Advertised capacity is based on measured service behavior for a named build, machine class, configuration and reproducible workload.

**Work to deliver**

1. Define sample counts, warm-up, payload classes, concurrency and a reproducible local workload with simulated payments.
2. Report throughput, latency distributions, refusal ratios and resource peaks with raw sanitized measurements.
3. Set alert windows, thresholds, owners and first response for saturation, stale publication, failed deliveries and aging pending orders.

**Acceptance cases**

- Repeat under idle, expected and saturated load and report variance.
- Exercise a threshold crossing and recovery.
- Mark missing measurements explicitly and withhold unsupported capacity claims.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Benchmark manifest, sample counts, percentile calculations, measured limits and test alert timeline.

**Rollback and recheck.** Withdraw unsupported numbers, restore previously measured limits and verify admission stays within the conservative configuration.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-06

**Define privacy rules and enforce redaction**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-06](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-04](scope.md#scope-04)<br>
**Direct handoff** [REP-04](rep.md#rep-04) · [PAY-06a](pay.md#pay-06a) · [OPS-05](ops.md#ops-05)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py)

**Baseline.** Trace the current operation, run, transaction, clipped provider reason and raw error fields into client diagnostics and the service log.

**Design rule.** Every collected field has a purpose, authorized audience, retention period, backup policy and deletion rule. Public output excludes sensitive input.

**Work to deliver**

1. Create a field inventory and publish a privacy notice with private reporting contacts.
2. Replace raw errors and payloads with allowlisted diagnostic fields across HTTP, MCP, proxy and client.
3. Exclude credentials, payment material, recovery handles, request bodies and identifying host information from shared outputs.

**Acceptance cases**

- Seed local fixtures with synthetic markers for each private field.
- Exercise success and failure paths and scan logs, diagnostics and shared reports for zero leaked markers.
- Safe correlation and reason codes remain usable.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Data inventory, redaction assertions, reviewed privacy notice and examples of safe support diagnostics.

**Rollback and recheck.** Stop affected exports, restrict access to existing diagnostics and repeat the marker checks before re-enabling them.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)

## OPS-06a

**Review public contributions and withdraw private material**

**Owner** Service operator<br>
**Independent review** Privacy and reliability reviewer<br>
**Contract** [OPS-06](../../README.md#operations-and-privacy) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-06a](pay.md#pay-06a)<br>
**Direct handoff** [DIST-01c](dist.md#dist-01c)

**Inspect** [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/ledger_test.go`](../../verifier/ledger/ledger_test.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md) · [`docs/CRYPTO-VERIFIER-SPEC.md`](../../docs/CRYPTO-VERIFIER-SPEC.md)

**Baseline.** Prepare a synthetic contribution with a private marker alongside a private order fixture and follow every path into a public snapshot.

**Design rule.** Publication requires a recorded privacy review before signing. A redacted replacement receives a new identity with safe provenance.

**Work to deliver**

1. Separate private order storage from the publication input set.
2. Record reviewer approval for the exact reviewed digest and invalidate it after changes.
3. Document withdrawal, cache invalidation, safe supersession, backup handling and response through the private contact.

**Acceptance cases**

- Reject unreviewed and changed contributions before signing.
- Withdraw a marked fixture and verify active discovery, caches and restored snapshots exclude it.
- A reviewed replacement has a new digest and a non-sensitive link to the superseded record.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Review record, publication membership diff and withdrawal rehearsal covering caches, backups and replacement provenance.

**Rollback and recheck.** Pause publication, serve only a reviewed unaffected generation and verify withdrawn content remains excluded after restart.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Operations and privacy](#operations-and-privacy--agent-tasks)
