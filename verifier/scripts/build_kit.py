#!/usr/bin/env python3
"""Build an unsigned, reproducible Linux reader kit. Never sign, upload or publish."""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import platform
import shutil
import subprocess
import sys
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[2]
MODULE = ROOT / "verifier"
BUILD = ["go", "build", "-mod=readonly", "-buildvcs=true", "-trimpath"]
ENV = {**os.environ, "GOTOOLCHAIN": "local", "CGO_ENABLED": "0", "GOPROXY": "off",
       "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOWORK": "off", "GOFLAGS": ""}
PREFIX = "argus-reader"
ASSETS = ["LICENSE", "NOTICE", "docs/REFERENCE-CATALOG.md", "docs/OFFLINE-EVIDENCE.md",
          "docs/SNAPSHOTS.md", "docs/READER-KIT.md", "docs/KEY-STATUS.md",
          "verifier/ledger/reference-v1.json", "verifier/ledger/keys-v1.json",
          "verifier/deploy/READ-ONLY.md", "verifier/deploy/SIMULATED-ORDERS.md", "verifier/deploy/PRIVACY.md",
          "verifier/deploy/read-only.json", "docs/HISTORY.md", "docs/READER-OPERATIONS.md",
          "verifier/deploy/Caddyfile.reader", "verifier/deploy/argus-reader.service",
          "verifier/scripts/ledger_view.html",
          "verifier/cmd/argus-verify/README.md", "verifier/go.mod", "verifier/go.sum",
          "verifier/schemas", "verifier/catalog/profiles", "verifier/catalog/scripts",
          "ledger/bundles", "ledger/ledger.json", "ledger/LEDGER.md", "ledger/ledger.pub"]
ASSETS += ["verifier/scripts/" + name + ".py" for name in
           ("snapshot", "verify_seal", "trust_status", "check_reference", "check_schemas", "compare_runs", "gateway_client",
            "ledger_history", "witness_index", "render_ledger", "reader_store", "verify_distribution")]


def run(args, cwd=MODULE):
    return subprocess.check_output(args, cwd=cwd, env=ENV, text=True).strip()


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def write(path, obj):
    path.write_text(json.dumps(obj, sort_keys=True, indent=2) + "\n")


def ensure(ok, why):
    if not ok:
        raise ValueError(why)


