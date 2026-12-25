"""Recounts the speedups of note 000003 from its stored timings. Nothing is timed here."""
import csv
import re
import subprocess
import sys
from statistics import median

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


with open("bench/results/speed.tsv", encoding="utf-8", newline="") as f:
    rows = list(csv.DictReader(f, delimiter="\t"))
columns = list(rows[0])
libraries = columns[columns.index("IDLE") + 1:]
check("cores", 10, len({r["cpu"] for r in rows}), "counting the cores in the table")
check("libraries", 25, len(libraries), "counting the libraries in the table")


def ratio(r):
    """The fastest other library's time over this one's, from the ratios of all libraries."""
    best = min(float(r[c]) for c in libraries if r[c])
    assert abs(best - float(r["its ratio"])) < 0.002, r
    return best


# "keygen and decaps" repeats two operations of the same rows.
single = [r for r in rows if r["operation"] != "keygen and decaps"]
warm = [r for r in single if r["state"] == "warm"]
encoded = [r for r in warm if "precomputed" not in r["operation"] and "parsed" not in r["operation"]]
check("encoded", "1.5", f"{median(map(ratio, encoded)):.1f}", f"the median over {len(encoded)} rows with encoded keys")
for name, family, claim in (("precomputed-mlkem", "ML-KEM", "2.4"), ("precomputed-mldsa", "ML-DSA", "2.3")):
    some = [r for r in warm if r["algorithm"].startswith(family) and "precomputed" in r["operation"]]
    check(name, claim, f"{median(map(ratio, some)):.1f}", f"the median over {len(some)} rows with precomputed keys")
cold = [r for r in single if r["state"] in ("from memory", "after a pause") and "parsed" not in r["operation"]]
check("slower", (8, 600), (sum(ratio(r) < 1 for r in cold), len(cold)), "counting the rows of the two cold states in which another library is faster")
stored("check-full")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
