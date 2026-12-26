"""Reconcile an independently pinned, append-only review log with an immutable reference."""
from datetime import date, datetime, timezone
import hashlib
import json
import re

from check_reference import require
import compare_runs
import verify_seal as seals
import witness_index as intake

MAX_EVENTS = 256
MAX_LINE = 4096
DIGEST = r"sha256:[0-9a-f]{64}"
FIELDS = {"version", "previous", "date", "author", "reviewer", "privacy_reviewed",
          "decision_url", "action", "target", "reason"}
ADDITIONS = {"WITNESS", "SUPERSEDED"}


def parse(raw, pin, base, prior):
    """The authority is the independently supplied pin. A hash chain alone cannot authenticate a review."""
    require(pin == seals.digest(raw), "expected an independently approved journal digest")
    require(raw.endswith(b"\n") and b"\r" not in raw and 0 < raw.count(b"\n") <= MAX_EVENTS,
            "use a nonempty bounded LF-terminated journal")
    previous, day = base, date.min
    digest = hashlib.sha256()
    chain = {base}
    events = []
    for line in raw[:-1].split(b"\n"):
        require(0 < len(line) <= MAX_LINE, "invalid event line length")
        event = json.loads(line.decode(), object_pairs_hook=compare_runs.unique)
        require(type(event) is dict and event.get("version") == "argus.review-event/v1", "invalid event")
        action = event.get("action")
        require(action in ("DISPUTED", "WITHDRAWN", "WITHHELD", "REINSTATED", "SUPERSEDED", "WITNESS"),
                "unsupported disposition")
        expected = FIELDS
        if action in ADDITIONS:
            expected = expected | {"evidence", "signer", "bundle_url"}
            if action == "SUPERSEDED":
                expected = expected | {"coverage_reason"}
            else:
                expected = expected | {"submission_sha256", "review_sha256"}
        require(set(event) == expected and event["privacy_reviewed"] is True and
                all(type(event[k]) is str for k in expected - {"privacy_reviewed"}),
                "missing approval, unexpected fields or invalid field type")
        require(event["previous"] == previous, "event does not extend the accepted journal")
        observed = date.fromisoformat(event["date"])
        require(day <= observed <= datetime.now(timezone.utc).date() and observed.isoformat() == event["date"],
                "invalid review date or date order")
        day = observed
        require(all(re.fullmatch(intake.HANDLE, event[k]) for k in ("author", "reviewer")) and
                event["author"] != event["reviewer"], "independent reviewer required")
        require(re.fullmatch(intake.PUBLIC + r"issues/[1-9][0-9]*#issuecomment-[1-9][0-9]*",
                             event["decision_url"]), "expected a public review link")
        require(seals.valid_text(event["reason"]), "a public reason is required")
        if action in ADDITIONS:
            require(all(re.fullmatch(DIGEST, event[k]) for k in ("evidence", "signer")) and
                    re.fullmatch(intake.PUBLIC + r"tree/[a-f0-9]{40}/(?:witnesses|corrections)/[a-z0-9-]+/[a-z0-9-]+",
                                 event["bundle_url"]), "expected an immutable evidence reference")
        if action == "WITNESS":
            require(all(re.fullmatch(DIGEST, event[k]) for k in ("submission_sha256", "review_sha256")),
                    "bind the exact witness submission and decision")
        digest.update(line + b"\n")
        previous = "sha256:" + digest.hexdigest()
        chain.add(previous)
        events.append(dict(event, id=previous))
    require(prior is None or prior in chain, "previously approved journal is not a prefix")
    return events


def headlines(claims):
    result = {}
    seen = set()
    for c in claims:
        name = c["id"]
        require(type(name) is str and re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,127}", name)
                and name not in seen and type(c["headline"]) is bool, "invalid or duplicate claim")
        seen.add(name)
        if c["headline"]:
            require(c["support"] in ("check", "record", "unformalized") and
                    c["status"] in ("CHECKED", "NOT_CHECKED", "BEYOND_CHECKS"), "unknown claim classification")
            result[name] = c["support"] + "/" + c["status"]
    return result


