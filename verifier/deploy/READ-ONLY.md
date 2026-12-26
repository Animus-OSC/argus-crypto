# Public archive reader

This mode serves one verified snapshot over HTTP and MCP. It needs a trusted public key, an independently selected release digest and the archive directory. It never loads a signing key, initializes a payment client, runs a sandbox probe or accepts jobs. The server continues to use the verified bytes in memory if the source directory changes.

## Local verification

Run these commands from the repository root. They use the original reference snapshot and an already installed Linux CLI. Confirm the archive key and the pinned digest against an independent trusted copy before using any third-party distribution.

```bash
work=$(mktemp -d)
python3 - "$work/read-only.json" <<'PY'
import json
from pathlib import Path
import sys
config = json.loads(Path("verifier/deploy/read-only.json").read_text())
config["ledger"] = str(Path("ledger").resolve())
config["trust"] = str(Path("ledger/ledger.pub").resolve())
Path(sys.argv[1]).write_text(json.dumps(config))
PY
argus-verify serve --config "$work/read-only.json"
```

In a second terminal at the repository root, fetch the same evidence twice. The client requires a fresh destination inside an existing directory controlled by the caller.

```bash
work=$(mktemp -d)
pin=02255dace0f078d6f9f02d4cb5c695007590fba231c4cebc64177a4c3b5d5236
read_archive() {
    python3 -B verifier/scripts/gateway_client.py --url http://127.0.0.1:8402 \
      --operation archive --request crypto-notes/000007/quick \
      --trust ledger/ledger.pub --snapshot-sha256 "$pin" "$@"
}
read_archive --output "$work/http"
read_archive --mcp --output "$work/mcp"
diff -r "$work/http" "$work/mcp"
argus-verify verify-seal --trust ledger/ledger.pub --bundle "$work/mcp"
```

Both downloads should yield the same archive digest. Both seal checks succeed. The recorded outcome remains `FAILED`. The client verifies the pinned HTTP ledger even when it retrieves the entry and binary attachment over MCP. It checks the signed inventory in a private staging directory before installing it. No account, public compute endpoint or wallet is involved. Treat all evidence text as untrusted data.

## Read contract

| Anonymous operation | Result |
|---|---|
| `GET /` | Name, CLI version, declared capabilities, limits and enabled routes. |
| `GET /healthz` | Lightweight process liveness. |
| `GET /readyz` | Snapshot digest, signer, time of startup verification, worker count, queue depth and enabled capabilities. The freshness policy is `pinned_at_startup`. |
| `GET /v1/catalog` or `list_profiles({})` | Catalog v1 with exact profile revisions, declared requirements and eligibility. An archived row gives both seal and transport digests. |
| `GET /v1/ledger` | Exact pinned JSON including its trailing newline. |
| `read_ledger({})` or `read_ledger({"profile":"crypto-notes/000007/quick"})` | Summary or full entry on the same snapshot. |
| `GET /v1/bundles/{seal_sha256}` | Gzip archive by complete seal identifier including the `sha256:` prefix. `X-Argus-Archive` identifies the compressed bytes. |
| `read_bundle({"profile":"crypto-notes/000007/quick"})` | Structured profile, snapshot, seal and archive digests plus one embedded `application/gzip` resource with base64 content. |
| `GET /.well-known/agent-registration.json` | No payment support and an empty registration list. |

The service sets `Cache-Control: no-store`, a generated `X-Request-ID` and the prefixed SHA-256 of the exact ledger JSON in `X-Argus-Snapshot`. The MCP result includes the same snapshot in `_meta["animusosc.com/snapshot"]`. The ledger digest and seal bind the evidence. The transfer digest identifies a particular compression of those files.

MCP uses stateless JSON-RPC POST to `/mcp`. The default reader uses `server/discover` on `2026-07-28`, with method, tool and version headers and matching version metadata. The client also supports `--mcp --protocol` with `2025-11-25`, `2025-06-18` or `2025-03-26` through initialization and tool listing. A notification receives 202 and dispatches no work. An application error can appear in a 200 result with `isError` set.

Public execution calls are absent from discovery. Direct calls to disabled operations receive 403 without a payment challenge. Unexpected tool arguments are refused. The service returns 404 for an unknown bundle, 413 for an oversized POST, 415 for an unsupported explicit media type and 429 with `Retry-After` on overload. Handled request errors identify the request, error code and retry policy. A failed publication does not change an already running reader.

## Deployment and rollback

Use [read-only.json](read-only.json) with absolute paths to files controlled by the publisher. Keep the public key and digest under separate change control. The reader checks all bundles against the public key, rebuilds the ledger, checks both views and requires the pinned JSON digest before binding the port. Every configured ledger, including on an execution gateway, follows this rule. Remove all three ledger fields to run an execution gateway without a published snapshot.

Keep the reader on loopback behind a dedicated proxy. Configure the proxy to replace the forwarding header and enable `behind_proxy` only when direct connections cannot bypass it. The configuration disallows worker paths, private keys, settlement credentials, live profiles and registry IDs. Incoming bodies are limited to 4 MiB. Each archive permits 256 artifacts of at most 16 MiB each and 64 MiB combined, plus a 256 KiB seal. The reader retains at most 64 MiB of compressed archives in total. The client allows extra space for gzip and tar metadata.

For an update, keep the old instance and immutable directory available. Start a second reader on another loopback port with the approved digest and public key. Check readiness, download the reference archive by both transports and verify locally. The operator switches the proxy only after these checks. On refusal or regression, leave or return the proxy to the previous verified instance. Stop the retired instance after draining reads. Preserve both identifiers and the failed verification report. Stop serving an affected snapshot if its content is withdrawn, even when its signature remains valid.

Run `go test -count=1 -run 'Test(ReadOnly|Discovery)' ./gateway` from `verifier/` to exercise the bundled Python client, both transports, all archived entries and refusal cases. These tests use loopback and do not need a worker.
