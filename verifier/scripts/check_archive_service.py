#!/usr/bin/env python3
"""Exercise a disposable read-only server against every archived bundle, without a worker."""
import argparse
import contextlib
import json
import os
from pathlib import Path
import threading
import subprocess
import sys
import tempfile
import urllib.request

from gateway_client import PROTOCOLS
from check_simulation import listener
import snapshot
from snapshot import require

ROOT = Path(__file__).resolve().parents[2]
LEDGER = ROOT / "ledger"
KEY = LEDGER / "ledger.pub"
CLIENT = ROOT / "verifier/scripts/gateway_client.py"


@contextlib.contextmanager
def service(path, config, exe):
    config.update(listen="127.0.0.1:0", public_url="http://127.0.0.1:0", requests_per_minute=1000)
    path.write_bytes(snapshot.encode(config))
    http = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    with subprocess.Popen([exe, "serve", "--config", path], stdout=subprocess.PIPE,
                          stdin=subprocess.DEVNULL, cwd=path.parent,
                          env={"HOME": str(path.parent), "TMPDIR": str(path.parent)}) as child:
        drain = None
        try:
            url = f"http://127.0.0.1:{listener(child, 'read-only')}"
            # Consume log output during the full matrix so backpressure cannot stall requests.
            def discard():
                while child.stdout.read(16384):
                    pass
            drain = threading.Thread(target=discard, daemon=True)
            drain.start()
            with http.open(url + "/readyz", timeout=5) as response:
                ready = json.load(response)
            require(ready["mode"] == "read-only" and ready["read"] is True and
                    ready["snapshot"] == "sha256:" + config["snapshot_sha256"] and
                    ready["concurrency"] == 0 and all(ready[k] is False for k in
                    ("signing", "execution", "settlement", "simulated_orders", "durable_orders")),
                    "incorrect capabilities or snapshot")
            yield url
            require(child.poll() is None, "reader exited during test")
        finally:
            child.terminate()
            try:
                child.wait(timeout=5)
            except subprocess.TimeoutExpired:
                child.kill()
                child.wait()
                raise
            finally:
                if drain is not None:
                    drain.join(timeout=2)


def exercise(work, exe):
    store = work / "snapshots"
    with snapshot.locked(store):
        pin = snapshot.stage(store, LEDGER / "bundles", exe, KEY)
        pointer = store / "current.json"
        require(not pointer.exists(), "staging changed the active configuration")
        snapshot.select(store, pin, exe, KEY)
    config = json.loads(pointer.read_bytes())
    raw = (LEDGER / "ledger.json").read_bytes()
    require(config["snapshot_sha256"] == snapshot.sha(raw), "changed reference snapshot")
    rows = json.loads(raw)["entries"]
    require(len(rows) == len({r["profile"] for r in rows}) == 22, "reference inventory changed")
    env = {**os.environ, "no_proxy": "127.0.0.1", "NO_PROXY": "127.0.0.1"}
    archives = {}
    with service(work / "loopback.json", config, exe) as url:
        browse = [sys.executable, "-BS", CLIENT, "--url", url, "--operation", "browse",
                  "--trust", KEY, "--snapshot-sha256", snapshot.sha(raw)]
        index = json.loads(subprocess.check_output(browse, env=env, timeout=15))
        require(index["snapshot"] == "sha256:" + snapshot.sha(raw) and
                index["bundle_verified"] is False and len(index["entries"]) == len(rows) and
                {r["profile"] for r in rows} <= {p["profile"] for p in index["catalog"]["profiles"]},
                "incomplete read-only index")
        missing = subprocess.run(browse + ["--request", "missing"], capture_output=True, env=env, timeout=15)
        require(missing.returncode != 0 and b"Omit --request" in missing.stderr, "missing entry accepted")
        for n, row in enumerate(rows):
            profile = row["profile"]
            view = json.loads(subprocess.check_output(browse + ["--request", profile], env=env, timeout=15))
            require(view["entry"] == row and view["limitations"] == json.loads(raw)["limitations"]
                    and view["signer"] == index["signer"] and view["snapshot"] == index["snapshot"],
                    "different evidence in entry view")
            cli = [sys.executable, "-B", CLIENT, "--url", url, "--operation", "archive",
                   "--request", profile, "--trust", KEY, "--snapshot-sha256", snapshot.sha(raw)]
            for version in [None, *PROTOCOLS]:
                dest = work / f"{n}-{version or 'HTTP'}"
                flags = [] if not version else ["--mcp", "--protocol", version]
                doc = json.loads(subprocess.check_output(cli + ["--output", dest] + flags, env=env, timeout=45))
                require(doc["verified"] is True and doc["profile"] == profile and
                        doc["seal"] == row["seal_sha256"] and doc["verdict"] == row["verdict"] and
                        doc["archive"] == archives.setdefault(profile, doc["archive"]),
                        "mismatched archive across transports")
                if not version:
                    result = json.loads(snapshot.command(exe, "--json", "verify-seal", "--bundle", dest,
                                                         "--trust", KEY))
                    require(result["data"]["verdict"] == row["verdict"], "offline verdict changed")
        rejected = work / "wrong-pin"
        bad = cli[:-1] + ["0" * 64, "--output", rejected]
        attempt = subprocess.run(bad, capture_output=True, timeout=15, env=env)
        require(attempt.returncode != 0 and b"unexpected ledger snapshot" in attempt.stderr
                and not rejected.exists(), "wrong snapshot accepted or partially installed")
    print(json.dumps({"status": "PASS", "manifest_sha256": pin, "ledger_sha256": snapshot.sha(raw),
                      "protocols": PROTOCOLS, "http": len(rows), "mcp": len(rows) * len(PROTOCOLS),
                      "offline_go": len(archives), "wrong_pin_refused": True, "archive_sha256": archives,
                      "browse": {"entries": len(rows), "catalog": len(index["catalog"]["profiles"]),
                                 "missing_refused": True, "preserved_limitations": True}}))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--verifier", type=Path, required=True)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as d:
        exercise(Path(d), args.verifier.resolve(strict=True))
