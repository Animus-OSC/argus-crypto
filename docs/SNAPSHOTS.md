# Immutable archive snapshots

A stored snapshot owns the two regenerated ledger files, the signed bundle set, a public verification key and a manifest. A directory named by the manifest's SHA-256 remains separate from the active read-only configuration. No step changes a signed input. These commands run under one Linux operator account in a trusted private working area. Keep the archive and executable stable for the duration of verification.

## Prepare a candidate

Set `reader` to a clean, independently trusted build of the verifier. Use a new store outside the source tree. The staging operation checks both readers, rebuilds the ledger and syncs the files before moving the finished directory into the store. The total staged bundle input, including seals, is limited to 64 MiB. The manifest accounts for the source, producer, renderer, policy, verifier build, catalog digest, signer, each seal and both rendered files.

```sh
set -eu
reader="$PWD/argus-verify"
store=$(mktemp -d)
pin=$(python3 -B verifier/scripts/snapshot.py --store "$store" \
  --verifier "$reader" --trust ledger/ledger.pub --stage ledger/bundles)
sha256sum "$store/$pin/manifest.json"
```

A matching checksum identifies the exact candidate. The operator confirms its provenance and approval separately. Creating a candidate leaves `current.json` untouched. A duplicate identity refuses replacement. A rejected candidate cannot alter an existing release. The tool accepts only the single-source v1 ledger contract. It does not merge corrections or authorize external results.

## Select or restore

Supply the independently reviewed digest. The selector regenerates the manifest using the trusted verifier and matching original catalog. A changed file, key or build blocks the switch. It replaces one entire read-only configuration atomically. Multiple writers using the same store are serialized by a directory lock.

```sh
python3 -B verifier/scripts/snapshot.py --store "$store" \
  --verifier "$reader" --trust ledger/ledger.pub --select "$pin"
```

The configuration is a starting point for a new loopback reader. It points directly at immutable files. Existing processes retain their in-memory snapshot. Check the candidate's health, ledger digest and sample evidence before routing readers to it. To restore an older version, select its reviewed digest with the corresponding retained verifier and key. Restart the reader under supervision and check both transports. Keep the previous verified service available during the switch. A pointer change does not restart a process or change traffic routing.

Keep the store and approvals outside user-controlled paths. The operator owns retention, backup and disaster recovery. Test restoration in a new private store before retiring any copy. Do not delete the only copy of a referenced result.
