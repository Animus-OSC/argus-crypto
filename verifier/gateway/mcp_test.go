//go:build linux

package gateway

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
)

type toolResult struct {
	Type    string `json:"resultType"`
	IsError bool   `json:"isError"`
	Content []struct {
		Type, Text string
		Resource   struct{ URI, MimeType, Blob string }
	} `json:"content"`
	Structured json.RawMessage            `json:"structuredContent"`
	Meta       map[string]json.RawMessage `json:"_meta"`
}

type rpcReply struct {
	ID     any             `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code int             `json:"code"`
		Data json.RawMessage `json:"data"`
	} `json:"error"`
}

// ask sends a request of the current protocol with all that it demands.
func (d *desk) ask(t *testing.T, method, name string, params object, header ...string) (int, rpcReply) {
	t.Helper()
	if params == nil {
		params = object{}
	}
	if params["_meta"] == nil {
		params["_meta"] = object{}
	}
	params["_meta"].(object)[metaVersion], params["_meta"].(object)[metaClient] = modern, object{}
	raw, err := json.Marshal(object{"jsonrpc": "2.0", "id": 5, "method": method, "params": params})
	if err != nil {
		t.Fatal(err)
	}
	w := d.post("/mcp", string(raw), "", append([]string{"MCP-Protocol-Version", modern, "Mcp-Method", method, "Mcp-Name", name}, header...)...)
	var r rpcReply
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	return w.Code, r
}

func TestCurrentProtocol(t *testing.T) {
	d := open(t, Testnet, gap.Verified, nil)
	code, r := d.ask(t, "server/discover", "", nil)
	var found struct {
		Type     string   `json:"resultType"`
		Versions []string `json:"supportedVersions"`
		TTL      int      `json:"ttlMs"`
		Scope    string   `json:"cacheScope"`
	}
	if json.Unmarshal(r.Result, &found) != nil || code != 200 || found.Type != "complete" || found.Versions[0] != modern || found.TTL == 0 || found.Scope != "public" || r.ID != 5.0 {
		t.Fatalf("%d %s", code, r.Result)
	}
	_, first := d.ask(t, "tools/list", "", nil)
	if _, second := d.ask(t, "tools/list", "", nil); !bytes.Equal(first.Result, second.Result) || !strings.Contains(string(first.Result), `"verify_poc"`) {
		t.Error("the list of tools is not always the same")
	}
	for name, x := range map[string]struct {
		header []string
		method string
		status int
		code   int
	}{
		"no version":        {[]string{"MCP-Protocol-Version", ""}, "tools/list", 400, headerMismatch},
		"an unknown one":    {[]string{"MCP-Protocol-Version", "2030-01-01"}, "tools/list", 400, unsupported},
		"another version":   {[]string{"MCP-Protocol-Version", "2025-11-25"}, "tools/list", 400, unsupported},
		"no method":         {[]string{"Mcp-Method", ""}, "tools/list", 400, headerMismatch},
		"another method":    {[]string{"Mcp-Method", "tools/list"}, "tools/call", 400, headerMismatch},
		"another tool":      {[]string{"Mcp-Name", "read_ledger"}, "tools/call", 400, headerMismatch},
		"an unknown method": {nil, "prompts/list", 404, unknownMethod},
		"an unknown tool":   {nil, "tools/call", 400, invalidParams},
	} {
		if code, r := d.ask(t, x.method, "none", object{"name": "none"}, x.header...); code != x.status || r.Error == nil || r.Error.Code != x.code {
			t.Errorf("%s: %d %+v", name, code, r.Error)
		} else if x.code == unsupported && !strings.Contains(string(r.Error.Data), `"requested"`) {
			t.Errorf("%s: %s", name, r.Error.Data)
		}
	}
	if w := d.post("/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`, "", "MCP-Protocol-Version", modern, "Mcp-Method", "tools/list"); w.Code != 400 || !strings.Contains(w.Body.String(), "-32602") {
		t.Errorf("without _meta: %d %s", w.Code, w.Body)
	}
}

