#!/usr/bin/env python3
"""Build and test a clean checkout in disposable, networkless Debian 13 guests."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
import lzma
import os
from pathlib import Path
import re
import shutil
import subprocess as sp
import tempfile
import time

from test_report import MODULE, digest, inventory, load_events, summarize

ROOT = MODULE.parent
HERE = Path(__file__).resolve().parent
PACKAGES = (("runner",), ("gateway",),
            ("sandbox", "source", "poc", "cmd/argus-verify", "catalog", "gap", "harness",
             "jcs", "ledger", "receipt", "scan", "seal"))
COMMANDS = ("bash sh bwrap git python3 python3.13 setpriv prlimit env uname wc head cat grep sort tr "
            "printf mkdir rmdir mv rm cp touch stat ls chmod sha256sum sleep yes cut tar sed awk "
            "readlink unshare find timeout xargs date ln basename dirname mktemp cmp chown id ip gzip tail")


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def output(*argv):
    return sp.check_output(argv, text=True, cwd=MODULE).strip()


def build(root, tools, module, results, commit):
    """Use the local distribution binaries and standard library. No host disks are shared."""
    def copy(path):
        dest = root / Path(path).relative_to("/")
        if not dest.exists():
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(path, dest)

    for folder in ("usr/bin", "usr/sbin", "usr/lib", "usr/lib64", "etc", "tmp", "dev", "proc",
                   "sys", "run", "var", "home", "opt", "repo", "tests"):
        (root / folder).mkdir(parents=True, exist_ok=True)
    for name in ("bin", "sbin", "lib", "lib64"):
        (root / name).symlink_to("usr/" + name)
    executables = [Path("/usr/bin") / cmd for cmd in COMMANDS.split()]
    for path in executables:
        copy(path)
    shutil.copy2(tools / "usr/bin/busybox", root / "usr/bin/busybox")
    py = Path("/usr/lib/python3.13")
    shutil.copytree(py, root / "usr/lib/python3.13",
                    ignore=shutil.ignore_patterns("__pycache__", "test", "dist-packages", "tkinter", "idlelib"))
    executables.extend(py.glob("lib-dynload/*.so"))
    sp.run(["go", "test", "-c", "-cover", "-o", str(root / "tests") + "/",
            "-ldflags=-s -w", "./..."], cwd=MODULE, check=True)
    tests = sorted((root / "tests").glob("*.test"))
    executables.extend(tests)
    for i in range(0, len(executables), 20):
        lines = sp.run(["ldd", *executables[i:i+20]], capture_output=True, text=True).stdout
        for lib in set(re.findall(r"(/[^ \n]+) \(0x", lines)):
            copy(lib)
    shutil.copytree("/usr/share/git-core/templates", root / "usr/share/git-core/templates")
    (root / "etc/passwd").write_text("root:x:0:0:root:/root:/bin/sh\nargus:x:1000:1000:Test:/tmp:/bin/sh\n")
    (root / "etc/group").write_text("root:x:0:\nargus:x:1000:\n")
    (root / "etc/hosts").write_text("127.0.0.1 localhost\n::1 localhost\n")
    (root / "etc/nsswitch.conf").write_text("passwd: files\ngroup: files\nhosts: files\n")
    copy("/etc/os-release")
    (root / "overlay.ko").write_bytes(lzma.decompress(module.read_bytes()))
    for name in ("init", "guest-init", "suite"):
        path = root / name
        shutil.copyfile(HERE / "vm" / name, path)
        path.chmod(0o755)
    (root / "commit").write_text(commit + "\n")
    archive = sp.check_output(["git", "archive", "--format=tar", commit], cwd=ROOT)
    sp.run(["tar", "xf", "-", "-C", root / "repo"], input=archive, check=True)
    with (results / "inventory.jsonl").open("xb") as f:
        sp.run(["go", "test", "-count=1", "-json", "-list", "^(Test|Fuzz|Example)", "./..."],
               stdout=f, cwd=MODULE, check=True)
    return {p.name: digest(p) for p in tests}


def parse(raw, selected, commit):
    lines = raw.replace(b"\r\n", b"\n").split(b"\n")
    required = [b"ARGUS-VM-READY", b"ARGUS-COMMIT " + commit.encode(), b"0::/job",
                b"ARGUS-VM-EXIT:0", b"ARGUS-USER 1000", b"ARGUS-BOUNDS 96 671088640"]
    require(all(lines.count(k) == 1 for k in required), "missing guest evidence or nonzero exit")
    active, seen, buf = None, [], bytearray()
    for line in lines:
        if line.startswith(b"ARGUS-BEGIN "):
            name = line.split(b" ", 1)[1].decode()
            require(active is None and name in selected and name not in seen, "unexpected package")
            active = name
            seen.append(name)
        elif line.startswith(b"ARGUS-END "):
            require(active and line == f"ARGUS-END {active} 0".encode(), "incomplete package")
            yield active, bytes(buf)
            active, buf = None, bytearray()
        elif active:
            buf.extend(line + b"\n")
    require(not active and seen == list(selected), "guest package order or inventory mismatch")


def main():
    p = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    p.add_argument("--tools", type=Path, required=True, help="verified Debian package extraction root")
    p.add_argument("--output", type=Path, required=True)
    p.add_argument("--jobs", type=int, choices=(1, 2, 3), default=1)
    args = p.parse_args()
    tools, dest = args.tools.resolve(strict=True), args.output.resolve()
    require(not dest.is_relative_to(ROOT) and not dest.exists(), "use a new external directory")
    require(os.geteuid() != 0 and not output("git", "status", "--porcelain"), "clean unprivileged checkout required")
    start = time.monotonic()
    commit = output("git", "rev-parse", "HEAD")
    dest.mkdir()
    kernel, = (tools / "boot").glob("vmlinuz-*-cloud-amd64")
    version = kernel.name.removeprefix("vmlinuz-")
    overlay = tools / f"usr/lib/modules/{version}/kernel/fs/overlayfs/overlay.ko.xz"
    bios = tools / "usr/share/seabios/bios-256k.bin"
    qemu = tools / "usr/bin/qemu-system-x86_64"
    env = {**os.environ, "LD_LIBRARY_PATH": str(tools / "usr/lib/x86_64-linux-gnu")}
    with tempfile.TemporaryDirectory(dir=dest.parent) as scratch:
        root, image = Path(scratch) / "guest", Path(scratch) / "image.cpio"
        binaries = build(root, tools, overlay, dest, commit)
        module = output("go", "list", "-m")
        plan = inventory(output("go", "list", "./...").splitlines(), load_events(dest / "inventory.jsonl"))
        require({module + "/" + name for group in PACKAGES for name in group} == set(plan), "update guest inventory")
        require({name.split("/")[-1] + ".test" for name in plan} == set(binaries), "missing test executable")
        require(output("git", "rev-parse", "HEAD") == commit and not output("git", "status", "--porcelain"),
                "source changed while staging")
        for n, group in enumerate(PACKAGES):
            (root / f"group{n}").write_text("\n".join(group) + "\n")
        names = sp.check_output(["find", ".", "-print0"], cwd=root)
        with image.open("xb") as f:
            sp.run([tools / "usr/bin/cpio", "--quiet", "--owner", "0:0", "--null", "-o", "-H", "newc"],
                   cwd=root, input=names, stdout=f, check=True)
        proof = {"version": "argus.guest-suite/v1", "commit": commit, "strict": True,
                 "go": output("go", "version"), "kernel": version, "tests_sha256": binaries,
                 "hypervisor": sp.check_output([qemu, "--version"], env=env, text=True).splitlines()[0],
                 "inputs": {k.name: digest(k) for k in (kernel, overlay, bios, qemu, image)},
                 "network_devices": 0, "memory_max": 671088640, "pids_max": 96, "uid": 1000,
                 "groups": PACKAGES, "outcome": "FAIL"}
        report = dest / "report.json"
        report.write_text(json.dumps(proof, indent=2) + "\n")

        def boot(n):
            with (dest / f"guest{n}.log").open("xb") as log:
                sp.run([qemu, "-machine", "pc,accel=tcg", "-smp", "2", "-m", "1024M", "-cpu", "max",
                        "-no-reboot", "-display", "none", "-net", "none", "-nodefaults", "-serial", "stdio",
                        "-monitor", "none", "-L", tools / "usr/share/qemu", "-bios", bios,
                        "-kernel", kernel, "-initrd", image, "-append",
                        f"console=ttyS0 quiet panic=1 rdinit=/init ARGUS_GROUP={n}"],
                       cwd=scratch, env=env, stdin=sp.DEVNULL, stdout=log, stderr=sp.STDOUT,
                       check=True, timeout=1800)

        with ThreadPoolExecutor(max_workers=args.jobs) as pool:
            list(pool.map(boot, range(len(PACKAGES))))
    journal = dest / "events.jsonl"
    with journal.open("xb") as out:
        for n, group in enumerate(PACKAGES):
            for name, events in parse((dest / f"guest{n}.log").read_bytes(), group, commit):
                sp.run(["go", "tool", "test2json", "-p", module + "/" + name],
                       cwd=MODULE, input=events, check=True, stdout=out)
    proof.update(summarize(plan, load_events(journal), True, 0))
    proof["duration_seconds"] = round(time.monotonic() - start, 3)
    proof["artifacts_sha256"] = {f.name: digest(f) for f in dest.iterdir() if f != report}
    report.write_text(json.dumps(proof, indent=2) + "\n")
    print(commit, proof["outcome"])
    return int(proof["outcome"] != "PASS")


if __name__ == "__main__":
    raise SystemExit(main())
