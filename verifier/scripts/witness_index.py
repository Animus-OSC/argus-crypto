#!/usr/bin/env python3
"""Screen local witness submissions. Never execute a submitted file or grant trust to an upload."""
import argparse
from collections import Counter
import json
from pathlib import Path
import re
import subprocess
import sys

import compare_runs
from check_reference import ROOT, inspect, require
from check_schemas import unique
import verify_seal as seal

SUBMISSION = {"version", "reference_snapshot", "reference_run", "seal", "signer",
              "relationship", "method", "environment_sha256", "publication_consent"}
REVIEW = {"version", "submission_sha256", "reviewer", "operator", "decision_url",
          "bundle_url", "relationship_verified", "identity_verified", "separate_machine",
          "provenance_verified", "privacy_reviewed", "consent_verified", "comparison", "policy"}
PUBLIC = r"https://github\.com/Animus-OSC/argus-crypto/"
HANDLE = r"[a-z0-9][a-z0-9-]{0,38}"


def read_record(path, expected):
    raw = seal.read(str(path), 16 << 10)
    record = json.loads(raw.decode("utf-8"), object_pairs_hook=unique)
    require(type(record) is dict and set(record) == expected, f"unexpected fields in {path.name}")
    return record, seal.digest(raw)


def review(path, item):
    doc, _ = read_record(path, REVIEW)
    require(doc["version"] == "argus.witness-review/v1" and
            doc["submission_sha256"] == item["submission_sha256"], "review binds different metadata")
    for field in ("relationship_verified", "identity_verified", "separate_machine",
                  "provenance_verified", "privacy_reviewed", "consent_verified"):
        require(doc[field] is True, "missing review check " + field)
    for name in ("operator", "reviewer"):
        require(re.fullmatch(HANDLE, doc[name]), "invalid public alias")
    require(doc["reviewer"] != doc["operator"], "a contributor cannot approve their own submission")
    require(re.fullmatch(PUBLIC + r"issues/[1-9][0-9]*#issuecomment-[1-9][0-9]*", doc["decision_url"]),
            "expected a public decision and rationale link")
    require(re.fullmatch(PUBLIC + r"tree/[a-f0-9]{40}/witnesses/[a-z0-9-]+/[a-z0-9-]+", doc["bundle_url"]),
            "expected a pinned public evidence link")
    require(doc["policy"] == item["policy"] and doc["comparison"] == item["comparison"],
            "reviewed comparison differs from the current result")
    return {key: doc[key] for key in ("reviewer", "operator", "decision_url", "bundle_url")}


def screen(folder, references, original, verifier, reviews):
    """Caller owns the trusted tools and review directory. Treat the inbox as inert regular files."""
    require(not folder.is_symlink() and folder.is_dir(), "expected a plain submission folder")
    folder = folder.resolve()
    require(not verifier.is_relative_to(folder), "verifier cannot come from a submission")
    if reviews is not None:
        require(not reviews.is_relative_to(folder) and not folder.is_relative_to(reviews),
                "store trusted reviews separately from submissions")
    bundle = folder / "bundle"
    require(not bundle.is_symlink() and bundle.is_dir(), "expected a plain bundle folder")
    require({f.name for f in folder.iterdir()} == {"submission.json", "witness.pub", "bundle"},
            "unexpected submission inventory")
    size = 0
    for i, path in enumerate(bundle.iterdir(), 1):
        require(i <= seal.MAX_FILES + 1 and not path.is_symlink() and path.is_file(),
                "expected a bounded flat inventory of regular files")
        size += path.stat().st_size
        require(size <= seal.MAX_TOTAL + (256 << 10), "witness exceeds intake limits")
    doc, identity = read_record(folder / "submission.json", SUBMISSION)
    require(doc["version"] == "argus.witness-submission/v1", "unknown submission format")
    require(doc["publication_consent"] is True, "explicit permission to publish is required")
    require(doc["reference_snapshot"] == references["snapshot"] and doc["reference_run"] in original,
            "unknown reference snapshot or run")
    require(doc["method"] in ("prepared-offline", "isolated-worker"), "unsupported method")
    require(doc["relationship"] in ("independent", "affiliated", "same-operator", "synthetic"),
            "unknown relationship")
    entry = original[doc["reference_run"]]
    left = compare_runs.inspect(str(ROOT / "ledger" / entry["bundle"]),
                                str(ROOT / "ledger/ledger.pub"), str(verifier))
    right = compare_runs.inspect(str(bundle), str(folder / "witness.pub"), str(verifier))
    a, b = left[0], right[0]
    for pair in (a, b):
        require(pair["verification"] == "signature-inventory-and-derivation"
                and pair["trust"] == "explicit-key", "full evidence verification required")
    require(a["seal"] == entry["seal_sha256"] and b["seal"] == doc["seal"]
            and b["signer"] == doc["signer"], "wrong seal or signing key")
    require(doc["environment_sha256"] == seal.digest(seal.read(str(bundle / "environment.json"), seal.MAX_FILE)),
            "metadata does not bind the signed environment and tool versions")
    comparison, _ = compare_runs.compare(left, right)
    item = dict(submission_sha256=identity, comparison=comparison, policy=compare_runs.POLICY,
                status="NEEDS_REVIEW")
    run = b["subject"]["run_id"]
    require(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,127}", run), "unsupported witness run ID")

    if comparison not in ("AGREE", "DIFFERENT"):
        item["status"] = "NOT_COMPARABLE"
    elif (doc["relationship"] != "independent" or a["signer"] == b["signer"]
          or run in original or a["seal"] == b["seal"]):
        item["status"] = "EXCLUDED"
    elif reviews is not None:
        decision = reviews / (identity.removeprefix("sha256:") + ".json")
        if decision.exists() or decision.is_symlink():
            item.update(review(decision, item))
            item.update(status="REVIEWED", run=run, reference_run=doc["reference_run"],
                        reference_seal=a["seal"], reference_verdict=a["verdict"], seal=b["seal"],
                        verdict=b["verdict"], signer=b["signer"])
    return item


