#!/usr/bin/env python3
"""A small client of the gateway, with Python's standard library alone.

For public evidence use --operation browse or archive, --trust and --snapshot-sha256.
See ../deploy/READ-ONLY.md for an example. No execution or payment is involved.

In execution modes it asks for the terms, pays and unpacks the sealed bundle, over HTTP or, with
--mcp, by calling the tools of the MCP server. To a gateway in dry-run mode it
sends a made-up payment that is worth nothing. With --payer FILE it pays test
USDC on Base Sepolia from the account of that key, which it makes if there is no
such file. For real money use a wallet with an x402 client.
"""
import argparse
import base64
import gzip
import io
import re
import tempfile
from pathlib import Path
import json
import os
import secrets
import sys
import tarfile
import time
import urllib.error
import urllib.parse
import urllib.request

import verify_seal


PROTOCOL = "2026-07-28"
PROTOCOLS = [PROTOCOL, "2025-11-25", "2025-06-18", "2025-03-26"]
MIB = 1 << 20


def bounded(response, limit):
    data = response.read(limit + 1)
    if len(data) > limit:
        raise ValueError("response exceeds its limit")
    return data


def document(response):
    return json.loads(bounded(response, 100 * MIB), object_pairs_hook=verify_seal.unique)


def install(blob, output, trusted, expected_seal, profile=None, verdict=None):
    """Validate compressed bytes, paths and all sealed files before exposing output."""
    if len(blob) > 67 * MIB:
        raise ValueError("compressed archive exceeds the transfer limit")
    with gzip.GzipFile(fileobj=io.BytesIO(blob)) as compressed:
        raw = bounded(compressed, 66 * MIB)
    parent = Path(output).absolute().parent
    with tempfile.TemporaryDirectory(prefix=".argus-", dir=parent) as stage:
        root = Path(stage) / "bundle"
        root.mkdir(mode=0o700)
        total, count = 0, 0
        seen = set()
        with tarfile.open(fileobj=io.BytesIO(raw), mode="r:") as tar:
            for member in tar:
                name = member.name
                if (not member.isfile() or member.issparse() or name in seen or len(name) > 512 or
                    not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*(/[A-Za-z0-9][A-Za-z0-9._-]*)*", name)):
                    raise ValueError("invalid or duplicate archive entry")
                seen.add(name)
                if name == "seal.json":
                    limit = 256 << 10
                else:
                    count += 1
                    total += member.size
                    limit = 16 * MIB
                if not 0 <= member.size <= limit or count > 256 or total > 64 * MIB:
                    raise ValueError("archive inventory exceeds the configured limits")
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                with tar.extractfile(member) as reader, path.open("xb") as writer:
                    data = bounded(reader, limit)
                    if len(data) != member.size:
                        raise ValueError("truncated archive entry")
                    writer.write(data)
        if verify_seal.digest(verify_seal.read(root / "seal.json", 256 << 10)) != expected_seal:
            raise ValueError("seal differs from the advertised identity")
        statement = verify_seal.verify(root, trusted)
        if profile and statement["subject"]["profile"] != profile:
            raise ValueError("response names another profile")
        if verdict and statement["verdict"] != verdict:
            raise ValueError("response verdict differs from the sealed verdict")
        if os.path.lexists(output):
            raise FileExistsError("refusing to replace existing output")
        os.rename(root, output)
        return statement


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        raise ValueError("redirect refused for a pinned read")


def pinned_ledger(a, trusted):
    url = a.url.rstrip("/")
    origin = urllib.parse.urlsplit(url)
    if (not origin.hostname or origin.username is not None or origin.query or origin.fragment or
            origin.scheme not in {"https", "http"} or origin.path or any(c.isspace() for c in url)):
        raise ValueError("expected a gateway origin without credentials, path, query or fragment")
    reader = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    pin = "sha256:" + a.snapshot_sha256
    with reader.open(url + "/v1/ledger", timeout=30) as r:
        raw = bounded(r, 16 * MIB)
        if verify_seal.digest(raw) != pin or r.headers.get("X-Argus-Snapshot") != pin:
            raise ValueError("unexpected ledger snapshot")
    ledger = json.loads(raw, object_pairs_hook=verify_seal.unique)
    if not isinstance(ledger, dict) or ledger.get("version") != "argus.crypto-ledger/v1":
        raise ValueError("unsupported ledger")
    if ledger["signer"] != verify_seal.digest(trusted):
        raise ValueError("ledger names a different signer")
    return reader, url, pin, ledger


def browse(a, trusted):
    """Display data only. Never follow links, load files or call tools named in evidence."""
    reader, url, pin, ledger = pinned_ledger(a, trusted)
    entries = {row["profile"]: row for row in ledger["entries"]}
    if len(entries) != len(ledger["entries"]):
        raise ValueError("duplicate ledger entry")
    result = {"version": "argus.reader-view/v1", "snapshot": pin, "signer": ledger["signer"],
              "repository": ledger["repository"], "commit": ledger["commit"], "tool": ledger["tool"],
              "limitations": ledger["limitations"], "verification": "ledger_pin_and_signer_reference",
              "bundle_verified": False}
    if a.request is not None:
        if a.request not in entries:
            raise ValueError("entry absent from pinned ledger. Omit --request to list available entries")
        result["entry"] = entries[a.request]
        return result
    with reader.open(url + "/v1/catalog", timeout=30) as response:
        if response.headers.get("X-Argus-Snapshot") != pin:
            raise ValueError("catalog snapshot changed")
        catalog = json.loads(bounded(response, 4 * MIB), object_pairs_hook=verify_seal.unique)
    if (not isinstance(catalog, dict) or catalog.get("version") != "argus.gateway-catalog/v1" or
            catalog.get("snapshot") != pin or not isinstance(catalog.get("profiles"), list)):
        raise ValueError("unexpected catalog")
    seen = set()
    profiles = []
    for row in catalog["profiles"]:
        profile = row["profile"]
        if not isinstance(profile, str) or not profile or profile in seen or not re.fullmatch(
                r"sha256:[a-f0-9]{64}", row["revision"]):
            raise ValueError("invalid catalog identity")
        seen.add(profile)
        entry = entries.get(profile)
        if (entry and row.get("seal_sha256") != entry["seal_sha256"]) or (
                not entry and ("seal_sha256" in row or row.get("eligibility") == "archived")):
            raise ValueError("catalog contradicts the pinned ledger")
        profiles.append({k: row[k] for k in ("profile", "title", "revision", "eligibility")})
    result["catalog"] = {"source": "gateway_advertisement", "profiles": profiles}
    result["entries"] = [{k: row[k] for k in ("profile", "title", "verdict", "seal_sha256")}
                         for row in entries.values()]
    return result


def fetch_archive(a, trusted):
    """Read a pinned public snapshot, without requiring a payment or any worker."""
    reader, url, pin, ledger = pinned_ledger(a, trusted)
    matches = [row for row in ledger["entries"] if row["profile"] == a.request]
    if len(matches) != 1:
        raise ValueError("expected exactly one matching entry")
    entry = matches[0]
    seal = entry["seal_sha256"]
    if not re.fullmatch(r"sha256:[a-f0-9]{64}", seal):
        raise ValueError("invalid seal identifier")
    if a.mcp:
        version = a.protocol or PROTOCOL

        def rpc(n, method, params):
            headers = {"Accept": "application/json, text/event-stream"}
            if version == PROTOCOL:
                params["_meta"] = {"io.modelcontextprotocol/protocolVersion": version,
                                   "io.modelcontextprotocol/clientCapabilities": {}}
                headers["Mcp-Method"] = method
                if "name" in params:
                    headers["Mcp-Name"] = params["name"]
            if method != "initialize":
                headers["MCP-Protocol-Version"] = version
            status, h, response = send(url + "/mcp", {"jsonrpc": "2.0", "id": n, "method": method, "params": params}, headers, timeout=30)
            if (status != 200 or h.get("X-Argus-Snapshot") != pin or response.get("id") != n or
                response.get("jsonrpc") != "2.0" or "error" in response or response["result"].get("isError")):
                raise ValueError("MCP request refused or snapshot changed")
            return response["result"]

        if version == PROTOCOL:
            if version not in rpc(1, "server/discover", {})["supportedVersions"]:
                raise ValueError("unavailable MCP version")
        else:
            info = rpc(1, "initialize", {"clientInfo": {"name": "argus-reader", "version": "1"},
                                        "capabilities": {}, "protocolVersion": version})
            if info["protocolVersion"] != version:
                raise ValueError("MCP version changed")
            notification = {"jsonrpc": "2.0", "method": "notifications/initialized"}
            req = urllib.request.Request(url + "/mcp", json.dumps(notification).encode(),
                                         {"Content-Type": "application/json", "MCP-Protocol-Version": version})
            with urllib.request.urlopen(req, timeout=30) as r:
                if r.status != 202:
                    raise ValueError("notification was refused")
        names = {tool["name"] for tool in rpc(2, "tools/list", {})["tools"]}
        if not {"read_ledger", "read_bundle"} <= names:
            raise ValueError("missing public read capability")
        args = {"profile": a.request}
        if rpc(3, "tools/call", {"name": "read_ledger", "arguments": args})["structuredContent"] != entry:
            raise ValueError("MCP entry differs from pinned HTTP ledger")
        result = rpc(4, "tools/call", {"name": "read_bundle", "arguments": args})
        meta = result["structuredContent"]
        if meta["snapshot"] != pin or meta["seal_sha256"] != seal or meta["profile"] != a.request:
            raise ValueError("MCP returned another bundle")
        resources = [part["resource"] for part in result["content"] if part["type"] == "resource"]
        if len(resources) != 1 or resources[0]["mimeType"] != "application/gzip":
            raise ValueError("expected one bundle resource")
        blob = base64.b64decode(resources[0]["blob"], validate=True)
        expected = meta["archive_sha256"]
    else:
        with reader.open(url + "/v1/bundles/" + seal, timeout=30) as r:
            if r.headers.get("X-Argus-Snapshot") != pin or r.headers.get_content_type() != "application/gzip":
                raise ValueError("unexpected snapshot or media type")
            blob = bounded(r, 67 * MIB)
            expected = r.headers.get("X-Argus-Archive")
    if verify_seal.digest(blob) != expected:
        raise ValueError("archive differs from the advertised digest")
    statement = install(blob, a.output, trusted, seal, a.request, entry["verdict"])
    print(json.dumps({"snapshot": pin, "seal": seal, "archive": expected, "verified": True,
                      "profile": a.request, "verdict": statement["verdict"], "output": a.output}))


TOOLS = {"repo-claim": "verify_repo_claim", "poc": "verify_poc"}


def send(url, body, headers, timeout=1200):
    headers = {"Content-Type": "application/json", "User-Agent": "argus-gateway-client", **headers}
    request = urllib.request.Request(url, json.dumps(body).encode(), headers)
    try:
        with urllib.request.urlopen(request, timeout=timeout) as r:
            return r.status, r.headers, document(r)
    except urllib.error.HTTPError as r:
        return r.code, r.headers, document(r)


def over_http(url, operation, body, payment=None):
    """Returns the terms, or the result with its settlement, or neither."""
    paid = {"PAYMENT-SIGNATURE": base64.b64encode(json.dumps(payment).encode()).decode()} if payment else {}
    status, headers, answer = send(url + "/v1/verify/" + operation, body, paid)
    print("POST /v1/verify/%s: %d" % (operation, status), answer.get("error", ""))
    if status == 402:
        return json.loads(base64.b64decode(headers["PAYMENT-REQUIRED"])), None, None
    if status != 200:
        sys.exit("no result: " + json.dumps(answer)[:500])
    return None, answer, json.loads(base64.b64decode(headers.get("PAYMENT-RESPONSE", "e30=")))


def over_mcp(url, operation, body, payment=None):
    """The same by the MCP tool, as the x402 transport for MCP describes it."""
    meta = {"io.modelcontextprotocol/protocolVersion": PROTOCOL, "io.modelcontextprotocol/clientCapabilities": {}}
    if payment:
        meta["x402/payment"] = payment
    status, _, answer = send(url + "/mcp", {"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": TOOLS[operation], "arguments": body, "_meta": meta}},
                             {"Accept": "application/json, text/event-stream", "MCP-Protocol-Version": PROTOCOL, "Mcp-Method": "tools/call", "Mcp-Name": TOOLS[operation]})
    result = answer.get("result", {})
    data = result.get("structuredContent", {})
    print("tools/call %s: %d, isError %s" % (TOOLS[operation], status, result.get("isError")), data.get("error", ""))
    if result.get("isError") and "accepts" in data:
        return data, None, None
    if status != 200 or result.get("isError"):
        sys.exit("no result: " + json.dumps(answer)[:500])
    data["bundle"] = next(c["resource"]["blob"] for c in result["content"] if c["type"] == "resource")
    return None, data, result.get("_meta", {}).get("x402/payment-response", {})