def delta(before, after):
    return dict(added=sorted(after.keys() - before.keys()),
                removed=sorted(before.keys() - after.keys()),
                reclassified={name: [before[name], after[name]] for name in sorted(before.keys() & after.keys())
                              if before[name] != after[name]})


def revision(base, event, folder, verifier, view):
    bundle = folder / "bundle"
    require(not bundle.is_symlink() and bundle.is_dir(), "expected a plain revision bundle")
    require({p.name for p in folder.iterdir()} == {"bundle", "ledger.pub"}, "unexpected revision inputs")
    identity, normalized = compare_runs.inspect(bundle, folder / "ledger.pub", verifier)
    subject = identity["subject"]
    require(identity["verification"] == "signature-inventory-and-derivation"
            and normalized is not None and identity["seal"] == event["evidence"]
            and identity["signer"] == event["signer"] and subject["repository"] == view["source"]
            and subject["profile"] == base["profile"] and re.fullmatch(r"[a-f0-9]{40}", subject["commit"]),
            "replacement does not match the approved evidence")
    raw = seals.read(bundle / "seal.json", 256 << 10)
    require(seals.digest(raw) == event["evidence"], "replacement changed")
    expected = {a["path"]: a["sha256"] for a in json.loads(raw)["statement"]["artifacts"]}

    def load(name):
        body = seals.read(bundle / name, seals.MAX_FILE)
        require(seals.digest(body) == expected[name], "unbound revision metadata")
        return json.loads(body, object_pairs_hook=compare_runs.unique)

    profile, outcome = load("profile.json"), load("assessment.json")
    declared = {c["id"]: c for c in profile["claims"]}
    require(len(declared) == len(profile["claims"]) == len(outcome["claims"]) and
            all(declared[c["id"]]["headline"] is c["headline"] for c in outcome["claims"]),
            "inconsistent headline map")
    claims = [dict(c, support=declared[c["id"]]["support"]) for c in outcome["claims"]]
    return dict(run=subject["run_id"], commit=subject["commit"], revision=expected["profile.json"],
                verdict=identity["verdict"], headlines=headlines(claims))


def load_extra(base, event, directory, verifier, reviews, view, runs):
    require(directory is not None and verifier is not None, "verified supplementary evidence required")
    directory, verifier = directory.resolve(strict=True), verifier.resolve(strict=True)
    require(not verifier.is_relative_to(directory), "do not load a submitted program")
    folder = directory / event["evidence"][7:]
    require(not folder.is_symlink() and folder.is_dir(), "supplementary evidence not found")
    if event["action"] == "SUPERSEDED":
        return revision(base, event, folder, verifier, view)
    require(reviews is not None, "independent witness approval required")
    reviews = reviews.resolve(strict=True)
    require(reviews.is_dir() and not reviews.is_relative_to(directory), "use a separate approvals directory")
    review = reviews / (event["submission_sha256"][7:] + ".json")
    before = seals.read(review, 16 << 10)
    require(seals.digest(before) == event["review_sha256"], "approval changed")
    item = intake.screen(folder, view, runs, verifier, reviews)
    require(seals.read(review, 16 << 10) == before and
            item["submission_sha256"] == event["submission_sha256"], "witness intake has changed")
    require(item["status"] == "REVIEWED" and item["reference_seal"] == event["target"] and
            item["seal"] == event["evidence"] and item["operator"] == event["author"] and
            all(item[k] == event[k] for k in ("reviewer", "decision_url", "signer", "bundle_url")),
            "witness decision differs from the publication approval")
    return item


