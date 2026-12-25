#!/usr/bin/env python3
"""Builds the folder of toolchains that argus-verify runs with.

    python3 toolchains.py --tools DIR NAME...
    python3 toolchains.py --tools DIR --profile crypto-notes/000006/quick [--repository crypto-notes]
    python3 toolchains.py --list

Every download is pinned by its SHA-256 in toolchains.json, and nothing that was
downloaded is started, except cargo, which fetches the crates that the lock files
of the notes name. Nothing is installed outside DIR. Python's standard library
is enough; Lean's archive also needs the program zstd.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import urllib.request
import zipfile

HERE = Path(__file__).resolve().parent.parent
MATHLIB = "mathlib-d13f23b7"
ABOUT_MATHLIB = """%s is Mathlib with its build cache, 7 GB that only Mathlib's own program can fetch:
  git clone https://github.com/leanprover-community/mathlib4 %s && cd %s
  git checkout d13f23b723b8a846827a245b89c10fc7d3f11612 && PATH=%s/lean-4.34.1/bin:$PATH lake exe cache get"""


def fetch(item, folder):
    path = Path(folder) / Path(item["url"]).name
    request = urllib.request.Request(item["url"], headers={"User-Agent": "argus-verify-toolchains"})
    digest = hashlib.sha256()
    with urllib.request.urlopen(request, timeout=60) as source, open(path, "xb") as out:
        while block := source.read(1 << 20):
            digest.update(block)
            out.write(block)
    if digest.hexdigest() != item["sha256"]:
        path.unlink()
        sys.exit("%s has the SHA-256 %s and not the pinned one" % (item["url"], digest.hexdigest()))
    return path


def unpack(path, to):
    to.mkdir()
    if path.suffix == ".zst":
        subprocess.run(["tar", "--use-compress-program=zstd -d", "--no-same-owner", "-xf", str(path), "-C", str(to)], check=True)
        return
    with tarfile.open(path) as archive:
        archive.extractall(to, filter="data")


def merge(source, to):
    for folder, _, names in os.walk(source):
        there = to / Path(folder).relative_to(source)
        there.mkdir(parents=True, exist_ok=True)
        for name in names:
            if Path(folder) != source or name != "manifest.in":
                os.replace(Path(folder) / name, there / name)


def build(name, tool, tools, repository, work):
    new = work / "new"
    files = [fetch(item, work) for item in tool["files"]]
    if tool["kind"] == "archive":
        unpack(files[0], work / "x")
        os.replace(work / "x" / tool["top"], new)
    elif tool["kind"] == "rust":  # what install.sh of the archive does
        new.mkdir()
        for i, path in enumerate(files):
            unpack(path, work / str(i))
            top = next((work / str(i)).iterdir())
            for part in (top / "components").read_text().split():
                if not part.startswith(("rust-docs", "rust-analyzer", "llvm-", "rustc-docs")):
                    merge(top / part, new)
    elif tool["kind"] == "programs":
        unpack(files[0], work / "x")
        (new / "bin").mkdir(parents=True)
        for program in tool["keep"]:
            os.replace(next((work / "x").rglob(program)), new / "bin" / program)
    elif tool["kind"] == "program":
        (new / "bin").mkdir(parents=True)
        os.replace(files[0], new / "bin" / tool["name"])
        (new / "bin" / tool["name"]).chmod(0o755)
    elif tool["kind"] == "python":
        site = new / "lib" / ("python" + tool["python"]) / "site-packages"
        site.mkdir(parents=True)
        (new / "bin").mkdir()
        for link in ("python3", "python", "python" + tool["python"]):
            (new / "bin" / link).symlink_to("/usr/bin/python" + tool["python"])
        (new / "pyvenv.cfg").write_text("home = /usr/bin\ninclude-system-site-packages = false\nversion = %s\n" % tool["python"])
        for path in files:
            with zipfile.ZipFile(path) as wheel:
                wheel.extractall(site)
            for data in site.glob("*.data"):
                for part in ("purelib", "platlib"):
                    if (data / part).is_dir():
                        merge(data / part, site)
        (new / "packages.txt").write_text("".join(sorted(p.name + "\n" for p in files)))
    else:
        rust = tools / tool["rust"]
        if repository is None or not rust.is_dir():
            sys.exit("crates needs --repository and %s" % tool["rust"])
        new.mkdir()
        for project in tool["projects"]:
            manifest = repository / project / "Cargo.toml"
            if not manifest.is_file():
                print("  no", project, "in the repository, so its crates are left out")
                continue
            subprocess.run([str(rust / "bin/cargo"), "fetch", "--locked", "--manifest-path", str(manifest)], check=True,
                           env={"PATH": str(rust / "bin") + ":/usr/bin:/bin", "HOME": str(work), "CARGO_HOME": str(new)})
    os.replace(new, tools / name)


def main():
    catalog = json.loads((HERE / "toolchains.json").read_text())["tools"]
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--tools", type=Path, help="the folder to fill")
    parser.add_argument("--profile", help="take what this profile needs")
    parser.add_argument("--repository", type=Path, help="the checkout of crypto-notes, for its crates")
    parser.add_argument("--list", action="store_true")
    parser.add_argument("name", nargs="*")
    args = parser.parse_args()
    if args.list:
        for name, tool in catalog.items():
            print("%-24s %d files" % (name, len(tool["files"])))
        return 0
    names = list(args.name)
    if args.profile:
        for path in (HERE / "catalog/profiles").rglob("*.json"):
            profile = json.loads(path.read_text())
            if profile["id"] == args.profile:
                names += profile["runner"]["tools"] or []
                break
        else:
            sys.exit("no such profile")
    if args.tools is None:
        parser.error("--tools is required")
    args.tools.mkdir(parents=True, exist_ok=True)
    tools, missing = args.tools.resolve(), []
    if "crates" in names and not any(n.startswith("rust-1.99.1") for n in names):
        names.insert(0, catalog["crates"]["rust"])
    for name in sorted(dict.fromkeys(names), key=lambda n: n == "crates"):
        if (tools / name).exists():
            print(name, "is there")
        elif name == MATHLIB:
            missing.append(ABOUT_MATHLIB % (name, tools / name, tools / name, tools))
        elif name not in catalog:
            sys.exit("no pinned download for " + name)
        else:
            print(name, flush=True)
            work = Path(tempfile.mkdtemp(prefix=".new-", dir=tools))
            try:
                build(name, catalog[name], tools, args.repository and args.repository.resolve(), work)
            finally:
                shutil.rmtree(work, ignore_errors=True)
    print("\n".join(missing) or "ready")
    return 2 if missing else 0


if __name__ == "__main__":
    sys.exit(main())
