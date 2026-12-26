#!/usr/bin/env python3
"""Resolve a public key against separate historical and current offline directories."""

import argparse
from datetime import datetime, timezone
import json
from pathlib import Path
import re
import sys

import verify_seal as seal

HERE = Path(__file__).resolve().parents[1]
ROLES = ("ledger", "release", "service", "witness")
EVENTS = ("revoked_at", "retired_at", "replaced_at")
FIELDS = {"fingerprint", "public_key", "role", "owner", "usage",
          "valid_from", "valid_until", "replaced_by", *EVENTS}


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def timestamp(value):
    if value is None:
        return None
    require(isinstance(value, str) and re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z", value),
            "expected UTC timestamp YYYY-MM-DDTHH:MM:SSZ")
    datetime.strptime(value, "%Y-%m-%dT%H:%M:%SZ")
    return value  # Fixed-width UTC seconds sort chronologically.


def unique(pairs):
    obj = dict(pairs)
    require(len(obj) == len(pairs), "duplicate directory field")
    return obj


def validate(doc):
    require(type(doc) is dict and set(doc) == {"version", "revision", "effective_at", "refresh_by", "keys"}
            and doc["version"] == "argus.key-directory/v1", "unsupported directory format")
    require(re.fullmatch(r"[A-Za-z0-9._-]{1,100}", doc["revision"]), "invalid policy revision")
    start, end = timestamp(doc["effective_at"]), timestamp(doc["refresh_by"])
    require(not start or not end or start < end, "invalid directory validity")
    require(isinstance(doc["keys"], list), "expected a key list")
    records = {}
    for item in doc["keys"]:
        require(type(item) is dict and set(item) == FIELDS, "unexpected key fields")
        fp = item["fingerprint"]
        public = item["public_key"]
        require(isinstance(public, str) and public == public.strip()
                and seal.digest(seal.parse_key(public.encode("ascii"))) == fp,
                "public key fingerprint mismatch")
        require(fp not in records, "conflicting key identity")
        require(item["role"] in ROLES and item["usage"] in ("archive_only", "eligible"), "unknown key role or usage")
        owner = item["owner"]
        require(owner is None or (isinstance(owner, str) and owner.strip()
                                  and len(owner) <= 160 and owner.isprintable()), "invalid owner")
        first, last = timestamp(item["valid_from"]), timestamp(item["valid_until"])
        require(not first or not last or first < last, "invalid key validity")
        for field in EVENTS:
            date = timestamp(item[field])
            require(not first or not date or first <= date, "event precedes key validity")
        require((item["replaced_at"] is None) == (item["replaced_by"] is None), "incomplete replacement")
        records[fp] = item
    for fp, item in records.items():
        target = item["replaced_by"]
        if target is None:
            continue
        require(target in records and records[target]["role"] == item["role"], "dangling or cross-role replacement")
        new, date = records[target], item["replaced_at"]
        require(new["valid_from"] and new["valid_from"] <= date and
                all(not new[k] or date < new[k] for k in (*EVENTS, "valid_until")),
                "replacement unavailable at handover")
        # Strictly increasing replacement times also rule out every cycle.
    return records


def read_policy(path, pin):
    if path is None:
        require(pin is None, "policy digest supplied without a policy file")
        return None
    try:
        raw = seal.read(str(path), 1 << 20)
    except FileNotFoundError:
        return None
    digest = seal.digest(raw)
    if pin is not None:
        require(pin == digest, "policy SHA-256 mismatch")
    doc = json.loads(raw.decode("utf-8"), object_pairs_hook=unique)
    return doc, validate(doc), digest, pin is not None


