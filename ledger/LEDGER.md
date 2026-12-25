# Ledger

Generated from the sealed bundles by `argus-verify ledger`. Do not edit it: a check compares it with the bundles.

- Source: https://github.com/anthropics/crypto-notes at commit `a9d52cd52f439085d5bcb306a8c318cd258878e9`
- Signer: `sha256:4b18ffcc51e3a10034715138f53ef184d2ba233d14031cf38fb48fad638dd771`
- Runs: 22

| Verdict | Runs | Meaning |
| --- | ---: | --- |
| `VERIFIED` | 0 | every headline claim is mapped to a check that passed twice here, and no exemption is known |
| `VERIFIED_WITH_EXEMPTIONS` | 5 | every headline claim was checked here, or the note itself limits it, with the listed exemptions |
| `OVERCLAIMED` | 0 | a number or proof that was executed contradicts a headline claim, or the claim goes beyond its evidence without saying so |
| `INCOMPLETE` | 15 | a planned check or a headline claim was not checked here |
| `ENVIRONMENT_MISSING` | 1 | the machine lacked a tool, memory, room for processes or a processor feature |
| `FAILED` | 1 | a check ran to its end and failed |

Each entry is one run on one machine. The seal binds the files of a bundle to its signer. It does not prove that the run took place: run it again to check. The claims were selected, quoted and mapped to checks with the help of Claude, a model of the same family that wrote the notes, so this is not an independent review, and a claim may be mapped wrongly. No entry judges the research itself.

[REPRODUCE.md](REPRODUCE.md) tells how to repeat a run with one command.

## Runs

