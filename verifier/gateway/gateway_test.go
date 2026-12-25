//go:build linux

package gateway

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const (
	payee   = "0x1111111111111111111111111111111111111111"
	payer   = "0x2222222222222222222222222222222222222222"
	profile = "crypto-notes/000010/quick"
	claimed = `{"profile":"` + profile + `"}`
)

// pipes carries HTTP inside the test, which has to work without any network.
type pipes struct {
	conns chan net.Conn
	done  chan struct{}
}

func newPipes(t *testing.T) *pipes {
	p := &pipes{make(chan net.Conn), make(chan struct{})}
	t.Cleanup(func() { _ = p.Close() })
	return p
}

func (p *pipes) Accept() (net.Conn, error) {
	select {
	case c := <-p.conns:
		return c, nil
	case <-p.done:
		return nil, net.ErrClosed
	}
}

func (p *pipes) Close() error {
	defer func() { _ = recover() }() // the second close
	close(p.done)
	return nil
}

func (p *pipes) Addr() net.Addr { return &net.UnixAddr{Name: "test", Net: "unix"} }

func (p *pipes) RoundTrip(r *http.Request) (*http.Response, error) {
	t := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		a, b := net.Pipe()
		select {
		case p.conns <- b:
			return a, nil
		case <-p.done:
			return nil, net.ErrClosed
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}}
	return t.RoundTrip(r)
}

// facilitator is the test double of the remote service. It keeps what it got.
type facilitator struct {
	URL              string
	pipes            *pipes
	verify, settle   func() (int, string)
	verified, billed atomic.Int32
	last             struct {
		Version int             `json:"x402Version"`
		Payment json.RawMessage `json:"paymentPayload"`
		Terms   Terms           `json:"paymentRequirements"`
	}
	authorization string
}

func newFacilitator(t *testing.T) *facilitator {
	f := &facilitator{URL: "http://localhost", pipes: newPipes(t)}
	f.verify = func() (int, string) { return 200, `{"isValid":true,"payer":"` + payer + `"}` }
	f.settle = func() (int, string) {
		return 200, `{"success":true,"payer":"` + payer + `","transaction":"0xabc","network":"eip155:84532"}`
	}
	server := &http.Server{ReadHeaderTimeout: time.Minute, ErrorLog: log.New(io.Discard, "", 0), Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&f.last); err != nil {
			t.Error(err)
		}
		f.authorization = r.Header.Get("Authorization")
		say := f.verify
		switch strings.TrimPrefix(r.URL.Path, "/platform/v2/x402") {
		case "/verify":
			f.verified.Add(1)
		case "/settle":
			f.billed.Add(1)
			say = f.settle
		default:
			t.Errorf("unknown path %s", r.URL.Path)
		}
		status, body := say()
		if status == 0 { // the connection breaks
			panic(http.ErrAbortHandler)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})}
	go func() { _ = server.Serve(f.pipes) }()
	return f
}

type desk struct {
	*Service
	facilitator *facilitator
	handler     http.Handler
	runs        atomic.Int32
	log         *bytes.Buffer
}

func settings(t *testing.T, mode, facilitator string) Config {
	t.Helper()
	base := filepath.Clean(t.TempDir())
	if _, err := seal.GenerateKey(filepath.Join(base, "key"), filepath.Join(base, "key.pub")); err != nil {
		t.Fatal(err)
	}
	return Config{Listen: "127.0.0.1:0", PublicURL: "https://verify.example", Name: "Argus test", Description: "A test", Mode: mode, PayTo: payee, Facilitator: facilitator,
		Prices: map[string]string{RepoClaim: "50000", PoC: "250000"}, Key: filepath.Join(base, "key"), Repository: base, Root: "/", Scratch: base, Live: []string{profile}, AcceptPoC: true, MaxSeconds: 60, PerMinute: 1000}
}

