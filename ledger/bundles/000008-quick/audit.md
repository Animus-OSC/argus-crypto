# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000008-quick-20261224T213744Z" `  
Project: ` "crypto-notes:000008:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:c67c38f3e644f417fd97a96ee895b17465577ea3cac369dfb57175577da8dc88  
Results digest: sha256:b18cfe7297559426d5acd8e60a69a768507174db1533c458014be2126773a798

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 11004 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 435 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 3 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 7 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:tables" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:sums" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:vectors:python" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:python" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:84a2d378b76869be754a9bbaa9a5fbf0b3b2295b796d28d7be05f682e44dc7b2) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:f8f2bf63d9a50d3dd4898eed1c528dc4c9d01453e63c58caa7a9e49eab92f6b9) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:4e03441f6c99e605782eb2037036d02005e2b50ace7f5542cef87b249ff255c2) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:20f0b83283276eb169d536dc21eddcfd1bbd7136c558421b64d6de637c8768a2) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:0d7795822a1e1ee78b2ef8eb85cc7060176b3a40cb6408a90a744375c6992f68) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:1a2580ff1f45b54e886008cdc24880f82f94576cd10264662c504328891befba) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:ea645280bf4916062f8d01eb60097c9e152ed044c9a56bd4e2ed754184dc7f84) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:f85a4d036110cd6f846f57d185f74ef71ccf6e4bdccee6c8a35990aecf832f80) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:29a011102e8c5bee5573246c7821365c93a6339655a52f376b09e30d3eb62ecd) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:1a2580ff1f45b54e886008cdc24880f82f94576cd10264662c504328891befba) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:ea645280bf4916062f8d01eb60097c9e152ed044c9a56bd4e2ed754184dc7f84) - CHECKED
- ` "check:generated:tables" `: ` "harness.out" ` (sha256:1a2580ff1f45b54e886008cdc24880f82f94576cd10264662c504328891befba) - CHECKED
- ` "check:generated:tables" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:tables" `: ` "execution.json" ` (sha256:ea645280bf4916062f8d01eb60097c9e152ed044c9a56bd4e2ed754184dc7f84) - CHECKED
- ` "check:generated:sums" `: ` "harness.out" ` (sha256:1a2580ff1f45b54e886008cdc24880f82f94576cd10264662c504328891befba) - CHECKED
- ` "check:generated:sums" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:sums" `: ` "execution.json" ` (sha256:ea645280bf4916062f8d01eb60097c9e152ed044c9a56bd4e2ed754184dc7f84) - CHECKED
- ` "check:vectors:python" `: ` "harness.out" ` (sha256:1a2580ff1f45b54e886008cdc24880f82f94576cd10264662c504328891befba) - CHECKED
- ` "check:vectors:python" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors:python" `: ` "execution.json" ` (sha256:ea645280bf4916062f8d01eb60097c9e152ed044c9a56bd4e2ed754184dc7f84) - CHECKED
- ` "check:tests:python" `: ` "harness.out" ` (sha256:1a2580ff1f45b54e886008cdc24880f82f94576cd10264662c504328891befba) - CHECKED
- ` "check:tests:python" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:python" `: ` "execution.json" ` (sha256:ea645280bf4916062f8d01eb60097c9e152ed044c9a56bd4e2ed754184dc7f84) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:1a2580ff1f45b54e886008cdc24880f82f94576cd10264662c504328891befba) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:ea645280bf4916062f8d01eb60097c9e152ed044c9a56bd4e2ed754184dc7f84) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:f85a4d036110cd6f846f57d185f74ef71ccf6e4bdccee6c8a35990aecf832f80) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:29a011102e8c5bee5573246c7821365c93a6339655a52f376b09e30d3eb62ecd) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
