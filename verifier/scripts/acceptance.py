#!/usr/bin/env python3
"""Create and reconcile an offline release evidence index. No publication."""
import argparse
import datetime
import graphlib
import hashlib
import json
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
VERSION = "argus.acceptance/v1"
ROLES = ("Reader", "Researcher", "Contributor", "Maintainer", "Integrator", "Operator")
PENDING_PUBLICATION = {"ACC-07", "DIST-01e", "ACC-08"}
FIELDS = ("environment", "observed", "owner", "reviewer", "date", "evidence", "evidence_sha256")
NAME = r"[A-Za-z0-9][A-Za-z0-9_.+-]*"


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def unique(pairs):
    require(len(dict(pairs)) == len(pairs), "duplicate JSON field or task ID")
    return dict(pairs)


def read(path):
    require(not path.is_symlink() and path.is_file() and path.stat().st_size <= 8 << 20,
            f"missing, linked or oversized document {path}")
    return path.read_bytes()


def document(raw):
    data = json.loads(raw.decode(), object_pairs_hook=unique)
    require(type(data) is dict, "expected a JSON object")
    return data


def contract():
    spec = (ROOT / "README.md").read_text(encoding="utf-8").split(
        "\n## Public release requirements\n", 1)[1].split("\n---\n", 1)[0]
    ids = re.findall(r"^(?:- \*\*|\*\*|\| )([A-Z]+-\d\d) ", spec, re.M)
    require(len(set(ids)) == len(ids) == 92, "unexpected requirement inventory")
    roles = re.findall(r"^\| (\w+) \| (.*) \|$", spec.split("### Acceptance record\n")[1], re.M)
    roles = [(role, text) for role, text in roles if role != "User"]
    require(tuple(role for role, _ in roles) == ROLES, "unexpected demonstration inventory")
    demos = {f"ACC-{i:02d}": f"{role} — {text}" for i, (role, text) in enumerate(roles, 1)}
    groups = {k: [] for k in ids}
    tasks = {}
    graph = {}
    for path in sorted((ROOT / "docs/agent-tasks").glob("*.md")):
        for part in path.read_text(encoding="utf-8").split("\n## ")[1:]:
            key = part.splitlines()[0]
            require(re.fullmatch(r"[A-Z]+-\d\d[a-z]?", key) and key not in tasks,
                    f"duplicate or invalid task {key}")
            parent = re.sub("[a-z]$", "", key)
            if parent in groups:
                groups[parent].append(key)
            else:
                require(re.fullmatch("ACC-0[0-8]", key), f"unknown requirement {key}")
            title = re.search(r"^\*\*(.+?)\*\*$", part, re.M)
            link = re.search(r"^\*\*Requires\*\* (.+)$", part, re.M)
            require(title and link, f"invalid task card {key}")
            graph[key] = re.findall(r"\[([A-Z]+-\d\d[a-z]?)\]", link[1])
            tasks[key] = {"expected": title[1], "requires": graph[key], "status": "NOT_RUN",
                          **dict.fromkeys(FIELDS, "")}
    order = list(graphlib.TopologicalSorter(graph).static_order())
    require(len(tasks) == 163 and set(order) == set(tasks) and all(groups.values())
            and set(demos) <= set(tasks), "incomplete task graph")
    return groups, demos, tasks


def template(commit, manifest):
    require(re.fullmatch("[0-9a-f]{40}", commit), "expected a full lowercase Git commit SHA")
    raw = read(manifest)
    files = {}
    for line in raw.decode().splitlines():
        m = re.fullmatch(r"([0-9a-f]{64})  (" + NAME + ")", line)
        require(m and m[2] not in files, "malformed or duplicate checksum entry")
        path = manifest.parent / m[2]
        require(path.is_file() and not path.is_symlink() and not path.samefile(manifest),
                f"missing or invalid release file {m[2]}")
        digest = hashlib.sha256()
        with path.open("rb") as stream:
            for block in iter(lambda: stream.read(1 << 20), b""):
                digest.update(block)
        require(digest.hexdigest() == m[1], f"changed release file {m[2]}")
        files[m[2]] = m[1]
    require(files, "empty manifest")
    groups, demos, tasks = contract()
    return {"version": VERSION, "commit": commit, "manifest_sha256": hashlib.sha256(raw).hexdigest(),
            "archives": files, "requirements": groups, "demonstrations": demos, "tasks": tasks}


