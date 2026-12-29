"""Regression cases use local, read-only signed metadata and disposable copies."""
import contextlib
import copy
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import compare_runs as compare
import verify_seal as seal

ROOT = Path(__file__).resolve().parents[2]
BUNDLES = ROOT / "ledger/bundles"
PUB = ROOT / "ledger/ledger.pub"
FAILED = BUNDLES / "000007-quick"


class ComparisonTests(unittest.TestCase):
    def report(self, left, right, *args):
        stream = io.StringIO()
        with contextlib.redirect_stdout(stream):
            code = compare.main(["--json", str(left), str(right), *map(str, args)])
        result = json.loads(stream.getvalue())
        self.assertEqual(result["exit_code"], code)
        return result

    def test_same_failure_is_agreement_without_new_execution(self):
        r = self.report(FAILED, FAILED, "--left-trust", PUB)
        self.assertEqual((r["status"], r["exit_code"]), ("AGREE", 0))
        self.assertTrue(r["same_seal"])
        self.assertEqual(r["inputs"]["left"]["verdict"], "FAILED")
        self.assertEqual(r["inputs"]["right"]["trust"], "integrity-only")
        self.assertEqual(r["new_executions"], 0)

    def test_missing_checks_are_still_a_valid_observation(self):
        d = BUNDLES / "000013-quick"
        r = self.report(d, d)
        self.assertEqual(r["status"], "AGREE")
        self.assertEqual(r["inputs"]["left"]["verdict"], "ENVIRONMENT_MISSING")

    def test_incompatible_revision(self):
        r = self.report(FAILED, BUNDLES / "000007-xsave-header")
        self.assertEqual((r["status"], r["exit_code"]), ("NOT_COMPARABLE", 2))
        self.assertIn("profile_digest", {d["field"] for d in r["differences"]})

    def test_tampering_and_wrong_key(self):
        with tempfile.TemporaryDirectory() as d:
            folder = Path(d) / "copy"
            shutil.copytree(FAILED, folder)
            (folder / "assessment.json").write_bytes(b"{}")
            wrong = Path(d) / "wrong.pub"
            wrong.write_text("A" * 43 + "=")
            r = self.report(folder, FAILED, "--right-trust", wrong)
            self.assertEqual((r["status"], r["exit_code"]), ("INVALID", 2))
            for side in ("left", "right"):
                self.assertIn("error", r["inputs"][side])

    def test_observations_keep_multiplicity(self):
        left = json.loads((FAILED / "assessment.json").read_bytes())
        right = copy.deepcopy(left)
        right["checks"].reverse()
        right["checks"][0]["seconds"] += 91
        self.assertEqual(compare.normalized(left), compare.normalized(right))
        right["checks"].append(right["checks"][0])
        meta = {"procedure": {}}
        result, delta = compare.compare((meta, compare.normalized(left)),
                                        (meta, compare.normalized(right)))
        self.assertEqual(result, "DIFFERENT")
        self.assertEqual(delta[0]["right_count"], 2)

    def test_bounded_files_and_inventory(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "sample"
            path.write_bytes(b"hello")
            self.assertEqual(seal.read(path, 5), b"hello")
            with self.assertRaises(seal.Refused):
                seal.read(path, 4)
            with patch.object(seal, "MAX_TOTAL", 4), self.assertRaises(seal.Refused):
                seal.inventory(d)
            with patch.object(seal, "MAX_FILES", 0), self.assertRaises(seal.Refused):
                seal.inventory(d)
            (Path(d) / "link").symlink_to(path)
            with self.assertRaises(seal.Refused):
                seal.inventory(d)

    @unittest.skipUnless(os.geteuid() != 0 if hasattr(os, "geteuid") else False,
                         "wrapper requires a Linux user other than root")
    def test_missing_resource_enforcer_refuses_before_acquisition(self):
        with tempfile.TemporaryDirectory() as d:
            home = Path(d)
            for program in ("systemd-run", "go", "git", "bwrap"):
                stub = home / program
                stub.write_text('#!/bin/sh\necho "$0" >> "$HOME/calls"\nexit 1\n')
                stub.chmod(0o700)
            run = subprocess.run(["/bin/bash", ROOT / "ledger/reproduce.sh", "crypto-notes/000010/quick"],
                                 cwd=home, capture_output=True, timeout=10,
                                 env={"HOME": d, "PATH": d + os.pathsep + os.environ["PATH"]})
            self.assertEqual(run.returncode, 2, run.stderr)
            self.assertIn(b"BLOCKED", run.stderr)
            self.assertEqual((home / "calls").read_text().splitlines(), [d + "/systemd-run"])
            self.assertFalse((home / ".cache").exists())


if __name__ == "__main__":
    unittest.main()
