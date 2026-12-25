# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000011-quick-20261224T214228Z" `  
Project: ` "crypto-notes:000011:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:97b199497024487a4a4c49b0b1fe58e5a4858d3e51dbd9533d73efd2d2545f16  
Results digest: sha256:3545c6ccce2c7dc74c04909f46fdbd4b37529b3f13e682d9f9d8ca8af23fe435

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 46064 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 148 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 4 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 10 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:short" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:sighashes" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:signatures" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:vectors:short" ` | integration | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:vectors" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stateless" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stateful" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:6f93dd901ea45c09016698df051971c57ac126e8dfb403b863d9f852f7f8e27e) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:13a122656b65495d919fa5066fd263bc9931e5a77725f80a74df5c9526f0933f) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:bf43832e9fcf1d7fcce43b71dd331d7c55dd35035c9d2ca65e3b6a0e4e1a2c69) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:444a07c131c74e32990ad8fdd4236bf083f7fb7c9ec17f7f158457b5e62dd8c8) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:461c95c11e8b1339480fad81d069af8aa7fb60922953e5ca2e0d833179e68a70) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:5c421b3c474a782ea4bc5a68df0a282c994d660dda67731d16c1bce48646343e) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:e39333580220e0e7a908a37801cdef48d7b73f2173792aea2a4a5d5d023b7016) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:f746234ac2b5c2982b0c7ba52aa637130bc27b0788bbbafea5fa881142436811) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:65819f108e1a13858d7717204f209f4147cb19c57c2ea07a9a36adbd83b2764d) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:5c421b3c474a782ea4bc5a68df0a282c994d660dda67731d16c1bce48646343e) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:e39333580220e0e7a908a37801cdef48d7b73f2173792aea2a4a5d5d023b7016) - CHECKED
- ` "check:tests:short" `: ` "harness.out" ` (sha256:5c421b3c474a782ea4bc5a68df0a282c994d660dda67731d16c1bce48646343e) - CHECKED
- ` "check:tests:short" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:short" `: ` "execution.json" ` (sha256:e39333580220e0e7a908a37801cdef48d7b73f2173792aea2a4a5d5d023b7016) - CHECKED
- ` "check:generated:sighashes" `: ` "harness.out" ` (sha256:5c421b3c474a782ea4bc5a68df0a282c994d660dda67731d16c1bce48646343e) - CHECKED
- ` "check:generated:sighashes" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:sighashes" `: ` "execution.json" ` (sha256:e39333580220e0e7a908a37801cdef48d7b73f2173792aea2a4a5d5d023b7016) - CHECKED
- ` "check:generated:signatures" `: ` "harness.out" ` (sha256:5c421b3c474a782ea4bc5a68df0a282c994d660dda67731d16c1bce48646343e) - CHECKED
- ` "check:generated:signatures" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:signatures" `: ` "execution.json" ` (sha256:e39333580220e0e7a908a37801cdef48d7b73f2173792aea2a4a5d5d023b7016) - CHECKED
- ` "check:vectors:short" `: ` "harness.out" ` (sha256:5c421b3c474a782ea4bc5a68df0a282c994d660dda67731d16c1bce48646343e) - CHECKED
- ` "check:vectors:short" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:vectors:short" `: ` "execution.json" ` (sha256:e39333580220e0e7a908a37801cdef48d7b73f2173792aea2a4a5d5d023b7016) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:5c421b3c474a782ea4bc5a68df0a282c994d660dda67731d16c1bce48646343e) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:e39333580220e0e7a908a37801cdef48d7b73f2173792aea2a4a5d5d023b7016) - CHECKED
- ` "check:recount:vectors" `: ` "recount.out" ` (sha256:f746234ac2b5c2982b0c7ba52aa637130bc27b0788bbbafea5fa881142436811) - CHECKED
- ` "check:recount:vectors" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:vectors" `: ` "recount.json" ` (sha256:65819f108e1a13858d7717204f209f4147cb19c57c2ea07a9a36adbd83b2764d) - CHECKED
- ` "check:recount:stateless" `: ` "recount.out" ` (sha256:f746234ac2b5c2982b0c7ba52aa637130bc27b0788bbbafea5fa881142436811) - CHECKED
- ` "check:recount:stateless" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stateless" `: ` "recount.json" ` (sha256:65819f108e1a13858d7717204f209f4147cb19c57c2ea07a9a36adbd83b2764d) - CHECKED
- ` "check:recount:stateful" `: ` "recount.out" ` (sha256:f746234ac2b5c2982b0c7ba52aa637130bc27b0788bbbafea5fa881142436811) - CHECKED
- ` "check:recount:stateful" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stateful" `: ` "recount.json" ` (sha256:65819f108e1a13858d7717204f209f4147cb19c57c2ea07a9a36adbd83b2764d) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:f746234ac2b5c2982b0c7ba52aa637130bc27b0788bbbafea5fa881142436811) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:65819f108e1a13858d7717204f209f4147cb19c57c2ea07a9a36adbd83b2764d) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
