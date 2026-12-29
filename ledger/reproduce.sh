#!/bin/bash
# Repeats a run of the ledger on your machine and compares the two.
#
#   ledger/reproduce.sh crypto-notes/000010/quick
#
# It needs x86-64 Linux, a user other than root, Go 1.26, Git, Python 3 and
# Bubblewrap. Notes with programs also need the packages of Ubuntu 24.04 that
# REPRODUCE.md lists. Everything it makes is in the folder $ARGUS_WORK, by default
# ~/.cache/argus-verify. It downloads a part of crypto-notes and pinned
# toolchains. The run itself has no network. ARGUS_ROOT can name the folder of
# another system whose compilers the run uses.
set -euo pipefail
[ $# = 1 ] || { sed -n '2,12s/^# \{0,1\}//p' "$0"; exit 2; }
id=$1
here=$(cd -- "$(dirname -- "$0")/.." && pwd -P)
work=${ARGUS_WORK:-$HOME/.cache/argus-verify}
[ "$(id -u)" != 0 ] || { echo "Run it as a user without privileges." >&2; exit 2; }
for program in go git python3 bwrap; do command -v $program > /dev/null || { echo "$program is missing" >&2; exit 2; }; done
# Refuse an unknown profile or a missing resource controller before downloads.
if ! budget=$(python3 - "$here" "$id" <<'PY'
import json
from pathlib import Path
import sys

root, name = Path(sys.argv[1]), sys.argv[2]
profiles = [json.loads(p.read_text()) for p in (root / "verifier/catalog/profiles").rglob("*.json")]
memory = [p["runner"]["memory_mb"] for p in profiles if p["id"] == name]
entries = json.loads((root / "ledger/ledger.json").read_text())["entries"]
published = [e["bundle"] for e in entries if e["profile"] == name]
if len(memory) != 1 or type(memory[0]) != int or memory[0] < 1 or len(published) != 1:
    sys.exit("BLOCKED: expected one reviewed profile and one reference record")
print(memory[0], published[0])
PY
); then exit 2; fi
read -r memory published <<<"$budget"
limit=(systemd-run --user --scope --quiet -p "MemoryMax=$((memory + 900))M" -p MemorySwapMax=0 -p TasksMax=16384 -p OOMPolicy=continue)
if ! "${limit[@]}" true; then
    echo "BLOCKED: systemd user scope unavailable. No unbounded fallback." >&2
    exit 2
fi
mkdir -p "$work/scratch" "$work/runs"
work=$(cd -- "$work" && pwd -P)

program=$here
tools=$program/verifier/scripts

echo "== The published bundles"
python3 -B "$tools/verify_seal.py" --trust "$here/ledger/ledger.pub" "$here"/ledger/bundles/*
echo "== The program, the source and the toolchains"
(cd "$program/verifier" && GOTOOLCHAIN=local go build -trimpath -o "$work/argus-verify" ./cmd/argus-verify)
python3 -B "$tools/fetch_source.py" --profile "$id" --repository "$work/crypto-notes"
python3 -B "$tools/toolchains.py" --tools "$work/tools" --profile "$id" --repository "$work/crypto-notes"

echo "== Your run"
attempt=$(mktemp -d "$work/runs/attempt.XXXXXXXXXX")
out=$attempt/bundle
code=0
"${limit[@]}" "$work/argus-verify" run --profile "$id" --repository "$work/crypto-notes" --root "${ARGUS_ROOT:-/}" --tools "$work/tools" --scratch "$work/scratch" --output "$out" || code=$?
if [ ! -f "$out/seal.json" ]; then
    echo "BLOCKED: no sealed result (worker exit $code)." >&2
    exit 2
fi
echo "== Compared with the published run (worker exit $code)"
python3 -B "$tools/compare_runs.py" --left-trust "$here/ledger/ledger.pub" \
    --verifier "$work/argus-verify" "$here/ledger/$published" "$out"
