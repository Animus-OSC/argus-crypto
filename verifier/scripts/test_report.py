#!/usr/bin/env python3
"""Run and reconcile the entire Go module. Preserve evidence even on failure."""
import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import subprocess
import sys
import time

MODULE = Path(__file__).resolve().parents[1]
TARGET = re.compile(r"^(?:Test|Fuzz|Example)\w*$")
OPTIONAL = ("sandbox: ", "needs a working sandbox", "needs a control group with a limit")


def read(*cmd):
    return subprocess.check_output(cmd, cwd=MODULE, text=True).strip()


def load_events(path):
    for line in path.read_text().splitlines():
        yield json.loads(line)


def inventory(packages, listing):
    expected = {p: set() for p in packages}
    for event in listing:
        name = event.get("Output", "").strip()
        if event.get("Package") in expected and TARGET.fullmatch(name):
            expected[event["Package"]].add(name)
    if not expected or any(not tests for tests in expected.values()):
        raise ValueError("empty package or missing test inventory")
    return expected


def summarize(expected, events, strict, exit_code):
    details = {}
    errors = []
    observed = {p: {} for p in expected}
    notes = {}
    finished = {}
    coverage = {}
    for e in events:
        pkg, test, action = e.get("Package"), e.get("Test"), e["Action"]
        if not pkg:
            if action == "build-fail":
                errors.append("build failed for " + e.get("ImportPath", "unknown module"))
            continue
        if pkg not in expected:
            errors.append("unexpected package " + pkg)
            continue
        if pkg in finished:
            errors.append("event after terminal status " + pkg)
            continue
        line = e.get("Output", "").strip()
        if line.startswith(("panic:", "fatal error:")):
            errors.append(pkg + " interrupted")
        if not test:
            match = re.search(r"coverage: ([0-9.]+)% of statements", line)
            if match:
                coverage[pkg] = float(match[1])
            if action in ("fail", "pass", "skip"):
                finished[pkg] = action
            continue
        key = (pkg, test)
        if action == "output" and line and not line.startswith(("===", "---")):
            notes[key] = line[:500]
        if action == "run":
            if test in observed[pkg]:
                errors.append("duplicate test " + test)
            observed[pkg][test] = "unfinished"
        if action in ("pass", "fail", "skip"):
            if observed[pkg].get(test) != "unfinished":
                errors.append("unmatched test status " + test)
            observed[pkg][test] = action

    any_skip = False
    for pkg, tests in observed.items():
        top = {k for k in tests if "/" not in k}
        unstarted = sorted(expected[pkg] - top)
        counts = {"top": Counter(), "subtests": Counter(), "fuzz_seeds": Counter()}
        omissions = {}
        for name, status in tests.items():
            kind = "top" if "/" not in name else "fuzz_seeds" if name.startswith("Fuzz") else "subtests"
            counts[kind][status] += 1
            if status == "skip":
                any_skip = True
                reason = notes.get((pkg, name), "")
                omissions[name] = reason
                if strict or not any(token in reason for token in OPTIONAL):
                    errors.append(f"{pkg}/{name} omitted without an allowed environment exception")
            if status in ("fail", "unfinished"):
                errors.append(f"{pkg}/{name} {status}")
        if not tests or finished.get(pkg) != "pass" or unstarted or top - expected[pkg]:
            errors.append(pkg + " package outcome or test inventory mismatch")
        details[pkg] = dict(counts=counts, planned=len(expected[pkg]), unstarted=unstarted,
                            omissions=omissions, outcome=finished.get(pkg, "not-finished"),
                            coverage_percent=coverage.get(pkg))
    if exit_code:
        errors.append("go test exited with status " + str(exit_code))
    if not expected:
        errors.append("empty inventory")
    return {"packages": details, "errors": errors, "outcome":
            "FAIL" if errors else "PARTIAL" if any_skip else "PASS"}


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--require-sandbox", action="store_true")
    parser.add_argument("--race", action="store_true")
    args = parser.parse_args()
    strict = args.require_sandbox or os.getenv("ARGUS_REQUIRE_SANDBOX") == "1"
    dest = args.output.absolute()
    dest.mkdir(parents=True, exist_ok=False)
    env = dict(os.environ, ARGUS_REQUIRE_SANDBOX="1" if strict else "0")
    started = time.monotonic()
    base = ["go", "test", "-count=1", "-json", "-timeout=10m"]
    if args.race:
        base += ["-race"]
    # Keep resource-limit fixtures in separate processes, never concurrent packages.
    command = base + ["-p", "1", "-cover", "./..."]
    info = dict(version="argus.test-report/v1", strict=strict, command=command,
                platform=platform.platform(), python=platform.python_version(),
                run_id=os.getenv("GITHUB_RUN_ID"), job=os.getenv("GITHUB_JOB"),
                attempt=os.getenv("GITHUB_RUN_ATTEMPT"), exit_code=None,
                packages={}, outcome="FAIL", errors=[])
    if info["run_id"]:
        info["run_url"] = ("https://github.com/" + os.environ["GITHUB_REPOSITORY"]
                           + "/actions/runs/" + info["run_id"])
    try:
        info["commit"] = read("git", "rev-parse", "HEAD")
        info["go"] = read("go", "version")
        info["tracked_changes"] = bool(read("git", "status", "--short", "--untracked-files=no"))
        packages = read("go", "list", "./...").splitlines()
        with (dest / "inventory.jsonl").open("wb") as f:
            subprocess.run(base + ["-list", "^(Test|Fuzz|Example)", "./..."],
                           cwd=MODULE, stdout=f, env=env, check=True)
        plan = inventory(packages, load_events(dest / "inventory.jsonl"))
        with (dest / "events.jsonl").open("wb") as f, (dest / "stderr.log").open("wb") as stderr:
            run = subprocess.run(command, cwd=MODULE, env=env, stdout=f, stderr=stderr)
        info["exit_code"] = run.returncode
        info.update(summarize(plan, load_events(dest / "events.jsonl"), strict, run.returncode))
    except (OSError, subprocess.SubprocessError, KeyError, ValueError, TypeError) as error:
        info["errors"].append(str(error))
    info["duration_seconds"] = round(time.monotonic() - started, 3)
    info["artifacts_sha256"] = {p.name: digest(p) for p in sorted(dest.iterdir())}
    text = [f"## Go tests · {info['outcome']}", "",
            f"Commit `{info.get('commit', 'unknown')}` · {info['duration_seconds']} s", "",
            "| Package | Planned | Passed | Failed | Skipped | Unstarted | Subtests | Fuzz seeds | Coverage |",
            "|---|---:|---:|---:|---:|---:|---:|---:|---:|"]
    for pkg, row in sorted(info["packages"].items()):
        counts, name = row["counts"], pkg.split("/verifier/")[-1]
        top = counts["top"]
        text.append(f"| {name} | {row['planned']} | {top['pass']} | {top['fail']} | {top['skip']} | "
                    f"{len(row['unstarted'])} | {sum(counts['subtests'].values())} | "
                    f"{sum(counts['fuzz_seeds'].values())} | {row['coverage_percent']} |")
    text += ["", "PARTIAL records environment omissions and cannot qualify a release.", ""]
    text += ["- " + e for e in info["errors"]]
    output = "\n".join(text).rstrip() + "\n"
    (dest / "report.json").write_text(json.dumps(info, indent=2, sort_keys=True) + "\n")
    (dest / "summary.md").write_text(output)
    print(output)
    if os.getenv("GITHUB_STEP_SUMMARY"):
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as target:
            target.write(output)
    return 1 if info["outcome"] == "FAIL" else 0


if __name__ == "__main__":
    sys.exit(main())
