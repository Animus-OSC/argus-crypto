"""Tells which stored runs of a note's check.sh belong to the published files."""
import os
import re
import subprocess
import sys

FAILED = []


def stored(*stale):
    """Asks the harness's own record.py which stored runs of check.sh were made from the published files."""
    said = subprocess.run(["python3", "../../tools/check/record.py", "check"], capture_output=True, text=True).stdout
    state = dict(re.findall(r"^results/(check-\w+)\.txt (holds|was made from other files)", said, re.M))
    same = bool(state) and {name for name, s in state.items() if s != "holds"} == set(stale)
    print(f"{'PASS' if same else 'FAIL'} recount/stored-records 0")
    print("    record.py says: " + "; ".join(f"{name} {s}" for name, s in sorted(state.items())))
    if not same:
        FAILED.append("stored-records")


# What this script gave when the profiles were reviewed.
stored(*{
    "000005": ("check-full", "check-one"),
    "000006": ("check-full",),
    "000007": ("check-full", "check-one"),
    "000008": ("check-full",),
    "000009": (),
    "000010": (),
    "000012": ("check-full", "check-timing"),
    "000222": (),
}[os.path.basename(os.getcwd())[:6]])

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
