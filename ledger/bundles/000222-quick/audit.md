# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000222-quick-20261224T213324Z" `  
Project: ` "crypto-notes:000222:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:d84363cf4f853cbf66969780ee61a99fcfc99e139f04d8fa0797081ebfd199d7  
Results digest: sha256:2e4e241afacc5604f3abfc1c621299ae662bcb650c358539cb61f4d78789ccf3

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 137821 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 202 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 1 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 2 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:41b3e85ec389c199e9fc0e935bab78adf1f361573f784bf9617328c60a1904d9) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:885b3301a4c1d609edb3a332c14c1768695b3b9e4943b33708cf639553bf8fc3) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:e0528eb0ac0f185d6c254a9b4ed98f834a4734f2b7341b8c83bca14d6274a0e8) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:83d85641b7e5638f5f73a67993ef9ccde7a49bd6ee3d9aa2f668fab4d73ed67d) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:62f2b7ae84ac859ae6942fae6388a032882fe6e1027ce00d9af49b9dd503716c) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:4d13f99777bf4868dade550965d4c4b5df88089d8b67bee9f19e6b15eb708494) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:394f8f4631acbd86da0fd5827e5647708a960c686f227da07086602c8fee4bc7) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:024d321b87753591616ed17828e38bc32d3801d56483bd96aadf1033803b26bc) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:37aaf098c70c32a757fe52217b5367187dda7ce67ee709857550b1862f972b26) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:4d13f99777bf4868dade550965d4c4b5df88089d8b67bee9f19e6b15eb708494) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:394f8f4631acbd86da0fd5827e5647708a960c686f227da07086602c8fee4bc7) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:024d321b87753591616ed17828e38bc32d3801d56483bd96aadf1033803b26bc) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:37aaf098c70c32a757fe52217b5367187dda7ce67ee709857550b1862f972b26) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
