"""Recounts the encapsulation times of note 000004 from its raw records. Nothing is timed here."""
import re
import subprocess
import sys

FAILED = []


def check(name, claimed, found, how):
    """Compares a number of the note with what its files give."""
    same = claimed == found
    print(f"{'PASS' if same else 'FAIL'} recount/{name} 0")
    print(f"    the note says {claimed}; {how} gives {found}")
    if not same:
        FAILED.append(name)


def stored(*stale):
    """Asks the harness's own record.py which stored runs of check.sh were made from the published files."""
    said = subprocess.run(["python3", "../../tools/check/record.py", "check"], capture_output=True, text=True).stdout
    state = dict(re.findall(r"^results/(check-\w+)\.txt (holds|was made from other files)", said, re.M))
    same = bool(state) and {name for name, s in state.items() if s != "holds"} == set(stale)
    print(f"{'PASS' if same else 'FAIL'} recount/stored-records 0")
    print("    record.py says: " + "; ".join(f"{name} {s}" for name, s in sorted(state.items())))
    if not same:
        FAILED.append("stored-records")


least = {}
for line in open("bench/raw/zen5.txt", encoding="utf-8"):
    row = re.match(r"solo (\S+) FrodoKEM-976-AES import\+encaps us (\S+) ", line)
    if row:
        library = row[1].split("-")[0]
        least[library] = min(float(row[2]), least.get(library, float("inf")))
check("encapsulation", 108, round(least["ours"]), f"the least stored time on Zen 5 in microseconds, {least['ours']}, rounded, which")
check("liboqs", 445, round(least["oqs"]), f"the least stored time of liboqs, {least['oqs']}, rounded, which")
stored("check-full", "check-one", "check-quick")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
