"""Recounts the tests of note 000015 from its stored records. No processor is tested here."""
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


sections = re.split(r"^== ", open("results/processors.txt", encoding="utf-8").read(), flags=re.M)[1:]
compared = re.compile(r"^(forms that the notes use|listed and generated forms|SVE[^:]*): (\d+) forms, .*?(\d+) without a meaning.*?(\d+) differ$", re.M)
chips, forms, differing = {"x86": 0, "arm": 0}, {"x86": [], "arm": []}, 0
for s in sections:
    found = [(int(m[2]) - int(m[3]), int(m[4])) for m in compared.finditer(s)]
    if found:
        kind = "arm" if re.match(r"AArch64|Neoverse", s) else "x86"
        chips[kind] += 1
        forms[kind].append(sum(count for count, _ in found))
        differing += sum(d for _, d in found)
check("processors", (8, 4), (chips["x86"], chips["arm"]), "counting the records")
check("differences", 0, differing, "adding up the compared forms that differ")
most = {kind: max(counts) for kind, counts in forms.items()}
check("x86-forms", 41800, round(most["x86"], -2), f"the greatest number of forms with a meaning on one processor, {most['x86']}, rounded, which")
check("arm-forms", 5650, 10 * round(most["arm"] / 10), f"the greatest number of forms with a meaning on one processor, {most['arm']}, rounded, which")


def lines(name):
    return open("test/a64/" + name, encoding="utf-8").read().splitlines()


# test/run.sh makes four lists for AArch64. A generator adds to one of them, so the other three are compared with the record.
used, hand = lines("used.txt"), lines("hand.txt")
scalable = [line for line in used if re.search(r" [{]?[zp][0-9]", line)]
vectors = [line for line in hand if re.search(r" [vqd][0-9]", line)]
every = used + hand + lines("sve.txt") + vectors + lines("any.txt")
lists = (len(used) - len(scalable), len(lines("sve.txt")) + len(vectors), len(scalable) + len(lines("any.txt")))
record = next(s for s in sections if s.startswith("Neoverse V2"))
claimed = tuple(int(n) for n in re.findall(r"^(?:forms that the notes use|SVE[^:]*): (\d+) forms", record, re.M))
check("arm-lists", claimed, lists, f"counting its lists, where {len(every) - len(set(every))} of {len(every)} lines repeat another one,")

header, listed = open("results/mutants.txt", encoding="utf-8").read().split("\n\n", 2)[0::2]
faults = re.findall(r"^([a-z]+)(?: \(V[12]\))?: \w+ ", listed, re.M)
check("mutants", (360, 360), (len(faults), faults.count("seen")), "counting the wrong definitions and those that a test caught")
arm = open("results/sail-report-arm.txt", encoding="utf-8").read()
check("arm-patterns", 322, int(re.search(r"^(\d+)$", arm, re.M)[1]), "the stored report of the proof against Sail")

print("FAIL" if FAILED else "PASS")
sys.exit(1 if FAILED else 0)
