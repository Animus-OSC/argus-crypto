# Local archive operations

This guide covers the single-host [read-only reader](../verifier/deploy/READ-ONLY.md), a [systemd unit](../verifier/deploy/argus-reader.service) and a [Caddy example](../verifier/deploy/Caddyfile.reader). Both listeners bind only to IPv4 loopback. There is no public TLS endpoint. Keep the host restricted to the operator, reader and proxy. The configuration uses one shared quota for local requests. It does not trust caller-provided forwarding headers. Internet deployment, workers, simulations, payment data, signing keys and container images are outside this installation.

## Prerequisites and approval

Use a trusted Linux x86-64 host with Python 3.12 or later, a local filesystem supporting flock, atomic rename and directory sync, and an independently authenticated, complete reader kit. Check the binary digest, script inventory, key, current publisher policy and approval of each generation separately. The development kit is unsigned. Use it only in a disposable evaluation. The [snapshot guide](SNAPSHOTS.md) describes staging. The manifest digest identifies a generation including the verifier build. A ledger SHA-256 alone does not identify this generation.

Have an authorized operator keep the following local file under change control outside all stores. The placeholders represent lowercase hexadecimal strings of exactly 64 characters. The file maps each approved manifest SHA-256 to the SHA-256 of its exact verifier executable. The local list is an access decision. It is not a signature or a source of publisher identity.

```json
{
  "version": "argus.reader-approval/v1",
  "allow": {"APPROVED_MANIFEST_SHA256": "APPROVED_BINARY_SHA256"},
  "withdrawn": []
}
```

Use an operator-owned or root-owned file without group or other write permissions. Reject stale copies. Maintain a separate history of approvals and withdrawals. Entries in `withdrawn` take precedence over `allow`. Approval is checked on each maintenance command and by the service preflight. A live process keeps serving its in-memory generation until it is taken out of service. A withdrawal requires immediately stopping routing and stopping that process.

## Prepare, copy and activate

Run from the authenticated kit directory. Supply `SOURCE` as a previously staged store, `GEN` as the separately approved manifest digest, `KEY` as the independently authenticated ledger public key and `POLICY` as the operator file. Set `BACKUP` and `RESTORED` to distinct new paths under separate, trusted operator-owned directories. Never use symlinks or locations writable by other users. Quiesce modifications to the inputs and approvals throughout the operation.

```sh
set -eu
umask 077
reader_store() {
    python3 -IB verifier/scripts/reader_store.py --verifier "$PWD/argus-verify" \
        --trust "$KEY" --policy "$POLICY" "$@"
}
reader_store --source "$SOURCE" --copy "$GEN" --destination "$BACKUP"
reader_store --source "$BACKUP" --copy "$GEN" --destination "$RESTORED"
reader_store --source "$RESTORED" --activate "$GEN"
reader_store --source "$RESTORED" --check
```

A copy reconstructs the approved snapshot under a temporary directory, checks its identity again and renames it into place. It excludes active pointers, arbitrary files beside the snapshot, private configuration and order stores. Keep independent copies of the exact approved kit, trusted key and policy history. Do not restore a policy from the backup in place of the current one. A copy creates no active configuration. Activation atomically replaces `current.json` with absolute local paths. A refusal exits 2. After power loss or an I/O failure, check the resulting paths and pointers before retrying. Do not overwrite an unverified destination.

## Supervised installation

1. Use a dedicated non-login `argus-reader` user and group, separate from the operator and proxy. Place the authenticated kit at `/opt/argus-reader`, owned by root with no service write access. Install the trusted key and policy as `/etc/argus-reader/ledger.pub` and `/etc/argus-reader/approval.json` with owner root, group `argus-reader` and mode 0640. Do not place private material in these directories.
2. For the first installation, restore to the final location `/var/lib/argus-reader` under a trusted root-owned parent. Perform maintenance as its owner. After activation, grant the service group read and traverse access to the verified store and pointer only. Use mode 0750 for directories and 0640 for files. Repeat the permission check after every activation because a new pointer is private by default. Do not move an activated store. Regenerate its pointer at the final path if a location changes.
3. Install the unit under `/etc/systemd/system/`. Inspect the service command paths. Run `systemd-analyze verify --man=no /etc/systemd/system/argus-reader.service`, reload the unit definitions and start the reader. Confirm the service identity can read the public data and cannot modify the application or store. Inspect `/healthz` and `/readyz` on 127.0.0.1 port 8402. Check the expected snapshot digest, signer, verification time and disabled execution, simulation and settlement capabilities.
4. Validate the Caddy file with `caddy validate --config verifier/deploy/Caddyfile.reader --adapter caddyfile`. Run a separate unprivileged Caddy process with this file and a private configuration directory. Port 8403 exposes only selected local routes. Caddy drops authentication, cookie and payment headers and allows requests of up to 4 MiB. Do not reuse this proxy for private orders. Repeat the HTTP and MCP checks in the [reader guide](../verifier/deploy/READ-ONLY.md) against port 8403. Check that the digest, actual bytes and offline verification match the direct connection.
5. Before routine shutdown, remove the process from routing, drain active transfers and then use SIGTERM. The local proxy allows 2 seconds for dialing and 25 seconds for response headers. Reader clients use a 30-second socket timeout. The reader has a 5-second header timeout, 30-second read timeout, 240-second write ceiling and a 120-second shutdown deadline. The unit allows 135 seconds to stop. The write ceiling exceeds the drain window. Interrupted public reads may be retried against the same approved digest. There are no writable orders in this service.

