#!/usr/bin/env python3
"""Prepare and select immutable snapshots for the read-only gateway on Linux."""
import argparse
import contextlib
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

from verify_seal import digest, parse_key, read, Refused, verify

TEMPLATE = Path(__file__).resolve().parents[1] / "deploy/read-only.json"
PIN = re.compile(r"[0-9a-f]{64}")
MAX_SNAPSHOT = 64 << 20


def require(condition, message):
    if not condition:
        raise ValueError(message)


def encode(value):
    return (json.dumps(value, sort_keys=True, indent=2) + "\n").encode()


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def copy_bundle(source, target, public, budget):
    require(source.is_dir() and not source.is_symlink() and
            re.fullmatch("[A-Za-z0-9][A-Za-z0-9._-]*", source.name), "invalid bundle folder")
    statement = verify(source, public)
    target.mkdir()
    for name, limit in [("seal.json", 256 << 10)] + [(a["path"], a["bytes"]) for a in statement["artifacts"]]:
        data = read(source / name, min(limit, budget))
        budget -= len(data)
        path = target / name
        path.parent.mkdir(parents=True, exist_ok=True)
        with path.open("xb") as handle:
            handle.write(data)
    verify(target, public)
    return budget


def command(verifier, *args):
    result = subprocess.run([verifier, *args], check=True, timeout=120, stdout=subprocess.PIPE)
    return result.stdout


def index(directory, verifier, trusted):
    key = read(trusted, 4096)
    public = parse_key(key)
    require(read(directory / "ledger.pub", 4096) == key, "trust root changed")
    command(verifier, "ledger", "--bundles", directory / "bundles", "--trust", trusted,
            "--output", directory, "--check")
    raw = read(directory / "ledger.json", 16 << 20)
    view = json.loads(raw)
    catalog = json.loads(command(verifier, "--json", "list"))
    require(catalog["build"]["modified"] is False and catalog["build"]["revision"] != "unknown",
            "use a clean verifier with source identity")
    require(view["signer"] == digest(public), "signer does not match approval")
    return {"version": "argus.snapshot/v1", "repository": view["repository"],
            "commit": view["commit"], "producer": view["tool"], "renderer": view["version"],
            "policy": "single-source-single-producer/v1", "signer": view["signer"],
            "build": catalog["build"], "catalog": catalog["data"]["digest"],
            "ledger_sha256": sha(raw), "markdown_sha256": sha(read(directory / "LEDGER.md", 32 << 20)),
            "bundles": {entry["profile"]: entry["seal_sha256"] for entry in view["entries"]}}


def sync(path):
    fd = os.open(path, os.O_RDONLY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


@contextlib.contextmanager
def locked(store):
    store.mkdir(mode=0o700, parents=True, exist_ok=True)
    require(not store.is_symlink() and store.stat().st_uid == os.geteuid()
            and store.stat().st_mode & 0o022 == 0, "use a private operator-owned store")
    fd = os.open(store, os.O_DIRECTORY | os.O_RDONLY)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX)
        yield
    finally:
        os.close(fd)


def stage(store, source, verifier, trusted):
    require(source.is_dir() and not source.is_symlink(), "expected the folder of bundles")
    require(not store.resolve().is_relative_to(source.resolve()), "store overlaps source")
    public = parse_key(read(trusted, 4096))
    with tempfile.TemporaryDirectory(dir=store) as temp:
        dest = Path(temp) / "snapshot"
        (dest / "bundles").mkdir(parents=True)
        budget = MAX_SNAPSHOT
        for bundle in sorted(source.iterdir()):
            budget = copy_bundle(bundle, dest / "bundles" / bundle.name, public, budget)
        shutil.copyfile(trusted, dest / "ledger.pub")
        command(verifier, "ledger", "--bundles", dest / "bundles", "--trust", trusted,
                "--output", dest)
        manifest = encode(index(dest, verifier, trusted))
        identity = sha(manifest)
        (dest / "manifest.json").write_bytes(manifest)
        for current, _, names in os.walk(dest, topdown=False):
            for name in names:
                sync(Path(current) / name)
            sync(current)
        target = store / identity
        require(not os.path.lexists(target), "snapshot already staged as " + identity)
        dest.rename(target)
        sync(store)
    return identity


def select(store, identity, verifier, trusted):
    require(PIN.fullmatch(identity), "expected an approved manifest digest")
    dest = store / identity
    require(dest.is_dir() and not dest.is_symlink(), "unknown snapshot")
    raw = read(dest / "manifest.json", 2 << 20)
    require(sha(raw) == identity and raw == encode(index(dest, verifier, trusted)),
            "snapshot, verifier or catalog changed")
    settings = json.loads(TEMPLATE.read_bytes())
    require(settings["mode"] == "read-only", "unexpected template mode")
    settings.update(ledger=str(dest), trust=str(dest / "ledger.pub"),
                    snapshot_sha256=json.loads(raw)["ledger_sha256"])
    activate(store, encode(settings))


def activate(store, body):
    # The pointer always names an immutable directory, never a half-written pair.
    with tempfile.TemporaryDirectory(dir=store) as temp:
        path = Path(temp) / "verified.json"
        path.write_bytes(body)
        sync(path)
        os.replace(path, store / "current.json")
        sync(store)


def main():
    p = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    p.add_argument("--store", type=Path, required=True)
    p.add_argument("--trust", type=Path, required=True, help="trusted offline public key")
    p.add_argument("--verifier", type=Path, required=True, help="independently trusted executable")
    action = p.add_mutually_exclusive_group(required=True)
    action.add_argument("--stage", type=Path, metavar="BUNDLES")
    action.add_argument("--select", metavar="MANIFEST_SHA256")
    args = p.parse_args()
    store, verifier, trusted = args.store.absolute(), args.verifier.absolute(), args.trust.absolute()
    with locked(store):
        if args.stage:
            print(stage(store, args.stage.absolute(), verifier, trusted))
        else:
            select(store, args.select, verifier, trusted)
            print(store / "current.json")


if __name__ == "__main__":
    try:
        main()
    except (OSError, subprocess.SubprocessError, ValueError, KeyError, Refused) as exc:
        sys.exit("BLOCKED: " + str(exc))
