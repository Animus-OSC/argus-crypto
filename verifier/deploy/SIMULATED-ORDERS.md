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

Confirmation records authorization before copying the archive. The service verifies the durable archive digest before recording a settlement intent and checks it again before recording the single simulated receipt. This local receipt and count are committed together. No outside party is called. A lost reply can therefore be resolved by resending the exact confirmation. A pending order allows access to its verified result. If a snapshot changed before a copy was made, restore the original snapshot for recovery. Retain archived versions until outstanding orders are resolved.

Quotes expire after ten minutes. The delivery period is 24 hours after completion. Pending orders retain their bytes until resolved. Expiry is enforced on startup and on the next authorized access to that order. The private copy is removed after an expiry record is committed. The original public fixture is unaffected. Order metadata, bearer digests and receipts remain for replay protection. Use a fresh isolated store for a new exercise. Orders are capped at 1,024 records per store. The admission budget for new records and archives is 128 MiB. Keep additional disk space for metadata, temporary files and recovery. This rehearsal has no background deletion service, external reconciliation, refunds or production settlement.

From `verifier/`, run `go test -count=1 -race -run '^TestSimulation' ./gateway`. Tests reopen the state at five boundaries, exercise competing callers and shared processes, compare HTTP and MCP downloads, and enforce credential binding, cancellation, expiry, quota and corruption behavior.
