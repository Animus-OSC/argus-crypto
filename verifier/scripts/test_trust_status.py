"""Fixed-clock tests with fabricated public metadata. No signing material."""
import base64
import contextlib
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
from datetime import datetime

import trust_status as ts

START = "2024-01-01T00:00:00Z"
BEFORE = "2024-12-31T23:59:59Z"
CHANGE = "2025-01-01T00:00:00Z"
AFTER = "2025-01-01T00:00:01Z"
END = "2030-01-01T00:00:00Z"
FRESH = "2031-01-01T00:00:00Z"


def fixture(n=1, **changes):
    raw = bytes([n]) * 32
    doc = dict(public_key=base64.b64encode(raw).decode(), fingerprint=ts.seal.digest(raw),
               role="ledger", owner="Test operator", usage="eligible", valid_from=START,
               valid_until=END, revoked_at=None, retired_at=None, replaced_at=None, replaced_by=None)
    return dict(doc, **changes)


def directory(*keys):
    return dict(version="argus.key-directory/v1", revision="example-1",
                effective_at=START, refresh_by=FRESH, keys=list(keys))


def status(*keys, at=CHANGE, confidence="independent", role="ledger", pinned=True):
    doc = directory(*keys)
    policy = doc, ts.validate(doc), "test-digest", pinned
    return ts.decide(policy, fixture()["fingerprint"], role, at, confidence)["decision"]


class TrustStatus(unittest.TestCase):
    def test_boundaries(self):
        self.assertEqual(status(fixture(), at=START), "AUTHORIZED_BY_POLICY")
        self.assertEqual(status(fixture(valid_from=CHANGE), at=BEFORE), "NOT_YET_VALID")
        for event, outcome in (("retired_at", "RETIRED"), ("revoked_at", "REVOKED"),
                               ("valid_until", "EXPIRED"), ("replaced_at", "REPLACED")):
            changes = {event: CHANGE}
            if event == "replaced_at":
                changes["replaced_by"] = fixture(2)["fingerprint"]
            for at in [BEFORE, CHANGE, AFTER]:
                with self.subTest(event=event, at=at):
                    self.assertEqual(status(fixture(**changes), fixture(2), at=at),
                                     "AUTHORIZED_BY_POLICY" if at == BEFORE else outcome)

    def test_uncertainty(self):
        self.assertEqual(status(fixture(), confidence="signer-claim"), "TIME_UNCONFIRMED")
        self.assertEqual(status(fixture(), at=None, confidence="unknown"), "TIME_UNCONFIRMED")
        self.assertEqual(status(fixture(), pinned=False), "UNPINNED_POLICY")
        self.assertEqual(status(fixture(), role="service"), "ROLE_MISMATCH")
        self.assertEqual(status(fixture(2)), "UNKNOWN_KEY")
        self.assertEqual(status(fixture(owner=None)), "INCOMPLETE_POLICY")
        self.assertEqual(status(fixture(valid_until=None)), "INCOMPLETE_POLICY")
        self.assertEqual(status(fixture(usage="archive_only")), "ARCHIVE_ONLY")
        self.assertEqual(status(fixture(valid_until="2032-01-01T00:00:00Z"), at=FRESH), "POLICY_OUT_OF_DATE")

    def test_broken_identity_and_replacement(self):
        new = fixture(2)
        replaced = fixture(replaced_at=CHANGE, replaced_by=new["fingerprint"])
        for records in [(fixture(), fixture()), (replaced,), (fixture(fingerprint="bad"),),
                        (replaced, dict(new, role="release")), (replaced, dict(new, valid_from=AFTER)),
                        (fixture(valid_until=START),), (fixture(retired_at="2024-02-30T00:00:00Z"),),
                        (replaced, dict(new, replaced_at=AFTER, replaced_by=replaced["fingerprint"]))]:
            with self.assertRaises(ValueError):
                ts.validate(directory(*records))

    def test_archive_lookup_is_informational(self):
        key = ts.HERE.parent / "ledger/ledger.pub"
        with contextlib.redirect_stdout(io.StringIO()) as out:
            code = ts.main(["--key", str(key), "--role", "ledger", "--require-current"])
        report = json.loads(out.getvalue())
        self.assertEqual(code, 1)
        self.assertTrue(report["historical"]["listed"])
        self.assertEqual(report["historical"]["decision"], "UNPINNED_POLICY")
        self.assertEqual(report["current"]["decision"], "POLICY_UNAVAILABLE")
        self.assertEqual(report["signature_check"], "NOT_PERFORMED")

    @patch.object(ts, "datetime", wraps=datetime)
    def test_digest_binding_and_rollback(self, clock):
        clock.now.return_value = datetime.fromisoformat(AFTER)
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp)
            key = base / "test.pub"
            key.write_text(fixture()["public_key"])
            args = ["--key", str(key), "--role", "ledger", "--confirmed-at", BEFORE]
            for label, record in (("archive", fixture(revoked_at=CHANGE)), ("current", fixture())):
                path = base / label
                path.write_text(json.dumps(dict(directory(record), revision=label)))
                args.extend(["--" + label + "-policy", str(path), "--" + label + "-sha256",
                             ts.seal.digest(path.read_bytes())])
                with self.assertRaisesRegex(ValueError, "SHA-256 mismatch"):
                    ts.read_policy(path, "sha256:" + "a" * 64)
            with contextlib.redirect_stdout(io.StringIO()) as out:
                self.assertEqual(ts.main(args), 2)
            self.assertIn("reactivate", json.loads(out.getvalue())["reason"])
            # Exchange the two complete, separately pinned directories.
            args[7], args[11] = args[11], args[7]
            args[9], args[13] = args[13], args[9]
            with contextlib.redirect_stdout(io.StringIO()) as out:
                self.assertEqual(ts.main(args + ["--require-current"]), 1)
            report = json.loads(out.getvalue())
            self.assertEqual(report["historical"]["decision"], "AUTHORIZED_BY_POLICY")
            self.assertEqual(report["current"]["decision"], "REVOKED")


if __name__ == "__main__":
    unittest.main()
