# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000090-lean-20261225T143017Z" `  
Project: ` "crypto-notes:000090:lean" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:c22f00b373e52c2d6080a156996faad13b5b71bd8b20981ba3a93afeb406399c  
Results digest: sha256:92e035e9a73660ac81012a95e351abb50f4c0728a286566cf41c814fe2c42d9a

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 1803 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 15 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 3 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 11 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:build" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:statements-alone" ` | build | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:group:main" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:1" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:2" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:control:3" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:rest:BrokenDesigns.Transcribe" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:size" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:competitions" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:proposals" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:overruled" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:617dc3d55db2a2c6c73bbc745d8b0816fdab122cd7d86770bca41e15a87c0f06) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:17a4c9f4f5d2561a8db52dca2d3af76641254d51a781211b071f65b3b08a9195) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:54c203fcecf68248e6dea3c7c1990288e6a2bc417cc711aa9e61effd6721d999) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:061997c81b7bd1ce8ccde7e61d268d2674205d893aae8c35ace8f788a9138fb1) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:1278336ef647c55ffd27acb78f366ba952b672cfdd87b169e862f759dc6c85ae) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:b6d24e0313b89ec790add41be7fc9d8f409757d237823b9623d0f2f690aa3baa) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:5430b775da380e5fd6ca1f5a1874610678e0aefc467f4e8c861ba03d2f3cc4de) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:e3a23636230ff35a1fad5f57d886121248b9777f8dd0a3d4b3ce1e06b88c64c2) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:f1e61483886eb2e4460480f2d2e8a8a810c4696091983fe506e205df50e99cf4) - CHECKED
- ` "check:build" `: ` "harness.out" ` (sha256:b6d24e0313b89ec790add41be7fc9d8f409757d237823b9623d0f2f690aa3baa) - CHECKED
- ` "check:build" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:build" `: ` "execution.json" ` (sha256:5430b775da380e5fd6ca1f5a1874610678e0aefc467f4e8c861ba03d2f3cc4de) - CHECKED
- ` "check:statements-alone" `: ` "harness.out" ` (sha256:b6d24e0313b89ec790add41be7fc9d8f409757d237823b9623d0f2f690aa3baa) - CHECKED
- ` "check:statements-alone" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:statements-alone" `: ` "execution.json" ` (sha256:5430b775da380e5fd6ca1f5a1874610678e0aefc467f4e8c861ba03d2f3cc4de) - CHECKED
- ` "check:group:main" `: ` "harness.out" ` (sha256:b6d24e0313b89ec790add41be7fc9d8f409757d237823b9623d0f2f690aa3baa) - CHECKED
- ` "check:group:main" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:group:main" `: ` "execution.json" ` (sha256:5430b775da380e5fd6ca1f5a1874610678e0aefc467f4e8c861ba03d2f3cc4de) - CHECKED
- ` "check:control:1" `: ` "harness.out" ` (sha256:b6d24e0313b89ec790add41be7fc9d8f409757d237823b9623d0f2f690aa3baa) - CHECKED
- ` "check:control:1" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:1" `: ` "execution.json" ` (sha256:5430b775da380e5fd6ca1f5a1874610678e0aefc467f4e8c861ba03d2f3cc4de) - CHECKED
- ` "check:control:2" `: ` "harness.out" ` (sha256:b6d24e0313b89ec790add41be7fc9d8f409757d237823b9623d0f2f690aa3baa) - CHECKED
- ` "check:control:2" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:2" `: ` "execution.json" ` (sha256:5430b775da380e5fd6ca1f5a1874610678e0aefc467f4e8c861ba03d2f3cc4de) - CHECKED
- ` "check:control:3" `: ` "harness.out" ` (sha256:b6d24e0313b89ec790add41be7fc9d8f409757d237823b9623d0f2f690aa3baa) - CHECKED
- ` "check:control:3" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:control:3" `: ` "execution.json" ` (sha256:5430b775da380e5fd6ca1f5a1874610678e0aefc467f4e8c861ba03d2f3cc4de) - CHECKED
- ` "check:rest:BrokenDesigns.Transcribe" `: ` "harness.out" ` (sha256:b6d24e0313b89ec790add41be7fc9d8f409757d237823b9623d0f2f690aa3baa) - CHECKED
- ` "check:rest:BrokenDesigns.Transcribe" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:rest:BrokenDesigns.Transcribe" `: ` "execution.json" ` (sha256:5430b775da380e5fd6ca1f5a1874610678e0aefc467f4e8c861ba03d2f3cc4de) - CHECKED
- ` "check:recount:size" `: ` "recount.out" ` (sha256:e3a23636230ff35a1fad5f57d886121248b9777f8dd0a3d4b3ce1e06b88c64c2) - CHECKED
- ` "check:recount:size" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:size" `: ` "recount.json" ` (sha256:f1e61483886eb2e4460480f2d2e8a8a810c4696091983fe506e205df50e99cf4) - CHECKED
- ` "check:recount:competitions" `: ` "recount.out" ` (sha256:e3a23636230ff35a1fad5f57d886121248b9777f8dd0a3d4b3ce1e06b88c64c2) - CHECKED
- ` "check:recount:competitions" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:competitions" `: ` "recount.json" ` (sha256:f1e61483886eb2e4460480f2d2e8a8a810c4696091983fe506e205df50e99cf4) - CHECKED
- ` "check:recount:proposals" `: ` "recount.out" ` (sha256:e3a23636230ff35a1fad5f57d886121248b9777f8dd0a3d4b3ce1e06b88c64c2) - CHECKED
- ` "check:recount:proposals" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:proposals" `: ` "recount.json" ` (sha256:f1e61483886eb2e4460480f2d2e8a8a810c4696091983fe506e205df50e99cf4) - CHECKED
- ` "check:recount:overruled" `: ` "recount.out" ` (sha256:e3a23636230ff35a1fad5f57d886121248b9777f8dd0a3d4b3ce1e06b88c64c2) - CHECKED
- ` "check:recount:overruled" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:overruled" `: ` "recount.json" ` (sha256:f1e61483886eb2e4460480f2d2e8a8a810c4696091983fe506e205df50e99cf4) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
