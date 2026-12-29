#!/usr/bin/env python3
"""Reconcile the fixed, signed 0.1.0 snapshot. Reads files only and uses no network."""

import argparse
from collections import Counter
import json
from pathlib import Path
import sys

from check_schemas import load
import verify_seal as seals

ROOT = Path(__file__).resolve().parents[2]
PINS = ROOT / "verifier/ledger/reference-v1.json"
REPORT = ROOT / "docs/REFERENCE-CATALOG.md"
PIN_DIGEST = "sha256:cdefa3a9a5b6035e571628ceb7b1091b930659b7bf34c3222150d56b72d308e7"
EXPECTED = {
    "profiles": 22, "notes": 21, "attempts": 22, "seals": 22, "artifacts": 464,
    "tree_references": 91, "unique_trees": 23, "quotes": 73, "limits": 1,
    "planned": 186, "reported": 181, "passed": 180, "failed": 1, "absent": 5,
    "common_stages": 110, "controls": 44, "receipts": 21, "headlines": 59,
    "quick_with_record": 17,
    "audit": {"PASS": 20, "FAIL": 1, "BLOCKED": 1},
    "support": {"check": 34, "record": 24, "unformalized": 1},
    "coverage": {"CHECKED": 31, "NOT_CHECKED": 27, "BEYOND_CHECKS": 1},
    "verdicts": {"INCOMPLETE": 15, "VERIFIED_WITH_EXEMPTIONS": 5,
                 "ENVIRONMENT_MISSING": 1, "FAILED": 1, "VERIFIED": 0, "OVERCLAIMED": 0},
}


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def pinned(path, digest):
    require(seals.digest(seals.read(str(path), 32 << 20)) == digest, f"wrong digest for {path}")


def inspect(root):
    pinned(PINS, PIN_DIGEST)
    ref = load(PINS)
    ledger = root / "ledger"
    catalog = root / "verifier/catalog"
    for name, digest in ref["files"].items():
        pinned(ledger / name, digest)
    key = seals.parse_key((ledger / "ledger.pub").read_bytes())
    require(seals.digest(key) == ref["signer"], "unexpected historical signer")
    view = load(ledger / "ledger.json")
    require(view["version"] == ref["renderer"] and view["tool"] == ref["producer"],
            "incompatible ledger version or producer")
    expected = {pin["bundle"] for pin in ref["profiles"].values()}
    bundles = ledger / "bundles"
    actual = {child.name for child in bundles.iterdir()}
    require(actual == expected, f"unexpected or missing bundles {sorted(expected ^ actual)}")
    values, audit, support, coverage = Counter(), Counter(), Counter(), Counter()
    verdicts = Counter(dict.fromkeys(EXPECTED["verdicts"], 0))
    attempts, notes, trees = set(), set(), set()
    rows, gaps = [], []
    for e in view["entries"]:
        profile = e["profile"]
        pin = ref["profiles"][profile]
        bundle = bundles / pin["bundle"]
        require(e["bundle"] == "bundles/" + bundle.name and e["seal_sha256"] == pin["seal_sha256"],
                f"wrong bundle binding for {profile}")
        pinned(bundle / "seal.json", pin["seal_sha256"])
        signed = seals.verify(str(bundle), key)
        subject = {"profile": profile, "run_id": e["run_id"], "repository": ref["repository"],
                   "commit": ref["commit"]}
        require(signed["subject"] == subject and signed["tool"] == ref["producer"]
                and signed["verdict"] == e["verdict"], f"invalid provenance for {profile}")
        values["seals"] += 1
        values["artifacts"] += len(signed["artifacts"])
        attempts.add(e["run_id"])
        notes.add(profile.split("/")[1])
        audit[e["audit"]] += 1
        verdicts[e["verdict"]] += 1
        pinned(bundle / "profile.json", pin["profile_sha256"])
        pinned(catalog / "profiles/crypto-notes" / (bundle.name + ".json"), pin["profile_sha256"])
        p = load(bundle / "profile.json")
        r = p["runner"]
        if r["script"]:
            pinned(catalog / "scripts" / r["script"], r["script_sha256"])
        folders = load(bundle / "source.json")["folders"]
        require({f["path"]: f["tree"] for f in folders} == p["trees"], f"source records differ for {profile}")
        trees.update(p["trees"].values())
        values["tree_references"] += len(folders)
        locations = []
        for claim in p["claims"]:
            for field, suffix, counter in (("quote", "", "quotes"), ("limit", "/limit", "limits")):
                point = claim.get(field)
                if point:
                    locations.append(dict(id=claim["id"] + suffix, file=point["file"],
                                          line=point["line"], found=True))
                    values[counter] += 1
        require(locations == load(bundle / "claims.json"), f"claim locations differ for {profile}")
        planned = {s["name"] for s in p["stages"]}
        reported = {s["name"] for s in e["checks"]}
        require(reported <= planned and len(reported) == len(e["checks"]), f"unexpected check in {profile}")
        values["planned"] += len(planned)
        values["reported"] += len(reported)
        values["absent"] += len(planned - reported)
        values["passed"] += sum(c["state"] == "PASS" for c in e["checks"])
        values["failed"] += sum(c["state"] == "FAIL" for c in e["checks"])
        values["common_stages"] += len(load(bundle / "plan.json")["stages"]) - len(planned)
        values["controls"] += len(list(bundle.glob("control-*.receipt-v1.json")))
        receipt = (bundle / "crypto-receipt.json").is_file()
        require(receipt == e["receipt"] == (bundle.name != "000013-quick"), f"wrong receipt state in {profile}")
        values["receipts"] += int(receipt)
        headlines = [c for c in e["claims"] if c["headline"]]
        for c in headlines:
            coverage[c["status"]] += 1
            support[c["support"]] += 1
            if c["status"] != "CHECKED":
                gaps.append((profile, c["id"], c["support"], c["status"], bundle.name))
        if r["level"] == "quick" and any(c["support"] == "record" for c in headlines):
            values["quick_with_record"] += 1
        rows.append((profile, pin, r, e["verdict"], len(headlines)))
    totals = dict(values, profiles=len(rows), notes=len(notes), attempts=len(attempts), unique_trees=len(trees),
                  headlines=sum(coverage.values()), audit=dict(audit), verdicts=dict(verdicts),
                  coverage=dict(coverage), support=dict(support))
    require(totals == EXPECTED, f"unexpected reference totals {totals}")
    return ref, totals, rows, gaps


