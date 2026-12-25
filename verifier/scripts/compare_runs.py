#!/usr/bin/env python3
"""Says where two sealed runs of one profile agree and where they do not.

    python3 compare_runs.py PUBLISHED_BUNDLE YOUR_BUNDLE

It compares what a repetition has to reproduce: the commit, the verdict, the end
of every check, the result for every claim and the exemptions. Times, machines
and digests of output differ from run to run. Exit code 0 means agreement. Check
the seals first, with verify_seal.py or argus-verify verify-seal.
"""
import json
from pathlib import Path
import sys


def load(folder):
    a = json.loads((Path(folder) / "assessment.json").read_text(encoding="utf-8"))
    return a, {
        "profile": {"id": a["profile"]}, "commit": {"id": a["commit"]}, "verdict": {"is": a["verdict"]},
        "check": {c["name"]: c["state"] for c in a["checks"]}, "claim": {c["id"]: c["status"] for c in a["claims"]},
        "exemption": {"%s in %s" % (e["kind"], e["where"] or "the profile"): e["count"] for e in a["exemptions"]},
        "missing": {m["what"]: m["detail"] for m in a["missing"]},
    }


def main():
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    (old, a), (new, b) = load(sys.argv[1]), load(sys.argv[2])
    print("published: %-26s %8.1f s on %s\nyours:     %-26s %8.1f s on %s" % (old["verdict"], old["seconds"], old["processor"], new["verdict"], new["seconds"], new["processor"]))
    different = 0
    for what in a:
        for name in sorted(a[what].keys() | b[what].keys()):
            x, y = a[what].get(name, "absent"), b[what].get(name, "absent")
            if x != y:
                different += 1
                print("DIFFERENT %s %s: published %s, yours %s" % (what, name, x, y))
    print("The runs agree." if not different else "%d differences. A different machine can explain them. If yours should be known, open an issue with your bundle." % different)
    return 1 if different else 0


if __name__ == "__main__":
    sys.exit(main())
