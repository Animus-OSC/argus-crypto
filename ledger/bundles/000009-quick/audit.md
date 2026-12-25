# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000009-quick-20261224T214557Z" `  
Project: ` "crypto-notes:000009:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:f22fd3b15bd187215771b3b307323f6ac9a1111ab3c675811c8964ea7640889f  
Results digest: sha256:f6c2384527653c131ea5323c644a46a4c67cafba3a86f6f89e3fbd6b5302023a

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 297 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 81 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 2 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 7 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:programs" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:protocols" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:search" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:replay" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:bd377dcc7f84acf516980a2b7657b1fd72b518b41d56662d8dc736d6a792a5c1) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:0e62b6ad20d1f09622c3e22f1fbf930e5e215a78ea54ca3a5a2625a826fe14a6) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:b98fec6a998df3befe5ab828d5ab0a7dbe8fef6fd7f1b209120bacf9b93925eb) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:1616472a47d0a7e7f979cd90860950f65262d6a0551cc179ce20692864de4613) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:6fa040f4f97cf0583341e1d03b22afefbf6220afcc1a82e0df48439278798e10) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:07c5f27a9b6fc40d9795cda5599b22efb685b73fd8201566667841e0790211ba) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:90bcf61d40ccbdad8545523de9ce0b7e5d2880cdd76378bb6e100eae092c70af) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:024d321b87753591616ed17828e38bc32d3801d56483bd96aadf1033803b26bc) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:8d668f3d15256a557d8ec0768129752e10dd32e368910e53fa13e20b54c45fab) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:07c5f27a9b6fc40d9795cda5599b22efb685b73fd8201566667841e0790211ba) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:90bcf61d40ccbdad8545523de9ce0b7e5d2880cdd76378bb6e100eae092c70af) - CHECKED
- ` "check:tests:programs" `: ` "harness.out" ` (sha256:07c5f27a9b6fc40d9795cda5599b22efb685b73fd8201566667841e0790211ba) - CHECKED
- ` "check:tests:programs" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:programs" `: ` "execution.json" ` (sha256:90bcf61d40ccbdad8545523de9ce0b7e5d2880cdd76378bb6e100eae092c70af) - CHECKED
- ` "check:tests:protocols" `: ` "harness.out" ` (sha256:07c5f27a9b6fc40d9795cda5599b22efb685b73fd8201566667841e0790211ba) - CHECKED
- ` "check:tests:protocols" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:protocols" `: ` "execution.json" ` (sha256:90bcf61d40ccbdad8545523de9ce0b7e5d2880cdd76378bb6e100eae092c70af) - CHECKED
- ` "check:tests:search" `: ` "harness.out" ` (sha256:07c5f27a9b6fc40d9795cda5599b22efb685b73fd8201566667841e0790211ba) - CHECKED
- ` "check:tests:search" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:search" `: ` "execution.json" ` (sha256:90bcf61d40ccbdad8545523de9ce0b7e5d2880cdd76378bb6e100eae092c70af) - CHECKED
- ` "check:tests:replay" `: ` "harness.out" ` (sha256:07c5f27a9b6fc40d9795cda5599b22efb685b73fd8201566667841e0790211ba) - CHECKED
- ` "check:tests:replay" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:replay" `: ` "execution.json" ` (sha256:90bcf61d40ccbdad8545523de9ce0b7e5d2880cdd76378bb6e100eae092c70af) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:07c5f27a9b6fc40d9795cda5599b22efb685b73fd8201566667841e0790211ba) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:90bcf61d40ccbdad8545523de9ce0b7e5d2880cdd76378bb6e100eae092c70af) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:024d321b87753591616ed17828e38bc32d3801d56483bd96aadf1033803b26bc) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:8d668f3d15256a557d8ec0768129752e10dd32e368910e53fa13e20b54c45fab) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
