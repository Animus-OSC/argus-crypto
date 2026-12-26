"""Run with python3 -B -m unittest discover -s verifier/scripts."""
import contextlib
import io
import json
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

import check_reference as reference
import check_schemas as schemas


class OfflineEvidence(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)

    def test_schema_inventory(self):
        pins, paths = schemas.sources()
        self.assertEqual(len(paths), 10)
        self.assertEqual(len(pins["sha256"]), len(paths))
        for path in paths.values():
            if path.name.endswith(".json"):
                self.assertTrue(schemas.load(path)["$id"].endswith(path.name))

    def test_missing_source_and_wrong_revision(self):
        base = self.root / "schemas"
        shutil.copytree(schemas.SCHEMAS, base)
        module = self.root / "go.mod"
        shutil.copy(schemas.HERE / "go.mod", module)
        with patch.multiple(schemas, CORE=base / "core", HERE=self.root, SCHEMAS=base):
            first = base / "core" / "receipt-v1.schema.json"
            first.chmod(0o600)
            first.write_bytes(first.read_bytes() + b" ")
            with self.assertRaisesRegex(ValueError, "receipt-v1"):
                schemas.sources()
            first.unlink()
            with self.assertRaisesRegex(FileNotFoundError, "receipt-v1"):
                schemas.sources()
            module.chmod(0o600)
            module.write_bytes(b"module unknown")
            with self.assertRaisesRegex(ValueError, "go.mod"):
                schemas.sources()

    def test_environment_block_is_precise(self):
        for problem in [schemas.importlib.metadata.PackageNotFoundError("attrs"), None]:
            with self.subTest(problem=problem), patch.object(
                    schemas.importlib.metadata, "version", side_effect=problem, return_value="0"), \
                    patch("sys.argv", ["check_schemas.py", "--reference"]), \
                    contextlib.redirect_stdout(io.StringIO()) as out:
                self.assertEqual(schemas.main(), 2)
                report = json.loads(out.getvalue())
                self.assertEqual(report["status"], "BLOCKED")
                self.assertIn("attrs==26.1.0", report["reason"])

    def test_invalid_numbers_duplicate_names_and_links(self):
        sample = self.root / "sample.json"
        for raw in [b'{"n":0,"n":1}', b'NaN', b'-Infinity', b'1e999', b'\xff']:
            with self.subTest(raw=raw), self.assertRaises(ValueError):
                sample.write_bytes(raw)
                schemas.load(sample)
        sample.write_bytes(b"{}")
        alias = self.root / "other.json"
        alias.symlink_to(sample)
        with self.assertRaisesRegex(ValueError, "regular file"):
            schemas.load(alias)

    def test_reference_manifest(self):
        ref, totals, rows, gaps = reference.inspect(reference.ROOT)
        self.assertEqual(totals["notes"], 21)
        self.assertEqual(len(set(row[0] for row in rows)), 22)
        self.assertEqual(len(gaps), 28)
        self.assertEqual(reference.render(rows, gaps).encode(), reference.REPORT.read_bytes())
        self.assertEqual(totals["headlines"], sum(totals["support"].values()))
        self.assertEqual(totals["headlines"], sum(totals["coverage"].values()))
        self.assertEqual(ref["producer"], "argus-verify/0.1.0")

    def test_missing_bundle_or_file(self):
        ledger = self.root / "ledger"
        shutil.copytree(reference.ROOT / "ledger", ledger)
        bundle = ledger / "bundles/000001-quick"
        (bundle / "results.json").unlink()
        with self.assertRaisesRegex(reference.seals.Refused, "results.json"):
            reference.inspect(self.root)
        shutil.rmtree(bundle)
        with self.assertRaisesRegex(ValueError, "000001-quick"):
            reference.inspect(self.root)

    def test_corpus_is_reconciled_by_identity(self):
        baseline = schemas.load(schemas.CORE / "corpus-v1.json")
        self.assertEqual(sum(baseline["documents"].values()), 180)
        self.assertEqual(sum(baseline["rejected_by_type"].values()), 507)
        self.assertEqual(len(baseline["documents"]), 9)
        a, b = ("a", "x"), ("b", "y")
        self.assertEqual(schemas.fingerprint([a, b]), schemas.fingerprint([b, a]))
        self.assertNotEqual(schemas.fingerprint([a, b]), schemas.fingerprint([a, a]))


if __name__ == "__main__":
    unittest.main()
