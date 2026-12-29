#!/usr/bin/env python3
"""Maintain approved, read-only snapshots offline. A copy never activates itself."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

# -I excludes even the script directory. Import only from this installed tool set.
if sys.flags.isolated:
    sys.path.insert(0, str(Path(__file__).resolve().parent))

import snapshot
from snapshot import PIN, encode, read, require, sha
from verify_seal import Refused, unique


def approve(path, identity, verifier):
    require(isinstance(identity, str) and PIN.fullmatch(identity), "manifest id")
    require(path.stat().st_uid in (0, os.geteuid()) and not path.stat().st_mode & 0o022, "policy owner")
    policy = json.loads(read(path, 1 << 20), object_pairs_hook=unique)
    require(set(policy) == {"version", "allow", "withdrawn"} and
            policy["version"] == "argus.reader-approval/v1", "policy format")
    allowed, withdrawn = policy["allow"], policy["withdrawn"]
    require(type(allowed) is dict and type(withdrawn) is list and
            all(PIN.fullmatch(x) for x in [*allowed, *allowed.values(), *withdrawn]), "policy fields")
    require(identity not in withdrawn and identity in allowed, "approval unavailable")
    require(sha(read(verifier, 128 << 20)) == allowed[identity], "unapproved executable")


def validate(store, identity, verifier, key, policy):
    approve(policy, identity, verifier)
    directory = store / identity
    require(directory.is_dir() and not directory.is_symlink(), "snapshot directory")
    require((directory / "bundles").is_dir() and not (directory / "bundles").is_symlink(), "bundle directory")
    raw = read(directory / "manifest.json", 2 << 20)
    require(sha(raw) == identity and raw == encode(snapshot.index(directory, verifier, key)), "snapshot mismatch")
    return directory


def configuration(directory):
    settings = json.loads(snapshot.TEMPLATE.read_bytes(), object_pairs_hook=unique)
    require(settings["mode"] == "read-only" and settings["listen"] == "127.0.0.1:8402" and
            settings["public_url"] == "http://127.0.0.1:8402" and not settings["origins"], "reader settings")
    settings.update(ledger=str(directory), trust=str(directory / "ledger.pub"),
                    snapshot_sha256=sha(read(directory / "ledger.json", 16 << 20)))
    return encode(settings)


def transfer(source, dest, identity, verifier, key, policy):
    # Regenerate only the signed inventory. Never copy config, approvals, order state or secrets.
    require(not source.is_relative_to(dest) and not dest.is_relative_to(source), "overlap")
    require(dest.resolve() == dest and not os.path.lexists(dest), "fresh destination required")
    parent = dest.parent
    require(parent.stat().st_uid == os.geteuid() and not parent.stat().st_mode & 0o022, "private parent")
    directory = validate(source, identity, verifier, key, policy)
    with snapshot.locked(parent):
        with tempfile.TemporaryDirectory(dir=parent) as temp:
            candidate = Path(temp) / "store"
            candidate.mkdir(mode=0o700)
            actual = snapshot.stage(candidate, directory / "bundles", verifier, key)
            require(actual == identity, "changed identity")
            validate(candidate, identity, verifier, key, policy)
            require(not os.path.lexists(dest), "destination exists")
            candidate.rename(dest)
            snapshot.sync(parent)


def manage(source, verifier, key, policy, identity=None, dest=None):
    require(source.resolve() == source and source.is_dir() and not source.stat().st_mode & 0o022, "source")
    if identity is None:
        require(dest is None, "missing manifest")
        pointer = read(source / "current.json", 65536)
        identity = Path(json.loads(pointer, object_pairs_hook=unique)["ledger"]).name
        directory = validate(source, identity, verifier, key, policy)
        require(pointer == configuration(directory), "changed configuration")
    elif dest is not None:
        transfer(source, dest, identity, verifier, key, policy)
    else:
        with snapshot.locked(source):
            directory = validate(source, identity, verifier, key, policy)
            snapshot.activate(source, configuration(directory))
    return identity


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    for field in ("source", "verifier", "trust", "policy"):
        parser.add_argument("--" + field, type=Path, required=True)
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument("--check", action="store_true")
    action.add_argument("--activate", metavar="MANIFEST_SHA256")
    action.add_argument("--copy", metavar="MANIFEST_SHA256")
    parser.add_argument("--destination", type=Path)
    args = parser.parse_args()
    if (args.copy is None) != (args.destination is None):
        parser.error("--copy requires --destination and vice versa")
    os.umask(0o077)
    try:
        with open(os.devnull, "w") as sink:
            # Subprocess errors may include private paths. Only emit the final safe status.
            os.dup2(sink.fileno(), 2)
            identity = manage(args.source.absolute(), args.verifier.absolute(), args.trust.absolute(),
                              args.policy.absolute(), args.copy if args.copy is not None else args.activate,
                              args.destination.absolute() if args.destination else None)
    except (OSError, subprocess.SubprocessError, Refused, ValueError, TypeError, KeyError, RecursionError):
        print(json.dumps({"status": "REFUSED", "reason": "reader_store_precondition_failed"}))
        return 2
    print(json.dumps({"status": "PASS", "manifest_sha256": identity}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