def decide(policy, fingerprint, role, when, confidence):
    out = dict(revision=None, policy_sha256=None, pinned=False, observed_at=when,
               timing=confidence, listed=False, decision="POLICY_UNAVAILABLE")
    if policy is None:
        return out
    doc, keys, digest, pinned = policy
    out.update(revision=doc["revision"], policy_sha256=digest, pinned=pinned,
               effective_at=doc["effective_at"], refresh_by=doc["refresh_by"])
    key = keys.get(fingerprint)
    if key:
        out.update(listed=True, record={k: v for k, v in key.items() if k != "public_key"})
    if key is None:
        decision = "UNKNOWN_KEY"
    elif key["role"] != role:
        decision = "ROLE_MISMATCH"
    elif not pinned:
        decision = "UNPINNED_POLICY"
    elif confidence not in ("independent", "observation") or not when:
        decision = "TIME_UNCONFIRMED"
    elif key["revoked_at"] and when >= key["revoked_at"]:
        decision = "REVOKED"
    elif key["replaced_at"] and when >= key["replaced_at"]:
        decision = "REPLACED"
    elif key["retired_at"] and when >= key["retired_at"]:
        decision = "RETIRED"
    elif key["valid_until"] and when >= key["valid_until"]:
        decision = "EXPIRED"
    elif key["usage"] == "archive_only":
        decision = "ARCHIVE_ONLY"
    elif not all((doc["effective_at"], doc["refresh_by"], key["owner"], key["valid_from"], key["valid_until"])):
        decision = "INCOMPLETE_POLICY"
    elif not doc["effective_at"] <= when < doc["refresh_by"]:
        decision = "POLICY_OUT_OF_DATE"
    elif when < key["valid_from"]:
        decision = "NOT_YET_VALID"
    else:
        decision = "AUTHORIZED_BY_POLICY"
    out["decision"] = decision
    return out


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument("--key", type=Path, required=True)
    parser.add_argument("--role", choices=ROLES, required=True)
    parser.add_argument("--archive-policy", type=Path, default=HERE / "ledger/keys-v1.json")
    parser.add_argument("--archive-sha256", help="independently authenticated sha256:... of archived policy")
    parser.add_argument("--current-policy", type=Path)
    parser.add_argument("--current-sha256", help="independently authenticated sha256:... of fresh policy")
    group = parser.add_mutually_exclusive_group()
    group.add_argument("--confirmed-at", help="independently confirmed historical event time in UTC")
    group.add_argument("--claimed-at", help="unconfirmed signer timestamp in UTC")
    parser.add_argument("--require-current", action="store_true", help="exit 1 unless current policy authorizes this key")
    args = parser.parse_args(argv)
    try:
        fp = seal.digest(seal.parse_key(seal.read(str(args.key), 4096)))
        before = read_policy(args.archive_policy, args.archive_sha256)
        active = read_policy(args.current_policy, args.current_sha256)
        when = timestamp(args.confirmed_at if args.confirmed_at is not None else args.claimed_at)
        now = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
        require(not args.confirmed_at or when <= now, "confirmed event time lies in the future")
        source = "independent" if args.confirmed_at else "signer-claim" if args.claimed_at else "unknown"
        historical = decide(before, fp, args.role, when, source)
        current = decide(active, fp, args.role, now, "observation")
        if before and active and before[3] and active[3]:
            if before[0]["revision"] == active[0]["revision"]:
                require(before[2] == active[2], "conflicting bytes for a policy revision")
            prior = before[1].get(fp)
            if prior and any(prior[k] and prior[k] <= now for k in EVENTS):
                require(current["decision"] != "AUTHORIZED_BY_POLICY", "policy would reactivate an inactive key")
        print(json.dumps(dict(version="argus.key-status/v1", fingerprint=fp, role=args.role,
                              signature_check="NOT_PERFORMED", historical=historical, current=current),
                         sort_keys=True, indent=2))
        return int(args.require_current and current["decision"] != "AUTHORIZED_BY_POLICY")
    except (OSError, TypeError, ValueError, RecursionError, seal.Refused) as error:
        print(json.dumps({"status": "REFUSED", "reason": str(error)}))
        return 2


if __name__ == "__main__":
    sys.exit(main())
