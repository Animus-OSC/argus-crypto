# Offline evidence checks

[Reader guide](READER-KIT.md) · [Profile compatibility and coverage gaps](REFERENCE-CATALOG.md) · [Reference pins](../verifier/ledger/reference-v1.json)

All commands below start at the repository root in a stable local checkout unless noted. They read existing data. None launches a profile or runs a submitted program. Use a separate copy for testing changes to an archive.

## What each reader establishes

| Reader | Checks | Boundary |
|---|---|---|
| [Python inventory](../verifier/scripts/verify_seal.py) | Ed25519 signature, canonical statement, artifact names, sizes and SHA-256 digests | Requires an independently authenticated public key to attribute the files to the publisher. |
| [Reference check](../verifier/scripts/check_reference.py) | Python inventory plus matched reference digests, catalog revisions, recorded source and quote locations, coverage and compatibility report | Checks recorded locations and metadata offline. It does not fetch or independently re-evaluate the upstream text. |
| [Go ledger command](../verifier/cmd/argus-verify/README.md) | Seal, derived assessment and receipt state, profile recognition, deterministic regeneration of both historical files | A genuine historical failure remains a failure. A successful file check does not establish a new run. |
| [Schema checker](../verifier/scripts/check_schemas.py) | Draft 2020-12 structure, date-time support, reference file identities and negative examples | Does not establish signature validity, execution or scientific correctness. |

With Python 3.12 and its standard library, verify the reference key against an independently authenticated copy of the publisher fingerprint. The reference fingerprint is `sha256:4b18ffcc51e3a10034715138f53ef184d2ba233d14031cf38fb48fad638dd771`. A digest from the same checkout alone cannot establish who provided it.

```sh
python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*
python3 -B verifier/scripts/check_reference.py
# Source checkout only. The kit omits unit tests.
python3 -B -m unittest discover -s verifier/scripts -p 'test_offline_evidence.py'
```

The fixed reference contains 22 sealed bundles, 464 listed artifacts, 44 control receipts and 21 workload receipts. A missing workload receipt for 000013 is expected. The checker counts the 110 common stages apart from the 186 planned profile checks. It fails on reclassified coverage, missing inputs or a stale report. To inspect a regenerated table without replacing the committed one, use `python3 -B verifier/scripts/check_reference.py --markdown`.

## Reader and producer compatibility

A v1 ledger has one producer field. The reader takes it from the authenticated statements. Mixed producers and unsupported renderers fail. The reader version is reported separately by `argus-verify --version`. No conversion or re-signing of v1 data is offered. If a new build cannot read the archive, restore the last compatible reader with its bundled catalog and compare the original bytes again.

| Input | Required identity | Read behavior |
|---|---|---|
| Archived 0.1.0 | Exact catalog revision or the embedded historical profile, seal and signer pins | Render using `argus.crypto-ledger/v1` and preserve `argus-verify/0.1.0`. |
| Current producer | Compatible v1 format and recognized current profile | Reconstruct from the recorded producer and signed evidence. |
| Unrecognized producer, unsupported profile or mixed provenance | No compatible renderer for the requested ledger | Refuse before writing output. |

With the Go dependencies prepared, compare in place or rebuild separately. The examples require Linux x86-64 and a compatible installed CLI.

```sh
set -eu
argus-verify --version
argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check
out=$(mktemp -d)
argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output "$out"
cmp "$out/ledger.json" ledger/ledger.json
cmp "$out/LEDGER.md" ledger/LEDGER.md
sha256sum "$out/ledger.json" "$out/LEDGER.md"
```

Check mode reads JSON first, then Markdown. Missing or different generated files are distinguished from invalid or unsafe inputs. Local export stages and checks both files before replacing them individually. Perform export in a private directory with exclusive access. The two renames do not provide an atomic public switch. Keep the last verified directory available and discard an incomplete staging copy after interruption.

## Preparing schema validation

Use the matching source checkout for this section. The full regression corpus includes four inert request examples outside the reader distribution.

