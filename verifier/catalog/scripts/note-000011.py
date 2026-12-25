"""Measures the SHRINCS signatures among the test vectors of note 000011."""
import csv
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


csv.field_size_limit(1 << 26)
with open("scripts/vectors/verify.csv", encoding="ascii", newline="") as f:
    vectors = list(csv.DictReader(f))
with open("scripts/vectors/verify_long.csv", encoding="ascii", newline="") as f:
    long = list(csv.DictReader(f))
check("vectors", (156, 10), (len(vectors), len(long)), "counting the vectors in both files")
valid = [len(bytes.fromhex(r["signature"])) for r in vectors if r["result"] == "TRUE"]
check("stateless", 5777, max(valid), f"the longest of {len(valid)} valid signatures, in bytes,")
check("stateful", "a tenth", "a tenth" if round(10 * min(valid) / max(valid)) == 1 else "another share", f"the shortest valid signature, {min(valid)} bytes,")
stored("check-full", "check-one", "check-quick")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
