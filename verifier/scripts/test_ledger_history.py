"""All reviews, private markers and extra identities in this module are disposable test data."""
from copy import deepcopy
import json
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

import ledger_history as history
import render_ledger as renderer
from test_render_ledger import Inspector
from verify_seal import digest


class History(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.original = renderer.project(renderer.ROOT)
        cls.base = cls.original["digests"]["ledger.json"]
        cls.entry = next(e for e in cls.original["entries"] if e["verdict"] == "FAILED")
        cls.seal = cls.entry["seal_sha256"]
        cls.url = "https://github.com/Animus-OSC/argus-crypto/"
        cls.link = cls.url + "tree/" + "0" * 40 + "/corrections/test/fixture"
        cls.extra = digest(b"disposable-extra")
        cls.signer = digest(b"disposable-signing-key")

    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.file = Path(temp.name) / "events.jsonl"

    def journal(self, *entries):
        raw = b""
        for change in entries:
            event = dict(version="argus.review-event/v1", previous=digest(raw) if raw else self.base,
                         date="2026-01-12", author="synthetic", reviewer="review-fixture",
                         privacy_reviewed=True, reason="Synthetic rendering exercise",
                         decision_url=self.url + "issues/1#issuecomment-1", action="DISPUTED", target=self.seal)
            event.update(change)
            if event["action"] in history.ADDITIONS:
                event.update(signer=self.signer, evidence=self.extra, bundle_url=self.link)
            if event["action"] == "WITNESS":
                event.update(review_sha256=digest(b"approval"), submission_sha256=digest(b"submission"))
            raw += json.dumps(event).encode() + b"\n"
        self.file.write_bytes(raw)
        return digest(raw)

    def apply(self, pin, prior=None, **kwargs):
        candidate = deepcopy(self.original)
        history.attach(candidate, self.file, pin, prior, **kwargs)
        return candidate

    def group(self, view):
        return next(e for e in view["entries"] if "history" in e)

    def test_immutable_dispute_and_counter_notice(self):
        first = self.journal({})
        disputed = self.group(self.apply(first))
        self.assertEqual(disputed["history"]["status"], "DISPUTED")
        pin = self.journal({}, dict(action="REINSTATED"))
        view = self.apply(pin, first)
        self.assertEqual(view["summary"], self.original["summary"])
        row = self.group(view)
        self.assertEqual(row["history"]["status"], "ORIGINAL")
        self.assertEqual(row["verdict"], "FAILED")
        self.assertEqual([e["id"] for e in row["history"]["events"]], [first, pin])
        self.assertEqual(self.base, digest((renderer.ROOT / "ledger/ledger.json").read_bytes()))
        self.assertNotIn("history", self.entry)
        with self.assertRaisesRegex(ValueError, "prefix"):
            self.apply(self.journal({}), pin)

    def test_bad_reviews_fail_closed(self):
        for overrides in [dict(author="review-fixture"), dict(privacy_reviewed=False),
                          dict(reason=" "), dict(target=self.base), dict(date="3000-02-01"),
                          dict(previous=self.seal), dict(decision_url="file:///tmp/hidden"),
                          dict(unknown=True), dict(action="REINSTATED"), dict(action="WITHHELD")]:
            with self.subTest(fields=list(overrides)), self.assertRaises(ValueError):
                self.apply(self.journal(overrides))
        with self.assertRaisesRegex(ValueError, "approved journal"):
            self.apply(None)
        pin = self.journal({})
        self.file.write_bytes(self.file.read_bytes().replace(b"rendering", b"altered"))
        with self.assertRaisesRegex(ValueError, "approved journal"):
            self.apply(pin)
        for changes in [({}, {}), ({}, dict(previous=self.base)), ({}, dict(date="2026-01-01"))]:
            with self.assertRaises(ValueError):
                self.apply(self.journal(*changes))
        raw = self.file.read_bytes().replace(b'"author":', b'"author":"duplicate","author":')
        self.file.write_bytes(raw)
        with self.assertRaisesRegex(ValueError, "duplicate JSON key"):
            self.apply(digest(raw))

    def test_verified_replacement_and_two_way_links(self):
        before = history.headlines(self.entry["claims"])
        changed = {name: "record/NOT_CHECKED" for name in before}
        old = next(iter(changed))
        del changed[old]
        changed["fixture-added"] = "check/CHECKED"
        event = dict(action="SUPERSEDED", coverage_reason="New selection in synthetic fixture")
        pin = self.journal(event)
        with self.assertRaisesRegex(ValueError, "supplementary evidence required"):
            self.apply(pin)
        projected = dict(run="test-followup", revision=digest(b"test-profile"), commit="b" * 40,
                         verdict="INCOMPLETE", headlines=changed)
        with patch.object(history, "load_extra", return_value=projected):
            view = self.apply(pin)
            group = self.group(view)["history"]
            self.assertEqual(group["records"][self.extra]["previous"], self.seal)
            self.assertEqual(group["events"][0]["evidence"], self.extra)
            self.assertEqual(group["events"][0]["delta"]["removed"], [old])
            self.assertEqual(group["events"][0]["delta"]["added"], ["fixture-added"])
            with self.assertRaisesRegex(ValueError, "coverage rationale"):
                self.apply(self.journal(dict(event, coverage_reason="")))
            with self.assertRaisesRegex(ValueError, "conflicting"):
                self.apply(self.journal(event, event))
        parsed = Inspector()
        doc = renderer.html(view)
        parsed.feed(doc)
        self.assertIn("FAILED", doc)
        self.assertIn("SUPERSEDED", doc)
        self.assertEqual(view, json.loads(parsed.projection))
        for key in (self.extra, self.seal):
            self.assertIn("#seal-" + key[7:], parsed.links)
        for target in parsed.links:
            if target.startswith("#"):
                self.assertIn(target[1:], parsed.names)

    def test_change_classification_and_identity(self):
        change = history.delta({"c": "record/NOT_CHECKED"}, {"c": "check/CHECKED"})
        self.assertEqual(change["reclassified"], {"c": ["record/NOT_CHECKED", "check/CHECKED"]})
        with self.assertRaisesRegex(ValueError, "duplicate claim"):
            history.headlines([self.entry["claims"][0]] * 2)
        pin = self.journal(dict(action="SUPERSEDED", coverage_reason="Example"))
        with patch.object(history, "load_extra", return_value=dict(run=self.entry["run_id"])):
            with self.assertRaisesRegex(ValueError, "duplicate or invalid run"):
                self.apply(pin)

    def test_withholding_rebuild_and_stale_restoration(self):
        marker = "private-fixture-marker"
        admitted = dict(action="WITNESS", reason=marker)
        pin = self.journal(admitted)
        extra = dict(run="test-witness", status="REVIEWED", operator=marker, signer=self.signer,
                     seal=self.extra, comparison="DIFFERENT", verdict="INCOMPLETE")
        with patch.object(history, "load_extra", return_value=extra):
            previous = self.apply(pin)
            self.assertEqual(self.group(previous)["reproduction"], "DIFFERENT")
            self.assertEqual(previous["history"]["disagreements"], 1)
            self.assertIn(marker, renderer.html(previous))
        new_pin = self.journal(admitted, dict(target=self.extra, action="WITHHELD", reason="Permission revoked"))
        # A fresh projection must work even after the sensitive folder has been removed.
        current = self.apply(new_pin, pin)
        self.assertEqual(self.group(current)["reproduction"], "UNAVAILABLE")
        self.assertEqual(current["history"]["active_witnesses"], 0)
        self.assertNotIn(marker, json.dumps(current))
        self.assertNotIn(marker, renderer.html(current))
        self.assertNotIn(self.link, renderer.html(current))
        self.assertIn("Permission revoked", renderer.html(current))
        with self.assertRaisesRegex(ValueError, "approved journal"):
            self.journal(admitted)
            self.apply(new_pin)
        with self.assertRaisesRegex(ValueError, "permanently withheld"):
            self.apply(self.journal(admitted, dict(target=self.extra, action="WITHHELD"),
                                    dict(target=self.extra, action="REINSTATED")))

    def test_changed_approval_fails_before_screening(self):
        parent = self.file.parent
        directory = parent / "supplements"
        (directory / self.extra[7:]).mkdir(parents=True)
        approvals = parent / "approvals"
        approvals.mkdir()
        pin = self.journal(dict(action="WITNESS"))
        (approvals / (digest(b"submission")[7:] + ".json")).write_bytes(b"changed")
        with self.assertRaisesRegex(ValueError, "approval changed"):
            self.apply(pin, directory=directory, verifier=Path("/bin/true"), reviews=approvals)

    def test_unreviewed_bundle_and_marker(self):
        directory = self.file.parent / "supplements"
        folder = directory / self.extra[7:]
        folder.mkdir(parents=True)
        source = renderer.ROOT / "ledger"
        shutil.copytree(source / self.entry["bundle"], folder / "bundle")
        shutil.copyfile(source / "ledger.pub", folder / "ledger.pub")
        pin = self.journal(dict(action="SUPERSEDED", coverage_reason="Fixture"))
        marker = folder / "marker"
        binary = folder / "tool"
        binary.write_text(f'#!/bin/sh\ntouch "{marker}"\n')
        binary.chmod(0o700)
        with self.assertRaisesRegex(ValueError, "submitted program"):
            self.apply(pin, directory=directory, verifier=binary)
        self.assertFalse(marker.exists())
        binary.unlink()
        # Without the proper reviewed identity even an authentic archived seal is rejected.
        with patch.object(history.compare_runs.subprocess, "run") as verify:
            verify.return_value.returncode = 0
            with self.assertRaisesRegex(ValueError, "approved evidence"):
                self.apply(pin, directory=directory, verifier=Path("/bin/true"))
        self.assertTrue(verify.called)


if __name__ == "__main__":
    unittest.main()
