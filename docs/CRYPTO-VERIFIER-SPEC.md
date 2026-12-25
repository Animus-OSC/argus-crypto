# Specification of the crypto verifier

This document specifies `argus-verify` 0.1.0, the program in [`verifier/`](../verifier). It runs the checks of a pinned research repository in a sandbox, compares the results with the claims in the repository's text, and signs the outcome so that anyone can check it offline.

Everything here is implemented and tested unless a line says otherwise. The JSON formats have schemas in [`verifier/schemas/`](../verifier/schemas).

1. [Overview](#1-overview)
2. [Place in Argus](#2-place-in-argus)
3. [Profiles and runners](#3-profiles-and-runners)
4. [The sandbox](#4-the-sandbox)
5. [Claims against evidence](#5-claims-against-evidence)
6. [Receipts and the seal](#6-receipts-and-the-seal)
7. [Proofs of concept](#7-proofs-of-concept)
8. [The gateway](#8-the-gateway)
9. [Threats](#9-threats)
10. [Differences from the brief](#10-differences-from-the-brief)

## 1. Overview

A run takes a **profile**: a reviewed file that names a commit, a program from a fixed list, the checks that this program has to report, and the claims that those checks decide. The run goes through these steps, each of which leaves a file:

| Step | What happens | If it fails |
|---|---|---|
| 1. Plan | The profile gives an `argus.audit-plan/v1` with every stage that has to be shown. It is stored with a record of the attempt before anything starts. | No run |
| 2. Source | Git runs inside the sandbox. `HEAD` has to be the pinned commit, and the folders have to have the pinned trees. Every file is hashed again. | The harness is not started |
| 3. Scan | All supported files are searched for places where a proof or test can claim more than it checks. | Counts against the result |
| 4. Claims | Every quoted sentence has to be at its file and line, word for word. | The harness is not started |
| 5. Controls | A good and a broken synthetic test run in the same sandbox. The first has to pass and the second has to fail. A probe checks the isolation. | The harness is not started |
| 6. Environment | Tools, memory, room for processes and processor features are compared with the profile's needs. | `ENVIRONMENT_MISSING` |
| 7. Harness | The program runs without a network. Its output is read by a strict parser. | See section 5 |
| 8. Second part | For notes, a reviewed script recounts numbers of the text. For proofs of concept, all tests run again on fresh files. | See section 5 |
| 9. Result | Results, audit, receipt and verdict are derived from the files above by a pure function. | No seal |
| 10. Seal | An Ed25519 signature covers the SHA-256 of every file. | No bundle |

The result is a folder, the **bundle**. Step 9 can be repeated by anyone who has it, without the source, the toolchains or a network. No language model takes part in any step.

## 2. Place in Argus

This is a project of its own, built on [Argus](https://github.com/Animus-OSC/argus-connection). `verifier/go.mod` pins Argus to a commit, `verifier/go.sum` to a hash. It uses the standard library and packages of Argus, and no other dependency. The `replace` line is there because Argus calls its module `argus-open` and is published as `argus-connection`.

| Part of Argus | Use |
|---|---|
| `internal/isolate` | `isolate.Command` is the only way in which the verifier starts a process. |
| `pkg/audit` | Plans, results and `audit.Finalize` are used unchanged. The finalizer turns a missing stage into `NOT_RUN` and the audit into `BLOCKED`, so that a partial run cannot pass. |
| `pkg/evidence`, `api/v1` | The two controls of step 5 are genuine `argus.receipt/v1` records. The receipt of a run has the same envelope, limits and digest rule. |
| `internal/synthetic` | The good and the broken fixture of the controls. |
| `internal/wire`, `internal/localio` | Strict JSON (no repeated keys, bounded depth) and safe file access. |

Argus itself is unchanged and knows nothing of this project. To follow a newer Argus, change the commit in `go.mod`, run `go mod tidy` and then all tests.

## 3. Profiles and runners

The catalog is a closed list, compiled into the program. A caller names a profile and can add nothing to it. This keeps the rule in Argus's `AGENTS.md`: "Never add a path for arbitrary commands."

A profile (`argus.crypto-profile/v1`) holds:

- the repository, the commit, and the Git tree of each folder that the checks read;
- the runner with its level, arguments, tools, environment, memory and time, and the number of processes if it is thousands;
- the exact names of the checks that have to be reported;
- the claims, each with its quote, its evidence and what the evidence leaves open;
- the rules for hits of the scanner, each with an exact count and a reason;
- exemptions that a reviewer found by reading.

These are all runners. The arguments come from the profile, never from a request.

| Kind | Command in the sandbox | Reported as checks |
|---|---|---|
| `check-sh` | `bash check.sh LEVEL [PART…]` | The harness's `PASS`, `FAIL` and `SKIP` lines, its closing line and the exit code, which have to agree |
| `steps` | `bash check.sh LEVEL` of note 000002, which reports differently | One check for each step |
| `lean` | `python3 check.py PROJECT`, the checker of note 000017 | Two builds, the size of the trusted statements, the theorem groups, three planted faults that have to be refused, the remaining modules, and no axioms but the three of Lean |
| `script` | A reviewed script of the catalog | One check for each line |
| `forge` | `forge test --json --offline` | One check for each test |
| `forge-fork` | The same, against an Anvil that serves a saved state over a socket file | One check for each test |
| `cargo` | `cargo test --offline --no-fail-fast` | One check for each test |
| `go` | `go test -json -count=1 ./...` | One check for each test |

A parser accepts a state only if the listed checks, the closing line and the exit code agree. Any other output is `UNCERTAIN`. In particular, exit code 0 alone never counts as a pass.

**What a Lean proof leaves open.** Lean proves a formal statement. That this statement says the same as the sentence in the README is a matter of reading, and no program checks it. So every result with a Lean proof carries the exemption `formal-statements`, with the number of lines of definitions and statements that the checker prints. A report without this number is incomplete.

**Lean with little memory.** The checker needs all of Mathlib in memory, more than a small machine has. A profile can list the official modules that the note uses, and the run then builds an umbrella module of only these. Sources, checker and official modules stay the same, and the replacement is always listed as the exemption `reduced-mathlib`.

## 4. The sandbox

Each program runs in Bubblewrap with a command line that `sandbox.Args` builds. It refuses unknown or relative input.

| Resource | Rule |
|---|---|
| Network | A namespace of its own with no route. Toolchains and crates are fetched before, by another program. A local chain is reached through a socket file. |
| Files | An empty root that gets `/usr` and seven entries of `/etc` read-only. The repository is read-only, and the note's own folder is a throwaway layer (Bubblewrap 0.11 and later) or a verified copy. Tools are read-only. Only throwaway layers and `/tmp` can be written. |
| Identity | User 1000 in a user namespace, with no capabilities, `no_new_privs`, a neutral host name and no nested user namespaces. The verifier refuses to run as root. |
| Environment | Cleared. The program gets a fixed list of variables, and a profile cannot set `PATH`, `HOME`, `LD_*` and the like. |
| Time | The profile's limit. At its end the whole process group is killed and the result is `UNCERTAIN`. |
| Output | 4 MiB for each stream. More makes the result `UNCERTAIN`. |
| Open files | 8,192. |
| Crashes | The core size is 1 byte, and a seccomp filter keeps a program from changing it. With any other size, 0 included, a crash can start the host's crash handler, which runs as root outside of the sandbox. The filter also refuses system calls of other architectures. |
| Memory, processors, processes | **Set outside**, by the control group in which the verifier runs, since a process without privileges cannot limit a tree of others. The verifier reads the limits, stores them, refuses to start with less memory or room for processes than the profile needs, and counts the processes that the kernel killed or refused to start. An account can have a limit on processes of its own (`ulimit -u`). The kernel does not count what it refuses because of that one, so only the comparison before the start guards against it. |

A run in which the kernel killed a process for want of memory, or refused to start one more, is never `FAILED`. It becomes `ENVIRONMENT_MISSING`, because such a failure says nothing about the note. The one exception is the account's own limit, where a profile names no need.

The sandbox limits accidents and reviewed research code. It shares the host's kernel and is **not a boundary against hostile tenants**.

## 5. Claims against evidence

### 5.1 Claims

A claim quotes one sentence of the note. It is marked as a headline claim or not, and names its evidence:

| Evidence | Meaning |
|---|---|
| `stage:NAME` | A check of the harness passed. |
| `theorem:NAME` | The Lean checker accepted this theorem, by its kernel, with the statement on record. |
| `recount:NAME` | A reviewed script computed the number of the claim again from the pinned files. |

Each claim gets one status:

| Status | When |
|---|---|
| `CHECKED` | All its evidence passed in this run. |
| `CONTRADICTED` | A recount gives another number, or a named theorem contains `sorry` or is an axiom. |
| `CHECK_FAILED` | Another check that it rests on failed. |
| `NOT_CHECKED` | The evidence is at a deeper level, in the authors' stored record, or did not run here. |
| `BEYOND_CHECKS` | Nothing in the repository checks it. If the note says so itself, that place is quoted. |

The claim map is the work of a reviewer and not of the program. The program checks that the quotes are real and that the evidence passed. It cannot know whether a theorem says what the sentence says. That is why the map is public, and why a mistake in it is a normal bug.

### 5.2 The scan

The scanner blanks comments and strings first, since a plain search accuses files that only mention `sorry`.

| Class | Examples |
|---|---|
| `placeholder` | Lean `sorry`, `admit`, `stop`; Coq `Admitted`; Isabelle `sorry`, `oops`; Rust `todo!`, `kani::assume` |
| `axiom` | Lean `axiom`; Coq `Axiom`, `Parameter`; Isabelle `axiomatization`; Verus `external_body`; Dafny `{:axiom}` |
| `compiler-trust` | `native_decide`, `bv_decide`, `implemented_by`, `extern`, `skipKernelTC` |
| `skipped-test` | `#[ignore]`, `t.Skip`, `pytest.skip`, `xfail`, `vm.skip` |
| `masked-failure` | `\|\| true`, `continue-on-error: true` |
| `test-cheat` | Foundry `vm.store`, `vm.etch`, `vm.mockCall`, `vm.prank`, `deal`, `vm.assume` |
| `opaque` | Lean `opaque`, `partial`, `unsafe`. Counted, and does not decide. |

Every hit of the other classes has to be covered by a rule of the profile. A rule holds for an **exact number** of hits: one more or one less, and all of them are unexplained. A rule can also say that its hits weaken a claim. Then they are listed as an exemption.

### 5.3 Exemptions

An exemption is anything that a pass leaves out. It comes from the harness (ignored tests, formal statements), the scan, the reviewer, or the environment (reduced Mathlib, a single run). Each one has a place, a count and a reason, and says whether the note itself discloses it.

**Stored runs.** A repository can hold records of earlier runs, each with a hash of the files that it was made from. The verifier never counts them as its own evidence. Where a profile mentions one, the recount asks the harness's own tool, `tools/check/record.py`, whether the hash fits the published files. If it does not, the record is listed as the exemption `stale-record`. The harness itself prints `PASS` in this case, because it judges a run of `check.sh` only if `check.sh` names it.

### 5.4 Verdicts

`gap.Evaluate` applies these rules from top to bottom. The first that fits decides.

| Verdict | Rule | Exit code |
|---|---|---|
| `FAILED` | A check ran to its end and failed. If only a recount of ours failed, the next row applies. | 1 |
| `OVERCLAIMED` | A headline claim is contradicted, or it goes beyond its evidence and the note does not say so. | 1 |
| `ENVIRONMENT_MISSING` | A tool, memory, room for processes or a processor feature was missing. The detail names it. | 2 |
| `INCOMPLETE` | A planned check did not report or did not run, a headline claim was not checked, a hit is unexplained, or the finalizer does not report `PASS`. | 2, or 4 if a check has an unknown end |
| `VERIFIED_WITH_EXEMPTIONS` | Every headline claim was checked, or its limit is disclosed, and at least one exemption is listed. | 0 |
| `VERIFIED` | Every headline claim was checked, all checks passed **twice** on fresh files, and no exemption is known. | 0 |

Whatever is unknown counts against a clean result. A profile without a headline claim, a run without a planned check, and an unplanned extra check are all `INCOMPLETE`.

These tests hold the central promise, that nothing hidden is ever `VERIFIED`:

- `gap.TestNothingHiddenIsVerified`: a `sorry` in a claimed theorem or elsewhere, axioms, `native_decide`, ignored tests, skipped, missing, unplanned and uncertain checks, claims at a deeper level or beyond the proofs, checks that ran once.
- `gap.TestVerifiedImpliesItsDefinition`: 200,000 random inputs. Every clean verdict has every property of its definition.
- `runner.TestNothingHiddenIsVerified`: the same promise through a real sandbox, up to the sealed bundle.
- `runner.TestForgedBundles`: a stored bundle with a changed verdict, state, receipt, audit, plan, output or control is refused, even if it is sealed again with a valid key.

## 6. Receipts and the seal

### 6.1 Files of a bundle

| Evidence | Derived from it |
|---|---|
| `profile.json`, `plan.json`, `attempt.json` | `plan.sha256` |
| `source.json`, `environment.json`, `controls.json` | `results.json` (`argus.audit-results/v1`) |
| `control-pass.receipt-v1.json`, `control-fail.receipt-v1.json` | `audit.md`, the finalizer's report |
| `scan.json`, `claims.json` | `crypto-receipt.json` |
| `execution.json`, `harness.out`, `harness.err` | `assessment.json`, the verdict with its reasons |
| `script.txt`, `recount.*` or `repeat.*`, where the kind has them | |

`seal.json` covers all of them.

### 6.2 Receipts

Argus's [`schemas/receipt-v1.schema.json`](https://github.com/Animus-OSC/argus-connection/blob/76c39dc932dd1b93807c9dafc18611e525a8b906/schemas/receipt-v1.schema.json) fixes the operation of an `argus.receipt/v1` to `synthetic-python-unit/v1`. A record of a Lean build under that name would pass the schema and be false. So there are two kinds:

- `argus.crypto-receipt/v1` describes the run. It has the fields, limits and digest rule of `receipt/v1`. Only the version and the list of operations differ: `harness-check/v1`, `lean-check/v1`, `reviewed-script/v1`, `forge-test/v1`, `cargo-test/v1`, `go-test/v1`. The model provider is always `none`.
- Two genuine `argus.receipt/v1` records describe the synthetic controls, which really ran in the same sandbox. They pass that schema unchanged. They show that this sandbox can tell a good test from a broken one, and nothing about the note.

A run whose harness did not end by itself has no `crypto-receipt.json`.

### 6.3 The seal

```json
{
  "version": "argus.seal/v1",
  "statement": {
    "version": "argus.seal-statement/v1",
    "subject": {"profile": "crypto-notes/000010/quick", "run_id": "…", "repository": "https://github.com/anthropics/crypto-notes", "commit": "a9d52cd5…"},
    "verdict": "INCOMPLETE",
    "sealed_at": "2026-12-24T20:05:30Z",
    "tool": "argus-verify/0.1.0",
    "artifacts": [{"path": "assessment.json", "sha256": "sha256:…", "bytes": 2243}]
  },
  "signature": {"algorithm": "Ed25519", "canonicalization": "RFC8785", "public_key": "…", "key_id": "sha256:…", "value": "…"}
}
```

- The signature is Ed25519 (RFC 8032) over the RFC 8785 form of `statement`.
- `key_id` is the SHA-256 of the 32 bytes of the public key.
- Artifacts are sorted by path. A bundle has at most 256 files of up to 16 MiB. Links, folders and unexpected names are refused.
- The reader is stricter than RFC 8785 where a silent loss could change what is signed. It refuses repeated keys, keys that differ only in case, lone surrogates, and integers that a double cannot hold.

### 6.4 Checking a bundle

```sh
argus-verify verify-seal --bundle DIR --trust ledger.pub
python3 verifier/scripts/verify_seal.py --trust ledger.pub DIR
```

The Go command checks the signature under the trusted key, the exact list of files with sizes and digests, and then derives results, audit, receipt and verdict again from the evidence. It also says whether the profile is one of this build. The Python program is a second implementation, with its own Ed25519 and RFC 8785, that needs only the standard library. It checks the signature and the exact files, and it does not derive the verdict again. `--integrity-only` accepts the key in the seal, which shows that the files belong together and not who signed them.

**What a seal shows:** which key vouches for which bytes, and that the verdict follows from the evidence. **What it does not show:** that the run took place, when it took place (the time is the signer's claim), or that the research is right. The way to check a run is to repeat it.

### 6.5 Keys

`argus-verify keygen` writes a private key with mode 0600 and never replaces a file. A key that others can read is refused. The private key is never printed, logged or stored in a bundle. A run without a key seals with a key that is thrown away and says so. There is no revocation list. A public key is replaced in the repository, with a note of the reason.

## 7. Proofs of concept

`argus-verify poc` runs a proof of concept that shows a defect in a contract or a library, on a local chain or in local tests. The request (`argus.poc-request/v1`) names the kind, every test that will report, and up to 20 claims with the tests that show each of them.

- The files become a commit with a fixed author and date, so the same files always give the same commit.
- The profile is made from fixed parts. No field of a request is ever a command. Names, sizes and encodings are limited: 300 files, 4 MiB each, 12 MiB in all, and 4 MiB for a whole request through the gateway.
- Every hit of the scan becomes a listed exemption, because a stranger's cheat codes have no reviewer. `vm.store` can make any exploit pass, so the reader is told to check that an attacker could reach that state.
- For `forge-fork`, the state of the chain is a file from `anvil --dump-state`. The sandbox has no network, so the program cannot compare that state with the real chain. This is always the exemption `supplied-state`.
- All tests run twice on fresh files. A test that ends in different ways makes the run `UNCERTAIN`.
- A run needs 512 MB of memory and may take 300 seconds, or less if the operator of a gateway says so.

The four examples in [`verifier/examples/poc/`](../verifier/examples/poc) are synthetic. They show textbook defects in contracts and libraries that were written for them.

## 8. The gateway

`argus-verify serve --config FILE` sells the same runs over HTTP and MCP. It adds no judgment: a paid result is the bundle that the command line gives.

### 8.1 Endpoints

| Request | Answer | Price |
|---|---|---|
| `GET /` | Description, terms, limits, public key | Free |
| `GET /healthz` | State | Free |
| `GET /v1/catalog` | All profiles, and which of them run on request | Free |
| `GET /v1/ledger` | The stored ledger | Free |
| `GET /.well-known/agent-registration.json` | The ERC-8004 registration file | Free |
| `POST /v1/verify/repo-claim` | `{"profile": "NAME"}` → a new sealed run | Paid |
| `POST /v1/verify/poc` | A request as in section 7 → a new sealed run | Paid |
| `POST /mcp` | Tools `list_profiles`, `read_ledger` (free), `verify_poc`, `verify_repo_claim` (paid) | As listed |

A result (`argus.gateway-result/v1`) has the verdict, the state of the payment, the assessment, the receipt, the seal with its digest, and the whole bundle as `tar.gz`. MCP returns the bundle as an attached resource, so that it does not fill a model's context.

`repo-claim` runs **reviewed profiles only**. A repository of a stranger would need commands of a stranger. A new claim enters the service through a pull request with a profile.

### 8.2 A paid request

1. The request is checked before any price is named. An unknown profile or a wrong field costs nothing.
2. Without a payment the answer is `402` with the header `PAYMENT-REQUIRED`: x402 version 2, scheme `exact`, USDC on Base, and the time that a run can take.
3. The client signs an EIP-3009 authorization and repeats the request with `PAYMENT-SIGNATURE`.
4. The gateway compares the payment with its own terms, takes the only run slot, reserves the nonce and asks the facilitator to verify.
5. The run takes place.
6. **Only a definite verdict is charged**: `VERIFIED`, `VERIFIED_WITH_EXEMPTIONS`, `OVERCLAIMED` or `FAILED`. An incomplete run is free. So the price never depends on a good result, and the operator has no reason to deliver one.
7. The gateway settles once and answers with `PAYMENT-RESPONSE`. If the facilitator gives no clear answer, the result is delivered as `pending`, and nothing is sent again.

### 8.3 Modes

| `mode` | Network | Facilitator | Money |
|---|---|---|---|
| `free` | – | – | None. Listens on a loopback address only. |
| `dry-run` | Terms of Base Sepolia | A local stand-in. No signature is checked, and the settlement says so. | None |
| `testnet` | Base Sepolia, `eip155:84532` | `https://x402.org/facilitator` by default | Test USDC |
| `mainnet` | Base, `eip155:8453` | `https://api.cdp.coinbase.com/platform/v2/x402` by default, with an API key from a file | USDC |

The facilitator, prices, recipient, live profiles, limits and origins are settings. The sample in [`verifier/deploy/gateway.json`](../verifier/deploy/gateway.json) is a dry run, and `testnet` and `mainnet` refuse its recipient. They also refuse an address without the capital letters of [EIP-55](https://eips.ethereum.org/EIPS/eip-55), which show a typing error. On the test network, `scripts/gateway_client.py --payer FILE` pays from an account of its own. `mainnet` was not tried, because Coinbase's facilitator answers only to its customers.

### 8.4 MCP

The server speaks the stateless protocol of 2026-07-28, and to older clients the versions 2025-11-25, 2025-06-18 and 2025-03-26. Paid tools follow the x402 transport for MCP: the terms come as a tool result with `isError`, the payment goes into `_meta["x402/payment"]`, and the settlement comes back in `_meta["x402/payment-response"]`.

### 8.5 Discovery and identity

Each `402` answer carries the extension `bazaar` with an example and a schema of the input, from which a facilitator can list the service. The registration file follows ERC-8004. Its `x402Support` is true only if real terms are offered, and its list of registrations stays empty until the operator has registered. No reputation or validation is claimed.

### 8.6 Limits

One run at a time, a bucket of requests for each client, bodies of up to 4 MiB, timeouts for each phase, and a run limit of up to 900 seconds. Browsers are refused unless their origin is listed. Proofs of concept from strangers are **off** in the sample. The log holds no payer, no key and no request body. The gateway tests its sandbox before it listens, and names the cause if it does not work.

## 9. Threats

| Threat | Answer | What remains |
|---|---|---|
| The harness prints a false `PASS` | Checks, closing line and exit code have to agree with the reviewed list. Recounts read the pinned files and not the output. | Reviewed code that lies on purpose. The scan and the review are the defense. |
| A failure of the machine looks like a failure of the note | A killed or refused process, a missing program and a missing Python package are recognized and give `ENVIRONMENT_MISSING`. | A script can hide the reason, and the kernel does not report a refusal by the account's limit on processes. Note 000001 reports Rust packages that were not downloaded as a failed check. Trace the cause of a `FAILED` before you publish it. |
| The source was changed | The commit and trees are pinned, and each file is hashed twice, with SHA-1 as Git does and with SHA-256. | A collision in SHA-1, which the SHA-256 manifest shows to anyone who compares runs. |
| A claim is misquoted or mapped badly | Quotes are checked word for word. The map is public. | The judgment of the reviewer. |
| A proof is sound, but its formal statement says less than the headline | The checker compiles the statements alone and prints their size. Each result with a Lean proof lists it as the exemption `formal-statements`, and a report without it is incomplete. | The reading of these lines. [Deicyde/crypto-notes-audit](https://github.com/Deicyde/crypto-notes-audit) is a review of this kind. |
| A bundle is forged | Only the owner of the key can sign. The verdict has to follow from the evidence. | The owner can invent evidence. Repeat the run. |
| The key is stolen | It is a separate file with mode 0600, on a machine that sells only this. | No revocation list yet. |
| A paid program attacks the host | No network, no capabilities, and limits in time and memory. Such programs are off by default. | The shared kernel. Use a separate virtual machine that holds nothing else. |
| A payment is used twice | The gateway reserves nonces, and the token contract refuses a second transfer. | None known |
| The facilitator lies or fails | A payment counts only after it says so, and an unclear end is not repeated. | It can deny service. It can be exchanged in the settings. |
| Text of a repository addresses a model | No model reads it. | Readers with a model should treat `harness.out` as untrusted text. |

## 10. Differences from the brief

| The brief asks for | What is built | Why |
|---|---|---|
| Runners in `internal/worker/bwrap_linux.go` with the limits of `policy.go` | The package `verifier/sandbox` on top of `internal/isolate` | The core's worker is fixed to one synthetic operation, and its rules forbid a general one. The new sandbox is at least as strict and lives outside the core. |
| A signed `receipt-v1` for every note | `argus.crypto-receipt/v1` for the note, and two genuine `receipt/v1` records of the controls | The core's schema allows one operation. Another name would be a false record. |
| Extraction of claims | A reviewer maps the claims, and the program checks the quotes and the evidence | An automatic reading of prose cannot be deterministic. |
| `repo-claim` for a repository or pull request | Reviewed profiles only | The rule against arbitrary commands. |
| Limits on resources in the sandbox | Time, output and files in the sandbox. Memory and processes in the control group around it | A process without privileges cannot set them for its children. |
| Local forks of a chain with Anvil | An Anvil inside the sandbox that loads a saved state from the request | The sandbox has no network, and a remote node would make a run impossible to repeat. |
