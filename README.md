<p align="center">
  <a href="https://github.com/Animus-OSC"><img src="assets/argus-crypto.webp" width="100%" alt="ANIMUS OSC · Argus Crypto — Signed, repeatable runs" /></a>
</p>

<p align="center">
  <a href="#check-us">Quick start</a> &nbsp;·&nbsp;
  <a href="ledger/LEDGER.md">Ledger</a> &nbsp;·&nbsp;
  <a href="verifier/README.md">Verifier</a> &nbsp;·&nbsp;
  <a href="docs/CRYPTO-VERIFIER-SPEC.md">Specification</a>
</p>

# Does it pass on another machine?

**Signed, repeatable runs of the checks in Anthropic's [crypto-notes](https://github.com/anthropics/crypto-notes)**

On 22 December 2026, Anthropic published 222 research notes on cryptography and complexity theory, all written by Claude. Many come with proofs in Lean, some with fast code in C and Rust, and 17 with a script `check.sh` that tests them. The repository says: "Pull requests and issues will not be accepted." A run that fails has no place to go there.

It has one here. This ledger records what happens when other people run those checks: every result, the sentence of the note that it supports, and what a pass leaves out. **Issues and pull requests are open.**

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
| `VERIFIED_WITH_EXEMPTIONS` | 5 | every headline claim was checked here, with the listed exemptions |
| `OVERCLAIMED` | 0 | a headline is contradicted, or goes beyond its evidence without saying so |
| `INCOMPLETE` | 15 | a planned check or a headline claim was not checked here |
| `ENVIRONMENT_MISSING` | 1 | our machine lacked memory, room for processes, a tool or a processor feature |
| `FAILED` | 1 | a check ran to its end and failed |

[**LEDGER.md**](ledger/LEDGER.md) has all 22 runs, claim by claim. 31 of 59 headline claims were checked here.

Most entries say `INCOMPLETE`, and that is no reproach. Our machine has 4 GB of memory, and the full check of one note took the authors 92 GB. An entry names each sentence that such a run cannot vouch for.

## Check us

One command repeats a run on your machine and compares it with ours. It needs x86-64 Linux, Go 1.26, Python 3.12, Git and Bubblewrap:

```sh
ledger/reproduce.sh crypto-notes/000010/quick
```

To check only the signatures, Python is enough:

```sh
python3 verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*
```

[REPRODUCE.md](ledger/REPRODUCE.md) has the details.

## What we need

1. **Your run,** above all on a machine with 16 GB of memory or more, or with an Intel processor. Open a pull request that adds your bundle and your public key under `witnesses/`. We check it with `verify_seal.py` and `compare_runs.py` and publish the result, whether it agrees with ours or not.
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

The runs are made with [argus-verify](verifier/README.md), which is open source under the Apache License 2.0. The notes are by their authors under MIT or CC0.

---

<p align="center">
  <a href="https://github.com/Animus-OSC/argus-connection">Argus</a> &nbsp;·&nbsp; <a href="https://github.com/Animus-OSC/argus-sdk">Argus SDK</a> &nbsp;·&nbsp; <a href="https://github.com/Animus-OSC/luka-sdk">Luka SDK</a>
  <br />
  <sub><a href="https://github.com/Animus-OSC">ANIMUS OSC</a> &nbsp;·&nbsp; <a href="https://github.com/Animus-OSC/.github/blob/main/CONTRIBUTING.md">Contributing</a> &nbsp;·&nbsp; <a href="https://github.com/Animus-OSC/.github/blob/main/SECURITY.md">Security</a> &nbsp;·&nbsp; <a href="LICENSE">License · Apache-2.0</a></sub>
</p>
