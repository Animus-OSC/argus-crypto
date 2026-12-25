"""Recounts formulas, theorems and speedups of note 000002 from its files. Nothing is timed here."""
import csv
import glob
import json
import os
import re
import sys

FAILED = []


def check(name, claimed, found, how):
    """Compares a number of the note with what its files give."""
    same = claimed == found
    print(f"{'PASS' if same else 'FAIL'} recount/{name} 0")
    print(f"    the note says {claimed}; {how} gives {found}")
    if not same:
        FAILED.append(name)


files = {os.path.basename(p)[: -len(".formula")] for p in glob.glob("formulas/catalogue/**/*.formula", recursive=True)}
with open("formulas/catalogue.json", encoding="utf-8") as f:
    listed = {f["id"] for f in json.load(f)["formulas"]}
check("formulas", (659, True), (len(files), files == listed), "counting the files and comparing them with the catalogue")
# The theorem "correct" of a formula speaks about points of Mathlib's curve, "Pt a b", or only about field elements.
statements = []
for path in glob.glob("proofs/NistP/Formulas/**/*.lean", recursive=True):
    text = open(path, encoding="utf-8").read()
    statements += [m[0] for m in re.finditer(r"^theorem correct\b.*?:= ", text, re.M | re.S)]
check("statements", (659, 5), (len(statements), sum("Pt " not in s for s in statements)), "counting the theorems and those without a point")


def table(name):
    with open(name, encoding="utf-8", newline="") as f:
        return list(csv.DictReader(f))


def span(values):
    return f"{min(values):.1f} to {max(values):.1f}"


cycles = {(r["machine"], r["library"], r["curve"]): float(r["warm"]) for r in table("bench/results/headline.csv")
          if r["op"] == "ecdh" and r["batch"] == "1" and not r["variant"] and r["warm"]}
recent = ("sapphire-rapids", "emerald-rapids", "granite-rapids", "zen-4", "zen-5")
ratios = [cycles[m, "aws-lc", c] / cycles[m, "small", c] for m in recent for c in ("P-384", "P-521")]
check("aws-lc", "3.4 to 5.3", span(ratios), f"{len(ratios)} stored ratios of ECDH on five cores")
time = {(r["machine"], r["library"], r["curve"], r["op"]): float(r["us"]) for r in table("bench/results/verified-garbage-cores.csv") if r["scenario"] == "warm"}
other = "verified-garbage-f1d1d33"
pairs = [k for k in time if k[1] == other and k[3] in ("keygen", "ecdh", "sign", "verify")]
ratios = [time[k] / time[k[0], "small", k[2], k[3]] for k in pairs]
check("verified-garbage", (12, "1.3 to 3.7"), (len({k[0] for k in pairs}), span(ratios)), f"{len(ratios)} stored ratios of four operations")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
