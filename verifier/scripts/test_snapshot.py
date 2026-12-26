import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import snapshot


class PublishTests(unittest.TestCase):
    def test_switch_rollback_and_failure(self):
        with tempfile.TemporaryDirectory() as work:
            store = Path(work)
            old = snapshot.encode({"ledger": "first"})
            new = snapshot.encode({"ledger": "second"})
            current = store / "current.json"
            snapshot.activate(store, old)
            with patch.object(snapshot.os, "replace", side_effect=OSError("interrupted")):
                with self.assertRaises(OSError):
                    snapshot.activate(store, new)
            self.assertEqual(current.read_bytes(), old)
            snapshot.activate(store, new)
            self.assertEqual(json.loads(current.read_bytes())["ledger"], "second")
            snapshot.activate(store, old)
            self.assertEqual(current.read_bytes(), old)
            self.assertEqual(list(store.iterdir()), [current])

    def test_unknown_or_changed_snapshot(self):
        with tempfile.TemporaryDirectory() as work:
            store = Path(work)
            identity = "a" * 64
            (store / identity).mkdir()
            (store / identity / "manifest.json").write_bytes(b"{}")
            for item in ("../invalid", "b" * 64, identity):
                with self.assertRaises(ValueError):
                    snapshot.select(store, item, None, None)
            self.assertFalse((store / "current.json").exists())