def render(rows, gaps):
    text = [
        "# Archived profile compatibility", "",
        "Generated by [check_reference.py](../verifier/scripts/check_reference.py) from the "
        "[pinned catalog](../verifier/ledger/reference-v1.json). See [offline checks](OFFLINE-EVIDENCE.md).", "",
        "All 22 profiles are supported for reading the archived evidence. The current profile bytes "
        "match the archived SHA-256 digests. No profile has been retired or replaced. "
        "These 22 attempts cover 21 notes and 59 headlines. Execution eligibility requires separate "
        "host checks. Resource columns list profile declarations. An empty task limit means unspecified.", "",
        "| Profile and evidence | Revision SHA-256 | MiB | Tasks | Seconds | Declared tools | Headlines | Recorded verdict |",
        "|---|---|---:|---:|---:|---|---:|---|",
    ]
    for profile, pin, runner, verdict, count in rows:
        tools = ", ".join(runner["tools"]) or "—"
        text.append(f"| [{profile}](../ledger/bundles/{pin['bundle']}/) | `{pin['profile_sha256'][7:]}` "
                    f"| {runner['memory_mb']} | {runner.get('processes', '—')} | {runner['wall_seconds']} "
                    f"| {tools} | {count} | `{verdict}` |")
    text.extend([
        "", "## Headline coverage", "",
        "31 headlines were checked. The archived maps associate 34 headlines with checks. The remaining "
        "three mapped observations were absent in 000013. All 17 quick profiles have at least one "
        "headline based on a record. The two procedures for 000007 count separately.", "",
        "Catalog maintainers own the following 28 open limitations. Each link opens the signed assessment "
        "with its recorded explanation. Further changes require a reviewed map revision or distinct evidence. "
        "The original denominator remains fixed.", "",
        "| Profile | Claim and evidence | State | Remaining limitation |", "|---|---|---|---|",
    ])
    reasons = {"check": "No observation on the constrained host", "record": "Stored record only",
               "unformalized": "Outside the procedure as disclosed"}
    for profile, claim, source, status, bundle in gaps:
        text.append(f"| {profile} | [{claim}](../ledger/bundles/{bundle}/assessment.json) "
                    f"| `{status}` | {reasons[source]} |")
    return "\n".join(text) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--markdown", action="store_true", help="print the reference table instead of checking it")
    args = parser.parse_args()
    try:
        ref, totals, rows, gaps = inspect(ROOT)
        rendered = render(rows, gaps)
        if args.markdown:
            sys.stdout.buffer.write(rendered.encode("utf-8"))
            return 0
        require(REPORT.read_bytes() == rendered.encode("utf-8"), f"stale reference report {REPORT}")
    except (OSError, KeyError, ValueError, seals.Refused, RecursionError) as error:
        print(json.dumps({"status": "FAIL", "reason": str(error)}), file=sys.stderr if args.markdown else sys.stdout)
        return 1
    print(json.dumps({"status": "PASS", "reference": ref["snapshot"], "producer": ref["producer"],
                      "files": ref["files"], "totals": totals}, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())
