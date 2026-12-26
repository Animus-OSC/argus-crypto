"""Only synthetic records live here. No release evidence is issued."""
import contextlib
import copy
import hashlib
import io
import json
from pathlib import Path
import tempfile
import unittest

import acceptance as ac


class AcceptanceTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.archive = self.root / "fixture.tar.gz"
        self.archive.write_bytes(b"local test")
        self.manifest = self.root / "SHA256SUMS"
        self.line = hashlib.sha256(self.archive.read_bytes()).hexdigest() + "  fixture.tar.gz\n"
        self.manifest.write_text(self.line)
        self.commit = "1" * 40
        self.path = self.root / "index.json"
        self.expected = ac.template(self.commit, self.manifest)

    def invoke(self, action, code, *options):
        buf = io.StringIO()
        with contextlib.redirect_stdout(buf), contextlib.redirect_stderr(buf):
            got = ac.main([action, "--commit", self.commit, "--manifest", str(self.manifest),
                           "--index", str(self.path), *options])
        self.assertEqual(got, code, buf.getvalue()[:500])
        return buf.getvalue()

    def complete_fixture(self, advertised=False):
        index = copy.deepcopy(self.expected)
        values = dict(status="PASS", environment="fixture", observed="Preserved recorded FAILED")
        proof = {"commit": self.commit, "manifest_sha256": index["manifest_sha256"],
                 "assertions": {k: values for k in index["tasks"]}}
        proof["assertions"]["SCOPE-04"] = dict(values, paid_deployment={
            "status": "NOT_APPLICABLE", "public_scope": "simulation only",
            "disabled_test": "PASS", "discoverable": advertised})
        raw = json.dumps(proof).encode()
        (self.root / "synthetic.json").write_bytes(raw)
        for row in index["tasks"].values():
            row.update(values, owner="author", reviewer="reviewer", date="2026-01-01",
                       evidence="synthetic.json", evidence_sha256=hashlib.sha256(raw).hexdigest())
        return index

    def test_template_and_history(self):
        self.invoke("init", 0)
        self.invoke("init", 2)
        self.assertIn("HOLD", self.invoke("check", 1))
        self.assertEqual([len(self.expected[k]) for k in
                          ("requirements", "demonstrations", "tasks")], [92, 6, 163])
        previous = self.root / "initial.json"
        self.path.rename(previous)
        index = self.complete_fixture()
        self.path.write_text(json.dumps(index))
        self.assertIn("REF-01 · NOT_RUN → PASS", self.invoke("check", 0, "--previous", str(previous)))
        for key in ac.PENDING_PUBLICATION:
            index["tasks"][key] = self.expected["tasks"][key]
        self.path.write_text(json.dumps(index))
        self.invoke("check", 1)
        self.assertIn("pre-publication", self.invoke("check", 0, "--candidate"))

    def test_missing_or_stale_result(self):
        index = self.complete_fixture()
        for change in (
                lambda x: x["tasks"].pop("ACC-06"),
                lambda x: x["requirements"].pop("SCOPE-01"),
                lambda x: x["demonstrations"].pop("ACC-01"),
                lambda x: x.update(commit="2" * 40),
                lambda x: x["tasks"].update(foreign={}),
                lambda x: x["tasks"].update({"REF-01": self.expected["tasks"]["REF-01"]}),
                lambda x: x["tasks"]["REF-01"].update(reviewer=" Author "),
                lambda x: x["tasks"]["REF-01"].update(status="NOT_APPLICABLE"),
                lambda x: x["tasks"]["REF-01"].update(date="2000-02-31"),
                lambda x: x["tasks"]["REF-01"].update(evidence="../private.json"),
                lambda x: x["tasks"]["REF-01"].update(observed="changed"),
                lambda x: x["tasks"]["REF-01"].update(evidence_sha256="0"*64)):
            altered = copy.deepcopy(index)
            change(altered)
            with self.assertRaises(ValueError):
                ac.validate(altered, self.expected, self.root)
        self.path.write_text(json.dumps(index))
        (self.root / "synthetic.json").unlink()
        self.invoke("check", 2)
        self.path.write_text('{"tasks": {}, "tasks": {}}')
        self.assertIn("duplicate", self.invoke("check", 2))

    def test_disabled_feature_still_advertised(self):
        with self.assertRaisesRegex(ValueError, "still advertised"):
            ac.validate(self.complete_fixture(advertised=True), self.expected, self.root)

    def test_rebinding_cannot_reuse_old_evidence(self):
        index = self.complete_fixture()
        new_commit = "3" * 40
        index["commit"] = new_commit
        with self.assertRaisesRegex(ValueError, "stale evidence"):
            ac.validate(index, ac.template(new_commit, self.manifest), self.root)

    def test_manifest(self):
        for value in ("", self.line * 2, self.line.replace("fixture.", "../fixture.")):
            self.manifest.write_text(value)
            self.invoke("init", 2)
        self.manifest.write_text(self.line)
        self.invoke("init", 0)
        self.archive.write_bytes(b"changed")
        self.assertIn("changed release file", self.invoke("check", 2))