def materials(stage, revision):
    names = run(["git", "ls-files", "--", *ASSETS], ROOT).splitlines()
    for item in ASSETS:
        ensure(any(x == item or x.startswith(item + "/") for x in names), "missing " + item)
    for name in names:
        src = ROOT / name
        ensure(src.is_file() and not src.is_symlink(), "expected ordinary file " + name)
        dest = stage / name
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(src, dest)
    shutil.copyfile(ROOT / "docs/REPRODUCE-READER.md", stage / "ledger/REPRODUCE.md")
    guide = (stage / "docs/READER-KIT.md").read_text(encoding="utf-8")
    guide = guide.replace("](../verifier/", "](verifier/").replace("](SNAPSHOTS.md)", "](docs/SNAPSHOTS.md)")
    for doc in ("KEY-STATUS.md", "READER-OPERATIONS.md", "HISTORY.md"):
        guide = guide.replace(f"]({doc})", f"](docs/{doc})")
    (stage / "README.md").write_text(guide, encoding="utf-8")
    binary = stage / "argus-verify"
    run(BUILD + ["-o", str(binary), "./cmd/argus-verify"])
    catalog = json.loads(run([str(binary), "--json", "list"], stage))
    build = catalog["build"]
    ensure(build["revision"] == revision and build["modified"] is False,
           "candidate revision differs or checkout is dirty")
    write(stage / "catalog.json", catalog["data"])
    run([sys.executable, "-B", "verifier/scripts/check_reference.py"], stage)
    trust = json.loads(run([sys.executable, "-B", "verifier/scripts/trust_status.py",
                            "--key", "ledger/ledger.pub", "--role", "ledger"], stage))
    ensure(trust["current"]["decision"] == "POLICY_UNAVAILABLE" and
           trust["fingerprint"] == json.loads((stage / "verifier/ledger/reference-v1.json").read_bytes())["signer"],
           "review publisher status before changing the distribution policy")
    run([str(binary), "ledger", "--bundles", "ledger/bundles", "--output", "ledger",
         "--trust", "ledger/ledger.pub", "--check"], stage)
    run([sys.executable, "-B", "scripts/render_ledger.py", "--output", str(stage / "index.html")])
    modules = run(["go", "list", "-deps", "-f",
                   "{{with .Module}}{{with .Replace}}{{.Path}} {{.Version}} {{.Sum}}{{end}}{{end}}",
                   "./cmd/argus-verify"])
    deps = sorted(set(modules.splitlines()) - {""})
    ensure(len(deps) == 1 and deps[0] in (stage / "verifier/go.sum").read_text().splitlines(),
           "review the compiled module inventory before packaging")
    module, version, checksum = deps[0].split()
    sbom = {"bomFormat": "CycloneDX", "specVersion": "1.5", "version": 1,
            "metadata": {"component": {"name": "argus-verify", "type": "application",
                                       "version": build["version"] + "+" + revision[:12]}},
            "components": [{"type": "library", "name": module, "version": version,
                            "properties": [{"name": "go:module:sum", "value": checksum}]},
                           {"type": "library", "name": "Go standard library", "version": build["go"]}]}
    write(stage / "sbom.cdx.json", sbom)
    write(stage / "build.json", {"version": "argus.reader-kit/v1", "signed": False,
          "source": "https://github.com/Animus-OSC/argus-crypto/tree/" + revision, "build": build,
          "catalog": catalog["data"]["digest"], "binary_sha256": sha(binary),
          "go_build": BUILD + ["-o", "argus-verify", "./cmd/argus-verify"],
          "target": "linux/amd64/v1", "cgo": False,
          "packager": "Python " + platform.python_version(),
          "reference_ledger_sha256": sha(stage / "ledger/ledger.json")})
    inventory = [f"{sha(p)}  {p.relative_to(stage)}\n" for p in sorted(stage.rglob("*")) if p.is_file()]
    (stage / "CONTENTS.sha256").write_text("".join(inventory))


def pack(stage, path):
    with path.open("xb") as out, gzip.GzipFile(filename="", mode="wb", fileobj=out, mtime=0) as gz:
        with tarfile.open(mode="w", fileobj=gz, format=tarfile.PAX_FORMAT) as tar:
            for src in sorted(stage.rglob("*")):
                if not src.is_file():
                    continue
                name = src.relative_to(stage)
                info = tarfile.TarInfo(f"{PREFIX}/{name}")
                info.size = src.stat().st_size
                info.mode = 0o755 if str(name) == "argus-verify" else 0o644
                with src.open("rb") as f:
                    tar.addfile(info, f)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--output", required=True, type=Path, help="new directory outside the checkout")
    args = p.parse_args()
    dest = args.output.resolve()
    ensure(not dest.is_relative_to(ROOT) and not dest.exists(), "use a new directory outside the checkout")
    ensure(platform.system() == "Linux" and platform.machine() == "x86_64", "Linux x86-64 builder required")
    ensure(run(["go", "env", "GOVERSION"]) == "go1.26.12", "expected Go 1.26.12")
    ensure(not run(["git", "status", "--porcelain"], ROOT), "use a clean source checkout")
    run(["go", "mod", "verify"])
    revision = run(["git", "rev-parse", "HEAD"], ROOT)
    with tempfile.TemporaryDirectory(dir=dest.parent) as work:
        stage, result = (Path(work) / name for name in ("kit", "dist"))
        stage.mkdir()
        result.mkdir()
        materials(stage, revision)
        archive = result / f"argus-reader-linux-amd64-{revision[:12]}.tar.gz"
        pack(stage, archive)
        (result / "SHA256SUMS").write_text(f"{sha(archive)}  {archive.name}\n")
        ensure(run(["git", "rev-parse", "HEAD"], ROOT) == revision
               and not run(["git", "status", "--porcelain"], ROOT), "source changed during build")
        result.rename(dest)
    print((dest / "SHA256SUMS").read_text().strip())


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        sys.exit("BLOCKED: " + str(exc))
