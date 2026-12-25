# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000005-quick-20261224T220143Z" `  
Project: ` "crypto-notes:000005:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:a76a293e84a358ada686b4b200217d8fce8d4117821c92df7db28d0862051fa6  
Results digest: sha256:8de3ac8aa85119a59f5129e55d317ddd7443b2e82136b7010fa7aa49b01d9b67

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 8522 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 4563 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 3 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 9 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:files" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:params" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:rust" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:cases" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:reference" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:tables" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:15c6f00cd575d176d1f5f753ab47221ffc98f6a4d984790ae45a3f5220eccce2) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:338bd75656aec73cbd27682977ccc6bbb0a4fb412b9482453da72fc51acab9ca) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:e258c48733a3977a4909bec50f96456f55f836ca3fa124a4232945ca227d77e2) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:72e0f6a397929f426304c5d574e4133f2a7ba7527ef61cf2f4a7405043f6534c) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:4f1509e27bba1f808682e1747ca5a5e36e9c56a9329c3182fd497e656fb9f38a) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:5a8d3e52860494b16bd3dc8a9cbc6e38b22c890d151466429bce9a2b98117fdc) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:7ad028af9bd3bbf958ec64f49887b81fe26fb9e9ed75a3ae31b57eee15c9ce35) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "check:generated:files" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "check:generated:files" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:files" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "check:generated:params" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "check:generated:params" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:params" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "check:tests:rust" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "check:tests:rust" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:rust" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "check:tests:cases" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "check:tests:cases" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:cases" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "check:tests:reference" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "check:tests:reference" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:reference" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "check:generated:tables" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "check:generated:tables" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:tables" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:f25beb0ca0ad7f67aae1e89779c3bb23044d8aac557ae5c75f1558cb76440c88) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:ae1cad9026badbdc2da7b1203a7d558559b1e1b983d4e27da00a005a2481ba0d) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:5a8d3e52860494b16bd3dc8a9cbc6e38b22c890d151466429bce9a2b98117fdc) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:7ad028af9bd3bbf958ec64f49887b81fe26fb9e9ed75a3ae31b57eee15c9ce35) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
