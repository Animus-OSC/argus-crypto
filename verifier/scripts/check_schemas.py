#!/usr/bin/env python3
"""Checks bundles, a ledger and requests against the schemas; offline, and never installs anything.

    python3 check_schemas.py --reference
    python3 check_schemas.py [--bundles DIR]... [--ledger FILE] [--requests DIR]

It needs the packages of verifier/schemas/core/schema-requirements.txt in exactly those
versions and is BLOCKED without them. Both controls use the pinned receipt-v1
schema. For each required field path we generate changes the schema must refuse.
"""
import argparse
import copy
import hashlib
import importlib.metadata
import json
import math
import stat
import sys
from itertools import islice
from pathlib import Path

HERE = Path(__file__).resolve().parent.parent
ROOT = HERE.parent
SCHEMAS = HERE / "schemas"
CORE = SCHEMAS / "core"
FILES = {
    "crypto-receipt.json": "crypto-receipt-v1", "control-pass.receipt-v1.json": "receipt-v1", "control-fail.receipt-v1.json": "receipt-v1",
    "seal.json": "seal-v1", "profile.json": "crypto-profile-v1", "assessment.json": "crypto-assessment-v1",
    "plan.json": "audit-plan-v1", "results.json": "audit-results-v1",
}
OPTIONAL = {"crypto-receipt.json"}


def blocked(reason):
    print(json.dumps({"status": "BLOCKED", "reason": reason}))
    return 2


def unique(pairs):
    out = dict(pairs)
    if len(out) != len(pairs):
        raise ValueError("a field appears twice")
    return out


def finite(number):
    value = float(number)
    if not math.isfinite(value):
        raise ValueError("expected a finite JSON number")
    return value


def load(path):
    path = Path(path)
    info = path.lstat()
    if not stat.S_ISREG(info.st_mode) or info.st_size > 32 << 20:
        raise ValueError(f"{path} is not a bounded regular file")
    return json.loads(path.read_text(encoding="utf-8"), object_pairs_hook=unique,
                      parse_constant=finite, parse_float=finite)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def fingerprint(items):
    raw = json.dumps(sorted(items), ensure_ascii=True, separators=(",", ":")).encode()
    return hashlib.sha256(raw).hexdigest()


def sources():
    pins = load(CORE / "sources.json")
    if not isinstance(pins, dict) or not isinstance(pins.get("sha256"), dict):
        raise ValueError("malformed schema sources.json")
    version = pins["version"]
    go_module = (HERE / "go.mod").read_text(encoding="utf-8").splitlines()
    if f"replace github.com/Animus-OSC/argus-open => {pins['module']} {version}" not in go_module:
        raise ValueError(f"go.mod must pin {pins['module']} {version}")
    expected = {f"{key}.schema.json" for key in set(FILES.values()) | {"poc-request-v1", "crypto-ledger-v1"}}
    expected.add("schema-requirements.txt")
    paths = {}
    for name, checksum in pins["sha256"].items():
        path = SCHEMAS / name
        if name not in {path.name, "core/" + path.name} or path.name not in expected:
            raise ValueError(f"unexpected schema source {name}")
        expected.remove(path.name)
        if not stat.S_ISREG(path.lstat().st_mode) or digest(path) != checksum:
            raise ValueError(f"pinned SHA-256 mismatch for {path}")
        paths[path.name] = path
    if expected:
        raise ValueError("missing pinned sources " + ", ".join(sorted(expected)))
    return pins, paths


def prepare():
    pins, paths = sources()
    requirements = paths.pop("schema-requirements.txt")
    packages = {}
    for line in requirements.read_text(encoding="utf-8").splitlines():
        if not line or line.startswith("#"):
            continue
        name, version = line.split("==", 1)
        try:
            found = importlib.metadata.version(name)
        except importlib.metadata.PackageNotFoundError:
            raise ValueError(f"missing {line}, see {requirements}") from None
        if found != version:
            raise ValueError(f"need {line}, found {found}, see {requirements}")
        packages[name] = found
    import jsonschema
    checker = jsonschema.FormatChecker()
    if checker.conforms("2026-02-30T00:00:00Z", "date-time"):
        raise ValueError("missing date-time validator (rfc3339-validator)")
    schemas = {}
    for name, path in sorted(paths.items()):
        schema = load(path)
        jsonschema.Draft202012Validator.check_schema(schema)
        key = name.removesuffix(".schema.json")
        schemas[key] = schema, jsonschema.Draft202012Validator(schema, format_checker=checker)
    return schemas, {"core": pins["version"], "packages": packages, "sources_sha256": pins["sha256"]}


def resolve(schema, node):
    while "$ref" in node:
        if not node["$ref"].startswith("#/$defs/"):
            raise ValueError("only local references")
        node = schema["$defs"][node["$ref"][8:]]
    return node


