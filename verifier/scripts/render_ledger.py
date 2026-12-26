#!/usr/bin/env python3
"""Export a static, searchable HTML or machine-readable view of the verified archive."""

import argparse
from collections import Counter
from html import escape
import json
import os
from pathlib import Path
from string import Template
import sys
import subprocess
import tempfile
from urllib.parse import quote

from check_reference import ROOT, inspect, require
from check_schemas import load
import verify_seal as seals
import ledger_history


def reconcile(stages, observations):
    """Reconcile by name, preserving unplanned observations and multiplicity."""
    planned = Counter(s["name"] for s in stages)
    reported = Counter(o["name"] for o in observations)
    states = Counter(o["state"] for o in observations)
    absent = list((planned - reported).elements())
    extras = list((reported - planned).elements())
    counts = dict(planned=sum(planned.values()), reported=len(observations),
                  passed=states["PASS"], failed=states["FAIL"], skipped=states["NOT_RUN"],
                  blocked=states["BLOCKED"], uncertain=states["UNCERTAIN"], missing=len(absent),
                  unexpected=len(extras), ignored_subtests=sum(o.get("ignored", 0) for o in observations))
    require(sum(counts[k] for k in ("passed", "failed", "skipped", "blocked", "uncertain"))
            == len(observations), "unknown check state")
    return counts, absent, extras


def project(root):
    pins, totals, _, _ = inspect(root)
    ledger = root / "ledger"
    view = load(ledger / "ledger.json")
    running = Counter()
    for entry in view["entries"]:
        profile = load(ledger / entry["bundle"] / "profile.json")
        counts, absent, extras = reconcile(profile["stages"], entry["checks"])
        running.update(counts)
        entry.update(counts=counts, absent=absent, unexpected=extras,
                     revision=pins["profiles"][entry["profile"]]["profile_sha256"],
                     reproduction="UNAVAILABLE")
        entry.pop("reproduce")  # The reader never offers execution.
    for key in ("planned", "reported", "passed", "failed", "missing"):
        require(running[key] == totals["absent" if key == "missing" else key],
                f"reference mismatch in {key}")
    return dict(version="argus.ledger-view/v1", snapshot=pins["snapshot"],
                source=view["repository"], commit=view["commit"], signer=view["signer"],
                producer=view["tool"], limitations=view["limitations"], digests=pins["files"],
                summary=totals, counts=dict(running), entries=view["entries"])


def external(url, text):
    return (f'<a href="{escape(url)}" target="_blank" rel="noopener noreferrer" '
            f'title="Online reference">{escape(text)} ↗</a>')


def bullets(items):
    return "<ul>" + "".join(f"<li>{escape(x)}</li>" for x in items if x) + "</ul>" if any(items) else ""


def claim(c, run, source):
    anchor = escape(run + "-" + c["id"])
    location = c["quote"]
    url = f'{source}/{quote(location["file"])}#L{location["line"]}'
    reference = external(url, f'{location["file"]} · L{location["line"]}')
    kind = "Headline" if c["headline"] else "Supporting"
    limit = f'<p>Disclosed limit · {escape(c["limit"]["text"])}</p>' if c["limit"] else ""
    return f'''<li id="{anchor}" tabindex="-1">
<a href="#{anchor}">{escape(c["id"])}</a> · {kind} · {escape(c["support"])}
<strong>{escape(c["status"])}</strong>
<p>{escape(location["text"])}</p><p>{escape(c["detail"])}</p>{limit}{reference}</li>'''