def validate(index, expected, directory):
    require(index.keys() == expected.keys(), "unexpected index structure")
    for key in expected.keys() - {"tasks"}:
        require(index[key] == expected[key], f"stale or changed {key}")
    tasks = index["tasks"]
    require(type(tasks) is dict and tasks.keys() == expected["tasks"].keys(), "wrong task inventory")
    proofs = {}
    for key, ref in expected["tasks"].items():
        row = tasks[key]
        require(type(row) is dict and row.keys() == ref.keys() and row["expected"] == ref["expected"]
                and row["requires"] == ref["requires"], f"{key} changed task definition")
        require(row["status"] in ("NOT_RUN", "BLOCKED", "FAIL", "PASS"), f"{key} invalid status")
        require(all(type(row[k]) is str for k in FIELDS), f"{key} invalid field")
        if row["status"] == "NOT_RUN":
            require(row == ref, f"{key} stale evidence in untested task")
            continue
        require(all(row[k].strip() for k in FIELDS), f"{key} missing review or evidence")
        require(row["owner"].strip().casefold() != row["reviewer"].strip().casefold(),
                f"{key} needs an independent reviewer")
        date = datetime.date.fromisoformat(row["date"])
        require(date.isoformat() == row["date"] and date <= datetime.datetime.now(
            datetime.timezone.utc).date(), f"{key} invalid review date")
        name = row["evidence"]
        require(re.fullmatch(NAME, name), f"{key} expected a local evidence filename")
        if name not in proofs:
            raw = read(directory / name)
            proof = document(raw)
            require(proof.get("commit") == index["commit"]
                    and proof.get("manifest_sha256") == index["manifest_sha256"],
                    f"{key} stale evidence")
            assertions = proof.get("assertions")
            require(type(assertions) is dict and assertions.keys() <= tasks.keys(),
                    f"{key} invalid assertion set")
            proofs[name] = hashlib.sha256(raw).hexdigest(), assertions
        digest, assertions = proofs[name]
        require(digest == row["evidence_sha256"], f"{key} evidence digest mismatch")
        assertion = assertions.get(key)
        require(type(assertion) is dict and all(assertion.get(f) == row[f]
                for f in ("status", "environment", "observed")), f"{key} assertion mismatch")
        if key == "SCOPE-04" and row["status"] == "PASS":
            deployment = assertion.get("paid_deployment")
            require(type(deployment) is dict and type(deployment.get("public_scope")) is str
                    and deployment["public_scope"].strip(), "missing paid deployment scope")
            if deployment.get("status") == "NOT_APPLICABLE":
                require(deployment.get("disabled_test") == "PASS"
                        and deployment.get("discoverable") is False,
                        "excluded paid deployment still advertised or untested")
            else:
                require(deployment.get("status") == "PASS"
                        and deployment.get("live_tests") == "PASS",
                        "advertised paid deployment lacks reviewed tests")
    for key, row in tasks.items():
        if row["status"] == "PASS":
            require(all(tasks[k]["status"] == "PASS" for k in row["requires"]),
                    f"{key} has an unaccepted predecessor")


def render(index, candidate):
    tasks = index["tasks"]
    waiting = [k for k, v in tasks.items() if v["status"] != "PASS"]
    pending = set(waiting) - (PENDING_PUBLICATION if candidate else set())
    if candidate:
        pending.update(k for k in PENDING_PUBLICATION if tasks[k]["status"] in ("FAIL", "BLOCKED"))
    print("# Acceptance evidence ·", "HOLD" if pending else "Complete records")
    print("\nCommit", index["commit"], "· Manifest", index["manifest_sha256"])
    print("\nScope", "pre-publication review" if candidate else "final public verification")
    print("\nOutstanding tasks", ", ".join(waiting) or "none")
    print("\n| Requirement or role | Task | Status | Reviewer | Date | Evidence |")
    print("|---|---|---|---|---|---|")
    parent = {t: k for k, group in index["requirements"].items() for t in group}
    for key, row in tasks.items():
        label = parent.get(key, index["demonstrations"].get(key, "Release decision").split(" — ")[0])
        name = row["evidence"]
        reviewer = re.sub(r"[^\w .@-]", "", row["reviewer"])
        link = f"[{name}]({name})" if name else ""
        print(f"| {label} | {key} | {row['status']} | {reviewer} | {row['date']} | {link} |")
    return 1 if pending else 0


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    p.add_argument("action", choices=("init", "check"))
    p.add_argument("--manifest", type=Path, required=True)
    p.add_argument("--commit", required=True)
    p.add_argument("--index", type=Path, required=True)
    p.add_argument("--previous", type=Path, help="prior reviewed index for this candidate")
    p.add_argument("--candidate", action="store_true", help="check inputs to ACC-07 only")
    args = p.parse_args(argv)
    try:
        expected = template(args.commit, args.manifest)
        if args.action == "init":
            require(not args.candidate and not args.previous, "review flags apply only to check")
            with args.index.open("x", encoding="utf-8") as output:
                json.dump(expected, output, indent=2, ensure_ascii=False)
                output.write("\n")
            return 0
        index = document(read(args.index))
        validate(index, expected, args.index.parent)
        changes = []
        if args.previous:
            before = document(read(args.previous))
            validate(before, expected, args.previous.parent)
            for key, row in index["tasks"].items():
                old = before["tasks"][key]
                if old != row:
                    changes.append(f"- {key} · {old['status']} → {row['status']}")
        code = render(index, args.candidate)
        if args.previous:
            print("\n## Changes since the prior index\n")
            print("\n".join(changes) or "No changes.")
        return code
    except (OSError, ValueError, TypeError, IndexError, RecursionError) as exc:
        print("Invalid acceptance record –", exc, file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
