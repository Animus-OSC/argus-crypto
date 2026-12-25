# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000001-quick-20261225T124235Z" `  
Project: ` "crypto-notes:000001:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:6d8eb94a3bc905919ed225d2263d860c7f3afdff88107e425c27fac0320568d6  
Results digest: sha256:ff91671bba12238b8b56749d08c1c36cc60d14422b1a8d18033767efddb6e5c0

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 129101 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 99314 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 3 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 9 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:rime" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:vectors:rime" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:lists" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:designs" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:parts" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:links" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:60e0055bcfbfb774eecafc97584396c456952f0bec89420c0704a75bb3d58d58) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:102057829729a65a313a49a0f4e6b3915c97246bc3fb45e0d47585bb0b0d3072) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:002a5ea3c7788d9caa836821e8d40ce138ae9c436f42f1a427ab57e915ee106b) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:f46ed863a484cb33e91c0a7b3b453e83e94a94abbd6f556ceef08d0b242d477c) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:f4aeb9b68ef42c0839a05d8e56031d341cf72dc468db32ff7b2edce285f94083) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:d5bc07204638f3e6a465604acffdf3592891ba47bdb9e15d0bce9c7b122d691d) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:382ca50f1781a68df11a981a0e0b0dbb6008ec11eb8407ddd182ad09104f2715) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:f4b8f352c056170ce4de6f5704d58d992bf78e0af2ba7c73f6f48b606c825e2f) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:67f91ba8e0c146bf65570e9cb566ce17df23e807ba679c27de285f310daba4b8) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:d5bc07204638f3e6a465604acffdf3592891ba47bdb9e15d0bce9c7b122d691d) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:382ca50f1781a68df11a981a0e0b0dbb6008ec11eb8407ddd182ad09104f2715) - CHECKED
- ` "check:tests:rime" `: ` "harness.out" ` (sha256:d5bc07204638f3e6a465604acffdf3592891ba47bdb9e15d0bce9c7b122d691d) - CHECKED
- ` "check:tests:rime" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:rime" `: ` "execution.json" ` (sha256:382ca50f1781a68df11a981a0e0b0dbb6008ec11eb8407ddd182ad09104f2715) - CHECKED
- ` "check:vectors:rime" `: ` "harness.out" ` (sha256:d5bc07204638f3e6a465604acffdf3592891ba47bdb9e15d0bce9c7b122d691d) - CHECKED
- ` "check:vectors:rime" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors:rime" `: ` "execution.json" ` (sha256:382ca50f1781a68df11a981a0e0b0dbb6008ec11eb8407ddd182ad09104f2715) - CHECKED
- ` "check:generated:lists" `: ` "harness.out" ` (sha256:d5bc07204638f3e6a465604acffdf3592891ba47bdb9e15d0bce9c7b122d691d) - CHECKED
- ` "check:generated:lists" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:lists" `: ` "execution.json" ` (sha256:382ca50f1781a68df11a981a0e0b0dbb6008ec11eb8407ddd182ad09104f2715) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:d5bc07204638f3e6a465604acffdf3592891ba47bdb9e15d0bce9c7b122d691d) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:382ca50f1781a68df11a981a0e0b0dbb6008ec11eb8407ddd182ad09104f2715) - CHECKED
- ` "check:recount:designs" `: ` "recount.out" ` (sha256:f4b8f352c056170ce4de6f5704d58d992bf78e0af2ba7c73f6f48b606c825e2f) - CHECKED
- ` "check:recount:designs" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:designs" `: ` "recount.json" ` (sha256:67f91ba8e0c146bf65570e9cb566ce17df23e807ba679c27de285f310daba4b8) - CHECKED
- ` "check:recount:parts" `: ` "recount.out" ` (sha256:f4b8f352c056170ce4de6f5704d58d992bf78e0af2ba7c73f6f48b606c825e2f) - CHECKED
- ` "check:recount:parts" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:parts" `: ` "recount.json" ` (sha256:67f91ba8e0c146bf65570e9cb566ce17df23e807ba679c27de285f310daba4b8) - CHECKED
- ` "check:recount:links" `: ` "recount.out" ` (sha256:f4b8f352c056170ce4de6f5704d58d992bf78e0af2ba7c73f6f48b606c825e2f) - CHECKED
- ` "check:recount:links" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:links" `: ` "recount.json" ` (sha256:67f91ba8e0c146bf65570e9cb566ce17df23e807ba679c27de285f310daba4b8) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:f4b8f352c056170ce4de6f5704d58d992bf78e0af2ba7c73f6f48b606c825e2f) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:67f91ba8e0c146bf65570e9cb566ce17df23e807ba679c27de285f310daba4b8) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
