# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000015-quick-20261225T143628Z" `  
Project: ` "crypto-notes:000015:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:51a4af414082c7e6d4100e4b0a9bf9302c23e0d83b9c4ea94028c0ba50f1a24d  
Results digest: sha256:593b263a82089a7180b9c526c56f34ac20a1474ab63955d5af961b6dde2a26f1

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 649 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 416 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 5 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 10 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:forms" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:processors" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:differences" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:x86-forms" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:arm-forms" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:arm-lists" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:mutants" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:arm-patterns" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:40089c00060edc41cc773b5777c63d022c5566469b9c1f767ee97a283bbf09af) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:aadf7f820886ec71a614aca2edfbea8571837eab9fa4623b188149148dd8430b) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:da3573a218f66fd056adecd0693a74a82663050ef8920534f720eed6d2a13632) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:c7aa322fc455cb320260569412c910df475b7478b0c02057aa688c5a7a835539) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:16ca6d77d00b83c686217ac1d866d39b7451c0001562d1affdcca24e52b1b1b6) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:e02b932ecc338d9057578105645ffeb2de19bd0e9c52ff8b7e3575fa07ae4fd5) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:f16034db095294d33e7d976790ac7a08f98380fed60ef02474481cd58dc97137) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:e0194922f482de1ab00602d4411873de7e4387dedb2eea08b9deafa7b32977bf) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:44dede3f3e8d49a844c9b881471b290577ce909e8e045ab73f3205352b7fa093) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:e02b932ecc338d9057578105645ffeb2de19bd0e9c52ff8b7e3575fa07ae4fd5) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:f16034db095294d33e7d976790ac7a08f98380fed60ef02474481cd58dc97137) - CHECKED
- ` "check:tests:forms" `: ` "harness.out" ` (sha256:e02b932ecc338d9057578105645ffeb2de19bd0e9c52ff8b7e3575fa07ae4fd5) - CHECKED
- ` "check:tests:forms" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:forms" `: ` "execution.json" ` (sha256:f16034db095294d33e7d976790ac7a08f98380fed60ef02474481cd58dc97137) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:e02b932ecc338d9057578105645ffeb2de19bd0e9c52ff8b7e3575fa07ae4fd5) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:f16034db095294d33e7d976790ac7a08f98380fed60ef02474481cd58dc97137) - CHECKED
- ` "check:recount:processors" `: ` "recount.out" ` (sha256:e0194922f482de1ab00602d4411873de7e4387dedb2eea08b9deafa7b32977bf) - CHECKED
- ` "check:recount:processors" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:processors" `: ` "recount.json" ` (sha256:44dede3f3e8d49a844c9b881471b290577ce909e8e045ab73f3205352b7fa093) - CHECKED
- ` "check:recount:differences" `: ` "recount.out" ` (sha256:e0194922f482de1ab00602d4411873de7e4387dedb2eea08b9deafa7b32977bf) - CHECKED
- ` "check:recount:differences" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:differences" `: ` "recount.json" ` (sha256:44dede3f3e8d49a844c9b881471b290577ce909e8e045ab73f3205352b7fa093) - CHECKED
- ` "check:recount:x86-forms" `: ` "recount.out" ` (sha256:e0194922f482de1ab00602d4411873de7e4387dedb2eea08b9deafa7b32977bf) - CHECKED
- ` "check:recount:x86-forms" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:x86-forms" `: ` "recount.json" ` (sha256:44dede3f3e8d49a844c9b881471b290577ce909e8e045ab73f3205352b7fa093) - CHECKED
- ` "check:recount:arm-forms" `: ` "recount.out" ` (sha256:e0194922f482de1ab00602d4411873de7e4387dedb2eea08b9deafa7b32977bf) - CHECKED
- ` "check:recount:arm-forms" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:arm-forms" `: ` "recount.json" ` (sha256:44dede3f3e8d49a844c9b881471b290577ce909e8e045ab73f3205352b7fa093) - CHECKED
- ` "check:recount:arm-lists" `: ` "recount.out" ` (sha256:e0194922f482de1ab00602d4411873de7e4387dedb2eea08b9deafa7b32977bf) - CHECKED
- ` "check:recount:arm-lists" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:arm-lists" `: ` "recount.json" ` (sha256:44dede3f3e8d49a844c9b881471b290577ce909e8e045ab73f3205352b7fa093) - CHECKED
- ` "check:recount:mutants" `: ` "recount.out" ` (sha256:e0194922f482de1ab00602d4411873de7e4387dedb2eea08b9deafa7b32977bf) - CHECKED
- ` "check:recount:mutants" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:mutants" `: ` "recount.json" ` (sha256:44dede3f3e8d49a844c9b881471b290577ce909e8e045ab73f3205352b7fa093) - CHECKED
- ` "check:recount:arm-patterns" `: ` "recount.out" ` (sha256:e0194922f482de1ab00602d4411873de7e4387dedb2eea08b9deafa7b32977bf) - CHECKED
- ` "check:recount:arm-patterns" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:arm-patterns" `: ` "recount.json" ` (sha256:44dede3f3e8d49a844c9b881471b290577ce909e8e045ab73f3205352b7fa093) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