def spoiled(schema, node, value, path=()):
    """Yields (path, change) for one bad version of every field that the schema requires."""
    node = resolve(schema, node)
    for option in node.get("oneOf", []):
        if resolve(schema, option).get("type") != "null" and value is not None:
            yield from spoiled(schema, option, value, path)
    if type(value) is dict and node.get("additionalProperties") is False:
        yield path, "add"
        for key in node.get("required", []):
            yield path + (key,), "delete"
            yield path + (key,), "retype"
            yield from spoiled(schema, node["properties"][key], value[key], path + (key,))
    if type(value) is list and value and "items" in node:
        yield from spoiled(schema, node["items"], value[0], path + (0,))


def spoil(document, path, change):
    out = copy.deepcopy(document)
    node = out
    for key in path[:-1] if change != "add" else path:
        node = node[key]
    if change == "add":
        node["unexpected"] = 1
    elif change == "delete":
        del node[path[-1]]
    else:
        node[path[-1]] = [["wrong"]] if not isinstance(node[path[-1]], list) else {"wrong": 1}
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--bundles", action="append", default=[], help="a folder of bundles")
    parser.add_argument("--ledger", help="a ledger.json")
    parser.add_argument("--requests", help="a folder of inert JSON request examples")
    parser.add_argument("--reference", action="store_true", help="check the complete, fixed release baseline")
    args = parser.parse_args()
    if args.reference and (args.bundles or args.ledger or args.requests):
        parser.error("check additional inputs separately from --reference")
    if args.reference:
        args.bundles = [ROOT / "ledger/bundles"]
        args.ledger = ROOT / "ledger/ledger.json"
        args.requests = HERE / "examples/poc"
    try:
        schemas, inputs = prepare()
        baseline = load(CORE / "corpus-v1.json") if args.reference else None
        if args.reference and not isinstance(baseline, dict):
            raise ValueError("malformed corpus-v1.json")
    except (ImportError, OSError, ValueError, TypeError, KeyError, RecursionError) as error:
        return blocked(str(error))
    try:
        return validate(args, schemas, inputs, baseline)
    except (OSError, ValueError, RecursionError) as error:
        print(json.dumps({"status": "FAIL", "problems": [str(error)]}))
        return 1


def validate(args, schemas, inputs, baseline):
    count, bad, refused = {}, [], {}
    files = []
    seen = set()

    def check(name, path):
        schema, validator = schemas[name]
        try:
            document = load(path)
        except (OSError, ValueError, RecursionError) as error:
            bad.append(f"{path}: {error}")
            return
        if args.reference:
            files.append((path.relative_to(ROOT).as_posix(), digest(path)))
        count[name] = count.get(name, 0) + 1
        errors = list(islice(validator.iter_errors(document), 3))
        for error in errors:
            bad.append("%s: %s: %s" % (path, "/".join(map(str, error.absolute_path)), error.message[:200]))
        if errors:
            return
        for where, change in spoiled(schema, schema, document):
            key = (name, where, change)
            if key in seen:
                continue
            seen.add(key)
            if validator.is_valid(spoil(document, where, change)):
                bad.append("%s takes a document with %s at %s" % (name, change, "/".join(map(str, where))))
            else:
                refused[name] = refused.get(name, 0) + 1

    bundles = []
    for base in map(Path, args.bundles):
        if base.is_symlink() or not base.is_dir():
            bad.append(f"{base} is not a plain directory")
            continue
        children = sorted(base.iterdir())
        if not children:
            bad.append(f"no bundles in {base}")
        for child in children:
            if child.is_symlink() or not child.is_dir():
                bad.append(f"{child} is not a bundle directory")
                continue
            bundles.append(child)
            for file, name in FILES.items():
                path = child / file
                if file not in OPTIONAL or path.exists() or path.is_symlink():
                    check(name, path)
    if args.ledger:
        check("crypto-ledger-v1", Path(args.ledger))
    if args.requests:
        requests = sorted(Path(args.requests).glob("*.json"))
        if not requests:
            bad.append(f"no JSON requests in {args.requests}")
        for path in requests:
            check("poc-request-v1", path)
    if not count and not bad:
        return blocked("nothing to check, specify --reference, --bundles, --ledger or --requests")
    report = {
        "bundles": len(bundles), "documents": count, "rejected_by_type": refused,
        "spoiled_documents_refused": sum(refused.values()),
        "mutations_sha256": fingerprint(seen),
    }
    if args.reference:
        report["corpus_sha256"] = fingerprint(files)
        for key, value in report.items():
            if baseline.get(key) != value:
                bad.append(f"reference mismatch for {key}, expected {baseline.get(key)}")
    report.update(status="FAIL" if bad else "PASS", inputs=inputs, problems=bad[:20],
                  scope="reference" if args.reference else "custom")
    print(json.dumps(report, indent=1))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