// open makes a gateway whose runs end at once with the given verdict.
func open(t *testing.T, mode string, verdict gap.Verdict, change func(*Config)) *desk {
	t.Helper()
	d := &desk{facilitator: newFacilitator(t), log: &bytes.Buffer{}}
	c := settings(t, mode, d.facilitator.URL)
	if change != nil {
		change(&c)
	}
	var err error
	if d.Service, err = New(c, d.log); err != nil {
		t.Fatal(err)
	}
	if r, ok := d.pay.(*remote); ok {
		r.client.Transport = d.facilitator.pipes
	}
	d.run = func(_ context.Context, j job, c runner.Config) (runner.Outcome, error) {
		d.runs.Add(1)
		if err := os.Mkdir(c.Output, 0700); err != nil {
			return runner.Outcome{}, err
		}
		if err := os.WriteFile(filepath.Join(c.Output, "evidence.txt"), []byte("x"), 0600); err != nil {
			return runner.Outcome{}, err
		}
		e, err := seal.Directory(c.Output, c.Key, seal.Statement{Verdict: string(verdict), Tool: "test/1", Subject: seal.Subject{Profile: "test/x", RunID: c.RunID, Repository: "r", Commit: strings.Repeat("a", 40)}})
		return runner.Outcome{Seal: e, Assessment: runner.Assessment{Profile: j.profile, RunID: c.RunID, Result: gap.Result{Verdict: verdict}}}, err
	}
	d.handler = d.Handler()
	return d
}

// pay makes a payment that fits the terms. No test double looks at signatures.
func pay(t *testing.T, terms Terms, nonce byte, change func(map[string]any)) string {
	t.Helper()
	p := map[string]any{"x402Version": 2, "accepted": terms, "payload": map[string]any{"signature": "0x" + strings.Repeat("ab", 65), "authorization": map[string]any{"from": payer, "to": payee, "value": terms.Amount,
		"validAfter": "0", "validBefore": "99999999999", "nonce": "0x" + strings.Repeat("0", 62) + string("0123456789"[nonce/10]) + string("0123456789"[nonce%10])}}}
	if change != nil {
		change(p)
	}
	return header64(p)
}

func (d *desk) terms(operation string) Terms { return d.price(operation, "", "", nil).Accepts[0] }

func (d *desk) post(path, body, paid string, header ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if paid != "" {
		r.Header.Set("PAYMENT-SIGNATURE", paid)
	}
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	d.handler.ServeHTTP(w, r)
	return w
}

func decode64[T any](t *testing.T, text string) T {
	t.Helper()
	var v T
	raw, err := base64.StdEncoding.DecodeString(text)
	if err != nil || json.Unmarshal(raw, &v) != nil {
		t.Fatalf("%q is not JSON in base64", text)
	}
	return v
}

