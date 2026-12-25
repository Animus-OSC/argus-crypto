# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000003-quick-20261224T215117Z" `  
Project: ` "crypto-notes:000003:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:1279d07bfb83d6486fb6dc188adab7c345c08d8000d23a940c5492ebe3fee49b  
Results digest: sha256:3f1eecd669d80aab625a9e8450b1bb25afe7c1003a8afd8eef180ccbf278e644

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 20060 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 2939 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 4 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 12 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:code" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:c" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:rust" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:cores" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:libraries" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:encoded" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:precomputed-mlkem" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:precomputed-mldsa" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:slower" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:c09fca25d58478d3c14addbd65a4a414f5fe57c8015ba8e43461586cbc67faee) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:be1083acffd067199556a0d3317fcef0b8821ad7cbe8b0c5f519cc685b8e7bbd) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:6be021dcceb237a59b4c0363c37884e89c863595364a7f7921c4b25d106291fe) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:f37ca837d337d030204d91086c44aab8a03487bcf78ff9e2f1a6358d8eae9fa6) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:6067cebddb1a165f12d04df3951be8622de356c18058a380743a3c87034a0045) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:07c3b6840182cb51d970bda7be26b266d81776aa4e723f91b1ca6dc724ad1f90) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:3b596fda5dff645ede92a19789821539f73703ce4d994157ff8e9764e2c63e47) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:67588041e12e5753b9b9471b7690ec36be485a3d8e4c0f8d2c2213d6da1d1ca7) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:6dec0080e97f8211562aa83e7bb3c470562ea5dfb44da9c5faf999a51dc4e5d0) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:07c3b6840182cb51d970bda7be26b266d81776aa4e723f91b1ca6dc724ad1f90) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:3b596fda5dff645ede92a19789821539f73703ce4d994157ff8e9764e2c63e47) - CHECKED
- ` "check:generated:code" `: ` "harness.out" ` (sha256:07c3b6840182cb51d970bda7be26b266d81776aa4e723f91b1ca6dc724ad1f90) - CHECKED
- ` "check:generated:code" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:code" `: ` "execution.json" ` (sha256:3b596fda5dff645ede92a19789821539f73703ce4d994157ff8e9764e2c63e47) - CHECKED
- ` "check:tests:c" `: ` "harness.out" ` (sha256:07c3b6840182cb51d970bda7be26b266d81776aa4e723f91b1ca6dc724ad1f90) - CHECKED
- ` "check:tests:c" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:c" `: ` "execution.json" ` (sha256:3b596fda5dff645ede92a19789821539f73703ce4d994157ff8e9764e2c63e47) - CHECKED
- ` "check:tests:rust" `: ` "harness.out" ` (sha256:07c3b6840182cb51d970bda7be26b266d81776aa4e723f91b1ca6dc724ad1f90) - CHECKED
- ` "check:tests:rust" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:rust" `: ` "execution.json" ` (sha256:3b596fda5dff645ede92a19789821539f73703ce4d994157ff8e9764e2c63e47) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:07c3b6840182cb51d970bda7be26b266d81776aa4e723f91b1ca6dc724ad1f90) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:3b596fda5dff645ede92a19789821539f73703ce4d994157ff8e9764e2c63e47) - CHECKED
- ` "check:recount:cores" `: ` "recount.out" ` (sha256:67588041e12e5753b9b9471b7690ec36be485a3d8e4c0f8d2c2213d6da1d1ca7) - CHECKED
- ` "check:recount:cores" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:cores" `: ` "recount.json" ` (sha256:6dec0080e97f8211562aa83e7bb3c470562ea5dfb44da9c5faf999a51dc4e5d0) - CHECKED
- ` "check:recount:libraries" `: ` "recount.out" ` (sha256:67588041e12e5753b9b9471b7690ec36be485a3d8e4c0f8d2c2213d6da1d1ca7) - CHECKED
- ` "check:recount:libraries" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:libraries" `: ` "recount.json" ` (sha256:6dec0080e97f8211562aa83e7bb3c470562ea5dfb44da9c5faf999a51dc4e5d0) - CHECKED
- ` "check:recount:encoded" `: ` "recount.out" ` (sha256:67588041e12e5753b9b9471b7690ec36be485a3d8e4c0f8d2c2213d6da1d1ca7) - CHECKED
- ` "check:recount:encoded" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:encoded" `: ` "recount.json" ` (sha256:6dec0080e97f8211562aa83e7bb3c470562ea5dfb44da9c5faf999a51dc4e5d0) - CHECKED
- ` "check:recount:precomputed-mlkem" `: ` "recount.out" ` (sha256:67588041e12e5753b9b9471b7690ec36be485a3d8e4c0f8d2c2213d6da1d1ca7) - CHECKED
- ` "check:recount:precomputed-mlkem" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:precomputed-mlkem" `: ` "recount.json" ` (sha256:6dec0080e97f8211562aa83e7bb3c470562ea5dfb44da9c5faf999a51dc4e5d0) - CHECKED
- ` "check:recount:precomputed-mldsa" `: ` "recount.out" ` (sha256:67588041e12e5753b9b9471b7690ec36be485a3d8e4c0f8d2c2213d6da1d1ca7) - CHECKED
- ` "check:recount:precomputed-mldsa" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:precomputed-mldsa" `: ` "recount.json" ` (sha256:6dec0080e97f8211562aa83e7bb3c470562ea5dfb44da9c5faf999a51dc4e5d0) - CHECKED
- ` "check:recount:slower" `: ` "recount.out" ` (sha256:67588041e12e5753b9b9471b7690ec36be485a3d8e4c0f8d2c2213d6da1d1ca7) - CHECKED
- ` "check:recount:slower" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:slower" `: ` "recount.json" ` (sha256:6dec0080e97f8211562aa83e7bb3c470562ea5dfb44da9c5faf999a51dc4e5d0) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:67588041e12e5753b9b9471b7690ec36be485a3d8e4c0f8d2c2213d6da1d1ca7) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:6dec0080e97f8211562aa83e7bb3c470562ea5dfb44da9c5faf999a51dc4e5d0) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
