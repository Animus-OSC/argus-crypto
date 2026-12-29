#!/usr/bin/env python3
"""Check reader recovery on disposable copies and, optionally, the Caddy loopback example."""
import argparse
from contextlib import contextmanager
import http.client
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess
import sys
import tempfile
import time

from check_simulation import listener
import snapshot
from snapshot import encode, require, sha

ROOT = Path(__file__).resolve().parents[2]
KEY = ROOT / "ledger/ledger.pub"
TOOL = ROOT / "verifier/scripts/reader_store.py"
DEPLOY = ROOT / "verifier/deploy"


def get(port, target, method="GET", payload=None, headers=None, status=200):
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=8)
    try:
        conn.request(method, target, body=payload, headers=headers or {})
        with conn.getresponse() as reply:
            require(reply.status == status, f"unexpected response {reply.status} instead of {status}")
            return reply.read(16 << 20), dict(reply.getheaders())
    finally:
        conn.close()


@contextmanager
def reader(work, store, binary, marker):
    config = json.loads((store / "current.json").read_bytes())
    config.update(listen="127.0.0.1:0", public_url="http://127.0.0.1:0")
    path = work / "local.json"
    path.write_bytes(encode(config))
    with subprocess.Popen([binary, "serve", "--config", path], cwd=work,
                          env={"HOME": str(work), "TMPDIR": str(work)},
                          stdout=subprocess.PIPE, stderr=subprocess.PIPE) as p:
        try:
            port = listener(p, "read-only")
            ready = json.loads(get(port, "/readyz")[0])
            require(ready["read"] and ready["freshness"] == "pinned_at_startup" and
                    not any(ready[x] for x in ("execution", "settlement", "simulated_orders", "signing")),
                    "unexpected service capabilities")
            yield port
        finally:
            p.terminate()
            try:
                logs = b"".join(p.communicate(timeout=8))
            except subprocess.TimeoutExpired:
                p.kill()
                p.wait()
                raise
            require(p.returncode == 0 and marker.encode() not in logs, "reader shutdown or privacy failure")


@contextmanager
def proxy(work, backend, caddy, marker):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    example = (DEPLOY / "Caddyfile.reader").read_text()
    path = work / "Caddyfile"
    path.write_text(example.replace("127.0.0.1:8402", f"127.0.0.1:{backend}")
                    .replace("127.0.0.1:8403", f"127.0.0.1:{port}"))
    env = {"HOME": str(work), "TMPDIR": str(work)}
    flags = ["--config", path, "--adapter", "caddyfile"]
    subprocess.run([caddy, "validate", *flags], env=env, cwd=work, check=True, timeout=10, capture_output=True)
    with subprocess.Popen([caddy, "run", *flags], env=env, cwd=work, stdout=subprocess.PIPE,
                          stderr=subprocess.PIPE) as process:
        try:
            end = time.monotonic() + 10
            while True:
                require(process.poll() is None, "proxy failed to start")
                try:
                    get(port, "/healthz")
                    break
                except OSError:
                    require(time.monotonic() < end, "proxy readiness timeout")
                    time.sleep(.05)
            yield port
        finally:
            process.terminate()
            try:
                logs = b"".join(process.communicate(timeout=8))
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
                raise
            require(marker.encode() not in logs and process.returncode == 0, "proxy shutdown or privacy failure")


def check_routes(port, marker, raw):
    headers = {"Authorization": "Bearer " + marker, "Cookie": "id=" + marker,
               "X-Forwarded-For": marker, "Payment-Signature": marker, "Content-Type": "application/json"}
    data, meta = get(port, "/v1/ledger", headers=headers)
    require(raw == data and marker not in str(meta) and meta.get("Cache-Control") == "no-store", "delivery")
    body, meta = get(port, "/mcp", "POST", b"{" + marker.encode(), headers, status=400)
    require(marker.encode() not in body and marker not in str(meta), "request body leaked")
    request = {"jsonrpc": "2.0", "id": 1, "method": "initialize",
               "params": {"protocolVersion": "2025-11-25", "capabilities": {},
                          "clientInfo": {"name": "recovery-test", "version": "1"}}}
    response = json.loads(get(port, "/mcp", "POST", encode(request), headers)[0])
    require(response["result"]["protocolVersion"] == "2025-11-25", "MCP negotiation")


def verify_unit(work, binary, analyzer):
    # Verify directives and executable references without installing files or starting a unit.
    raw = (DEPLOY / "argus-reader.service").read_text()
    unit = work / "argus-reader.service"
    require("TimeoutStopSec=135s" in raw and "ProtectSystem=strict" in raw, "supervision policy")
    unit.write_text(raw.replace("/opt/argus-reader/argus-verify", str(binary)))
    subprocess.run([analyzer, "verify", "--man=no", unit], timeout=15, check=True, capture_output=True)


