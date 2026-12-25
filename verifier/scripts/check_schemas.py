#!/usr/bin/env python3
"""Checks bundles, a ledger and requests against the schemas; offline, and never installs anything.

    python3 check_schemas.py [--bundles DIR]... [--ledger FILE] [--requests DIR]

It needs the packages of pkg/evidence/schema-requirements.txt in exactly those
versions and is BLOCKED without them, like verify-receipt-schema.py. The sandbox
controls of a bundle are checked against the unchanged schemas/receipt-v1. Every
document is also spoiled in each field, and the schema has to refuse that.
"""
import argparse
import copy
import importlib.metadata
import json
import os
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent.parent
CORE = HERE.parent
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


def load(path):
    return json.loads(Path(path).read_text(encoding="utf-8"), object_pairs_hook=unique)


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
    parser.add_argument("--requests", help="a folder of requests to run a proof of concept")
    args = parser.parse_args()
    try:
        import jsonschema
        wanted = dict(line.split("==", 1) for line in (CORE / "pkg/evidence/schema-requirements.txt").read_text().splitlines() if line and not line.startswith("#"))
        found = {name: importlib.metadata.version(name) for name in wanted}
    except (ImportError, OSError, ValueError, importlib.metadata.PackageNotFoundError):
        return blocked("test-only schema packages are missing; see pkg/evidence/SCHEMA-TESTS.md")
    if found != wanted:
        return blocked("other versions of the schema packages: " + repr(found))
    checker = jsonschema.FormatChecker()
    if checker.conforms("2026-02-30T00:00:00Z", "date-time"):
        return blocked("no check of times")

    schemas, count, bad, refused = {}, {}, [], 0
    for path in sorted((HERE / "schemas").glob("*.json")) + sorted((CORE / "schemas").glob("*.json")):
        schema = load(path)
        jsonschema.Draft202012Validator.check_schema(schema)
        schemas[path.name.removesuffix(".schema.json")] = (schema, jsonschema.Draft202012Validator(schema, format_checker=checker))

    seen = set()

    def check(name, path):
        nonlocal refused
        schema, validator = schemas[name]
        document = load(path)
        count[name] = count.get(name, 0) + 1
        errors = list(validator.iter_errors(document))[:3]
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
                refused += 1

    bundles = [Path(d) / name for d in args.bundles for name in sorted(os.listdir(d)) if (Path(d) / name / "seal.json").is_file()]
    for bundle in bundles:
        for file, name in FILES.items():
            if (bundle / file).is_file():
                check(name, bundle / file)
            elif file not in OPTIONAL:
                bad.append("%s has no %s" % (bundle, file))
    if args.ledger:
        check("crypto-ledger-v1", Path(args.ledger))
    for path in sorted(Path(args.requests).glob("*.json")) if args.requests else ():
        check("poc-request-v1", path)
    if not count:
        return blocked("nothing to check")
    print(json.dumps({"status": "FAIL" if bad else "PASS", "bundles": len(bundles), "documents": count, "spoiled_documents_refused": refused, "problems": bad[:20]}, indent=1))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
