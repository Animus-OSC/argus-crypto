# Running the gateway

For public access, start with the [keyless archive reader](READ-ONLY.md). It exposes a pinned snapshot over HTTP and MCP without execution, signing or settlement.

For private restart and delivery tests, see [simulated orders](SIMULATED-ORDERS.md). The opt-in fixture mode has its own local receipt store and never contacts a payment provider.

**Migration.** Every configuration publishing a ledger now requires both `trust` and `snapshot_sha256`. The [simulation example](gateway.json) includes the reference digest. Install the approved public key under the configured path. A profile listed in `live` must fit `max_seconds`. Remove disabled profiles from this list.

**Experimental execution modes.** The existing x402 adapter has no durable order recovery. Keep live settlement disabled for the public release. Both networked settlement modes require explicit operator opt-in through `allow_settlement`, which must be false or omitted in all other modes. Networked settlement requires separate authorization. Networked settlement and third-party program submission both require a loopback listener and loopback URL, with proxy mode and browser origins disabled. Never forward either from an external network.

For a separate execution host, observe the following limits.

- **The sandbox shares the kernel of its machine.** It is no boundary against hostile code. Give the gateway a virtual machine of its own that holds nothing else, and rebuild that machine from time to time. `accept_poc` is `false` in the sample, since `true` lets strangers run their programs.
- **Runs have no network.** A Foundry test on a fork gets the saved chain state as a file.
- **One run at a time.** A second request gets `503` with `Retry-After` and pays nothing.
- Only the verdicts `VERIFIED`, `VERIFIED_WITH_EXEMPTIONS`, `OVERCLAIMED` and `FAILED` are charged. A run that could not decide is free.

## Modes

| `mode` | Money | Listens on |
| --- | --- | --- |
| `read-only` | no worker or payment provider | loopback in the sample |
| `free` | none, no payment is asked for | loopback only |
| `dry-run` | simulation with test signatures | anywhere |
| `testnet` | test network, external provider | private loopback only |
| `mainnet` | real funds, experimental adapter | private loopback only |

The dry-run sample uses a placeholder recipient. The prices in the simulation are expressed in millionths of a USDC. Neither the reader nor the simulated service needs a wallet.


## Try it on this machine

```bash
cd verifier && go build -o /tmp/argus-verify ./cmd/argus-verify
/tmp/argus-verify keygen --private gateway.key --public gateway.pub
# put your folders into a copy of deploy/gateway.json, then:
/tmp/argus-verify serve --config gateway.json
python3 scripts/gateway_client.py --url http://127.0.0.1:8402 --operation repo-claim --request crypto-notes/000007/xsave-header --output result --trust gateway.pub
/tmp/argus-verify verify-seal --bundle result --trust gateway.pub
```

### Settlement limitations

The public distribution requires no provider account. Tests of the settlement interface use an in-process stand-in. The x402 adapter lacks durable payment reconciliation and authenticated post-restart delivery. It cannot safely sell a job to an external client. A simulation tests control flow only. Keep settlement disabled when deploying these examples.

## A machine for it

1. Create a small virtual machine with Ubuntu 24.04 or newer. Install `bubblewrap git python3 gcc`. If the gateway says that Bubblewrap has no permission for a namespace, AppArmor needs its profile `bwrap-userns-restrict`. Ubuntu 26.04 loads it by default. Ubuntu 24.04 has it in the package `apparmor-profiles`, from where you have to copy it: `cp /usr/share/apparmor/extra-profiles/bwrap-userns-restrict /etc/apparmor.d/ && apparmor_parser -r /etc/apparmor.d/bwrap-userns-restrict`. The gateway was tried on Ubuntu 26.04.
2. `useradd --system --home-dir /var/lib/argus-verify --create-home argus`, and make the key as that user.
3. Install `argus-verify` in `/usr/local/bin`, the settings in `/etc/argus-verify/gateway.json` and [argus-gateway.service](argus-gateway.service) in `/etc/systemd/system`.
4. `systemctl enable --now argus-gateway`. It tests its sandbox and its folders first, and refuses to start if something is wrong.

The sample unit is for isolated simulation. Recheck its resource limits on the target machine. Its stop timeout covers the configured worker deadline and shutdown window.

## Reachable from the internet

For a public archive, use the read-only configuration on a private address and let another machine face the internet. Disable outbound connections from the reader.

```text
client ── HTTPS ── public machine (Caddy) ── WireGuard ── gateway's machine
```

[wireguard.conf](wireguard.conf) and [Caddyfile](Caddyfile) are the two samples. Set `listen` to the WireGuard address, `public_url` to the public address with `https`, and `behind_proxy` to `true`, so that the limit of requests counts clients and not the proxy.

The [Dockerfile](Dockerfile) is experimental. The archive reader does not need sandbox permissions. Use a read-only deployment with no private key mount.

## Discovery

The archive reader publishes a registration document without registry IDs or payment support. A private adapter can carry operator-supplied registry metadata. The gateway does not independently verify an on-chain registration.
