# Argus audit

Result: **PASS**

Run: ` "crypto-notes-000002-quick-20261224T203632Z" `  
Project: ` "crypto-notes:000002:quick" `  
Repository: ` "https://github.com/anthropics/crypto-notes" `  
Source SHA: a9d52cd52f439085d5bcb306a8c318cd258878e9  
Plan digest: sha256:31139548c37b52640a8f621e533873c65935a805aefb25b9c202c60fa81de88c  
Results digest: sha256:768011f4876a7f8556135ef560556920d9125e47ee47a3ebb2ed02f4b2a1a8f8

All required groups passed and their evidence matched.

Next: retain the plan, observations and evidence with this run.

This report checks caller-collected observations, completeness and local artifact hashes. It does not authenticate the observer, prove execution or authorize production. All declared stages are mandatory.

| Stage | Kind | Reported | Assessed | Checks run | Artifact integrity | Summary |
| --- | --- | --- | --- | ---: | --- | --- |
| ` "source-pin" ` | static | PASS | PASS | 13054 | CHECKED | ` "Every file of the pinned folders has the object name that the commit records" ` |
| ` "sandbox-controls" ` | security | PASS | PASS | 3 | CHECKED | ` "In this sandbox the good fixture passes, the bad one fails and the isolation holds" ` |
| ` "proof-scan" ` | static | PASS | PASS | 6107 | CHECKED | ` "All files with rules were read; the hits count as exemptions or as open questions" ` |
| ` "claim-map" ` | static | PASS | PASS | 5 | CHECKED | ` "Every quoted claim and limit stands at its line of the pinned source" ` |
| ` "harness-inventory" ` | static | PASS | PASS | 10 | CHECKED | ` "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree" ` |
| ` "check:map:-python3-check.py" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:map:-python3-links.py" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:bench:-python3-appendix_tables.py" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:formulas:-python3-tools:gen_all.py---check" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:proofs:-python3-tools-schedule:regen.py---check" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:code:small:-make-check" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:formulas" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:statements" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:aws-lc" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |
| ` "check:recount:verified-garbage" ` | custom | PASS | PASS | 1 | CHECKED | ` "Reported as passed by the harness" ` |

## Evidence references

- ` "source-pin" `: ` "source.json" ` (sha256:312837208913c7c2974f2241dba724124cf236532948fbe53fe32674968b0118) - CHECKED
- ` "sandbox-controls" `: ` "controls.json" ` (sha256:15e605a679d95ac4f694933b2c33c63739feb5f0c66c65cc6ac73ec9e6611d52) - CHECKED
- ` "sandbox-controls" `: ` "control-pass.receipt-v1.json" ` (sha256:49acadc92a41df10df6d8aa6b66c6e30809dc908cb5ab7204b10e3b654b1e430) - CHECKED
- ` "sandbox-controls" `: ` "control-fail.receipt-v1.json" ` (sha256:c00ba5b1743ddc1c82ecf7923d4faa27e0e5478c74aa1fa6a4613a91d35fa514) - CHECKED
- ` "proof-scan" `: ` "scan.json" ` (sha256:ea96a61fcbd5cc3e944237451cfd497a00f959080912955d9f0c75e8984c5f9f) - CHECKED
- ` "claim-map" `: ` "claims.json" ` (sha256:fb86ebd06f36d194741109710c25cbbf20d996152791444f97372518a006b61c) - CHECKED
- ` "harness-inventory" `: ` "harness.out" ` (sha256:d9696a8b38ae4a72b0256664842eae01136b5a1349389fa431b31b2f57680951) - CHECKED
- ` "harness-inventory" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "execution.json" ` (sha256:a14b30cf63f0b47415dc69c44b821cd26c3088624cbf9f6bf3d9124fbcc5d6fb) - CHECKED
- ` "harness-inventory" `: ` "recount.out" ` (sha256:f0aae545e97d9cab2863175266d3609ac41ee348dfc9d9759d4aee4cb803f657) - CHECKED
- ` "harness-inventory" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "harness-inventory" `: ` "recount.json" ` (sha256:f81f6453b02f418f1e592bfa5b8aa7692cdf06ee45b50c4894b514e3921132e3) - CHECKED
- ` "check:map:-python3-check.py" `: ` "harness.out" ` (sha256:d9696a8b38ae4a72b0256664842eae01136b5a1349389fa431b31b2f57680951) - CHECKED
- ` "check:map:-python3-check.py" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:map:-python3-check.py" `: ` "execution.json" ` (sha256:a14b30cf63f0b47415dc69c44b821cd26c3088624cbf9f6bf3d9124fbcc5d6fb) - CHECKED
- ` "check:map:-python3-links.py" `: ` "harness.out" ` (sha256:d9696a8b38ae4a72b0256664842eae01136b5a1349389fa431b31b2f57680951) - CHECKED
- ` "check:map:-python3-links.py" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:map:-python3-links.py" `: ` "execution.json" ` (sha256:a14b30cf63f0b47415dc69c44b821cd26c3088624cbf9f6bf3d9124fbcc5d6fb) - CHECKED
- ` "check:bench:-python3-appendix_tables.py" `: ` "harness.out" ` (sha256:d9696a8b38ae4a72b0256664842eae01136b5a1349389fa431b31b2f57680951) - CHECKED
- ` "check:bench:-python3-appendix_tables.py" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:bench:-python3-appendix_tables.py" `: ` "execution.json" ` (sha256:a14b30cf63f0b47415dc69c44b821cd26c3088624cbf9f6bf3d9124fbcc5d6fb) - CHECKED
- ` "check:formulas:-python3-tools:gen_all.py---check" `: ` "harness.out" ` (sha256:d9696a8b38ae4a72b0256664842eae01136b5a1349389fa431b31b2f57680951) - CHECKED
- ` "check:formulas:-python3-tools:gen_all.py---check" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:formulas:-python3-tools:gen_all.py---check" `: ` "execution.json" ` (sha256:a14b30cf63f0b47415dc69c44b821cd26c3088624cbf9f6bf3d9124fbcc5d6fb) - CHECKED
- ` "check:proofs:-python3-tools-schedule:regen.py---check" `: ` "harness.out" ` (sha256:d9696a8b38ae4a72b0256664842eae01136b5a1349389fa431b31b2f57680951) - CHECKED
- ` "check:proofs:-python3-tools-schedule:regen.py---check" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:proofs:-python3-tools-schedule:regen.py---check" `: ` "execution.json" ` (sha256:a14b30cf63f0b47415dc69c44b821cd26c3088624cbf9f6bf3d9124fbcc5d6fb) - CHECKED
- ` "check:code:small:-make-check" `: ` "harness.out" ` (sha256:d9696a8b38ae4a72b0256664842eae01136b5a1349389fa431b31b2f57680951) - CHECKED
- ` "check:code:small:-make-check" `: ` "harness.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:code:small:-make-check" `: ` "execution.json" ` (sha256:a14b30cf63f0b47415dc69c44b821cd26c3088624cbf9f6bf3d9124fbcc5d6fb) - CHECKED
- ` "check:recount:formulas" `: ` "recount.out" ` (sha256:f0aae545e97d9cab2863175266d3609ac41ee348dfc9d9759d4aee4cb803f657) - CHECKED
- ` "check:recount:formulas" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:formulas" `: ` "recount.json" ` (sha256:f81f6453b02f418f1e592bfa5b8aa7692cdf06ee45b50c4894b514e3921132e3) - CHECKED
- ` "check:recount:statements" `: ` "recount.out" ` (sha256:f0aae545e97d9cab2863175266d3609ac41ee348dfc9d9759d4aee4cb803f657) - CHECKED
- ` "check:recount:statements" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:statements" `: ` "recount.json" ` (sha256:f81f6453b02f418f1e592bfa5b8aa7692cdf06ee45b50c4894b514e3921132e3) - CHECKED
- ` "check:recount:aws-lc" `: ` "recount.out" ` (sha256:f0aae545e97d9cab2863175266d3609ac41ee348dfc9d9759d4aee4cb803f657) - CHECKED
- ` "check:recount:aws-lc" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:aws-lc" `: ` "recount.json" ` (sha256:f81f6453b02f418f1e592bfa5b8aa7692cdf06ee45b50c4894b514e3921132e3) - CHECKED
- ` "check:recount:verified-garbage" `: ` "recount.out" ` (sha256:f0aae545e97d9cab2863175266d3609ac41ee348dfc9d9759d4aee4cb803f657) - CHECKED
- ` "check:recount:verified-garbage" `: ` "recount.err" ` (sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855) - CHECKED
- ` "check:recount:verified-garbage" `: ` "recount.json" ` (sha256:f81f6453b02f418f1e592bfa5b8aa7692cdf06ee45b50c4894b514e3921132e3) - CHECKED

Missing stages are NOT_RUN and block the aggregate. UNCERTAIN takes precedence over incomplete evidence, then FAIL, then PASS. No artifact bodies are embedded.
