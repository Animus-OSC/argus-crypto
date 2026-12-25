"""Recounts the documents and the evidence of note 000014 from its files."""
import csv
import os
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


page = open("README.md", encoding="utf-8").read()
start = page.index("<!-- families -->")
listed = re.findall(r"\]\(lean/Standards/(\w+)\.lean\)", page[start:page.index("<!-- end -->", start)])
kinds = [sum(name.startswith(p) for name in listed) for p in (("Fips", "Sp"), "Rfc", ("Sec1", "X690"))]
check("documents", (88, 31, 55, 2), (len(set(listed)), *kinds), "counting the table of documents")
complete = [os.path.exists(f"lean/Standards/{name}.lean") and os.path.exists(f"lean/Standards/{name}/clauses.tsv") for name in listed]
check("clause-tables", 88, sum(complete), "counting documents with definitions and a clause table")


def rows(name):
    with open("results/" + name, encoding="utf-8", newline="") as f:
        return list(csv.DictReader((line for line in f if not line.startswith("#")), delimiter="\t"))


sentences = rows("sentences.tsv")
total = {k: sum(int(r[k]) for r in sentences) for k in ("sentences", "no condition", "enforced", "declared", "missing")}
check("sentences", (13629, 6049, 5208, 1971, 401), tuple(total.values()), "adding up results/sentences.tsv")
stored("check-full")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
