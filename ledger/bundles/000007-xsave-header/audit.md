# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000007-xsave-header-20261224T213649Z" `  
Project: ` "crypto-notes:000007:xsave-header" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:a62c3c0493f93702199105492287dfa1fc33fdb62d5b7506a863322c4c761ea8  
Results digest: sha256:072b7a36d8022d00f3c6a1abcc3e8a99a4987bbe45da1c7b38f8ee74b4e5816a

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 1739 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 1408 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 1 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 3 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:xsave:only-in-use-bitmap" ` | security | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:xsave:no-register-differs" ` | security | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:xsave:control-is-caught" ` | security | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:19254d27902ff05d4329b23599f887dc0025efad60204189d00b0b4601c8cd81) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:5d222be22595173f97dfff36be12a943c028281a64a65951808b812b749766f0) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:9423b35894df423523ff024b62b4d231b423caf1d7f33ca593b8d9e7fcad9508) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:b5dd4610a3139b18d7409cee70cc465f080ed1af7d3786f6308cbb6e3531ef0f) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:656b0ec6164571ac65f038b835f2c5276d003e089d4ee1ffc5742de1e91ca7d9) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:02baf09889086c7ae4666f00cfc52d0f58d22143455c9b85ab99a6744d728457) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:f18849bd91c219d1d1e19aea09293fdd2309921fd0934db4f1255f185538e555) - CHECKED
- ` "check:xsave:only-in-use-bitmap" `: ` "harness.out" ` (sha256:02baf09889086c7ae4666f00cfc52d0f58d22143455c9b85ab99a6744d728457) - CHECKED
- ` "check:xsave:only-in-use-bitmap" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:xsave:only-in-use-bitmap" `: ` "execution.json" ` (sha256:f18849bd91c219d1d1e19aea09293fdd2309921fd0934db4f1255f185538e555) - CHECKED
- ` "check:xsave:no-register-differs" `: ` "harness.out" ` (sha256:02baf09889086c7ae4666f00cfc52d0f58d22143455c9b85ab99a6744d728457) - CHECKED
- ` "check:xsave:no-register-differs" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:xsave:no-register-differs" `: ` "execution.json" ` (sha256:f18849bd91c219d1d1e19aea09293fdd2309921fd0934db4f1255f185538e555) - CHECKED
- ` "check:xsave:control-is-caught" `: ` "harness.out" ` (sha256:02baf09889086c7ae4666f00cfc52d0f58d22143455c9b85ab99a6744d728457) - CHECKED
- ` "check:xsave:control-is-caught" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:xsave:control-is-caught" `: ` "execution.json" ` (sha256:f18849bd91c219d1d1e19aea09293fdd2309921fd0934db4f1255f185538e555) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
