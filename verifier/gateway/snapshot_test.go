//go:build linux

package gateway

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const referenceHash = "02255dace0f078d6f9f02d4cb5c695007590fba231c4cebc64177a4c3b5d5236"

func useReference(t *testing.T, c *Config) {
	t.Helper()
	path, err := filepath.Abs("../../ledger")
	if err != nil {
		t.Fatal(err)
	}
	c.Ledger, c.Trust, c.SnapshotSHA256 = path, filepath.Join(path, "ledger.pub"), referenceHash
}

func sample(t *testing.T, name string) Config {
	t.Helper()
	raw, err := os.ReadFile("../deploy/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := DecodeConfig(raw)
	if err != nil || c.SnapshotSHA256 != referenceHash {
		t.Fatalf("bad %s config: %v", name, err)
	}
	useReference(t, &c)
	return c
}

func reader(t *testing.T, c Config) *desk {
	t.Helper()
	s, err := New(c, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if s.key != nil || s.pay != nil || s.run != nil || s.slot != nil || s.nonces.until != nil {
		t.Fatal("reader initialized a privileged dependency")
	}
	return &desk{Service: s, handler: s.Handler()}
}

func (d *desk) getPage(path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	d.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestReadOnlySnapshot(t *testing.T) {
	c := sample(t, "read-only")
	d := reader(t, c)
	digest := "sha256:" + referenceHash
	for path, expected := range map[string]string{
		"/": `"mode":"read-only"`, "/healthz": `"status":"ok"`, "/readyz": `"execution":false`,
		"/v1/ledger": `"verdict": "FAILED"`, "/v1/catalog": `"eligibility":"archived"`,
		"/.well-known/agent-registration.json": `"x402Support":false`,
	} {
		r := d.getPage(path)
		if r.Code != 200 || r.Header().Get("X-Argus-Snapshot") != digest || !strings.Contains(r.Body.String(), expected) || strings.Contains(r.Body.String(), c.Ledger) {
			t.Fatalf("%s: %d %.200s", path, r.Code, r.Body)
		}
		if path == "/v1/ledger" && seal.Digest(r.Body.Bytes()) != digest {
			t.Fatal("ledger bytes were re-encoded")
		}
		if path == "/" && (strings.Contains(r.Body.String(), "x402") || strings.Contains(r.Body.String(), "/v1/verify")) {
			t.Error("advertised disabled capability")
		}
	}
	for _, args := range []object{{}, {"profile": profile}} {
		r := d.tool(t, "read_ledger", args, nil)
		if r.IsError || !bytes.Contains(r.Structured, []byte(profile)) || string(r.Meta["animusosc.com/snapshot"]) != `"`+digest+`"` {
			t.Fatalf("MCP snapshot mismatch %.200s", r.Structured)
		}
	}

	k, err := os.ReadFile(c.Trust)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := seal.ParsePublicKey(k)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.archive.byProfile) != 22 {
		t.Fatal("wrong inventory")
	}
	for id, b := range d.archive.byProfile {
		h := d.getPage("/v1/bundles/" + b.seal)
		m := d.tool(t, "read_bundle", object{"profile": id}, nil)
		if h.Code != 200 || m.IsError || len(m.Content) != 2 || m.Content[1].Resource.MimeType != "application/gzip" {
			t.Fatalf("missing bundle for %s", id)
		}
		blob, err := base64.StdEncoding.DecodeString(m.Content[1].Resource.Blob)
		if err != nil || !bytes.Equal(blob, h.Body.Bytes()) || h.Header().Get("X-Argus-Archive") != seal.Digest(blob) {
			t.Fatalf("archive disagreement for %s", id)
		}
		a, known, err := runner.Verify(unpack(t, blob), pub)
		if err != nil || !known || a.Profile != id {
			t.Fatalf("offline verify %s: %v", id, err)
		}
	}
}

func TestReadOnlyRefusals(t *testing.T) {
	d := reader(t, sample(t, "read-only"))
	for _, operation := range []string{RepoClaim, PoC} {
		w := d.post("/v1/verify/"+operation, "{}", "ignored")
		var denied failure
		if json.Unmarshal(w.Body.Bytes(), &denied) != nil || denied.Code != "read_only" || denied.Retryable || denied.RequestID == "" || denied.RequestID != w.Header().Get("X-Request-ID") || w.Code != 403 || w.Header().Get("PAYMENT-REQUIRED") != "" || w.Header().Get("PAYMENT-RESPONSE") != "" {
			t.Fatal(w.Code, w.Body)
		}
		name := toolNames[operation]
		code, r := d.ask(t, "tools/call", name, object{"name": name, "arguments": object{}})
		if code != 403 || r.Error == nil || !strings.Contains(string(r.Error.Data), "disabled") {
			t.Fatal(code, r.Error)
		}
	}
	for _, name := range []string{"read_ledger", "list_profiles", "read_bundle"} {
		if r := d.tool(t, name, object{"unrecognized": true}, nil); !r.IsError || !bytes.Contains(r.Structured, []byte("request_id")) {
			t.Fatalf("unexpected argument accepted by %s", name)
		}
	}
	if !d.tool(t, "read_ledger", object{}, object{metaPayment: object{}}).IsError {
		t.Error("payment accepted for a read")
	}
	if w := d.getPage("/v1/bundles/unknown"); w.Code != 404 {
		t.Error(w.Code)
	}
	if w := d.post("/mcp", "{}", "", "Content-Type", "text/plain"); w.Code != 415 {
		t.Error(w.Code)
	}
	if w := d.post("/mcp", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`, "", "MCP-Protocol-Version", "2025-11-25"); w.Code != 400 {
		t.Error("conflicting versions accepted")
	}
}

func TestReadOnlyPinAndReplacement(t *testing.T) {
	c := sample(t, "read-only")
	tmp := t.TempDir()
	if err := os.CopyFS(tmp, os.DirFS(c.Ledger)); err != nil {
		t.Fatal(err)
	}
	c.Ledger = tmp
	d := reader(t, c)
	path := filepath.Join(tmp, "ledger.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(c, io.Discard); err == nil {
		t.Fatal("wrong digest accepted")
	}
	c.SnapshotSHA256 = strings.TrimPrefix(seal.Digest([]byte("{}\n")), "sha256:")
	if _, err := New(c, io.Discard); err == nil {
		t.Fatal("pin alone accepted in place of verified evidence")
	}
	if err := os.RemoveAll(tmp); err != nil {
		t.Fatal(err)
	}
	if w := d.getPage("/v1/ledger"); seal.Digest(w.Body.Bytes()) != "sha256:"+referenceHash {
		t.Fatal("prior snapshot lost on failed update")
	}
	if d.tool(t, "read_bundle", object{"profile": profile}, nil).IsError {
		t.Fatal("prior bundle lost on failed update")
	}
}

func TestReadOnlyConfiguration(t *testing.T) {
	pristine := sample(t, "read-only")
	for name, mutate := range map[string]func(*Config){
		"missing key": func(c *Config) { c.Trust = "" },
		"missing pin": func(c *Config) { c.SnapshotSHA256 = "" },
		"secret":      func(c *Config) { c.Key = "key" },
		"provider":    func(c *Config) { c.Facilitator = "https://example.org" },
		"settlement":  func(c *Config) { c.AllowSettlement = true },
		"worker":      func(c *Config) { c.Live = []string{profile} },
		"submission":  func(c *Config) { c.AcceptPoC = true },
		"no data":     func(c *Config) { c.Ledger = "" },
	} {
		c := pristine
		mutate(&c)
		if _, err := New(c, io.Discard); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	for _, mode := range []string{Mainnet, Testnet} {
		c := settings(t, mode, "https://example.org")
		c.AllowSettlement = false
		if c.check() == nil {
			t.Errorf("%s accepted without opt-in", mode)
		}
	}
	c := sample(t, "gateway")
	if c.Mode != DryRun || c.AllowSettlement || c.AcceptPoC {
		t.Fatal("unsafe default")
	}
	c.MaxSeconds = 10
	if c.check() == nil {
		t.Fatal("configured live profile cannot fit the deadline")
	}
}

func TestDiscoveryByMode(t *testing.T) {
	r := reader(t, sample(t, "read-only"))
	free := open(t, Free, gap.Verified, func(c *Config) { c.AcceptPoC = false })
	sim := open(t, DryRun, gap.Verified, nil)
	for _, d := range []*desk{r, free, sim} {
		_, discovery := d.ask(t, "server/discover", "", nil)
		_, listing := d.ask(t, "tools/list", "", nil)
		var tools struct {
			Tools []struct {
				Name        string
				Annotations struct {
					ReadOnly bool `json:"readOnlyHint"`
				}
			}
		}
		if json.Unmarshal(listing.Result, &tools) != nil {
			t.Fatal("invalid tools")
		}
		seen := map[string]bool{}
		for _, tool := range tools.Tools {
			seen[tool.Name] = true
			if strings.HasPrefix(tool.Name, "verify_") == tool.Annotations.ReadOnly {
				t.Error("wrong annotation", tool.Name)
			}
		}
		if !seen["list_profiles"] || seen["read_ledger"] != (d == r) || seen["read_bundle"] != (d == r) || seen["verify_repo_claim"] != (d != r) || seen["verify_poc"] != (d == sim) {
			t.Error("wrong discovery", d.config.Mode, seen)
		}
		if (d == sim) != strings.Contains(string(discovery.Result), "simulated") {
			t.Errorf("wrong simulation disclosure %s", discovery.Result)
		}
		if d == free && strings.Contains(d.getPage("/").Body.String(), "x402") {
			t.Error("free reader advertises paid execution")
		}
	}
}

// Exercise the independent standard-library client on real loopback HTTP,
// including notification and version negotiation in the older MCP clients.
func TestReadOnlyClient(t *testing.T) {
	c := sample(t, "read-only")
	d := reader(t, c)
	host := httptest.NewServer(d.handler)
	defer host.Close()
	for _, version := range append([]string{"http", modern}, legacy...) {
		t.Run(version, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "out")
			args := []string{"-B", "../scripts/gateway_client.py", "--url", host.URL, "--request", profile, "--operation", "archive", "--trust", c.Trust, "--snapshot-sha256", referenceHash, "--output", path}
			if version != "http" {
				args = append(args, "--mcp", "--protocol", version)
			}
			cmd := exec.CommandContext(t.Context(), "python3", args...)
			cmd.Env = append(os.Environ(), "no_proxy=*", "NO_PROXY=*")
			raw, err := cmd.CombinedOutput()
			if err != nil || !bytes.Contains(raw, []byte(d.archive.byProfile[profile].digest)) {
				t.Fatalf("archive client %v: %.500s", err, raw)
			}
			installed, err := os.ReadFile(filepath.Join(path, seal.FileName))
			if err != nil || seal.Digest(installed) != d.archive.byProfile[profile].seal {
				t.Errorf("installed invalid seal %v", err)
			}
		})
	}
}

func TestDiscoveryRefusesPublicSettlement(t *testing.T) {
	for _, mode := range []string{Testnet, Mainnet} {
		c := settings(t, mode, "https://example.org")
		c.AcceptPoC = false
		if err := c.check(); err != nil {
			t.Fatal("private test configuration", err)
		}
		for name, mutate := range map[string]func(*Config){
			"external bind": func(c *Config) { c.Listen = "0.0.0.0:8402" },
			"public URL":    func(c *Config) { c.PublicURL = "https://verify.example" },
			"proxy":         func(c *Config) { c.BehindProxy = true },
			"web origins":   func(c *Config) { c.Origins = []string{"https://example.org"} },
		} {
			other := c
			mutate(&other)
			if err := other.check(); err == nil {
				t.Errorf("accepted %s %s", mode, name)
			}
		}
	}
	raw, err := os.ReadFile("../deploy/gateway.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeConfig(bytes.Replace(raw, []byte(`"allow_settlement": false`), []byte(`"allow_settlement": true, "ALLOW_SETTLEMENT": false`), 1)); err == nil {
		t.Fatal("accepted ambiguous opt-in")
	}
}

func TestReadOnlyClientRejectsSubstitution(t *testing.T) {
	c := sample(t, "read-only")
	d := reader(t, c)
	b := d.archive.byProfile[profile]
	raw, err := os.ReadFile(filepath.Join(c.Ledger, "bundles", "000007-xsave-header", seal.FileName))
	if err != nil || seal.Digest(raw) != b.seal {
		t.Fatal("wrong fixture", err)
	}
	// Both transport digest and seal match, but artifacts are missing.
	// The reader must detect this before publishing the folder.
	changed, err := pack([]string{seal.FileName}, map[string][]byte{seal.FileName: raw})
	if err != nil {
		t.Fatal(err)
	}
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/bundles/"+b.seal {
			w.Header().Set("X-Argus-Snapshot", d.archive.digest)
			w.Header().Set("X-Argus-Archive", seal.Digest(changed))
			w.Header().Set("Content-Type", "application/gzip")
			_, _ = w.Write(changed)
			return
		}
		d.handler.ServeHTTP(w, r)
	}))
	defer host.Close()
	parent := t.TempDir()
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "../scripts/gateway_client.py", "--url", host.URL, "--request", profile, "--operation", "archive", "--trust", c.Trust, "--snapshot-sha256", referenceHash, "--output", filepath.Join(parent, "out"))
	cmd.Env = append(os.Environ(), "no_proxy=*", "NO_PROXY=*")
	if out, err := cmd.CombinedOutput(); err == nil || !bytes.Contains(out, []byte("REFUSED")) {
		t.Fatalf("invalid archive accepted: %.200s", out)
	}
	if items, err := os.ReadDir(parent); err != nil || len(items) > 0 {
		t.Fatalf("partially published or leaked files %v: %v", items, err)
	}
}