| Profile | Subject | Verdict | Headline claims checked here | Checks passed | Exemptions | Time |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| [crypto-notes/000001/quick](#crypto-notes000001quick) | Threshold ML-DSA | `INCOMPLETE` | 1 of 2 | 9 of 9 | 2 | 1550.9 s |
| [crypto-notes/000002/quick](#crypto-notes000002quick) | Fast P-384 and P-521 | `INCOMPLETE` | 3 of 5 | 10 of 10 | 6 | 955.3 s |
| [crypto-notes/000003/quick](#crypto-notes000003quick) | Fast ML-KEM and ML-DSA | `INCOMPLETE` | 2 of 3 | 12 of 12 | 2 | 604.5 s |
| [crypto-notes/000004/quick](#crypto-notes000004quick) | Fast FrodoKEM | `INCOMPLETE` | 2 of 4 | 12 of 12 | 5 | 71.0 s |
| [crypto-notes/000005/quick](#crypto-notes000005quick) | Sylvanite, a post-quantum VOPRF | `INCOMPLETE` | 2 of 3 | 9 of 9 | 3 | 1158.5 s |
| [crypto-notes/000006/quick](#crypto-notes000006quick) | FAEST′ and threshold signing | `INCOMPLETE` | 0 of 3 | 9 of 9 | 1 | 147.3 s |
| [crypto-notes/000007/quick](#crypto-notes000007quick) | ML-DSA with proofs about the binaries | `FAILED` | 1 of 2 | 8 of 9 | 2 | 116.6 s |
| [crypto-notes/000007/xsave-header](#crypto-notes000007xsave-header) | Why the register test of note 000007 fails on Zen 5 | `VERIFIED_WITH_EXEMPTIONS` | 1 of 1 | 3 of 3 | 2 | 36.7 s |
| [crypto-notes/000008/quick](#crypto-notes000008quick) | Threshold MQOM and SDitH | `INCOMPLETE` | 1 of 3 | 7 of 7 | 2 | 103.2 s |
| [crypto-notes/000009/quick](#crypto-notes000009quick) | Password-protected secret sharing from hashes | `INCOMPLETE` | 1 of 2 | 7 of 7 | 0 | 292.6 s |
| [crypto-notes/000010/quick](#crypto-notes000010quick) | One security argument for many threshold protocols | `INCOMPLETE` | 1 of 2 | 7 of 7 | 0 | 2.6 s |
| [crypto-notes/000011/quick](#crypto-notes000011quick) | Backup keys for Bitcoin | `INCOMPLETE` | 2 of 3 | 10 of 10 | 2 | 177.8 s |
| [crypto-notes/000012/quick](#crypto-notes000012quick) | Post-quantum parts for a protocol like Tachyon | `INCOMPLETE` | 1 of 3 | 4 of 4 | 4 | 295.1 s |
| [crypto-notes/000013/quick](#crypto-notes000013quick) | Post-quantum VRFs | `ENVIRONMENT_MISSING` | 0 of 4 | 0 of 0 | 1 | 0.0 s |
| [crypto-notes/000014/quick-fips202-205](#crypto-notes000014quick-fips202-205) | NIST and IETF standards in Lean: FIPS 202 to 205 | `INCOMPLETE` | 2 of 4 | 16 of 16 | 2 | 319.7 s |
| [crypto-notes/000015/quick](#crypto-notes000015quick) | A model of x86-64 and AArch64 for proofs | `INCOMPLETE` | 2 of 4 | 10 of 10 | 2 | 472.5 s |
| [crypto-notes/000016/quick](#crypto-notes000016quick) | Hashing to P-384 and P-521 | `INCOMPLETE` | 1 of 2 | 16 of 16 | 1 | 360.2 s |
| [crypto-notes/000090/lean](#crypto-notes000090lean) | How often special public-key designs broke | `VERIFIED_WITH_EXEMPTIONS` | 3 of 3 | 11 of 11 | 5 | 274.0 s |
| [crypto-notes/000166/lean](#crypto-notes000166lean) | A short proof of the Sakoda–Sipser conjecture | `VERIFIED_WITH_EXEMPTIONS` | 2 of 2 | 6 of 6 | 3 | 264.5 s |
| [crypto-notes/000213/lean](#crypto-notes000213lean) | A proof of the additive basis conjecture | `VERIFIED_WITH_EXEMPTIONS` | 2 of 2 | 6 of 6 | 3 | 258.5 s |
| [crypto-notes/000219/lean](#crypto-notes000219lean) | Polyhedra have diameter n^O(√log d) | `VERIFIED_WITH_EXEMPTIONS` | 1 of 1 | 6 of 6 | 3 | 538.5 s |
| [crypto-notes/000222/quick](#crypto-notes000222quick) | The notes' security games against VCVio | `INCOMPLETE` | 0 of 1 | 2 of 2 | 0 | 5.3 s |

A claim counts as checked if its evidence passed in this run. *Recomputed* means that a reviewed script derived the number again from data in the repository. Timings in that data are the authors' and were not measured again.

## crypto-notes/000001/quick

**Threshold ML-DSA** · `INCOMPLETE` · 1550.9 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000001-threshold-ml-dsa) · [bundle](bundles/000001-quick) · run `crypto-notes-000001-quick-20261225T124235Z` · sealed 2026-12-25T13:09:34Z

- claim proofs was not checked here: Of the 35 designs, this run tests the code of one, Rime. The other crates and all Lean proofs are in the stored full record: 229,979 processor-seconds and 88.9 GB. It was made from other files than these.

The stored full record passed with 10 tests ignored.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “35 fully worked-out designs” ([5](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000001-threshold-ml-dsa/README.md#L5)) | recomputed here | recount:designs, recount:parts, recount:links |
| ● | “with specifications, proofs, Rust implementations and benchmarks” ([5](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000001-threshold-ml-dsa/README.md#L5)) | not checked here | Of the 35 designs, this run tests the code of one, Rime. The other crates and all Lean proofs are in the stored full record: 229,979 processor-seconds and 88.9 GB. It was made from other files than these. |
|  | “Whether the last row is reachable with a few kilobytes and milliseconds is unresolved” ([23](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000001-threshold-ml-dsa/README.md#L23)) | checked here | stage:text |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| skipped-test | 268 | yes | code/ | #\[ignore\]: slow or generating tests: tests that their authors switched off by default; this run does not contain them |
| stale-record | 1 | no | results/check-full.txt | the harness's own record.py finds that this stored run was made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (9): `generated/lists`, `records`, `recount/designs`, `recount/links`, `recount/parts`, `recount/stored-records`, `tests/rime`, `text`, `vectors/rime`

```bash
ledger/reproduce.sh crypto-notes/000001/quick
```

## crypto-notes/000002/quick

**Fast P-384 and P-521** · `INCOMPLETE` · 955.3 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000002-fast-p521-p384) · [bundle](bundles/000002-quick) · run `crypto-notes-000002-quick-20261224T203632Z` · sealed 2026-12-24T20:52:49Z

- claim doubling was not checked here: Its proof needs Mathlib. The repository holds no stored run of this check.sh.
- claim lean was not checked here: proofs/THEOREMS.md lists 94,010 modules without sorry, 5 of 37,548 headline theorems trusting the compiler. Nothing of it was rebuilt here, and no stored run of this check.sh exists.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “a doubling formula with cost 4M + 3S for arbitrary curve coefficients” ([7](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000002-fast-p521-p384/README.md#L7)) | not checked here | Its proof needs Mathlib. The repository holds no stored run of this check.sh. |
| ● | “all except five of them over Mathlib's group law” ([24](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000002-fast-p521-p384/README.md#L24)) | checked here | recount:formulas, recount:statements, stage:formulas: python3 tools/gen_all.py --check |
| ● | “ECDH in the C implementation is 3.4 to 5.3 times as fast as in AWS-LC” ([14](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000002-fast-p521-p384/README.md#L14)) | recomputed here | recount:aws-lc |
| ● | “are 1.3 to 3.7 times as fast as in Verified Garbage” ([14](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000002-fast-p521-p384/README.md#L14)) | recomputed here | recount:verified-garbage |
| ● | “The formulas and the assembly have Lean proofs.” ([16](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000002-fast-p521-p384/README.md#L16)) | not checked here | proofs/THEOREMS.md lists 94,010 modules without sorry, 5 of 37,548 headline theorems trusting the compiler. Nothing of it was rebuilt here, and no stored run of this check.sh exists. |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| compiler-trust | 38 | yes | proofs/NistP/ | native_decide: checks evaluated by compiled code, which proofs/README.md discloses with the tag compiler |
| placeholder | 1 | yes | code/small/rust/ | assume: bounds the inputs of a Kani harness, as its text says |
| skipped-test | 5 | yes | code/small/rust/ | #\[ignore\]: tests that need 4 GB of addresses or a long time; make check-rust runs them |
| skipped-test | 48 | yes | the whole folder | t.Skip: tests that need a feature of the processor or the build; check.sh reports such steps as skipped |
| masked-failure | 1 | yes | writeup/keep.sh | \|\| true: shows how varying figures differ from the stored ones without failing |
| stored-measurement | 1 | yes | bench/results | the speedups are recomputed from the authors' timings, and nothing was timed here |

- PASS (10): `bench: python3 appendix_tables.py`, `code/small: make check`, `formulas: python3 tools/gen_all.py --check`, `map: python3 check.py`, `map: python3 links.py`, `proofs: python3 tools-schedule/regen.py --check`, `recount/aws-lc`, `recount/formulas`, `recount/statements`, `recount/verified-garbage`

```bash
ledger/reproduce.sh crypto-notes/000002/quick
```

## crypto-notes/000003/quick

**Fast ML-KEM and ML-DSA** · `INCOMPLETE` · 604.5 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000003-fast-mlkem-mldsa) · [bundle](bundles/000003-quick) · run `crypto-notes-000003-quick-20261224T215117Z` · sealed 2026-12-24T22:01:43Z

- claim lean was not checked here: The proofs took 24.4 GB in the stored full record, more than this host has. Here the C and Rust code only passed its tests.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “the median speedup over the fastest of 25 other libraries is around 1.5” ([13](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000003-fast-mlkem-mldsa/README.md#L13)) | recomputed here | recount:cores, recount:libraries, recount:encoded |
| ● | “It reaches 2.4 for ML-KEM and 2.3 for ML-DSA with precomputed keys” ([13](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000003-fast-mlkem-mldsa/README.md#L13)) | recomputed here | recount:precomputed-mlkem, recount:precomputed-mldsa |
| ● | “They show that the library computes the functions of FIPS 202, 203 and 204, stays within its buffers, and leaks only listed values” ([15](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000003-fast-mlkem-mldsa/README.md#L15)) | not checked here | The proofs took 24.4 GB in the stored full record, more than this host has. Here the C and Rust code only passed its tests. |
|  | “in eight of the 600 combinations of state, operation, parameter set, core and form of key” ([133](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000003-fast-mlkem-mldsa/README.md#L133)) | recomputed here | recount:slower |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| stored-measurement | 1 | yes | bench/results | the speedups are recomputed from the authors' timings, and nothing was timed here |
| stale-record | 1 | no | results/check-full.txt | the harness's own record.py finds that this stored run was made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (12): `generated/code`, `records`, `recount/cores`, `recount/encoded`, `recount/libraries`, `recount/precomputed-mldsa`, `recount/precomputed-mlkem`, `recount/slower`, `recount/stored-records`, `tests/c`, `tests/rust`, `text`

```bash
ledger/reproduce.sh crypto-notes/000003/quick
```

## crypto-notes/000004/quick

**Fast FrodoKEM** · `INCOMPLETE` · 71.0 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000004-fast-frodokem) · [bundle](bundles/000004-quick) · run `crypto-notes-000004-quick-20261224T214112Z` · sealed 2026-12-24T21:42:49Z

- claim machine-code was not checked here: The proofs need Mathlib. They passed in the stored runs of the levels one and full, which were made from other files than these.
- claim rust-proofs was not checked here: Verus, Aeneas and Mathlib are needed. Both passed in the stored full run, which was made from other files than these.

The stored full record passed with 18 tests ignored.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “completes in 108 µs on a Zen 5 server core” ([12](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000004-fast-frodokem/README.md#L12)) | checked here | recount:encapsulation, recount:liboqs, stage:generated/tables |
| ● | “It supports all twelve parameter sets of version 03” ([14](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000004-fast-frodokem/README.md#L14)) | checked here | stage:tests |
| ● | “The machine code of the routines is proved correct in Lean, on a model of both processors.” ([14](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000004-fast-frodokem/README.md#L14)) | not checked here | The proofs need Mathlib. They passed in the stored runs of the levels one and full, which were made from other files than these. |
| ● | “both assuming contracts for the routines, which Lean proves of the assembly” ([14](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000004-fast-frodokem/README.md#L14)) | not checked here | Verus, Aeneas and Mathlib are needed. Both passed in the stored full run, which was made from other files than these. |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| axiom | 35 | yes | code/src/ | external_body: contracts that Verus assumes of the assembly routines and of a few calls; the README says so |
| placeholder | 2 | yes | code/src/ | assume: assumptions of Kani harnesses, which bound a search and support no proof |
| skipped-test | 21 | yes | code/ | #\[ignore\]: 18 tests run in a child process of another test, and three need a special processor or a long time |
| stored-measurement | 1 | yes | bench/raw/zen5.txt | the time is recomputed from the authors' records, and nothing was timed here |
| stale-record | 3 | no | results/check-full.txt, results/check-one.txt, results/check-quick.txt | the harness's own record.py finds that these stored runs were made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (12): `generated/assembly`, `generated/schedules`, `generated/tables`, `records`, `records/proof-mutants`, `recount/encapsulation`, `recount/liboqs`, `recount/stored-records`, `taint/loaded-words`, `taint/shift-counts`, `tests`, `text`

```bash
ledger/reproduce.sh crypto-notes/000004/quick
```

## crypto-notes/000005/quick

**Sylvanite, a post-quantum VOPRF** · `INCOMPLETE` · 1158.5 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000005-pq-voprf) · [bundle](bundles/000005-quick) · run `crypto-notes-000005-quick-20261224T220143Z` · sealed 2026-12-24T22:21:23Z

- claim lean was not checked here: The proofs need Mathlib, Charon and Aeneas. They passed in the stored runs of the levels one and full, which were made from other files than these.

The stored full record passed with 1 test ignored.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “The verifiable variant has a 415 kB public key” ([5](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000005-pq-voprf/README.md#L5)) | checked here | stage:generated/tables, stage:tests/rust |
| ● | “with probability $2^{-39}$ on each attempt” ([7](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000005-pq-voprf/README.md#L7)) | checked here | stage:generated/params |
| ● | “Lean proofs that establish concrete security bounds for the source code” ([5](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000005-pq-voprf/README.md#L5)) | not checked here | The proofs need Mathlib, Charon and Aeneas. They passed in the stored runs of the levels one and full, which were made from other files than these. |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| skipped-test | 4 | yes | code/ct/ | #\[ignore\]: tests that another program starts under a report |
| skipped-test | 2 | yes | code/sylvanite/ | #\[ignore\]: tests of 2^32 nonces or 24,000 requests: tests that their authors switched off by default; this run does not contain them |
| stale-record | 2 | no | results/check-full.txt, results/check-one.txt | the harness's own record.py finds that these stored runs were made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (9): `generated/files`, `generated/params`, `generated/tables`, `records`, `recount/stored-records`, `tests/cases`, `tests/reference`, `tests/rust`, `text`

```bash
ledger/reproduce.sh crypto-notes/000005/quick
```

## crypto-notes/000006/quick

**FAEST′ and threshold signing** · `INCOMPLETE` · 147.3 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000006-faest) · [bundle](bundles/000006-quick) · run `crypto-notes-000006-quick-20261224T213943Z` · sealed 2026-12-24T21:42:28Z

- claim network-times was not checked here: A measurement on the authors' machine with an emulated network. No level of check.sh repeats it.
- claim signing-time was not checked here: A measurement on the authors' machine. No level of check.sh repeats it.
- claim lean was not checked here: The proofs need Mathlib. They passed in the stored full run, which was made from other files than these.

The stored full record passed with 5 tests ignored.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “this takes 0.1 s, against 3.9 to 5.2 s for the unmodified FAEST signer run in MPC” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000006-faest/README.md#L9)) | not checked here | A measurement on the authors' machine with an emulated network. No level of check.sh repeats it. |
| ● | “Its signing time in our code differs from FAEST's by less than 2%” ([7](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000006-faest/README.md#L7)) | not checked here | A measurement on the authors' machine. No level of check.sh repeats it. |
| ● | “Lean proves versions of the main theorems of the first two papers” ([13](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000006-faest/README.md#L13)) | not checked here | The proofs need Mathlib. They passed in the stored full run, which was made from other files than these. |
|  | “gives a security proof for FAEST v3” ([10](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000006-faest/README.md#L10)) | checked here | stage:tests/bounds |
|  | “Names such as \`EufCma\` below are those of Lean statements” ([13](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000006-faest/README.md#L13)) | checked here | stage:text/counts |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| stale-record | 1 | no | results/check-full.txt | the harness's own record.py finds that this stored run was made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (9): `generated`, `generated/sums`, `records`, `recount/stored-records`, `tests/bounds`, `tests/prototypes`, `text`, `text/counts`, `text/leaks`

```bash
ledger/reproduce.sh crypto-notes/000006/quick
```

## crypto-notes/000007/quick

**ML-DSA with proofs about the binaries** · `FAILED` · 116.6 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000007-verified-ml-dsa) · [bundle](bundles/000007-quick) · run `crypto-notes-000007-quick-20261224T214249Z` · sealed 2026-12-24T21:45:15Z

- check tests/code failed
- claim lean was not checked here: The proofs need Mathlib. They passed in the stored runs of the levels one and full, which were made from other files than these.

On processors that report an in-use state for the upper vector registers, tests/code can fail although no register or stack word differs. The profile crypto-notes/000007/xsave-header shows which word it is.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “give a security proof in Lean that is stated for the bytes of the x86-64 and AArch64 binaries” ([5](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000007-verified-ml-dsa/README.md#L5)) | not checked here | The proofs need Mathlib. They passed in the stored runs of the levels one and full, which were made from other files than these. |
|  | “ML-DSA-44, -65 and -87 (FIPS 204)” ([5](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000007-verified-ml-dsa/README.md#L5)) | checked here | stage:vectors/code |
| ● | “Signing with ML-DSA-65 takes about 0.5 ms” ([16](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000007-verified-ml-dsa/README.md#L16)) | checked here | stage:generated/tables |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| stored-measurement | 1 | yes | bench/tables.txt | the time comes from the authors' records, and nothing was timed here |
| stale-record | 2 | no | results/check-full.txt, results/check-one.txt | the harness's own record.py finds that these stored runs were made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- FAIL (1): `tests/code`
- PASS (8): `generated/sizes`, `generated/tables`, `generated/terms`, `generated/timing`, `records`, `recount/stored-records`, `text`, `vectors/code`

```bash
ledger/reproduce.sh crypto-notes/000007/quick
```

## crypto-notes/000007/xsave-header

**Why the register test of note 000007 fails on Zen 5** · `VERIFIED_WITH_EXEMPTIONS` · 36.7 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000007-verified-ml-dsa) · [bundle](bundles/000007-xsave-header) · run `crypto-notes-000007-xsave-header-20261224T213649Z` · sealed 2026-12-24T21:37:44Z

- every headline claim was checked here, with the listed exemptions

This is our own diagnostic, not a level of the note's check.sh. Its verdict concerns the test of the registers and the stack alone, on the processor that environment.json names.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “the clearing of the workspace, the stack and the registers that a call may leave changed” ([12](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000007-verified-ml-dsa/README.md#L12)) | checked here | stage:xsave/no-register-differs, stage:xsave/control-is-caught |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| changed-test | 1 | yes | code/tests/shell/state.c | the test was changed: it leaves out the 64-byte header of the XSAVE image, which holds no register; the test as written can fail on this processor |
| single-run | 1 | yes | all checks | they ran once here, so that this result does not show that they pass every time |

- PASS (3): `xsave/control-is-caught`, `xsave/no-register-differs`, `xsave/only-in-use-bitmap`

```bash
ledger/reproduce.sh crypto-notes/000007/xsave-header
```

## crypto-notes/000008/quick

**Threshold MQOM and SDitH** · `INCOMPLETE` · 103.2 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000008-threshold-mpc-in-the-head) · [bundle](bundles/000008-quick) · run `crypto-notes-000008-quick-20261224T213744Z` · sealed 2026-12-24T21:39:43Z

- claim verifier was not checked here: The tests of the Rust code belong to the full level, which also needs the reference code.
- claim lean was not checked here: The proofs need Mathlib. They passed in the stored full run, which was made from other files than these.

The stored full record passed with 7 tests ignored.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “a presignature costs 137 message delays and 10.5 MB of traffic per party” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000008-threshold-mpc-in-the-head/README.md#L9)) | checked here | stage:generated/tables |
| ● | “a Rust implementation of threshold MQOM whose signatures the reference verifier accepts” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000008-threshold-mpc-in-the-head/README.md#L9)) | not checked here | The tests of the Rust code belong to the full level, which also needs the reference code. |
| ● | “Lean proofs, in a model with an ideal MPC, of the theorem” ([10](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000008-threshold-mpc-in-the-head/README.md#L10)) | not checked here | The proofs need Mathlib. They passed in the stored full run, which was made from other files than these. |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| skipped-test | 3 | yes | rust/crates/ | #\[ignore\]: slow tests: tests that their authors switched off by default; this run does not contain them |
| stale-record | 1 | no | results/check-full.txt | the harness's own record.py finds that this stored run was made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (7): `generated/sums`, `generated/tables`, `records`, `recount/stored-records`, `tests/python`, `text`, `vectors/python`

```bash
ledger/reproduce.sh crypto-notes/000008/quick
```

## crypto-notes/000009/quick

**Password-protected secret sharing from hashes** · `INCOMPLETE` · 292.6 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000009-hash-based-ppss) · [bundle](bundles/000009-quick) · run `crypto-notes-000009-quick-20261224T214557Z` · sealed 2026-12-24T21:51:17Z

- claim lean was not checked here: The proofs need Mathlib and about 6 GB. The stored full record reports them as passed.

The quick level replays the attacks on the protocol models and compares every printed figure with code/*.out.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “its messages total 102 bytes per server” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000009-hash-based-ppss/README.md#L9)) | checked here | stage:tests/programs |
| ● | “also have \[proofs in Lean\](#proofs-in-lean-and-tests)” ([11](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000009-hash-based-ppss/README.md#L11)) | not checked here | The proofs need Mathlib and about 6 GB. The stored full record reports them as passed. |

● marks a headline claim.

- PASS (7): `records`, `recount/stored-records`, `tests/programs`, `tests/protocols`, `tests/replay`, `tests/search`, `text`

```bash
ledger/reproduce.sh crypto-notes/000009/quick
```

## crypto-notes/000010/quick

**One security argument for many threshold protocols** · `INCOMPLETE` · 2.6 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000010-single-framework) · [bundle](bundles/000010-quick) · run `crypto-notes-000010-quick-20261224T213302Z` · sealed 2026-12-24T21:33:24Z

- claim lean was not checked here: The build took 5,384 processor-seconds and 8.2 GB in the stored full record, more than this host has.

The note says itself that shares, masks, pads and tags are ideal or come from a trusted dealer.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “The theorems have Lean 4 proofs that import only the Lean distribution” ([12](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000010-single-framework/README.md#L12)) | not checked here | The build took 5,384 processor-seconds and 8.2 GB in the stored full record, more than this host has. |
| ● | “the numbers of theorems and sections below refer to it” ([12](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000010-single-framework/README.md#L12)) | checked here | stage:tests/names |

● marks a headline claim.

- PASS (7): `generated`, `records`, `recount/stored-records`, `tests/figures`, `tests/names`, `tests/recursion`, `text`

```bash
ledger/reproduce.sh crypto-notes/000010/quick
```

## crypto-notes/000011/quick

**Backup keys for Bitcoin** · `INCOMPLETE` · 177.8 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000011-bitcoin-upgrade) · [bundle](bundles/000011-quick) · run `crypto-notes-000011-quick-20261224T214228Z` · sealed 2026-12-24T21:45:57Z

- claim lean was not checked here: The proofs need Mathlib. They passed in the stored runs of the levels one and full, which were made from other files than these.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “A SHRINCS signature takes 5,777 bytes if the signer is *stateless*.” ([15](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000011-bitcoin-upgrade/README.md#L15)) | recomputed here | recount:stateless, recount:stateful |
| ● | “\[156 test vectors\](scripts/vectors/README.md) for SHRINCS 0.2.0 verifiers” ([63](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000011-bitcoin-upgrade/README.md#L63)) | checked here | recount:vectors, stage:vectors/short |
| ● | “are also \[proved in Lean\](lean/README.md)” ([73](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000011-bitcoin-upgrade/README.md#L73)) | not checked here | The proofs need Mathlib. They passed in the stored runs of the levels one and full, which were made from other files than these. |
|  | “those of the reference code, version 3.0.3, on FAEST's four sets at that level” ([67](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000011-bitcoin-upgrade/README.md#L67)) | not checked here | check.sh compares with the reference code only if FAEST_REF or SHRINCS_BIP names a copy, and otherwise leaves the stage out without a SKIP line. Neither this run nor the stored full record contains it. REQUIREMENTS.md names both variables. |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| silent-omission | 2 | yes | check.sh:62 | two stages, tests/shrincs-reference and tests/faest-reference, are left out without a SKIP line if their variables are unset; REQUIREMENTS.md names them |
| stale-record | 3 | no | results/check-full.txt, results/check-one.txt, results/check-quick.txt | the harness's own record.py finds that these stored runs were made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (10): `generated/sighashes`, `generated/signatures`, `records`, `recount/stateful`, `recount/stateless`, `recount/stored-records`, `recount/vectors`, `tests/short`, `text`, `vectors/short`

```bash
ledger/reproduce.sh crypto-notes/000011/quick
```

## crypto-notes/000012/quick

**Post-quantum parts for a protocol like Tachyon** · `INCOMPLETE` · 295.1 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000012-pq-zcash) · [bundle](bundles/000012-quick) · run `crypto-notes-000012-quick-20261225T130939Z` · sealed 2026-12-25T13:15:09Z

- claim ledgers was not checked here: The prototypes run in the full level only. They passed in the stored full run, which was made from other files than these.
- claim multipliers was not checked here: The proof needs Mathlib. It passed in the stored full run, which was made from other files than these.

The authors' stored record of the timing level ends with INCOMPLETE: two stages needed AVX-512.

| | The note says | Result | Why |
| --- | --- | --- | --- |
|  | “This note is not a proposal for Zcash.” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000012-pq-zcash/README.md#L9)) | checked here | stage:text |
| ● | “and its signature take 2.9 kB, or 3.4 kB with challenges too long” ([21](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000012-pq-zcash/README.md#L21)) | checked here | stage:tests/figures |
| ● | “then assemble the parts into twelve experimental ledgers” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000012-pq-zcash/README.md#L9)) | not checked here | The prototypes run in the full level only. They passed in the stored full run, which was made from other files than these. |
| ● | “The main theorem, on which our 81 kB proof relies, is proved in Lean.” ([49](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000012-pq-zcash/README.md#L49)) | not checked here | The proof needs Mathlib. It passed in the stored full run, which was made from other files than these. |
|  | “Most theorems about a circuit assume that it is correct or that a checking program accepts it.” ([98](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000012-pq-zcash/README.md#L98)) | not checked here | For the most part these programs run as compiled code, which the README says in the next sentence. |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| compiler-trust | 1 | yes | lean/systems/recursive-machine-checks/ | implemented_by: a checking program that runs as compiled code; SOUNDNESS.md lists such checks |
| placeholder | 2 | yes | code/ | todo!: unreachable variants of prototypes |
| skipped-test | 3 | yes | code/ | #\[ignore\]: programs that print or count, marked as tests |
| stale-record | 2 | no | results/check-full.txt, results/check-timing.txt | the harness's own record.py finds that these stored runs were made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (4): `records`, `recount/stored-records`, `tests/figures`, `text`

```bash
ledger/reproduce.sh crypto-notes/000012/quick
```

## crypto-notes/000013/quick

**Post-quantum VRFs** · `ENVIRONMENT_MISSING` · 0.0 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000013-pq-vrf) · [bundle](bundles/000013-quick) · run `crypto-notes-000013-quick-20261224T202554Z` · sealed 2026-12-24T20:26:32Z

- claim sizes was not checked here: no passing run of generated/short
- claim table was not checked here: no passing run of generated/short, tests/table-vrf
- claim lattice was not checked here: no passing run of generated/short
- claim lean was not checked here: The proofs need Mathlib. The repository holds no stored run of this check.sh.
- check text was planned and not reported
- check generated/short was planned and not reported
- check tests/table-vrf was planned and not reported
- check generated/lists was planned and not reported
- check records was planned and not reported
- the audit finalizer reports BLOCKED
- missing: memory (the run needs 5120 MB and may use 1100 MB)
- harness: it was not started: missing: memory

tests/table-vrf allocates 4,294,967,301 bytes to test lengths beyond 32 bits. It cannot pass with less memory.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “proofs of 4,962 B from AES or 3,464 B from Ascon” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000013-pq-vrf/README.md#L9)) | not checked here | no passing run of generated/short |
| ● | “at 656 B for 2^20 inputs” ([10](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000013-pq-vrf/README.md#L10)) | not checked here | no passing run of generated/short, tests/table-vrf |
| ● | “**a VRF from module-LWE with proofs of 886 bytes,** under a 323 kB public key” ([11](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000013-pq-vrf/README.md#L11)) | not checked here | no passing run of generated/short |
| ● | “The designs' main reductions, which assume ideal hashes and in places ideal ciphers, are \[proved in Lean\]” ([15](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000013-pq-vrf/README.md#L15)) | not checked here | The proofs need Mathlib. The repository holds no stored run of this check.sh. |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| skipped-test | 8 | yes | designs/ | #\[ignore\]: tests that print tables, rewrite a file or take long: tests that their authors switched off by default; this run does not contain them |

```bash
ledger/reproduce.sh crypto-notes/000013/quick
```

## crypto-notes/000014/quick-fips202-205

**NIST and IETF standards in Lean: FIPS 202 to 205** · `INCOMPLETE` · 319.7 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000014-standards) · [bundle](bundles/000014-quick-fips202-205) · run `crypto-notes-000014-quick-fips202-205-20261225T133604Z` · sealed 2026-12-25T13:41:42Z

- claim facts was not checked here: The theorems need Mathlib. They passed in the stored full run, which was made from other files than these.
- claim comparisons was not checked here: The comparisons need Mathlib and the other projects. They passed in the stored full run, which was made from other files than these.

The note says that no proof can show that a definition means what its clause means. SOUNDNESS.md counts 401 sentences whose condition the definitions miss, and estimates 80 to 170 further gaps. With documents named, check.sh leaves out its stages text and generated.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “It covers 88 documents: 31 publications of NIST, 55 RFCs” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000014-standards/README.md#L9)) | recomputed here | recount:documents, recount:clause-tables |
| ● | “in which every numbered clause gets a row saying where the Lean departs from the words” ([15](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000014-standards/README.md#L15)) | checked here | stage:tests/clauses-Fips202, stage:tests/clauses-Fips203, stage:tests/clauses-Fips204, stage:tests/clauses-Fips205 |
| ● | “**Proofs of facts that the documents assert or rely on**” ([16](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000014-standards/README.md#L16)) | not checked here | The theorems need Mathlib. They passed in the stored full run, which was made from other files than these. |
| ● | “**Proofs of equality with Lean specifications from other projects**” ([18](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000014-standards/README.md#L18)) | not checked here | The comparisons need Mathlib and the other projects. They passed in the stored full run, which was made from other files than these. |
|  | “together with published test vectors and comparisons with outside implementations” ([20](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000014-standards/README.md#L20)) | checked here | stage:vectors/Fips202, stage:vectors/Fips203, stage:vectors/Fips204, stage:vectors/Fips205 |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| part-of-the-documents | 84 | yes | check.sh quick | clauses and vectors were checked for 4 of the 88 documents, FIPS 202 to 205 |
| stale-record | 1 | no | results/check-full.txt | the harness's own record.py finds that this stored run was made from other files than the published ones; the stage records passes all the same, since it judges a run of check.sh only if check.sh names it (tools/check/README.md) |

- PASS (16): `audit/declarations`, `audit/words`, `build/definitions`, `recount/clause-tables`, `recount/documents`, `recount/sentences`, `recount/stored-records`, `tests/clauses-Fips202`, `tests/clauses-Fips203`, `tests/clauses-Fips204`, `tests/clauses-Fips205`, `tests/needs`, `vectors/Fips202`, `vectors/Fips203`, `vectors/Fips204`, `vectors/Fips205`

```bash
ledger/reproduce.sh crypto-notes/000014/quick-fips202-205
```

## crypto-notes/000015/quick

**A model of x86-64 and AArch64 for proofs** · `INCOMPLETE` · 472.5 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000015-processor-model) · [bundle](bundles/000015-quick) · run `crypto-notes-000015-quick-20261225T143628Z` · sealed 2026-12-25T14:44:36Z

- claim sail was not checked here: The proofs against Sail's models take hours and a 64-core machine. results/sail-report-*.txt hold the authors' reports, and the repository holds no stored run of this check.sh.

For each declaration that it tests, the build starts a thread that sleeps for five seconds (lean/Isa/Kernelize.lean:141). More than 4,000 of them were alive at once here. Where the number of processes is limited, as it often is in containers, the stage tests/forms ends with “error: build failed” and gives no reason.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “About 41,800 x86-64 and 5,650 AArch64 instruction forms were compared” ([16](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000015-processor-model/README.md#L16)) | checked here | recount:processors, recount:differences, recount:x86-forms, recount:arm-forms, recount:arm-lists, stage:tests/forms |
| ● | “The tests catch each of 360 wrong definitions” ([16](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000015-processor-model/README.md#L16)) | recomputed here | recount:mutants |
| ● | “Our decoders read 417 patterns of x86-64 encodings and 322 of AArch64.” ([15](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000015-processor-model/README.md#L15)) | not checked here | The proofs against Sail's models take hours and a 64-core machine. results/sail-report-*.txt hold the authors' reports, and the repository holds no stored run of this check.sh. |
| ● | “Time depends only on the addresses of instructions, on their accesses to memory and on the words that the rules name.” ([18](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000015-processor-model/README.md#L18)) | beyond the checks | An assumption about processors, which no proof can remove. |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| repeated-forms | 836 | no | test/run.sh | of the 5,662 AArch64 lines that were run, 4,826 are different, and the README calls one line of assembly a form; the others are in more than one list, many of them to run again at the vector length of SVE; this run counted 585 of the 836 repeats in the note's lists, and the others come from its generator; Deicyde/crypto-notes-audit found this first |
| unformalized-claim | 1 | yes | notes/000015-processor-model/README.md:18 | time: An assumption about processors, which no proof can remove. |

- PASS (10): `records`, `recount/arm-forms`, `recount/arm-lists`, `recount/arm-patterns`, `recount/differences`, `recount/mutants`, `recount/processors`, `recount/x86-forms`, `tests/forms`, `text`

```bash
ledger/reproduce.sh crypto-notes/000015/quick
```

## crypto-notes/000016/quick

**Hashing to P-384 and P-521** · `INCOMPLETE` · 360.2 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000016-fast-hash-to-group-p384-p521) · [bundle](bundles/000016-quick) · run `crypto-notes-000016-quick-20261224T212138Z` · sealed 2026-12-24T21:27:59Z

- claim lean was not checked here: The proofs need Mathlib. The repository holds no stored run of this check.sh.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “On the same field code and fourteen kinds of core, the fastest form of DERIVE takes 50 to 92% of the time” ([11](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000016-fast-hash-to-group-p384-p521/README.md#L11)) | checked here | recount:cores, recount:point, recount:abscissa, stage:generated |
| ● | “Lean proves the distances, the inverses and indifferentiability, Weil's bound included” ([11](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000016-fast-hash-to-group-p384-p521/README.md#L11)) | not checked here | The proofs need Mathlib. The repository holds no stored run of this check.sh. |
|  | “\[spec.md\](writeup/spec.md) specifies both maps.” ([11](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000016-fast-hash-to-group-p384-p521/README.md#L11)) | checked here | stage:tests/gcc, stage:tests/clang, stage:vectors |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| stored-measurement | 1 | yes | bench/results | the shares are recomputed from the authors' timings, and nothing was timed here |

- PASS (16): `generated`, `records`, `recount/abscissa`, `recount/cores`, `recount/point`, `tests/bench`, `tests/clang`, `tests/flattened`, `tests/gcc`, `tests/listing`, `tests/lto`, `tests/reference`, `tests/symbol`, `text`, `text/names`, `vectors`

```bash
ledger/reproduce.sh crypto-notes/000016/quick
```

## crypto-notes/000090/lean

**How often special public-key designs broke** · `VERIFIED_WITH_EXEMPTIONS` · 274.0 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000090-broken-pke-designs) · [bundle](bundles/000090-lean) · run `crypto-notes-000090-lean-20261225T143017Z` · sealed 2026-12-25T14:35:44Z

- every headline claim was checked here, with the listed exemptions

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “57% of the designs like Rainbow were broken, versus 7% of the designs like MQDSS.” ([7](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000090-broken-pke-designs/README.md#L7)) | checked here | theorem:BrokenDesigns.broken_submissions, recount:size, recount:competitions |
| ● | “we found breaks of 70 of the 292 special ones (24%) and 12 of the 186 generic ones (6%)” ([19](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000090-broken-pke-designs/README.md#L19)) | checked here | theorem:BrokenDesigns.broken_proposals, recount:proposals |
| ● | “the rates in the competitions become 45% and 10%” ([23](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000090-broken-pke-designs/README.md#L23)) | checked here | theorem:BrokenDesigns.overruling_the_graders, recount:overruled |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| formal-statements | 1185 | yes | statements-alone | Lean proves what these lines of definitions and statements say; that the quoted sentences say the same is our reading, which no program checks |
| labels-by-language-models | 478 | yes | README.md | two language models sorted the designs into special and generic, recognized most of them and often knew their fate; the note says so |
| unchecked-records | 1 | yes | lean/README.md | Lean proves the counts from the records and does not check the records, that is, which attack counts as a break; the note says so |
| reduced-mathlib | 11 | yes | Mathlib.olean | this run replaced Mathlib's umbrella module by one that imports 11 of its modules, because all of Mathlib needs more memory than the run may use; sources, checker and the official modules are unchanged |
| single-run | 1 | yes | all checks | they ran once here, so that this result does not show that they pass every time |

- PASS (11): `build`, `control/1`, `control/2`, `control/3`, `group/main`, `recount/competitions`, `recount/overruled`, `recount/proposals`, `recount/size`, `rest/BrokenDesigns.Transcribe`, `statements-alone`

```bash
ledger/reproduce.sh crypto-notes/000090/lean
```

## crypto-notes/000166/lean

**A short proof of the Sakoda–Sipser conjecture** · `VERIFIED_WITH_EXEMPTIONS` · 264.5 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000166-sakoda-sipser-one-way-liveness) · [bundle](bundles/000166-lean) · run `crypto-notes-000166-lean-20261225T141002Z` · sealed 2026-12-25T14:14:59Z

- every headline claim was checked here, with the listed exemptions

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “A short proof of the Sakoda–Sipser conjecture” ([1](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000166-sakoda-sipser-one-way-liveness/README.md#L1)) | checked here | theorem:TwoWayAutomata.sakoda_sipser, theorem:TwoWayAutomata.sakoda_sipser_two_way |
| ● | “**A two-way deterministic automaton for this task needs Ω(2&lt;sup&gt;*h*/7&lt;/sup&gt;) states, even if the alphabet of possible layers is cut down to four letters.**” ([13](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000166-sakoda-sipser-one-way-liveness/README.md#L13)) | checked here | theorem:TwoWayAutomata.liveness_lower_bound, theorem:TwoWayAutomata.exponential_gap |
|  | “A nondeterministic finite automaton can guess the path and remember which lane it is in, so it needs only *h* states.” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000166-sakoda-sipser-one-way-liveness/README.md#L9)) | checked here | theorem:TwoWayAutomata.liveness_by_guessing |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| formal-statements | 246 | yes | statements-alone | Lean proves what these lines of definitions and statements say; that the quoted sentences say the same is our reading, which no program checks |
| reduced-mathlib | 60 | yes | Mathlib.olean | this run replaced Mathlib's umbrella module by one that imports 60 of its modules, because all of Mathlib needs more memory than the run may use; sources, checker and the official modules are unchanged |
| single-run | 1 | yes | all checks | they ran once here, so that this result does not show that they pass every time |

- PASS (6): `build`, `control/1`, `control/2`, `control/3`, `group/main`, `statements-alone`

```bash
ledger/reproduce.sh crypto-notes/000166/lean
```

## crypto-notes/000213/lean

**A proof of the additive basis conjecture** · `VERIFIED_WITH_EXEMPTIONS` · 258.5 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000213-additive-basis-conjecture-proof) · [bundle](bundles/000213-lean) · run `crypto-notes-000213-lean-20261225T142520Z` · sealed 2026-12-25T14:30:17Z

- every headline claim was checked here, with the listed exemptions

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “In any dimension, every vector is a subset sum of any 2(p − 1) bases.” ([9](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000213-additive-basis-conjecture-proof/README.md#L9)) | checked here | theorem:AdditiveBases.union_of_bases |
| ● | “this note proves the conjecture for every prime” ([7](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000213-additive-basis-conjecture-proof/README.md#L7)) | checked here | theorem:AdditiveBases.additive_basis_conjecture |
|  | “The statement is also true for vectors of integers modulo a prime power q, with 2(q − 1) bases.” ([11](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000213-additive-basis-conjecture-proof/README.md#L11)) | checked here | theorem:AdditiveBases.union_of_bases |
|  | “The only axioms are \`propext\`, \`Classical.choice\` and \`Quot.sound\`.” ([10](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000213-additive-basis-conjecture-proof/lean/README.md#L10)) | checked here | stage:group/all |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| formal-statements | 210 | yes | statements-alone | Lean proves what these lines of definitions and statements say; that the quoted sentences say the same is our reading, which no program checks |
| reduced-mathlib | 19 | yes | Mathlib.olean | this run replaced Mathlib's umbrella module by one that imports 19 of its modules, because all of Mathlib needs more memory than the run may use; sources, checker and the official modules are unchanged |
| single-run | 1 | yes | all checks | they ran once here, so that this result does not show that they pass every time |

- PASS (6): `build`, `control/1`, `control/2`, `control/3`, `group/all`, `statements-alone`

```bash
ledger/reproduce.sh crypto-notes/000213/lean
```

## crypto-notes/000219/lean

**Polyhedra have diameter n^O(√log d)** · `VERIFIED_WITH_EXEMPTIONS` · 538.5 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000219-polyhedron-diameter-bound) · [bundle](bundles/000219-lean) · run `crypto-notes-000219-lean-20261225T141544Z` · sealed 2026-12-25T14:25:20Z

- every headline claim was checked here, with the listed exemptions

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “**Our bound lowers the exponent to O(√log *d*).**” ([7](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000219-polyhedron-diameter-bound/README.md#L7)) | checked here | theorem:PolyhedronDiameter.short_paths, theorem:PolyhedronDiameter.diameter_bound, theorem:PolyhedronDiameter.asymptotic_diameter_bound |
|  | “Every theorem, proposition, lemma and corollary of the paper is proved, and nothing is assumed.” ([7](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000219-polyhedron-diameter-bound/lean/README.md#L7)) | checked here | stage:group/all |

● marks a headline claim.

| Exemption | Count | Disclosed by the note | Where | What it leaves out |
| --- | ---: | --- | --- | --- |
| formal-statements | 226 | yes | statements-alone | Lean proves what these lines of definitions and statements say; that the quoted sentences say the same is our reading, which no program checks |
| reduced-mathlib | 19 | yes | Mathlib.olean | this run replaced Mathlib's umbrella module by one that imports 19 of its modules, because all of Mathlib needs more memory than the run may use; sources, checker and the official modules are unchanged |
| single-run | 1 | yes | all checks | they ran once here, so that this result does not show that they pass every time |

- PASS (6): `build`, `control/1`, `control/2`, `control/3`, `group/all`, `statements-alone`

```bash
ledger/reproduce.sh crypto-notes/000219/lean
```

## crypto-notes/000222/quick

**The notes' security games against VCVio** · `INCOMPLETE` · 5.3 s on AMD EPYC 9J45 128-Core Processor

[Folder](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000222-security-games-against-vcvio) · [bundle](bundles/000222-quick) · run `crypto-notes-000222-quick-20261224T213324Z` · sealed 2026-12-24T21:34:12Z

- claim agreement was not checked here: The proofs need Mathlib and VCVio. The quick level compares only the stored records with the files.

| | The note says | Result | Why |
| --- | --- | --- | --- |
| ● | “this note proves that these models agree with one another” ([5](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000222-security-games-against-vcvio/README.md#L5)) | not checked here | The proofs need Mathlib and VCVio. The quick level compares only the stored records with the files. |

● marks a headline claim.

- PASS (2): `records`, `recount/stored-records`

```bash
ledger/reproduce.sh crypto-notes/000222/quick
```
