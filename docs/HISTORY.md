# Reviewed ledger history

The [offline renderer](../verifier/scripts/render_ledger.py) preserves all signed 0.1.0 observations, original verdicts and snapshot totals. A separate, privately maintained journal can attach reviewed notices, linked replacements and witness comparisons. No external reviews, corrections or independent witnesses are asserted by the default export.

## Read and navigate

Open the exported HTML locally. Search by note, claim ID, run ID, profile digest, signer, commit, decision or disposition. Verdict and support filters concern the archived observation. The comparison filter considers only active reviewed witnesses. A run with conflicting independent reports matches both agreement and disagreement. Search terms intersect with the selected filters. A shared filter fragment carries both the base snapshot and the exact review edition. A stale edition, missing target and valid empty result have separate messages.

A run link opens the original observation. Claim anchors combine the run ID and claim ID. Profile links use `#revision-<hex>`, evidence links use `#seal-<hex>` and review links use `#event-<hex>`. These identifiers survive a journal extension. Replacement records link back to the previous seal. The corresponding notice links to both versions and lists changes by headline ID and classification. Use Tab and Enter to inspect a row, reach its references and return to the results or search field. Online references are marked ↗. All rendered observations and the JSON projection are in the HTML. Keep the original bundles for independent file verification.

## Approval and input boundaries

The operator needs the expected digest of the **entire new journal** from an authenticated, independent reviewer. The journal cannot authorize itself. A hash supplied by the submitter or calculated from unreviewed bytes gives no such assurance. Confirm the reviewer, public aliases, evidence fingerprints, distribution rights, decision links and permitted disclosures before accepting the pin. Store approved edition pins separately from submissions, backups and the delivery server. For an upgrade retain the previous trusted pin and require it as a prefix. Protect the operator's approved inputs from writes during export.

The [history reader](../verifier/scripts/ledger_history.py) accepts up to 256 UTF-8 JSON objects, one per line, LF terminated, at most 4,096 bytes per line. Duplicate fields, unknown fields, ambiguous IDs, unapproved digests and invalid state changes are refused. Every digest uses `sha256:` followed by 64 lowercase hexadecimal digits. Use these fields in each object.

| Field | Rule |
|---|---|
| `version` | `argus.review-event/v1` |
| `previous` | For the first event use the digest of the exact reference ledger JSON. For each subsequent event use the SHA-256 of all preceding journal bytes, including their final LF. |
| `target` | An existing seal digest. The index follows its immutable run and profile identity. |
| `date` | UTC calendar date in YYYY-MM-DD form, nondecreasing and no later than today. |
| `author`, `reviewer` | Different approved lowercase public aliases. |
| `privacy_reviewed` | Boolean true after reviewing the precise bytes, links and public metadata for this edition. |
| `decision_url` | Public rationale in this repository at `https://github.com/Animus-OSC/argus-crypto/issues/<number>#issuecomment-<number>`. |
| `reason` | Nonempty public reason up to 256 UTF-8 bytes. Keep sensitive details in a separate private record. |
| `action` | One of the dispositions below. |

Append a complete new line to a **copy** of the previously approved journal. Do not edit, sort, reformat or discard older lines. A line's identity is the digest of the prefix ending at its LF. A first edition is bound to the reference ledger. All additions require a fresh independent pin.

- `DISPUTED` records a challenge. `WITHDRAWN` records a scientific withdrawal while retaining public evidence and the recorded verdict. `REINSTATED` reverses a dispute or ordinary withdrawal. Each decision remains visible.
- `SUPERSEDED` adds a replacement for an original or a previous replacement. Supply `evidence` with its new seal digest, `signer` with its approved key fingerprint, `bundle_url` with the pinned evidence directory and `coverage_reason` with a public explanation of the changed headline selection. An empty explanation is allowed only for unchanged coverage. A further correction must extend the replacement chain with a distinct signed run. This operation never revises the original totals.
- `WITNESS` links a separately reviewed comparison to an original run. Supply `evidence`, `signer`, `bundle_url`, `submission_sha256` and `review_sha256` for the exact independently approved metadata. The author, reviewer and public links must agree with the intake decision. A witness cannot replace an official run.
- `WITHHELD` permanently removes an external submission's details from the active view. Only a reviewed safe notice and opaque links may remain. The renderer can rebuild the view without access to the removed folder. If even those links are restricted, withhold the whole affected distribution. Withholding a reference bundle in place is refused because this would distribute its immutable copy elsewhere in the kit.

