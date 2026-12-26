# Repeat a run of the ledger

A signature shows who vouches for a result. A repeated run shows whether it holds. One command does the whole thing:

```sh
git clone https://github.com/Animus-OSC/argus-crypto
cd argus-crypto
ledger/reproduce.sh crypto-notes/000010/quick
```

It checks all published bundles, builds the program, downloads the part of `anthropics/crypto-notes` that the profile reads and the toolchains that it needs, runs the profile in the sandbox without a network, and compares your result with the published one. It reports `AGREE`, `DIFFERENT`, `NOT_COMPARABLE` or `INVALID`. A signed result produced with a disposable key is labeled `integrity-only`. No independent identity is inferred.

## What you need

- x86-64 Linux, a user without root rights and a working `systemd-run --user --scope` resource controller. A failed controller probe blocks preparation before downloads.
- Go 1.26, Git, Python 3.12 or later, and Bubblewrap
- For notes with programs: Ubuntu 24.04 with `build-essential clang file libgmp-dev libssl-dev pkg-config zstd`. The Python packages are pinned for its Python 3.12.
- The memory that `argus-verify list` shows for the profile, and about 1 GB more
- For `crypto-notes/000015/quick`: room for 10,000 processes at once. The script allows 16,384, but a container, a session or `ulimit -u` may allow fewer. The run then ends as `ENVIRONMENT_MISSING` and names the limit.

Everything goes into `~/.cache/argus-verify`, or the folder in `ARGUS_WORK`. Delete it when you are done. If your system is not Ubuntu 24.04, unpack one into a folder and name it in `ARGUS_ROOT`. The run then uses its compilers.

`bwrap: setting up uid map: Permission denied` means that your system restricts user namespaces. [The deployment guide](../verifier/deploy/README.md) explains the setting.

## Which profile

| You want to see | Profile | It needs |
|---|---|---|
| The whole path, quickly | `crypto-notes/000010/quick` | the system's Python |
| A finding: a check that fails on AMD Zen 5 | `crypto-notes/000007/quick` | GCC and Python |
| Rust, C and vectors of standards | `crypto-notes/000004/quick` | Rust 1.99.0, GCC, Clang and crates |
| A Lean proof | `crypto-notes/000213/lean` | Lean 4.34.1 and Mathlib, which takes several GB |

[LEDGER.md](LEDGER.md) lists all of them with the time that they took.

## Only check the signatures

This needs Python 3 alone and works on any system:

```sh
python3 verifier/scripts/verify_seal.py --trust ledger/ledger.pub ledger/bundles/*
```

With Go, `argus-verify verify-seal` also derives every verdict again from the stored evidence. In a checkout of this repository:

```sh
cd verifier && go build ./cmd/argus-verify
for b in ../ledger/bundles/*; do ./argus-verify verify-seal --bundle "$b" --trust ../ledger/ledger.pub; done
./argus-verify ledger --bundles ../ledger/bundles --trust ../ledger/ledger.pub --output ../ledger --check
```

The last line shows that `ledger.json` and `LEDGER.md` hold nothing that the bundles do not say.

## Your result differs

That is the interesting case. A different processor, compiler or amount of memory can explain it, and the bundle records all three. Please open an issue with your bundle, or a pull request that adds it with your public key. We check it with both verifiers and link to it.

Do not send differences to the authors as a security report unless you have read the failing check. The one failure in this ledger so far is a false alarm of a test.

## Without the script

In a checkout of this repository:

```sh
cd verifier && go build ./cmd/argus-verify
id=crypto-notes/000010/quick
python3 scripts/fetch_source.py --profile $id --repository ~/crypto-notes
python3 scripts/toolchains.py --profile $id --repository ~/crypto-notes --tools ~/argus-tools
systemd-run --user --scope -p MemoryMax=1800M -p MemorySwapMax=0 -p OOMPolicy=continue \
    ./argus-verify run --profile $id --repository ~/crypto-notes --tools ~/argus-tools --output ~/my-bundle
python3 -B scripts/compare_runs.py --left-trust ../ledger/ledger.pub --verifier ./argus-verify ../ledger/bundles/000010-quick ~/my-bundle
```