def rehearse(terms):
    """A payment in the right form, from an account that nobody has."""
    return {"x402Version": 2, "accepted": terms, "payload": {"signature": "0x" + secrets.token_hex(65), "authorization": {
        "from": "0x" + secrets.token_hex(20), "to": terms["payTo"], "value": terms["amount"], "validAfter": "0",
        "validBefore": str(int(time.time()) + terms["maxTimeoutSeconds"]), "nonce": "0x" + secrets.token_hex(32)}}}


def payer(path):
    """The key of an account on the test network. A new file gets a new key."""
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    import x402_probe
    if not os.path.exists(path):
        key = secrets.randbelow(x402_probe.N - 1) + 1
        with open(os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600), "w", encoding="ascii") as f:
            f.write("%064x\n" % key)
        print("a new account for the test network is in", path)
    with open(path, encoding="ascii") as f:
        key = int(f.read(), 16)
    print("paying from", x402_probe.address(key))
    return lambda demand: x402_probe.pay(demand, key)


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--url", required=True)
    p.add_argument("--operation", required=True, choices=["browse", "archive", "repo-claim", "poc"])
    p.add_argument("--request", help="a JSON file or profile name. Omit for the browse index")
    p.add_argument("--files", help="the folder with the files of a proof of concept")
    p.add_argument("--output", help="a new folder for the bundle, except when browsing")
    p.add_argument("--trust", help="trusted public key file, required for archive and browse")
    p.add_argument("--snapshot-sha256", help="pinned ledger digest in lowercase hex for archive and browse")
    p.add_argument("--protocol", choices=PROTOCOLS, help="MCP revision for archive retrieval")
    p.add_argument("--mcp", action="store_true", help="call the tool of the MCP server")
    p.add_argument("--payer", metavar="FILE", help="the key of an account on Base Sepolia that has test USDC")
    a = p.parse_args()
    if a.operation == "browse":
        if (not a.trust or not re.fullmatch("[a-f0-9]{64}", a.snapshot_sha256 or "") or a.mcp or
                any(x is not None for x in (a.files, a.payer, a.output, a.protocol))):
            p.error("browse needs --trust and --snapshot-sha256 and accepts only an optional --request")
        view = browse(a, verify_seal.parse_key(verify_seal.read(a.trust, 4096)))
        print(json.dumps(view, ensure_ascii=True, allow_nan=False).replace("<", "\\u003c").replace(">", "\\u003e"))
        return
    if not a.request or not a.output:
        p.error("this operation requires --request and --output")
    if os.path.lexists(a.output) or not os.path.isdir(os.path.dirname(os.path.abspath(a.output))):
        p.error("--output has to be a new folder in an existing one")
    trusted = verify_seal.parse_key(verify_seal.read(a.trust, 4096)) if a.trust else None
    if a.operation == "archive":
        if a.files or a.payer or not trusted or not re.fullmatch("[a-f0-9]{64}", a.snapshot_sha256 or "") or (a.protocol and not a.mcp):
            p.error("archive requires --trust and --snapshot-sha256, forbids --files and --payer and accepts --protocol only with --mcp")
        return fetch_archive(a, trusted)
    if a.protocol or a.snapshot_sha256:
        p.error("unexpected protocol or snapshot option for this operation")
    if a.operation == "repo-claim":
        body = {"profile": a.request}
    else:
        with open(a.request, encoding="utf-8") as f:
            body = json.load(f)
        for folder, folders, names in os.walk(a.files) if a.files else ():
            folders[:] = [x for x in folders if not x.startswith(".")]
            for name in names:
                path = os.path.join(folder, name)
                with open(path, encoding="utf-8") as f:
                    body["files"][os.path.relpath(path, a.files).replace(os.sep, "/")] = f.read()
    url, call = a.url.rstrip("/"), over_mcp if a.mcp else over_http
    demand, answer, settled = call(url, a.operation, body)
    if demand:
        terms = demand["accepts"][0]
        print("terms: %s millionths of %s on %s to %s" % (terms["amount"], terms["extra"]["name"], terms["network"], terms["payTo"]))
        with urllib.request.urlopen(url + "/", timeout=30) as r:
            rehearsal = json.load(r)["mode"] == "dry-run"
        if a.payer and rehearsal:
            sys.exit("a simulated request cannot use a payer key")
        if a.payer:
            payment = payer(a.payer)(demand)
        elif rehearsal:
            print("paying with a rehearsed payment")
            payment = rehearse(terms)
        else:
            sys.exit("this gateway wants a real payment: use a wallet, or --payer on the test network")
        demand, answer, settled = call(url, a.operation, body, payment)
        if demand:
            sys.exit("the payment was refused: " + demand["error"])
        print("settlement:", json.dumps(settled))
        if settled.get("transaction"):
            print("look it up: https://%sbasescan.org/tx/%s" % ("sepolia." if terms["network"] == "eip155:84532" else "", settled["transaction"]))
    install(base64.b64decode(answer["bundle"], validate=True), a.output, trusted, answer["seal_sha256"],
            a.request if a.operation == "repo-claim" else None, answer["verdict"])
    if not trusted:
        print("Integrity only. Signer identity was not independently trusted.", file=sys.stderr)
    receipt = answer["receipt"]
    print("verdict: %s, payment: %s, run %s" % (answer["verdict"], answer["payment"], answer["assessment"]["run_id"]))
    if receipt:
        r = receipt["receipt"]
        print("receipt: %s %s, %s, %d checks, %s" % (r["version"], r["state"], r["observation"]["operation"], r["observation"]["tests_run"], receipt["sha256"]))
    print("bundle: %s, seal %s" % (a.output, answer["seal_sha256"]))


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, EOFError, tarfile.TarError, verify_seal.Refused) as exc:
        sys.exit("REFUSED " + ascii(str(exc))[:300])