The unit is an installation candidate. Its syntax and executable references can be checked without starting it. Actual systemd isolation, memory limits and boot behavior require verification under the target service account on the intended host. Do not relax host policy to compensate for a failed start.

## Upgrade, rollback and degraded operation

The operator stages each candidate separately. Preserve the prior complete kit, configuration, verified generation and current approvals. Test the replacement on a second isolated host or disposable local ports. Keep the existing generation in service during candidate verification. Record the generation, readiness timestamp, archive digest and smoke results. Route to the new process only after a successful check. For a single fixed-port installation, plan an outage while replacing the stopped unit and its data. Never move a live store or migrate an order database using this tool.

If a publication fails, compare the previous ready response and the served snapshot with the approved values. A healthy existing process does not prove its backing files are recoverable. Prevent restart against damaged media. Restore to a fresh path and verify before switching. The preflight checks the exact pointer, executable and generation. Stop on an unknown schema, withdrawn generation, incompatible binary or unrecoverable copy. Roll back only to a still-approved generation with its matching binary. If none qualifies, keep routing disabled. The publisher owns approval and withdrawal decisions. The service operator owns cutover and restoration. A privacy incident also requires the privacy reviewer to authorize resumption.

## Retention and incident response

| Data | Purpose and access | Retention and disposal |
|---|---|---|
| Public signed files, manifest and key | Local clients verify the approved archive. Only the operator may write the store. | Preserve approved generations and a separate verified restore copy for rollback. Review monthly. Remove withdrawn entries from routing immediately and prevent reactivation from backups. |
| Source address and request bodies | The local service enforces a shared quota and parses requests in memory. The proxy replaces forwarding information. | No persistent request store or proxy access log. Drop request data on completion. In-memory quota state ends at process exit. |
| Process and startup diagnostics | Restricted operator journal for failures and correlation. May include private file paths or local bind addresses. | Configure a maximum of seven days on the designated host. Exclude journals from backups. Share only reviewed error codes, build IDs and public digests. |
| Recovery reports | Operators and reviewers inspect public digests, durations and boolean outcomes. | Keep for 30 days in restricted storage. Delete temporary rehearsal directories at exit and review leftovers after interruption. |

Configure and verify these retention rules on the host before enabling service. The unit does not configure global journal retention. Do not send credentials, private identifiers, order references or personal data to a reader. On accidental disclosure, stop affected exports, isolate the data, restrict access to all copies, notify the privacy reviewer through the [private reporting policy](https://github.com/Animus-OSC/.github/blob/main/SECURITY.md) and record the affected digests. Block restoration, purge affected caches and remove restricted copies according to the incident decision. Publish any reviewed correction under a new identity. Copies already downloaded by third parties cannot be recalled by this service.

## Local rehearsal

From the source checkout with the candidate binary available, run the following checks. The recovery script uses disposable state, an explicit synthetic approval, loopback and ordinary archive reads. It corrupts a temporary copy, tests a withdrawal, restores privately, compares old and new deliveries and checks for synthetic privacy markers. Only its isolated test policy is reset during this drill. No system files, active services or external payment providers are involved.

```sh
python3 -BS -m unittest discover -s verifier/scripts -p test_reader_store.py
python3 -B verifier/scripts/check_reader_recovery.py --verifier "$READER" \
    --caddy "$CADDY" --systemd-analyze "$SYSTEMD_ANALYZE"
```

Supply absolute paths for the optional proxy and unit validator. Omitted checks report `NOT_RUN`. Unit validation points executable references at the supplied binary in a disposable unit file. It does not start systemd. Proxy validation changes only the two ports for the temporary local server. A successful rehearsal does not establish readiness of a public deployment.
