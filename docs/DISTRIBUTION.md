# Inspecting an unsigned kit and verifying a publisher

Use an independently obtained checkout of the reader tools on a trusted Linux machine. The verification script inspects the archive without extracting members, launching its executable or contacting a service. Keep the distribution in a dedicated stable directory. A policy, a public key and the verifier itself belong outside it. An approved distribution names one Linux x86-64 kit by the first twelve characters of its source commit. The manifest is exactly one lowercase SHA-256, two spaces, the archive filename and a final LF. A detached signature covers those exact manifest bytes. Evidence and signatures cannot list themselves.

## Development package

A private development build contains exactly `SHA256SUMS` and one tar.gz file. Use the trusted 40-character source ID and a separate folder before extracting any code.

```sh
python3 -BS verifier/scripts/verify_distribution.py --directory "$dist" \
  --commit "$commit" --inspect-unsigned
```

This checks the archive name, size limits, paths, regular files, modes, timestamps, inner inventory, source and binary identity, ledger digest, catalog and SBOM version. It returns `publisher=UNCHECKED`. Never use the unsigned flag to recover from a failed signature check. Neither an archive nor a checksum obtained alongside it authenticates the publisher.

## Protected distribution

The signing operator must independently check the source, exact bytes, builder evidence, reviewer approval and active release identity. On the protected system the authorized provider signs `SHA256SUMS` with Ed25519 and exports the 64-byte detached signature as `SHA256SUMS.sig`. The public key uses the same canonical base64 encoding as the archive keys, with a distinct `release` role. Authenticate both the decoded public key fingerprint and the current directory digest separately. Confirm policy freshness, trusted UTC and any incident notices. Do not carry private keys onto workers, into directories served to clients or into CI.

```sh
python3 -BS verifier/scripts/verify_distribution.py --directory "$dist" \
  --commit "$commit" --key "$publisher_public" --fingerprint "$expected_key_id" \
  --policy "$current_directory" --policy-sha256 "$expected_directory_id"
```

Both pins have the `sha256:` prefix. Exit 2 means rejection. A successful signed check describes byte integrity and current policy only. It does not authorize a release, establish the historical time of signing or prove independent execution. Run the [acceptance checks](ACCEPTANCE.md) separately. The current checkout provides no protected distribution identity.

## Custody and recovery exercise

The following exercise requires OpenSSL 3 and starts with the two-file **unsigned** folder. It creates two disposable release identities and modifies only a private temporary copy. It prints no credentials and retains no private keys.

```sh
python3 -BS verifier/scripts/check_rotation.py --directory "$dist" --commit "$commit"
(cd verifier && go test -count=1 -run '^TestKey' ./seal)
```

The Go test protects pair creation against destination conflicts and a simulated failure at the second link. Use stable operator-owned directories. Two file names cannot be committed atomically across a power loss. Inspect the public file and any private temporary inode after a crash. Quarantine an incomplete pair and create a fresh pair at new names. Never reassign an existing identity. The exercise also verifies original seals after loss, current policy replacement, emergency revocation, mismatched signatures, missing payloads and altered bytes.

During planned rotation, the custodian publishes the effective time, the outgoing fingerprint, the new public key and the approved overlap window. The independent reviewer validates both policy versions and a sample of historical and new signatures. Retain old public keys, directories and checksums offline. Stop signing immediately on loss or suspected compromise. The incident owner suspends publication and delivery of affected candidates, scopes the time window and names the last independently verified copy. Record revocation in a new directory, revoke access to the old signer, and announce the affected versions and the replacement through authenticated channels. Treat uncertain signing times as unknown. Rebuild from a reviewed source and require a fresh review and signature under the new role before resuming. Keep historical evidence intact. Correct any false attribution by linking a dated notice.

Suggested notice fields include incident time in UTC, role and fingerprint, affected source IDs, known-safe versions, revocation and replacement dates, authenticated policy digest, required action and the private reporting channel. Customers should retain their original copies until recovery has been verified.
