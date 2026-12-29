import unittest

from isolated_linux import parse


class GuestAccounting(unittest.TestCase):
    def test_reconcile(self):
        raw = (b"ARGUS-VM-READY\nARGUS-COMMIT abc\n0::/job\nARGUS-USER 1000\n"
               b"ARGUS-BOUNDS 96 671088640\nARGUS-BEGIN sandbox\nPASS\n"
               b"ARGUS-END sandbox 0\nARGUS-VM-EXIT:0\n")
        self.assertEqual(list(parse(raw, ("sandbox",), "abc")), [("sandbox", b"PASS\n")])
        for changed in (raw[:-2], raw + raw, raw.replace(b"1000", b"0"),
                        raw.replace(b"96", b"1024"), raw.replace(b"abc", b"def"),
                        raw.replace(b"sandbox 0", b"sandbox 1"),
                        raw.replace(b"ARGUS-END", b"ARGUS-BEGIN")):
            with self.assertRaises(ValueError):
                list(parse(changed, ("sandbox",), "abc"))
        with self.assertRaises(ValueError):
            list(parse(raw, ("sandbox", "gateway"), "abc"))