func TestChallenge(t *testing.T) {
	for mode, want := range map[string]Terms{
		Testnet: {Network: "eip155:84532", Asset: "0x036CbD53842c5426634e7929541eC2318f3dCF7e", Extra: map[string]string{"name": "USDC", "version": "2"}},
		Mainnet: {Network: "eip155:8453", Asset: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", Extra: map[string]string{"name": "USD Coin", "version": "2"}},
	} {
		d := open(t, mode, gap.Verified, nil)
		for _, x := range [][2]string{{RepoClaim, claimed}, {RepoClaim, ""}, {PoC, ""}, {PoC, "{}"}} {
			operation, body := x[0], x[1]
			w := d.post("/v1/verify/"+operation, body, "")
			header := w.Header().Get("PAYMENT-REQUIRED")
			if w.Code != http.StatusPaymentRequired || header == "" || len(header) > maxHeader {
				t.Fatalf("%s: %d with %d bytes", operation, w.Code, len(header))
			}
			got := decode64[Required](t, header)
			terms := got.Accepts[0]
			if got.X402Version != 2 || got.Resource.URL != "https://verify.example/v1/verify/"+operation || len(got.Accepts) != 1 || terms.Scheme != "exact" || terms.PayTo != payee || terms.Network != want.Network || terms.Asset != want.Asset || !maps.Equal(terms.Extra, want.Extra) || terms.Amount != d.config.Prices[operation] || terms.MaxTimeoutSeconds != 180 {
				t.Errorf("%+v", got)
			}
			var same Required
			if json.Unmarshal(w.Body.Bytes(), &same) != nil || same.Accepts[0].Amount != terms.Amount || got.Extensions["bazaar"] == nil {
				t.Error("body and header differ, or the discovery data is missing")
			}
			if (body != claimed) != strings.Contains(got.Error, "cannot run yet") {
				t.Errorf("%q for %q", got.Error, body)
			}
		}
		if d.runs.Load()+d.facilitator.verified.Load()+d.facilitator.billed.Load() != 0 {
			t.Error("a challenge started something")
		}
	}
}

func TestPaymentsThatDoNotFit(t *testing.T) {
	d := open(t, Testnet, gap.Verified, nil)
	authorization := func(p map[string]any) map[string]any {
		return p["payload"].(map[string]any)["authorization"].(map[string]any)
	}
	accepted := func(p map[string]any, change func(*Terms)) {
		x := p["accepted"].(Terms)
		change(&x)
		p["accepted"] = x
	}
	for name, x := range map[string]struct {
		change func(map[string]any)
		reason string
	}{
		"less money":        {func(p map[string]any) { authorization(p)["value"] = "1" }, "value_mismatch"},
		"more money":        {func(p map[string]any) { authorization(p)["value"] = "50001" }, "value_mismatch"},
		"another price":     {func(p map[string]any) { accepted(p, func(x *Terms) { x.Amount = "1" }) }, "invalid_payment_requirements"},
		"another token":     {func(p map[string]any) { accepted(p, func(x *Terms) { x.Asset = payer }) }, "invalid_payment_requirements"},
		"another network":   {func(p map[string]any) { accepted(p, func(x *Terms) { x.Network = "eip155:8453" }) }, "invalid_network"},
		"another scheme":    {func(p map[string]any) { accepted(p, func(x *Terms) { x.Scheme = "upto" }) }, "invalid_scheme"},
		"another recipient": {func(p map[string]any) { authorization(p)["to"] = payer }, "recipient_mismatch"},
		"not valid yet":     {func(p map[string]any) { authorization(p)["validAfter"] = "99999999998" }, "valid_after"},
		"valid no more":     {func(p map[string]any) { authorization(p)["validBefore"] = "1" }, "valid_before"},
		"ends in the run": {func(p map[string]any) {
			authorization(p)["validBefore"] = strconv.FormatInt(time.Now().Add(90*time.Second).Unix(), 10)
		}, "valid_before"},
		"no signature":  {func(p map[string]any) { p["payload"].(map[string]any)["signature"] = "0x" }, "invalid_payload"},
		"a short nonce": {func(p map[string]any) { authorization(p)["nonce"] = "0x01" }, "invalid_payload"},
	} {
		w := d.post("/v1/verify/repo-claim", claimed, pay(t, d.terms(RepoClaim), 1, x.change))
		if w.Code != http.StatusPaymentRequired || !strings.Contains(decode64[Required](t, w.Header().Get("PAYMENT-REQUIRED")).Error, x.reason) {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	for name, header := range map[string]string{"no base64": "%", "no JSON": "AAAA", "version 1": base64.StdEncoding.EncodeToString([]byte(`{"x402Version":1}`)), "too long": strings.Repeat("A", maxHeader+2)} {
		if w := d.post("/v1/verify/repo-claim", claimed, header); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	if d.runs.Load()+d.facilitator.verified.Load()+d.facilitator.billed.Load() != 0 {
		t.Error("a payment that does not fit started something")
	}
}

func TestSettlement(t *testing.T) {
	refused := func(status int, body string) func(*facilitator) {
		return func(f *facilitator) { f.verify = func() (int, string) { return status, body } }
	}
	settles := func(status int, body string) func(*facilitator) {
		return func(f *facilitator) { f.settle = func() (int, string) { return status, body } }
	}
	for name, x := range map[string]struct {
		verdict      gap.Verdict
		set          func(*facilitator)
		status       int
		payment      string // of the result
		runs, billed int32
	}{
		"a pass is paid":              {gap.Verified, nil, 200, "settled", 1, 1},
		"exemptions are paid":         {gap.WithExemptions, nil, 200, "settled", 1, 1},
		"a failure is paid":           {gap.Failed, nil, 200, "settled", 1, 1},
		"an overclaim is paid":        {gap.Overclaimed, nil, 200, "settled", 1, 1},
		"no verdict, no money":        {gap.Incomplete, nil, 200, "not-charged", 1, 0},
		"no toolchain, no money":      {gap.EnvironmentMissing, nil, 200, "not-charged", 1, 0},
		"an invalid payment":          {gap.Verified, refused(400, `{"isValid":false,"invalidReason":"insufficient_funds"}`), 402, "", 0, 0},
		"no facilitator":              {gap.Verified, refused(0, ""), 502, "", 0, 0},
		"a facilitator in trouble":    {gap.Verified, refused(500, `{"isValid":true}`), 502, "", 0, 0},
		"a facilitator without sense": {gap.Verified, refused(200, `{}`), 502, "", 0, 0},
		"the key is refused":          {gap.Verified, refused(401, `{"isValid":true}`), 502, "", 0, 0},
		"settlement fails":            {gap.Verified, settles(200, `{"success":false,"errorReason":"invalid_transaction_state","transaction":"","network":"eip155:84532"}`), 402, "", 1, 1},
		"settlement is pending":       {gap.Verified, settles(200, `{"success":false,"errorReason":"settlement_pending","transaction":"0xdef","network":"eip155:84532"}`), 200, "pending", 1, 1},
		"settlement is unknown":       {gap.Verified, settles(0, ""), 200, "pending", 1, 1},
	} {
		t.Run(name, func(t *testing.T) {
			d := open(t, Testnet, x.verdict, nil)
			if x.set != nil {
				x.set(d.facilitator)
			}
			paid := pay(t, d.terms(RepoClaim), 1, nil)
			w := d.post("/v1/verify/repo-claim", claimed, paid)
			var got Result
			_ = json.Unmarshal(w.Body.Bytes(), &got)
			if w.Code != x.status || got.Payment != x.payment || d.runs.Load() != x.runs || d.facilitator.billed.Load() != x.billed || (len(got.Bundle) > 0) != (x.status == 200) {
				t.Fatalf("%d %q, %d runs, %d settlements: %.200s", w.Code, got.Payment, d.runs.Load(), d.facilitator.billed.Load(), w.Body)
			}
			response := w.Header().Get("PAYMENT-RESPONSE")
			if (response != "") != (x.billed > 0) {
				t.Fatalf("%d settlements and the header %q", x.billed, response)
			}
			if x.billed > 0 {
				if s := decode64[Settlement](t, response); s.Success != (x.payment == "settled") || s.Network != "eip155:84532" {
					t.Errorf("%+v", s)
				}
				if d.facilitator.last.Version != 2 || d.facilitator.last.Terms.Amount != "50000" || !strings.Contains(string(d.facilitator.last.Payment), payer) {
					t.Errorf("the facilitator got %+v", d.facilitator.last)
				}
			}
			// A payment that was or may be settled buys nothing more. One that was
			// not is still good.
			again := d.post("/v1/verify/repo-claim", claimed, paid)
			if used := strings.Contains(again.Body.String(), "used already"); used != (x.billed > 0) || d.facilitator.billed.Load() != x.billed {
				t.Errorf("the second use: %d %.200s", again.Code, again.Body)
			}
			if left, _ := filepath.Glob(filepath.Join(d.config.Scratch, "argus-gateway-*")); len(left) != 0 {
				t.Errorf("folders are left: %q", left)
			}
		})
	}
}

func TestDryRunMovesNoMoney(t *testing.T) {
	d := open(t, DryRun, gap.Verified, nil)
	if w := d.post("/v1/verify/repo-claim", claimed, ""); w.Code != http.StatusPaymentRequired {
		t.Fatal(w.Code)
	}
	w := d.post("/v1/verify/repo-claim", claimed, pay(t, d.terms(RepoClaim), 1, nil))
	var got Result
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != 200 || got.Payment != DryRun {
		t.Fatalf("%d %.200s", w.Code, w.Body)
	}
	s := decode64[Settlement](t, w.Header().Get("PAYMENT-RESPONSE"))
	if note, _ := json.Marshal(s.Extensions); s.Transaction != "" || !strings.Contains(string(note), `"dryRun":true`) {
		t.Errorf("a dry run looks like a payment: %+v", s)
	}
	if d.facilitator.verified.Load()+d.facilitator.billed.Load() != 0 {
		t.Error("a dry run reached the facilitator")
	}
}

func TestFreeGatewayAsksForNothing(t *testing.T) {
	d := open(t, Free, gap.Verified, func(c *Config) { c.PayTo, c.Prices = "", nil })
	w := d.post("/v1/verify/repo-claim", claimed, "")
	var got Result
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || w.Code != 200 || got.Payment != Free || w.Header().Get("PAYMENT-RESPONSE") != "" {
		t.Fatalf("%d %.200s", w.Code, w.Body)
	}
	if w := d.post("/v1/verify/repo-claim", "{", ""); w.Code != http.StatusBadRequest {
		t.Error(w.Code)
	}
}

func TestOneRunAtATime(t *testing.T) {
	d := open(t, Testnet, gap.Verified, nil)
	started, finish, run := make(chan bool), make(chan bool), d.run
	d.run = func(ctx context.Context, j job, c runner.Config) (runner.Outcome, error) {
		started <- true
		<-finish
		return run(ctx, j, c)
	}
	first := make(chan int)
	go func() { first <- d.post("/v1/verify/repo-claim", claimed, pay(t, d.terms(RepoClaim), 1, nil)).Code }()
	<-started
	second := pay(t, d.terms(RepoClaim), 2, nil)
	if w := d.post("/v1/verify/repo-claim", claimed, second); w.Code != http.StatusServiceUnavailable || w.Header().Get("Retry-After") == "" {
		t.Errorf("a second run: %d", w.Code)
	}
	finish <- true
	if code := <-first; code != 200 {
		t.Fatal(code)
	}
	go func() { <-started; finish <- true }()
	if w := d.post("/v1/verify/repo-claim", claimed, second); w.Code != 200 {
		t.Errorf("the payment that waited: %d %s", w.Code, w.Body)
	}
}

// A caller who leaves after the run is still charged once, and one whose run
// broke is not.
func TestCallerLeaves(t *testing.T) {
	d := open(t, Testnet, gap.Verified, nil)
	run := d.run
	ctx, cancel := context.WithCancel(context.Background())
	d.run = func(c context.Context, j job, x runner.Config) (runner.Outcome, error) {
		defer cancel()
		return run(c, j, x)
	}
	j, _ := d.parse(RepoClaim, []byte(claimed))
	raw, _ := base64.StdEncoding.DecodeString(pay(t, d.terms(RepoClaim), 1, nil))
	if r, s, _, _ := d.sell(ctx, j, raw, d.price(RepoClaim, "", "", nil)); r == nil || r.Payment != "settled" || s == nil || d.facilitator.billed.Load() != 1 {
		t.Fatalf("%+v %+v", r, s)
	}
	d.run = func(context.Context, job, runner.Config) (runner.Outcome, error) {
		return runner.Outcome{}, errors.New("broken")
	}
	w := d.post("/v1/verify/repo-claim", claimed, pay(t, d.terms(RepoClaim), 2, nil))
	if w.Code != http.StatusInternalServerError || d.facilitator.billed.Load() != 1 || strings.Contains(w.Body.String(), "broken") {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}

func TestRequests(t *testing.T) {
	d := open(t, Free, gap.Verified, func(c *Config) { c.AcceptPoC, c.PerMinute, c.Origins = false, 60, []string{"https://good.example"} })
	for name, x := range map[string]struct {
		path, body, origin string
		status             int
	}{
		"an unknown profile":     {"/v1/verify/repo-claim", `{"profile":"x"}`, "", 404},
		"a profile not live":     {"/v1/verify/repo-claim", `{"profile":"crypto-notes/000001/quick"}`, "", 409},
		"a command":              {"/v1/verify/repo-claim", `{"profile":"` + profile + `","command":"id"}`, "", 400},
		"a repeated field":       {"/v1/verify/repo-claim", `{"profile":"x","profile":"` + profile + `"}`, "", 400},
		"programs of others":     {"/v1/verify/poc", `{}`, "", 403},
		"an unknown operation":   {"/v1/verify/all", `{}`, "", 404},
		"a web page":             {"/v1/verify/repo-claim", claimed, "https://evil.example", 403},
		"a sandboxed web page":   {"/v1/verify/repo-claim", claimed, "null", 403},
		"a web page that may":    {"/v1/verify/repo-claim", claimed, "https://good.example", 200},
		"a request over its cap": {"/v1/verify/repo-claim", strings.Repeat(" ", maxBody+1), "", 413},
		"a web page at MCP":      {"/mcp", `{}`, "https://evil.example", 403},
	} {
		w := d.post(x.path, x.body, "", "Origin", x.origin)
		if w.Code != x.status || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: %d %.200s", name, w.Code, w.Body)
		}
		if (w.Header().Get("Access-Control-Allow-Origin") != "") != (x.origin == "https://good.example") {
			t.Errorf("%s: wrong CORS headers", name)
		}
	}
	refused := 0
	for range 70 {
		if w := d.post("/v1/verify/all", "", ""); w.Code == http.StatusTooManyRequests && w.Header().Get("Retry-After") != "" {
			refused++
		}
	}
	if refused < 15 {
		t.Errorf("only %d of 70 requests were refused", refused)
	}
	d.config.BehindProxy = true
	if w := d.post("/v1/verify/all", "", "", "X-Forwarded-For", "192.0.2.1, 198.51.100.7"); w.Code != http.StatusNotFound {
		t.Errorf("another client is held back: %d", w.Code)
	}
}

func TestPublicPages(t *testing.T) {
	d := open(t, Testnet, gap.Verified, func(c *Config) {
		c.Ledger, c.AgentID, c.AgentRegistry = c.Scratch, 7, "eip155:84532:0x8004A818BFB912233c491871b3d84c89A494BD9e"
	})
	if err := os.WriteFile(filepath.Join(d.config.Ledger, "ledger.json"), []byte(`{"commit":"c","signer":"s","entries":[{"profile":"a/b","verdict":"FAILED","sealed_at":"t"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"/": `"key_id":"` + seal.KeyID(d.key.Public().(ed25519.PublicKey)), "/healthz": "ok", "/v1/catalog": `"live":true`, "/v1/ledger": `"FAILED"`,
		"/.well-known/agent-registration.json": `"agentRegistry":"eip155:84532:0x8004A818BFB912233c491871b3d84c89A494BD9e"`,
	} {
		w := httptest.NewRecorder()
		d.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) || strings.Contains(w.Body.String(), d.config.Scratch) {
			t.Errorf("%s: %d %.300s", path, w.Code, w.Body)
		}
	}
	for _, path := range []string{"/v1/verify/poc", "/mcp", "/x"} {
		w := httptest.NewRecorder()
		d.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusMethodNotAllowed && w.Code != http.StatusNotFound {
			t.Errorf("GET %s: %d", path, w.Code)
		}
	}
}

func TestTokenOfTheFacilitatorKey(t *testing.T) {
	public, secret, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	d := open(t, Testnet, gap.Verified, func(c *Config) {
		c.FacilitatorKey = filepath.Join(c.Scratch, "cdp.json")
		raw, _ := json.Marshal(map[string]string{"id": "key-1", "privateKey": base64.StdEncoding.EncodeToString(secret)})
		if err := os.WriteFile(c.FacilitatorKey, raw, 0600); err != nil {
			t.Fatal(err)
		}
	})
	if w := d.post("/v1/verify/repo-claim", claimed, pay(t, d.terms(RepoClaim), 1, nil)); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	token, _ := strings.CutPrefix(d.facilitator.authorization, "Bearer ")
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("%q", token)
	}
	signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
	if !ed25519.Verify(public, []byte(parts[0]+"."+parts[1]), signature) {
		t.Error("the token's signature is wrong")
	}
	raw, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var claims struct {
		Sub, Iss string
		Aud      []string
		URIs     []string
		Nbf, Exp int64
	}
	if json.Unmarshal(raw, &claims) != nil || claims.Sub != "key-1" || claims.Iss != "cdp" || claims.Exp-claims.Nbf != 120 || !slices.Equal(claims.URIs, []string{"POST " + strings.TrimPrefix(d.facilitator.URL, "http://") + "/settle"}) {
		t.Errorf("%s", raw)
	}
	if strings.Contains(d.log.String(), token) || strings.Contains(d.log.String(), payer) {
		t.Error("the log holds a token or a payer")
	}
	for _, bad := range []string{"{}", `{"id":"a","privateKey":"AAAA"}`, `{"id":"a","privateKey":"` + base64.StdEncoding.EncodeToString(make([]byte, 64)) + `"}`} {
		if _, err := parseAPIKey([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

// The settings for real money name what is missing or wrong.
func TestSettingsForMoney(t *testing.T) {
	const address = "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"
	for want, change := range map[string]func(*Config){
		"":                       func(*Config) {},
		"address of nobody":      func(c *Config) { c.PayTo = nobody },
		"typing error: copy":     func(c *Config) { c.PayTo = strings.Replace(address, "Aed", "Ade", 1) },
		"write it as " + address: func(c *Config) { c.PayTo = strings.ToLower(address) },
		"facilitator_key":        func(c *Config) { c.FacilitatorKey = "" },
	} {
		for mode, facilitator := range map[string]string{Mainnet: "", Testnet: networks[Mainnet].facilitator} {
			c := settings(t, mode, facilitator)
			c.PayTo, c.FacilitatorKey = address, "cdp.json"
			change(&c)
			if err := c.check(); want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
				t.Errorf("%s, %q: %v", mode, want, err)
			}
		}
	}
}

func TestSettingsThatAreRefused(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"no port":                    func(c *Config) { c.Listen = "127.0.0.1" },
		"an unknown mode":            func(c *Config) { c.Mode = "live" },
		"free for the whole network": func(c *Config) { c.Mode, c.Listen = Free, "0.0.0.0:80" },
		"free on every address":      func(c *Config) { c.Mode, c.Listen = Free, ":80" },
		"no recipient":               func(c *Config) { c.PayTo = "" },
		"the zero address":           func(c *Config) { c.Mode, c.PayTo = Mainnet, "0x"+strings.Repeat("0", 40) },
		"the address of the sample":  func(c *Config) { c.PayTo = nobody },
		"a price in dollars":         func(c *Config) { c.Prices = map[string]string{RepoClaim: "0.05", PoC: "1"} },
		"no price":                   func(c *Config) { c.Prices = map[string]string{PoC: "1"} },
		"a facilitator without TLS":  func(c *Config) { c.Facilitator = "http://example.org" },
		"a facilitator with a query": func(c *Config) { c.Facilitator = "https://example.org/?a=b" },
		"a public URL without TLS":   func(c *Config) { c.PublicURL = "http://example.org" },
		"an unknown profile":         func(c *Config) { c.Live = []string{"x/y"} },
		"no repository":              func(c *Config) { c.Repository = "" },
		"no key":                     func(c *Config) { c.Key = "" },
		"a relative folder":          func(c *Config) { c.Tools = "tools" },
		"a folder that is not there": func(c *Config) { c.Scratch = "/nonexistent" },
		"a run of a day":             func(c *Config) { c.MaxSeconds = 86400 },
		"no limit of requests":       func(c *Config) { c.PerMinute = 0 },
		"half an agent":              func(c *Config) { c.AgentID = 7 },
		"a name beyond the header":   func(c *Config) { c.Name = strings.Repeat("a", 33) },
	} {
		c := settings(t, Testnet, "https://facilitator.example")
		change(&c)
		if _, err := New(c, io.Discard); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	raw, err := json.Marshal(settings(t, Testnet, ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeConfig(raw); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"", "{}", strings.Replace(string(raw), `"listen"`, `"command":"id","listen"`, 1), string(raw) + "{}"} {
		if _, err := DecodeConfig([]byte(bad)); err == nil {
			t.Errorf("accepted %.60s", bad)
		}
	}
}
