//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
)

func machine(t *testing.T, ctx context.Context, want int, args ...string) (result, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	got := command(ctx, append([]string{"--json"}, args...), &stdout, &stderr)
	var r result
	err := json.Unmarshal(stdout.Bytes(), &r)
	if err != nil || got != want || r.Exit != got || r.Version != resultVersion || r.Build.Version == "" || r.Outcome == "" || r.Reasons == nil || r.Warnings == nil || r.Artifacts == nil || strings.Count(stdout.String(), "\n") != 1 || bytes.Contains(stdout.Bytes(), []byte{27}) {
		t.Fatalf("command %v returned %d, want %d, JSON error %v, stderr %s\n%.500s", args, got, want, err, stderr.String(), stdout.String())
	}
	return r, stderr.String()
}

func TestPassiveCommands(t *testing.T) {
	ctx := context.Background()
	for _, input := range []string{"--help", "--version --details", "list --details"} {
		args := strings.Fields(input)
		code, text := call(t, args...)
		if code != 0 || !strings.Contains(text, resultVersion) || !strings.Contains(text, "argus-verify") {
			t.Errorf("no build for %s", input)
		}
		r, err := machine(t, ctx, 0, args...)
		if r.Operation != args[0] || err != "" || r.Build.Target == "" {
			t.Errorf("%s %v", input, err)
		}
	}
	r, _ := machine(t, ctx, 0, "list")
	if profiles := r.Data.(map[string]any)["profiles"].([]any); len(profiles) != 22 {
		t.Fatalf("only %d profiles", len(profiles))
	}
	for _, args := range []string{"--json list", "--version x", "list --details=maybe", "list --details -details", "scan --dir --details", "scan --dir=", "verify-seal --trust key --integrity-only=false --bundle dir", "ledger --bundles b --trust x --output --check", "scan --unsupported", "unknown"} {
		r, msg := machine(t, ctx, 2, strings.Fields(args)...)
		if r.Outcome != "refused" || len(r.Reasons) != 1 || r.Reasons[0] != "invalid_arguments" || msg == "" {
			t.Errorf("%q: %+v", args, r)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	r, _ = machine(t, cancelled, 2, "list")
	if r.Outcome != "interrupted" || r.Data != nil {
		t.Fatalf("%+v", r)
	}
}

func TestTrustAndVerdictAreIndependent(t *testing.T) {
	ctx := context.Background()
	const bundle = published + "/bundles/000007-quick"
	for _, integrity := range []bool{false, true} {
		args := []string{"verify-seal", "--bundle", bundle}
		trust := "trusted"
		if integrity {
			args = append(args, "--integrity-only")
			trust = "unchecked"
		} else {
			args = append(args, "--trust", published+"/ledger.pub")
		}
		r, msg := machine(t, ctx, 0, args...)
		data := r.Data.(map[string]any)
		if r.RunID == "" || r.Outcome != "ok" || data["verdict"] != "FAILED" || data["signer_trust"] != trust || data["catalog_known"] != true || data["evidence_consistency"] != "valid" || data["file_integrity"] != "valid" || msg != "" {
			t.Errorf("%+v %s", r, msg)
		}
	}
	r, msg := machine(t, ctx, 2, "verify-seal", "--bundle", t.TempDir(), "--integrity-only")
	if r.Data != nil || r.Reasons[0] != "verification_refused" || msg == "" {
		t.Fatal("refusal misrepresented")
	}
}

func TestLedgerCommandCheck(t *testing.T) {
	dir := t.TempDir()
	check := func(out string, code int, reason string) {
		t.Helper()
		r, msg := machine(t, context.Background(), code, "ledger", "--bundles", published+"/bundles", "--trust", published+"/ledger.pub", "--check", "--output", out)
		if reason != "" && (len(r.Reasons) != 1 || r.Reasons[0] != reason) {
			t.Errorf("%+v", r)
		}
		if code == 1 && !strings.Contains(msg, "ledger.json") {
			t.Errorf("missing first path: %s", msg)
		}
	}
	check(dir+"/missing", 1, "ledger_difference")
	if list, err := os.ReadDir(dir); err != nil || len(list) != 0 {
		t.Fatal("check mode created a file")
	}
	write(t, dir+"/ledger.json", "changed", 0600)
	write(t, dir+"/LEDGER.md", "also changed", 0600)
	before, err := os.Stat(dir + "/ledger.json")
	if err != nil {
		t.Fatal(err)
	}
	check(dir, 1, "ledger_difference")
	after, err := os.Stat(dir + "/ledger.json")
	if err != nil || !before.ModTime().Equal(after.ModTime()) || after.Size() != before.Size() {
		t.Fatal("check changed its target")
	}
	check(dir+"/ledger.json", 2, "operation_refused")
	check(published, 0, "")
}

func TestScanAndKeyOutput(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	write(t, dir+"/A.lean", "opaque q : Nat\ntheorem a : False := by sorry\n", 0600)
	r, _ := machine(t, ctx, 1, "scan", "--dir", dir)
	data := r.Data.(map[string]any)
	if data["review"] != float64(1) || data["informational"] != float64(1) || r.Outcome != "review" {
		t.Fatalf("%v", data)
	}
	for _, raw := range data["findings"].([]any) {
		if raw.(map[string]any)["reason"] == "" {
			t.Fatal("no finding reason")
		}
	}
	private := filepath.Join(dir, "key")
	public := private + ".pub"
	write(t, public, "keep\n", 0600)
	for _, out := range []string{public, private} {
		machine(t, ctx, 2, "keygen", "--private", private, "--public", out)
		if _, err := os.Lstat(private); !errors.Is(err, os.ErrNotExist) {
			t.Error("private file published on preflight refusal")
		}
	}
	if b, err := os.ReadFile(public); err != nil || string(b) != "keep\n" {
		t.Fatal("key file changed")
	}
}

func TestPreflight(t *testing.T) {
	tools := t.TempDir()
	write(t, tools+"/go-test/bin/go", "inert marker", 0600)
	for _, tc := range []struct {
		name, arch, tool string
		ram              int64
		probeErr         error
		want             string
	}{
		{"prepared", "amd64", "go-test", 8192, nil, "ready"},
		{"missing", "amd64", "go-missing", 8192, nil, "blocked"},
		{"memory", "amd64", "go-test", 2048, nil, "blocked"},
		{"unenforced", "amd64", "go-test", 0, nil, "blocked"},
		{"sandbox", "amd64", "go-test", 8192, errors.New("restricted"), "blocked"},
		{"unsupported", "arm64", "go-test", 8192, nil, "unsupported"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := environment{Profile: catalog.Metadata{ID: "profile", MemoryMiB: 5120, Tools: []string{tc.tool}}, Machine: sandbox.Machine{Architecture: tc.arch, MemoryBytes: 8192 << 20}, Limits: sandbox.Limits{MemoryBytes: tc.ram << 20}}
			out := &report{Writer: io.Discard}
			calls := 0
			code, err := e.assess(context.Background(), out, tools, 1000, func(context.Context, string) error { calls++; return tc.probeErr })
			if out.Outcome != tc.want || (code == 0) != (tc.want == "ready") || (err == nil) != (code == 0) || (calls == 1) != (tc.arch == "amd64") {
				t.Fatalf("%+v, exit %d, err %v, probes %d", e, code, err, calls)
			}
		})
	}
}

func TestRunIdentityAndExits(t *testing.T) {
	seen := map[string]bool{}
	valid := regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{0,58}$")
	for range 1000 {
		id := runID("crypto-notes/000007/quick", time.Unix(1, 0))
		if seen[id] || !valid.MatchString(id) {
			t.Fatal("invalid or reused ID", id)
		}
		seen[id] = true
	}
	for _, tc := range []struct {
		v     gap.Verdict
		state audit.State
		code  int
	}{
		{gap.Verified, "", 0}, {gap.WithExemptions, "", 0}, {gap.Overclaimed, "", 1}, {gap.Failed, audit.Uncertain, 1}, {gap.Incomplete, audit.Uncertain, 4}, {gap.EnvironmentMissing, "", 2}, {gap.Incomplete, "", 2},
	} {
		a := runner.Assessment{Audit: tc.state}
		a.Verdict = tc.v
		if got := exitCode(a); got != tc.code {
			t.Errorf("%s %s got %d", tc.v, tc.state, got)
		}
	}
}
