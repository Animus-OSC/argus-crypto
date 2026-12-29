#!/usr/bin/env python3
"""Checks the seal of one or more bundles, with Python's standard library alone.

    python3 verify_seal.py --trust ledger.pub BUNDLE...
    python3 verify_seal.py --integrity-only BUNDLE...

It is a second implementation, written apart from the Go one, so that a reader
needs neither Go nor Linux nor our program. It checks that the signature is by
the key that you trust, and that a bundle holds exactly the sealed files with
their digests. It does not derive the verdict from the evidence again, which
"argus-verify verify-seal" does. A valid seal shows who vouches for the files.
It does not show that the run took place.
"""
import argparse
import base64
import datetime
import hashlib
import json
import os
import re
import stat
import sys
import unicodedata

P = 2**255 - 19
L = 2**252 + 27742317777372353535851937790883648493
D = -121665 * pow(121666, P - 2, P) % P
ROOT = pow(2, (P - 1) // 4, P)
MAX_FILE, MAX_FILES = 16 << 20, 256
MAX_TOTAL, MAX_PATH = 64 << 20, 512


def add(p, q):
    a, b = (p[1] - p[0]) * (q[1] - q[0]) % P, (p[1] + p[0]) * (q[1] + q[0]) % P
    c, d = 2 * p[3] * q[3] * D % P, 2 * p[2] * q[2] % P
    e, f, g, h = b - a, d - c, d + c, b + a
    return e * f % P, g * h % P, f * g % P, e * h % P


def multiply(n, p):
    q = (0, 1, 1, 0)
    while n:
        if n & 1:
            q = add(q, p)
        p, n = add(p, p), n >> 1
    return q


def decompress(raw):
    y = int.from_bytes(raw, "little")
    sign, y = y >> 255, y & ((1 << 255) - 1)
    if y >= P:
        return None
    u, v = (y * y - 1) % P, (D * y * y + 1) % P
    x = u * pow(v, 3, P) * pow(u * pow(v, 7, P), (P - 5) // 8, P) % P
    if v * x * x % P != u:
        x = x * ROOT % P
    if v * x * x % P != u or (x == 0 and sign):
        return None
    if x & 1 != sign:
        x = P - x
    return x, y, 1, x * y % P


def compress(p):
    z = pow(p[2], P - 2, P)
    return (p[1] * z % P | (p[0] * z % P & 1) << 255).to_bytes(32, "little")


BASE = decompress((4 * pow(5, P - 2, P) % P).to_bytes(32, "little"))


def ed25519(key, message, signature):
    """RFC 8032, without the cofactor, as Go does it."""
    a = decompress(key)
    s = int.from_bytes(signature[32:], "little")
    if a is None or len(signature) != 64 or s >= L:
        return False
    k = int.from_bytes(hashlib.sha512(signature[:32] + key + message).digest(), "little") % L
    minus = (P - a[0], a[1], 1, P - a[3])
    return compress(add(multiply(s, BASE), multiply(k, minus))) == signature[:32]


class Refused(Exception):
    pass


def unique(pairs):
    if len({k.lower() for k, _ in pairs}) != len(pairs):
        raise Refused("the seal repeats a field")
    return dict(pairs)


def fields(value, types, what):
    if type(value) is not dict or value.keys() != types.keys() or any(type(value[k]) is not t for k, t in types.items()):
        raise Refused("missing, unknown or misspelled field in " + what)
    return value


def canonical(value):
    """RFC 8785 for what a statement holds: ASCII names, text and whole numbers."""
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False).encode()


def digest(raw):
    return "sha256:" + hashlib.sha256(raw).hexdigest()


def read(path, limit):
    info = os.lstat(path)
    if not stat.S_ISREG(info.st_mode) or info.st_size > limit:
        raise Refused(str(path) + " is not a regular file within its limit")
    with open(path, "rb") as f:
        if not os.path.samestat(info, os.fstat(f.fileno())):
            raise Refused("file changed before verification")
        data = f.read(limit + 1)
        if len(data) != info.st_size:
            raise Refused("file size changed during verification")
        return data


def valid_text(text):
    return (bool(text.strip()) and len(text.encode("utf-8", "replace")) <= 256
            and all(unicodedata.category(c) not in ("Cc", "Cf", "Cs", "Zl", "Zp") for c in text))


def valid_path(name):
    return len(name) <= MAX_PATH and re.fullmatch(
        r"[A-Za-z0-9][A-Za-z0-9._-]*(/[A-Za-z0-9][A-Za-z0-9._-]*)*", name)


def parse_key(raw):
    try:
        key = base64.b64decode(raw.strip(), validate=True)
    except ValueError:
        key = b""
    if len(key) != 32 or base64.b64encode(key) != raw.strip():
        raise Refused("a public key is 32 bytes in base64")
    return key


def inventory(bundle):
    found = {}
    total = 0
    entries = 0

    def inaccessible(error):
        raise Refused("cannot enumerate bundle") from error

    for folder, folders, files in os.walk(bundle, onerror=inaccessible):
        for name in folders + files:
            path = os.path.join(folder, name)
            rel = os.path.relpath(path, bundle).replace(os.sep, "/")
            if rel == "seal.json":
                continue
            entries += 1
            if entries > 2 * MAX_FILES:
                raise Refused("too many filesystem entries")
            mode = os.lstat(path).st_mode
            if not valid_path(rel) or not (stat.S_ISDIR(mode) or stat.S_ISREG(mode)):
                raise Refused("unexpected entry %r in the bundle" % rel)
            if stat.S_ISREG(mode):
                if len(found) >= MAX_FILES:
                    raise Refused("too many artifacts")
                raw = read(path, min(MAX_FILE, MAX_TOTAL - total))
                total += len(raw)
                found[rel] = {"path": rel, "sha256": digest(raw), "bytes": len(raw)}
    return found


def verify(bundle, trusted):
    """Returns the statement of a valid seal, and raises Refused otherwise."""
    if not stat.S_ISDIR(os.lstat(bundle).st_mode):
        raise Refused("a bundle is a folder")
    try:
        seal = json.loads(read(os.path.join(bundle, "seal.json"), 256 << 10).decode("utf-8"), object_pairs_hook=unique, parse_float=float, parse_constant=str)
    except (OSError, ValueError, RecursionError) as error:
        raise Refused("no readable seal in the bundle") from error
    fields(seal, {"version": str, "statement": dict, "signature": dict}, "the seal")
    s = fields(seal["statement"], {"version": str, "subject": dict, "verdict": str, "sealed_at": str, "tool": str, "artifacts": list}, "the statement")
    subject = fields(s["subject"], {"profile": str, "run_id": str, "repository": str, "commit": str}, "the subject")
    g = fields(seal["signature"], {"algorithm": str, "canonicalization": str, "public_key": str, "key_id": str, "value": str}, "the signature")
    if (seal["version"], s["version"], g["algorithm"], g["canonicalization"]) != ("argus.seal/v1", "argus.seal-statement/v1", "Ed25519", "RFC8785"):
        raise Refused("unsupported seal version or algorithm")
    try:
        if not re.fullmatch(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ", s["sealed_at"], re.ASCII):
            raise ValueError
        datetime.datetime.strptime(s["sealed_at"], "%Y-%m-%dT%H:%M:%SZ")
    except ValueError as error:
        raise Refused("invalid time") from error
    if not all(map(valid_text, [*subject.values(), s["verdict"], s["tool"]])) or not 0 < len(s["artifacts"]) <= MAX_FILES:
        raise Refused("incomplete statement")
    for a in s["artifacts"]:
        fields(a, {"path": str, "sha256": str, "bytes": int}, "an artifact")
        if (not valid_path(a["path"]) or not 0 <= a["bytes"] <= MAX_FILE
                or not re.fullmatch(r"sha256:[0-9a-f]{64}", a["sha256"])):
            raise Refused("invalid artifact in the statement")
    if sum(a["bytes"] for a in s["artifacts"]) > MAX_TOTAL:
        raise Refused("aggregate size exceeds the bundle limit")
    paths = [a["path"] for a in s["artifacts"]]
    if paths != sorted(set(paths)) or "seal.json" in paths:
        raise Refused("artifacts are not in order")
    key = trusted or parse_key(g["public_key"].encode("utf-8", "replace"))
    if g["public_key"] != base64.b64encode(key).decode() or g["key_id"] != digest(key):
        raise Refused("the seal was made with another key")
    try:
        signature = base64.b64decode(g["value"].encode("ascii"), validate=True)
    except ValueError:
        signature = b""
    if len(signature) != 64 or base64.b64encode(signature).decode() != g["value"]:
        raise Refused("invalid signature encoding")
    try:
        message = canonical(s)
    except UnicodeEncodeError as error:
        raise Refused("the statement is not Unicode text") from error
    if not ed25519(key, message, signature):
        raise Refused("signature does not match the statement")
    found = inventory(bundle)
    for a in s["artifacts"]:
        if found.pop(a["path"], None) != a:
            raise Refused(a["path"] + " is missing or was changed")
    for path in found:
        raise Refused(path + " is not in the seal")
    return s


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    trust = parser.add_mutually_exclusive_group(required=True)
    trust.add_argument("--trust", metavar="PUBLIC_KEY_FILE", help="the key that you got from the signer")
    trust.add_argument("--integrity-only", action="store_true", help="accept any signer")
    parser.add_argument("bundle", nargs="+")
    args = parser.parse_args()
    try:
        key = parse_key(read(args.trust, 4096)) if args.trust else None
    except (OSError, Refused) as error:
        print("REFUSED: --trust:", error)
        return 2
    bad = 0
    for bundle in args.bundle:
        try:
            s = verify(bundle, key)
            print("VALID   %-26s %s, sealed %s, %d files" % (s["verdict"], s["subject"]["profile"], s["sealed_at"], len(s["artifacts"])))
        except (OSError, Refused) as error:
            bad += 1
            print("REFUSED", os.path.basename(os.path.normpath(bundle)) + ":", error)
    if key is None:
        print("The signer was not checked: anyone could have sealed these files.")
    return 2 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
