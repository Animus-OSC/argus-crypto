# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000016-quick-20261224T212138Z" `  
Project: ` "crypto-notes:000016:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:7ade3b413f5d3fe7038822a483deb7fef5f3083a1c97149b00acfac845226e67  
Results digest: sha256:573901e5c2748fb34b54a0bea6535dc3add76b5d1465fcddf4c35942d19b410d

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 16966 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 323 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 3 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 16 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:text:names" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:reference" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:gcc" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:clang" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:listing" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:lto" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:symbol" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:flattened" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:bench" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:vectors" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:cores" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:point" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:abscissa" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:f23e11df7a968dc69ffd6e1fd3bea99de4fd7c579c5e161d76bd83c9f1b349ed) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:c7b864c62c01a143d463d536c37f006e6211b8715dcc3d42f66f63905d29430c) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:16a4ed3b502dd951463e8c0afe7ad9496345dce4ff4dd11761262a39421f2478) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:cad5d76ff3eb8ad7e7c5892bd28cfed02e546ff6307df80d6995c0d2f94ec1f5) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:48ac6d4738b08c168ce68bf4cf9a1b7239e8a2ba438cbaa1d18909fde5a65720) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:a2efddb66723aabd27e627c80399bd98187f3f980c94429c568907ec35a2981d) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:afbddbcebfd4f1306b48e75603999b3e69638fd1778848aad5a9d7f665012376) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:text:names" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:text:names" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text:names" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:tests:reference" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:tests:reference" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:reference" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:tests:gcc" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:tests:gcc" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:gcc" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:tests:clang" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:tests:clang" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:clang" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:tests:listing" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:tests:listing" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:listing" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:tests:lto" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:tests:lto" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:lto" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:tests:symbol" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:tests:symbol" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:symbol" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:tests:flattened" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:tests:flattened" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:flattened" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:tests:bench" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:tests:bench" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:bench" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:generated" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:generated" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:vectors" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:vectors" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:7bd40e20964e2f60292c7356e188eabe35c131328f09adea671cd117b7c57255) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:391a622c63c52973dffe70ed1e7c49b832c6cfc5a982f766fea64472f6355dab) - CHECKED
- ` "check:recount:cores" `: ` "recount.out" ` (sha256:a2efddb66723aabd27e627c80399bd98187f3f980c94429c568907ec35a2981d) - CHECKED
- ` "check:recount:cores" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:cores" `: ` "recount.json" ` (sha256:afbddbcebfd4f1306b48e75603999b3e69638fd1778848aad5a9d7f665012376) - CHECKED
- ` "check:recount:point" `: ` "recount.out" ` (sha256:a2efddb66723aabd27e627c80399bd98187f3f980c94429c568907ec35a2981d) - CHECKED
- ` "check:recount:point" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:point" `: ` "recount.json" ` (sha256:afbddbcebfd4f1306b48e75603999b3e69638fd1778848aad5a9d7f665012376) - CHECKED
- ` "check:recount:abscissa" `: ` "recount.out" ` (sha256:a2efddb66723aabd27e627c80399bd98187f3f980c94429c568907ec35a2981d) - CHECKED
- ` "check:recount:abscissa" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:abscissa" `: ` "recount.json" ` (sha256:afbddbcebfd4f1306b48e75603999b3e69638fd1778848aad5a9d7f665012376) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
