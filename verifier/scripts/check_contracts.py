#!/usr/bin/env python3
"""Test current reader contracts separately from the archived schema corpus."""
import argparse
import copy
import json
from pathlib import Path
import subprocess
import sys
import tempfile

from check_schemas import SCHEMAS, prepare
from snapshot import index

ROOT = Path(__file__).resolve().parents[2]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--verifier", type=Path, required=True)
    exe = parser.parse_args().verifier.absolute()
    prepare()
    from jsonschema import Draft202012Validator

    def check(kind, doc):
        schema = json.loads((SCHEMAS / (kind + "-v1.schema.json")).read_bytes())
        Draft202012Validator.check_schema(schema)
        validate = Draft202012Validator(schema)
        validate.validate(doc)
        for field in schema["required"]:
            bad = copy.copy(doc)
            bad.pop(field)
            if validate.is_valid(bad):
                raise ValueError(f"{kind} ignored a missing {field}")

    def run(argv, expected):
        r = subprocess.run(argv, cwd=ROOT, capture_output=True, timeout=60)
        if r.returncode != expected:
            raise ValueError(f"exit {r.returncode} for {argv[0]} with {r.stderr[:120]!r}")
        return json.loads(r.stdout)

    key = ROOT / "ledger/ledger.pub"
    bundle = ROOT / "ledger/bundles/000007-quick"
    for args, expected in [(["list"], 0), (["--version"], 0), (["unknown"], 2),
                           (["verify-seal", "--bundle", bundle, "--trust", key], 0)]:
        doc = run([exe, "--json", *args], expected)
        check("cli", doc)
        if doc["exit_code"] != expected:
            raise ValueError("reported exit is inconsistent")
        if args[0] == "list":
            check("catalog", doc["data"])
    check("snapshot", index(ROOT / "ledger", exe, key))
    with tempfile.TemporaryDirectory() as d:
        for other, expected in [(bundle, 0), (bundle.with_name("000007-xsave-header"), 2), (d, 2)]:
            check("comparison", run([sys.executable, "-B", "verifier/scripts/compare_runs.py",
                                     "--verifier", exe, "--json", "--left-trust", key,
                                     "--right-trust", key, bundle, other], expected))
    print("PASS · CLI, catalog, snapshot and comparison contracts")


if __name__ == "__main__":
    main()
