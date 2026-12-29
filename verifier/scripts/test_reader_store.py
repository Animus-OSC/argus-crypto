"""Refusal cases for the read-only snapshot handoff."""
from pathlib import Path
import tempfile
from unittest import TestCase
from unittest.mock import patch

import reader_store as store


class ReaderPolicyTests(TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.work = Path(tmp.name)
        self.policy = self.work / "approval.json"
        self.binary = self.work / "reader"
        self.binary.write_bytes(b"test executable identity")
        self.id = "a" * 64
        self.rules = {"version": "argus.reader-approval/v1", "withdrawn": [],
                      "allow": {self.id: store.sha(self.binary.read_bytes())}}
        self.policy.write_bytes(store.encode(self.rules))
        self.policy.chmod(0o600)

    def test_wrong_identity_withdrawal_and_replacement(self):
        store.approve(self.policy, self.id, self.binary)
        for value in ("b" * 64, "../escape", ""):
            with self.assertRaises(ValueError):
                store.approve(self.policy, value, self.binary)
        self.policy.write_bytes(store.encode({**self.rules, "withdrawn": [self.id]}))
        with self.assertRaises(ValueError):
            store.approve(self.policy, self.id, self.binary)
        self.policy.write_bytes(store.encode(self.rules))
        self.binary.write_bytes(b"different")
        with self.assertRaises(ValueError):
            store.approve(self.policy, self.id, self.binary)

    def test_uncontrolled_policy(self):
        self.policy.chmod(0o620)
        with self.assertRaises(ValueError):
            store.approve(self.policy, self.id, self.binary)
        self.policy.chmod(0o600)
        link = self.work / "policy-link"
        link.symlink_to(self.policy)
        with self.assertRaises(store.Refused):
            store.approve(link, self.id, self.binary)
        self.policy.write_bytes(b'{"allow":{},"allow":{}}')
        with self.assertRaises(store.Refused):
            store.approve(self.policy, self.id, self.binary)

    def test_existing_overlapping_or_interrupted_copy(self):
        source, dest = self.work / "source", self.work / "destination"
        source.mkdir()
        dest.mkdir()
        for path in (source, source / "nested", self.work, dest):
            with self.assertRaises(ValueError):
                store.transfer(source, path, self.id, self.binary, None, self.policy)
        dest.rmdir()
        with patch.object(store, "validate", return_value=source), \
                patch.object(store.snapshot, "stage", side_effect=OSError("no space")):
            with self.assertRaises(OSError):
                store.transfer(source, dest, self.id, self.binary, None, self.policy)
        self.assertFalse(dest.exists())
        self.assertEqual(set(self.work.iterdir()), {source, self.policy, self.binary})

    def test_modified_pointer_cannot_enable_signing(self):
        directory = self.work / self.id
        directory.mkdir()
        (directory / "ledger.json").write_bytes(b"{}")
        config = store.configuration(directory)
        pointer = self.work / "current.json"
        pointer.write_bytes(config)
        with patch.object(store, "validate", return_value=directory):
            self.assertEqual(store.manage(self.work, self.binary, None, self.policy), self.id)
            pointer.write_bytes(config.replace(b"read-only", b"mainnet"))
            with self.assertRaises(ValueError):
                store.manage(self.work, self.binary, None, self.policy)
