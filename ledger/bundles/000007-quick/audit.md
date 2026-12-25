# Argus audit

Result: **FAIL**

Run: ` "crypto-notes-000007-quick-20261224T214249Z" `  
Project: ` "crypto-notes:000007:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:53daa576211756ff696c671064152fcf60e3e3723263e32e62247e57d6ed63f5  
Results digest: sha256:96fe8157c51c4b86840a45d2a44558b1ba49d6bdf365a9e04e6c70d343e6d8f3

Reason: ` "check:tests:code" ` failed. ` "Reported as failed by the harness" `

Next: inspect its evidence and fix the failure before a new run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 32429 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 1408 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 3 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 9 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:terms" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:sizes" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:code" ` | unit | FAIL | FAIL | 1 | CHECKED | ` "Reported as failed by the harness" ` |
| ` "check:vectors:code" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:tables" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:timing" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:812e94dd295db3bf8bd919db8594c4af564c3ece77b72ba33e24d79ee1bf8d53) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:cd64feb61f08e60ee4cad5bb61c75eb686a31853a7baf99c4cd63009eacb1d78) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:03fae1cd5a4200a5132140d482b5886cc97fa9029bd7b27d918d1c33b6c95cc4) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:b5dd4610a3139b18d7409cee70cc465f080ed1af7d3786f6308cbb6e3531ef0f) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:0dc14852ade3f16955e04abfd6f69ab3a2867622cff9e99bdf5a283e227c76c4) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:5a8d3e52860494b16bd3dc8a9cbc6e38b22c890d151466429bce9a2b98117fdc) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:ec853783ac7d7574e25a6cbad93906b61088fdc4d043278edca82ec3f0e51bc3) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "check:generated:terms" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "check:generated:terms" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:terms" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "check:generated:sizes" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "check:generated:sizes" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:sizes" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "check:tests:code" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "check:tests:code" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:code" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "check:vectors:code" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "check:vectors:code" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors:code" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "check:generated:tables" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "check:generated:tables" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:tables" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "check:generated:timing" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "check:generated:timing" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:timing" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:f7ba76832f5987dab9698b972863221f4cda01513dd583066bb10f1aaf4d998c) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:4be6f5ca8449f81a7df7c546b3c6aa9eb6b6a6f5edd91f72a5a5384ed3c4ef81) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:5a8d3e52860494b16bd3dc8a9cbc6e38b22c890d151466429bce9a2b98117fdc) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:ec853783ac7d7574e25a6cbad93906b61088fdc4d043278edca82ec3f0e51bc3) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
