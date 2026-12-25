"""Recounts the time ratios of note 000016 from its stored timings. Nothing is timed here."""
import csv
import glob
import math
import sys

FAILED = []


def check(name, claimed, found, how):
    """Compares a number of the note with what its files give."""
    same = claimed == found
    print(f"{'PASS' if same else 'FAIL'} recount/{name} 0")
    print(f"    the note says {claimed}; {how} gives {found}")
    if not same:
        FAILED.append(name)


time = {}
for name in sorted(glob.glob("bench/results/*.csv")):
    if not name.endswith("machines.csv"):
        with open(name, encoding="utf-8", newline="") as f:
            for r in csv.DictReader(f):
                time.setdefault((r["core"], r["backend"], r["curve"], r["form"]), {})[r["item"]] = float(r["cycles"])
check("cores", 14, len({key[0] for key in time}), "counting the cores in the tables")


def one(items, prefix):
    """The fastest program of a family that makes one point."""
    return min(v for k, v in items.items() if k.startswith(prefix) and not k.endswith("_x2"))


def share(values):
    """The range in percent, its lower end rounded and its upper end rounded up."""
    return round(100 * min(values)), math.ceil(100 * max(values))


points = [one(items, "derive_") / one(items, "sswu_hash") for key, items in time.items() if key[3] in ("projective", "affine")]
check("point", (50, 92), share(points), f"DERIVE over RFC 9380 in {len(points)} cases")
# A projective point is the faster result of RFC 9380, and so the harder comparison.
alone = [min(items.values()) / one(time[key[:3] + ("projective",)], "sswu_hash") for key, items in time.items() if key[3] == "x_only"]
check("abscissa", (7, 55), share(alone), f"the x-coordinate alone over RFC 9380 in {len(alone)} cases")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
