//go:build linux

package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const published = "../../../ledger"

func call(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	return command(context.Background(), args, &out, &out), out.String()
}

func write(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

func TestCommands(t *testing.T) {
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	write(t, at("clean/A.lean"), "theorem a : True := trivial\n", 0600)
	write(t, at("holes/A.lean"), "theorem a : False := by sorry\n", 0600)
	write(t, at("bad.json"), "{}", 0600)
	var bundle string
	if list, err := os.ReadDir(published + "/bundles"); err != nil || len(list) == 0 {
		t.Fatal("no published bundle")
	} else {
		bundle = published + "/bundles/" + list[0].Name()
	}
	if err := os.CopyFS(at("spoiled"), os.DirFS(bundle)); err != nil {
		t.Fatal(err)
	}
	write(t, at("spoiled/harness.out"), "PASS everything 1 (0 s, 0 GB)\nPASS\n", 0600)
	for _, c := range []struct {
		args string
		code int
		want string
	}{
		{"", 0, "verify-seal"},
		{"--version", 0, "argus-verify"},
		{"help me", 2, ""},
		{"list", 0, "crypto-notes/000003/quick"},
		{"list more", 2, "unknown option"},
		{"keygen --private DIR/key --public DIR/key.pub", 0, "Key ID sha256:"},
		{"keygen --private DIR/key --public DIR/key2.pub", 2, "BLOCKED"},
		{"scan --dir DIR/clean", 0, "0 places"},
		{"scan --dir DIR/holes", 1, "sorry"},
		{"scan", 2, "--dir is required"},
		{"verify-seal --bundle BUNDLE --trust LEDGER/ledger.pub", 0, "trusted key"},
		{"verify-seal --bundle BUNDLE --integrity-only", 0, "signer was not checked"},
		{"verify-seal --bundle BUNDLE", 2, "BLOCKED"},
		{"verify-seal --bundle BUNDLE --trust LEDGER/ledger.pub --integrity-only", 2, "BLOCKED"},
		{"verify-seal --bundle BUNDLE --trust DIR/key.pub", 2, "another key"},
		{"verify-seal --bundle DIR/spoiled --trust LEDGER/ledger.pub", 2, "BLOCKED"},
		{"ledger --bundles LEDGER/bundles --trust LEDGER/ledger.pub --output LEDGER --check", 0, "follows from"},
		{"ledger --bundles LEDGER/bundles --trust LEDGER/ledger.pub --output DIR --check", 1, "BLOCKED"},
		{"ledger --bundles DIR --trust LEDGER/ledger.pub --output DIR", 2, "BLOCKED"},
		{"run --profile crypto-notes/none --repository DIR --output DIR/new", 2, "BLOCKED"},
		{"run --profile a --profile b", 2, "twice"},
		{"poc --request DIR/bad.json --output DIR/new", 2, "BLOCKED"},
		{"serve --config DIR/bad.json", 2, "BLOCKED"},
	} {
		args := strings.Fields(strings.NewReplacer("DIR", dir, "BUNDLE", bundle, "LEDGER", published).Replace(c.args))
		if code, out := call(t, args...); code != c.code || !strings.Contains(out, c.want) {
			t.Errorf("%s: exit %d, want %d with %q\n%s", c.args, code, c.code, c.want, out)
		}
	}
}

// The exit code has to tell a script what the verdict says. The toolchain is a
// stand-in that prints what a file of the project says.
func TestExitCodeOfAProofOfConcept(t *testing.T) {
	if exec.Command("/usr/bin/bwrap", "--unshare-all", "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib64", "/lib64", "--symlink", "usr/lib", "/lib", "/usr/bin/true").Run() != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal("no working sandbox")
		}
		t.Skip("needs a working sandbox")
	}
	dir := t.TempDir()
	write(t, dir+"/tools/go-1.26.12/bin/go", `#!/usr/bin/bash
[ "$1" = version ] && { echo "a stand-in for go"; exit 0; }
printf '{"Action":"run","Package":"p","Test":"TestTheft"}\n{"Action":"%s","Package":"p","Test":"TestTheft"}\n' "$(< outcome.txt)"
[ "$(< outcome.txt)" != fail ]
`, 0700)
	write(t, dir+"/scratch/.keep", "", 0600)
	write(t, dir+"/request.json", `{"version": "argus.poc-request/v1", "title": "a test", "kind": "go", "tests": ["p.TestTheft"], "claims": [{"id": "theft", "text": "Money can be taken.", "tests": ["p.TestTheft"]}], "files": {}}`, 0600)
	for _, c := range []struct {
		outcome string
		code    int
		want    string
	}{{"pass", 0, "VERIFIED  poc/go/"}, {"fail", 1, "FAILED  poc/go/"}, {"skip", 2, "INCOMPLETE  poc/go/"}} {
		write(t, dir+"/files/go.mod", "module p\n", 0600)
		write(t, dir+"/files/a_test.go", "package p\n", 0600)
		write(t, dir+"/files/outcome.txt", c.outcome, 0600)
		out := dir + "/" + c.outcome
		code, text := call(t, "poc", "--request", dir+"/request.json", "--files", dir+"/files", "--output", out, "--tools", dir+"/tools", "--scratch", dir+"/scratch")
		if code != c.code || !strings.Contains(text, c.want) || !strings.Contains(text, "one-time key") {
			t.Errorf("%s: exit %d\n%s", c.outcome, code, text)
		}
		if code, text := call(t, "verify-seal", "--bundle", out, "--integrity-only"); code != 0 {
			t.Errorf("%s does not verify: %s", c.outcome, text)
		}
	}
}
