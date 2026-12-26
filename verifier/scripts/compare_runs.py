#!/usr/bin/env python3
"""Compare signed observations offline. Never start an embedded program."""
import argparse
import collections
import json
from pathlib import Path
import subprocess
import sys

import verify_seal as seal

VERSION = "argus.comparison/v1"
POLICY = "argus.normalized-observations/v1"


def encoded(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False)


def unique(pairs):
    if len(dict(pairs)) != len(pairs):
        raise ValueError("duplicate JSON key")
    return dict(pairs)


def normalized(a):
    """Preserve multiplicity. Timings and raw harness output remain in the inputs."""
    observations = {
        name: a[name] for name in
        ("claims", "exemptions", "unexplained", "missing", "theorems", "reasons")
    }
    observations["checks"] = [
        {k: c[k] for k in ("name", "state", "ignored", "needs")} for c in a["checks"]
    ]
    for name in ("audit", "problem", "verdict"):
        observations[name] = [a[name]]
    return {name: collections.Counter(map(encoded, values))
            for name, values in observations.items()}


def inspect(directory, trust, verifier):
    folder = Path(directory).absolute()
    key = seal.parse_key(seal.read(trust, 4096)) if trust else None
    before = seal.read(folder / "seal.json", 256 << 10)
    statement = seal.verify(folder, key)
    level = "signature-and-inventory"
    if verifier:
        args = [verifier, "verify-seal", "--bundle", str(folder)]
        args.extend(["--trust", trust] if trust else ["--integrity-only"])
        result = subprocess.run(args, timeout=60, stdout=subprocess.DEVNULL,
                                stderr=subprocess.PIPE, check=False)
        if result.returncode:
            raise ValueError("evidence verification failed: " +
                             result.stderr[:320].decode(errors="replace"))
        level = "signature-inventory-and-derivation"
    if before != seal.read(folder / "seal.json", 256 << 10):
        raise ValueError("the seal changed during verification")
    inventory = {a["path"]: a["sha256"] for a in statement["artifacts"]}

    def document(name):
        raw = seal.read(folder / name, seal.MAX_FILE)
        if seal.digest(raw) != inventory.get(name):
            raise ValueError("changed or unsealed " + name)
        doc = json.loads(raw.decode("utf-8"), object_pairs_hook=unique)
        if type(doc) is not dict:
            raise ValueError("expected an object in " + name)
        encoded(doc)
        return doc

    a = document("assessment.json")
    subject = statement["subject"]
    plan = document("plan.json")
    profile = document("profile.json")
    env = document("environment.json")
    runner = profile["runner"]
    if (any(a[k] != subject[k] for k in ("profile", "run_id", "commit"))
            or a["verdict"] != statement["verdict"]
            or profile["id"] != a["profile"] or profile["commit"] != a["commit"]
            or profile["repository"] != subject["repository"]
            or plan.pop("run_id") != a["run_id"]
            or plan["source"] != {"repository": subject["repository"], "sha": a["commit"]}
            or runner["script_sha256"] != inventory.get("script.txt", "")):
        raise ValueError("inconsistent subject, script or plan")
    compatible = (a["version"] == "argus.crypto-assessment/v1"
                  and plan["version"] == "argus.audit-plan/v1"
                  and profile["version"] == "argus.crypto-profile/v1")
    for field in ("claims", "checks", "missing", "exemptions", "unexplained", "theorems", "reasons"):
        if not isinstance(a[field], list):
            raise ValueError("invalid assessment field " + field)
    procedure = {"repository": subject["repository"], "commit": a["commit"],
                 "profile": a["profile"], "profile_digest": inventory["profile.json"],
                 "script": inventory.get("script.txt"), "runner": runner["kind"],
                 "level": runner["level"], "plan": seal.digest(encoded(plan).encode()),
                 "assessment_version": a["version"]}
    ident = {"path": directory, "seal": seal.digest(before), "subject": subject,
             "signer": json.loads(before)["signature"]["key_id"],
             "trust": "explicit-key" if trust else "integrity-only",
             "verification": level, "producer": statement["tool"], "verdict": a["verdict"],
             "procedure": procedure, "seconds": a["seconds"], "environment": env}
    return ident, normalized(a) if compatible else None


def compare(left, right):
    a, x = left
    b, y = right
    changes = [{"field": k, "left": v, "right": b["procedure"][k]}
               for k, v in a["procedure"].items() if b["procedure"][k] != v]
    if x is None or y is None:
        changes.append({"field": "unsupported comparison policy for input version"})
    if changes:
        return "NOT_COMPARABLE", changes
    for field in sorted(x):
        for value in sorted(set(x[field]) | set(y[field])):
            counts = x[field][value], y[field][value]
            if counts[0] != counts[1]:
                changes.append({"field": field, "observation": json.loads(value),
                                "left_count": counts[0], "right_count": counts[1]})
    return ("DIFFERENT" if changes else "AGREE"), changes


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument("left")
    parser.add_argument("right")
    parser.add_argument("--left-trust", metavar="KEY")
    parser.add_argument("--right-trust", metavar="KEY")
    parser.add_argument("--verifier", help="trusted local argus-verify for evidence derivation")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args(argv)
    report = {"version": VERSION, "policy": POLICY, "inputs": {}, "differences": [],
              "status": "INVALID", "independence": "not-established",
              "new_executions": 0, "human_review": "not-assessed"}
    pairs = []
    for name in ("left", "right"):
        try:
            pair = inspect(getattr(args, name), getattr(args, name + "_trust"), args.verifier)
            pairs.append(pair)
            report["inputs"][name] = pair[0]
        except (OSError, ValueError, TypeError, KeyError, RecursionError, seal.Refused,
                subprocess.TimeoutExpired) as exc:
            report["inputs"][name] = {"error": str(exc)}
    if len(pairs) == 2:
        report["same_seal"] = pairs[0][0]["seal"] == pairs[1][0]["seal"]
        report["status"], report["differences"] = compare(*pairs)
    status = report["status"]
    code = {"AGREE": 0, "DIFFERENT": 1, "NOT_COMPARABLE": 2, "INVALID": 2}[status]
    report["exit_code"] = code
    if args.json:
        print(encoded(report))
    else:
        for name, entry in report["inputs"].items():
            print(name, encoded({k: v for k, v in entry.items() if k != "environment"}))
        for change in report["differences"]:
            print(encoded(change))
        print(status, "· zero new executions · independent reproduction not established")
    return code


if __name__ == "__main__":
    sys.exit(main())