Use an isolated directory of approved supplements. Never supply an order store, incoming uploads directory, service credential directory or private key as an input. Public bundle links must use this repository's `tree/<40-hex-commit>/corrections/<alias>/<record>` or `tree/<40-hex-commit>/witnesses/<alias>/<record>` path. The offline checks do not verify that a remote URL is available or that an alias belongs to a particular person.

Place each supplement in a folder named with the 64 hex digits of its seal digest. A replacement folder contains only `ledger.pub` and `bundle/`. For a witness use the submission layout and separate private review records described in the [intake guide](https://github.com/Animus-OSC/argus-crypto/tree/main/witnesses). The renderer checks the supplied fingerprints, inventories and recorded assessments with the installed verifier. Replacement metadata must identify the same repository and profile. The review log authorizes the particular fingerprint for this record only. A successful check does not establish current authority for any other release.

## Build a candidate

Use trusted local paths and approved pins supplied by the operator. Start in the checkout or unpacked reader directory. Use a new private destination and keep the previously approved generation available. For the first edition set `PREVIOUS_PIN` to the reference ledger digest. For later editions set it to the digest of the last accepted journal. Refuse to promote any edition whose pin is stale, even if it was approved in the past.

```sh
set -eu
candidate=$(mktemp -d)
for format in html json; do
  python3 -BS verifier/scripts/render_ledger.py \
    --history "$REVIEW_JOURNAL" --history-sha256 "$APPROVED_PIN" \
    --prior-history-sha256 "$PREVIOUS_PIN" \
    --verifier "$READER" --evidence "$SUPPLEMENTS" --reviews "$APPROVALS" \
    --format "$format" --output "$candidate/index.$format"
done
(cd "$candidate" && sha256sum index.html index.json)
```

A journal containing only notices about reference records needs no supplements, approvals folder or native binary. Omit those three arguments together. An export without a journal is a historical view only. Do not substitute a historical export for an approved current edition. The export command refuses an occupied destination. Publish the pair only after checking the edition, membership, both file digests and links, then switching the complete generation together. This command makes no network requests and changes no active service.

## Withdrawal and recovery

Pause publication and remove the affected generation from discovery. Contact the [private reporting channel](https://github.com/Animus-OSC/.github/blob/main/SECURITY.md). Append a safe withholding event. Obtain fresh approval of the exact journal. Quarantine the removed files and review records outside the public tree. Rebuild in a new directory and confirm the marker is absent from both the HTML and embedded JSON, search results, downloads and active witness counts. Remove affected objects and cached versions from public origins and proxies. Recheck access using a clean client. Keep the private decision, access list and incident retention deadline under operator control.

Restore backups only in quarantine. Reapply the latest authorized journal and reject an older backup that omits a withholding event. Regenerate and review all exported views before restoring discovery. A redacted submission needs a new seal and fresh independent approval. Previously downloaded copies and public Git history cannot be recalled by this export. Where exposure is possible, coordinate remediation separately. The renderer does not purge remote caches, remove Git history or enforce a retention schedule.

Run the offline regression fixtures from a source checkout.

```sh
python3 -BS -m unittest discover -s verifier/scripts -p 'test_ledger_history.py'
python3 -BS -m unittest discover -s verifier/scripts -p 'test_render_ledger.py'
```

Synthetic positive cases isolate the projection from external approval and never count toward independent reproduction. Negative tests cover stale approval, a changed prefix, duplicate fields, conflicting links, missing evidence, unapproved metadata and private marker removal after rebuilding.
