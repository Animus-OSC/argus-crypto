# Argus audit

Result: **BLOCKED**

Run: ` "crypto-notes-000013-quick-20261224T202554Z" `  
Project: ` "crypto-notes:000013:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:d0c2435d91d77a860200f38a4979ce01a95a4580a538916ce1d0e0a4a378f21f  
Results digest: sha256:532658275850d008b6c04489883626a992826715b8013791e2354bffcb428e24

Reason: ` "harness-inventory" ` has no confirmed execution.

Next: check scheduling and result delivery for this required group.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 120121 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 3865 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 4 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | NOT_RUN | NOT_RUN | 0 | CHECKED | ` "Not started: harness: it was not started: missing: memory" ` |
| ` "check:text" ` | static | NOT_RUN | NOT_RUN | 0 | CHECKED | ` "Not reported" ` |
| ` "check:generated:short" ` | static | NOT_RUN | NOT_RUN | 0 | CHECKED | ` "Not reported" ` |
| ` "check:tests:table-vrf" ` | unit | NOT_RUN | NOT_RUN | 0 | CHECKED | ` "Not reported" ` |
| ` "check:generated:lists" ` | static | NOT_RUN | NOT_RUN | 0 | CHECKED | ` "Not reported" ` |
| ` "check:records" ` | static | NOT_RUN | NOT_RUN | 0 | CHECKED | ` "Not reported" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:58e6a3108f2028c81e63299b71a67f172cabc0b6c3ee36ceb12da6a7e4fa6755) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:7aa33acf473d21332ad9638f084b8799ffff41ce9bee41855112f0cddb641fb8) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:bb2c8b23196b2e69aaa268eaf5653be38f74a1e468198f2d460eed98c6dafcda) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:30ea407063baf60d7709e240231804c513df847b2fb06c414b0990eaedc9d9ac) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:5e4e1eabf428bed641b7d90eb326a0cfee5b085b39cb8709aa3505d7c1b08215) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:18ce5a09f168d30f927256fcf9be718b8a031e1e1faf803adabae38f323f787d) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:18ce5a09f168d30f927256fcf9be718b8a031e1e1faf803adabae38f323f787d) - CHECKED
- ` "check:generated:short" `: ` "harness.out" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:short" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:short" `: ` "execution.json" ` (sha256:18ce5a09f168d30f927256fcf9be718b8a031e1e1faf803adabae38f323f787d) - CHECKED
- ` "check:tests:table-vrf" `: ` "harness.out" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:table-vrf" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:table-vrf" `: ` "execution.json" ` (sha256:18ce5a09f168d30f927256fcf9be718b8a031e1e1faf803adabae38f323f787d) - CHECKED
- ` "check:generated:lists" `: ` "harness.out" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:lists" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:lists" `: ` "execution.json" ` (sha256:18ce5a09f168d30f927256fcf9be718b8a031e1e1faf803adabae38f323f787d) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:18ce5a09f168d30f927256fcf9be718b8a031e1e1faf803adabae38f323f787d) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
