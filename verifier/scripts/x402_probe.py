#!/usr/bin/env python3
"""Asks a gateway and its real facilitator whether they understand each other.

    python3 x402_probe.py --url http://127.0.0.1:8402 --profile crypto-notes/000010/quick

It makes a new account that owns nothing, signs a correct payment with it and
sends it to a gateway in testnet mode. The facilitator has to refuse it for want
of money. Then it sends the same payment with a broken signature, which has to be
refused for another reason. No money moves and no run starts. The key of the
account is thrown away. Python's standard library is enough.
"""
import argparse
import base64
import json
import secrets
import sys
import time
import urllib.error
import urllib.request

P = 2**256 - 2**32 - 977
N = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141
G = (0x79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798, 0x483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8)
MASK = 2**64 - 1


def keccak256(data):
    state = [0] * 25
    data += b"\x01" + bytes(-(len(data) + 1) % 136)
    data = data[:-1] + bytes([data[-1] | 0x80])
    for block in range(0, len(data), 136):
        for i in range(17):
            state[i] ^= int.from_bytes(data[block + 8 * i:block + 8 * i + 8], "little")
        r = 1
        for _ in range(24):
            c = [state[x] ^ state[x + 5] ^ state[x + 10] ^ state[x + 15] ^ state[x + 20] for x in range(5)]
            d = [c[x - 1] ^ turn(c[(x + 1) % 5], 1) for x in range(5)]
            state = [state[i] ^ d[i % 5] for i in range(25)]
            x, y, lane = 1, 0, state[1]
            for t in range(24):
                x, y = y, (2 * x + 3 * y) % 5
                state[x + 5 * y], lane = turn(lane, (t + 1) * (t + 2) // 2 % 64), state[x + 5 * y]
            for y in range(0, 25, 5):
                row = state[y:y + 5]
                for x in range(5):
                    state[y + x] = row[x] ^ (~row[(x + 1) % 5] & row[(x + 2) % 5])
            for j in range(7):
                r = (r << 1 ^ (r >> 7) * 0x171) % 256
                if r & 2:
                    state[0] ^= 1 << ((1 << j) - 1)
    return b"".join(x.to_bytes(8, "little") for x in state[:4])


def turn(x, n):
    return (x << n | x >> (64 - n)) & MASK if n else x


def add(p, q):
    if p is None or q is None:
        return p or q
    if p[0] == q[0]:
        if (p[1] + q[1]) % P == 0:
            return None
        m = 3 * p[0] * p[0] * pow(2 * p[1], -1, P) % P
    else:
        m = (q[1] - p[1]) * pow(q[0] - p[0], -1, P) % P
    x = (m * m - p[0] - q[0]) % P
    return x, (m * (p[0] - x) - p[1]) % P


def multiply(n, p):
    out = None
    while n:
        if n & 1:
            out = add(out, p)
        p, n = add(p, p), n >> 1
    return out


def address(key):
    x, y = multiply(key, G)
    digits = keccak256(x.to_bytes(32, "big") + y.to_bytes(32, "big"))[12:].hex()
    return "0x" + "".join(c.upper() if h > "7" else c for c, h in zip(digits, keccak256(digits.encode()).hex()))


def sign(key, digest):
    z = int.from_bytes(digest, "big")
    while True:
        k = secrets.randbelow(N - 1) + 1
        x, y = multiply(k, G)
        r = x % N
        s = pow(k, -1, N) * (z + r * key) % N
        if x < N and r and s:
            v = y & 1
            if s > N // 2:
                s, v = N - s, v ^ 1
            return r.to_bytes(32, "big") + s.to_bytes(32, "big") + bytes([27 + v])


def word(value):
    return (int(value, 16) if isinstance(value, str) and value.startswith("0x") else int(value)).to_bytes(32, "big")


def digest(terms, a):
    """The EIP-712 digest of TransferWithAuthorization from EIP-3009."""
    domain = keccak256(keccak256(b"EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)")
                       + keccak256(terms["extra"]["name"].encode()) + keccak256(terms["extra"]["version"].encode()) + word(terms["network"].split(":")[1]) + word(terms["asset"]))
    message = keccak256(keccak256(b"TransferWithAuthorization(address from,address to,uint256 value,uint256 validAfter,uint256 validBefore,bytes32 nonce)")
                        + b"".join(word(a[k]) for k in ("from", "to", "value", "validAfter", "validBefore", "nonce")))
    return keccak256(b"\x19\x01" + domain + message)


def pay(demand, key):
    """A payment for the terms, signed with the key of an account on a test network.

    This arithmetic is not hardened against somebody who measures it, so never
    use it with a key that holds real money."""
    terms = demand["accepts"][0]
    if terms["network"] != "eip155:84532":
        sys.exit("not a test network")
    authorization = {"from": address(key), "to": terms["payTo"], "value": terms["amount"], "validAfter": "0",
                     "validBefore": str(int(time.time()) + terms["maxTimeoutSeconds"]), "nonce": "0x" + secrets.token_hex(32)}
    return {"x402Version": 2, "resource": demand["resource"], "accepted": terms, "payload": {"signature": "0x" + sign(key, digest(terms, authorization)).hex(), "authorization": authorization}}


def post(url, body, payment=None):
    headers = {"Content-Type": "application/json", "User-Agent": "argus-x402-probe"}
    if payment:
        headers["PAYMENT-SIGNATURE"] = base64.b64encode(json.dumps(payment).encode()).decode()
    try:
        with urllib.request.urlopen(urllib.request.Request(url, json.dumps(body).encode(), headers), timeout=120) as r:
            return r.status, r.headers, r.read()
    except urllib.error.HTTPError as r:
        return r.code, r.headers, r.read()


def main():
    assert keccak256(b"").hex() == "c5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470"
    assert keccak256(b"a" * 200).hex() == "96ea54061def936c4be90b518992fdc6f12f535068a256229aca54267b4d084d"
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--url", required=True, help="a gateway in testnet mode")
    p.add_argument("--profile", required=True, help="a live profile of it")
    a = p.parse_args()
    url, body = a.url.rstrip("/") + "/v1/verify/repo-claim", {"profile": a.profile}
    status, headers, _ = post(url, body)
    if status != 402:
        sys.exit("the gateway asks for no payment: status %d" % status)
    payment = pay(json.loads(base64.b64decode(headers["PAYMENT-REQUIRED"])), secrets.randbelow(N - 1) + 1)
    signature = payment["payload"]["signature"]
    answers = []
    for name, value in (("a correct signature of an empty account", signature), ("the same with a broken signature", signature[:80] + ("1" if signature[80] == "0" else "0") + signature[81:])):
        payment["payload"]["signature"] = value
        status, _, raw = post(url, body, payment)
        answers.append((status, json.loads(raw).get("error")))
        print("%s: %d %s" % (name, *answers[-1]))
    if answers[0][0] == answers[1][0] == 402 and answers[0] != answers[1] and "signature" not in answers[0][1]:
        print("The facilitator read the payment, accepted its signature and refused it for want of money.")
        return 0
    print("The facilitator did not tell the two apart.")
    return 1


if __name__ == "__main__":
    sys.exit(main())
