<p align="center">
  <a href="https://github.com/Animus-OSC"><img src="assets/argus-crypto.webp" width="100%" alt="ANIMUS OSC · Argus Crypto — Signed, repeatable runs" /></a>
</p>

<p align="center">
  <a href="#check-us">Quick start</a> &nbsp;·&nbsp;
  <a href="ledger/LEDGER.md">Ledger</a> &nbsp;·&nbsp;
  <a href="verifier/README.md">Verifier</a> &nbsp;·&nbsp;
  <a href="docs/CRYPTO-VERIFIER-SPEC.md">Implementation</a> &nbsp;·&nbsp;
  <a href="#public-release-requirements"><strong>Public release requirements</strong></a> &nbsp;·&nbsp;
  <a href="docs/AGENT-TASKS.md">Agent tasks</a>
</p>

# Argus Crypto

## Does it pass on another machine?

**Signed, repeatable runs of the checks in Anthropic's [crypto-notes](https://github.com/anthropics/crypto-notes)**

On 22 December 2026, Anthropic published 222 research notes on cryptography and complexity theory, all written by Claude. Many come with proofs in Lean, some with fast code in C and Rust, and 17 with a script `check.sh` that tests them. The repository says: "Pull requests and issues will not be accepted." A run that fails has no place to go there.

It has one here. This ledger records what happens when other people run those checks: every result, the sentence of the note that it supports, and what a pass leaves out. **Issues and pull requests are open.**

