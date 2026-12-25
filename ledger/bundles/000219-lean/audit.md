# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000219-lean-20261225T141544Z" `  
Project: ` "crypto-notes:000219:lean" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:83a6ad276ad99dfc58b713f42d0ebfb2d70163b2bd210f9d20185354c1ec5249  
Results digest: sha256:5fdeef3c159300d909c2357a8b0b57981b8dbd924a1c242b5a44ea47b2fa1033

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 1810 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 27 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 2 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 6 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:build" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:statements-alone" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:group:all" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:1" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:2" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:3" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:dc6fdb6dc2d8a9aac6c80dd164d711791f4b50494ef886b9c0a03e77c8d80263) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:6315743dc8cd5c2ade4ddb23082926eaf6442e190e120fc90358a84235aa17e2) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:7377790cb0ad44ad3146224562da3c13332e5bddf83e9ac5b55400df8bc6d1af) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:d3ed14489b686d2ee3484de310c0a0625818cc010e7018a6776c76286cebf747) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:8f075dc39f39ec040c7b7227a5d38a45f867129fe2c7831c44f6de3360e8ebed) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:8ac944b5289d41b60b25ac0fdb5e2352f15b70b79209cafaa9f3dc4fc0e7c3ad) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:a557f98c18e92e909ffd8902d6e540b7a61175d71b0faf8588a319d1aade02e5) - CHECKED
- ` "check:build" `: ` "harness.out" ` (sha256:8ac944b5289d41b60b25ac0fdb5e2352f15b70b79209cafaa9f3dc4fc0e7c3ad) - CHECKED
- ` "check:build" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:build" `: ` "execution.json" ` (sha256:a557f98c18e92e909ffd8902d6e540b7a61175d71b0faf8588a319d1aade02e5) - CHECKED
- ` "check:statements-alone" `: ` "harness.out" ` (sha256:8ac944b5289d41b60b25ac0fdb5e2352f15b70b79209cafaa9f3dc4fc0e7c3ad) - CHECKED
- ` "check:statements-alone" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:statements-alone" `: ` "execution.json" ` (sha256:a557f98c18e92e909ffd8902d6e540b7a61175d71b0faf8588a319d1aade02e5) - CHECKED
- ` "check:group:all" `: ` "harness.out" ` (sha256:8ac944b5289d41b60b25ac0fdb5e2352f15b70b79209cafaa9f3dc4fc0e7c3ad) - CHECKED
- ` "check:group:all" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:group:all" `: ` "execution.json" ` (sha256:a557f98c18e92e909ffd8902d6e540b7a61175d71b0faf8588a319d1aade02e5) - CHECKED
- ` "check:control:1" `: ` "harness.out" ` (sha256:8ac944b5289d41b60b25ac0fdb5e2352f15b70b79209cafaa9f3dc4fc0e7c3ad) - CHECKED
- ` "check:control:1" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:1" `: ` "execution.json" ` (sha256:a557f98c18e92e909ffd8902d6e540b7a61175d71b0faf8588a319d1aade02e5) - CHECKED
- ` "check:control:2" `: ` "harness.out" ` (sha256:8ac944b5289d41b60b25ac0fdb5e2352f15b70b79209cafaa9f3dc4fc0e7c3ad) - CHECKED
- ` "check:control:2" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:2" `: ` "execution.json" ` (sha256:a557f98c18e92e909ffd8902d6e540b7a61175d71b0faf8588a319d1aade02e5) - CHECKED
- ` "check:control:3" `: ` "harness.out" ` (sha256:8ac944b5289d41b60b25ac0fdb5e2352f15b70b79209cafaa9f3dc4fc0e7c3ad) - CHECKED
- ` "check:control:3" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:3" `: ` "execution.json" ` (sha256:a557f98c18e92e909ffd8902d6e540b7a61175d71b0faf8588a319d1aade02e5) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
