# Keys and trust · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#keys-and-trust)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [TRUST-01](trust.md#trust-01) | Cross-check both v1 readers on one fixture set | [DATA-02](data.md#data-02) · [DATA-05a](data.md#data-05a) |
| [TRUST-02](trust.md#trust-02) | Expose the basis and limits of signer attribution | [TRUST-01](trust.md#trust-01) |
| [TRUST-03](trust.md#trust-03) | Publish an offline directory of public identities | [REF-01](ref.md#ref-01) · [DATA-03a](data.md#data-03a) |
| [TRUST-03a](trust.md#trust-03a) | Evaluate historical verification and current trust separately | [TRUST-02](trust.md#trust-02) · [TRUST-03](trust.md#trust-03) |
| [TRUST-04](trust.md#trust-04) | Isolate private material from builds and workers | [TRUST-01](trust.md#trust-01) |
| [TRUST-04a](trust.md#trust-04a) | Rehearse rotation, loss and signer recovery | [TRUST-03a](trust.md#trust-03a) · [TRUST-04](trust.md#trust-04) |

## TRUST-01

**Cross-check both v1 readers on one fixture set**

**Owner** Trust maintainer<br>
**Independent review** Independent verifier maintainer<br>
**Contract** [TRUST-01](../../README.md#keys-and-trust) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-02](data.md#data-02) · [DATA-05a](data.md#data-05a)<br>
**Direct handoff** [TRUST-02](trust.md#trust-02) · [TRUST-04](trust.md#trust-04)

**Inspect** [`verifier/seal/python_test.go`](../../verifier/seal/python_test.go) · [`verifier/seal/seal_test.go`](../../verifier/seal/seal_test.go) · [`verifier/scripts/verify_seal.py`](../../verifier/scripts/verify_seal.py) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Record the Go and Python decisions on one published bundle and a disposable copy with an omitted artifact. Compare the level each reports.

**Design rule.** Both readers check the supported Ed25519 and RFC 8785 envelope, names, sizes and SHA-256 inventory. Only Go re-derives the assessment and identifies catalog membership.

**Work to deliver**

1. Pin shared public test vectors and expected canonical statement bytes.
2. Run Python using the standard library alone and compare both readers against those expectations.
3. Document the boundary between inventory and evidence verification.

**Acceptance cases**

- Both readers accept every reference seal under the pinned key and return the same inventory.
- Both refuse a missing file, changed content or incorrect expected key.
- A sealed test bundle with an inconsistent assessment passes inventory only and fails Go derivation.

**Regression check.** From the repository root, run `python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*` on the reference snapshot.

**Review evidence.** Fixture IDs, canonical byte comparisons and paired reader results with separate derivation and catalog columns.

**Rollback and recheck.** Restore the last compatible readers, rerun the pinned corpus and withhold any unverified compatibility claim.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Keys and trust](#keys-and-trust--agent-tasks)

## TRUST-02

**Expose the basis and limits of signer attribution**

**Owner** Trust maintainer<br>
**Independent review** Independent verifier maintainer<br>
**Contract** [TRUST-02](../../README.md#keys-and-trust) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [TRUST-01](trust.md#trust-01)<br>
**Direct handoff** [TRUST-03a](trust.md#trust-03a) · [REP-02](rep.md#rep-02)

**Inspect** [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/scripts/verify_seal.py`](../../verifier/scripts/verify_seal.py) · [`verifier/seal/seal.go`](../../verifier/seal/seal.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Capture current output for integrity-only mode, a key from the same download and a separately authenticated fingerprint. Identify indistinguishable trust claims.

**Design rule.** Separate internal consistency from publisher attribution. A signer-supplied time is a claim and the signature alone establishes neither execution nor scientific correctness or reviewer independence.

**Work to deliver**

1. Define fields for fingerprint, trust source, policy version, signer state, verification level and bundle digest.
2. Carry provenance from the selected trust input to text and structured reports.
3. Identify one-time keys explicitly and explain how to check a fingerprint separately.

**Acceptance cases**

- An independently pinned matching fingerprint permits attribution at the requested level.
- A bundled or co-downloaded key alone yields integrity only.
- A mismatched pin refuses attribution and a temporary key stays identified as one-time.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./seal`.

**Review evidence.** Side-by-side reports for each trust input using identical evidence and one separate temporary-key fixture.

**Rollback and recheck.** Disable unsupported attribution labels, retain explicit integrity-only reports and confirm stronger trust requests cannot succeed silently.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Keys and trust](#keys-and-trust--agent-tasks)

## TRUST-03

**Publish an offline directory of public identities**

**Owner** Trust maintainer<br>
**Independent review** Independent verifier maintainer<br>
**Contract** [TRUST-03](../../README.md#keys-and-trust) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REF-01](ref.md#ref-01) · [DATA-03a](data.md#data-03a)<br>
**Direct handoff** [TRUST-03a](trust.md#trust-03a) · [LED-01](led.md#led-01)

**Inspect** [`ledger/ledger.pub`](../../ledger/ledger.pub) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/seal`](../../verifier/seal) · [`docs`](../../docs)

**Baseline.** Resolve ledger.pub offline and list the lifecycle and ownership questions that its raw bytes cannot answer.

**Design rule.** Use immutable versioned public records scoped to release, ledger, service or witness roles. Retain historical entries and distinguish unknown facts from verified dates.

**Work to deliver**

1. Define owner, role, fingerprint, validity, replacement, retirement, revocation and effective dates.
2. Validate identity references and replacement relationships.
3. Export the directory with its policy revision, independently checkable digest and offline preparation instructions.

**Acceptance cases**

- An archived public key resolves under its original role without network access.
- A conflicting identity, dangling replacement or inconsistent date range prevents activation.
- An unlisted key remains unknown.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./seal`.

**Review evidence.** Validated directory, reproducible public export and lookup transcripts with the network disabled.

**Rollback and recheck.** Revert the active directory pointer to a known verified edition while preserving all effective revocations and archived records.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Keys and trust](#keys-and-trust--agent-tasks)

## TRUST-03a

**Evaluate historical verification and current trust separately**

**Owner** Trust maintainer<br>
**Independent review** Independent verifier maintainer<br>
**Contract** [TRUST-03](../../README.md#keys-and-trust) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [TRUST-02](trust.md#trust-02) · [TRUST-03](trust.md#trust-03)<br>
**Direct handoff** [CLI-04](cli.md#cli-04) · [TRUST-04a](trust.md#trust-04a) · [LED-02](led.md#led-02) · [REP-05a](rep.md#rep-05a)

**Inspect** [`verifier/seal`](../../verifier/seal) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go) · [`verifier/scripts/verify_seal.py`](../../verifier/scripts/verify_seal.py) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Use a fixed clock and a public test key valid in an older policy and retired in a later one. Record how a single current decision obscures historical verification.

**Design rule.** Evaluate the archived policy and current policy independently. Timing uncertainty survives when the signer timestamp is the only evidence of signing time.

**Work to deliver**

1. Resolve policy and role for each evaluation.
2. Check validity and effective events at documented inclusive or exclusive boundaries.
3. Expose both policy IDs, observation times, timing confidence and decisions to readers.

**Acceptance cases**

- An older signature still verifies against retained public material after rotation.
- Expired, unknown, revoked or role-incompatible keys never default to current trust.
- A missing current directory or unconfirmed signing time yields explicit uncertainty.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./seal`.

**Review evidence.** Fixed-clock decision table covering immediately before, at and after each effective date.

**Rollback and recheck.** Keep current attribution unavailable until a verified policy can be restored. Confirm historical evidence stays readable and revoked keys remain untrusted.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Keys and trust](#keys-and-trust--agent-tasks)

## TRUST-04

**Isolate private material from builds and workers**

**Owner** Trust maintainer<br>
**Independent review** Independent verifier maintainer<br>
**Contract** [TRUST-04](../../README.md#keys-and-trust) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [TRUST-01](trust.md#trust-01)<br>
**Direct handoff** [TRUST-04a](trust.md#trust-04a) · [OPS-01a](ops.md#ops-01a)

**Inspect** [`verifier/seal/seal.go`](../../verifier/seal/seal.go) · [`verifier/seal/seal_test.go`](../../verifier/seal/seal_test.go) · [`verifier/runner`](../../verifier/runner) · [`verifier/gateway`](../../verifier/gateway) · [`docs`](../../docs)

**Baseline.** Exercise GenerateKey and LoadKey in a temporary directory with an occupied destination and a test file readable by others. Inventory the signer and worker inputs.

**Design rule.** Only the designated signer may read a private key. Test and pull request workflows use ephemeral local material and require no production credentials.

**Work to deliver**

1. Enforce exclusive creation and restrictive permissions on supported hosts.
2. Contain failures during key pair publication without replacing either existing file.
3. Separate signer inputs from source, worker mounts, bundles, logs and packaged outputs.

**Acceptance cases**

- A new private test file has mode 0600 and loads successfully.
- Existing files retain their original bytes and unsafe permissions cause refusal.
- A synthetic sentinel is absent from the worker manifest, captured logs, bundle and release files.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./seal`.

**Review evidence.** Permission results, unchanged destination digests and a redacted inventory of all inspected outputs.

**Rollback and recheck.** Disable the faulty signing path and quarantine only affected test outputs. Recheck access boundaries before allowing publication.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Keys and trust](#keys-and-trust--agent-tasks)

## TRUST-04a

**Rehearse rotation, loss and signer recovery**

**Owner** Trust maintainer<br>
**Independent review** Independent verifier maintainer<br>
**Contract** [TRUST-04](../../README.md#keys-and-trust) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [TRUST-03a](trust.md#trust-03a) · [TRUST-04](trust.md#trust-04)<br>
**Direct handoff** [CI-05a](ci.md#ci-05a)

**Inspect** [`verifier/seal/seal_test.go`](../../verifier/seal/seal_test.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`docs`](../../docs)

**Baseline.** Create two temporary signer identities and one disposable historical record. Remove access to the first test signer before a simulated release.

**Design rule.** Signing operations stop when the intended identity is unavailable. Recovery preserves evidence and cannot silently substitute another publisher.

**Work to deliver**

1. Document responsibilities, suspension, loss, compromise, notification, replacement and recovery checks.
2. Rehearse scheduled rotation and emergency revocation with public test records.
3. Verify old material offline and resume only under an explicitly approved replacement.

**Acceptance cases**

- An unavailable signer creates no publishable candidate.
- A new test record resolves to its approved replacement identity.
- The old record retains its original digest and remains verifiable with the retained public key while its current trust reflects policy.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./seal`.

**Review evidence.** Exercise log showing decisions, role owners, public fingerprints, notification draft and offline recovery results without private material.

**Rollback and recheck.** Stop the simulated publisher and remove temporary secrets. Confirm the retained public fixture still verifies and the revoked identity cannot resume signing.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Keys and trust](#keys-and-trust--agent-tasks)
