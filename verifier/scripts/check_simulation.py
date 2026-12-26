#!/usr/bin/env python3
"""Check a simulated order across a real gateway process restart on Linux.

Usage: python3 -B verifier/scripts/check_simulation.py --verifier /path/to/argus-verify
Only pinned archive bytes enter the rehearsal. No worker or provider is enabled.
"""
import argparse
from contextlib import contextmanager
import hashlib
import http.client
import json
import os
from pathlib import Path
import secrets
import select
import signal
import subprocess
import sys
import tempfile
import time


ROOT = Path(__file__).resolve().parents[2]
HOST = "127.0.0.1"
PIN = "02255dace0f078d6f9f02d4cb5c695007590fba231c4cebc64177a4c3b5d5236"
PROFILE = "crypto-notes/000007/quick"  # An archived FAILED outcome, eligible for one simulated unit.
TIMEOUT = 30


class CheckError(Exception):
    """Only constant diagnostics, safe for the public test report."""


def require(condition, reason):
    if not condition:
        raise CheckError(reason)


def listener(process, mode):
    """Let the kernel choose a free port. Never trust a log line to select a host."""
    deadline = time.monotonic() + TIMEOUT
    pending = b""
    while time.monotonic() < deadline:
        ready, _, _ = select.select([process.stdout], [], [], max(0, deadline - time.monotonic()))
        if not ready:
            break
        chunk = os.read(process.stdout.fileno(), 4096)
        require(chunk, "gateway exited during startup")
        pending += chunk
        require(len(pending) <= 65536, "oversized startup message")
        while b"\n" in pending:
            line, pending = pending.split(b"\n", 1)
            event = json.loads(line)
            if event.get("msg") == "listening":
                host, _, port = event["address"].rpartition(":")
                require(host == HOST and event["mode"] == mode, "unexpected bind address or mode")
                require(0 < int(port) < 65536, "invalid server port")
                return int(port)
    raise CheckError("startup timed out")


def request(port, action="", payload=None, token=None, expected=200):
    """Direct HTTP only. This client never follows redirects or proxy settings."""
    conn = http.client.HTTPConnection(HOST, port, timeout=TIMEOUT)
    try:
        if action:
            headers = {"Content-Type": "application/json", "Authorization": "Bearer " + token}
            conn.request("POST", "/v1/simulated-orders/" + action, json.dumps(payload), headers)
        else:
            conn.request("GET", "/readyz")
        with conn.getresponse() as response:
            require(response.status == expected, "unexpected HTTP status")
            require(response.getheader("X-Argus-Snapshot") == "sha256:" + PIN, "unrecognized snapshot")
            require(response.getheader("PAYMENT-RESPONSE") is None and
                    response.getheader("PAYMENT-REQUIRED") is None, "unexpected payment header")
            body = response.read((1 << 20) + 1)
            require(len(body) <= 1 << 20, "oversized response for this fixture")
            if action == "result" and expected == 200:
                require(response.getheader("Content-Type") == "application/gzip", "archive media type mismatch")
                require(response.getheader("X-Argus-Archive") == digest(body), "transport digest mismatch")
                return body
            return json.loads(body)
    finally:
        conn.close()


def digest(raw):
    return "sha256:" + hashlib.sha256(raw).hexdigest()


@contextmanager
def serve(binary, config):
    with subprocess.Popen([binary, "serve", "--config", config], cwd=config.parent,
                          stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
                          env={"HOME": str(config.parent), "TMPDIR": str(config.parent)}) as process:
        try:
            port = listener(process, "dry-run")
            info = request(port)
            require(info["mode"] == "dry-run" and info["simulated_orders"] is True and
                    info["execution"] is False and info["settlement"] is False and
                    info["signing"] is False and info["read"] is True, "unsafe capabilities")
            yield process, port
        finally:
            if process.poll() is None:
                process.kill()
                process.wait(timeout=TIMEOUT)


def check(binary, work):
    ledger = (ROOT / "ledger/ledger.json").read_bytes()
    require(digest(ledger) == "sha256:" + PIN, "unexpected reference ledger")
    entries = [entry for entry in json.loads(ledger)["entries"] if entry["profile"] == PROFILE]
    require(len(entries) == 1 and entries[0]["verdict"] == "FAILED", "unexpected archived verdict")
    orders = work / "orders"
    orders.mkdir(mode=0o700)
    config = work / "simulation.json"
    config.write_text(json.dumps({
        "name": "Argus local order test", "description": "Private archive rehearsal",
        "mode": "dry-run", "listen": HOST + ":0", "public_url": "http://" + HOST + ":0",
        "simulation_store": str(orders), "requests_per_minute": 60,
        "ledger": str(ROOT / "ledger"), "trust": str(ROOT / "ledger/ledger.pub"), "snapshot_sha256": PIN,
    }), encoding="utf-8")

    credential = secrets.token_hex(32)
    identity = {"order_id": secrets.token_hex(32)}
    with serve(binary, config) as (process, port):
        quote = request(port, "quote", dict(identity, profile=PROFILE), credential)
        require(quote["terms"]["operation"] == "archive-rehearsal" and
                quote["terms"]["profile"] == PROFILE and quote["simulated_charges"] == 0 and
                quote["terms"]["seal_sha256"] == entries[0]["seal_sha256"] and
                quote["terms"]["snapshot"] == digest(ledger), "incorrect quote")
        confirmation = dict(identity, quote_sha256=quote["quote_sha256"])
        accepted = request(port, "confirm", confirmation, credential)
        require(accepted["terms"] == quote["terms"] and accepted["simulated_charges"] == 1 and
                accepted["history"][-1]["settlement"] == "settled" and accepted["simulated_receipt"] and
                accepted["archived_verdict"] == "FAILED", "incorrect simulated confirmation")
        original = request(port, "result", identity, credential)
        require(digest(original) == quote["terms"]["archive_sha256"], "quoted archive mismatch")
        process.kill()
        require(process.wait(timeout=TIMEOUT) == -signal.SIGKILL, "interruption not observed")

    with serve(binary, config) as (process, port):
        request(port, "result", identity, secrets.token_hex(32), expected=404)
        request(port, "quote", dict(identity, profile="crypto-notes/000001/quick"), credential, expected=409)
        require(request(port, "status", identity, credential) == accepted, "persisted order changed")
        require(request(port, "confirm", confirmation, credential) == accepted, "confirmation replay changed")
        recovered = request(port, "result", identity, credential)
        require(original == recovered, "different archive after restart")
        require(request(port, "status", identity, credential) == accepted, "download changed order state")
        process.terminate()
        require(process.wait(timeout=TIMEOUT) == 0, "unclean gateway shutdown")
    return {"status": "PASS", "mode": "dry-run", "interruption": "SIGKILL",
            "simulated_charges": accepted["simulated_charges"], "archive_sha256": digest(recovered), "bytes": len(recovered)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--verifier", type=Path, required=True)
    args = parser.parse_args()
    try:
        with tempfile.TemporaryDirectory(prefix="argus-simulation-") as temp:
            result = check(args.verifier.resolve(strict=True), Path(temp).resolve())
    except CheckError as exc:
        result = {"status": "FAIL", "reason": str(exc)}
    except (OSError, ValueError, KeyError, IndexError, TypeError, AttributeError, http.client.HTTPException,
            subprocess.SubprocessError) as exc:
        # Keep paths, process output, order IDs and credentials out of CI logs.
        result = {"status": "FAIL", "reason": type(exc).__name__}
    print(json.dumps(result, sort_keys=True))
    return 0 if result["status"] == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
