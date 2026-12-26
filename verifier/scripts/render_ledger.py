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
import tempfile
from urllib.parse import quote

from check_reference import ROOT, inspect, require
from check_schemas import load
import verify_seal as seals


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
<span class="state">{verdict}</span></summary>
<div class="body">
<p>{detail_counts}</p><p>Audit · {escape(e["audit"])} &nbsp; Run receipt · {"present" if e["receipt"] else "absent"}
 &nbsp; Independent comparison · unavailable</p>
{missing}{bullets([e["problem"], *e["reasons"], *e["notes"]])}
<h3>Claims and source references</h3><ul class="claims">{claim_rows}</ul>
<details><summary>Observed and missing checks</summary>{bullets(observed + absent + unexpected)}</details>
<details><summary>Exceptions and limitations</summary>{exceptions}</details>
<h3>Evidence identity</h3>
<p class="identity">Run · <a href="#{run}">{run}</a><br>Profile · {escape(e["revision"])}<br>
Seal · {escape(e["seal_sha256"])}<br>Recorded · {escape(e["sealed_at"])} · {escape(e["processor"])}</p>
<nav aria-label="Evidence for {run}">{" ".join(targets)}</nav>
<a href="#filters">Back to filters</a></div></details></article>'''


def html(view):
    # Static nodes are escaped even though the input is a fixed, authenticated snapshot.
    template = Template(Path(__file__).with_name("ledger_view.html").read_text(encoding="utf-8"))
    archive = "https://github.com/Animus-OSC/argus-crypto/blob/" + view["snapshot"]
    source = view["source"] + "/blob/" + view["commit"]
    rows = "\n".join(card(e, source, archive) for e in view["entries"])
    summary = view["summary"]
    data = json.dumps(view, ensure_ascii=True, separators=(",", ":")).replace("<", "\\u003c")
    return template.substitute(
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
    args = parser.parse_args()
    try:
        view = project(ROOT)
        result = html(view) if args.format == "html" else json.dumps(view, ensure_ascii=False, indent=2) + "\n"
        publish(args.output, result.encode("utf-8"))
    except (OSError, ValueError, KeyError, RecursionError, seals.Refused) as error:
        print(f"cannot export reference view: {error}", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
