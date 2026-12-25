# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000010-quick-20261224T213302Z" `  
Project: ` "crypto-notes:000010:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:3341f06546e198e484ad909fbdfb9151354680224f6581ecb9c0844610c8041f  
Results digest: sha256:7e9a2b36f4855941772a72dfa66f524705fa585ace71efb62ceb04fbc5fda830

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 4498 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 841 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 2 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 7 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:figures" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:names" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:recursion" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:649dd520bea2a3b53e26de7404772c15092deaa0b097c11ade9edfbd9615f03f) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:256b9fb45a5634563834cbaa0d9ff8ea44dceba7ced00f584e99dcfa2ace3b98) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:50dc26f1460aec6e00bb1890f72ec3853281e2bb077851869fc7ab3f60cc3e01) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:28219417b96fa5308023a11cf35aba7839ffa0660b943d09acf7ef1bce3d76dc) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:a841df2e85afb8badeeb879d7434b7260b79bbbe6cb52f7ceb7aee0da4b1c4ec) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:061ae4bafb1267acad7c00368e7fdc24aa8af6fb24d3b078dd9ef2521a4026c1) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:221850d101b4638c9e88806a991237179f5dadd4d2484fe8fdb839f56cbbc675) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:024d321b87753591616ed17828e38bc32d3801d56483bd96aadf1033803b26bc) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:4da942b9817de4d791adab312de224f58af202248d90cdb6f5ba139442216e67) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:061ae4bafb1267acad7c00368e7fdc24aa8af6fb24d3b078dd9ef2521a4026c1) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:221850d101b4638c9e88806a991237179f5dadd4d2484fe8fdb839f56cbbc675) - CHECKED
- ` "check:tests:figures" `: ` "harness.out" ` (sha256:061ae4bafb1267acad7c00368e7fdc24aa8af6fb24d3b078dd9ef2521a4026c1) - CHECKED
- ` "check:tests:figures" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:figures" `: ` "execution.json" ` (sha256:221850d101b4638c9e88806a991237179f5dadd4d2484fe8fdb839f56cbbc675) - CHECKED
- ` "check:tests:names" `: ` "harness.out" ` (sha256:061ae4bafb1267acad7c00368e7fdc24aa8af6fb24d3b078dd9ef2521a4026c1) - CHECKED
- ` "check:tests:names" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:names" `: ` "execution.json" ` (sha256:221850d101b4638c9e88806a991237179f5dadd4d2484fe8fdb839f56cbbc675) - CHECKED
- ` "check:tests:recursion" `: ` "harness.out" ` (sha256:061ae4bafb1267acad7c00368e7fdc24aa8af6fb24d3b078dd9ef2521a4026c1) - CHECKED
- ` "check:tests:recursion" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:recursion" `: ` "execution.json" ` (sha256:221850d101b4638c9e88806a991237179f5dadd4d2484fe8fdb839f56cbbc675) - CHECKED
- ` "check:generated" `: ` "harness.out" ` (sha256:061ae4bafb1267acad7c00368e7fdc24aa8af6fb24d3b078dd9ef2521a4026c1) - CHECKED
- ` "check:generated" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated" `: ` "execution.json" ` (sha256:221850d101b4638c9e88806a991237179f5dadd4d2484fe8fdb839f56cbbc675) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:061ae4bafb1267acad7c00368e7fdc24aa8af6fb24d3b078dd9ef2521a4026c1) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:221850d101b4638c9e88806a991237179f5dadd4d2484fe8fdb839f56cbbc675) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:024d321b87753591616ed17828e38bc32d3801d56483bd96aadf1033803b26bc) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:4da942b9817de4d791adab312de224f58af202248d90cdb6f5ba139442216e67) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
