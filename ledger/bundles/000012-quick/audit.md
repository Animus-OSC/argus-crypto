# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000012-quick-20261225T130939Z" `  
Project: ` "crypto-notes:000012:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:bb1d4a806b9b38f69b1cb6582a98b16c9e90f7ad10faf6337806efa4be0d8639  
Results digest: sha256:0f293b456b8426070e5522fdd250b8e7a2a639399a20f3b28058261f9eabb067

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 137678 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 14702 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 5 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 4 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:figures" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:b467c85882dfa8bd9afa268c8bc705e80813be496f4a224803b90c5b76794da3) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:130bcdf015fa4b18b13a2ced6cab20d3cd6f7e877603e5abc433b917bcc770f6) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:73f9cd23409bb28e432dc91fad71b2720447fe47a91c09cef6ce6b41b7e11fee) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:d707e38417e9a597001c734f3ad8dc43689e18b02a937d1fa284e562f339fb3b) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:ae6ad89c66d3360837012aa0ec4f0d7802192492bcbaf166cc9d0cc87ab33e27) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:249427573569af0e1f089e78162d4e5ca12778df1dc02f2269f7853992ba519a) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:64a783de9976ebc1932a4094492d79074fe361903b8143a82ce67416bed6e5cf) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:694b68bc103b6c570515859fbf86d90177db3a3fc0be008be4919cdc83ea0206) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:877ec5e928b87fff3a37c260126d1f0cffa665aff30cffa7398158fc17d1e94f) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:249427573569af0e1f089e78162d4e5ca12778df1dc02f2269f7853992ba519a) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:64a783de9976ebc1932a4094492d79074fe361903b8143a82ce67416bed6e5cf) - CHECKED
- ` "check:tests:figures" `: ` "harness.out" ` (sha256:249427573569af0e1f089e78162d4e5ca12778df1dc02f2269f7853992ba519a) - CHECKED
- ` "check:tests:figures" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:figures" `: ` "execution.json" ` (sha256:64a783de9976ebc1932a4094492d79074fe361903b8143a82ce67416bed6e5cf) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:249427573569af0e1f089e78162d4e5ca12778df1dc02f2269f7853992ba519a) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:64a783de9976ebc1932a4094492d79074fe361903b8143a82ce67416bed6e5cf) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:694b68bc103b6c570515859fbf86d90177db3a3fc0be008be4919cdc83ea0206) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:877ec5e928b87fff3a37c260126d1f0cffa665aff30cffa7398158fc17d1e94f) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