def history_panel(entry):
    if "history" not in entry:
        return ""
    group = entry["history"]

    def anchor(key):
        return "seal-" + key[7:]

    def link(key):
        return f'<a href="#{anchor(key)}">{escape(key)}</a>'

    notices, revisions = [], []
    for event in group["events"]:
        identity = "event-" + event["id"][7:]
        message = (f'<a href="#{identity}">{event["action"]}</a> · {event["date"]}'
                   f'<p>Target · {link(event["target"])}</p>')
        if "evidence" in event:
            message += f'<p>Linked evidence · {link(event["evidence"])}</p>'
        if "reason" in event:
            message += (f'<p>{escape(event["reason"])}</p><p>Reviewed by {escape(event["reviewer"])} · '
                        + external(event["decision_url"], "Decision") + "</p>")
        else:
            message += "<p>Prior review details withheld.</p>"
        if "delta" in event:
            change = event["delta"]
            message += "<h4>Headline coverage changes</h4>"
            for field in ("added", "removed"):
                message += f'<p>{field.title()} · {escape(", ".join(change[field]) or "none")}</p>'
            changes = [name + " · " + old + " → " + new
                       for name, (old, new) in change["reclassified"].items()]
            message += "<p>Reclassified · " + escape(", ".join(changes) or "none") + "</p>"
            if event["coverage_reason"]:
                message += f'<p>{escape(event["coverage_reason"])}</p>'
        notices.append(f'<li id="{identity}" tabindex="-1">{message}</li>')
    for key, record in group["records"].items():
        kind = "Witness" if record["kind"] == "WITNESS" else "Replacement"
        material = (f'<b>{kind} · {record["status"]}</b><p>Seal · {link(key)}</p>'
                    f'<p>Linked from · {link(record["previous"])}</p>')
        if record["status"] != "WITHHELD":
            material += (f'<p>Run · {escape(record["run"])} · {escape(record["verdict"])}</p>'
                         f'<p>Signer · {escape(record["signer"])}</p>')
            if kind == "Witness":
                material += (f'<p>Recorded comparison · {escape(record["comparison"])} · '
                             f'Operator · {escape(record["operator"])}</p>')
            else:
                material += (f'<p>Source · {escape(record["commit"])}<br>'
                             f'Profile revision · {escape(record["revision"])}</p>')
            material += external(record["bundle_url"], "Reviewed evidence")
        revisions.append(f'<li id="{anchor(key)}" tabindex="-1">{material}</li>')
    heading = f'<h3>Review history · {group["status"]}</h3>'
    records = '<h3>Linked records</h3><ul class="claims">' + "".join(revisions) + "</ul>" if revisions else ""
    return heading + '<ol class="claims">' + "".join(notices) + "</ol>" + records


def card(e, source, archive):
    run = escape(e["run_id"])
    counts = e["counts"]
    support = " ".join(sorted(set(c["support"] for c in e["claims"])))
    claim_rows = "".join(claim(c, run, source) for c in e["claims"])
    detail_counts = " · ".join(f'{counts[k]} {k.replace("_", " ")}' for k in (
        "failed", "skipped", "blocked", "uncertain", "missing", "unexpected", "ignored_subtests"))
    primary = f'{counts["planned"]} planned / {counts["reported"]} reported / {counts["passed"]} passed'
    missing = bullets([m["what"] + " · " + m["detail"] for m in e["missing"]])
    observed = [f'{c["name"]} · {c["state"]} {c["detail"]}' for c in e["checks"]]
    absent = [f'{name} · ABSENT' for name in e["absent"]]
    unexpected = [f'{name} · EXTRA OBSERVATION' for name in e["unexpected"]]
    exceptions = bullets([f'{x["where"]} · {x["kind"]} × {x["count"]} · {x["detail"]}'
                          for x in e["exemptions"]]) or "<p>No recorded exceptions.</p>"
    verdict = escape(e["verdict"])
    disposition = e.get("history", {}).get("status", "ORIGINAL")
    label = "" if disposition == "ORIGINAL" else f"<small>{disposition}</small>"
    revision = "revision-" + e["revision"][7:]
    seal_id = "seal-" + e["seal_sha256"][7:]
    bundle = "/ledger/" + e["bundle"]
    targets = [
        external(source.replace("/blob/", "/tree/") + "/" + quote(e["folder"]), "Source"),
        external(archive.replace("/blob/", "/tree/") + bundle, "Bundle"),
        *(external(archive + bundle + "/" + name, label) for name, label in (
            ("profile.json", "Profile"), ("assessment.json", "Assessment"),
            ("seal.json", "Seal"), ("results.json", "Audit results"))),
        external(archive + "/ledger/REPRODUCE.md", "Verification guide"),
    ]
    if e["receipt"]:
        targets.append(external(archive + bundle + "/crypto-receipt.json", "Run receipt"))
    return f'''<article data-verdict="{verdict}" data-support="{escape(support)}" data-repeat="{e["reproduction"]}">
<details id="{run}"><summary>
<span><span class="mono">{escape(e["profile"])}</span><b>{escape(e["title"])}</b></span>
<span class="score">{primary}<small>{len(e["claims"])} claims · {len(e["exemptions"])} exceptions</small></span>
<span class="state">{verdict}{label}</span></summary>
<div class="body">
<p>{detail_counts}</p><p>Audit · {escape(e["audit"])} &nbsp; Run receipt · {"present" if e["receipt"] else "absent"}
 &nbsp; Independent comparison · {escape(e["reproduction"].replace(" ", " and "))}</p>
{history_panel(e)}
{missing}{bullets([e["problem"], *e["reasons"], *e["notes"]])}
<h3>Claims and source references</h3><ul class="claims">{claim_rows}</ul>
<details><summary>Observed and missing checks</summary>{bullets(observed + absent + unexpected)}</details>
<details><summary>Exceptions and limitations</summary>{exceptions}</details>
<h3>Evidence identity</h3>
<p class="identity">Run · <a href="#{run}">{run}</a><br>Profile · <a id="{revision}" href="#{revision}">{escape(e["revision"])}</a><br>
Seal · <a id="{seal_id}" href="#{seal_id}">{escape(e["seal_sha256"])}</a><br>Recorded · {escape(e["sealed_at"])} · {escape(e["processor"])}</p>
<nav aria-label="Evidence for {run}">{" ".join(targets)}</nav>
<a href="#filters">Back to filters</a> · <a href="#results">Back to results</a></div></details></article>'''


