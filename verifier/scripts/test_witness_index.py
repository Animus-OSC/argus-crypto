"""Synthetic control data only. These tests never add records to the witness directory."""
import json
from pathlib import Path
import shutil
import tempfile
import unittest

import witness_index as index


class WitnessIntake(unittest.TestCase):
    def test_count_and_reconcile_synthetic_metadata(self):
        # Exercise the counting function in isolation, outside the publication path.
        first = dict(status="REVIEWED", seal="fixture-a", signer="test-key",
                     run="test-run-a", operator="fixture", comparison="DIFFERENT")
        second = dict(first, seal="fixture-b", run="test-run-b", comparison="AGREE")
        report = index.summarize([first, second, first, {"status": "EXCLUDED"}])
        self.assertEqual(report["reviewed_runs"], 2)
        self.assertEqual(report["duplicate_submissions"], 1)
        self.assertEqual(report["distinct_operators"], 1)
        self.assertEqual(report["open_disagreements"], 1)
        with self.assertRaisesRegex(ValueError, "operator attribution"):
            index.summarize([first, dict(second, operator="other")])
        with self.assertRaisesRegex(ValueError, "conflicting seals"):
            index.summarize([first, dict(first, seal="other")])
        self.assertEqual(index.summarize([{"status": "NEEDS_REVIEW"}])["reviewed_runs"], 0)

    def test_missing_consent_and_extra_fields(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root / "bundle").mkdir()
            (root / "witness.pub").touch()
            record = root / "submission.json"
            shutil.copyfile(index.ROOT / "witnesses/submission.example.json", record)
            data = json.loads(record.read_bytes())
            for value in [False, "true", 1]:
                record.write_text(json.dumps(dict(data, publication_consent=value)))
                with self.assertRaisesRegex(ValueError, "permission to publish"):
                    index.screen(root, {}, {}, Path("/trusted-binary"), None)
            record.write_text(json.dumps(dict(data, private_path="forbidden")))
            with self.assertRaisesRegex(ValueError, "unexpected fields"):
                index.read_record(record, index.SUBMISSION)

    def test_missing_review_and_invalid_provenance(self):
        record = index.ROOT / "witnesses/review.example.json"
        with self.assertRaisesRegex(ValueError, "different metadata"):
            index.review(record, dict(submission_sha256="changed"))
        with self.assertRaisesRegex(ValueError, "missing review check"):
            index.review(record, dict(submission_sha256=""))

    def test_intake_never_executes_uploads(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root / "bundle").mkdir()
            marker = root / "marker"
            file = root / "bundle/argus-verify"
            file.write_text(f'#!/bin/sh\ntouch "{marker}"\n')
            file.chmod(0o700)
            with self.assertRaisesRegex(ValueError, "verifier cannot"):
                index.screen(root, {}, {}, file, None)
            self.assertFalse(marker.exists())


if __name__ == "__main__":
    unittest.main()
