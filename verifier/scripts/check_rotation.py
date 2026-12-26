#!/usr/bin/env python3
"""Use two ephemeral OpenSSL keys and disposable copies of a reader distribution."""
import argparse
import base64
from datetime import datetime, timedelta, timezone
import json
from pathlib import Path
import shutil
import subprocess
import tempfile

from verify_distribution import inspect, require
from verify_seal import digest


def openssl(*args):
    return subprocess.check_output(["openssl", *args], stderr=subprocess.DEVNULL,
                                   stdin=subprocess.DEVNULL, timeout=15)


def signer(path, start, end):
    openssl("genpkey", "-algorithm", "Ed25519", "-out", path)
    path.chmod(0o600)
    der = openssl("pkey", "-in", path, "-pubout", "-outform", "DER")
    require(len(der) == 44 and der[:12] == bytes.fromhex("302a300506032b6570032100"), "unexpected key format")
    pub = der[-32:]
    public = base64.b64encode(pub)
    path.with_suffix(".pub").write_bytes(public + b"\n")
    return {"public_key": public.decode(), "role": "release", "owner": "Disposable local test",
            "usage": "eligible", "fingerprint": digest(pub), "valid_from": start, "valid_until": end,
            "retired_at": None, "revoked_at": None, "replaced_by": None, "replaced_at": None}


def exercise(folder, commit, work):
    seed = inspect(folder, commit, unsigned=True)
    now = datetime.now(timezone.utc)
    def at(days):
        return (now + timedelta(days=days)).strftime("%Y-%m-%dT%H:%M:%SZ")
    a, b = work / "first", work / "second"
    early, replacement = signer(a, at(-3), at(30)), signer(b, at(-1), at(30))
    target = work / "copy"
    shutil.copytree(folder, target)
    sums = target / "SHA256SUMS"
    sig = target / "SHA256SUMS.sig"
    policy = work / "policy.json"

    def directory(rev, keys):
        raw = json.dumps(dict(version="argus.key-directory/v1", revision=rev,
                              effective_at=at(-2), refresh_by=at(2), keys=keys)).encode()
        policy.write_bytes(raw)
        return digest(raw)

    def signature(key):
        return openssl("pkeyutl", "-sign", "-rawin", "-inkey", key, "-in", sums)

    def check(identity, record, pin):
        return inspect(target, commit, key=identity.with_suffix(".pub"), fingerprint=record["fingerprint"],
                       policy=policy, policy_pin=pin)

    rejected = []
    def refuse(case, fn):
        try:
            fn()
        except (ValueError, subprocess.CalledProcessError):
            rejected.append(case)
            return
        raise ValueError("accepted " + case)

    original = directory("exercise-1", [early])
    first = signature(a)
    sig.write_bytes(first)
    require(check(a, early, original)["archive"] == seed["archive"], "first record changed")
    a.unlink()
    sig.unlink()
    refuse("lost_signer", lambda: signature(a))
    require(not sig.exists(), "signature emitted on loss")
    sig.write_bytes(first)
    require(check(a, early, original)["manifest"] == seed["manifest"], "lost historical evidence")
    replaced = dict(early, replaced_at=at(-1), replaced_by=replacement["fingerprint"])
    next_pin = directory("exercise-2", [replaced, replacement])
    refuse("stale_policy", lambda: check(a, early, original))
    refuse("retired_signer", lambda: check(a, early, next_pin))
    refuse("old_signature_new_identity", lambda: check(b, replacement, next_pin))
    emergency = directory("exercise-3", [dict(early, revoked_at=at(-1)), replacement])
    refuse("emergency_revocation", lambda: check(a, early, emergency))
    second = signature(b)
    sig.write_bytes(second)
    check(b, replacement, emergency)
    sig.write_bytes(second[:-1] + bytes([second[-1] ^ 1]))
    refuse("signature_changed", lambda: check(b, replacement, emergency))
    sig.write_bytes(second)
    original_sums = sums.read_bytes()
    for case, content in (("omitted", b"\n"), ("duplicate", original_sums * 2),
                          ("self_reference", (b"0" * 64) + b"  SHA256SUMS\n")):
        sums.write_bytes(content)
        sig.write_bytes(signature(b))
        refuse(case, lambda: check(b, replacement, emergency))
    sums.write_bytes(original_sums)
    sig.write_bytes(second)
    archive = next(target.glob("*.tar.gz"))
    with archive.open("ab") as dest:
        dest.write(b"changed")
    refuse("archive_changed", lambda: check(b, replacement, emergency))
    require(inspect(folder, commit, unsigned=True) == seed, "changed input distribution")
    return {"outcome": "PASS", "kind": "DISPOSABLE_REHEARSAL", "production_signature": False,
            "manifest": seed["manifest"], "commit": commit, "old_record_reverified": True,
            "replacement_verified": True, "refusals": rejected}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--directory", type=Path, required=True)
    p.add_argument("--commit", required=True)
    args = p.parse_args()
    with tempfile.TemporaryDirectory() as scratch:
        print(json.dumps(exercise(args.directory, args.commit, Path(scratch)), sort_keys=True))


if __name__ == "__main__":
    main()
