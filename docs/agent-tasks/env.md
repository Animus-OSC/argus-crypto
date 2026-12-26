# Tools and resources · Agent tasks

[Task index](../AGENT-TASKS.md) · [Engineering cycle](../AGENT-TASKS.md#engineering-cycle) · [Evidence record](../AGENT-TASKS.md#evidence-record) · [Release contract](../../README.md#tools-and-resources)

Each ID is a separately assignable task. Follow the full engineering cycle for each card. Only direct dependencies are listed. File links locate existing inputs. Confirm write ownership before editing. A suggested check supplements the listed acceptance cases.

| Task | Outcome | Direct inputs |
| --- | --- | --- |
| [ENV-01](env.md#env-01) | Verify source and standalone installation boundaries | [SCOPE-01](scope.md#scope-01) · [SCOPE-02](scope.md#scope-02) |
| [ENV-02](env.md#env-02) | Make dependency acquisition explicit and offline-aware | [MAP-01](map.md#map-01) · [ENV-01](env.md#env-01) |
| [ENV-02a](env.md#env-02a) | Publish verified cache entries atomically | [ENV-02](env.md#env-02) |
| [ENV-03](env.md#env-03) | Populate Cargo dependencies after sparse checkout growth | [MAP-04](map.md#map-04) · [ENV-02a](env.md#env-02a) |
| [ENV-03a](env.md#env-03a) | Identify the exact Lean and Mathlib cache | [ENV-02a](env.md#env-02a) |
| [ENV-04](env.md#env-04) | Describe enforceable resource budgets for each profile | [SCOPE-02](scope.md#scope-02) · [MAP-01a](map.md#map-01a) |
| [ENV-04a](env.md#env-04a) | Compute effective capacity for admission | [ENV-04](env.md#env-04) |
| [ENV-05](env.md#env-05) | Publish constrained and capable host results | [RUN-05](run.md#run-05) |

## ENV-01

**Verify source and standalone installation boundaries**

**Owner** Build engineer<br>
**Independent review** Worker operator<br>
**Contract** [ENV-01](../../README.md#tools-and-resources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-01](scope.md#scope-01) · [SCOPE-02](scope.md#scope-02)<br>
**Direct handoff** [ENV-02](env.md#env-02)

**Inspect** [`verifier/go.mod`](../../verifier/go.mod) · [`verifier/go.sum`](../../verifier/go.sum) · [`verifier/toolchains.json`](../../verifier/toolchains.json) · [`verifier/README.md`](../../verifier/README.md) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Compare a fresh source checkout with a clean installation containing only the released verifier and public evidence.

**Design rule.** Acquisition may need network access. Offline evidence checks never require a compiler, source checkout or sandbox.

**Work to deliver**

1. Record supported tool and OS versions, checked module pins, package and download sizes.
2. Measure disk and cache usage.
3. Document installation, verification and removal for both paths.

**Acceptance cases**

- An explicitly prepared source build verifies dependencies offline.
- A binary-only installation verifies a reference bundle without Go or Bubblewrap.
- Removal preserves user evidence.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./source ./runner`.

**Review evidence.** Provide clean-environment transcripts with installed components and measured disk use.

**Rollback and recheck.** Restore the prior installation guide and version pins. Recheck the binary-only example.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tools and resources](#tools-and-resources--agent-tasks)

## ENV-02

**Make dependency acquisition explicit and offline-aware**

**Owner** Build engineer<br>
**Independent review** Worker operator<br>
**Contract** [ENV-02](../../README.md#tools-and-resources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-01](map.md#map-01) · [ENV-01](env.md#env-01)<br>
**Direct handoff** [ENV-02a](env.md#env-02a)

**Inspect** [`verifier/scripts/toolchains.py`](../../verifier/scripts/toolchains.py) · [`verifier/scripts/fetch_source.py`](../../verifier/scripts/fetch_source.py) · [`verifier/toolchains.json`](../../verifier/toolchains.json)

**Baseline.** Resolve a selected synthetic profile with an empty cache and a transport stub that records every request.

**Design rule.** The preparation plan lists each input, origin, version and expected integrity check before work begins.

**Work to deliver**

1. Add a read-only inventory of resolved inputs.
2. Report preparation status for each origin.
3. In offline mode return exact missing items before invoking a remote transport.

**Acceptance cases**

- An empty offline cache lists each missing item with zero requests.
- A complete cache resolves offline.
- A wrong digest cannot be treated as installed.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./source ./runner`.

**Review evidence.** Hand over the preparation report and a transport trace for cold and warm runs.

**Rollback and recheck.** Disable automatic acquisition and fall back to documented explicit preparation. Confirm no execution-time downloads occur.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tools and resources](#tools-and-resources--agent-tasks)

## ENV-02a

**Publish verified cache entries atomically**

**Owner** Build engineer<br>
**Independent review** Worker operator<br>
**Contract** [ENV-02](../../README.md#tools-and-resources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-02](env.md#env-02)<br>
**Direct handoff** [ENV-03](env.md#env-03) · [ENV-03a](env.md#env-03a)

**Inspect** [`verifier/scripts/toolchains.py`](../../verifier/scripts/toolchains.py) · [`verifier/scripts/fetch_source.py`](../../verifier/scripts/fetch_source.py)

**Baseline.** Interrupt a small fixture download and start two preparers targeting the same cache entry.

**Design rule.** Only a fully verified cache entry may become visible to concurrent readers.

**Work to deliver**

1. Stage incoming content in a private temporary directory.
2. Validate integrity and write completion metadata.
3. Coordinate publication and recover abandoned temporary entries without removing an active entry.

**Acceptance cases**

- An interrupted download leaves the previous complete entry readable.
- Two writers converge on identical verified bytes.
- A corrupt or partial entry remains unavailable offline.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./source ./runner`.

**Review evidence.** Provide concurrent preparation traces, checksums and the final cache inventory.

**Rollback and recheck.** Switch back to the last verified cache generation and confirm an offline resolution succeeds.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tools and resources](#tools-and-resources--agent-tasks)

## ENV-03

**Populate Cargo dependencies after sparse checkout growth**

**Owner** Build engineer<br>
**Independent review** Worker operator<br>
**Contract** [ENV-03](../../README.md#tools-and-resources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [MAP-04](map.md#map-04) · [ENV-02a](env.md#env-02a)<br>
**Direct handoff** [CLI-02](cli.md#cli-02) · [RUN-06](run.md#run-06)

**Inspect** [`verifier/scripts/toolchains.py`](../../verifier/scripts/toolchains.py) · [`verifier/toolchains.json`](../../verifier/toolchains.json) · [`verifier/scripts/fetch_source.py`](../../verifier/scripts/fetch_source.py)

**Baseline.** With a logging Cargo stand-in, prepare project A, add project B and observe whether B receives a fetch.

**Design rule.** Cache readiness depends on platform, toolchain, selected manifests and lockfiles. An existing directory is insufficient.

**Work to deliver**

1. Compute the dependency identity for each selected project.
2. Populate only missing or changed inputs during preparation.
3. Verify readiness without network access before marking the selection complete.

**Acceptance cases**

- A then B and B then A yield equivalent inventories.
- A warm cache does no unnecessary work.
- A changed lockfile invalidates its project and interruption leaves the previous cache intact.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./source ./runner`.

**Review evidence.** Attach the manifest-to-fetch log and final cache identities for both orderings.

**Rollback and recheck.** Switch to separate verified per-project caches and check readiness in both orders.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tools and resources](#tools-and-resources--agent-tasks)

## ENV-03a

**Identify the exact Lean and Mathlib cache**

**Owner** Build engineer<br>
**Independent review** Worker operator<br>
**Contract** [ENV-03](../../README.md#tools-and-resources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-02a](env.md#env-02a)<br>
**Direct handoff** [CLI-02](cli.md#cli-02) · [RUN-06](run.md#run-06)

**Inspect** [`verifier/scripts/toolchains.py`](../../verifier/scripts/toolchains.py) · [`verifier/toolchains.json`](../../verifier/toolchains.json) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Inspect an empty tool store and a synthetic cache whose recorded Mathlib revision differs from the selected profile.

**Design rule.** Toolchain readiness requires the pinned distribution, revision and required built modules.

**Work to deliver**

1. Declare the dependency set and any manual prerequisite in the preparation plan.
2. Report expected transfer and storage before acquisition.
3. Validate recorded revision and required cache contents in offline mode.

**Acceptance cases**

- A complete fixture passes the readiness check.
- A wrong revision, missing module or partial cache returns a named blocker.
- Inspection alone downloads nothing.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./source ./runner`.

**Review evidence.** Provide a readiness transcript with expected and detected versions for the three cache states.

**Rollback and recheck.** Mark incompatible entries unavailable and restore the last verified tool inventory. Confirm the manual preparation notice remains visible.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tools and resources](#tools-and-resources--agent-tasks)

## ENV-04

**Describe enforceable resource budgets for each profile**

**Owner** Build engineer<br>
**Independent review** Worker operator<br>
**Contract** [ENV-04](../../README.md#tools-and-resources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [SCOPE-02](scope.md#scope-02) · [MAP-01a](map.md#map-01a)<br>
**Direct handoff** [CLI-01](cli.md#cli-01) · [ENV-04a](env.md#env-04a) · [CI-03](ci.md#ci-03)

**Inspect** [`verifier/catalog/catalog.go`](../../verifier/catalog/catalog.go) · [`verifier/catalog/catalog_test.go`](../../verifier/catalog/catalog_test.go) · [`verifier/schemas`](../../verifier/schemas) · [`verifier/README.md`](../../verifier/README.md)

**Baseline.** Inventory declared and missing resource values across archived profiles, including omitted task limits.

**Design rule.** Budget fields must carry units, enforcement source and known or unknown status. Historical profiles keep their bytes.

**Work to deliver**

1. Define versioned resource descriptors keyed by profile revision.
2. Specify memory MiB, CPU features, process and thread budgets, scratch, disk, output and wall time.
3. Validate required fields for newly supported profiles.

**Acceptance cases**

- New profiles missing a mandatory limit are refused.
- Legacy omissions remain explicitly unknown.
- The historical catalog digest remains unchanged.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./catalog ./sandbox`.

**Review evidence.** Share a resource dictionary and a report of every archived omission.

**Rollback and recheck.** Withdraw the new descriptors and prevent profiles with unknown enforceability from being advertised for hosted execution.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tools and resources](#tools-and-resources--agent-tasks)

## ENV-04a

**Compute effective capacity for admission**

**Owner** Build engineer<br>
**Independent review** Worker operator<br>
**Contract** [ENV-04](../../README.md#tools-and-resources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [ENV-04](env.md#env-04)<br>
**Direct handoff** [CLI-02](cli.md#cli-02) · [RUN-04](run.md#run-04)

**Inspect** [`verifier/sandbox/sandbox.go`](../../verifier/sandbox/sandbox.go) · [`verifier/sandbox/sandbox_test.go`](../../verifier/sandbox/sandbox_test.go) · [`verifier/runner/run.go`](../../verifier/runner/run.go) · [`verifier/gateway/service.go`](../../verifier/gateway/service.go)

**Baseline.** Inject a large host memory value with tighter service and cgroup limits and compare admission decisions.

**Design rule.** Use the smallest applicable enforceable budget after overhead. Unknown limits never silently qualify a hosted worker.

**Work to deliver**

1. Collect host, process, service and cgroup observations.
2. Compute per-resource headroom without double-counting overhead.
3. Share a structured decision with local and hosted callers.

**Acceptance cases**

- The tighter limit wins even with abundant RAM.
- Exact fit and one-unit shortfall differ predictably.
- Unknown enforcement blocks hosted work and lists the missing observation.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./source ./runner`.

**Review evidence.** Provide boundary cases with raw, effective, reserved and required values.

**Rollback and recheck.** Restore the prior admission path with unqualified hosted profiles disabled. Confirm no new capacity is advertised.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tools and resources](#tools-and-resources--agent-tasks)

## ENV-05

**Publish constrained and capable host results**

**Owner** Build engineer<br>
**Independent review** Worker operator<br>
**Contract** [ENV-05](../../README.md#tools-and-resources) · [Full cycle](../AGENT-TASKS.md#engineering-cycle)

**Requires** [RUN-05](run.md#run-05)<br>
**Direct handoff** [CI-06](ci.md#ci-06) · [CI-11a](ci.md#ci-11a)

> **Condition** Resource gate. Separate synthetic limits from observed capacity on approved hosts.

**Inspect** [`verifier/runner/runner_test.go`](../../verifier/runner/runner_test.go) · [`verifier/deploy/argus-gateway.service`](../../verifier/deploy/argus-gateway.service) · [`verifier/deploy/README.md`](../../verifier/deploy/README.md) · [`ledger/REPRODUCE.md`](../../ledger/REPRODUCE.md)

**Baseline.** Read the archived 000013 result and the declared limits of the example unit. Compare those limits to 000015 and the four Lean profiles.

**Design rule.** Readiness must use observed limits. Count planned, reported and passed checks independently.

**Work to deliver**

1. Build resource-only fixtures for each reference case.
2. Collect effective capacity from each supported host using the same measurement path.
3. Record the actual authorized reference outcome or a precise additional blocker.

**Acceptance cases**

- 000013 under 5120 MiB reports 5 planned, 0 reported and 0 passed.
- The 2 GiB and 768-task sample excludes 2100 MiB and 10000-task profiles.
- A capable host reports its next real outcome without assuming success.
- Show 5120 MiB required beside measured available MiB for 000013, 10000 tasks for 000015 and 2100 MiB for each of the four archived Lean profiles.

**Regression check.** From `verifier/` on a qualified test host, run `go test -count=1 ./source ./runner`.

**Review evidence.** Attach the deployment matrix, measurement output and constrained ledger row.

**Rollback and recheck.** Withdraw unsupported capacity claims and verify advertised live profiles against the last measured host.

[Record the decision](../AGENT-TASKS.md#evidence-record) · [Back to Tools and resources](#tools-and-resources--agent-tasks)
