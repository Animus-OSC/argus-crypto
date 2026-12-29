# Rehearsing order recovery

The optional `simulation_store` setting selects a **private dry-run rehearsal**. Each order uses a verified archived fixture. The operation checks whether a caller can confirm a quote, lose a reply and retrieve the same evidence after restart. It neither executes the research procedure nor contacts a provider. The simulated unit is an internal test counter without monetary value. The existing x402 adapters are outside this contract.

## Start a disposable instance

Run from the repository root with the Linux CLI installed. Verify the original reference digest and publisher key as described in [the archive guide](READ-ONLY.md). The example uses the configured loopback port, which must be free.

```bash
work=$(mktemp -d)
python3 - "$work" <<'PY'
from pathlib import Path
import json, sys

work = Path(sys.argv[1])
store = work / "orders"
store.mkdir(mode=0o700)
config = json.loads(Path("verifier/deploy/read-only.json").read_text())
config.update(mode="dry-run", simulation_store=str(store.resolve()),
              ledger=str(Path("ledger").resolve()),
              trust=str(Path("ledger/ledger.pub").resolve()))
(work / "simulation.json").write_text(json.dumps(config))
PY
argus-verify serve --config "$work/simulation.json"
```

Use a dedicated local store on a filesystem supporting Linux advisory locks, hard links, atomic rename and directory synchronization. Its absolute directory must be owned by the service user with mode 0700 and must be separate from the ledger. A worker, a signing key, a configured provider, browser origins, proxies and public listeners are all refused. The read-only archive routes remain available. Discovery advertises `simulated_orders` separately from `durable_orders` and `settlement`, both of which remain false.

## Exercise recovery

Run the following in a Python console in a second terminal. For an actual client, persist the ID and bearer securely before the first call. In this example both remain in the interpreter. Keep that console open while restarting the gateway with the same configuration and store.

```python
import hashlib, json, secrets, urllib.request

order_id = secrets.token_hex(32)
credential = secrets.token_hex(32)
url = "http://127.0.0.1:8402/v1/simulated-orders/"

def call(action, **fields):
    body = json.dumps(dict(order_id=order_id, **fields)).encode()
    headers = {"Authorization": "Bearer " + credential,
               "Content-Type": "application/json"}
    req = urllib.request.Request(url + action, body, headers)
    with urllib.request.urlopen(req, timeout=10) as response:
        return response.read() if action == "result" else json.load(response)

quote = call("quote", profile="crypto-notes/000007/quick")
assert quote["terms"]["operation"] == "archive-rehearsal"
accepted = call("confirm", quote_sha256=quote["quote_sha256"])
assert accepted["simulated_charges"] == 1
# Restart the gateway with the same store here.
assert call("confirm", quote_sha256=quote["quote_sha256"]) == accepted
assert call("status") == accepted
archive = call("result")
assert "sha256:" + hashlib.sha256(archive).hexdigest() == quote["terms"]["archive_sha256"]
```

The archived verdict in this example is `FAILED`. It is a definite outcome. `INCOMPLETE` and `ENVIRONMENT_MISSING` fixtures remain downloadable with zero simulated charges.

## Version 1 contract

All requests use JSON POST under `/v1/simulated-orders/`. Each request includes `order_id`, a caller-generated, independent 32-byte random ID in lowercase hex. Send another 32 random bytes in lowercase hex as `Authorization: Bearer <credential>`. Never put the credential in a URL, tool argument or diagnostic. The client retains possession of the credential. The service stores its digest. There is no account service, lost-key recovery or administrative impersonation route.

| HTTP suffix | MCP tool | Additional required field | Effect |
|---|---|---|---|
| `quote` | `sim_order_quote` | `profile` | Bind the order to the caller, profile revision, snapshot, seal, archive, one-unit terms and expiry. Repeating an existing request returns its order. |
| `confirm` | `sim_order_confirm` | `quote_sha256` | Accept that exact quote or resume the same authorized operation. The digest is opaque to the caller. |
| `status` | `sim_order_status` | None | Return the original terms, timestamps, transition history, receipt and current simulated count. |
| `cancel` | `sim_order_cancel` | None | Cancel before confirmation. A second cancellation returns the existing cancellation. |
| `result` | `sim_order_result` | None | Recover verified bytes without repeating the operation. |

The MCP tools accept the same JSON fields in their arguments and use the same HTTP authorization header. No endpoint accepts payment metadata. HTTP responses carry `argus.simulated-order/v1` JSON except a successful result, which is `application/gzip` with the archive identity in `X-Argus-Archive`. MCP returns the order in structured content and a separate binary resource on recovery. The final history entry describes execution of the archive copy, delivery availability and simulated settlement independently. Times are UTC Unix seconds.

Orders accept at most 4 KiB of JSON arguments. Invalid fields return 400, a missing credential 401, and an unknown order or wrong holder 404. Changed input, changed terms and invalid transitions return 409. Expired private retrieval returns 410. Storage refusal or lock timeout returns 503. Read the status and retry with the original identifiers. Creating another ID creates a different order. MCP application errors have `isError` set.

## Durability and limits

A directory lock serializes transitions across processes. The implementation waits up to two seconds for that lock. It stores each order as a private JSON record with a checksum, using a synchronized temporary file, atomic rename and directory synchronization. The store is trusted operator state. A checksum detects accidental damage and gives no protection against malicious modification by the operator.

