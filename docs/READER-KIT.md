# Argus Crypto · Offline reader

This is an **unsigned development kit** for Linux x86-64. The archived evidence retains its original signatures. The candidate binary and checksum list have no release signature. Confirm the provenance of the distribution separately before trusting the executable. Historical signatures do not certify a design, identify a note's author or establish that a formalization captures the intended statement.

## Check the files

From the unpacked `argus-reader` directory, use Python 3.12 and the standard library. No compiler, service, wallet or external connection is needed. Confirm the reference fingerprint separately before attributing results to a publisher.

```sh
sha256sum -c CONTENTS.sha256
python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*
python3 -B verifier/scripts/check_reference.py
python3 -B verifier/scripts/trust_status.py --key ledger/ledger.pub --role ledger
```

The [key directory](KEY-STATUS.md) identifies an archival key only. The default current decision is `POLICY_UNAVAILABLE`. A matching fingerprint does not authorize a new release.

Open `index.html` locally to browse all 22 records. The archived JSON and Markdown remain under `ledger/`. The snapshot has 59 headline claims and 31 checked claims. The resource-limited 000013 record has five planned checks, zero reported checks and no workload receipt.

## Verify the evidence with Go

The compiled binary checks the recorded assessment against the sealed inputs. The following examples do not execute a note.

```sh
./argus-verify --version --details
./argus-verify --json list
./argus-verify --json verify-seal --bundle ledger/bundles/000007-quick --trust ledger/ledger.pub
./argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check
```

The third example must exit 0 with the original verdict `FAILED`. Comparing a record to itself also leaves that verdict unchanged and establishes zero additional executions. Two different profiles produce `NOT_COMPARABLE` with exit 2.

```sh
python3 -B verifier/scripts/compare_runs.py --json --verifier ./argus-verify \
  --left-trust ledger/ledger.pub --right-trust ledger/ledger.pub \
  ledger/bundles/000007-quick ledger/bundles/000007-quick
```

`build.json` links to the exact source and identifies the builder tools. `catalog.json` lists the embedded revisions and `sbom.cdx.json` describes the compiled dependency inventory. Use the [read-only operating guide](../verifier/deploy/READ-ONLY.md) with the kit folder as the working directory and the executable on `PATH`. Keep generated configuration and downloaded evidence outside this directory. The [snapshot guide](SNAPSHOTS.md) describes local staging and rollback.

The optional [order simulation](../verifier/deploy/SIMULATED-ORDERS.md) rehearses recovery with a private local store and archived files only. It runs no research and makes no real charges.

See the [revision history](HISTORY.md) for supplementary corrections and the [operator guide](READER-OPERATIONS.md) for backup and restoration.

Remove only the unpacked kit to uninstall. Retain user data and prior trusted versions separately.