def html(view):
    # Static nodes are escaped even though the input is a fixed, authenticated snapshot.
    template = Template(Path(__file__).with_name("ledger_view.html").read_text(encoding="utf-8"))
    archive = "https://github.com/Animus-OSC/argus-crypto/blob/" + view["snapshot"]
    source = view["source"] + "/blob/" + view["commit"]
    rows = "\n".join(card(e, source, archive) for e in view["entries"])
    summary = view["summary"]
    data = json.dumps(view, ensure_ascii=True, separators=(",", ":")).replace("<", "\\u003c")
    note = "No reviewed corrections or external reproductions are attached."
    if "history" in view:
        history = view["history"]
        note = (f'{history["event_count"]} review events · {history["active_witnesses"]} active witness runs · '
                f'{history["operators"]} operators · {history["disagreements"]} disagreements. '
                f'Review journal · {history["journal"]}')
    return template.substitute(
        history_note=escape(note),
        rows=rows, data=data, profiles=summary["profiles"], notes=summary["notes"],
        planned=summary["planned"], reported=summary["reported"], passed=summary["passed"],
        failed=summary["failed"], missing=summary["absent"], headlines=summary["headlines"],
        checked=summary["coverage"]["CHECKED"], original=external(archive + "/ledger/LEDGER.md", "Original ledger"),
        limitations=escape(view["limitations"]), producer=escape(view["producer"]),
        snapshot=escape(view["snapshot"]), signer=escape(view["signer"]), commit=escape(view["commit"]))


def publish(path, data):
    # Link a complete file only. A collision cannot replace a prior report or its target.
    temp = tempfile.NamedTemporaryFile(dir=path.parent, delete=False)
    try:
        with temp:
            temp.write(data)
            temp.flush()
            os.fsync(temp.fileno())
        os.link(temp.name, path)
    finally:
        Path(temp.name).unlink(missing_ok=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True, help="new file in an existing trusted directory")
    parser.add_argument("--format", choices=("html", "json"), default="html")
    parser.add_argument("--history", type=Path, help="private approved review journal")
    parser.add_argument("--history-sha256", help="independent sha256:... pin over exact journal bytes")
    parser.add_argument("--prior-history-sha256", help="previously approved prefix digest")
    parser.add_argument("--evidence", type=Path, help="separate directory of reviewed supplements")
    parser.add_argument("--verifier", type=Path, help="trusted installed verifier for supplements")
    parser.add_argument("--reviews", type=Path, help="private witness review directory")
    args = parser.parse_args()
    if not args.history and any(x is not None for x in (args.history_sha256, args.prior_history_sha256,
                                                       args.evidence, args.verifier, args.reviews)):
        parser.error("review options require --history")
    try:
        view = project(ROOT)
        if args.history:
            ledger_history.attach(view, args.history, args.history_sha256, args.prior_history_sha256,
                                  args.evidence, args.verifier, args.reviews)
        result = html(view) if args.format == "html" else json.dumps(view, ensure_ascii=False, indent=2) + "\n"
        publish(args.output, result.encode("utf-8"))
    except (OSError, ValueError, TypeError, KeyError, RecursionError, subprocess.TimeoutExpired, seals.Refused) as error:
        print(f"cannot export reference view: {error}", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
