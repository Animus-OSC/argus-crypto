#!/usr/bin/env python3
"""Pins the profiles of the catalog to a commit of their repository.

usage: pin_profiles.py --repository DIR [--check] [PROFILE.json ...]

It fills in what can be computed: the commit, the Git trees, the line of each
quote and the digests of the reviewed scripts. It never edits a claim, a rule or
a count. When a quote no longer occurs on exactly one line of its file, or a
scan finds another number of places, a person has to review the profile again.
With --check nothing is written, and the exit code is 1 if a pin is stale.
"""
import argparse
import hashlib
import json
import pathlib
import subprocess
import sys

CATALOG = pathlib.Path(__file__).resolve().parent.parent / "catalog"


def git(repository, *args):
    command = ["git", "-c", "safe.directory=*", "-C", repository, *args]
    return subprocess.run(command, check=True, capture_output=True, text=True).stdout


def locate(repository, quote, cache):
    name = quote["file"]
    if name not in cache:
        cache[name] = git(repository, "show", f"HEAD:{name}").splitlines()
    found = [i for i, line in enumerate(cache[name], 1) if quote["text"] in line]
    if len(found) != 1:
        raise SystemExit(f"{name}: {len(found)} lines hold {quote['text']!r}")
    quote["line"] = found[0]


def pin(profile, repository, cache):
    profile["commit"] = git(repository, "rev-parse", "HEAD").strip()
    for folder in profile["trees"]:
        profile["trees"][folder] = git(repository, "rev-parse", f"HEAD:{folder}").strip()
    for claim in profile["claims"]:
        locate(repository, claim["quote"], cache)
        if claim["limit"]:
            locate(repository, claim["limit"], cache)
    script = profile["runner"]["script"]
    if script:
        raw = (CATALOG / "scripts" / script).read_bytes()
        profile["runner"]["script_sha256"] = "sha256:" + hashlib.sha256(raw).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--repository", required=True)
    parser.add_argument("--check", action="store_true")
    parser.add_argument("profiles", nargs="*", type=pathlib.Path)
    options = parser.parse_args()
    stale, cache = [], {}
    for path in options.profiles or sorted((CATALOG / "profiles").rglob("*.json")):
        old = path.read_text(encoding="utf-8")
        profile = json.loads(old)
        pin(profile, options.repository, cache)
        new = json.dumps(profile, ensure_ascii=False, indent=2) + "\n"
        if new != old:
            stale.append(path.name)
            if not options.check:
                path.write_text(new, encoding="utf-8")
    print(f"{len(stale)} profiles {'are stale' if options.check else 'written'}" + (": " + ", ".join(stale) if stale else ""))
    return 1 if options.check and stale else 0


if __name__ == "__main__":
    sys.exit(main())
