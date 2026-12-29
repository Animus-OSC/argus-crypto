"""Regression checks for the offline projection and exclusive export."""

from copy import deepcopy
from html.parser import HTMLParser
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import render_ledger as renderer


class Inspector(HTMLParser):
    def __init__(self):
        super().__init__()
        self.names = []
        self.links = []
        self.remote = []
        self.in_json = False
        self.projection = ""

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if "id" in attrs:
            self.names.append(attrs["id"])
        if tag == "a":
            self.links.append(attrs["href"])
        if "src" in attrs or ("href" in attrs and tag != "a"):
            self.remote.append(tag)
        if tag == "script":
            self.in_json = attrs.get("id") == "projection"

    def handle_data(self, data):
        if self.in_json:
            self.projection += data

    def handle_endtag(self, tag):
        if tag == "script":
            self.in_json = False


class OfflineRenderer(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.view = renderer.project(renderer.ROOT)

    def test_exact_machine_and_readable_counts(self):
        rows = {e["profile"]: e for e in self.view["entries"]}
        self.assertEqual(len(rows), 22)
        row = rows["crypto-notes/000013/quick"]
        self.assertEqual(len(row["absent"]), 5)
        self.assertEqual(row["counts"]["planned"], 5)
        self.assertEqual(row["counts"]["reported"], 0)
        self.assertEqual(row["counts"]["passed"], 0)
        document = renderer.html(self.view)
        self.assertIn("5 planned / 0 reported / 0 passed", document)
        parsed = Inspector()
        parsed.feed(document)
        self.assertEqual(json.loads(parsed.projection), self.view)
        self.assertFalse(parsed.remote)
        self.assertEqual(len(parsed.names), len(set(parsed.names)))
        for link in parsed.links:
            if link.startswith("#"):
                self.assertIn(link[1:], parsed.names)
            else:
                self.assertTrue(link.startswith("https://github.com/"))
                self.assertIn(link.split("/")[6], [self.view["commit"], self.view["snapshot"]])

    def test_partial_and_duplicate_events(self):
        cases = [("a", "PASS"), ("a", "FAIL"), ("extra", "UNCERTAIN"),
                 ("b", "NOT_RUN"), ("c", "BLOCKED")]
        totals, absent, extras = renderer.reconcile(
            [{"name": name} for name in "abcd"],
            [{"name": name, "state": state} for name, state in cases])
        self.assertEqual(absent, ["d"])
        self.assertEqual(extras, ["a", "extra"])
        self.assertEqual(totals, dict(planned=4, reported=5, passed=1, failed=1, skipped=1,
                                     uncertain=1, blocked=1, missing=1, unexpected=2, ignored_subtests=0))
        with self.assertRaisesRegex(ValueError, "unknown check state"):
            renderer.reconcile([], [{"name": "x", "state": "unknown"}])

    def test_escaped_inert_text(self):
        view = deepcopy(self.view)
        view["entries"][0]["title"] = '</script><img src="no-network">'
        doc = renderer.html(view)
        self.assertNotIn("<img", doc)
        self.assertIn("&lt;/script&gt;", doc)
        parsed = Inspector()
        parsed.feed(doc)
        self.assertEqual(json.loads(parsed.projection), view)

    def test_deterministic_exports_and_collision(self):
        with tempfile.TemporaryDirectory() as base:
            path = Path(base) / "ledger-view.html"
            content = renderer.html(self.view).encode()
            renderer.publish(path, content)
            self.assertEqual(path.read_bytes(), renderer.html(self.view).encode())
            with self.assertRaises(FileExistsError):
                renderer.publish(path, b"replacement")
            self.assertEqual(path.read_bytes(), content)
            with patch("os.link", side_effect=OSError("no space")):
                with self.assertRaisesRegex(OSError, "no space"):
                    renderer.publish(path.with_suffix(".json"), b"new")
            self.assertEqual(list(Path(base).iterdir()), [path])


if __name__ == "__main__":
    unittest.main()
