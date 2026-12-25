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
read -r memory published < <(python3 -c '
import json, pathlib, sys
here, program, name = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2]), sys.argv[3]
memory = [p["runner"]["memory_mb"] for p in map(json.loads, (f.read_text() for f in (program / "verifier/catalog/profiles").rglob("*.json"))) if p["id"] == name]
print(memory[0], *[e["bundle"] for e in json.loads((here / "ledger/ledger.json").read_text())["entries"] if e["profile"] == name])' "$here" "$program" "$id") || true
out=$work/runs/$(echo "${id#crypto-notes/}" | tr / -)-$(date -u +%Y%m%dT%H%M%SZ)
limit=(systemd-run --user --scope --quiet -p "MemoryMax=$((memory + 900))M" -p MemorySwapMax=0 -p TasksMax=16384 -p OOMPolicy=continue)
"${limit[@]}" true 2> /dev/null || { limit=(); echo "There is no memory limit, since systemd-run --user does not work here."; }
code=0
"${limit[@]}" "$work/argus-verify" run --profile "$id" --repository "$work/crypto-notes" --root "${ARGUS_ROOT:-/}" --tools "$work/tools" --scratch "$work/scratch" --output "$out" || code=$?
[ -f "$out/seal.json" ] || exit $code
echo "== Compared with the published run"
if [ -n "${published:-}" ]; then
	python3 -B "$tools/compare_runs.py" "$here/ledger/$published" "$out"
else
	echo "The ledger has no run of this profile."
fi
