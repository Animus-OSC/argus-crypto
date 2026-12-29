#!/usr/bin/env python3
"""Inspect one immutable reader kit before extraction. No signing or network access."""
import argparse
from datetime import datetime, timezone
import gzip
import hashlib
import io
import json
from pathlib import Path
import re
import sys
import tarfile

import trust_status
from verify_seal import Refused, digest, ed25519, parse_key, read, unique

MIB = 1 << 20


def require(ok, message):
    if not ok:
        raise ValueError(message)


def inventory(raw, commit):
    """Stream regular files once. Never create paths named by a distribution."""
    files, metadata = {}, {}
    budget = 96 * MIB
    with gzip.GzipFile(fileobj=io.BytesIO(raw)) as gz:
        plain = gz.read(100 * MIB + 1)
    require(len(plain) <= 100 * MIB, "expanded archive too large")
    with tarfile.open(fileobj=io.BytesIO(plain), mode="r:") as archive:
        for part in archive:
            name = part.name.removeprefix("argus-reader/")
            require(name != part.name and re.fullmatch(r"[a-zA-Z0-9_./+-]{1,512}", name)
                    and all(s not in ("", ".", "..") for s in name.split("/")),
                    "unexpected archive path")
            require(part.type in (tarfile.REGTYPE, tarfile.AREGTYPE) and not part.issparse()
                    and name not in files and len(files) < 4096
                    and 0 <= part.size <= min(budget, 32 * MIB), "invalid archive entry")
            require(part.mode == (0o755 if name == "argus-verify" else 0o644)
                    and part.uid == part.gid == part.mtime == 0, "unexpected metadata")
            budget -= part.size
            body = archive.extractfile(part).read(part.size + 1)
            require(len(body) == part.size, "incomplete member")
            files[name] = hashlib.sha256(body).hexdigest()
            if name in ("CONTENTS.sha256", "build.json", "catalog.json", "sbom.cdx.json"):
                metadata[name] = body
        require(len(plain) >= archive.offset + 1024 and not any(plain[archive.offset:]),
                "missing terminator or trailing tar data")
    manifest = metadata["CONTENTS.sha256"]
    del files["CONTENTS.sha256"]
    expected = "".join(f"{files[k]}  {k}\n" for k in sorted(files, key=lambda k: k.split("/"))).encode()
    require(manifest == expected, "inner manifest does not enumerate the exact files")
    require({"README.md", "index.html", "ledger/LEDGER.md", "ledger/ledger.pub", "LICENSE", "NOTICE",
             "verifier/scripts/verify_seal.py"} <= files.keys(), "missing reader materials")
    build, catalog, sbom = (json.loads(metadata[k], object_pairs_hook=unique)
                            for k in ("build.json", "catalog.json", "sbom.cdx.json"))
    require(build["version"] == "argus.reader-kit/v1" and build["build"]["revision"] == commit
            and build["build"]["modified"] is False and build["target"] == "linux/amd64/v1"
            and build["source"] == "https://github.com/Animus-OSC/argus-crypto/tree/" + commit
            and build["binary_sha256"] == files["argus-verify"]
            and build["reference_ledger_sha256"] == files["ledger/ledger.json"]
            and build["catalog"] == catalog["digest"]
            and sbom["metadata"]["component"]["version"] == build["build"]["version"] + "+" + commit[:12],
            "build identity mismatch")
    return len(files), build["binary_sha256"]


def inspect(folder, commit, *, key=None, fingerprint=None, policy=None, policy_pin=None, unsigned=False):
    require(re.fullmatch("[0-9a-f]{40}", commit), "full source commit required")
    require(not folder.is_symlink() and folder.is_dir(), "use a dedicated distribution folder")
    name = f"argus-reader-linux-amd64-{commit[:12]}.tar.gz"
    expected = {name, "SHA256SUMS"}
    if not unsigned:
        expected.add("SHA256SUMS.sig")
    require({f.name for f in folder.iterdir()} == expected, "missing or extra distribution file")
    sums = read(folder / "SHA256SUMS", 4096)
    if unsigned:
        require(all(v is None for v in (key, fingerprint, policy, policy_pin)),
                "unsigned inspection cannot supply trust parameters")
    else:
        require(all((key, fingerprint, policy, policy_pin)), "separate signer and policy pins required")
        trusted = parse_key(read(key, 4096))
        require(digest(trusted) == fingerprint, "wrong publisher")
        active = trust_status.read_policy(policy, policy_pin)
        now = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
        decision = trust_status.decide(active, fingerprint, "release", now, "observation")
        require(decision["decision"] == "AUTHORIZED_BY_POLICY", "issuer unavailable or unauthorized")
        require(ed25519(trusted, sums, read(folder / "SHA256SUMS.sig", 64)), "invalid detached signature")
    payload = read(folder / name, 64 * MIB)
    require(sums == f"{hashlib.sha256(payload).hexdigest()}  {name}\n".encode(), "archive inventory mismatch")
    count, binary = inventory(payload, commit)
    return {"version": "argus.distribution-check/v1", "commit": commit, "manifest": digest(sums),
            "fingerprint": fingerprint, "archive": digest(payload), "files": count, "binary_sha256": binary,
            "integrity": "PASS", "publisher": "UNCHECKED" if unsigned else "AUTHORIZED_BY_POLICY",
            "release_approval": "NOT_EVALUATED"}


def main():
    p = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    p.add_argument("--directory", type=Path, required=True)
    p.add_argument("--commit", required=True)
    p.add_argument("--key", type=Path)
    p.add_argument("--fingerprint")
    p.add_argument("--policy", type=Path)
    p.add_argument("--policy-sha256")
    p.add_argument("--inspect-unsigned", action="store_true")
    a = p.parse_args()
    try:
        result = inspect(a.directory, a.commit, key=a.key, fingerprint=a.fingerprint,
                         policy=a.policy, policy_pin=a.policy_sha256, unsigned=a.inspect_unsigned)
    except (Refused, OSError, ValueError, KeyError, EOFError, tarfile.TarError,
            OverflowError, TypeError, RecursionError) as e:
        print(json.dumps({"integrity": "REFUSED", "reason": type(e).__name__}))
        return 2
    print(json.dumps(result, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
