# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000213-lean-20261225T142520Z" `  
Project: ` "crypto-notes:000213:lean" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:cfa698f79c07c8f97fa10dc2e21c595353e4bae55451d875aa2f7869492d8b91  
Results digest: sha256:2ca660e845b7413ac5fd11d1d1e738663a5d872a6c294ca853913f463796f9e8

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 1802 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 23 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 4 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 6 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:build" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:statements-alone" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:group:all" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:1" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:2" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:3" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:bf0b6f165db41964adb3d07e66b38526b7245f2ca43412f0dd7f898f53553b0b) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:e7c7b60ef1a9fe08415234ce19a42de7cc293a2a69156e5a52b213e5c6fae00e) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:d789c4ce9584aff80d9f9c512a0a5062e91648f89e089f5fb962bf330d9b70cd) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:d87c5e7c2427aea2277348d9cf250d236b140bfac83870526b1ecd3796930b34) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:ea7a546ac58bb165e610f8e9dd1b0250a623b3cfab624cd87f9faad074f54d0b) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:a55ad8b09005884128c0deb4354736544084b329950b9c9a34fb544c241d3418) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:d5818711e6bade051e366e1240707363a9783ae10782aaaed3ca3c1b0332045d) - CHECKED
- ` "check:build" `: ` "harness.out" ` (sha256:a55ad8b09005884128c0deb4354736544084b329950b9c9a34fb544c241d3418) - CHECKED
- ` "check:build" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:build" `: ` "execution.json" ` (sha256:d5818711e6bade051e366e1240707363a9783ae10782aaaed3ca3c1b0332045d) - CHECKED
- ` "check:statements-alone" `: ` "harness.out" ` (sha256:a55ad8b09005884128c0deb4354736544084b329950b9c9a34fb544c241d3418) - CHECKED
- ` "check:statements-alone" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:statements-alone" `: ` "execution.json" ` (sha256:d5818711e6bade051e366e1240707363a9783ae10782aaaed3ca3c1b0332045d) - CHECKED
- ` "check:group:all" `: ` "harness.out" ` (sha256:a55ad8b09005884128c0deb4354736544084b329950b9c9a34fb544c241d3418) - CHECKED
- ` "check:group:all" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:group:all" `: ` "execution.json" ` (sha256:d5818711e6bade051e366e1240707363a9783ae10782aaaed3ca3c1b0332045d) - CHECKED
- ` "check:control:1" `: ` "harness.out" ` (sha256:a55ad8b09005884128c0deb4354736544084b329950b9c9a34fb544c241d3418) - CHECKED
- ` "check:control:1" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:1" `: ` "execution.json" ` (sha256:d5818711e6bade051e366e1240707363a9783ae10782aaaed3ca3c1b0332045d) - CHECKED
- ` "check:control:2" `: ` "harness.out" ` (sha256:a55ad8b09005884128c0deb4354736544084b329950b9c9a34fb544c241d3418) - CHECKED
- ` "check:control:2" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:2" `: ` "execution.json" ` (sha256:d5818711e6bade051e366e1240707363a9783ae10782aaaed3ca3c1b0332045d) - CHECKED
- ` "check:control:3" `: ` "harness.out" ` (sha256:a55ad8b09005884128c0deb4354736544084b329950b9c9a34fb544c241d3418) - CHECKED
- ` "check:control:3" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:3" `: ` "execution.json" ` (sha256:d5818711e6bade051e366e1240707363a9783ae10782aaaed3ca3c1b0332045d) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
