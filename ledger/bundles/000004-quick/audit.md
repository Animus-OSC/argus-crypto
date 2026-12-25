# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000004-quick-20261224T214112Z" `  
Project: ` "crypto-notes:000004:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:17d1cd886eb6904cf9fbfdc6cef02e7e1dfbe0aec10ac327c3866c4c98f8f765  
Results digest: sha256:f2ef4d4897f78fb1578c0782729516f2b446fa9af9b26317ef16f7d9fd397c8f

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 17110 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 677 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 4 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 12 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:assembly" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:schedules" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:tables" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:taint:loaded-words" ` | security | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:taint:shift-counts" ` | security | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records:proof-mutants" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:encapsulation" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:liboqs" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:b51a91f7fb436ec49d9ed48c4011cd5804e6aa2d301db6df520fe10886033c89) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:658ef05a27b2f79712a15ef9b40f093ca76f1cdf399d83a5a7333f76f2f335e0) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:709a73cb559142371b3a4a69d1efc317a4e1eb8b933a6db7d0333087dfa6a214) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:7851f5d83042b5341b6f77870348a94b4400d0db5993fa8cb869b3c861ec02f4) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:a7de94d8dc442e62a9cce06181539b579e6ec13a3c1e22491960b8f8aa42abaf) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:a2ee8e7535addf3ebc86319099c9f26708630f375d98e78d0d9cf45c322401b6) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:35594af956b6deb2f67d0b8143d78752f4fbb3f2b5da723e9f20ac67a341fde0) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:tests" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:tests" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:generated:assembly" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:generated:assembly" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:assembly" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:generated:schedules" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:generated:schedules" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:schedules" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:generated:tables" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:generated:tables" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:tables" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:taint:loaded-words" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:taint:loaded-words" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:taint:loaded-words" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:taint:shift-counts" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:taint:shift-counts" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:taint:shift-counts" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:records:proof-mutants" `: ` "harness.out" ` (sha256:d11277e065793d7f08efedad64a0209245127b80c2282f5bc003cd141c7cfce5) - CHECKED
- ` "check:records:proof-mutants" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records:proof-mutants" `: ` "execution.json" ` (sha256:01715a84468ff095a5586940e83f4d0a3d3700e824c2392e44f91be41c05fbe5) - CHECKED
- ` "check:recount:encapsulation" `: ` "recount.out" ` (sha256:a2ee8e7535addf3ebc86319099c9f26708630f375d98e78d0d9cf45c322401b6) - CHECKED
- ` "check:recount:encapsulation" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:encapsulation" `: ` "recount.json" ` (sha256:35594af956b6deb2f67d0b8143d78752f4fbb3f2b5da723e9f20ac67a341fde0) - CHECKED
- ` "check:recount:liboqs" `: ` "recount.out" ` (sha256:a2ee8e7535addf3ebc86319099c9f26708630f375d98e78d0d9cf45c322401b6) - CHECKED
- ` "check:recount:liboqs" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:liboqs" `: ` "recount.json" ` (sha256:35594af956b6deb2f67d0b8143d78752f4fbb3f2b5da723e9f20ac67a341fde0) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:a2ee8e7535addf3ebc86319099c9f26708630f375d98e78d0d9cf45c322401b6) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:35594af956b6deb2f67d0b8143d78752f4fbb3f2b5da723e9f20ac67a341fde0) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
