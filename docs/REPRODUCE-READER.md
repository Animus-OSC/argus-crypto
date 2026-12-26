# Recheck the archived ledger

The ledger links here from a frozen historical snapshot. A reader can reconstruct the two ledger files offline. This operation verifies stored results and leaves the count of independent observations unchanged. Fresh execution and its separate environment requirements are described in the source revision identified by the kit's `build.json`.

From the extracted Linux x86-64 kit, with a separately authenticated binary, ledger key and file inventory, run the following commands.

```sh
set -eu
python3 -B verifier/scripts/check_reference.py
./argus-verify ledger --bundles ledger/bundles --trust ledger/ledger.pub --output ledger --check
```

The command must exit 0 for byte-identical historical JSON and Markdown. The recorded failed and incomplete verdicts remain visible. Never replace the archived input to make a comparison pass. Consult the [reader guide](../docs/READER-KIT.md), [compatibility checks](../docs/OFFLINE-EVIDENCE.md) and [public key status](../docs/KEY-STATUS.md).
