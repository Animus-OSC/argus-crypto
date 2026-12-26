from hashlib import sha256
from pathlib import Path
import tempfile
from unittest import TestCase
from unittest.mock import patch

from check_links import inventory, parse, validate


class OfflineNavigationTests(TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.readme = self.root / "README.md"

    def test_headings_quotes_and_fences(self):
        self.readme.write_text(
            '# Using `a/b`\n# Using a/b\n## Data · formats\n'
            '<a href="#using-ab-1">repeat</a>\n[good](#data--formats)\n'
            r'\[quoted\](offline.md)' + '\n`[code](missing.md)`\n'
            '```sh\n# sample\n[example](none.md)\n```\n')
        page = parse(self.readme)
        self.assertEqual(page.ids, {"using-ab", "using-ab-1", "data--formats"})
        self.assertEqual(page.links, [(4, "#using-ab-1"), (5, "#data--formats")])

    def test_dangling_fragment_and_escaping(self):
        self.readme.write_text('# Local\n[ok](#local)\n[missing](#missing)\n'
                               '[escape](%2E%2E/README.md)\n<img src="not-found.png">')
        with patch("check_links.COMMON", ["README.md"]), patch("check_links.SOURCE", []):
            issues = validate(self.root)["errors"]
        self.assertEqual(len(issues), 3)
        self.assertIn("unknown anchor", issues[0])

    def test_complete_executable_inventory(self):
        binary = self.root / "argus-verify"
        binary.write_bytes(b"fixture")
        binary.chmod(0o700)
        listing = self.root / "CONTENTS.sha256"
        line = sha256(b"fixture").hexdigest() + "  argus-verify\n"
        listing.write_text(line)
        self.assertEqual(inventory(self.root), 1)
        listing.write_text(line * 2)
        with self.assertRaises(ValueError):
            inventory(self.root)
        listing.write_text(line)
        binary.chmod(0o600)
        with self.assertRaises(ValueError):
            inventory(self.root)
        binary.chmod(0o700)
        extra = self.root / "extra"
        extra.symlink_to(binary)
        with self.assertRaises(ValueError):
            inventory(self.root)
        extra.unlink()
        binary.write_bytes(b"changed")
        with self.assertRaises(ValueError):
            inventory(self.root)