def summarize(items):
    """Count unique evidence once. Refuse ambiguous identity instead of picking a winner."""
    accepted, keys, runs = {}, {}, {}
    states = Counter()
    for item in items:
        states[item["status"]] += 1
        if item["status"] != "REVIEWED":
            continue
        signer, digest, run = item["signer"], item["seal"], item["run"]
        require(keys.setdefault(signer, item["operator"]) == item["operator"],
                "conflicting operator attribution for a signing key")
        require(runs.setdefault(run, digest) == digest, "conflicting seals for one run")
        require(accepted.setdefault(digest, item) == item, "conflicting reviews for one seal")
    rows = [accepted[key] for key in sorted(accepted)]
    operators = Counter(row["operator"] for row in rows)
    return dict(version="argus.witness-index/v1", submissions_by_status=dict(states),
                duplicate_submissions=states["REVIEWED"] - len(rows), distinct_operators=len(operators),
                runs_per_operator=dict(operators), reviewed_runs=len(rows),
                open_disagreements=sum(row["comparison"] == "DIFFERENT" for row in rows),
                entries=rows)


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument("--verifier", required=True, type=Path, help="trusted installed argus-verify binary")
    parser.add_argument("--reviews", type=Path, help="separate operator-controlled approvals directory")
    parser.add_argument("submissions", type=Path, nargs="+")
    args = parser.parse_args()
    try:
        require(hasattr(compare_runs, "inspect") and hasattr(compare_runs, "POLICY"),
                "a compatible offline comparison tool is required")
        verifier = args.verifier.resolve(strict=True)
        reviews = args.reviews.resolve(strict=True) if args.reviews else None
        if reviews is not None:
            require(reviews.is_dir(), "missing trusted reviews directory")
        for folder in args.submissions:
            require(not verifier.is_relative_to(folder.resolve()), "verifier inside a submission")
        pins, _, _, _ = inspect(ROOT)
        original = json.loads((ROOT / "ledger/ledger.json").read_bytes())["entries"]
        runs = {entry["run_id"]: entry for entry in original}
        items = [screen(folder, pins, runs, verifier, reviews) for folder in args.submissions]
        report = summarize(items)
    except (OSError, TypeError, ValueError, KeyError, RecursionError, seal.Refused,
            subprocess.TimeoutExpired) as error:
        print(json.dumps({"status": "REFUSED", "reason": str(error)}), file=sys.stderr)
        return 2
    for item in items:
        print(json.dumps({k: item[k] for k in ("submission_sha256", "status", "comparison", "policy")}),
              file=sys.stderr)
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
