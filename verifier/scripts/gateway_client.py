#!/usr/bin/env python3
"""A small client of the gateway, with Python's standard library alone.

    python3 gateway_client.py --url http://127.0.0.1:8402 --operation poc --request poc.json --files DIR --output NEW_DIR

It asks for the terms, pays and unpacks the sealed bundle, over HTTP or, with
--mcp, by calling the tools of the MCP server. To a gateway in dry-run mode it
sends a made-up payment that is worth nothing. With --payer FILE it pays test
USDC on Base Sepolia from the account of that key, which it makes if there is no
such file. For real money use a wallet with an x402 client.
"""
import argparse
import base64
import io
import json
import os
import secrets
import sys
import tarfile
import time
import urllib.error
import urllib.request


PROTOCOL = "2026-07-28"
TOOLS = {"repo-claim": "verify_repo_claim", "poc": "verify_poc"}


def send(url, body, headers):
    headers = {"Content-Type": "application/json", "User-Agent": "argus-gateway-client", **headers}
    request = urllib.request.Request(url, json.dumps(body).encode(), headers)
    try:
        with urllib.request.urlopen(request, timeout=1200) as r:
            return r.status, r.headers, json.load(r)
    except urllib.error.HTTPError as r:
        return r.code, r.headers, json.load(r)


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
    p.add_argument("--operation", required=True, choices=["repo-claim", "poc"])
    p.add_argument("--request", required=True, help="a JSON file, or the name of a profile")
    p.add_argument("--files", help="the folder with the files of a proof of concept")
    p.add_argument("--output", required=True, help="a new folder for the bundle")
    p.add_argument("--mcp", action="store_true", help="call the tool of the MCP server")
    p.add_argument("--payer", metavar="FILE", help="the key of an account on Base Sepolia that has test USDC")
    a = p.parse_args()
    if os.path.lexists(a.output) or not os.path.isdir(os.path.dirname(os.path.abspath(a.output))):
        p.error("--output has to be a new folder in an existing one")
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
    os.mkdir(a.output, 0o700)
    with tarfile.open(fileobj=io.BytesIO(base64.b64decode(answer["bundle"])), mode="r:gz") as t:
        for m in t:
            if not m.isfile() or os.path.basename(m.name) != m.name:
                sys.exit("the bundle holds an unexpected entry")
            with open(os.path.join(a.output, m.name), "xb") as f:
                f.write(t.extractfile(m).read())
    receipt = answer["receipt"]
    print("verdict: %s, payment: %s, run %s" % (answer["verdict"], answer["payment"], answer["assessment"]["run_id"]))
    if receipt:
        r = receipt["receipt"]
        print("receipt: %s %s, %s, %d checks, %s" % (r["version"], r["state"], r["observation"]["operation"], r["observation"]["tests_run"], receipt["sha256"]))
    print("bundle: %s, seal %s" % (a.output, answer["seal_sha256"]))


if __name__ == "__main__":
    main()
