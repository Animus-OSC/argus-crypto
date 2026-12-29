# Offline key status

[Public archive key](../ledger/ledger.pub) · [Directory](../verifier/ledger/keys-v1.json) · [Status reader](../verifier/scripts/trust_status.py)

The included directory records the ledger key found in this repository. Its owner and validity dates are unknown. Its usage is `archive_only`. There is no current authorization file in this checkout. No release, service or witness identity is inferred from the ledger key.

## Inspect an identity

From the repository root, with Python 3.12 and its standard library, run the following offline.

```sh
python3 -B verifier/scripts/trust_status.py --key ledger/ledger.pub --role ledger
sha256sum verifier/ledger/keys-v1.json
```

The first command reports the archived match with `UNPINNED_POLICY` and `POLICY_UNAVAILABLE` for the present. The directory SHA-256 is `5b0fbb4c3174aefdf833a4c542418d1021258027b30ae1ccfdb68ae0af5be1cd`. That checksum permits a byte comparison. Obtain independent authentication of each policy digest, edition and freshness before treating a policy as authoritative. Never establish trust by taking the digest from the file being evaluated.

The key fingerprint uses SHA-256 over the decoded 32 public bytes. Policy digests use SHA-256 over the entire JSON file including its final newline. All digest arguments take the form `sha256:` followed by 64 lowercase hexadecimal digits.

## Compare historical and present authorization

Prepare a trusted local directory with retained versions of the public policy, verified digests obtained out of band, the public key and an accurate UTC clock. Use an independently confirmed UTC event time only when available. With the variables below supplied by the operator, the command enforces current authorization.

```sh
python3 -B verifier/scripts/trust_status.py \
  --key "$PUBLIC_KEY_FILE" --role ledger \
  --archive-policy "$HISTORICAL_POLICY" --archive-sha256 "$HISTORICAL_DIGEST" \
  --confirmed-at "$EVENT_TIME" \
  --current-policy "$CURRENT_POLICY" --current-sha256 "$CURRENT_DIGEST" \
  --require-current
```

When only the signer's time is available, substitute `--claimed-at` for `--confirmed-at`. Omit both for an unknown date. Neither case can establish historical authorization. An independently confirmed event can be authorized under one policy while a later policy revokes the same key. The report exposes each revision, supplied digest match, observation time, timing basis and decision separately. The reader accepts the operator's assertions about the time and the digest source. It cannot authenticate those assertions itself.

The status reader performs no signature check. Pair it with [offline evidence verification](OFFLINE-EVIDENCE.md) and ensure the same key fingerprint is used. A valid historical signature establishes no current permission. A policy authorization establishes no execution or correctness of a recorded result.

| Exit | Meaning |
|---|---|
| 0 | Informational report generated, or current authorization confirmed when enforced. |
| 1 | `--require-current` requested and the current decision differs from `AUTHORIZED_BY_POLICY`. |
| 2 | Invalid input, conflicting policy, digest mismatch or unreadable key. |

## Directory rules

- `argus.key-directory/v1` is an immutable UTF-8 JSON edition with one `revision` and a list of public records. Archive every accepted edition and its authenticated digest. Record only public material. A new edition has a new ID.
- Each fingerprint maps to exactly one owner, role and usage. Roles are `ledger`, `release`, `service` and `witness`. A missing identity or incompatible role is never authorized. `archive_only` cannot confer current permission.
- UTC times use `YYYY-MM-DDTHH:MM:SSZ`. Policy validity is `[effective_at, refresh_by)`. Key validity is `[valid_from, valid_until)`. An eligible key requires all four dates and a known owner. Missing dates remain unknown.
- `retired_at`, `revoked_at` and `replaced_at` take effect at the stated second, including that second. Null means no such event is recorded in this edition. A replacement requires a same-role target and handover time within its validity. Chains cannot cycle. Replacement never assigns old signatures to a new key.
- Keep the latest independently authenticated revocation history. Restoring an older edition requires a fresh check against that history. The reader rejects reactivation of an inactive key when the relevant earlier event is present in a separately pinned historical edition. An offline reader cannot discover later withdrawals on its own. If freshness or ownership is unresolved, withhold current authorization.

```sh
python3 -B -m unittest discover -s verifier/scripts -p 'test_trust_status.py'
```
