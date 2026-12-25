#!/usr/bin/env python3
"""Downloads the part of a pinned repository that a profile reads.

    python3 fetch_source.py --profile crypto-notes/000010/quick --repository DIR

crypto-notes has 3.5 GB, and a profile needs a few folders of it. This makes a
clone without file contents and checks out the folders of the profile, and the
files of other notes that this note links to, since a check follows the links.
Run it again for another profile, and it adds what is missing.
"""
import argparse
import json
from pathlib import Path
import posixpath
import re
import subprocess
import sys
import urllib.parse

HERE = Path(__file__).resolve().parent.parent
LINK = re.compile(r"""\]\(<?([^)\s>#]+)|(?:src|href)=["']([^"'#]+)|^ *\[[^^\]]+\]: <?([^\s>#]+)""", re.M)


def find(name):
    for path in (HERE / "catalog/profiles").rglob("*.json"):
        profile = json.loads(path.read_text(encoding="utf-8"))
        if profile["id"] == name:
            return profile
    sys.exit("There is no profile %s. See: argus-verify list" % name)


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--profile", required=True)
    parser.add_argument("--repository", type=Path, required=True, help="the clone, which is made if it is not there")
    args = parser.parse_args()
    profile, clone = find(args.profile), args.repository

    def git(*command, lines=()):
        return subprocess.run(["git", "-C", str(clone), "-c", "advice.detachedHead=false", *command], input="".join(x + "\n" for x in lines), text=True, check=True, stdout=subprocess.PIPE).stdout

    if not (clone / ".git").is_dir():
        subprocess.run(["git", "clone", "-q", "--filter=blob:none", "--no-checkout", profile["repository"], str(clone)], check=True)
        git("sparse-checkout", "set", "--no-cone", "--stdin", lines=["/README.md", ".gitignore", ".gitattributes"])  # git status reads the last two everywhere
    git("sparse-checkout", "add", "--stdin", lines=["/%s/" % tree for tree in profile["trees"]])
    git("checkout", "-q", profile["commit"])

    blobs = set(git("ls-tree", "-r", "-z", "--name-only", "--full-tree", "HEAD").split("\0")) - {""}
    linked = set()
    for page in (clone / profile["folder"]).rglob("*.md"):
        at = page.parent.relative_to(clone).as_posix()
        for link in LINK.findall(page.read_text(encoding="utf-8", errors="replace")):
            target = posixpath.normpath(posixpath.join(at, urllib.parse.unquote(next(filter(None, link)))))
            if target in blobs:
                linked.add(target)
            elif target.startswith("notes/") and target + "/README.md" in blobs:
                linked.add(target + "/README.md")
            elif target.startswith("notes/") and (inside := sorted(b for b in blobs if b.startswith(target + "/"))):
                linked.add(inside[0])
    linked = {f for f in linked if not any(f.startswith(tree + "/") for tree in profile["trees"])}
    if linked:
        git("sparse-checkout", "add", "--stdin", lines=["/" + re.sub(r"([*?\[\\])", r"\\\1", f) for f in sorted(linked)])
    print("%s at %s: %d folders and %d linked files" % (profile["repository"], profile["commit"][:12], len(profile["trees"]), len(linked)))
    return 0


if __name__ == "__main__":
    sys.exit(main())