Confirmation persists authorization before copying the archive. The service checks the durable archive digest before recording the settlement intent and again before claiming the single simulated attempt. The claim, write-once outcome and terminal response are separate commits. The terminal record includes the receipt and simulated count. After a crash, a claimed attempt can only be looked up. A lost acknowledgment never permits a second submission. Pending orders allow access to the verified result. If a snapshot changed before a copy was made, restore the original snapshot for recovery. Retain archived versions until outstanding orders are resolved.

Quotes expire after ten minutes. The delivery period is 24 hours after completion. Pending orders and open disputes retain their bytes until resolved. An unsent intent past its authorization deadline becomes a free delivery. A claimed attempt can still be reconciled after that deadline. Expiry is enforced on startup and on the next authorized access to that order. The private copy is removed after an expiry record is committed. The original public fixture is unaffected. Order metadata, bearer digests and receipts remain for replay protection. Use a fresh isolated store for a new exercise. Orders are capped at 1,024 records per store. The admission budget for new records and archives is 128 MiB. Keep additional disk space for metadata, temporary files and recovery. This rehearsal has no background deletion service, external reconciliation, refunds or production settlement.

From `verifier/`, run `go test -count=1 -race -run '^TestSimulation' ./gateway`. Tests reopen the state at the copy and intent boundaries, kill child processes after the claim, local outcome and terminal writes, exercise competing callers and shared stores, and compare HTTP and MCP downloads. Additional cases cover a failed directory sync acknowledgment, interrupted delivery, malformed records, short writes, expiry, quota and recovery.
## Rehearse an uncertain result

Set the optional `simulation_outcome` field in the private gateway configuration before creating a quote. The chosen scenario is part of the quote digest. A request cannot override the scenario. Changing the setting later affects new quotes only.

| Setting | First confirmation of an eligible order | Replay of the original confirmation |
|---|---|---|
| Omitted | One simulated unit, receipt issued | Same receipt |
| `refuse` | Refused, zero units | Same refusal |
| `timeout-accepted` | Pending, no confirmation | Original acceptance, one simulated unit |
| `timeout-refused` | Pending, no confirmation | Original refusal, zero units |
| `inconsistent` | Response references another attempt, pending | Original acceptance from the local journal |
| `timeout-unknown` | Pending, no confirmation | Up to three inconclusive lookups, then `review_required` |

The last history entry gives the current states. Check `settlement` and `simulated_receipt` before interpreting the count. A pending count of zero means no confirmation has been recorded. A successful HTTP status alone says nothing about settlement. Read `status` or `result` without attempting reconciliation. Repeat `confirm` with the original quote digest for a single lookup. The server preserves `attempt_reference`, `attempt_claimed_at` and `lookup_count` across restarts. After `review_required` further retries wait for a private decision.

### Private support and review

The local store owner handles simulated disputes. If the charged archive is missing or corrupt before expiry, authorized access opens a single `disputed` case. Read `status` to obtain the support reference. Keep the ID, bearer, receipt, private records and evidence out of public reports. Stop all writers, preserve the original journal, and restore the exact archive from a separately verified backup. On the next authorized access the service checks the original digest and marks matching bytes `restored` with a new 24-hour recovery interval. If restoration fails, leave the case open and record the resolution or credit decision privately. A live refund requires a separate provider and procedure.

For an inconclusive simulation only, the store owner investigates the original attempt. If the outcome cannot be established, leave it pending. Otherwise, with writers stopped, save a single JSON object in `<order_id>.review` under the store with mode 0600, owned by the service user. Use exclusive creation. The only fields are `reference` (exact `attempt_reference`), `decision` (`accepted` or `refused`), and `evidence_sha256` (64 lowercase hexadecimal characters identifying the reviewed evidence). Keep the dated decision, reviewer identity and source evidence in a separate private log. Restart the service and repeat the original confirmation. The gateway checks the binding, rejects conflict with a known outcome, and records the evidence digest in the terminal order. A later edit cannot reverse a terminal decision. The operator is trusted to validate the evidence. No remote review interface exists.

Retain the store as a unit. The write-once `.outcome` files and the private order journal prevent duplicate decisions. Restore the latest expiry markers before making a backup available. Restoring only the old bytes cannot resurrect a result with a current expiry marker. Reverting the entire journal to a stale backup can lose later decisions and is unsupported. On startup only numbered private `.argus-` and `.sim-order-` staging files in the dedicated store are cleaned under the directory lock.

## Private diagnostics

`GET /v1/simulation/metrics` returns `argus.simulation-metrics/v1` on the simulation listener. Every local client with access to this listener can see aggregate counts. Keep this listener private. The archive-only service has no such route.

- `store` is calculated from committed orders under the directory lock. It counts orders, completed copies, attempt claims, confirmed simulated units, refusals, pending decisions, reviews, disputes, cancellations, expirations and lookups. `oldest_pending_seconds` is measured from the original intent. An attempt claim may precede a crash before the outcome write.
- `process` counts handled simulation requests, rejected requests, failed store operations, failed HTTP archive writes and cumulative handler time in microseconds. These counters reset on restart and exclude requests rejected by the outer HTTP guard. Handler time excludes network delivery. No worker or CPU usage is inferred from it.
- Structured simulation logs use allowlisted actions and reason codes. They exclude request bodies, private identifiers, bearer values and storage paths. Protect process logs, inspect them locally and discard them after the exercise. Keep only sanitized aggregate reports.
- During a rehearsal, investigate any storage failure, open dispute, or pending decision needing review. Pause new orders, retain the current journal and resolve outstanding cases before resetting the store. These signals establish no production throughput or uptime guarantee.
