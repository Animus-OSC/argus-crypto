# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000014-quick-fips202-205-20261225T133604Z" `  
Project: ` "crypto-notes:000014:quick-fips202-205" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:ec8dbc03bebd0e71baa7b3888419f33e81e6cf8f7e122786c7d019f52b3ee14f  
Results digest: sha256:260a6429a4cedceddd7d732639a238b69236b892c5f15f642428b8366c4dd0a4

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 3620 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 1505 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 5 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 16 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:tests:needs" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:audit:words" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:build:definitions" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:audit:declarations" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:clauses-Fips202" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:vectors:Fips202" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:clauses-Fips203" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:vectors:Fips203" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:clauses-Fips204" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:vectors:Fips204" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:clauses-Fips205" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:vectors:Fips205" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:documents" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:clause-tables" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:sentences" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:ce9318ab18c543a0c306cf4f329530bfa942b261fdad3ce792ea48da22efb07d) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:29bf858004e5f7a65af6c8927c6ef0f19236dd4a115f28b33f3a28c0d933b3fe) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:59f6bd8d76cd059219f23c1edf07e328069de92d3a96aea5e9b412bdb89c95dd) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:d4de82532610028a669827e991bb4ccec8f5892f34b916d42661bf9ddbfd1cd0) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:c56747b2ec9da84df4c345f6fa672c295949ceb26f185a7d2d7daaa4c890bb16) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:b2d465d30197dd7ec6fed031a0b683b4a94a6ac5c56f985a3fb3c10e8a5d5fd4) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:5eb1ed73cc528fd7a917bb3565bd08f55baffec4af4ee41f67d0ed1ff731f3a4) - CHECKED
- ` "check:tests:needs" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:tests:needs" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:needs" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:audit:words" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:audit:words" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:audit:words" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:build:definitions" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:build:definitions" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:build:definitions" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:audit:declarations" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:audit:declarations" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:audit:declarations" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:tests:clauses-Fips202" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:tests:clauses-Fips202" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:clauses-Fips202" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:vectors:Fips202" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:vectors:Fips202" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors:Fips202" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:tests:clauses-Fips203" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:tests:clauses-Fips203" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:clauses-Fips203" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:vectors:Fips203" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:vectors:Fips203" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors:Fips203" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:tests:clauses-Fips204" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:tests:clauses-Fips204" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:clauses-Fips204" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:vectors:Fips204" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:vectors:Fips204" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors:Fips204" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:tests:clauses-Fips205" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:tests:clauses-Fips205" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:clauses-Fips205" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:vectors:Fips205" `: ` "harness.out" ` (sha256:25808fd8f9c6202340ee42fad41302d4249cc63ca3a905c323627a6ad337e0bd) - CHECKED
- ` "check:vectors:Fips205" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors:Fips205" `: ` "execution.json" ` (sha256:aa4f794c6df82912883cf151dca348b94d253ea9d38aedd3c54cd4d733bd6ee2) - CHECKED
- ` "check:recount:documents" `: ` "recount.out" ` (sha256:b2d465d30197dd7ec6fed031a0b683b4a94a6ac5c56f985a3fb3c10e8a5d5fd4) - CHECKED
- ` "check:recount:documents" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:documents" `: ` "recount.json" ` (sha256:5eb1ed73cc528fd7a917bb3565bd08f55baffec4af4ee41f67d0ed1ff731f3a4) - CHECKED
- ` "check:recount:clause-tables" `: ` "recount.out" ` (sha256:b2d465d30197dd7ec6fed031a0b683b4a94a6ac5c56f985a3fb3c10e8a5d5fd4) - CHECKED
- ` "check:recount:clause-tables" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:clause-tables" `: ` "recount.json" ` (sha256:5eb1ed73cc528fd7a917bb3565bd08f55baffec4af4ee41f67d0ed1ff731f3a4) - CHECKED
- ` "check:recount:sentences" `: ` "recount.out" ` (sha256:b2d465d30197dd7ec6fed031a0b683b4a94a6ac5c56f985a3fb3c10e8a5d5fd4) - CHECKED
- ` "check:recount:sentences" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:sentences" `: ` "recount.json" ` (sha256:5eb1ed73cc528fd7a917bb3565bd08f55baffec4af4ee41f67d0ed1ff731f3a4) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:b2d465d30197dd7ec6fed031a0b683b4a94a6ac5c56f985a3fb3c10e8a5d5fd4) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:5eb1ed73cc528fd7a917bb3565bd08f55baffec4af4ee41f67d0ed1ff731f3a4) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
