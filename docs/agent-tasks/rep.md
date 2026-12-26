# Independent reproduction · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#independent-reproduction)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [REP-01](rep.md#rep-01) | Separate run verdict, agreement and human review | [DATA-03a](data.md#data-03a) |
| [REP-02](rep.md#rep-02) | Verify both bundles before reporting a comparison | [DATA-02a](data.md#data-02a) · [TRUST-02](trust.md#trust-02) · [REP-01](rep.md#rep-01) |
| [REP-02a](rep.md#rep-02a) | Classify procedural differences before comparing outcomes | [REP-02](rep.md#rep-02) |
| [REP-03](rep.md#rep-03) | Compare normalized observations without losing duplicates | [REP-02a](rep.md#rep-02a) |
| [REP-04](rep.md#rep-04) | Validate and review witness submissions as inert data | [DATA-06a](data.md#data-06a) · [REP-03](rep.md#rep-03) · [OPS-06](ops.md#ops-06) |
| [REP-05](rep.md#rep-05) | Count distinct evidence and expose disagreements | [LED-04](led.md#led-04) · [REP-04](rep.md#rep-04) |
| [REP-05a](rep.md#rep-05a) | Require one inspectable external reproduction | [TRUST-03a](trust.md#trust-03a) · [REP-05](rep.md#rep-05) |

## REP-01

**Separate run verdict, agreement and human review**

**Owner** Reproduction engineer<br>
**Independent review** Independent operator<br>
**Contract** [REP-01](../../README.md#independent-reproduction) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-03a](data.md#data-03a)<br>
**Direct handoff** [REP-02](rep.md#rep-02)

**Inspect** [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py) · [`witnesses/README.md`](../../witnesses/README.md) · [`verifier/schemas`](../../verifier/schemas) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Compare a bundle with itself and inspect how the current agreement message could be mistaken for an independent repetition.

**Design rule.** Store each original verdict, the comparison decision and the human review decision separately. Independence requires a documented relationship and evidence of another execution.

**Work to deliver**

1. Model an internal repeat, another execution by the same operator, an external execution and a claim-map review.
2. Link each event to its evidence, operator declaration and review state.
3. Represent unknown relationships explicitly and calculate execution credit separately from agreement.

**Acceptance cases**

- Self-comparison and another upload of the same evidence contribute zero new executions.
- A second run by one operator is distinct from an independent rerun.
- An altered machine label or key alone grants no independence and a map review leaves both verdicts unchanged.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger ./seal`.

**Review evidence.** Four relationship examples and a table contrasting event count, execution count, operator count and review status.

**Rollback and recheck.** Hide unsupported independence and counts while preserving the original verdicts and raw comparison references.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Independent reproduction](#independent-reproduction--agent-tasks)

## REP-02

**Verify both bundles before reporting a comparison**

**Owner** Reproduction engineer<br>
**Independent review** Independent operator<br>
**Contract** [REP-02](../../README.md#independent-reproduction) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-02a](data.md#data-02a) · [TRUST-02](trust.md#trust-02) · [REP-01](rep.md#rep-01)<br>
**Direct handoff** [REP-02a](rep.md#rep-02a)

**Inspect** [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py) · [`ledger/reproduce.sh`](../../ledger/reproduce.sh) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/cmd/argus-verify/main.go`](../../verifier/cmd/argus-verify/main.go)

**Baseline.** Run compare_runs.py on two disposable folders containing only assessment.json. The current loader reads both without verifying the seals.

**Design rule.** Both wrapper and direct comparison must validate the exact inputs at the requested trust level before presenting any trusted result.

**Work to deliver**

1. Resolve the reference snapshot and run and accept separate trust inputs for each side.
2. Verify both bundles and bind subsequent reads to the verified evidence identities.
3. Return both seal references, trust decisions and side-specific refusal diagnostics through the wrapper and direct tool.

**Acceptance cases**

- A valid pair reaches comparison with two verified identities.
- An absent seal, changed assessment or mismatched required key reports INVALID for the affected side and exit 2.
- An unavailable verifier or missing reference returns an explicit blocked comparison with exit 2 and no credited reproduction.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger ./seal`.

**Review evidence.** Wrapper and direct command exit codes, per-side diagnostics and proof that an invalid input never reaches semantic agreement.

**Rollback and recheck.** Disable comparison publication until both verification paths work. Check that single-bundle verification still reports its original result.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Independent reproduction](#independent-reproduction--agent-tasks)

## REP-02a

**Classify procedural differences before comparing outcomes**

**Owner** Reproduction engineer<br>
**Independent review** Independent operator<br>
**Contract** [REP-02](../../README.md#independent-reproduction) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REP-02](rep.md#rep-02)<br>
**Direct handoff** [CLI-10](cli.md#cli-10) · [REP-03](rep.md#rep-03)

**Inspect** [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/schemas`](../../verifier/schemas)

**Baseline.** Prepare two valid fixture runs with the same profile label but different plan revisions, then a pair with only a different machine description.

**Design rule.** Classify differences by a versioned compatibility policy. An unavailable or incompatible material input prevents semantic comparison even when verdicts match.

**Work to deliver**

1. Match source identity, exact profile and reviewed script digests, plan semantics, runner level and compatible policies.
2. Record producer, toolchain, architecture, CPU features, operating system and effective limits.
3. Document when each contextual difference changes the procedure and emit both values for every mismatch.

**Acceptance cases**

- One changed material input at a time produces NOT_COMPARABLE with the field named.
- Missing required metadata also blocks comparison.
- An allowed host difference remains visible and permits outcome comparison while a required limit mismatch prevents it.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger ./seal`.

**Review evidence.** Field-by-field example pairs, compatibility policy revision and expected decision for each variation.

**Rollback and recheck.** Return an explicit unavailable comparison for unsupported policy combinations and confirm no affected pair is counted as agreement.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Independent reproduction](#independent-reproduction--agent-tasks)

## REP-03

**Compare normalized observations without losing duplicates**

**Owner** Reproduction engineer<br>
**Independent review** Independent operator<br>
**Contract** [REP-03](../../README.md#independent-reproduction) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [REP-02a](rep.md#rep-02a)<br>
**Direct handoff** [CLI-08](cli.md#cli-08) · [REP-04](rep.md#rep-04) · [CI-06](ci.md#ci-06) · [CI-11a](ci.md#ci-11a)

**Inspect** [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py) · [`ledger/reproduce.sh`](../../ledger/reproduce.sh) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/schemas`](../../verifier/schemas)

**Baseline.** Use a fixture with two exemptions sharing kind and location but different counts. The current dictionary projection overwrites one entry.

**Design rule.** Normalize observations with a versioned policy that preserves multiplicity, locations, counts, reasons and disclosure flags. Keep incidental metadata inspectable outside the decision.

**Work to deliver**

1. Compare ordered or unordered collections according to their declared meaning.
2. Report both values and evidence references for check, missing result, claim, theorem inventory, exception, resource cause and verdict differences.
3. Return machine-readable reasons and propagate exit codes through the wrapper.

**Acceptance cases**

- Matching FAILED or INCOMPLETE outcomes can AGREE with exit 0 and both verdicts visible.
- A dropped duplicate, changed disclosure or missing observation yields DIFFERENT with exit 1.
- Time, run ID, elapsed duration and machine-dependent log changes alone preserve agreement.
- NOT_COMPARABLE and INVALID both return 2 with distinct reasons.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger ./seal`.

**Review evidence.** Golden reports for all four states, a duplicate-preservation case and identical exit status from both entry points.

**Rollback and recheck.** Withdraw comparisons generated with the faulty policy, retain prior reports by version and rerun affected fixture pairs before reinstating them.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Independent reproduction](#independent-reproduction--agent-tasks)

## REP-04

**Validate and review witness submissions as inert data**

**Owner** Reproduction engineer<br>
**Independent review** Independent operator<br>
**Contract** [REP-04](../../README.md#independent-reproduction) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [DATA-06a](data.md#data-06a) · [REP-03](rep.md#rep-03) · [OPS-06](ops.md#ops-06)<br>
**Direct handoff** [REP-05](rep.md#rep-05)

**Inspect** [`witnesses/README.md`](../../witnesses/README.md) · [`verifier/schemas`](../../verifier/schemas) · [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Attempt to fill a submission using only the current one-line witness instructions. Identify missing consent, provenance and comparison evidence.

**Design rule.** A contribution must be reviewable without running supplied programs. Public metadata and artifacts must have documented consent and a stable review decision.

**Work to deliver**

1. Provide a template binding snapshot, reference run, witness bundle, public key, operator relationship, permitted environment fields, tool versions and method.
2. Validate the inventory, policy and comparison offline as data only.
3. Record reviewer checks for consent, provenance, trust, comparability and sensitive content, with rationale and stable references.

**Acceptance cases**

- A complete disposable submission reaches review with an evidence-linked decision.
- Missing consent, private data or absent provenance prevents public inclusion.
- A submission containing a harmless execution marker leaves that marker untouched during validation.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger ./seal`.

**Review evidence.** Completed synthetic template, redacted reviewer checklist, decision permalink fixture and proof of zero submitted programs executed.

**Rollback and recheck.** Remove an unapproved candidate from the publication queue, preserve only permitted review records and confirm public indexes omit restricted material.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Independent reproduction](#independent-reproduction--agent-tasks)

## REP-05

**Count distinct evidence and expose disagreements**

**Owner** Reproduction engineer<br>
**Independent review** Independent operator<br>
**Contract** [REP-05](../../README.md#independent-reproduction) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [LED-04](led.md#led-04) · [REP-04](rep.md#rep-04)<br>
**Direct handoff** [REP-05a](rep.md#rep-05a)

**Inspect** [`witnesses/README.md`](../../witnesses/README.md) · [`verifier/scripts/compare_runs.py`](../../verifier/scripts/compare_runs.py) · [`verifier/ledger/ledger.go`](../../verifier/ledger/ledger.go) · [`verifier/ledger/markdown.go`](../../verifier/ledger/markdown.go)

**Baseline.** Use a labeled synthetic pair with a known disagreement plus a duplicate upload and a separate run by the same test operator.

**Design rule.** Deduplicate by verified evidence identity and group by reviewed operator identity. Distinct runs, distinct operators and unresolved disputes measure different facts.

**Work to deliver**

1. Create permanent synthetic agreement and conflict fixtures outside the public witness count.
2. Index repeated submissions and link disputes to both observations and the review decision.
3. Project distinct operator and unresolved dispute totals without changing stored verdicts.

**Acceptance cases**

- Uploading the same bundle twice adds no evidence.
- Two different runs by one operator add one distinct operator in the isolated test index.
- Synthetic cases count zero publicly and a reviewed disagreement remains visible without promoting either verdict.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./ledger ./seal`.

**Review evidence.** Before and after count table, conflicting report, duplicate links and original verdict digest checks.

**Rollback and recheck.** Rebuild totals from reviewed records under the previous counting policy, retaining disputes and reporting any unresolved identity ambiguity.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Independent reproduction](#independent-reproduction--agent-tasks)

## REP-05a

**Require one inspectable external reproduction**

**Owner** Witness coordinator<br>
**Independent review** Independent provenance reviewer<br>
**Contract** [REP-05](../../README.md#independent-reproduction) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [TRUST-03a](trust.md#trust-03a) · [REP-05](rep.md#rep-05)<br>
**Direct handoff** [DIST-01b](dist.md#dist-01b)

> **Condition** External evidence. A consenting independent operator must supply a genuine result. No simulated substitution.

**Inspect** [`witnesses/README.md`](../../witnesses/README.md) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md) · [`verifier/ledger`](../../verifier/ledger)

**Baseline.** Inspect the candidate witness index for a non-synthetic contribution tied to a supported release profile. An empty or unreviewed index cannot satisfy the release requirement.

**Design rule.** Require a separate machine, external operator, distinct key and documented independence. A valid comparable disagreement qualifies equally with agreement.

**Work to deliver**

1. Select a consented external submission for an eligible profile and check its exact snapshot, environment declaration and operator relationship.
2. Reverify both stored bundles and reproduce the comparison without executing submitted content.
3. Check public access to allowed evidence, review rationale and two-way references, or mark the release requirement blocked with the missing evidence.

**Acceptance cases**

- An independent reader can trace the real submission and reproduce AGREE or DIFFERENT from the linked evidence.
- Self-runs, copied evidence, synthetic examples and unverified independence yield no qualifying witness.
- Unavailable public artifacts keep the requirement open.

**Regression check.** Verify both bundles offline using their published identities, then compare operator declarations and machine records.

**Review evidence.** Public evidence links, distinct fingerprints, approved independence record, comparison policy and report, or a precise blocked record if evidence is absent.

**Rollback and recheck.** Reopen the release requirement if eligibility lapses, append a reviewed disposition and verify the witness count and dispute state without editing the original verdicts.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Independent reproduction](#independent-reproduction--agent-tasks)
