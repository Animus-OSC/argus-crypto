# Witness records

There are no reviewed external reruns in this checkout. An independent disagreement is useful evidence. It leaves the original verdict intact.

## Contributing

Use the [witness issue template](../.github/ISSUE_TEMPLATE/witness-run.md) for public, sanitized references. For other changes use the templates for [claim corrections](../.github/ISSUE_TEMPLATE/claim-map.md), [reproducibility reports](../.github/ISSUE_TEMPLATE/reproducibility.md) or [profile changes](../.github/ISSUE_TEMPLATE/profile-change.md). Send sensitive reports through the [private reporting policy](https://github.com/Animus-OSC/.github/blob/main/SECURITY.md).

Before publication, the contributor must own or have permission to redistribute every file and specify a public attribution alias and the applicable licenses. Follow the [contribution policy](https://github.com/Animus-OSC/.github/blob/main/CONTRIBUTING.md). Public issue text and commits may be retained permanently. Remove secrets, access tokens, hostnames, usernames, private paths, hardware serial numbers, network addresses and personal information **before signing**. Withhold an unsafe bundle. Editing signed files invalidates the evidence.

A submission folder contains exactly three entries.

- `bundle/` contains a flat, sealed result. This intake accepts regular files only, at most 256 artifacts plus the seal and 64 MiB of payload plus a 256 KiB seal.
- `witness.pub` contains the public verification key. A supplied key alone cannot establish identity.
- `submission.json` follows the [submission template](submission.example.json). Identify the exact reference snapshot and run. Set `seal` to the SHA-256 of the witness seal bytes, `signer` to the public key fingerprint and `environment_sha256` to the digest of the sealed environment record, including tool versions. Digests use `sha256:` plus 64 lowercase hex digits. Declare the relationship as `independent`, `affiliated`, `same-operator` or `synthetic` and the method as `prepared-offline` or `isolated-worker`. Consent defaults to false. Only the contributor can authorize public disclosure.

## Intake and human review

Use a trusted checkout, trusted installed verifier and a stable private inbox. Never execute a submitted program, install bundled tools or take an approval directory from a contribution. Review in an isolated environment with limited resources. Treat logs and local paths as private. Replace the sample paths below with the operator's own paths.

```sh
python3 -B verifier/scripts/witness_index.py --verifier /opt/argus/bin/argus-verify /private/inbox/submission
```

The [indexer](../verifier/scripts/witness_index.py) checks the reference snapshot, both seal inventories, Go evidence derivation, [comparison policy](../verifier/scripts/compare_runs.py) and metadata binding. It never launches a profile. Standard error identifies the metadata digest, comparison and review state. Exit 2 means refusal. Exit 0 means screening finished. Without a separate trusted review, a submission contributes zero public runs.

A maintainer independent of the submitter confirms identity and the public key through a separate trusted channel, verifies provenance and a genuinely separate host, and checks consent, attribution, licensing and privacy for the complete bundle. Public environment fields should describe only the necessary OS, architecture, processor class, tool versions and resource limits. Do not publish private correspondence. Verify the comparison independently. A changed key, a copied run or matching output cannot demonstrate independence.

After explicit authorization for publication, preserve approved evidence under `witnesses/<alias>/<record>/` and the rationale in a stable issue comment linking the original and witness observations. A separate maintainer-controlled directory holds [review records](review.example.json) named by the SHA-256 of the exact submission metadata bytes without the prefix, followed by `.json`. Use distinct lowercase public aliases for reviewer and operator. Confirm all review checks individually. Bind the observed comparison and policy, the exact commit URL of the public record and the decision permalink. Keep the trusted review directory outside all submission folders. The indexer checks local consistency, while maintainers authenticate approvals and verify the actual contents and availability of the links.

```sh
python3 -B verifier/scripts/witness_index.py --verifier /opt/argus/bin/argus-verify --reviews /private/approved /private/inbox/submission
```

Pass all candidate folders together to reconcile the index. Exact duplicates count once. Conflicting identities, changed metadata or inconsistent decisions need review. Repeated runs by one operator have one operator identity. Each reviewed `DIFFERENT` record is an open disagreement. Synthetic tests, affiliated operators, self-comparisons and incompatible procedures never add independent observations. The index describes only the provided set. Retain the review history separately.

To contest a decision, cite its permalink and the affected identifiers in a new reproducibility issue. A second maintainer documents the review, links both decisions and issues a new index. If a record is withdrawn, keep a sanitized disposition with its reason and date. Remove affected approvals from the active review directory and verify the regenerated counts. Never rewrite the signed reference.
