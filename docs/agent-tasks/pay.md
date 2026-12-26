# Orders and payment · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#orders-and-payment)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [PAY-01](pay.md#pay-01) | Keep non-paying modes isolated by default | [SCOPE-04](scope.md#scope-04) |
| [PAY-01a](pay.md#pay-01a) | Validate live settings before serving orders | [PAY-01](pay.md#pay-01) |
| [PAY-02](pay.md#pay-02) | Bind a readable quote to exact work | [API-03a](api.md#api-03a) · [PAY-01a](pay.md#pay-01a) |
| [PAY-02a](pay.md#pay-02a) | Exercise x402 challenges through HTTP and MCP | [PAY-02](pay.md#pay-02) |
| [PAY-03](pay.md#pay-03) | Create a recoverable order before authorization | [PAY-02](pay.md#pay-02) |
| [PAY-03a](pay.md#pay-03a) | Serialize concurrent retries and protect order identity | [PAY-03](pay.md#pay-03) |
| [PAY-04](pay.md#pay-04) | Persist independent order state transitions | [PAY-03a](pay.md#pay-03a) |
| [PAY-04a](pay.md#pay-04a) | Enforce verdict, cancellation and billing rules | [API-02](api.md#api-02) · [PAY-04](pay.md#pay-04) |
| [PAY-05](pay.md#pay-05) | Commit verified result bytes outside scratch | [API-02a](api.md#api-02a) · [PAY-04](pay.md#pay-04) |
| [PAY-05a](pay.md#pay-05a) | Journal settlement intent before the provider call | [PAY-02a](pay.md#pay-02a) · [PAY-04a](pay.md#pay-04a) · [PAY-05](pay.md#pay-05) |
| [PAY-05b](pay.md#pay-05b) | Recover interrupted payments without blind resubmission | [PAY-05a](pay.md#pay-05a) |
| [PAY-06](pay.md#pay-06) | Recover results and resolve disputed delivery | [PAY-05b](pay.md#pay-05b) |
| [PAY-06a](pay.md#pay-06a) | Expire private artifacts without losing payment evidence | [PAY-06](pay.md#pay-06) · [OPS-06](ops.md#ops-06) |
| [PAY-07](pay.md#pay-07) | Build the simulated payment acceptance harness | [API-01b](api.md#api-01b) · [PAY-06a](pay.md#pay-06a) |
| [PAY-07a](pay.md#pay-07a) | Prove restart and lost-reply behavior across every write gap | [API-04a](api.md#api-04a) · [PAY-07](pay.md#pay-07) |

## PAY-01

**Keep non-paying modes isolated by default**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-01](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-04](scope.md#scope-04)<br>
**Direct handoff** [API-03](api.md#api-03) · [PAY-01a](pay.md#pay-01a) · [OPS-02](ops.md#ops-02)

**Inspect** [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/deploy/gateway.json`](../../verifier/deploy/gateway.json) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Compare the shipped gateway settings with TestFreeGatewayAsksForNothing and TestDryRunMovesNoMoney.

**Design rule.** Free stays on loopback. Simulation uses a fake provider, reports its mode throughout and can never transfer funds.

**Work to deliver**

1. Validate explicit mode before constructing a payment adapter.
2. Keep the example in dry-run with program submission disabled and visibly simulated receipts.
3. Distinguish simulated authorization, refusal and settlement in the client.

**Acceptance cases**

- Start the example with outbound access disabled and observe only the fake adapter.
- Free on a public bind and an unknown mode both fail.
- Free reads present no payment challenge.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 -run '^(TestFreeGatewayAsksForNothing|TestDryRunMovesNoMoney)$' ./gateway`.

**Review evidence.** Sample settings diff and per-mode transcripts recording provider selection and zero external calls.

**Rollback and recheck.** Restore the simulation sample, restart in isolation and verify the effective mode and advertised capabilities.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-01a

**Validate live settings before serving orders**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-01](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-01](pay.md#pay-01)<br>
**Direct handoff** [PAY-02](pay.md#pay-02) · [OPS-04](ops.md#ops-04)

**Inspect** [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/gateway/x402.go`](../../verifier/gateway/x402.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Extend TestSettingsForMoney and TestSettingsThatAreRefused with a matrix of incomplete and mixed-network settings.

**Design rule.** Each live mode has a single explicit network, asset, recipient, facilitator identity and pricing policy. Invalid settings cannot admit a paid job.

**Work to deliver**

1. Validate provider endpoint, credential availability, supported network and asset pair, destination, positive base-unit prices and operational limits.
2. Prevent fallback to another network, simulation or free operation.
3. Describe a local check that emits no secrets.

**Acceptance cases**

- Construct each supported mode using fake dependencies.
- Change one required setting per fixture and require a named failure before admission.
- Confirm no credential or endpoint secret reaches diagnostics.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Validation table for both live modes using only inert local fixtures.

**Rollback and recheck.** Disable paid admission, restore the last validated settings and repeat preflight before resuming.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-02

**Bind a readable quote to exact work**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-02](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-03a](api.md#api-03a) · [PAY-01a](pay.md#pay-01a)<br>
**Direct handoff** [PAY-02a](pay.md#pay-02a) · [PAY-03](pay.md#pay-03)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/x402.go`](../../verifier/gateway/x402.go) · [`verifier/schemas`](../../verifier/schemas) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py)

**Baseline.** Capture the current price output twice for one profile under two different catalog revisions and compare what the client can distinguish.

**Design rule.** A quote pins the operation, normalized input, revision, amount, asset, network, recipient, validity and versioned recovery and charging policy.

**Work to deliver**

1. Define a quote schema with explicit expiry and retention terms.
2. Format base units as exact readable amounts without floating point.
3. Require an explicit choice to continue and refresh the quote on any material change.

**Acceptance cases**

- Round-trip the two example prices between base and readable units.
- Declining, expiry, changed recipient or a revised profile produces no work or settlement.
- A refreshed quote identifies the change.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Rendered quotes with matching schema data, expiry boundaries and a zero-dispatch decline trace.

**Rollback and recheck.** Disable quote acceptance, retain accepted terms on open orders and require new quotes after correction.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-02a

**Exercise x402 challenges through HTTP and MCP**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-02](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-02](pay.md#pay-02)<br>
**Direct handoff** [PAY-05a](pay.md#pay-05a)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/gateway/x402.go`](../../verifier/gateway/x402.go) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go)

**Baseline.** Compare TestChallenge and TestPaidTool with an informational discovery request and an incomplete authorization.

**Design rule.** One quote is represented consistently on both transports. Discovery neither reserves a slot nor authorizes payment.

**Work to deliver**

1. Map HTTP 402 and PAYMENT-REQUIRED, PAYMENT-SIGNATURE and PAYMENT-RESPONSE to the agreed exchange.
2. Document MCP isError and x402/payment and x402/payment-response metadata placement.
3. Validate the selected terms before provider verification.

**Acceptance cases**

- Compare decoded terms for HTTP and MCP with a local provider.
- Repeat informational requests and count zero reservations or payment calls.
- Reject mismatched or expired authorizations before execution.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Sanitized wire fixtures for discovery, challenge, simulated authorization and response.

**Rollback and recheck.** Remove the affected paid advertisement and confirm discovery and free reads still work.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-03

**Create a recoverable order before authorization**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-03](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-02](pay.md#pay-02)<br>
**Direct handoff** [PAY-03a](pay.md#pay-03a)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/schemas`](../../verifier/schemas) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py)

**Baseline.** Drop the initial acknowledgment in a local client and show why an in-memory payment nonce cannot recover the proposed order.

**Design rule.** The caller retains a confidential recovery credential or authenticated identity and an idempotency key before the first request that might create an order.

**Work to deliver**

1. Define the versioned order store and migration with owner, terms, canonical request digest, operation, input revision and expiry.
2. Durably create or look up the intent before accepting authorization.
3. Persist the client recovery handle privately and keep it out of URLs and logs.

**Acceptance cases**

- Drop the create reply and look up the same reference after restart.
- Reject an order ID alone or an unrelated identity.
- An abandoned quote never allocates a worker.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Store migration report and a lost-acknowledgment trace with credentials removed.

**Rollback and recheck.** Stop new creation, retain an authorized lookup path for existing rows and check recovery against a restored copy.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-03a

**Serialize concurrent retries and protect order identity**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-03](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-03](pay.md#pay-03)<br>
**Direct handoff** [PAY-04](pay.md#pay-04)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/x402.go`](../../verifier/gateway/x402.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Send matching submissions to parallel fake handlers sharing a store, then recreate Service to lose its in-memory nonces.

**Design rule.** One owner and idempotency key identify one immutable request. A single durable authorization identity cannot fund two orders.

**Work to deliver**

1. Enforce transactional uniqueness and compare canonical inputs, operation, terms and profile revision on reuse.
2. Atomically claim dispatch and bind the validated authorization to its order.
3. Return existing status on exact replay and a stable conflict on changed input.

**Acceptance cases**

- Race identical submissions across restart and observe one dispatch.
- Equivalent JSON encodings resolve to the same intent.
- Changing revision, operation or terms conflicts and does not disturb the original.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Concurrency traces with normalized request IDs, order counts, conflicts and worker counts.

**Rollback and recheck.** Pause dispatch, reconcile competing claims against history and verify uniqueness before reopening the queue.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-04

**Persist independent order state transitions**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-04](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-03a](pay.md#pay-03a)<br>
**Direct handoff** [PAY-04a](pay.md#pay-04a) · [PAY-05](pay.md#pay-05) · [OPS-05](ops.md#ops-05)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/schemas`](../../verifier/schemas)

**Baseline.** Map the existing Result.Payment strings and failure paths to admission, work, archive delivery and settlement. List distinctions that vanish after restart.

**Design rule.** A definitive verdict does not imply delivery or payment. Every durable change records its prior state, timestamp, reason and accountable actor.

**Work to deliver**

1. Model admitted, running, completed, refused, cancelled and interrupted execution.
2. Represent artifact availability and download outcomes independently of payment attempted, settled, refused, unnecessary or unresolved.
3. Commit each permitted transition and history event together with a monotonic revision.

**Acceptance cases**

- Rebuild the latest state from events after restart.
- Reject stale updates and impossible transitions.
- A failed download leaves a completed job and its payment state intact.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** State transition table and event replay for refused, completed and interrupted orders.

**Rollback and recheck.** Freeze writers and rebuild the current projection from retained history, confirming all order revisions match.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-04a

**Enforce verdict, cancellation and billing rules**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-04](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-02](api.md#api-02) · [PAY-04](pay.md#pay-04)<br>
**Direct handoff** [PAY-05a](pay.md#pay-05a)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/schemas`](../../verifier/schemas)

**Baseline.** Extend TestSettlement and TestCallerLeaves to distinguish cancellation before completion from disconnect after completion.

**Design rule.** Only VERIFIED, VERIFIED_WITH_EXEMPTIONS, OVERCLAIMED and FAILED can be eligible at the same agreed price, subject to authorization and recoverability.

**Work to deliver**

1. Implement a pure eligibility decision and map detailed states to free, dry-run, not-charged, settled and pending.
2. Resolve completion and cancellation in one conditional transition.
3. Release unused reservations and preserve evidence for INCOMPLETE and ENVIRONMENT_MISSING.

**Acceptance cases**

- Exercise every verdict with absent, expired and valid authorization and with missing storage proof.
- Verify equal eligible amounts and zero charges on incomplete or cancelled work.
- A late disconnect never changes the verdict.
- For INCOMPLETE and ENVIRONMENT_MISSING under simulated paid terms, the verified evidence is recoverable and the response reports not-charged.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Decision table with reservation counts, legacy values and a concurrent cancellation trace.

**Rollback and recheck.** Turn off new settlement intents and re-evaluate outstanding eligibility from immutable facts without triggering payments.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-05

**Commit verified result bytes outside scratch**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-05](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-02a](api.md#api-02a) · [PAY-04](pay.md#pay-04)<br>
**Direct handoff** [PAY-05a](pay.md#pay-05a) · [OPS-03](ops.md#ops-03)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Complete a fake run, let work remove its temporary directory and reproduce loss of the only result when the HTTP writer fails.

**Design rule.** Settlement requires a recoverable, verified archive bound to exactly one order and its original input.

**Work to deliver**

1. Stage the final bytes in private durable storage and verify seal, declared files, receipt where applicable and input binding.
2. Flush and publish atomically, persist digest and order reference and verify a readback before marking available.
3. Reconcile orphaned staging files after interrupted writes.

**Acceptance cases**

- Delete scratch and retrieve byte-identical content after restart.
- Inject a short write, full disk, corrupt archive and invalid receipt separately and observe no settlement intent.
- An optional missing receipt follows the verdict contract.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Storage fault matrix, archive digest and independent offline verification of the recovered copy.

**Rollback and recheck.** Disable paid writes, quarantine unverified objects and restore referenced copies by digest before allowing retrieval.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-05a

**Journal settlement intent before the provider call**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-05](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-02a](pay.md#pay-02a) · [PAY-04a](pay.md#pay-04a) · [PAY-05](pay.md#pay-05)<br>
**Direct handoff** [PAY-05b](pay.md#pay-05b)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/x402.go`](../../verifier/gateway/x402.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Interrupt a simulated sell operation between completion and Settle and compare the recoverable facts with the immediate reply.

**Design rule.** Only a durable intent bound to a verified result can authorize one provider submission. Any uncertain response stays pending.

**Work to deliver**

1. Recheck authorization lifetime and result availability at the settlement boundary.
2. Commit the unique intent and transaction reference, then durably claim the attempt before invoking the fake provider.
3. Validate the response against expected terms and persist confirmed, refused or unresolved status before acknowledgment.

**Acceptance cases**

- Inspect the durable record from inside the fake provider.
- Concurrent senders make at most one submission.
- Simulate refusal, inconsistent reply and failure to commit the response and verify no false confirmation.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Ordered write and provider trace linking one attempt to one result, with private payloads omitted.

**Rollback and recheck.** Pause the sender and preserve all in-flight references for reconciliation without resending them.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-05b

**Recover interrupted payments without blind resubmission**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-05](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-05a](pay.md#pay-05a)<br>
**Direct handoff** [PAY-06](pay.md#pay-06) · [OPS-03a](ops.md#ops-03a) · [OPS-04a](ops.md#ops-04a)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/x402.go`](../../verifier/gateway/x402.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Stop the fake sender immediately before dispatch, after provider acceptance and before local confirmation, then restart with the same store.

**Design rule.** Recovery distinguishes proven unsent work from a possible external effect. Uncertainty cannot become an inferred charge or an automatic second attempt.

**Work to deliver**

1. Resume only provably unsent eligible intents within accepted terms.
2. Query the original reference for an uncertain attempt and preserve result access meanwhile.
3. Use bounded reconciliation, escalation, documented manual evidence and an audited decision when lookup is inconclusive.

**Acceptance cases**

- Recover known success, confirmed refusal and permanently unavailable lookup.
- Repeated restart keeps one attempt for ambiguous outcomes.
- Resolve a simulated manual case once and reject conflicting updates.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Reconciliation timeline, provider counters and a scrubbed manual review record.

**Rollback and recheck.** Stop the reconciliation worker, retain pending orders and verify authorized status and downloads remain available.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-06

**Recover results and resolve disputed delivery**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-06](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-05b](pay.md#pay-05b)<br>
**Direct handoff** [API-01b](api.md#api-01b) · [PAY-06a](pay.md#pay-06a)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py) · [`verifier/schemas`](../../verifier/schemas) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Lose a successful reply after simulated settlement and attempt to retrieve the original bundle with only the order ID.

**Design rule.** Only the authorized caller can recover the original bytes, payment status, expiry and support receipt. Pending results remain accessible.

**Work to deliver**

1. Add authorized lookup and repeatable download with a verifiable digest.
2. Return a receipt with order reference, terms, outcome, expiry and safe support reference distinct from the research receipt.
3. Define support ownership, investigation evidence and dispute or refund handling for a charged missing result.

**Acceptance cases**

- Recover twice after restart and compare bytes without charging or running again.
- Reject a second caller.
- Simulate a lost charged archive and open one traceable dispute without exposing private material.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Redacted receipt, recovery transcript, archive comparison and simulated support case.

**Rollback and recheck.** Keep affected orders on hold, restore archived bytes where possible and track remaining claims by support reference.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-06a

**Expire private artifacts without losing payment evidence**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-06](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-06](pay.md#pay-06) · [OPS-06](ops.md#ops-06)<br>
**Direct handoff** [PAY-07](pay.md#pay-07) · [OPS-06a](ops.md#ops-06a)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Advance a test clock over the retention boundary with completed, disputed and pending fixtures sharing the same cleanup schedule.

**Design rule.** Private bytes expire under the disclosed policy. Pending and protected disputes retain necessary evidence until resolved. Public research publication is separate.

**Work to deliver**

1. Implement restartable expiry and deletion with an explicit authorized expired status.
2. Retain minimal deduplication and reconciliation records under their own policy.
3. Apply deletion markers during restore and exclude private orders from every public ledger export.

**Acceptance cases**

- Run cleanup twice and restart halfway.
- Resolved expired bytes disappear and an authorized client sees expiry.
- A pending archive remains recoverable and an old backup cannot republish removed material.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Before-and-after inventory of private objects, retained fields and public snapshot membership.

**Rollback and recheck.** Suspend cleanup, inspect retention holds, reapply deletion records and confirm no expired object becomes downloadable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-07

**Build the simulated payment acceptance harness**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-07](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-01b](api.md#api-01b) · [PAY-06a](pay.md#pay-06a)<br>
**Direct handoff** [PAY-07a](pay.md#pay-07a)

**Inspect** [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go) · [`verifier/gateway/x402.go`](../../verifier/gateway/x402.go) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py)

**Baseline.** Compare current fake settlement assertions with the evidence needed to count orders, actual executions, provider attempts, confirmations and delivered bytes independently.

**Design rule.** Tests use controlled clocks, local stores, inert job fixtures and instrumented provider doubles with no live credentials or networks.

**Work to deliver**

1. Provide deterministic boundaries for upload, admission, result commit, settlement, reply and download.
2. Record independent counters and digest comparisons for HTTP, MCP and cross-transport retries.
3. Keep any authorized network exercise separate from CI evidence.

**Acceptance cases**

- Exercise refusal, authorization expiry, interrupted upload, duplicate and changed input, concurrent submission and wrong-caller retrieval.
- Require zero runs for pre-admission failures and one run for replayed accepted work.
- Identify every fixture as simulated.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Repeatable fixture manifest, local command and expected-versus-observed counts by transport.

**Rollback and recheck.** Isolate a failing fixture, preserve its deterministic inputs and withhold any unsupported payment claim.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)

## PAY-07a

**Prove restart and lost-reply behavior across every write gap**

**Owner** Order state engineer<br>
**Independent review** Reliability tester<br>
**Contract** [PAY-07](../../README.md#orders-and-payment) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-04a](api.md#api-04a) · [PAY-07](pay.md#pay-07)<br>
**Direct handoff** [API-05a](api.md#api-05a) · [OPS-03b](ops.md#ops-03b)

**Inspect** [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Terminate a disposable service process at each recorded boundary and recover using only its persistent data and the original client handle.

**Design rule.** Every successful retry returns one order, at most one confirmed charge and identical result bytes. Unresolved outcomes stay visible.

**Work to deliver**

1. Run disk exhaustion, lost response, timeout, crash on either side of settlement, failed delivery and repeated download scenarios.
2. Exercise cleanup after retention and recovery while pending.
3. Include a deliberately ambiguous provider outcome that requires operator review.

**Acceptance cases**

- Compare pre-crash and post-restart job, attempt, confirmation and digest records.
- Demand zero submissions for failed storage and no second submission for unknown outcomes.
- Recheck independent offline verification after download.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Machine-readable failure matrix and process restart logs with simulated scope clearly marked.

**Rollback and recheck.** Quarantine the failing build, preserve the last compatible store reader and rerun the affected crash sequence against the repaired build.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Orders and payment](#orders-and-payment--agent-tasks)
