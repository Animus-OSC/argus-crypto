import io
from pathlib import Path
import tarfile
from tempfile import TemporaryDirectory
import unittest

import verify_distribution as vd


class Distribution(unittest.TestCase):
    def test_requires_explicit_unsigned_mode_and_exact_set(self):
        with TemporaryDirectory() as tmp:
            p = Path(tmp)
            (p / "SHA256SUMS").write_bytes(b"")
            (p / ("argus-reader-linux-amd64-" + "a"*12 + ".tar.gz")).write_bytes(b"")
            with self.assertRaisesRegex(ValueError, "extra distribution"):
                vd.inspect(p, "a"*40)
            with self.assertRaisesRegex(ValueError, "trust parameters"):
                vd.inspect(p, "a"*40, key=p, unsigned=True)
            with self.assertRaisesRegex(ValueError, "inventory mismatch"):
                vd.inspect(p, "a"*40, unsigned=True)
            (p / "SHA256SUMS.sig").touch()
            with self.assertRaisesRegex(ValueError, "separate signer"):
                vd.inspect(p, "a"*40)
            with self.assertRaisesRegex(ValueError, "extra distribution"):
                vd.inspect(p, "a"*40, unsigned=True)

    def test_reject_before_extraction(self):
        for name, mode, kind, count in [
            ("../other", 0o644, tarfile.REGTYPE, 1), ("item", 0o644, tarfile.SYMTYPE, 1),
            ("item", 0o777, tarfile.REGTYPE, 1), ("item", 0o644, tarfile.REGTYPE, 2),
        ]:
            with self.subTest(name=name, count=count, kind=kind):
                data = io.BytesIO()
                with tarfile.open(fileobj=data, mode="w:gz") as stream:
                    part = tarfile.TarInfo("argus-reader/" + name)
                    part.mode, part.type = mode, kind
                    for _ in range(count):
                        stream.addfile(part)
                with self.assertRaises(ValueError):
                    vd.inventory(data.getvalue(), "a"*40)
