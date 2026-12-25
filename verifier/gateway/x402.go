//go:build linux

package gateway

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/internal/wire"
)

// The types of x402 version 2, scheme "exact" on EVM networks, as its
// specification at github.com/x402-foundation/x402 gives them.
type (
	Terms struct {
		Scheme            string            `json:"scheme"`
		Network           string            `json:"network"`
		Amount            string            `json:"amount"`
		Asset             string            `json:"asset"`
		PayTo             string            `json:"payTo"`
		MaxTimeoutSeconds int               `json:"maxTimeoutSeconds"`
		Extra             map[string]string `json:"extra"`
	}
	Resource struct {
		URL         string   `json:"url"`
		Description string   `json:"description"`
		MimeType    string   `json:"mimeType"`
		ServiceName string   `json:"serviceName"`
		Tags        []string `json:"tags"`
	}
	Required struct {
		X402Version int            `json:"x402Version"`
		Error       string         `json:"error"`
		Resource    Resource       `json:"resource"`
		Accepts     []Terms        `json:"accepts"`
		Extensions  map[string]any `json:"extensions"`
	}
	Settlement struct {
		Success      bool           `json:"success"`
		ErrorReason  string         `json:"errorReason,omitempty"`
		ErrorMessage string         `json:"errorMessage,omitempty"`
		Payer        string         `json:"payer,omitempty"`
		Transaction  string         `json:"transaction"`
		Network      string         `json:"network"`
		Extensions   map[string]any `json:"extensions,omitempty"`
	}
	verification struct {
		IsValid       bool   `json:"isValid"`
		InvalidReason string `json:"invalidReason"`
		Payer         string `json:"payer"`
	}
	payment struct {
		X402Version int   `json:"x402Version"`
		Accepted    Terms `json:"accepted"`
		Payload     struct {
			Signature     string `json:"signature"`
			Authorization struct {
				From        string `json:"from"`
				To          string `json:"to"`
				Value       string `json:"value"`
				ValidAfter  string `json:"validAfter"`
				ValidBefore string `json:"validBefore"`
				Nonce       string `json:"nonce"`
			} `json:"authorization"`
		} `json:"payload"`
	}
)

const maxHeader = 8190 // bytes of a payment header, as many servers accept

// pending is the one answer to a settlement that is neither success nor
// failure. The transaction may still be confirmed, so nothing is sent again.
const pending = "settlement_pending"

// A Facilitator verifies payments and settles them on the chain.
type Facilitator interface {
	Verify(ctx context.Context, payment json.RawMessage, t Terms) (verification, error)
	Settle(ctx context.Context, payment json.RawMessage, t Terms) (Settlement, error)
}

// rehearsal stands in for the facilitator of a dry run. No money moves, and its
// settlement says so.
type rehearsal struct{}

func (rehearsal) Verify(context.Context, json.RawMessage, Terms) (verification, error) {
	return verification{IsValid: true}, nil
}

func (rehearsal) Settle(_ context.Context, _ json.RawMessage, t Terms) (Settlement, error) {
	return Settlement{Success: true, Network: t.Network, Extensions: map[string]any{"argus": map[string]any{"dryRun": true, "note": "no signature was checked and no money moved"}}}, nil
}

// remote is a facilitator behind HTTP.
type remote struct {
	base   *url.URL
	client *http.Client
	key    *apiKey
	now    func() time.Time
}

