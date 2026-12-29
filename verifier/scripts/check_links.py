#!/usr/bin/env python3
"""Check local documentation links and installed reader contents without network access."""
import argparse
import hashlib
import html
from html.parser import HTMLParser
import json
import os
from pathlib import Path
import re
import sys
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[2]
COMMON = """README.md LICENSE NOTICE ledger/LEDGER.md ledger/ledger.json ledger/ledger.pub
docs/REFERENCE-CATALOG.md docs/OFFLINE-EVIDENCE.md docs/READER-KIT.md docs/SNAPSHOTS.md
docs/KEY-STATUS.md docs/READER-OPERATIONS.md verifier/cmd/argus-verify/README.md
verifier/deploy/READ-ONLY.md verifier/deploy/SIMULATED-ORDERS.md verifier/deploy/read-only.json
verifier/deploy/Caddyfile.reader verifier/deploy/argus-reader.service verifier/scripts/reader_store.py
verifier/scripts/verify_seal.py verifier/scripts/trust_status.py verifier/scripts/check_reference.py
verifier/scripts/gateway_client.py verifier/scripts/snapshot.py verifier/scripts/compare_runs.py
verifier/ledger/reference-v1.json verifier/ledger/keys-v1.json verifier/go.mod verifier/go.sum""".split()
SOURCE = """assets/argus-crypto.webp docs/ACCEPTANCE.md docs/AGENT-TASKS.md docs/BUILD-AND-TEST.md
docs/CRYPTO-VERIFIER-SPEC.md docs/IMPLEMENTATION.md docs/REPRODUCE-READER.md verifier/README.md ledger/REPRODUCE.md
verifier/deploy/README.md witnesses/README.md""".split()
KIT = "argus-verify build.json catalog.json sbom.cdx.json index.html CONTENTS.sha256".split()


class Page(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links = []
        self.ids = set()

    def handle_starttag(self, tag, attrs):
        for key, value in attrs:
            if value and key in ("href", "src"):
                self.links.append((self.getpos()[0], value))
            if value and (key == "id" or (key == "name" and tag == "a")):
                self.ids.add(value)


def parse(path):
    page = Page()
    text = path.read_text(encoding="utf-8")
    if path.suffix == ".html":
        page.feed(text)
        return page
    # This project uses inline Markdown links, ATX headings and inline HTML.
    fence = None
    for number, raw in enumerate(text.splitlines(), 1):
        if fence:
            if re.fullmatch(r" {0,3}" + fence[0] + "{%d,}" % len(fence) + r"\s*", raw):
                fence = None
            page.feed("\n")
            continue
        mark = re.match(r"^ {0,3}(`{3,}|~{3,})", raw)
        if mark:
            fence = mark[1]
            page.feed("\n")
            continue
        title = re.match(r"^ {0,3}#{1,6}\s+(.+)", raw)
        if title:
            label = re.sub(r"\[([^]]+)\]\([^)]+\)", r"\1", title[1])
            label = html.unescape(re.sub(r"<[^>]+>", "", label)).strip().lower()
            base = "".join(c for c in label if c.isalnum() or c in " -_").replace(" ", "-")
            slug, i = base, 0
            while slug in page.ids:
                i += 1
                slug = f"{base}-{i}"
            page.ids.add(slug)
        line = re.sub(r"(`+).*?\1", "", raw)
        for target in re.findall(r"(?<!\\)\[[^\]]*\]\(\s*<?([^\s)>]+)>?(?:\s+\"[^\"]*\")?\s*\)", line):
            page.links.append((number, html.unescape(target)))
        page.feed(line + "\n")
    return page


def inventory(root):
    listed = set()
    for line in (root / "CONTENTS.sha256").read_text().splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  (.+)", line)
        if not match or match[2] in listed:
            raise ValueError("invalid or duplicate inventory row")
        name = match[2]
        path = root / name
        if not path.is_relative_to(root) or path.resolve() != path or not path.is_file():
            raise ValueError("invalid inventory path")
        with path.open("rb") as stream:
            if hashlib.file_digest(stream, "sha256").hexdigest() != match[1]:
                raise ValueError("changed kit file")
        listed.add(name)
    present = set()
    for path in root.rglob("*"):
        if path.is_symlink() or not (path.is_dir() or path.is_file()):
            raise ValueError("unexpected file type")
        if path.is_file():
            present.add(str(path.relative_to(root)))
    if listed | {"CONTENTS.sha256"} != present or not os.access(root / "argus-verify", os.X_OK):
        raise ValueError("kit inventory or executable permission mismatch")
    return len(listed)


def validate(root, kit=False):
    pages, errors = {}, []
    local = external = fragments = 0
    for name in COMMON + (KIT if kit else SOURCE):
        path = root / name
        if not path.is_file() or path.resolve() != path or not path.stat().st_size:
            errors.append(f"missing or invalid file {name}")
    for pattern in ("README.md", "docs/**/*.md", "ledger/*.md", "verifier/README.md",
                    "verifier/deploy/*.md", "verifier/cmd/*/*.md", "witnesses/README.md",
                    ".github/ISSUE_TEMPLATE/*.md", "index.html"):
        for path in root.glob(pattern):
            if path.resolve() != path or not path.is_file():
                raise ValueError("invalid document location")
            pages[path] = parse(path)
    for path, page in pages.items():
        for line, url in page.links:
            parts = urlsplit(url)
            if parts.scheme in ("https", "http") and parts.netloc:
                external += 1
                continue
            name = unquote(parts.path)
            dest = Path(os.path.abspath(path.parent / name)) if name else path
            error = None
            if (parts.scheme or parts.netloc or Path(name).is_absolute() or not dest.is_relative_to(root)
                    or dest.resolve() != dest or not (dest.is_file() or dest.is_dir())):
                error = "missing or unsafe target"
            elif parts.fragment:
                fragments += 1
                if dest.is_dir():
                    dest /= "README.md"
                if dest not in pages or unquote(parts.fragment) not in pages[dest].ids:
                    error = "unknown anchor"
            if error:
                errors.append(f"{path.relative_to(root)}:{line} {error} {url}")
            local += 1
    if not local or not fragments:
        errors.append("empty local navigation or anchor set")
    return dict(status="FAIL" if errors else "PASS", mode="kit" if kit else "source",
                documents=len(pages), links=local, fragments=fragments,
                external_unchecked=external, errors=errors[:30], total_errors=len(errors),
                inventory_files=inventory(root) if kit and not errors else None)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--kit", type=Path, help="freshly unpacked argus-reader directory")
    args = parser.parse_args()
    try:
        result = validate((args.kit or ROOT).resolve(strict=True), args.kit is not None)
    except (OSError, ValueError, RuntimeError) as exc:
        result = {"status": "FAIL", "reason": str(exc)}
    print(json.dumps(result, indent=2))
    return 0 if result["status"] == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
