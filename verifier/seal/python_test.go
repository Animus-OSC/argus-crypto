package seal

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const script = "../scripts/verify_seal.py"

func python(t *testing.T, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command("/usr/bin/python3", append([]string{"-I", "-B"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil && cmd.ProcessState == nil {
		t.Skip("needs python3")
	}
	return cmd.ProcessState.ExitCode(), string(out)
}

// Both implementations have to agree, on what is valid and on what is not.
func TestPythonAgrees(t *testing.T) {
	base := filepath.Clean(t.TempDir())
	pub, err := GenerateKey(filepath.Join(base, "key"), filepath.Join(base, "key.pub"))
	if err != nil {
		t.Fatal(err)
	}
	key, err := LoadKey(filepath.Join(base, "key"))
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	edit := func(old, new string) func(string) {
		return func(dir string) {
			raw, err := os.ReadFile(filepath.Join(dir, FileName))
			if err != nil || !strings.Contains(string(raw), old) {
				t.Fatalf("no %q in the seal", old)
			}
			if err := os.WriteFile(filepath.Join(dir, FileName), []byte(strings.Replace(string(raw), old, new, 1)), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	signature := func(change func([]byte) []byte) func(string) {
		return func(dir string) {
			raw, err := os.ReadFile(filepath.Join(dir, FileName))
			if err != nil {
				t.Fatal(err)
			}
			var e Envelope
			if err := json.Unmarshal(raw, &e); err != nil {
				t.Fatal(err)
			}
			value, _ := base64.StdEncoding.DecodeString(e.Signature.Value)
			edit(e.Signature.Value, base64.StdEncoding.EncodeToString(change(value)))(dir)
		}
	}
	write := func(name, text string) func(string) {
		return func(dir string) {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	valid := []string{"nothing", "another layout", "an escaped letter"}
	for name, change := range map[string]func(string){
		"nothing":           func(string) {},
		"another layout":    edit(`"verdict": "`, `"verdict"   :   "`),
		"an escaped letter": edit(`"verdict": "V`, `"verdict": "\u0056`),
		"another verdict":   edit(`"VERIFIED é\"\\ x"`, `"FAILED"`),
		"another time":      edit(`"sealed_at": "2`, `"sealed_at": "1`),
		"a field more":      edit(`"verdict"`, `"note": "x", "verdict"`),
		"a field twice":     edit(`"verdict"`, `"verdict": "x", "verdict"`),
		"a field in case":   edit(`"verdict"`, `"Verdict"`),
		"a number as text":  edit(`"bytes": 1`, `"bytes": "1"`),
		"a real number":     edit(`"bytes": 1`, `"bytes": 1.0`),
		"an unknown format": edit(`"argus.seal/v1"`, `"argus.seal/v2"`),
		"a changed file":    write("a.txt", "y"),
		"a new file":        write("c.txt", "y"),
		"a missing file":    func(dir string) { _ = os.Remove(filepath.Join(dir, "a.txt")) },
		"a link": func(dir string) {
			_ = os.Remove(filepath.Join(dir, "a.txt"))
			_ = os.Symlink("sub/b.txt", filepath.Join(dir, "a.txt"))
		},
		"no seal": func(dir string) { _ = os.Remove(filepath.Join(dir, FileName)) },
		"text after it": func(dir string) {
			raw, _ := os.ReadFile(filepath.Join(dir, FileName))
			write(FileName, string(raw)+"{}")(dir)
		},
		"a changed point":    signature(func(b []byte) []byte { b[0] ^= 1; return b }),
		"a changed scalar":   signature(func(b []byte) []byte { b[40] ^= 1; return b }),
		"a short signature":  signature(func(b []byte) []byte { return b[:63] }),
		"a malleated scalar": signature(malleate),
	} {
		dir := filepath.Join(base, strings.ReplaceAll(name, " ", "-"))
		if err := os.MkdirAll(filepath.Join(dir, "sub"), 0700); err != nil {
			t.Fatal(err)
		}
		write("a.txt", "x")(dir)
		write("sub/b.txt", "yz")(dir)
		if _, err := Directory(dir, key, Statement{Verdict: "VERIFIED é\"\\ x", Tool: "test/1", Subject: Subject{Profile: "p", RunID: "r", Repository: "https://example.invalid/&<>", Commit: "c"}}); err != nil {
			t.Fatal(err)
		}
		change(dir)
		_, err := VerifyDirectory(dir, pub)
		code, out := python(t, script, "--trust", filepath.Join(base, "key.pub"), dir)
		if want := slices.Contains(valid, name); (err == nil) != want || (code == 0) != want || want != strings.HasPrefix(out, "VALID") {
			t.Errorf("%s: Go says %v, Python says %d %s", name, err, code, out)
		}
		if name != "nothing" {
			continue
		}
		if code, out := python(t, script, "--integrity-only", dir, dir); code != 0 || !strings.Contains(out, "signer was not checked") {
			t.Errorf("without a key: %d %s", code, out)
		}
		write("other.pub", base64.StdEncoding.EncodeToString(other))(base)
		for _, trust := range []string{"other.pub", "key", "none"} {
			if code, out := python(t, script, "--trust", filepath.Join(base, trust), dir); code != 2 {
				t.Errorf("%s: %d %s", trust, code, out)
			}
		}
	}
}

// malleate adds the group's order to the scalar, which a careless verifier takes.
func malleate(b []byte) []byte {
	order, _ := new(big.Int).SetString("7237005577332262213973186563042994240857116359379907606001950938285454250989", 10)
	s := slices.Clone(b[32:])
	slices.Reverse(s)
	sum := new(big.Int).Add(new(big.Int).SetBytes(s), order).FillBytes(make([]byte, 32))
	slices.Reverse(sum)
	return append(bytes.Clone(b[:32]), sum...)
}

// The vectors of RFC 8032, section 7.1, and what Go makes of random signatures.
func TestPythonCurve(t *testing.T) {
	var b strings.Builder
	b.WriteString("import importlib.util, sys\ns = importlib.util.spec_from_file_location('v', sys.argv[1]); v = importlib.util.module_from_spec(s); s.loader.exec_module(v)\nh = bytes.fromhex\n")
	b.WriteString("assert v.ed25519(h('d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a'), b'', h('e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e065224901555fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b'))\n")
	b.WriteString("assert v.ed25519(h('3d4017c3e843895a92b70aa74d1b7ebc9c982ccf2ec4968cc0cd55f12af4660c'), h('72'), h('92a009a9f0d4cab8720e820b5f642540a2b27b5416503f8fb3762223ebdb69da085ac1e43e15996e458f3613d0f11d8c387b2eaeb4302aeeb00d291612bb0c00'))\n")
	b.WriteString("assert v.ed25519(h('fc51cd8e6218a1a38da47ed00230f0580816ed13ba3303ac5deb911548908025'), h('af82'), h('6291d657deec24024827e69c3abe01a30ce548a284743a445e3680d7db5ac3ac18ff9b538d16f290ae67f760984dc6594a7c15e9716ed28dc027beceea1ec40a'))\n")
	for i := range 20 {
		pub, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		message := bytes.Repeat([]byte{byte(i)}, i*7)
		signature := ed25519.Sign(key, message)
		hex := func(b []byte) string {
			return "h('" + new(big.Int).SetBytes(append([]byte{1}, b...)).Text(16)[1:] + "')"
		}
		b.WriteString("assert v.ed25519(" + hex(pub) + ", " + hex(message) + ", " + hex(signature) + ")\n")
		b.WriteString("assert not v.ed25519(" + hex(pub) + ", " + hex(append(message, 0)) + ", " + hex(signature) + ")\n")
	}
	b.WriteString("print('agreed')\n")
	if code, out := python(t, "-c", b.String(), script); code != 0 || out != "agreed\n" {
		t.Errorf("%d %s", code, out)
	}
}
