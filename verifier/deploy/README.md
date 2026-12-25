# Running the gateway

The gateway sells runs of the verifier over HTTP and MCP. Read this first:

- **The sandbox shares the kernel of its machine.** It is no boundary against hostile code. Give the gateway a virtual machine of its own that holds nothing else, and rebuild that machine from time to time. `accept_poc` is `false` in the sample, since `true` lets strangers run their programs.
- **Runs have no network.** A Foundry test on a fork gets the saved chain state as a file.
- **One run at a time.** A second request gets `503` with `Retry-After` and pays nothing.
- Only the verdicts `VERIFIED`, `VERIFIED_WITH_EXEMPTIONS`, `OVERCLAIMED` and `FAILED` are charged. A run that could not decide is free.

## Modes

| `mode` | Money | Listens on |
| --- | --- | --- |
| `free` | none, no payment is asked for | loopback only |
| `dry-run` | none; the whole exchange with made-up signatures | anywhere |
| `testnet` | worthless USDC on Base Sepolia, through `x402.org` | anywhere |
| `mainnet` | USDC on Base, through Coinbase's facilitator | anywhere |

`pay_to` receives the money. Copy the address from your wallet as it stands: its upper and lower case letters are a check, and with `testnet` and `mainnet` the gateway refuses an address with a typing error. For an address in small letters only it prints the right form. It never holds a private key of a wallet. `prices` are in millionths of a USDC, so `"50000"` is $0.05.

## Try it on this machine

```bash
cd verifier && go build -o /tmp/argus-verify ./cmd/argus-verify
/tmp/argus-verify keygen --private gateway.key --public gateway.pub
# put your folders into a copy of deploy/gateway.json, then:
/tmp/argus-verify serve --config gateway.json
python3 scripts/gateway_client.py --url http://127.0.0.1:8402 --operation repo-claim --request crypto-notes/000010/quick --output result
/tmp/argus-verify verify-seal --bundle result --trust gateway.pub
```

### A first payment

Set `mode` to `testnet` and `pay_to` to your address, start the gateway again, and buy a run on the test network:

```bash
python3 scripts/gateway_client.py --url http://127.0.0.1:8402 --operation repo-claim --request crypto-notes/000007/xsave-header \
    --payer payer.key --output paid
```

The first call makes a new account in `payer.key`, prints its address, and is refused because the account is empty. Get test USDC for this address on Base Sepolia from [Circle's faucet](https://faucet.circle.com) and call it again. No ETH is needed, since the facilitator pays the fee. The client then prints the transaction, and the money is at `pay_to`. The key is for test money only.

The request has to be one with a definite verdict. `crypto-notes/000010/quick` ends as `INCOMPLETE` on any machine, so it is never charged.

`scripts/x402_probe.py` checks a gateway in `testnet` mode without any test USDC. It signs a correct payment with an account that owns nothing. The public facilitator has to refuse it for want of money and for no other reason, which shows that both sides understand each other.

### Real money

`mainnet` pays USDC on Base to `pay_to`, through [Coinbase's facilitator](https://docs.cdp.coinbase.com/x402/seller/facilitator). It answers only to its customers. Create a [secret API key](https://portal.cdp.coinbase.com/api-keys/secret) with the signature algorithm Ed25519, put its ID and secret into a file `{"id": "...", "privateKey": "..."}` with mode 0600, and name that file in `facilitator_key`.

Try the key on the test network first, with `mode` set to `testnet` and `facilitator` to `https://api.cdp.coinbase.com/platform/v2/x402`.

`mainnet` **was not tried here**, because it needs an account at Coinbase. The tests cover its terms and the login with a stand-in for the facilitator. Buy your first run yourself, with a wallet that supports x402, before you announce the address.

## A machine for it

1. Create a small virtual machine with Ubuntu 24.04 or newer. Install `bubblewrap git python3 gcc`. If the gateway says that Bubblewrap has no permission for a namespace, AppArmor needs its profile `bwrap-userns-restrict`. Ubuntu 26.04 loads it by default. Ubuntu 24.04 has it in the package `apparmor-profiles`, from where you have to copy it: `cp /usr/share/apparmor/extra-profiles/bwrap-userns-restrict /etc/apparmor.d/ && apparmor_parser -r /etc/apparmor.d/bwrap-userns-restrict`. The gateway was tried on Ubuntu 26.04.
2. `useradd --system --home-dir /var/lib/argus-verify --create-home argus`, and make the key as that user.
3. Install `argus-verify` in `/usr/local/bin`, the settings in `/etc/argus-verify/gateway.json` and [argus-gateway.service](argus-gateway.service) in `/etc/systemd/system`.
4. `systemctl enable --now argus-gateway`. It tests its sandbox and its folders first, and refuses to start if something is wrong.

The settings of the unit were tried with a real run. Its comment lists five popular ones that stop Bubblewrap.

## Reachable from the internet

Keep the gateway on a private address and let another machine face the internet:

```text
client ── HTTPS ── public machine (Caddy) ── WireGuard ── gateway's machine
```

[wireguard.conf](wireguard.conf) and [Caddyfile](Caddyfile) are the two samples. Set `listen` to the WireGuard address, `public_url` to the public address with `https`, and `behind_proxy` to `true`, so that the limit of requests counts clients and not the proxy. Allow outgoing connections from the gateway to the facilitator only.

[Dockerfile](Dockerfile) is an alternative that **was not run here**. Docker's default profiles forbid the namespaces that Bubblewrap needs, so it takes `--security-opt seccomp=unconfined --security-opt apparmor=unconfined --security-opt systempaths=unconfined`. That weakens the container, which is why the unit is the better choice.

## Being found

- Every `402` answer has the discovery data of x402's Bazaar. Coinbase's facilitator lists a service in its index after the first settled payment.
- `/.well-known/agent-registration.json` is the registration file of ERC-8004. To register, the owner of a wallet sends one transaction, for example with Foundry on the test network:

  ```bash
  cast send 0x8004A818BFB912233c491871b3d84c89A494BD9e "register(string)" https://verify.example.org/.well-known/agent-registration.json --rpc-url https://sepolia.base.org --account NAME
  ```

  On Base itself the registry is `0x8004A169FB4a3325136EB29fA0ceB6D2e539a432`. Then put the new ID and `eip155:84532:0x8004A818…` or `eip155:8453:0x8004A169…` with the full address into `agent_id` and `agent_registry`.