def attach(view, path, pin, prior=None, directory=None, verifier=None, reviews=None):
    """Attach reviewed history only after all inputs are accepted. Never edit the sealed records."""
    require("history" not in view, "rebuild a fresh view before applying the journal")
    raw = seals.read(path, MAX_EVENTS * (MAX_LINE + 1))
    events = parse(raw, pin, view["digests"]["ledger.json"], prior)
    runs = {e["run_id"]: e for e in view["entries"]}
    originals = {e["seal_sha256"]: e for e in runs.values()}
    owner = {key: key for key in originals}
    state = {key: "ORIGINAL" for key in originals}
    kind = {}
    hidden = set()
    for event in events:
        target, action = event["target"], event["action"]
        require(target in owner and target not in hidden, "unknown or permanently withheld target")
        if action in ADDITIONS:
            extra = event["evidence"]
            require(extra not in owner and (action != "WITNESS" or target in originals),
                    "conflicting or invalid evidence identity")
            require(kind.get(target) != "WITNESS" and state[target] != "SUPERSEDED",
                    "cannot branch a replacement chain")
            owner[extra] = owner[target]
            kind[extra], state[extra] = action, "ACTIVE"
            if action == "SUPERSEDED":
                state[target] = action
        elif action == "REINSTATED":
            require(state[target] in ("WITHDRAWN", "DISPUTED"), "no reversible disposition")
            state[target] = "ORIGINAL" if target in originals else "ACTIVE"
        elif action == "WITHHELD":
            require(target not in originals, "withhold the entire reference distribution for privacy review")
            state[target] = action
            hidden.add(target)
        else:
            require(state[target] in ("ORIGINAL", "ACTIVE") or
                    (state[target] == "DISPUTED" and action == "WITHDRAWN"), "conflicting disposition")
            state[target] = action

    groups = {key: dict(status=state[key], events=[], records={}) for key in originals}
    known = set(runs)
    witness_rows = []
    coverage = {key: headlines(e["claims"]) for key, e in originals.items()}
    for event in events:
        target, action = event["target"], event["action"]
        base, group = originals[owner[target]], groups[owner[target]]
        item = {k: event[k] for k in ("id", "action", "target", "date")}
        group["events"].append(item)
        masked = target in hidden or event.get("evidence") in hidden
        if not masked or action == "WITHHELD":
            item.update({k: event[k] for k in ("reviewer", "reason", "decision_url")})
        if action not in ADDITIONS:
            continue
        key = item["evidence"] = event["evidence"]
        record = group["records"][key] = dict(status=state[key], previous=target, kind=action)
        if key in hidden:
            continue  # Never open, copy or embed the restricted submission.
        extra = load_extra(base, event, directory, verifier, reviews, view, runs)
        require(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,127}", extra["run"]) and extra["run"] not in known,
                "duplicate or invalid run identity")
        known.add(extra["run"])
        record.update(extra, status=state[key], signer=event["signer"], bundle_url=event["bundle_url"])
        if action == "WITNESS":
            if state[key] == "ACTIVE":
                witness_rows.append(extra)
        elif target not in hidden:
            coverage[key] = extra["headlines"]
            item["delta"] = delta(coverage[target], coverage[key])
            reason = event["coverage_reason"]
            require((not any(item["delta"].values()) and not reason) or seals.valid_text(reason),
                    "headline changes require a coverage rationale")
            item["coverage_reason"] = reason
        else:
            coverage[key] = extra["headlines"]
            require(seals.valid_text(event["coverage_reason"]), "explain the unavailable comparison")
    counts = intake.summarize(witness_rows)
    view["history"] = dict(journal=pin, event_count=len(events), active_witnesses=counts["reviewed_runs"],
                           disagreements=counts["open_disagreements"], operators=counts["distinct_operators"])
    for key, group in groups.items():
        if group["events"]:
            entry = originals[key]
            entry["history"] = group
            kinds = sorted({r["comparison"] for r in group["records"].values()
                            if r["kind"] == "WITNESS" and r["status"] == "ACTIVE"})
            entry["reproduction"] = " ".join(kinds) or "UNAVAILABLE"
