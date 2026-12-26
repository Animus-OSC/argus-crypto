# Gateway diagnostics and privacy

## Service logs

The built-in server records its listening address and mode at startup. For runs, it records the operation, verdict, payment state and elapsed seconds or a fixed failure code. A transport diagnostic produces `http_server_error`. Simulation events carry an operation, outcome and duration. Log records also include time, level and event name. Keep these records private because timing can reveal activity.

Avoid request logging at the proxy, tracing agent and collector. Exclude client addresses, paths, headers, bodies, tool arguments, credentials, identifiers, evidence and provider responses. Restrict log and backup access to operators, set a retention period and test rotation and deletion. The gateway has no log retention service. A separately hosted HTTP handler, startup errors, process crash output and external services have separate logging policies.

## Client and storage boundaries

HTTP and MCP diagnostics use fixed codes for refusals, including `authorization_refused` and `settlement_refused`. A pending outcome remains `settlement_pending`. Transaction, network, payer and extension data still travel in protocol responses. Request IDs, signed results, artifact identifiers and archives can also reach clients. Treat these responses as sensitive and keep them out of support tickets.

The rate limiter holds client addresses or IPv6 prefixes in memory. The private [simulation store](SIMULATED-ORDERS.md) retains order metadata and bearer digests for replay protection. Delivery expiry does not erase the order. Restrict the store and its backups to the service account. Retire disposable stores after recovery checks and outstanding orders are resolved.

If sensitive data reaches a log, restrict access, stop forwarding, identify affected copies and revoke exposed credentials. Share only reviewed, redacted incident details. Use synthetic markers to confirm the fix from the `verifier` directory.

```sh
go test -count=1 -race -run '^TestPrivacy' ./gateway
```