> **Project status.** The results below describe the published 0.1.0 snapshot. The [public release requirements](#public-release-requirements) define the target behavior and evidence needed for acceptance. The [development build](docs/IMPLEMENTATION.md) supports offline verification and local service tests. It is unsigned and has no release approval.

## What we found

**One check fails on a newer processor.** `check.sh quick` of note 000007, ML-DSA with proofs about the binaries, [fails on an AMD Zen 5 server](ledger/LEDGER.md#crypto-notes000007quick). It is a false alarm. The test compares the saved registers of two runs, and every register is equal. What differs is the header of the saved area, where the processor notes which parts are in use. The authors' stored runs of this note come from Intel processors.

**Ten of the thirteen stored full runs were made from other files.** Each stored run names a hash of its files. The notes' own tool finds another hash for the published ones, and the check that finds this [still prints `PASS`](ledger/LEDGER.md#crypto-notes000004quick). One changed file is enough for that, so nothing has to be wrong. But those runs are no evidence for the files that you can download. [rpinho](https://github.com/rpinho/claude-crypto-notes) had reported five of the ten before us.

**Two comparisons drop out without a line.** Note 000011, on backup keys for Bitcoin, compares its code with two reference implementations [only if two variables are set](ledger/LEDGER.md#crypto-notes000011quick). The documentation says so. The output does not.

**One number counts some lines more than once.** Note 000015 says that about 5,650 AArch64 instruction forms were compared with processors, and that a form is one line of assembly. 5,662 lines were run, but [only 4,826 different ones](ledger/LEDGER.md#crypto-notes000015quick). The others are in more than one list. No comparison fails because of this. [Deicyde](https://github.com/Deicyde/crypto-notes-audit/blob/66bf3be6ee0f88d6ab3328ba21b0f6533af06432/note-015/Processor-review.md) found it before us.

**One check needs thousands of threads.** The same note starts a thread that sleeps for five seconds [for each declaration that it tests](https://github.com/anthropics/crypto-notes/blob/a9d52cd52f439085d5bcb306a8c318cd258878e9/notes/000015-processor-model/lean/Isa/Kernelize.lean#L141). The run in this ledger had up to 3,600 at once. An earlier attempt reached its limit of 4,096 and ended with “error: build failed”, without a reason.

**The headline numbers hold.** We recomputed 16 of them from the authors' own data, among them speedups, sizes and counts, and found no contradiction apart from the repeated lines above. The timings under them were not measured again.

**Four proofs hold up.** The headlines of notes [000166](ledger/LEDGER.md#crypto-notes000166lean), [000213](ledger/LEDGER.md#crypto-notes000213lean) and [000219](ledger/LEDGER.md#crypto-notes000219lean) are theorems in Lean, and those of [000090](ledger/LEDGER.md#crypto-notes000090lean) are counts that Lean derives from a table. We had the notes' own checker replay the proofs in Lean's kernel, 84 theorems in all. They use no axioms but Lean's three standard ones, and in each run the checker refused the three faults that it plants. That a theorem says the same as its headline is a matter of reading, and the entries list it as an exemption. For three of the notes, Deicyde's review of the statements found nothing against the theorem either ([000166](https://github.com/Deicyde/crypto-notes-audit/blob/66bf3be6ee0f88d6ab3328ba21b0f6533af06432/model-quantifiers/Starts.md), [000213](https://github.com/Deicyde/crypto-notes-audit/blob/66bf3be6ee0f88d6ab3328ba21b0f6533af06432/note-213/Climb.md), [000219](https://github.com/Deicyde/crypto-notes-audit/blob/66bf3be6ee0f88d6ab3328ba21b0f6533af06432/proof-scope/Geometry.md)).

Nothing here contradicts a claim about security.

## The runs

| Verdict | Runs | Meaning |
|---|---:|---|
| `VERIFIED` | 0 | every headline claim was checked twice here, and no exemption is known |
| `VERIFIED_WITH_EXEMPTIONS` | 5 | each headline was checked here or has an explicitly disclosed limit, with exemptions listed |
| `OVERCLAIMED` | 0 | a headline is contradicted, or goes beyond its evidence without saying so |
| `INCOMPLETE` | 15 | a planned check or a headline claim was not checked here |
| `ENVIRONMENT_MISSING` | 1 | our machine lacked memory, room for processes, a tool or a processor feature |
| `FAILED` | 1 | a check ran to its end and failed |

[**LEDGER.md**](ledger/LEDGER.md) has all 22 runs, claim by claim. 31 of 59 headline claims were checked here.

Most entries say `INCOMPLETE`, and that is no reproach. Our machine has 4 GB of memory, and the full check of one note took the authors 92 GB. An entry names each sentence that such a run cannot vouch for.

## Check us

Use the [offline reader guide](docs/READER-KIT.md) for a development package. For a checkout, start at the repository root. The following checks read stored evidence without starting a research workload, service or payment client.

```sh
python3 -B verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*
python3 -B verifier/scripts/check_reference.py
```

For attribution, authenticate the reference key independently. The [offline key directory](docs/KEY-STATUS.md) distinguishes a historical identity from current authorization. See [offline checks](docs/OFFLINE-EVIDENCE.md) and the [compatibility table](docs/REFERENCE-CATALOG.md) for the recorded counts and remaining coverage gaps.

On Linux x86-64 with Go 1.26.12 and the pinned dependency available, build the native reader and re-derive the recorded results.

```sh
(cd verifier && go build -trimpath -o argus-verify ./cmd/argus-verify)
verifier/argus-verify --json list
verifier/argus-verify --json verify-seal --bundle ledger/bundles/000007-quick --trust ledger/ledger.pub
verifier/argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check
```

The third command should return 0 for authentic evidence and display the original `FAILED` verdict. No additional run has occurred.

- [CLI and readiness](verifier/cmd/argus-verify/README.md) covers JSON, resource diagnostics and exit codes.
- [Read-only HTTP and MCP](verifier/deploy/READ-ONLY.md) serves a verified, pinned archive without a worker, private key or payment provider.
- [Order simulation](verifier/deploy/SIMULATED-ORDERS.md) rehearses confirmation, cancellation and recovery from a private local store using archived data only. It makes no real charges.
- [Reproduction](ledger/REPRODUCE.md) covers explicit acquisition, supported execution hosts and offline comparison.
- [Snapshot selection](docs/SNAPSHOTS.md) binds an immutable, fully checked ledger to the local reader configuration.
- [External contributions](witnesses/README.md) describes consent, verification and independent review.
- [Reviewed history](docs/HISTORY.md) links corrections, withdrawals and witness comparisons to immutable observations.
- [Reader operations](docs/READER-OPERATIONS.md) covers backup, recovery, service isolation and the local reverse proxy.
- [Distribution checks](docs/DISTRIBUTION.md) separate unsigned inspection from publisher authentication.
- [Local Linux tests](docs/LOCAL-LINUX.md) run the mandatory synthetic suites inside disposable guests.
- [Acceptance index](docs/ACCEPTANCE.md) checks the task graph and binds reviewer evidence to exact candidate bytes.
- [Build, test and release checks](docs/BUILD-AND-TEST.md) distinguish portable results, required worker evidence and unsigned development packages.

## What we need

1. **Your run,** above all on a machine with 16 GB of memory or more, or with an Intel processor. Review [the safe submission format](witnesses/README.md) before sending public references. We check it with `verify_seal.py` and `compare_runs.py` and publish the result, whether it agrees with ours or not.
2. **Your reading.** For every note we chose the headline claims and mapped them to checks. If a claim is missing, quoted unfairly or mapped to the wrong check, open an issue.
3. **Your choice.** If you rely on a note that is not here yet, tell us which one and which of its checks matter to you.

## Others who check these notes

- [jasonphillip/crypto-notes-reproduction](https://github.com/jasonphillip/crypto-notes-reproduction) replayed the Lean proofs of all 204 theory notes. We ran only four of them, to tie their headlines to theorems.
- [rpinho/claude-crypto-notes](https://github.com/rpinho/claude-crypto-notes) compares claims with theorems for 23 notes. It reports gaps in notes 000014 and 000015 that our runs do not look for.
- [Deicyde/crypto-notes-audit](https://github.com/Deicyde/crypto-notes-audit) reviews whether the formal statements say what the papers say, in 92 findings.
- [tonerio/cryptonotes_kernel_audit](https://github.com/tonerio/cryptonotes_kernel_audit) replays and reads eight developments. We both ran note 000166, and the numbers of modules, theorems and lines to read agree.
- [trustless-ai/lean-replay-watch](https://github.com/trustless-ai/lean-replay-watch) repeats two notes every week on x86-64 and ARM.

## What this does not show

- **We are not independent.** The program and the claim maps were drafted with Claude, the model family that wrote the notes. It can share their blind spots. That is why your run and your reading count for more than ours.
- A signature shows who vouches for a result. It does not prove that the run took place. Repeating it does.
- No entry judges the research. A passed test shows that the test passed.
- This project has no connection to Anthropic.

The runs are made with [argus-verify](verifier/README.md), which is open source under the Apache License 2.0. The notes are by their authors under MIT or CC0. See [NOTICE](NOTICE) for attribution.

---

## Public release requirements

> **Target specification.** These criteria define the public release of Argus Crypto and `argus-verify`. The [current implementation specification](docs/CRYPTO-VERIFIER-SPEC.md) describes version 0.1.0. Only the evidence attached to a particular release establishes which requirements it meets.

A published result must answer four questions. **What was tested? Which claims does it cover? Can I verify the files offline? Did another operator get the same result?** Each answer must point to inspectable evidence. A valid signature, a passing test, a supported claim and an independent reproduction answer different questions.

| Subject | Where to find the contract |
|---|---|
| Product boundary and historical data | [Release scope](#release-scope) · [Reference snapshot](#reference-snapshot) |
| Local use and preparation | [Command line](#command-line) · [Profiles and sources](#profiles-and-sources) · [Tools and resources](#tools-and-resources) |
| Execution and interpretation | [Execution environment](#execution-environment) · [Claims and verdicts](#claims-and-verdicts) |
| Evidence and trust | [Bundles and formats](#bundles-and-formats) · [Keys and trust](#keys-and-trust) |
| Public results and participation | [Ledger and history](#ledger-and-history) · [Independent reproduction](#independent-reproduction) |
| Service contracts | [HTTP and MCP](#http-and-mcp) · [Orders and payment](#orders-and-payment) · [Operations and privacy](#operations-and-privacy) |
| Distribution and acceptance | [Tests and CI](#tests-and-ci) · [Release files](#release-files) · [Acceptance record](#acceptance-record) |

Requirement IDs are stable references for issues, tests and release notes. Every requirement below applies to the same release. Where a requirement depends on an optional deployment, the release must still demonstrate the disabled behavior and the corresponding local or simulated tests.

### Release scope

- **SCOPE-01 · Local use.** A user can inspect the catalog, verify a downloaded bundle, rebuild a ledger, reproduce an eligible profile and compare results without an ANIMUS account, wallet, hosted gateway, model provider or telemetry. Network access is confined to explicit acquisition of inputs and optional service calls. A prepared workspace supports offline execution.
- **SCOPE-02 · Supported environments.** The supported native executor and Go distribution target Linux x86-64, running as an unprivileged user. Publish the exact tested OS images, kernel features, Bubblewrap, Git, Python and Go versions for each release. Distinguish the host needed to build the CLI from the host needed to run a profile. Provide the standard-library Python verifier for offline file and signature checks. Document the tested platforms for that script separately. A portable Python check confers no native executor support on that platform.
- **SCOPE-03 · Public access.** A visitor can open a versioned ledger, inspect a claim, follow its source and download all public evidence without executing code or paying. A contributor can publish a conflicting result or challenge a claim map. An operator can serve the verified snapshot without a signing key, an execution worker or a payment provider.
- **SCOPE-04 · Service boundary.** The tested HTTP and MCP gateway supports bounded execution, free reads, simulation, durable order recovery and explicit mode selection. Public execution accepts reviewed profiles. Submission of third-party programs is disabled by default. The public release requires no production transaction, public wallet, commercial account or running public compute service. Any advertised paid deployment must meet the live-service conditions below.
- **SCOPE-05 · Meaning of a result.** Each result covers named inputs, a declared procedure and one environment. It cannot certify the security of a design, establish who authored a note, or decide whether a formal statement captures all the intent of a sentence. The reader must see these limits in the CLI, ledger, downloaded reports and service responses. Human review and any model assistance are disclosed separately.

### Reference snapshot

The immutable compatibility fixture is the [original repository snapshot](https://github.com/Animus-OSC/argus-crypto/tree/735a9f869e0b773137da7f6d38fdeea232d5dc0e) against [upstream revision `a9d52cd52f43`](https://github.com/anthropics/crypto-notes/tree/a9d52cd52f439085d5bcb306a8c318cd258878e9). These numbers describe that fixture. New runs may legitimately differ.

| Object | Required result when reading the reference snapshot |
|---|---|
| Catalog | 22 profiles for 21 distinct notes. The two entries for 000007 describe different procedures. |
| Signed inventory | 22 seals covering 464 other files. All pass the Python inventory check and Go evidence verification with [the original public key](https://github.com/Animus-OSC/argus-crypto/blob/735a9f869e0b773137da7f6d38fdeea232d5dc0e/ledger/ledger.pub). |
| Source references | 91 references to 23 unique Git trees. 73 quoted claims and one explicit limitation match the recorded source lines. |
| Execution | 186 planned profile checks, 181 reported, 180 passed, one failed and five absent. Count the five common Argus audit stages per profile separately. |
| Audit and receipts | 20 `PASS`, one `FAIL`, one `BLOCKED`. There are 44 control receipts and 21 run receipts. The missing run receipt belongs to 000013. |
| Headline claims | 31 `CHECKED`, 27 `NOT_CHECKED` and one `BEYOND_CHECKS`. Of 59 headlines, 34 have a direct check mapping, 24 rely on records and one is unformalized. |
| Verdicts | 15 `INCOMPLETE`, five `VERIFIED_WITH_EXEMPTIONS`, one `ENVIRONMENT_MISSING`, one `FAILED`, zero `VERIFIED` and zero `OVERCLAIMED`. |
| Rebuilt JSON | SHA-256 of `ledger.json` is `02255dace0f078d6f9f02d4cb5c695007590fba231c4cebc64177a4c3b5d5236`. |
| Rebuilt Markdown | SHA-256 of `LEDGER.md` is `950e165ffab3128ae8dcc9274ea1cc246f878802aee98f6604bfa4498e89bf3b`. |

**REF-01 · Preservation.** A release must reproduce both historical files byte for byte with the archived catalog, producer identity and rendering rules. An updated verifier records its own build separately. Checking old files must never substitute the current tool version in the original ledger. New views, corrections and witness records live outside the historical signed bytes.

**REF-02 · Coverage.** The existing maps can credit at most 34 of 59 headlines. All 17 quick profiles have at least one headline supported only by a record. A larger host may allow three additional mapped checks for 000013. A change in coverage beyond that boundary requires a reviewed map revision. Publish a disposition for every previously uncovered headline, including its remaining limitation or a link to new evidence. Never improve a percentage by silently removing claims, changing the denominator or reclassifying a record.

**REF-03 · Release catalog.** Account for every original profile in a public compatibility table. Each row gives the archived ID, current revision, support status, prerequisites, last verified bundle and any replacement or retirement reason. A full or extended profile has its own identity, input list, resource specification, review and result. A quick result cannot stand in for it. Coverage of the wider corpus reports distinct note IDs separately from profiles, attempts and claims.

### Command line

The [CLI](verifier/cmd/argus-verify/main.go) preserves existing commands, flags and shell semantics. Document new commands and formats when shipped.

| ID | Interface | Observable behavior |
|---|---|---|
| CLI-01 | `--help`, `--version`, `list` | Show the installed build, target, schema support and available profiles. Each profile exposes ID, revision, source commit, check count, level, tools, CPU requirements, memory, task limit, time budget and expected coverage. Help and inventory work offline. |
| CLI-02 | Environment check | Provide a documented command that checks the selected profile without starting its harness. Show required, detected and effective values, missing components, which downloads remain, and a clear ready, blocked or unsupported result. No silent installation or host policy changes. |
| CLI-03 | `run` and `poc` | Validate arguments and inputs before work. Require a new output directory outside the source tree and the temporary directory of the attempt. Output and scratch may share a parent. Assign a collision-resistant run ID, record the attempt before execution and report its path on interruption. Never overwrite an existing run. The reviewed local fixture path remains separate from the research catalog. |
| CLI-04 | `verify-seal` | Require exactly one of `--trust` and `--integrity-only`. Report file integrity, signer trust, evidence consistency, catalog recognition and the original verdict separately. Successful verification of an authentic `FAILED` result exits 0 while displaying `FAILED`. A refused bundle exits 2. |
| CLI-05 | `ledger` and `ledger --check` | Generate deterministic JSON and Markdown from accepted bundles. Check mode writes nothing to the target. Return 0 for a match, 1 for a missing or different generated file with otherwise valid inputs, and 2 for invalid inputs or a refused build. Identify the first failing path and cause. |
| CLI-06 | `scan` | Report the number of files, findings requiring review and informational findings, with file, line, class and reason. Return 0 when no review is needed, 1 for findings requiring review and 2 for an invalid or unreadable input. |
| CLI-07 | `keygen` and `serve` | Key generation refuses existing output files and never prints secret material. The service validates the full configuration, active mode and dependencies of each enabled capability before declaring readiness. |
| CLI-08 | Reproduction and comparison | Provide a documented way to prepare, repeat and compare a profile and to compare two existing bundles offline. Return separate fields for execution, verification, comparability and agreement. Include a stable link or path to each input and the comparison report. |

**CLI-09 · Automation.** A documented machine-readable mode emits one versioned JSON result to standard output, with progress and diagnostics on standard error. Define the fields for operation, run ID when assigned, build, outcome, reason codes, retry guidance, artifact locations, warnings and exit code. Human-readable output must agree with JSON. No ANSI escapes in machine output. Unsupported flags, duplicates and missing values fail explicitly. Include valid, rejected and interrupted examples as tested fixtures.

**CLI-10 · Process status.** For `run` and `poc`, preserve 0 for the two positive verdicts and 1 for `FAILED` or `OVERCLAIMED`. For remaining outcomes, an uncertain audit exits 4. Other incomplete runs, missing prerequisites and refused requests exit 2. A refusal before a run can be assessed carries a reason and no invented verdict. Scripts must distinguish a successful comparison from a successful underlying run.

### Profiles and sources

- **MAP-01 · Identity.** A [profile](verifier/catalog/profiles/crypto-notes/) has a stable ID and immutable revision identified by the digest of its exact bytes. It records the repository, full commit, required tree IDs, note directory, runner, level, expected check names, reviewed scripts and their digests, tool requirements, resource limits, scanner rules and claim map. The catalog is a versioned manifest of its profiles and scripts. Each supported build can identify the manifest it contains.
- **MAP-02 · Review.** A maintainer can review the change in each quoted passage, its location, headline flag, support type, evidence references, exclusions, runner and required resources. The review records author, reviewer, rationale, relevant assistance and revision. Changes to a procedure or mapping require a new revision. The publication history keeps the original evaluation. The pinning utility supports checking without writing and explicitly selecting which profiles to update.
- **MAP-03 · Input validation.** Reject duplicate or ambiguous identifiers, missing script files, stale digests, unmapped evidence names, inconsistent runner options, empty required check sets and invalid quote locations. Each claim must identify the evidence that can decide it or explain the gap. A missing quote or changed tree prevents the affected harness from starting. Runtime clients cannot supply shell commands, arbitrary repository URLs, host paths or environment overrides to a catalog request.
- **MAP-04 · Source provenance.** Resolve and check the exact commit, all required trees, relevant working files and the manifest of bytes used. Account for files reached through references and dependencies. Detect changed, missing or unexpected input before execution. Distinguish an actual source mismatch from a Git, permissions, storage or sandbox failure. The report retains the original cause even when a later operation is skipped.
- **MAP-05 · Scan review.** Identify the scanners and languages used, ignored paths, unsupported or unreadable files and all reviewed exceptions. A suppression must specify its scope, expected occurrence count and rationale. Unexplained hits or changed counts prevent an unqualified result. Preserve both positive and negative parser examples with comments, strings, skipped checks and incomplete output. A clean scan says only what was examined.
- **MAP-06 · Extension boundary.** New runners and profile scripts must be reviewed, versioned and tested with known good, failing, skipped and malformed outputs. The verifier uses the pinned Argus audit and evidence interfaces. Changing the core revision requires compatibility tests and an explanation of any changed results. The core's own supported operations remain explicit.

### Tools and resources

- **ENV-01 · Installation.** A source build uses the versions and checksums in [go.mod](verifier/go.mod), [go.sum](verifier/go.sum) and the [tool manifest](verifier/toolchains.json). A binary installation can verify public evidence without a Go compiler, a source checkout of Argus, Bubblewrap or the research toolchains. Publish supported versions, packages, download sizes, disk requirements, cache locations and removal instructions.
- **ENV-02 · Preparation.** The acquisition tool reports every input, origin, pinned version and verification result. It verifies downloads before use, publishes a completed cache entry atomically and handles interrupted downloads, concurrent preparation and corrupt or partial entries. Offline mode identifies the exact missing item without contacting a remote service. Execution cannot repair a missing dependency over the network.
- **ENV-03 · Reuse.** Cache identity includes platform, relevant toolchain versions, manifests and lockfiles. A sparse checkout extended with another project must populate the newly required dependencies. A directory's existence alone is insufficient. Test empty, warm and partially populated caches, two projects prepared in both orders, a changed lockfile and an interrupted preparation. Pin and verify the Lean distribution, Mathlib revision and required build cache. Explain any manual preparation before a large download begins.
- **ENV-04 · Capacity.** Every profile publishes memory in MiB, CPU feature requirements, task and thread budget, disk and scratch limits, maximum output and wall time. The readiness report considers host, cgroup, process and service limits together with worker overhead. A reported host RAM figure alone cannot qualify a worker. Unknown limits remain visible. A hosted worker without enforceable limits refuses work.
- **ENV-05 · Reference cases.** A constrained 000013 run reports 5,120 MiB required and the effective available memory, five planned checks, zero reported and zero passed. A capable reference host must demonstrate the actual outcome or a precise additional blocker. The 000015 profile must declare its 10,000-task requirement. The four archived Lean profiles request 2,100 MiB each. The sample 2 GiB, 768-task service cannot advertise these profiles as ready. Publish the measured capacity of each supported deployment.

### Execution environment

**RUN-01 · Isolation.** Use a dedicated, unprivileged Linux execution environment. The worker must demonstrate working isolation under its actual service account and resource policy. The harness receives only declared inputs, a clean environment, read-only sources and tools, and fresh writable space for the attempt. It has no external network, payment credentials, signing keys, user home or other jobs' files. Acquisition, execution, signing and publication have separate permissions. Document the shared-kernel limitation and supported trust model in [deployment guidance](verifier/deploy/README.md).

**RUN-02 · Real checks of readiness.** One shared capability probe must perform a minimal isolated operation and confirm the required mounts, permissions and network policy. CLI, integration tests and service readiness use the same result. Presence of a binary or a successful version query is insufficient. A missing capability yields a precise diagnostic. No automatic fallback to unsandboxed execution, silent removal of resource limits or requirement to weaken global host policy.

**RUN-03 · Controls.** Record the plan and attempt before launching work. Execute the known passing and deliberately failing synthetic controls in the same isolation policy as the workload. Verify both outcomes and the isolation probe. A missing, inverted or contradictory control blocks the workload and prevents a positive assessment. A control receipt can never count as evidence for a research claim.

**RUN-04 · Attempt lifetime.** Bound time, memory, process count, scratch use and both output streams. Record start, finish, exit, signal, timeout, cancellation, truncation, memory events and task refusals where observable. On cancellation or shutdown, stop descendants, release reservations and clean scratch. Keep a complete sealed result or an explicitly unfinished attempt. A restarted process can identify abandoned attempts and cannot publish them as complete.

**RUN-05 · Classification.** Preserve the first concrete failure and the check it affected. A resource refusal, unavailable dependency or inability to create an isolated environment must not be described as a failed research check. Unknown termination, inconsistent output or missing mandatory observations prevent a clean verdict. A genuine check failure with reliable evidence remains visible even when other checks are incomplete.

**RUN-06 · Repeatability.** A profile advertised as repeatable within a bundle must execute its declared checks twice from fresh writable state against identical pinned inputs. Save both records and their normalized comparison. Disagreement, a missing second record or reused output prevents `VERIFIED`. Keep a documented single-run mode for expensive profiles. It carries a visible exemption whenever it would otherwise qualify for a positive verdict. Show a real two-run path with a benign reference fixture and test all runner types that advertise this capability.

### Claims and verdicts

**CLAIM-01 · Traceability.** The reader can follow a claim ID to its exact quote, source file and line at a fixed commit, the review of its mapping, the planned check IDs, observed results and explanation of any gap. Distinguish direct execution, a named formal statement, a recount of stored data, a historical record and a human reading. An observed number computed from someone else's table must retain that attribution. Recounting published timings cannot be displayed as a fresh benchmark.

**CLAIM-02 · Evidence policy.** A parser accounts for expected and unexpected checks, duplicates, ignored tests, missing output, closing summaries and exit codes. A zero exit code alone cannot turn a check into a pass. A claim requiring several pieces of evidence is checked only when all are present and pass. Preserve recorded exceptions such as reduced inputs, skipped comparisons, stale records, modified tests and formal statements requiring human interpretation. Each exception has a type, origin, location, count, disclosure status and explanation.

| Claim status | Required interpretation |
|---|---|
| `CHECKED` | All the evidence named by the map passed in this run. The method remains visible. |
| `NOT_CHECKED` | Evidence was unavailable, incomplete or limited to a stored record. Name the missing evidence. |
| `CHECK_FAILED` | A supporting check completed and failed. Preserve the check result without inferring a broader conclusion. |
| `CONTRADICTED` | The evidence meets the documented contradiction rule for the mapped claim. Include the precise observation and rule. |
| `BEYOND_CHECKS` | The statement exceeds the scope of the procedure. Link the author's limitation if explicitly disclosed. |

**CLAIM-03 · Decision rules.** The [decision engine](verifier/gap/gap.go) must return one primary verdict and retain all contributing reasons. Normalize infrastructure events and uncertain observations before applying the ordered decision table. Report the audit state, claim states and verdict separately.

| Precedence | Verdict | Decision |
|---|---|---|
| 1 | `FAILED` | A reliable executed check failed. When only a recount fails and it contradicts a headline, use the next rule. |
| 2 | `OVERCLAIMED` | A headline is contradicted or goes beyond the evidence without a recorded disclosure. |
| 3 | `ENVIRONMENT_MISSING` | A required capability or resource was absent and no higher rule applies. |
| 4 | `INCOMPLETE` | A required check is missing or indeterminate, a headline is `NOT_CHECKED`, a finding is unexplained, the plan or headline set is empty, an unexpected check appears or the audit cannot establish a pass. A disclosed `BEYOND_CHECKS` alone falls under rule 5. |
| 5 | `VERIFIED_WITH_EXEMPTIONS` | All required checks passed. Every headline was checked or has a disclosed limitation outside the checks. At least one exemption applies, including a single execution. List any limited headlines explicitly. |
| 6 | `VERIFIED` | The audit passed, all required checks passed twice on fresh inputs, every headline was checked and no exemptions or unresolved observations remain. |

**CLAIM-04 · Stable interpretation.** A disclosed limit on an unformalized statement does not convert it to `CHECKED`. Explicitly naming a missing check does not satisfy it. Explanations must distinguish these cases. A changed diagnostic procedure has its own result and links back to the original procedure. Keep the 000007 quick failure and its diagnostic result separately addressable. No external witness, payment, model or manual edit may promote a stored verdict.

**CLAIM-05 · Evidence of correctness.** Keep fixtures for all six outcomes, overlapping reasons, missing controls, a planned but absent stage, duplicated output, partial success, resource exhaustion and differing repeats. Test the invariant that every `VERIFIED` result satisfies all its conditions. Retain deterministic randomized tests with their seed and a reproducible failure case. A release has no quota of positive verdicts.

### Bundles and formats

- **DATA-01 · Contents.** A sealed bundle is self-contained for offline verification. Preserve the [documented inventory](docs/CRYPTO-VERIFIER-SPEC.md#61-files-of-a-bundle) of profile, plan and digest, attempt, source manifest, environment, controls, claim locations, scan, execution records, standard streams, reviewed scripts where applicable, results, audit, assessment, eligible receipts and seal. Document required, optional and forbidden files per outcome. No receipt may be synthesized for a harness that did not complete.
- **DATA-02 · Derivation.** One deterministic assessment procedure serves fresh and stored runs. Given the sealed inputs, the verifier reconstructs the plan and derived documents, checks their exact presence and bytes and binds the subject and verdict to the same run. It must refuse an internally inconsistent package even when its signature verifies. Report a missing or extra file, mismatched digest, invalid schema and incompatible profile as distinct cases.
- **DATA-03 · Formats.** Ship the [local schemas](verifier/schemas/) and matching core schemas, with version IDs, descriptions, examples, limits, ordering rules, nullability and compatibility policy. Keep `argus.receipt/v1` for the two synthetic controls and `argus.crypto-receipt/v1` for a qualifying workload. Validate the ledger, profile, assessment, seal, receipts, audit plan, audit results and request formats. Publish schemas for new manifests, comparisons, witness indexes, CLI output, gateway results and order states.
- **DATA-04 · Evolution.** Preserve closed v1 documents and their original bytes. Introduce new data through separately versioned, integrity-bound documents or a new format version. A reader must identify unsupported versions before interpretation. Document the supported producer and reader combinations, conversions, loss of information and rollback. Conversions preserve the original and its digest and identify the converter. Never silently re-sign history.
- **DATA-05 · Reproducible validation.** The [schema checker](verifier/scripts/check_schemas.py) must work from a clean standalone checkout with a pinned dependency source or an explicit verified core path. Include exact test dependency versions and an offline preparation procedure. Missing requirements produce an actionable blocked result naming the absent item. On the original regression corpus, verify all 180 documents across nine types and reject all 507 original invalid variants. Additional cases are counted separately.
- **DATA-06 · Packaging.** Enforce documented per-file, total decoded size, path, entry count and archive limits before publishing or extracting. Preserve the v1 limits of 256 listed artifacts and 16 MiB per artifact. Reject ambiguous paths, duplicate members, links, special files, malformed encodings, duplicate keys and unsupported numeric values. Reading a bundle never executes its contents. Verify the exact inventory after extraction. Provide test fixtures for boundary sizes, interrupted transport and cross-platform line endings.

### Keys and trust

- **TRUST-01 · Two verification levels.** Both implementations must agree on v1 signatures, canonical statements, file names, sizes and SHA-256 digests. The [Python verifier](verifier/scripts/verify_seal.py) checks signatures and inventory with the standard library. The Go verifier additionally re-derives the assessment and reports whether the catalog recognizes the profile. Publish a table of checks performed by each implementation and shared interoperability fixtures for the supported Ed25519 and RFC 8785 formats.
- **TRUST-02 · Trust decisions.** Show the signing key fingerprint, trust source, policy version, signer status, bundle digest and verification level. The public key in a bundle can establish internal integrity only. A key from the same download needs a separately authenticated fingerprint for publisher attribution. A one-time key stays labeled as such. The signer's timestamp is a claim about time. A signature alone cannot establish execution, reviewer independence or scientific correctness.
- **TRUST-03 · Key lifecycle.** Publish a versioned key directory covering role, owner, fingerprint, validity, replacement, retirement, revocation and effective dates. Keep release, ledger, service and witness identities distinguishable. Retain historical public keys and a documented offline trust snapshot. A policy change must report both historical verification and present trust status, including uncertainty about timing. Unknown, revoked and expired keys must never appear as currently trusted by default.
- **TRUST-04 · Custody and recovery.** Private keys stay outside source control, bundles, worker mounts, public logs and build artifacts. Enforce restrictive file permissions and refusal to overwrite existing keys. Release documentation must cover rotation, loss, compromise, replacement, notification and recovery. Test a rotation, an unavailable signer and verification of old records using a retained public key. No private production key is required by a pull request or local test.

### Ledger and history

- **LED-01 · Snapshot identity.** Each published snapshot binds the source revision, catalog and policy revisions, producer build, approved keys, sorted bundle digests, renderer version and generated file digests in a verifiable manifest. Retain the v1 rule of one official result per profile, signer and source snapshot. Additional attempts, alternate signers and revised profiles have their own immutable identities and references.
- **LED-02 · Publication.** Build into a separate location, verify every input with the intended trust policy, regenerate both views and check the complete manifest before making it current. Publishing is atomic for readers. A missing file, unknown profile, inconsistent source revision, duplicate official entry or interrupted update leaves the last verified snapshot available and reports why the candidate was refused. Test a rollback without rewriting history.
- **LED-03 · Public view.** Human and machine views share counts and meanings. Each row links to the exact source, profile, bundle, verification instructions, assessment, exceptions and witness comparisons. Show planned, reported, passed, failed, skipped, uncertain and missing counts separately. The new view of 000013 reads `5 planned / 0 reported / 0 passed`. Keep the original rendering available for historical verification.
- **LED-04 · Navigation.** Users can locate a note, claim, run, profile revision, signer or commit, filter by verdict, support type and reproduction status, and compare revisions via stable links. Provide a readable narrow-screen view, keyboard navigation, text equivalents for color and explicit empty, unavailable and stale states. The downloadable ledger remains usable offline. Reading the current public view must not trigger execution.
- **LED-05 · Corrections.** Every change to a published result is an append-only correction with a reason, date, reviewer, affected IDs and links in both directions. Show withdrawn, superseded and disputed records clearly. A withheld artifact has a visible disposition where disclosure is permitted. A correction cannot silently remove an unfavorable observation. Changes to headline selection must explain the difference in coverage between revisions.

### Independent reproduction

**REP-01 · Three separate facts.** Show the verdict of each run, agreement between comparable runs and the status of human review independently. Distinguish a repeat in the same bundle, a separate execution by the same operator, an external execution by another operator and a review of the claim map. A different key, machine name or uploaded copy does not establish independence on its own.

**REP-02 · Comparison contract.** The [reproduction wrapper](ledger/reproduce.sh) and [comparison tool](verifier/scripts/compare_runs.py) must verify both inputs before presenting a trusted comparison. Identify the two seals and trust decisions. Compare source identity, exact profile and reviewed script digests, plan semantics, runner level and policy compatibility before comparing outcomes. Show producer, toolchain, architecture, CPU features, system and effective limits as context. Declare which differences change the procedure and which are expected on another machine.

| Comparison | Meaning and required output |
|---|---|
| `AGREE` | Comparable procedures give the same normalized observations. Include both original verdicts, even for matching `FAILED` or `INCOMPLETE`. |
| `DIFFERENT` | Comparable runs differ. List each differing check, missing result, claim, theorem inventory, exception, resource cause or verdict with the two values and evidence references. |
| `NOT_COMPARABLE` | A material input or policy differs, or the necessary comparison data is unavailable. Name the incompatible fields. |
| `INVALID` | At least one bundle cannot be verified at the requested trust level. Identify the failing side and diagnostic. It contributes no trusted reproduction. |

**REP-03 · Normalization.** Use a documented, versioned comparison policy. Preserve multiplicity of repeated findings, counts, locations, reasons and disclosure flags. Run IDs, timestamps, elapsed time and machine-dependent log bytes can differ without changing semantic agreement. Keep those differences inspectable. Comparing a file to itself can test equality but yields zero new executions. The comparison exit contract distinguishes agreement (0), comparable differences (1) and unavailable or invalid comparison (2), with machine-readable reasons.

**REP-04 · Witness contributions.** The [witness area](witnesses/) includes a contribution template and validation guide. A submission binds the reference snapshot and run, witness bundle, public key, declared relationship to the original operator, permitted public environment metadata, tool versions and reproduction method. A reviewer checks consent, provenance, trust, comparability and absence of sensitive data. Untrusted contributions are validated as files without executing supplied code. Publish the decision and rationale using stable links.

**REP-05 · Evidence of use.** Include at least one real, publicly inspectable rerun of a supported profile on a separate machine by an external operator with a distinct key and documented independence. A valid disagreement qualifies. Keep a tested conflicting example even when real results agree, label synthetic examples and exclude them from public witness counts. Deduplicate by evidence identity and identify repeated submissions by the same operator. Display the number of distinct operators and unresolved disputes without voting a claim into a stronger verdict.

### HTTP and MCP

**API-01 · Published interface.** Ship a versioned HTTP contract with request and response schemas, sample messages, status codes, size limits, authentication requirements, caching rules, request IDs and compatibility tests. Document the MCP transports, negotiated protocol versions, capabilities, tools, metadata and error behavior. Preserve the current [HTTP](verifier/gateway/http.go) and [MCP](verifier/gateway/mcp.go) contracts for supported clients. Version incompatible changes explicitly.

| Surface | Required result |
|---|---|
| `GET /` and `GET /healthz` | Service identity, version and capabilities on the root. A lightweight liveness response separate from readiness for reading, execution and payment. |
| `GET /v1/catalog` and `list_profiles` | Reviewed profiles with revision, requirements and eligibility for this deployment. Explain unavailable profiles and distinguish archived, local-only and live profiles. |
| `GET /v1/ledger` and `read_ledger` | HTTP returns the verified snapshot. MCP returns a summary without arguments or the full entry for a selected profile. Include a verifiable reference to the same snapshot. |
| `POST /v1/verify/repo-claim` and `verify_repo_claim` | Accept an eligible catalog ID. Bind the effective revision before any commitment. Return the sealed outcome with its limitations or a precise refusal. |
| `POST /v1/verify/poc` and `verify_poc` | Disabled on the default public service. Refuse without execution or charging and omit the disabled tool from discovery. Document the isolated operator-controlled scope of any enabled deployment. |
| `POST /mcp` | Support discovery, negotiation, tool listing and calls for each advertised version. Reject conflicting version declarations and unsupported parameters consistently. |
| `GET /.well-known/agent-registration.json` | Describe the enabled service accurately. Advertise only verified registrations and available payment capabilities. Leave absent registrations empty. |
| Order status and retrieval | Publish versioned, authenticated operations for status, cancellation where allowed, reconciliation status and recovery of stored results. Document their HTTP routes, MCP equivalents, retention and error schemas. |

- **API-02 · Identical results.** CLI, HTTP and MCP use the same assessment procedure for identical evidence. Preserve `argus.gateway-result/v1` fields for operation, verdict, payment, assessment, nullable receipt, seal and seal digest. HTTP carries the archive in the documented encoding. MCP returns concise text and structured output with the same archive as a separate `application/gzip` resource. An ordinary offline verifier must accept the recovered archive. New order metadata must respect existing version boundaries.
- **API-03 · Discovery.** Advertise only enabled tools and accepted versions. Instructions, annotations, example payloads, billing status and allowed operations must reflect the active mode. A free call must not be described as paid. A call that creates work or can settle a payment must not be labeled read-only. A read-only deployment exposes no compute or payment tool. A catalog change invalidates stale capability information.
- **API-04 · Errors.** Errors include a stable code, safe message, correlation ID and whether retry is appropriate. Distinguish malformed input, unknown profile, disabled operation, known but unavailable profile, conflict, excessive size, rate limit, busy worker, unavailable dependency and internal failure. Retain `429` and `503` with `Retry-After` where applicable. Neither refusal consumes a payment. A 202 acknowledges admission only. MCP can return an application error over HTTP 200. A completed response must identify the result and its verdict separately from transport status.
- **API-05 · Integration.** Provide a working reference client and recorded contract tests using a real MCP client for each supported protocol family. Verify that a read-only client such as ANIMUS Space can display a ledger entry and its provenance without receiving execution credentials, a signing key or a wallet. The public client must work independently of Space, Link, Luka and hosted AI services. Treat evidence text as untrusted data when presenting it to an agent.

### Orders and payment

**PAY-01 · Modes.** Provide distinct `free`, `dry-run`, `testnet` and `mainnet` configurations. Keep the example in simulation with live settlement and third-party programs disabled. Local free execution binds to loopback. Clearly label simulated authorization and settlement. A live configuration must validate its network, recipient, asset, facilitator, credentials, limits and pricing before accepting work. Fail closed on invalid production configuration. Never fall back silently between networks or modes.

**PAY-02 · Terms.** Before authorization, show the operation, exact input revision, amount in base units and readable units, asset, network, recipient, expiry, conditions for charging, retention and recovery terms. The client can decline without starting work. Keep the x402 HTTP exchange with `402`, `PAYMENT-REQUIRED`, `PAYMENT-SIGNATURE` and `PAYMENT-RESPONSE` and the documented MCP `isError`, `x402/payment` and `x402/payment-response` metadata. An informational discovery challenge cannot reserve work or cause a payment.

**PAY-03 · Order identity.** Before the client authorizes a charge it must have an order reference and a protected recovery mechanism that survives loss of the initial response. Bind a durable idempotency key to the authorized caller, normalized request digest, operation, profile revision or request identity and terms. Concurrent submissions and retries after restart resolve to the same order. Different inputs under the same key return a conflict. An order ID alone must never grant access to a private result.

**PAY-04 · Separate states.** Persist the execution, delivery and settlement state independently, with timestamps and a durable transition history. A caller must be able to tell whether work was admitted, started, completed, refused, cancelled or interrupted, whether its artifact is recoverable, and whether payment was attempted, settled, refused, unnecessary or unresolved. Preserve the legacy response values and expose finer distinctions through the versioned order record.

| Observed outcome | Settlement and recovery contract |
|---|---|
| Invalid, unauthorized, unavailable, busy, cancelled before completion or no valid result | No charge. Explain the refusal or interruption and release unused reservations. |
| `INCOMPLETE` or `ENVIRONMENT_MISSING` | Deliver the available verified evidence without settlement. Show `not-charged` where paid terms were presented. |
| `VERIFIED`, `VERIFIED_WITH_EXEMPTIONS`, `OVERCLAIMED` or `FAILED` | Eligible only under agreed paid terms, a verified authorization and a recoverable sealed result. The amount is independent of which eligible verdict was returned. |
| Storage, integrity or receipt validation fails | Do not submit settlement. Preserve a diagnostic and permit a safe recovery decision. |
| Provider response is ambiguous | Mark `pending`, preserve access to the verified result and reconcile the original transaction. Never infer success from a timeout or silently submit a second charge. |
| Client disconnects after completion | Respect the original terms. The same authorized client can retrieve the same archive and payment status after restart without repeating the computation or payment. |

**PAY-05 · Durability.** Verify and persist the final archive, its digest, the order binding and the settlement intent outside temporary execution storage before contacting the settlement provider. Record the outcome durably. A restart in any gap between these writes must recover the order, reconcile uncertainty and prevent duplicate settlement. Reconciliation can escalate to a documented manual review with an audit trail when the provider cannot establish an outcome.

**PAY-06 · Customer recovery.** Provide protected redownload, explicit expiry, a receipt with a support reference, and a documented dispute or refund process for a charged but unrecoverable result. Keep pending orders recoverable until resolved under the published policy. On expiry remove private artifacts according to policy, report expiry to the authorized user and preserve only the minimal records required for reconciliation and duplicate prevention. Never publish a private order to the research ledger automatically.

**PAY-07 · Acceptance.** Demonstrate duplicate and concurrent requests, changed input, expiry, refusal, interrupted upload, insufficient storage, lost reply, provider timeout, recovery after process termination on either side of settlement, wrong-caller retrieval, repeated download and expiry cleanup. Record counts of executed jobs, settlement attempts, confirmed charges and archive digests. A successful retry yields one order, at most one charge and identical result bytes. Use controlled test doubles in CI. Claim testnet or live interoperability only for a separately authorized, documented exercise in that environment.

### Operations and privacy

- **OPS-01 · Isolation of services.** A read-only service loads only verified, versioned data. Execution uses dedicated workers with bounded concurrency and separate scratch space. Signing and payment credentials remain outside workers. The gateway exposes no arbitrary system command, remote repository checkout or general-purpose job interface. No production service is required for the offline workflow.
- **OPS-02 · Admission and capacity.** Publish concurrency, queue depth, per-client quotas, queue deadline, worker class and per-profile limits. A single active worker and a zero-length waiting queue are valid when declared. Accepted work must have an accountable owner, deadline and cancellation policy. Reject work that cannot fit the available resources or authorization lifetime. A long-running job requires a documented asynchronous contract or a clear unavailable status. Do not offer every catalog entry under a single short timeout.
- **OPS-03 · Deployment.** Ship a tested Linux service configuration, an example reverse proxy configuration and instructions for local validation, update, rollback, backup and restore. Align application, proxy, client, service stop and authorization timeouts. Provide separate writable durable storage for orders. Demonstrate graceful shutdown and recovery from abrupt termination. Test each advertised image and service combination on a clean host. Label untested alternatives experimental.
- **OPS-04 · Availability.** Health reports distinguish process liveness, the last verified snapshot and readiness to execute, sign, store and settle. A failed publisher retains the previous verified snapshot with an explicit freshness indicator. A failed payment or storage dependency suspends affected orders without preventing public ledger reads. Document who can pause execution, revoke a release or restore a snapshot.
- **OPS-05 · Observability.** Provide structured logs and metrics for accepted, refused, queued, completed and interrupted jobs, reasons for blocked runs, queue and execution times, peak memory, task count, storage failures, verification failures, pending payments and failed deliveries. Separate preparation, execution, wall and CPU time. Report measured capacity and latency distributions against a named machine and workload. Publish tested operating limits and alert criteria. Do not infer service throughput from archived harness durations.
- **OPS-06 · Data handling.** Publish what is collected, why, who can read it, retention periods, expiration rules, backup handling and private reporting contacts. Redact secrets, payment payloads, recovery credentials, raw request bodies and identifying host data from logs and shared diagnostics. Public contributions require a publication review before signing. If private material is found, withdraw the affected copy under a documented procedure. Any redacted replacement has its own identity and provenance.

### Tests and CI

Every required check must identify the tested Git commit and build. A workflow that fails to start, creates no jobs, reports no tests, is cancelled or silently omits a required environment provides no passing evidence. The [ordinary workflow](.github/workflows/ci.yml) and [repetition workflow](.github/workflows/repeat-run.yml) must make their different scopes clear.

| ID | Required evidence | Condition for acceptance |
|---|---|---|
| CI-01 | Clean build | A fresh checkout builds the CLI from pinned dependencies. Formatting, module verification, static analysis, schema validation and basic command examples pass. Rebuild without network access after documented preparation. |
| CI-02 | Package coverage | Account for every package returned by `go list ./...` in the verifier module. Include `catalog`, `cmd/argus-verify`, `gap`, `gateway`, `harness`, `jcs`, `ledger`, `poc`, `receipt`, `runner`, `sandbox`, `scan`, `seal` and `source`. Report executed, failed, skipped and unstarted tests per package. Compare coverage with the previous release and explain regressions. |
| CI-03 | Real execution | A dedicated supported Linux job runs the complete suite with `ARGUS_REQUIRE_SANDBOX=1`. Require working isolation, synthetic controls, fresh files, actual resource limits, cancellation and cleanup. Exercise task limits on a suitable constrained worker. A sandbox-free job cannot substitute for this job. |
| CI-04 | Restricted host | A machine with Bubblewrap installed but unusable returns an actionable blocked result. Optional local tests may skip with a reason. Mandatory CI fails explicitly. Empty check lists, absent receipts and source acquisition failures produce diagnostics without a panic or an incorrect source mismatch. |
| CI-05 | Compatibility | Both verifiers check all reference bundles. Test historical rendering, line endings, trust decisions, schema versions, known and unknown profiles, changed evidence, interrupted publication and recovery. Verify the counts and hashes in [the reference snapshot](#reference-snapshot). |
| CI-06 | Repeatability | Exercise clean and warm preparation, a successful isolated rerun, two agreeing negative results, a disagreement and incompatible inputs. Include resource-constrained and capable hosts. Publish machine characteristics and all material differences. Keep public witness evidence distinct from CI-generated fixtures. |
| CI-07 | Service | Run HTTP and MCP contract tests, a full gateway-to-offline-verifier round trip, read-only operation, queue saturation, safe refusal, restart, order recovery and simulated settlement. Confirm the same bytes are delivered over both transports for one stored result. |
| CI-08 | Robustness | Run race detection on supported packages, deterministic decision tests and bounded parser and serialization tests. Record the exact selections, seeds and diagnostics. Test read failures, full disks, partial writes, invalid configuration and clean process shutdown. |
| CI-09 | Release installation | Install the actual candidate archive on a clean supported machine. Check its provenance, run the published quick start and verify the reference fixture without a compiler or external account. Exercise each supported package format. |

**CI-10 · Reporting.** Publish a machine-readable report and a readable summary with job URLs, commit, tool versions, environment, command, exit status, counts, omissions, duration, logs and artifact digests. Define the distinction between top-level tests, subtests and fuzz seeds. A panic or early exit leaves the suite incomplete. Required failures and unexplained skips block acceptance. Optional tests have a stated reason, owner and supported environment. A local pass cannot replace an unstarted GitHub Actions job.

**CI-11 · Workflow boundaries.** Pin third-party actions to reviewed commits and grant only required permissions. Pull requests from contributors have no production credentials or release privileges. Validate incoming bundles as inert files. Keep privileged publishing separate from untrusted changes. Ordinary CI uses synthetic fixtures or archived evidence. Any costly repeat requires an eligible reviewed profile and an explicit resource budget. Publish validated archives as artifacts with checksums and retention information instead of encoding a bundle in job logs.

### Release files

**DIST-01 · Public distribution.** A stable, non-draft GitHub Release points to a versioned tag and exact source commit. The tag, CLI version, package manifest, catalog index, schema inventory and release notes agree. Preserve prior artifacts under immutable names. Corrections use a new version with a link to the affected release.

| Deliverable | Minimum contents |
|---|---|
| Native distribution | Linux x86-64 binary, version information, runtime requirements, checksums, license, notices and a tested offline verification example. |
| Source and build recipe | Tagged source, dependency locks, exact compiler and platform, build commands and flags, reproducibility comparison from two clean builds, dependency inventory and software bill of materials. Account for any byte differences. |
| Verification kit | Standalone Python verifier, public trust information, compatibility table, versioned schemas, example accepted and refused documents, and offline verification instructions. |
| Research snapshot | Catalog manifest, immutable profiles, referenced scripts, public bundles, ledger in JSON and Markdown, comparison policy, witness index and stable artifact links. Large optional toolchains have separate preparation instructions and verified identities. |
| Release provenance | Signed checksum manifest covering every distributed archive, independently checkable publisher fingerprint, producer commit and builder identity. State exactly which attestations exist and how to verify them. |
| Operator kit | Sample configuration with no live secrets, supported deployment files, interface contracts, reference client, mode descriptions, limits, readiness checks, monitoring, data retention and recovery procedures. |
| Release notes | Supported environments and features, changes since the previous version, known limitations, compatibility and migration instructions, breaking changes, security contact, support scope, deprecation policy and rollback instructions. |

**DIST-02 · Repository experience.** Keep the banner, purpose, working quick start, current results, limitations and external credits visible. Link the actual release, verification guide, [ledger](ledger/LEDGER.md), [reproduction guide](ledger/REPRODUCE.md), [verifier](verifier/README.md), [specification](docs/CRYPTO-VERIFIER-SPEC.md), [operator guide](verifier/deploy/README.md), [license](LICENSE), [notices](NOTICE), contribution rules and private security channel. Examples must be tested from their stated working directory. Documentation must distinguish file verification, exact historical reconstruction and fresh execution. No badge may imply success beyond its underlying job.

**DIST-03 · Contributions.** Provide templates for a witness run, a claim-map correction, a reproducibility issue and a profile change. Ask for version, platform, expected and observed results, safe evidence references and known omissions. Explain what must be removed before public submission. Direct sensitive reports to [the private reporting policy](https://github.com/Animus-OSC/.github/blob/main/SECURITY.md). Document review responsibility, attribution, licensing and how a disputed decision can be corrected.

### Acceptance record

Publish a single evidence index tied to the release commit and the digests of the distributed bytes. Each row contains the requirement ID, tested build, applicable environment, expected behavior, observed result, status, evidence link, reviewer and date. One artifact may support multiple rows if each assertion is identifiable.

| User | Demonstration required on the release candidate |
|---|---|
| Reader | Download the kit, establish the publisher key, verify the reference bundle offline and explain why a valid bundle can contain an incomplete verdict. |
| Researcher | Trace a headline to the exact source and its mapped evidence, reproduce an eligible profile, inspect a constrained run and compare results without losing the original verdict. |
| Contributor | Submit a signed external result, retain an explained disagreement and retrieve both the original and the reviewed comparison from the public index. |
| Maintainer | Rebuild both historical files byte for byte, check a new snapshot, demonstrate a rejected publication and recover the last verified version. |
| Integrator | Read the same snapshot through HTTP and MCP, distinguish unavailable capabilities and recover a result that verifies locally using the published key. |
| Operator | Demonstrate bounded execution, safe overload behavior, recovery after restart, key rotation, and simulated delivery after a lost response with no duplicate charge. |

Use `PASS`, `FAIL`, `BLOCKED` or `NOT_RUN` for evidence status. An explicitly optional deployment may be marked `NOT_APPLICABLE` only with the disabled behavior tested, the scope stated publicly and the unsupported capability absent from discovery. A known limitation does not waive a required failure. All applicable requirements must pass against the released build. The historical research ledger may still contain failures, missing resources and incomplete results. Faithfully preserving and explaining those outcomes is part of acceptance.

---

<p align="center">
  <a href="https://github.com/Animus-OSC/argus-connection">Argus</a> &nbsp;·&nbsp; <a href="https://github.com/Animus-OSC/argus-sdk">Argus SDK</a> &nbsp;·&nbsp; <a href="https://github.com/Animus-OSC/luka-sdk">Luka SDK</a>
  <br />
  <sub><a href="https://github.com/Animus-OSC">ANIMUS OSC</a> &nbsp;·&nbsp; <a href="https://github.com/Animus-OSC/.github/blob/main/CONTRIBUTING.md">Contributing</a> &nbsp;·&nbsp; <a href="https://github.com/Animus-OSC/.github/blob/main/SECURITY.md">Security</a> &nbsp;·&nbsp; <a href="LICENSE">License · Apache-2.0</a></sub>
</p>
