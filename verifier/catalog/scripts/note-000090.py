"""Recounts the shares of broken designs from the two tables of note 000090."""
import csv
import sys

FAILED = []


def check(name, claimed, found, how):
    """Compares a number of the note with what its files give."""
    same = claimed == found
    print(f"{'PASS' if same else 'FAIL'} recount/{name} 0")
    print(f"    the note says {claimed}; {how} gives {found}")
    if not same:
        FAILED.append(name)


def table(name):
    with open("code/" + name, encoding="utf-8", newline="") as f:
        return {row["id"]: row for row in csv.DictReader(f)}


outcome, answers = table("designs.csv"), table("grades.csv")
assert outcome.keys() == answers.keys()


def special(i):
    """The mean of the two grades, halves rounded up, is 4 or 5."""
    return int(answers[i]["STRUCT_1"]) + int(answers[i]["STRUCT_2"]) >= 7


def trapdoor(i):
    """One grader saw a hidden structure or a hint, and the other did not deny it."""
    a = answers[i]
    return any(sorted((a[q + "_1"], a[q + "_2"])) in (["y", "y"], ["u", "y"]) for q in ("PLANT", "HINT"))


def broken(ids):
    ids = list(ids)
    hit = sum(outcome[i]["outcome"] == "broken" for i in ids)
    return hit, len(ids), f"{100 * hit / len(ids):.0f}%"


competition = [i for i in outcome if outcome[i]["sample"] != "ePrint"]
proposals = [i for i in outcome if outcome[i]["sample"] == "ePrint"]
check("size", (125, 478), (len(competition), len(proposals)), "counting rows")
for name, ids, claim in (("competitions", competition, ("57%", "7%")), ("proposals", proposals, ("24%", "6%"))):
    s, g = broken(filter(special, ids)), broken(i for i in ids if not special(i))
    check(name, claim, (s[2], g[2]), f"{s[0]} of {s[1]} special and {g[0]} of {g[1]} generic designs broken, which")
s = broken(i for i in competition if special(i) or trapdoor(i))
g = broken(i for i in competition if not (special(i) or trapdoor(i)))
check("overruled", ("45%", "10%"), (s[2], g[2]), f"{s[0]} of {s[1]} and {g[0]} of {g[1]}, which")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
