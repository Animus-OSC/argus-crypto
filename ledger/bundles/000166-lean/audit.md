# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000166-lean-20261225T141002Z" `  
Project: ` "crypto-notes:000166:lean" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:d1212d7e1756508dd62fec0c7ba4735826e6d9ade84d7df3474f654bb1cda576  
Results digest: sha256:b8390d946574918b08067ca3368df0dffda483248c35882e0c2796ed46d8ddc3

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 1798 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 18 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 3 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 6 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:build" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:statements-alone" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:group:main" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:1" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:2" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:3" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:334291a0abb0e88fae43849bafb6dd24d937f7ad6883ea32335ffbfa90a681b9) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:d36d39251ed9c59132054885185fad443072a582aecf7b39719c32ec5fd9a092) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:30cee226cf2c31c5869409a71f75e8d8b962036ca70433dad67831de88a02473) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:56fb30b59addb3fef5687eb8b0d0acf793a4667872e1cc1f6ea7dc28f676d068) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:2e68b7495987948bcd12befa2d5d344ec9a739ec7f9be074049e0d67f67488cc) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:0f8dadd4a08481a54e3d329247e0228fe58b2b4882cee6aaf217b981594592d9) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:c3cc4d77ded347dbee6392d4d6d382694e6f3d113ec89bf1e2dbf4eb3bca5ad7) - CHECKED
- ` "check:build" `: ` "harness.out" ` (sha256:0f8dadd4a08481a54e3d329247e0228fe58b2b4882cee6aaf217b981594592d9) - CHECKED
- ` "check:build" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:build" `: ` "execution.json" ` (sha256:c3cc4d77ded347dbee6392d4d6d382694e6f3d113ec89bf1e2dbf4eb3bca5ad7) - CHECKED
- ` "check:statements-alone" `: ` "harness.out" ` (sha256:0f8dadd4a08481a54e3d329247e0228fe58b2b4882cee6aaf217b981594592d9) - CHECKED
- ` "check:statements-alone" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:statements-alone" `: ` "execution.json" ` (sha256:c3cc4d77ded347dbee6392d4d6d382694e6f3d113ec89bf1e2dbf4eb3bca5ad7) - CHECKED
- ` "check:group:main" `: ` "harness.out" ` (sha256:0f8dadd4a08481a54e3d329247e0228fe58b2b4882cee6aaf217b981594592d9) - CHECKED
- ` "check:group:main" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:group:main" `: ` "execution.json" ` (sha256:c3cc4d77ded347dbee6392d4d6d382694e6f3d113ec89bf1e2dbf4eb3bca5ad7) - CHECKED
- ` "check:control:1" `: ` "harness.out" ` (sha256:0f8dadd4a08481a54e3d329247e0228fe58b2b4882cee6aaf217b981594592d9) - CHECKED
- ` "check:control:1" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:1" `: ` "execution.json" ` (sha256:c3cc4d77ded347dbee6392d4d6d382694e6f3d113ec89bf1e2dbf4eb3bca5ad7) - CHECKED
- ` "check:control:2" `: ` "harness.out" ` (sha256:0f8dadd4a08481a54e3d329247e0228fe58b2b4882cee6aaf217b981594592d9) - CHECKED
- ` "check:control:2" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:2" `: ` "execution.json" ` (sha256:c3cc4d77ded347dbee6392d4d6d382694e6f3d113ec89bf1e2dbf4eb3bca5ad7) - CHECKED
- ` "check:control:3" `: ` "harness.out" ` (sha256:0f8dadd4a08481a54e3d329247e0228fe58b2b4882cee6aaf217b981594592d9) - CHECKED
- ` "check:control:3" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:3" `: ` "execution.json" ` (sha256:c3cc4d77ded347dbee6392d4d6d382694e6f3d113ec89bf1e2dbf4eb3bca5ad7) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
