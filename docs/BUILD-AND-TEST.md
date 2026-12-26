# Building and testing Argus Crypto

The [snapshot guide](SNAPSHOTS.md) covers atomic selection and rollback. The [release contract](../README.md#public-release-requirements) and [assignment index](AGENT-TASKS.md) describe the target. Building a reader kit establishes no release approval. A passing offline check establishes no worker readiness.

| Role | Environment | External access |
|---|---|---|
| Archive reader | Python 3.12 standard library or a Linux x86-64 reader binary | None after acquisition |
| Builder | Clean Git checkout on Linux x86-64, Go 1.26.12, Git, Python 3.12 | One explicit dependency preparation |
| Portable CI | Ubuntu 24.04, build tools above, C compiler for the race detector, pinned test-only Python dependencies | Dependency preparation and evidence storage |
| Mandatory worker | Disposable unprivileged Linux x86-64 environment, isolation supported under its actual service identity, enforced memory and process limits | Prepared inputs only for synthetic tests |
| Public archive service | Linux x86-64 binary, pinned reference digest and independently selected public key | Local reads or explicitly configured HTTP clients |

## Build and test

Start at the root of a clean checkout. Use external directories for caches, environments, logs and output. The following preparation can contact the configured Go and Python package sources. The schema lockfile is test-only.

```sh
set -eu
export GOTOOLCHAIN=local
work=$(mktemp -d)
(cd verifier && go mod download && go mod verify)
python3 -m venv "$work/schema"
"$work/schema/bin/pip" install --no-deps -r verifier/schemas/core/schema-requirements.txt
"$work/schema/bin/pip" check
```

With the dependencies already prepared, the following works offline. `test_report.py` requires a new directory for each attempt. It inventories the module and test names before running the suite. Raw events, diagnostic output, hashes, command line, build identity, coverage, skip reasons and the summary remain together. Tests count separately from subtests and fuzz seeds.

```sh
export GOPROXY=off
(cd verifier && test -z "$(gofmt -l .)" && go vet ./...)
python3 -B verifier/scripts/check_reference.py
"$work/schema/bin/python" -B verifier/scripts/check_schemas.py --reference
"$work/schema/bin/python" -B -m unittest discover -s verifier/scripts -p 'test_*.py'
python3 -B verifier/scripts/test_report.py --race --output "$work/portable"
```

`PASS` requires the inventoried tests to finish without failure or omission. `PARTIAL` permits explicitly reported environment prerequisites in the portable job only. It cannot qualify the release. An unexpected skip, test failure, failed build or incomplete event stream fails the job. The [dedicated workflow](../.github/workflows/sandbox.yml) runs only by dispatch on main. Provide a clean, ephemeral runner labeled `argus-isolated`, without credentials for publishing, signing, payment or other services. Isolate each run in a dedicated cgroup with an enforced process limit of at most 1,000, sufficient headroom for ordinary tests and a memory ceiling. The task-limit tests intentionally encounter that boundary. Never schedule unrelated services in that group. Use an isolated test account and a prepared Go cache.

```sh
python3 -B verifier/scripts/test_report.py --require-sandbox --output "$work/mandatory"
```

The shared probe requires a separate network namespace, no external interface, a read-only system mount, no visible user homes, zero effective capabilities and no privilege gain. A refused probe or missing resource controller is a blocker. Do not relax host protections to pass the job. A kernel shared by multiple processes is outside the isolation guarantee for hostile workloads.

The [manual repetition workflow](../.github/workflows/repeat-run.yml) has separate prerequisites. It is restricted to a reviewed branch and disposable worker, may use external acquisition and requires explicit operator review of the selected profile, allowed inputs and resource budget. It neither grants public compute access nor supplies independent witness evidence. A failed, absent, cancelled or unstarted workflow remains unverified.

## Inspect a development package

The builder uses the prepared Go module cache with network fetches disabled. It checks the binary's embedded revision, reconstructs the historical ledger, validates the recorded digests and emits an archive with deterministic names, file modes, order and timestamps. Use a fresh cache for a separate comparison. These commands do not sign or publish.

```sh
python3 -B verifier/scripts/build_kit.py --output "$work/first"
GOCACHE="$work/fresh-cache" python3 -B verifier/scripts/build_kit.py --output "$work/second"
cmp "$work/first/SHA256SUMS" "$work/second/SHA256SUMS"
(cd "$work/first" && sha256sum -c SHA256SUMS)
```

Only unpack an authenticated distribution or your own locally reviewed build. Follow [the reader checks](READER-KIT.md) in the unpacked folder. The checksum list supplies byte equality. A release needs separate authorization, a trusted publisher signature, an independent witness and a reviewed evidence record. Do not promote a local kit or a partial test result to a signed release.

## Input policy and recovery

Both readers accept a v1 inventory of at most 256 artifacts, 16 MiB per artifact, 64 MiB total excluding `seal.json`, a 256 KiB seal, up to 512 directory and file entries excluding the seal and ASCII relative paths up to 512 bytes. Use stable, private input directories. Links and non-regular artifacts are refused. A signature supplied with an archive is sufficient for integrity mode only. For an attributable comparison, use separately authenticated keys for both sides and a trusted local executable.

```sh
python3 -B verifier/scripts/compare_runs.py --json --verifier "$work/first/argus-reader/argus-verify" \
  --left-trust ledger/ledger.pub --right-trust ledger/ledger.pub \
  ledger/bundles/000007-quick ledger/bundles/000007-quick
```

This example assumes the first kit was unpacked under `$work/first`. The comparison contract ignores wall times and raw measurement text, preserves repeated observations and records both environments. `AGREE` returns 0, `DIFFERENT` returns 1, and `NOT_COMPARABLE` and `INVALID` return 2. The report identifies trust and verification level for each side. Python alone checks the signature, inventory and selected document bindings. The Go option additionally verifies the full derivation. No comparison creates a new execution or establishes independent review.

Serve only a verified immutable snapshot. Prepare a replacement outside the live directory, verify the complete snapshot and check the new read-only process before switching traffic. If it fails, keep the previous process serving its pinned bytes. Never repair a signed folder in place. Retain historical public keys with their verified fingerprints. On suspected loss or compromise, stop new signing, preserve the audit record, notify operators through the private reporting channel and require an independently authenticated replacement. Current key validity requires separate confirmation.

## Exercise the installed reader

After the checksum check, extract your locally built kit in the first output folder. Run these tests from the checkout root. The archive test stages and atomically selects a temporary snapshot, then downloads all 22 archives through HTTP and each of four MCP revisions. It compares the transfer digests, validates each file inventory with Python and checks the HTTP copies with Go. A wrong ledger digest must leave no output folder. The simulation test interrupts a different process with SIGKILL after confirmation. It checks caller binding, the original receipt and the recovered bytes after restart. Both tests bind only to loopback and use disposable state. No profile, signer or payment provider is required.

```sh
(cd "$work/first" && tar -xzf argus-reader-*.tar.gz)
reader="$work/first/argus-reader/argus-verify"
"$work/schema/bin/python" -B verifier/scripts/check_contracts.py --verifier "$reader"
python3 -B verifier/scripts/check_archive_service.py --verifier "$reader"
python3 -B verifier/scripts/check_simulation.py --verifier "$reader"
```
