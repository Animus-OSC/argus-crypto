"""Recounts the designs of note 000001 and looks up the parts that its first paragraph names."""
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


# A row of designs.md links the parts of a design. Rows with an arrow are variants of the row above.
heading, designs = "", {}
for line in open("designs.md", encoding="utf-8"):
    if line.startswith("## "):
        heading = line[3:].strip()
    row = re.match(r"\| \[([^\]]+)\]\([^)]*\)", line)
    if row and heading != "Names in code and Lean":
        designs[row[1]] = [target.split("#")[0] for target in re.findall(r"\]\(([^)\s]+)", line)]
check("designs", 35, len(designs), "counting the rows of designs.md")
lacking = {}
for part, folders in {"specification": ("specs",), "proof": ("proofs",), "Rust": ("code", "commonware"), "benchmark": ("benchmarks",)}.items():
    lacking[part] = sum(not any(t.split("/")[0] in folders and os.path.exists(t) for t in links) for links in designs.values())
check("parts", 0, sum(lacking.values()), "counting designs without a specification, a proof, Rust code or a benchmark page")
check("links", 0, sum(not os.path.exists(t) for links in designs.values() for t in links if "://" not in t), "following the links of these rows")
stored("check-full")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
