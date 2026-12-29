# argus-verify command results

Use the [quick start](../../../README.md) for the current checkout or extracted kit. Run these examples at its root with the verified binary on `PATH`. Help, inventory, seal verification and ledger comparison are offline. They require neither an account nor a running gateway.

```sh
argus-verify --help
argus-verify --version --details
argus-verify list --details
argus-verify --json list
argus-verify --json verify-seal --bundle ledger/bundles/000007-quick --trust ledger/ledger.pub
argus-verify --json ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check
```

The example key selects the repository's reference identity. Independently confirm the expected key before relying on files obtained from another party. A valid seal binds the files to a key. It cannot establish security, authorship or completeness of formalization.

## Choosing the output

Plain `list` and `--version` preserve their original compact text. Use `list --details` for expanded human-readable profiles. The global `--json` flag comes **before** the operation. It selects one UTF-8 JSON object and a newline on standard output, including on command refusal. Diagnostics go to standard error. For `serve` the result appears when the service exits. Shutdown by a fatal signal, a process crash or a broken output stream can prevent any result from reaching the caller. Never treat absent output as success.

Pass each named option once, with a nonempty value where required. Use `--name=value` when a string starts with a dash. Unknown flags and trailing arguments are refused. Paths, findings, assessment details and system diagnostics may contain local information. Review them before sharing.

### Result format

| Field | Meaning in `argus.cli/v1` |
|---|---|
| `operation` | CLI verb, `--version`, `--help` or `unknown` for an unrecognized operation. |
| `build` | Name, version, target, Go version, source revision, modified flag and known formats of this executable. A build without VCS metadata reports `unknown` and `null` for revision and modified state. This identity is separate from the recorded ledger producer. |
| `run_id` | Included only when assigned or read from a verified result. |
| `outcome` | `ok`, `assessed`, `review`, `different`, `ready`, `blocked`, `unsupported`, `refused` or `interrupted`. |
| `reason_codes` | Stable reasons for the command outcome. May include `invalid_arguments`, `verification_refused`, `operation_refused`, `ledger_difference`, `review_required`, `interrupted`, readiness blockers or a recorded run verdict. |
| `retry` | `none`, `correct_inputs`, `correct_environment`, `review_findings`, `inspect_attempt` or `inspect_evidence`. These are suggestions for a human decision. No automatic retry occurs. |
| `artifacts` | Named paths such as `bundle`, `attempt`, `directory` or `public_key`. A target path may be missing when a check reports a difference. |
| `warnings` | Limits of the result and trust or environment caveats. |
| `exit_code` | Same integer as the process status on successful delivery of the result. |
| `data` | Operation-specific fields, or `null` when no report is available. A refusal never invents an assessment. |

Verify both sides of the result. For the archived `000007-quick` example, `outcome` is `ok`, `exit_code` is 0 and `data.verdict` is `FAILED`. Verification confirms file integrity, consistency of the evidence, selected trust mode and profile recognition separately. A user-supplied trusted key yields its fingerprint. `--integrity-only` reports `signer_trust` as `unchecked`. An unrecognized profile requires separate review of its mapping. A rejected bundle returns 2.

The following are selected fields of three regression cases from the source checkout’s `verifier/cmd/argus-verify/report_test.go`. The interrupted case uses an already-cancelled context, without starting any workload.

| Input | Outcome | Exit | Additional observation |
|---|---|---|---|
| `--json list` | `ok` | 0 | `data.profiles` contains 22 entries for the reference build. |
| `--json scan --dir --details` | `refused` | 2 | `invalid_arguments` reports the missing directory value. |
| `--json list` with cancellation before dispatch | `interrupted` | 2 | `data` remains `null` and `reason_codes` contains `interrupted`. |

### Catalog identity

The `data` object of `--json list` contains `version`, `digest`, `files` and `profiles`. The revision of one profile is the SHA-256 digest of its exact embedded bytes with a `sha256:` prefix. The file map covers all embedded profiles and scripts by relative path. The catalog digest covers `argus.catalog/v1`, one LF byte and the compact Go `encoding/json` representation of the file map sorted by key. The derived summaries do not contribute to this digest.

`coverage` counts planned headline support by direct mapping, record and unformalized statement. These counts cannot predict a future verdict. An empty level means the runner has no separate level. Zero tasks means no task minimum was declared in that profile. The detailed output states memory in MiB and wall time in seconds.

### Readiness

```sh
argus-verify --json check-env --profile crypto-notes/000013/quick
```

Use `--tools DIR` to inspect an existing tool store. Without a store, any required tool is reported missing. The command inspects the local host, CPU features, effective memory ceiling and task limit. It checks network isolation, process privileges and mount visibility under the current unprivileged Linux account. It starts no profile or downloaded tool, makes no downloads and changes no host policy. Unsupported architectures, privileged execution, absent enforcement of the memory ceiling, an unavailable sandbox, insufficient declared resources and missing preparation markers prevent a ready result.

`ready` applies only to these checks. Available memory can change after inspection. Presence of preparation markers cannot establish cache completeness, authentic tool versions, source identity or admission under a service policy. Zero in a measured limit field means no limit was observed.

### Other statuses

- `ledger --check` reads both files in deterministic order, JSON first. Matching output returns 0, missing or different output returns 1, and invalid inputs or a refused read return 2. It writes no files.
- `scan --details` includes informational findings, review flags and reasons. The JSON result includes all findings. The exit is 0 for no review, 1 for review and 2 for an unreadable or invalid input.
- `keygen` checks both destinations before generation. Existing files and coinciding paths are refused. Key files are created individually. A filesystem failure during publication may leave the first file in place. Inspect both destinations before retrying.
- Execution exits 0 for the two positive verdicts, 1 for `FAILED` or `OVERCLAIMED`, 4 for a remaining uncertain audit and 2 for other incomplete or refused work. If a matching attempt file is found after interruption, its path is reported. Confirm the recorded state before retrying.