def exercise(work, binary, caddy, analyzer):
    if analyzer:
        verify_unit(work, binary, analyzer)
    live, backup, restored = (work / x for x in ("live", "backup", "restored"))
    marker = secrets.token_hex(18)
    policy = work / "approval.json"
    with snapshot.locked(live):
        pin = snapshot.stage(live, ROOT / "ledger/bundles", binary, KEY)
    approval = {"version": "argus.reader-approval/v1", "allow": {pin: sha(binary.read_bytes())}, "withdrawn": []}
    policy.write_bytes(encode(approval))

    def run(store, *args, blocked=False):
        result = subprocess.run([sys.executable, "-IB", TOOL, "--source", store, "--verifier", binary,
                                 "--policy", policy, "--trust", KEY, *args], cwd=work, timeout=90,
                                capture_output=True)
        doc = json.loads(result.stdout)
        require(not result.stderr and marker.encode() not in result.stdout, "unsafe operator report")
        require((result.returncode, doc["status"]) == ((2, "REFUSED") if blocked else (0, "PASS")),
                "unexpected operator status")
        if not blocked:
            require(doc["manifest_sha256"] == pin, "unexpected manifest")

    run(live, "--activate", pin)
    run(live, "--check")
    pointer = (live / "current.json").read_bytes()
    (live / ("private-" + marker)).write_text(marker)
    run(live, "--copy", pin, "--destination", backup)
    require([p.name for p in backup.iterdir()] == [pin], "unrelated material in backup")
    run(live, "--copy", pin, "--destination", backup, blocked=True)
    raw = (ROOT / "ledger/ledger.json").read_bytes()
    seal = json.loads(raw)["entries"][0]["seal_sha256"]
    bundle_path = "/v1/bundles/" + seal
    with reader(work, live, binary, marker) as old:
        first = json.loads(get(old, "/readyz")[0])
        blob = get(old, bundle_path)[0]
        check_routes(old, marker, raw)
        if caddy:
            with proxy(work, old, caddy, marker) as proxy_port:
                check_routes(proxy_port, marker, raw)
                get(proxy_port, "/v1/simulated-orders/status", "POST", b"{}", status=404)
                require(get(proxy_port, bundle_path)[0] == blob, "proxy archive mismatch")
        damaged = live / pin / "ledger.json"
        damaged.write_text(marker)
        run(live, "--check", blocked=True)
        run(live, "--activate", pin, blocked=True)
        run(live, "--copy", pin, "--destination", restored, blocked=True)
        require(not restored.exists() and (live / "current.json").read_bytes() == pointer, "partial update")
        require(get(old, "/v1/ledger")[0] == raw and get(old, bundle_path)[0] == blob, "live bytes changed")
        ready = json.loads(get(old, "/readyz")[0])
        require(all(first[k] == ready[k] for k in ("verified_at", "snapshot", "freshness")), "age changed")
        policy.write_bytes(encode({**approval, "withdrawn": [pin]}))
        run(backup, "--copy", pin, "--destination", restored, blocked=True)
        require(not restored.exists(), "withdrawal ignored")
        # End the synthetic withdrawal drill. Real incidents need an independent review.
        policy.write_bytes(encode(approval))
        start = time.monotonic()
        run(backup, "--copy", pin, "--destination", restored)
        require(not (restored / "current.json").exists(), "unapproved automatic cutover")
        run(restored, "--activate", pin)
        run(restored, "--check")
        with reader(work, restored, binary, marker) as new:
            require(get(new, bundle_path)[0] == blob and get(new, "/v1/ledger")[0] == raw, "restore failed")
            elapsed = round(time.monotonic() - start, 3)
            require(get(old, bundle_path)[0] == blob, "prior reader unavailable")
    return {"status": "PASS", "manifest_sha256": pin, "ledger_sha256": sha(raw),
            "restore_seconds": elapsed, "corrupt_copy_refused": True, "withdrawal_refused": True,
            "prior_reader_preserved": True, "archive_sha256": sha(blob), "privacy_markers_absent": True,
            "proxy": "PASS" if caddy else "NOT_RUN", "unit_syntax": "PASS" if analyzer else "NOT_RUN",
            "systemd_start": "NOT_RUN"}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument("--verifier", type=Path, required=True)
    parser.add_argument("--caddy", type=Path)
    parser.add_argument("--systemd-analyze", type=Path)
    opts = parser.parse_args()
    with tempfile.TemporaryDirectory() as td:
        print(json.dumps(exercise(Path(td).resolve(), opts.verifier.resolve(strict=True),
                                  opts.caddy.resolve(strict=True) if opts.caddy else None,
                                  opts.systemd_analyze.resolve(strict=True) if opts.systemd_analyze else None)))
