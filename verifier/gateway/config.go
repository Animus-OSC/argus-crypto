//go:build linux

// Package gateway sells runs of the verifier over HTTP and MCP, with payments
// by x402. It adds no judgement: a paid result is the same sealed bundle that
// the command line gives.
package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
)

const (
	RepoClaim = "repo-claim"
	PoC       = "poc"

	Free    = "free"    // no payment at all
	DryRun  = "dry-run" // the whole exchange on the test network's terms, but no facilitator and no money
	Testnet = "testnet"
	Mainnet = "mainnet"
)

// Config is the file of a gateway. It holds paths to secrets, never a secret.
type Config struct {
	Listen      string `json:"listen"`
	PublicURL   string `json:"public_url"`
	Name        string `json:"name"`
	Description string `json:"description"`

	Mode        string `json:"mode"`
	PayTo       string `json:"pay_to"`
	Facilitator string `json:"facilitator"` // empty for the default of the network
	// FacilitatorKey is a file with the ID and private key of a CDP API key.
	FacilitatorKey string            `json:"facilitator_key"`
	Prices         map[string]string `json:"prices"` // in millionths of a USDC

	Key        string `json:"key"`
	Repository string `json:"repository"`
	Root       string `json:"root"`
	Tools      string `json:"tools"`
	Scratch    string `json:"scratch"`
	Ledger     string `json:"ledger"` // the folder with ledger.json, or empty

	// Live are the profiles that a request may run. AcceptPoC lets strangers run
	// their programs in the sandbox, which shares the kernel of this machine.
	Live        []string `json:"live"`
	AcceptPoC   bool     `json:"accept_poc"`
	MaxSeconds  int      `json:"max_seconds"`
	PerMinute   int      `json:"requests_per_minute"` // of one client
	BehindProxy bool     `json:"behind_proxy"`        // the last X-Forwarded-For names the client
	Origins     []string `json:"origins"`             // web pages that may call it

	// Agent is the identity in an ERC-8004 registry, once there is one.
	AgentID       int64  `json:"agent_id"`
	AgentRegistry string `json:"agent_registry"`
}

type network struct {
	id, asset, name, facilitator string
}

// The name is the one of the token's EIP-712 domain, which differs between the
// two deployments of USDC.
var networks = map[string]network{
	Testnet: {"eip155:84532", "0x036CbD53842c5426634e7929541eC2318f3dCF7e", "USDC", "https://x402.org/facilitator"},
	Mainnet: {"eip155:8453", "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", "USD Coin", coinbase + "/platform/v2/x402"},
}

const (
	// nobody is the recipient in the sample settings, whose money would be lost.
	nobody = "0x000000000000000000000000000000000000dEaD"
	// coinbase answers only to its customers, on the test network too.
	coinbase = "https://api.cdp.coinbase.com"
)

var (
	addressPattern  = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)
	amountPattern   = regexp.MustCompile(`^[1-9][0-9]{0,8}$`) // below 1,000 USDC
	registryPattern = regexp.MustCompile(`^eip155:[1-9][0-9]{0,9}:0x[0-9a-fA-F]{40}$`)
	hostPattern     = regexp.MustCompile(`^[A-Za-z0-9.:\[\]-]{1,253}$`)
)

func DecodeConfig(raw []byte) (Config, error) {
	var c Config
	if len(raw) > 64<<10 || !wire.Unique(raw, 4) {
		return c, errors.New("the settings are not one JSON object")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return c, fmt.Errorf("invalid settings: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return c, errors.New("trailing data after the settings")
	}
	return c, c.check()
}

func (c Config) terms() network {
	n := networks[Testnet]
	if c.Mode == Mainnet {
		n = networks[Mainnet]
	}
	if c.Facilitator != "" {
		n.facilitator = strings.TrimSuffix(c.Facilitator, "/")
	}
	return n
}

func (c Config) check() error {
	host, _, err := net.SplitHostPort(c.Listen)
	switch {
	case err != nil:
		return errors.New("listen has to be ADDRESS:PORT")
	case !slices.Contains([]string{Free, DryRun, Testnet, Mainnet}, c.Mode):
		return errors.New("mode has to be free, dry-run, testnet or mainnet")
	case !wire.Text(c.Name, 32) || strings.ContainsFunc(c.Name, func(r rune) bool { return r > 126 }) || !wire.Text(c.Description, 500):
		return errors.New("a service needs a name of up to 32 ASCII characters and a description")
	case c.MaxSeconds < 5 || c.MaxSeconds > 900 || c.PerMinute < 1 || c.PerMinute > 6000:
		return errors.New("max_seconds goes from 5 to 900, and requests_per_minute from 1 to 6000")
	case c.Key == "" || c.Scratch == "" || c.Root == "":
		return errors.New("key, scratch and root are needed")
	case !secure(c.PublicURL) || !secure(c.terms().facilitator):
		return errors.New("public_url and facilitator have to use https, except on this machine")
	case c.Mode == Free && net.ParseIP(host) == nil && host != "localhost" || c.Mode == Free && net.ParseIP(host) != nil && !net.ParseIP(host).IsLoopback():
		return errors.New("a free gateway listens on a loopback address only")
	case (c.AgentID != 0 || c.AgentRegistry != "") && (c.AgentID < 1 || !registryPattern.MatchString(c.AgentRegistry)):
		return errors.New("an agent needs its ID and its registry as eip155:CHAIN:ADDRESS")
	case c.Mode != Free && !addressPattern.MatchString(c.PayTo):
		return errors.New("pay_to has to be the address that gets the money")
	case (c.Mode == Testnet || c.Mode == Mainnet) && (strings.EqualFold(c.PayTo, "0x"+strings.Repeat("0", 40)) || strings.EqualFold(c.PayTo, nobody)):
		return errors.New("pay_to is an address of nobody: put yours")
	case (c.Mode == Testnet || c.Mode == Mainnet) && c.PayTo != checksum(c.PayTo):
		if c.PayTo == strings.ToLower(c.PayTo) {
			return errors.New("pay_to has no capital letters, which would show a typing error: compare it with your wallet, then write it as " + checksum(c.PayTo))
		}
		return errors.New("pay_to has a typing error: copy it from your wallet again")
	case (c.Mode == Testnet || c.Mode == Mainnet) && c.FacilitatorKey == "" && strings.HasPrefix(c.terms().facilitator, coinbase+"/"):
		return errors.New("Coinbase's facilitator needs an API key: put the path of its file into facilitator_key")
	}
	for name, amount := range c.Prices {
		if name != RepoClaim && name != PoC || !amountPattern.MatchString(amount) {
			return errors.New("prices are whole millionths of a USDC for repo-claim and poc")
		}
	}
	if c.Mode != Free && (c.Prices[RepoClaim] == "" || c.Prices[PoC] == "") {
		return errors.New("both operations need a price")
	}
	for _, id := range c.Live {
		p, _, err := catalog.Get(id)
		if err != nil {
			return err
		}
		if c.Repository == "" {
			return errors.New("live profiles need the repository")
		}
		if p.Runner.WallSeconds < 1 {
			return fmt.Errorf("%s has no time limit", id)
		}
	}
	return nil
}

// secure allows plain HTTP only to this machine.
func secure(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !hostPattern.MatchString(u.Host) {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback())
}