func TestOlderProtocols(t *testing.T) {
	d := open(t, Free, gap.Verified, nil)
	for version, want := range map[string]string{"2025-11-25": "2025-11-25", "2025-06-18": "2025-06-18", "2024-11-05": "2025-11-25"} {
		w := d.post("/mcp", `{"jsonrpc":"2.0","id":"a","method":"initialize","params":{"protocolVersion":"`+version+`","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`, "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"protocolVersion":"`+want+`"`) || !strings.Contains(w.Body.String(), `"id":"a"`) || strings.Contains(w.Body.String(), "resultType") {
			t.Errorf("%s: %d %s", version, w.Code, w.Body)
		}
	}
	for body, status := range map[string]int{
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`:                                                                         202,
		`{"jsonrpc":"2.0","id":1,"method":"ping"}`:                                                                                       200,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`:                                                                                 200,
		`{"jsonrpc":"2.0","id":1,"method":"resources/list"}`:                                                                             200, // an error in the body
		`[{"jsonrpc":"2.0","id":1,"method":"ping"}]`:                                                                                     400,
		`{"jsonrpc":"1.0","id":1,"method":"ping"}`:                                                                                       400,
		`{"jsonrpc":"2.0","id":{},"method":"ping"}`:                                                                                      400,
		`{"jsonrpc":"2.0","id":1,"method":"ping","method":"tools/list"}`:                                                                 400,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"verify"}}`:                                                      400,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":["list_profiles"]}`:                                                      400,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"verify_repo_claim","arguments":{"profile":"` + profile + `"}}}`: 200,
		``: 400,
	} {
		if w := d.post("/mcp", body, "", "MCP-Protocol-Version", "2025-11-25"); w.Code != status {
			t.Errorf("%s: %d %s", body, w.Code, w.Body)
		}
	}
}

func (d *desk) tool(t *testing.T, name string, arguments, meta object) toolResult {
	t.Helper()
	params := object{"name": name, "arguments": arguments}
	if meta != nil {
		params["_meta"] = meta
	}
	code, r := d.ask(t, "tools/call", name, params)
	var out toolResult
	if code != 200 || r.Error != nil || json.Unmarshal(r.Result, &out) != nil || out.Type != "complete" {
		t.Fatalf("%s: %d %+v", name, code, r.Error)
	}
	return out
}

func TestPaidTool(t *testing.T) {
	d := open(t, Testnet, gap.WithExemptions, func(c *Config) { c.Facilitator += "/platform/v2/x402/" })
	arguments := object{"profile": profile}
	r := d.tool(t, "verify_repo_claim", arguments, nil)
	var demand Required
	if json.Unmarshal(r.Structured, &demand) != nil || !r.IsError || demand.X402Version != 2 || demand.Resource.URL != "https://verify.example/mcp" || demand.Accepts[0].Amount != "50000" || r.Content[0].Text != string(r.Structured) {
		t.Fatalf("%+v", r)
	}
	if d.runs.Load() != 0 {
		t.Fatal("it ran without a payment")
	}
	payment := decode64[json.RawMessage](t, pay(t, demand.Accepts[0], 1, nil))
	r = d.tool(t, "verify_repo_claim", arguments, object{metaPayment: payment})
	var s Settlement
	if json.Unmarshal(r.Meta[metaSettled], &s) != nil || !s.Success || r.IsError || d.runs.Load() != 1 || d.facilitator.billed.Load() != 1 {
		t.Fatalf("%+v", r)
	}
	if strings.Contains(string(r.Structured), `"bundle"`) || len(r.Content) != 2 || !strings.HasPrefix(r.Content[0].Text, "VERIFIED_WITH_EXEMPTIONS") || r.Content[1].Resource.Blob == "" {
		t.Errorf("%s", r.Structured)
	}
	if r = d.tool(t, "verify_repo_claim", arguments, object{metaPayment: payment}); !r.IsError || !strings.Contains(string(r.Structured), "used already") {
		t.Errorf("the same payment again: %s", r.Structured)
	}
	if r = d.tool(t, "verify_repo_claim", object{"profile": "crypto-notes/000001/quick"}, nil); !r.IsError || !strings.Contains(string(r.Structured), "not_live") {
		t.Errorf("a profile that is not live: %s", r.Structured)
	}
}

func TestFreeTools(t *testing.T) {
	d := open(t, Testnet, gap.Verified, func(c *Config) { c.Ledger = c.Scratch })
	if r := d.tool(t, "list_profiles", object{}, nil); r.IsError || !strings.Contains(string(r.Structured), profile) {
		t.Errorf("%s", r.Structured)
	}
	if r := d.tool(t, "read_ledger", object{}, nil); !r.IsError {
		t.Error("a ledger that does not exist")
	}
	if err := os.WriteFile(filepath.Join(d.config.Ledger, "ledger.json"), []byte(`{"commit":"c","signer":"s","entries":[{"profile":"a/b","verdict":"FAILED","sealed_at":"t","reasons":["r"]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	for name, x := range map[string]struct {
		profile, want string
		bad           bool
	}{"all": {"", `"entries":[{"profile":"a/b","verdict":"FAILED","sealed_at":"t"}]`, false}, "one": {"a/b", `"reasons":["r"]`, false}, "none": {"c/d", "no such entry", true}} {
		if r := d.tool(t, "read_ledger", object{"profile": x.profile}, nil); r.IsError != x.bad || !strings.Contains(string(r.Structured), x.want) {
			t.Errorf("%s: %s", name, r.Structured)
		}
	}
}

func unpack(t *testing.T, bundle []byte) string {
	t.Helper()
	dir := t.TempDir()
	z, err := gzip.NewReader(bytes.NewReader(bundle))
	if err != nil {
		t.Fatal(err)
	}
	for r := tar.NewReader(z); ; {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return dir
		}
		if err != nil || filepath.Base(h.Name) != h.Name {
			t.Fatal(h, err)
		}
		raw, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, h.Name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// The whole way, with a real sandbox: a challenge, a payment that the test
// facilitator settles, a run, and a bundle that verifies without the gateway.
// Only the Go toolchain is a stand-in, which prints what a file says.
// A gateway without a working sandbox says so at its start. One that is told to
// stop still delivers the run in progress, for which somebody may have paid.
func TestServe(t *testing.T) {
	broken := open(t, Free, gap.Verified, func(c *Config) { c.Root = c.Scratch })
	if err := broken.Serve(t.Context()); err == nil || strings.Contains(broken.log.String(), "listening") {
		t.Errorf("it serves without a sandbox: %v", err)
	}
	if err := sandbox.Works(t.Context(), "/"); err != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	d, wire := open(t, Free, gap.Verified, nil), newPipes(t)
	fast, begun, release := d.run, make(chan struct{}), make(chan struct{})
	d.run = func(ctx context.Context, j job, c runner.Config) (runner.Outcome, error) {
		close(begun)
		<-release
		return fast(ctx, j, c)
	}
	ctx, stop := context.WithCancel(t.Context())
	ended, answered := make(chan error, 1), make(chan int, 1)
	go func() { ended <- d.serve(ctx, wire) }()
	go func() {
		r, err := (&http.Client{Transport: wire}).Post("http://localhost/v1/verify/repo-claim", "application/json", strings.NewReader(`{"profile":"`+profile+`"}`))
		if err != nil {
			t.Error(err)
			answered <- 0
			return
		}
		_ = r.Body.Close()
		answered <- r.StatusCode
	}()
	select {
	case <-begun:
	case <-time.After(10 * time.Second):
		t.Fatal("no run started")
	}
	stop()
	select {
	case err := <-ended:
		t.Fatalf("it stopped during a run: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if code := <-answered; code != http.StatusOK {
		t.Errorf("the run in progress got %d", code)
	}
	if err := <-ended; err != nil {
		t.Error(err)
	}
}

func TestFromChallengeToVerifiedBundle(t *testing.T) {
	d := open(t, Testnet, gap.Verified, func(c *Config) {
		c.Tools = filepath.Join(c.Scratch, "tools")
		if err := os.MkdirAll(filepath.Join(c.Tools, "go-1.26.12/bin"), 0700); err != nil {
			t.Fatal(err)
		}
		script := "#!/usr/bin/bash\n[ \"$1\" = version ] && { echo a stand-in for go; exit 0; }\ncat outcome.txt\n! grep -q '\"fail\"' outcome.txt\n"
		if err := os.WriteFile(filepath.Join(c.Tools, "go-1.26.12/bin/go"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	})
	d.run = execute
	n := byte(0)
	for outcome, want := range map[string]gap.Verdict{"pass": gap.Verified, "fail": gap.Failed, "skip": gap.Incomplete} {
		n++
		request := object{"version": "argus.poc-request/v1", "title": "A test", "kind": "go", "tests": []string{"p.TestA"}, "claims": []object{{"id": "a", "text": "A holds.", "tests": []string{"p.TestA"}}},
			"files": object{"go.mod": "module p\n", "a_test.go": "package p\n", "outcome.txt": `{"Action":"run","Package":"p","Test":"TestA"}` + "\n" + `{"Action":"` + outcome + `","Package":"p","Test":"TestA"}` + "\n"}}
		raw, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		challenge := d.post("/v1/verify/poc", string(raw), "")
		if challenge.Code != http.StatusPaymentRequired {
			t.Fatal(challenge.Code)
		}
		terms := decode64[Required](t, challenge.Header().Get("PAYMENT-REQUIRED")).Accepts[0]
		w := d.post("/v1/verify/poc", string(raw), pay(t, terms, n, nil))
		var got Result
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil {
			t.Fatalf("%d %.300s\n%s", w.Code, w.Body, d.log)
		}
		a, _, err := runner.Verify(unpack(t, got.Bundle), d.key.Public().(ed25519.PublicKey))
		if err != nil || a.Verdict != want || got.Verdict != want || a.RunID != got.Assessment.RunID {
			t.Errorf("%s: %s, sealed as %s: %v %q", outcome, got.Verdict, a.Verdict, err, got.Assessment.Reasons)
		}
		if charged := got.Payment == "settled"; charged != definite(want) {
			t.Errorf("%s: %s", outcome, got.Payment)
		}
		if got.Receipt == nil != (outcome == "skip") || got.Receipt != nil && got.Receipt.Receipt.Observation.Operation != "go-test/v1" {
			t.Errorf("%s: the receipt is %+v", outcome, got.Receipt)
		}
		if raw, err := base64.StdEncoding.DecodeString(got.Seal.Signature.PublicKey); err != nil || !bytes.Equal(raw, d.key.Public().(ed25519.PublicKey)) {
			t.Errorf("%s: another signer", outcome)
		}
	}
	if d.facilitator.billed.Load() != 2 {
		t.Errorf("%d settlements for two definite verdicts", d.facilitator.billed.Load())
	}
}