func newRemote(c Config) (*remote, error) {
	base, err := url.Parse(c.terms().facilitator)
	if err != nil {
		return nil, err
	}
	r := &remote{base: base, now: time.Now, client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if c.FacilitatorKey != "" {
		raw, err := localio.Read(c.FacilitatorKey, 8192)
		if err != nil {
			return nil, errors.New("the key of the facilitator is unreadable")
		}
		if r.key, err = parseAPIKey(raw); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *remote) Verify(ctx context.Context, p json.RawMessage, t Terms) (verification, error) {
	var v verification
	return v, r.post(ctx, 15*time.Second, "/verify", p, t, &v)
}

func (r *remote) Settle(ctx context.Context, p json.RawMessage, t Terms) (Settlement, error) {
	var s Settlement
	return s, r.post(ctx, 90*time.Second, "/settle", p, t, &s)
}

func (r *remote) post(ctx context.Context, limit time.Duration, path string, p json.RawMessage, t Terms, to any) error {
	body, err := json.Marshal(map[string]any{"x402Version": 2, "paymentPayload": p, "paymentRequirements": t})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	// The address comes from the operator's settings, which New has checked. No
	// part of a request to this gateway reaches it.
	at := *r.base
	at.Path += path
	request := (&http.Request{Method: http.MethodPost, URL: &at, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body))}).WithContext(ctx)
	if r.key != nil {
		token, err := r.key.token(http.MethodPost, request.URL, r.now())
		if err != nil {
			return err
		}
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := r.client.Do(request)
	if err != nil {
		return errors.New("the facilitator did not answer")
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	// A refusal comes with a status such as 400 or 402 and the same JSON.
	if err != nil || response.StatusCode >= 500 || response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden || !wire.Unique(raw, 8) || json.Unmarshal(raw, to) != nil {
		return fmt.Errorf("the facilitator answered with status %d", response.StatusCode)
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields["isValid"] == nil && fields["success"] == nil {
		return fmt.Errorf("the facilitator answered with status %d and no result", response.StatusCode)
	}
	return nil
}

// apiKey signs the short-lived tokens of the CDP facilitator.
type apiKey struct {
	id     string
	secret ed25519.PrivateKey
}

func parseAPIKey(raw []byte) (*apiKey, error) {
	var k struct {
		ID         string `json:"id"`
		PrivateKey string `json:"privateKey"`
	}
	if !wire.Unique(raw, 2) || json.Unmarshal(raw, &k) != nil || !wire.Text(k.ID, 200) {
		return nil, errors.New("the key of the facilitator needs an id and a privateKey")
	}
	secret, err := base64.StdEncoding.DecodeString(k.PrivateKey)
	if err != nil || len(secret) != ed25519.PrivateKeySize || !bytes.Equal(ed25519.NewKeyFromSeed(secret[:32]), secret) {
		return nil, errors.New("the privateKey of the facilitator is not an Ed25519 key in base64")
	}
	return &apiKey{k.ID, secret}, nil
}

func (k *apiKey) token(method string, u *url.URL, now time.Time) (string, error) {
	nonce := make([]byte, 16)
	_, _ = rand.Read(nonce)
	header, err := json.Marshal(map[string]string{"alg": "EdDSA", "typ": "JWT", "kid": k.id, "nonce": hex.EncodeToString(nonce)})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{"sub": k.id, "iss": "cdp", "aud": []string{"cdp_service"}, "nbf": now.Unix(), "iat": now.Unix(), "exp": now.Add(2 * time.Minute).Unix(), "uris": []string{method + " " + u.Host + u.Path}})
	if err != nil {
		return "", err
	}
	text := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	return text + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(k.secret, []byte(text))), nil
}

var (
	signaturePattern = regexp.MustCompile(`^0x([0-9a-fA-F]{2}){65,}$`)
	noncePattern     = regexp.MustCompile(`^0x[0-9a-fA-F]{64}$`)
	secondsPattern   = regexp.MustCompile(`^(0|[1-9][0-9]{0,14})$`)
)

func parsePayment(raw []byte) (payment, error) {
	var p payment
	if len(raw) > maxHeader || !wire.Unique(raw, 12) || json.Unmarshal(raw, &p) != nil || p.X402Version != 2 {
		return p, errors.New("the payment is not a payload of x402 version 2")
	}
	return p, nil
}

// check compares a payment with our terms. The facilitator judges the signature
// and the balance; what is wrong on its face need not reach it.
func (p payment) check(t Terms, now time.Time, need time.Duration) error {
	a, x := p.Payload.Authorization, p.Accepted
	after, _ := strconv.ParseInt(a.ValidAfter, 10, 64)
	before, _ := strconv.ParseInt(a.ValidBefore, 10, 64)
	switch {
	case x.Scheme != t.Scheme:
		return errors.New("invalid_scheme")
	case x.Network != t.Network:
		return errors.New("invalid_network")
	case x.Amount != t.Amount || !strings.EqualFold(x.Asset, t.Asset) || !strings.EqualFold(x.PayTo, t.PayTo):
		return errors.New("invalid_payment_requirements")
	case !signaturePattern.MatchString(p.Payload.Signature) || !addressPattern.MatchString(a.From) || !noncePattern.MatchString(a.Nonce) || !secondsPattern.MatchString(a.ValidAfter) || !secondsPattern.MatchString(a.ValidBefore):
		return errors.New("invalid_payload")
	case !strings.EqualFold(a.To, t.PayTo):
		return errors.New("invalid_exact_evm_payload_recipient_mismatch")
	case a.Value != t.Amount:
		return errors.New("invalid_exact_evm_payload_authorization_value_mismatch")
	case after > now.Unix():
		return errors.New("invalid_exact_evm_payload_authorization_valid_after")
	case before < now.Add(need).Unix():
		return errors.New("invalid_exact_evm_payload_authorization_valid_before")
	}
	return nil
}

// nonces keeps a payment from being used twice at the same time. The
// chain refuses a second settlement anyway; this saves the run before it.
type nonces struct {
	sync.Mutex
	until map[string]time.Time
}

func (n *nonces) take(p payment, now time.Time) bool {
	n.Lock()
	defer n.Unlock()
	for k, t := range n.until {
		if t.Before(now) {
			delete(n.until, k)
		}
	}
	k := p.key()
	if _, used := n.until[k]; used || len(n.until) >= 100000 {
		return false
	}
	before, _ := strconv.ParseInt(p.Payload.Authorization.ValidBefore, 10, 64)
	n.until[k] = time.Unix(before, 0)
	return true
}

func (n *nonces) release(p payment) {
	n.Lock()
	defer n.Unlock()
	delete(n.until, p.key())
}

func (p payment) key() string {
	a := p.Payload.Authorization
	return strings.ToLower(p.Accepted.Network + a.From + a.Nonce)
}
