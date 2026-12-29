# Release evidence index

[Release contract](../README.md#acceptance-record) · [Assignments](AGENT-TASKS.md) · [Validator](../verifier/scripts/acceptance.py)

The offline validator reconciles 92 requirements and six role demonstrations with 163 task records. It reads the requirement IDs from the README and the task titles and prerequisites from the Markdown cards. It does not run workloads, publish anything, authorize a release or change the research ledger.

## Create the initial index

Use a checkout of the exact candidate commit. Independently authenticate the publisher and the checksum manifest first. Place the reviewed `SHA256SUMS` next to the exact archives it covers. Each line contains a lowercase SHA-256 value, two spaces and a distinct plain filename. Use a separate directory for the index and review evidence. Keep the index outside its own checksum inputs.

Run from the checkout root with Python 3.11 or later. Substitute the actual local paths.

```sh
candidate=/path/to/reviewed/files
reviews=/path/to/review-records
mkdir -p "$reviews"
commit=$(git rev-parse HEAD)
python3 -B verifier/scripts/acceptance.py init \
  --commit "$commit" --manifest "$candidate/SHA256SUMS" \
  --index "$reviews/initial.json"
cp "$reviews/initial.json" "$reviews/review-01.json"
```

`init` verifies every listed file against its digest and creates the index exclusively. Every task starts as `NOT_RUN`. A successful initialization says nothing about release readiness.

## Record the handoff

The `argus.acceptance/v1` index contains one tested commit, the SHA-256 of the exact manifest bytes, the archive map, requirement-to-task links, six role descriptions and a task map. Keep these identities and the generated `expected` and `requires` fields unchanged. A requirement depends on every task in its list. The acceptance controls and role records are identified by their ACC task IDs.

Each completed task needs the following fields.

| Field | Value |
|---|---|
| `status` | `PASS`, `FAIL` or `BLOCKED`. Keep `NOT_RUN` records empty. |
| `owner` and `reviewer` | Distinct, independently verified participants. |
| `date` | UTC review date in `YYYY-MM-DD` format. |
| `environment` and `observed` | Test environment, observed result and enough detail to identify the checked assertion. A correctly preserved historical failure may be a successful preservation test. |
| `evidence` | Plain filename of a sanitized UTF-8 JSON report beside the index. |
| `evidence_sha256` | Lowercase SHA-256 of that report's exact bytes, with no prefix. |

The referenced report repeats `commit` and `manifest_sha256` and includes an `assertions` object keyed by task ID. Each assertion repeats the exact `status`, `environment` and `observed` fields of its corresponding task record. Retain commands, expected and actual values, exits, artifact references and the review decision alongside them. Several tasks can refer to the same report. Use immutable filenames. JSON documents must be regular files of at most 8 MiB each.

A passing `SCOPE-04` assertion also needs a `paid_deployment` object containing the public scope and the specific reviewed outcome. The following shape is valid only after a reviewer has actually observed the disabled behavior.

```json
{
  "paid_deployment": {
    "status": "NOT_APPLICABLE",
    "public_scope": "Only simulated settlement is supported",
    "disabled_test": "PASS",
    "discoverable": false
  }
}
```

For an advertised paid deployment, require a nonempty `public_scope`, `status` of `PASS` and `live_tests` of `PASS` with the separately authorized evidence. The optional exclusion never waives an entire task, simulation coverage, disabled-mode tests or any of the six demonstrations.

## Reconcile decisions

```sh
python3 -B verifier/scripts/acceptance.py check \
  --commit "$commit" --manifest "$candidate/SHA256SUMS" \
  --index "$reviews/review-01.json" --previous "$reviews/initial.json" \
  > "$reviews/review-01.md"
```

`check` renders a Markdown view. Optional `--previous` validates a prior index for the same candidate and lists changed tasks. Store each revision and its reports separately. On a new commit or changed archive, create a fresh index and repeat the applicable checks.

| Exit | Meaning |
|---|---|
| 0 | The specified scope has complete records. |
| 1 | Valid index with outstanding work. The Markdown report identifies it. |
| 2 | Invalid invocation, missing evidence, mismatched bytes or malformed, stale or inconsistent records. |

Before the independent decision, add `--candidate` to check the inputs to [ACC-07](agent-tasks/acc.md#acc-07). Only `ACC-07`, `DIST-01e` and `ACC-08` may remain untested in that view. A failed or blocked decision still holds the candidate. The default final check requires all 163 records. A task cannot pass while any prerequisite lacks a passing review.

This is a consistency check. Human reviewers must establish the authenticity of the commit, signature, complete distribution inventory, reviewer identities and assertions. The validator checks file bindings and declarations. It cannot independently establish that tests ran or that a publication is reachable. The [regression suite](../verifier/scripts/test_acceptance.py) uses disposable synthetic examples only.
