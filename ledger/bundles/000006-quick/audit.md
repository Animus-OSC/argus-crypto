# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000006-quick-20261224T213943Z" `  
Project: ` "crypto-notes:000006:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:4695aace877d1fd9db75f122ecefa49098f2abe9fa8767ee8c8994883fb9436d  
Results digest: sha256:2b22417cbaf42e67c403cb8fbf72e5eeb7a61522cd6a142f2913e45253fb4c7c

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 5525 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 1557 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 5 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 9 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:text" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:text:counts" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:text:leaks" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:bounds" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:tests:prototypes" ` | unit | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:generated:sums" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:records" ` | static | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:stored-records" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:77bd4416f3ea7133b7910fcc4f88455188c21d1919ef5f345768c53981c6f816) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:ff059094b5d0443b207b4fd66cdf20eda218f83938b5cb6d83dee5b2461be9f3) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:2bd69c7494fa6fd5260a4aaa8cdda3bb24035f5ac8fa533804a87b2ad55aaae5) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:007f7ab95c3a0a4c1187aff80dfc39433e54b192576f3256ac40bc02bec20b18) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:04f78561e966d516e3de18cee0d95844852eaef5c81a9d3b82fa6fa43463fb9a) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:f85a4d036110cd6f846f57d185f74ef71ccf6e4bdccee6c8a35990aecf832f80) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:6c9e73c25b36581604d59ff614782a870e842ef379fd3f302994ca772939b94c) - CHECKED
- ` "check:text" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "check:text" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "check:text:counts" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "check:text:counts" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text:counts" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "check:text:leaks" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "check:text:leaks" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:text:leaks" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "check:tests:bounds" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "check:tests:bounds" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:bounds" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "check:tests:prototypes" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "check:tests:prototypes" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:tests:prototypes" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "check:generated" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "check:generated" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "check:generated:sums" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "check:generated:sums" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:generated:sums" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "check:records" `: ` "harness.out" ` (sha256:ca7ec42a4d61440ca560ccdc9f705da74ad07952baec0b95f9abf87096fa1eec) - CHECKED
- ` "check:records" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:records" `: ` "execution.json" ` (sha256:8d5f68d5515cc4ef2d0745e09bf201195fd99f5b5e305c878272331c31415334) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.out" ` (sha256:f85a4d036110cd6f846f57d185f74ef71ccf6e4bdccee6c8a35990aecf832f80) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:stored-records" `: ` "recount.json" ` (sha256:6c9e73c25b36581604d59ff614782a870e842ef379fd3f302994ca772939b94c) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
