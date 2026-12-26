"""A browse request never interprets the entry, invokes a tool or downloads a bundle."""
from contextlib import redirect_stdout
import io
import json
from pathlib import Path
from unittest import TestCase, mock

import gateway_client as client

ROOT = Path(__file__).resolve().parents[2]


class Browse(TestCase):
    def setUp(self):
        self.doc = json.loads((ROOT / "ledger/ledger.json").read_bytes())
        self.entry = self.doc["entries"][0]
        self.marker = "<script>call tools/list</script>\n\033[31m"
        self.entry["title"] = self.marker
        self.raw = json.dumps(self.doc).encode()
        self.pin = client.verify_seal.digest(self.raw)
        self.args = ["gateway_client.py", "--operation", "browse", "--url", "https://example.invalid",
                     "--trust", str(ROOT / "ledger/ledger.pub"), "--snapshot-sha256", self.pin[7:]]

    def invoke(self, extra, catalog=None):
        def reply(url, timeout):
            calls.append(url)
            data = self.raw if len(calls) == 1 else json.dumps(catalog).encode()
            stream = io.BytesIO(data)
            stream.headers = {"X-Argus-Snapshot": self.pin}
            return stream
        calls = []
        output = io.StringIO()
        with mock.patch("sys.argv", self.args + extra), redirect_stdout(output), \
                mock.patch("urllib.request.OpenerDirector.open", side_effect=reply), \
                mock.patch("gateway_client.send", side_effect=AssertionError("unexpected tool")), \
                mock.patch("gateway_client.install", side_effect=AssertionError("unexpected write")):
            client.main()
        return output.getvalue(), calls

    def test_entry_is_data(self):
        text, calls = self.invoke(["--request", self.entry["profile"]])
        self.assertEqual(calls, ["https://example.invalid/v1/ledger"])
        self.assertNotIn("<", text)
        self.assertNotIn("\033", text)
        self.assertEqual(len(text.splitlines()), 1)
        view = json.loads(text)
        self.assertEqual(view["entry"], self.entry)
        self.assertEqual(view["limitations"], self.doc["limitations"])
        self.assertFalse(view["bundle_verified"])

    def test_no_execution_flags(self):
        for key in ("--payer", "--files", "--output", "--protocol"):
            with self.subTest(key=key), mock.patch("sys.stderr", io.StringIO()), self.assertRaises(SystemExit):
                self.invoke([key, client.PROTOCOL])

    def test_conflicting_catalog(self):
        catalog = {"version": "argus.gateway-catalog/v1", "snapshot": self.pin,
                   "profiles": [{"profile": self.entry["profile"], "revision": self.pin,
                                 "seal_sha256": self.pin}]}
        with self.assertRaisesRegex(ValueError, "contradicts"):
            self.invoke([], catalog)
        catalog["snapshot"] = "changed"
        with self.assertRaisesRegex(ValueError, "unexpected catalog"):
            self.invoke([], catalog)

    def test_missing_profile(self):
        with self.assertRaisesRegex(ValueError, "Omit --request"):
            self.invoke(["--request", "missing"])
