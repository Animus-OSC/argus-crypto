# argus-verify

A research repository says "proved in Lean" and "all checks pass". `argus-verify` runs those checks in a sandbox, compares them with the sentences of the text, and signs what it found. The result says which claims were checked here, which rest on somebody's stored record, and what a pass leaves out. Anyone can check the signed result offline.

- [The ledger](../ledger/LEDGER.md): sealed results for [anthropics/crypto-notes](https://github.com/anthropics/crypto-notes)
- [Specification](../docs/CRYPTO-VERIFIER-SPEC.md): profiles, sandbox, verdicts, seal, gateway
- [Read-only deployment](deploy/READ-ONLY.md) for HTTP and MCP archive access
- [Command contracts](cmd/argus-verify/README.md) for offline inventory, verification and machine output

It is built on [Argus](https://github.com/Animus-OSC/argus-connection), its only dependency, which `go.mod` pins to a commit and `go.sum` to a hash. Go fetches it at the first build. The native build targets x86-64 Linux with Go 1.26.12. Only isolated execution requires working Bubblewrap and resource controls.

## Start

Build it and check a published result. This runs nothing from the notes:

```sh
cd verifier
go build -trimpath ./cmd/argus-verify
./argus-verify list
./argus-verify verify-seal --bundle ../ledger/bundles/000010-quick --trust ../ledger/ledger.pub
```

Repeat that run on your machine, in about a minute:

```sh
../ledger/reproduce.sh crypto-notes/000010/quick
```

Run a proof of concept, here a synthetic vault that can be drained:

```sh
python3 scripts/toolchains.py --tools ~/argus-tools foundry-1.11.0 solc-0.8.39
./argus-verify poc --request examples/poc/forge-vault-reentrancy.json --files examples/poc/forge-vault-reentrancy \
    --tools ~/argus-tools --output /tmp/vault-bundle
```

The sandbox limits accidents. It is not a boundary against hostile code, so read a proof of concept before you run it.

## What the verdicts mean

| Verdict | Meaning | Exit code |
|---|---|---|
| `VERIFIED` | Every headline claim was checked twice here, and no exemption is known. | 0 |
| `VERIFIED_WITH_EXEMPTIONS` | Every headline claim was checked, with exemptions that are listed. | 0 |
| `OVERCLAIMED` | A headline is contradicted, or goes beyond its evidence without saying so. | 1 |
| `FAILED` | A check ran to its end and failed. | 1 |
| `INCOMPLETE` | A planned check or a headline claim was not checked here. | 2 or 4 |
| `ENVIRONMENT_MISSING` | A tool, memory, room for processes or a processor feature was missing. | 2 |

`INCOMPLETE` is no reproach. It says that this run cannot vouch for a sentence, and which sentence.

## The code

| Folder | Task |
|---|---|
| `catalog/` | The closed list of profiles and reviewed scripts |
| `source/`, `scan/`, `harness/` | Pinned source, search for placeholders and skipped tests, parsers of the checkers' output |
| `sandbox/` | Command line and limits of Bubblewrap |
| `gap/` | From claims and evidence to a verdict |
| `runner/` | One run from the plan to the sealed bundle, and the check of a stored bundle |
| `receipt/`, `jcs/`, `seal/` | Receipts, RFC 8785, Ed25519 |
| `poc/` | Proofs of concept |
| `ledger/` | `ledger.json` and `LEDGER.md` from the bundles |
| `gateway/` | HTTP, MCP and x402 |
| `scripts/` | A second verifier in Python, download of source and toolchains, a client of the gateway |

```sh
go vet ./... && go test ./...          # no network needed; tests with unavailable worker prerequisites report the reason
ARGUS_REQUIRE_SANDBOX=1 go test ./...  # the same, but a missing sandbox is a failure
```

Run the tests as a user without privileges. On Ubuntu 24.04, AppArmor may keep Bubblewrap from starting. [The deployment guide](deploy/README.md) says what to do.

## Add a profile

A profile is a JSON file in `catalog/profiles/`. It names the checks that the note's own harness has to report, quotes the claims, and maps each claim to checks.

1. Copy the profile of a similar note and change the folder, the runner and the names of the checks.
2. Quote the headline claims word for word. For each, name the check that decides it, or write what the evidence leaves open.
3. Run `argus-verify scan --dir NOTE`, read every hit, and write a rule with the exact count and your reason.
4. Run `python3 scripts/pin_profiles.py --repository crypto-notes`. It fills in commit, trees, lines and digests.
5. Build, run the profile and read the result. If a check fails, look for the cause in your profile and your machine first. Four of the first five failures here were our own: a missing Python package, too little memory, Rust packages that we had not downloaded, and our limit on processes.
6. Open a pull request with the profile and your bundle.

A reviewer will ask whether the evidence really says what the quoted sentence says. The program cannot tell, and this is where mistakes happen.

## Limits

- The claim maps and this program were written with the help of Claude, a model of the family that also wrote the notes. It is an outside run, and not an independent review.
- Lean proves formal statements. Whether they say the same as the text is a matter of reading. So every result with a Lean proof lists them as an exemption, with the number of lines to read.
- A seal shows who vouches for which files. It does not show that a run took place. Repeat the run.
- Most profiles use the level `quick`. The heavier levels need up to 92 GB of memory, and the ledger says which claims depend on them.
