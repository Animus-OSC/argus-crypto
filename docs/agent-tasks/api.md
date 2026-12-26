# HTTP and MCP · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#http-and-mcp)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [API-01](api.md#api-01) | Freeze public HTTP behavior and version boundaries | [SCOPE-03](scope.md#scope-03) · [SCOPE-04](scope.md#scope-04) · [DATA-03](data.md#data-03) |
| [API-01a](api.md#api-01a) | Pin MCP negotiation and message semantics | [API-01](api.md#api-01) |
| [API-01b](api.md#api-01b) | Expose protected order operations on both transports | [PAY-06](pay.md#pay-06) |
| [API-02](api.md#api-02) | Preserve outcome semantics across CLI and gateway | [CLI-09](cli.md#cli-09) · [CLAIM-03](claim.md#claim-03) · [API-01](api.md#api-01) |
| [API-02a](api.md#api-02a) | Deliver identical archived bytes over HTTP and MCP | [API-01a](api.md#api-01a) · [API-02](api.md#api-02) |
| [API-03](api.md#api-03) | Make capability discovery truthful in every mode | [API-01a](api.md#api-01a) · [PAY-01](pay.md#pay-01) · [OPS-01](ops.md#ops-01) |
| [API-03a](api.md#api-03a) | Bind discovery and dispatch to one catalog revision | [MAP-03a](map.md#map-03a) · [API-03](api.md#api-03) · [OPS-02](ops.md#ops-02) |
| [API-04](api.md#api-04) | Separate transport errors from research verdicts | [API-01a](api.md#api-01a) |
| [API-04a](api.md#api-04a) | Enforce safe retry behavior during refusal | [API-04](api.md#api-04) · [OPS-02a](ops.md#ops-02a) |
| [API-05](api.md#api-05) | Provide a standalone read-only client | [API-03a](api.md#api-03a) · [API-04](api.md#api-04) |
| [API-05a](api.md#api-05a) | Certify independent MCP clients against the candidate | [API-05](api.md#api-05) · [PAY-07a](pay.md#pay-07a) |

## API-01

**Freeze public HTTP behavior and version boundaries**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-01](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-03](scope.md#scope-03) · [SCOPE-04](scope.md#scope-04) · [DATA-03](data.md#data-03)<br>
**Direct handoff** [API-01a](api.md#api-01a) · [API-02](api.md#api-02)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/schemas`](../../verifier/schemas) · [`docs/CRYPTO-VERIFIER-SPEC.md`](../../docs/CRYPTO-VERIFIER-SPEC.md)

**Baseline.** Capture TestPublicPages, TestRequests and TestChallenge in a local harness. Compare the observed routes and envelopes with the specification.

**Design rule.** Retain compatible v1 clients. Give incompatible envelopes distinct version identifiers.

**Work to deliver**

1. Publish a machine-readable route inventory with methods, request IDs, limits, authentication and cache policy.
2. Bind request and response examples to schemas and a contract test for each advertised operation.

**Acceptance cases**

- Replay the v1 examples and validate status, headers and field types.
- Reject unsupported media and unknown request fields without dispatch.
- GET / returns the service identity, version and capabilities, while GET /healthz separates liveness from readiness.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Route-to-test table, sanitized request pairs and a readable compatibility diff.

**Rollback and recheck.** Restore the last published schema set and confirm existing clients still decode all fixtures.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-01a

**Pin MCP negotiation and message semantics**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-01](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-01](api.md#api-01)<br>
**Direct handoff** [API-02a](api.md#api-02a) · [API-03](api.md#api-03) · [API-04](api.md#api-04)

**Inspect** [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go) · [`docs/CRYPTO-VERIFIER-SPEC.md`](../../docs/CRYPTO-VERIFIER-SPEC.md)

**Baseline.** Record TestCurrentProtocol and TestOlderProtocols handshakes, metadata, notifications and unsupported calls.

**Design rule.** One negotiated protocol governs each request. Notifications have no execution side effects.

**Work to deliver**

1. Document supported transports and the accepted modern and legacy version matrix.
2. Validate method, tool name, parameters and version across headers and body before dispatch.

**Acceptance cases**

- Run discovery or initialize followed by listing and a free read for each version.
- Reject conflicting metadata and unsupported methods with stable errors.
- A notification has no result or job.
- read_ledger returns a summary without arguments and the full requested entry by profile ID, both tied to the same snapshot as GET /v1/ledger.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 -run '^(TestCurrentProtocol|TestOlderProtocols)$' ./gateway`.

**Review evidence.** Per-version message transcripts with request IDs, response types and dispatch counts.

**Rollback and recheck.** Withdraw the incompatible version advertisement and rerun the last supported handshake set.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-01b

**Expose protected order operations on both transports**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-01](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [PAY-06](pay.md#pay-06)<br>
**Direct handoff** [PAY-07](pay.md#pay-07)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/schemas`](../../verifier/schemas) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go)

**Baseline.** List the existing routes and tools to demonstrate that a lost synchronous reply cannot be recovered through either surface.

**Design rule.** One access policy and one order record govern status, cancellation, reconciliation status and recovery across HTTP and MCP.

**Work to deliver**

1. Publish versioned route and tool schemas with scope, expiry, errors and safe retry instructions.
2. Connect both adapters to the same authorized operations and expose only enabled capabilities.

**Acceptance cases**

- Poll an order by HTTP and recover by MCP with the same authorized identity.
- Reject another caller and a late cancellation.
- Expired orders return the documented disposition.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Paired traces for pending, ready, cancelled, expired and refused requests.

**Rollback and recheck.** Disable new submissions first and retain compatible retrieval for all existing commitments.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-02

**Preserve outcome semantics across CLI and gateway**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-02](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [CLI-09](cli.md#cli-09) · [CLAIM-03](claim.md#claim-03) · [API-01](api.md#api-01)<br>
**Direct handoff** [API-02a](api.md#api-02a) · [PAY-04a](pay.md#pay-04a)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/runner/bundle.go`](../../verifier/runner/bundle.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/schemas`](../../verifier/schemas)

**Baseline.** Compare the gateway Result against the CLI assessment of one archived incomplete run and the 000013 fixture with no run receipt.

**Design rule.** All channels project one assessment. An absent optional receipt stays null.

**Work to deliver**

1. Freeze the argus.gateway-result/v1 schema and operation, verdict, payment, assessment, receipt, seal and seal digest fields.
2. Map fields from verified output and keep versioned order data separate.

**Acceptance cases**

- Compare CLI and HTTP verdicts, limitations, evidence IDs and seal digest on identical fixtures.
- Reject inconsistent result metadata and avoid manufacturing a missing receipt.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Field-level equivalence report for an authentic failed, incomplete and resource-limited result.

**Rollback and recheck.** Revert the projection adapter and rerun the frozen v1 consumer fixtures.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-02a

**Deliver identical archived bytes over HTTP and MCP**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-02](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-01a](api.md#api-01a) · [API-02](api.md#api-02)<br>
**Direct handoff** [SCOPE-05a](scope.md#scope-05a) · [PAY-05](pay.md#pay-05)

**Inspect** [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py)

**Baseline.** Capture the HTTP archive and the separate gzip resource in the MCP result for one prepared synthetic output.

**Design rule.** Both responses use the same stored archive. No second execution or archive regeneration is required.

**Work to deliver**

1. Marshal the archive once and share its bytes through the documented HTTP encoding and MCP resource.
2. Keep summary and structured content free of duplicate archive bytes.
3. Validate the completed download before exposing the result.

**Acceptance cases**

- Extract both copies and compare their digests to the original.
- Verify both offline under the fixture key.
- Reject missing resources, truncated transfers and mismatched seals.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Archive digests, offline verifier output and sanitized resource metadata.

**Rollback and recheck.** Restore the prior encoding adapter and confirm the original archive remains retrievable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-03

**Make capability discovery truthful in every mode**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-03](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-01a](api.md#api-01a) · [PAY-01](pay.md#pay-01) · [OPS-01](ops.md#ops-01)<br>
**Direct handoff** [API-03a](api.md#api-03a)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/gateway/config.go`](../../verifier/gateway/config.go) · [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go)

**Baseline.** Compare the static tool list, instructions and registration document with accept_poc=false and with free operation.

**Design rule.** All discovery surfaces derive from the same enabled capabilities. Only information retrieval can advertise read-only behavior.

**Work to deliver**

1. Derive instructions, tools, billing flags, examples, annotations and registration data from effective mode.
2. Omit disabled program submission and hide all execution and payment tools on readers.
3. Expose only verified registrations.

**Acceptance cases**

- Check reader, free, simulated and mocked provider configurations.
- Disabled operations are absent and direct calls produce no work.
- A missing registration stays empty.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Side-by-side capability outputs and a configuration-to-tool assertion matrix.

**Rollback and recheck.** Restrict discovery and dispatch to the known reader set and verify no execution tool remains reachable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-03a

**Bind discovery and dispatch to one catalog revision**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-03](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-03a](map.md#map-03a) · [API-03](api.md#api-03) · [OPS-02](ops.md#ops-02)<br>
**Direct handoff** [API-05](api.md#api-05) · [PAY-02](pay.md#pay-02) · [OPS-04](ops.md#ops-04)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Compare the Live boolean in profiles with actual host capacity and repeat discovery after swapping a snapshot.

**Design rule.** An advertised profile revision must remain the revision used for the request, or require a fresh decision.

**Work to deliver**

1. Expose revision, source, resource needs and eligibility reasons for archived, local-only and live entries.
2. Tie catalog, verification and cached discovery to a snapshot identifier.
3. Invalidate stale metadata and check eligibility again before admission.

**Acceptance cases**

- Read the same revision by HTTP and MCP.
- Replace a map under the same ID and require refreshed terms.
- Keep an oversized profile visible but unavailable.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Catalog diff showing revised availability, invalidation and zero unintended admissions.

**Rollback and recheck.** Republish the previous catalog generation, invalidate derived lists and verify its original references.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-04

**Separate transport errors from research verdicts**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-04](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-01a](api.md#api-01a)<br>
**Direct handoff** [API-04a](api.md#api-04a) · [API-05](api.md#api-05)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go)

**Baseline.** Record how failure.status, failure.Code, RPC faults and tool isError appear to existing clients.

**Design rule.** Each failure has a safe code, message, correlation reference and explicit retry advice independent of transport status.

**Work to deliver**

1. Define a common error taxonomy with compatibility mappings for malformed, unknown, disabled, unavailable, conflicting, oversized, restricted and internal requests.
2. Propagate safe request IDs and distinguish accepted, completed and failed delivery.

**Acceptance cases**

- Replay one fixture per error on both transports.
- A valid FAILED bundle remains a completed result.
- An admission acknowledgment and MCP application error never appear as final assessments.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Error matrix with HTTP, RPC and application status plus redacted correlation examples.

**Rollback and recheck.** Restore compatible mappings, preserve correlation in diagnostics and retest legacy decoding.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-04a

**Enforce safe retry behavior during refusal**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-04](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-04](api.md#api-04) · [OPS-02a](ops.md#ops-02a)<br>
**Direct handoff** [PAY-07a](pay.md#pay-07a)

**Inspect** [`verifier/gateway/http.go`](../../verifier/gateway/http.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go) · [`verifier/gateway/gateway_test.go`](../../verifier/gateway/gateway_test.go) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py)

**Baseline.** Reproduce quota and occupied-slot refusals using TestOneRunAtATime and a fixed clock.

**Design rule.** Refused requests consume neither a payment nor a worker reservation. Clients retry only explicitly transient states.

**Work to deliver**

1. Retain 429 and 503 with bounded Retry-After where applicable.
2. Expose equivalent retry information on MCP and teach the client to stop on permanent failures.
3. Avoid automatic resubmission after an uncertain settlement.

**Acceptance cases**

- Exhaust a client bucket and occupy the last worker independently.
- Count zero new settlement calls for refusals.
- An eligible retry succeeds after recovery while invalid input remains rejected.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Clock-controlled traces, worker occupancy and provider call counts.

**Rollback and recheck.** Disable automated retries, keep manual recovery available and verify refusal codes remain stable.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-05

**Provide a standalone read-only client**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-05](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-03a](api.md#api-03a) · [API-04](api.md#api-04)<br>
**Direct handoff** [API-05a](api.md#api-05a)

**Inspect** [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py) · [`verifier/gateway/mcp.go`](../../verifier/gateway/mcp.go) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Run the client argument parser with a ledger-only request and identify compulsory execution and output arguments.

**Design rule.** Reading a public entry uses no wallet, signing key, worker or hosted model.

**Work to deliver**

1. Support browsing the catalog and ledger, inspecting an entry and following its pinned snapshot reference.
2. Render evidence as inert quoted content and include limitations and provenance.
3. Document a minimal read-only integration for Space and standalone use.

**Acceptance cases**

- Read an entry using only the standard library and a local snapshot server.
- A missing entry returns an actionable error.
- Synthetic instruction-like evidence stays text and causes no call.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Standalone transcript and a Space-compatible example with no private state or execution requests.

**Rollback and recheck.** Restore the prior client and keep the static verified ledger available through its versioned URL.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)

## API-05a

**Certify independent MCP clients against the candidate**

**Owner** Gateway engineer<br>
**Independent review** Client maintainer<br>
**Contract** [API-05](../../README.md#http-and-mcp) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [API-05](api.md#api-05) · [PAY-07a](pay.md#pay-07a)<br>
**Direct handoff** [CI-07](ci.md#ci-07) · [DIST-01c](dist.md#dist-01c)

**Inspect** [`verifier/gateway/mcp_test.go`](../../verifier/gateway/mcp_test.go) · [`verifier/scripts/gateway_client.py`](../../verifier/scripts/gateway_client.py) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md)

**Baseline.** Inventory protocol families exercised solely by in-process fixtures and compare them with the release support list.

**Design rule.** Each advertised family has an independent client transcript. A raw handler test alone cannot establish client compatibility.

**Work to deliver**

1. Pin a compatible real client for each advertised family in a local test harness.
2. Exercise reading, simulated order creation, status and offline archive retrieval.
3. Record selected versions, errors and acknowledged capabilities.

**Acceptance cases**

- Run discovery and a full simulated round trip for every supported family.
- A contradictory version declaration fails before work.
- No model, live provider or production credentials are contacted.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./gateway`.

**Review evidence.** Versioned client matrix, sanitized wire samples and exact recovered fixture digest.

**Rollback and recheck.** Remove an unverified family from the advertised matrix and confirm supported clients still negotiate successfully.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to HTTP and MCP](#http-and-mcp--agent-tasks)