The [source manifest](../verifier/schemas/core/sources.json) binds the test requirements and all nine schema files to SHA-256 values. The three core schemas and test pins in [core](../verifier/schemas/core/) are unmodified copies from the [Argus Open Source module at 76c39dc932dd](https://github.com/Animus-OSC/argus-connection/tree/76c39dc932dd). The original paths are `schemas/` and `pkg/evidence/schema-requirements.txt`. Copyright 2026 Animus contributors. Distributed under the [Apache License 2.0](../LICENSE) with [notices](../NOTICE). The module version must match [go.mod](../verifier/go.mod).

Prepare wheels once on a connected machine with the same Python version, OS and architecture as the validation host. Start with an empty directory. Transfer the wheels together with their verified checksum list through a trusted channel.

```sh
set -eu
mkdir schema-wheels
python3 -m pip download --only-binary=:all: --dest schema-wheels -r verifier/schemas/core/schema-requirements.txt
(cd schema-wheels && sha256sum *.whl > SHA256SUMS)
```

On the offline host, use a fresh virtual environment. No sibling checkout or network access is required.

```sh
set -eu
(cd schema-wheels && sha256sum -c SHA256SUMS)
python3 -m venv .schema-venv
.schema-venv/bin/python -m pip install --no-index --find-links schema-wheels -r verifier/schemas/core/schema-requirements.txt
.schema-venv/bin/python -B verifier/scripts/check_schemas.py --reference
```

The [fixed corpus](../verifier/schemas/core/corpus-v1.json) has 180 positive documents and 507 distinct invalid mutations. Its fingerprints are SHA-256 over compact, sorted JSON arrays of (repository-relative path, file SHA-256) and (schema name, field path, mutation). Each field path is exercised once per schema and mutation. The input checks reject duplicate names and non-finite numbers. A schema document must be a regular file no larger than 32 MiB. Sealed artifacts have their own tighter limits.

| Format | Positive | Invalid | Example and role |
|---|---:|---:|---|
| [argus.crypto-profile/v1](../verifier/schemas/crypto-profile-v1.schema.json) | 22 | 109 | [Reviewed inputs and stages](../ledger/bundles/000001-quick/profile.json) |
| [argus.audit-plan/v1](../verifier/schemas/core/audit-plan-v1.schema.json) | 22 | 21 | [Ordered audit plan](../ledger/bundles/000001-quick/plan.json) |
| [argus.audit-results/v1](../verifier/schemas/core/audit-results-v1.schema.json) | 22 | 31 | [Stage observations](../ledger/bundles/000001-quick/results.json) |
| [argus.receipt/v1](../verifier/schemas/core/receipt-v1.schema.json) | 44 | 48 | [Synthetic control](../ledger/bundles/000001-quick/control-pass.receipt-v1.json) |
| [argus.crypto-receipt/v1](../verifier/schemas/crypto-receipt-v1.schema.json) | 21 | 48 | [Eligible workload](../ledger/bundles/000001-quick/crypto-receipt.json) |
| [argus.crypto-assessment/v1](../verifier/schemas/crypto-assessment-v1.schema.json) | 22 | 77 | [Recorded assessment](../ledger/bundles/000001-quick/assessment.json) |
| [argus.seal/v1](../verifier/schemas/seal-v1.schema.json) | 22 | 47 | [Signed inventory](../ledger/bundles/000001-quick/seal.json) |
| [argus.crypto-ledger/v1](../verifier/schemas/crypto-ledger-v1.schema.json) | 1 | 106 | [Ledger ordered by profile ID](../ledger/ledger.json) |
| [argus.poc-request/v1](../verifier/schemas/poc-request-v1.schema.json) | 4 | 20 | Inert request examples in the source checkout under `verifier/examples/poc/` |

The corresponding schema specifies required fields, allowed nulls, array bounds and per-field limits. Preserve array order. A seal lists up to 256 artifacts in strictly increasing path order, each at most 16 MiB. Never replace a missing receipt with null or with a control receipt. Unknown v1 fields require an explicit extension format outside closed v1 documents.

The schema command returns 0 for `PASS`, 1 for invalid data or a corpus mismatch, and 2 for blocked preparation or invalid usage. Use a separate invocation with `--bundles DIR`, `--ledger FILE` or `--requests DIR` for custom specimens. The JSON output labels those results `custom`. They cannot replace the reference corpus.

## Searchable archive

Open `index.html` directly in the unpacked kit. To regenerate the report, use the source checkout. Generate a new self-contained report from the repository root with Python 3.12. The renderer verifies the reference pins, signed file inventories, profile revisions and historical counters before writing. It creates each file exclusively in an existing trusted output directory. Select a new name for a second export.

```sh
out=$(mktemp -d)
python3 -B verifier/scripts/render_ledger.py --output "$out/ledger-view.html"
python3 -B verifier/scripts/render_ledger.py --format json --output "$out/ledger-view.json"
```

Open `ledger-view.html` locally. Expand any run with Enter or Space. Search by note, claim, source file, run ID, profile digest, signer, source commit or missing resource. Filters are combined and their state is encoded in the URL fragment. Run and claim links are local to this snapshot. The original files and source references marked ↗ require a network connection when opened. No external resources load automatically. With scripting disabled, all run summaries remain readable and their details still expand.

The HTML embeds the same `argus.ledger-view/v1` object as the JSON export. It is a derived reading aid. Authenticate the original inventory separately. The only input is the pinned historical snapshot. No second revision, current status or independent reproduction is available from it.

| Field | Meaning |
|---|---|
| `snapshot`, `source`, `commit`, `signer`, `producer`, `digests` | Archived repository revision, upstream source and revision, original signing fingerprint, producing tool and file digests. |
| `summary`, `counts`, `limitations` | Fixed reference totals, aggregate check counters and published limitations. |
| `entries[]` | The original profile-ordered ledger records without the execution command. Each also carries a profile digest in `revision`, `reproduction` set to `UNAVAILABLE`, and the per-run counts and lists below. |
| `counts` | Planned, reported, passed, failed, skipped (`NOT_RUN`), blocked, uncertain, missing and unexpected counts. `ignored_subtests` is separate from the check count. |
| `absent[]`, `unexpected[]` | Missing planned names and excess reported names, preserving multiplicity. All reported records stay in `checks[]`. |

For 000013, this view reports 5 planned / 0 reported / 0 passed and names all five absent observations. The archived Markdown and JSON remain byte-for-byte unchanged. To roll back a view, discard the derived output and open the verified historical files.
