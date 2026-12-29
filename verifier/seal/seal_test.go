package seal

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/verifier/jcs"
)

func bundle(t *testing.T) (string, ed25519.PrivateKey, ed25519.PublicKey) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "bundle")
	if err := os.MkdirAll(filepath.Join(dir, "controls"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"plan.json": "{}\n", "harness.out": "PASS\n", "controls/pass.json": "{}"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return dir, key, pub
}

func statement() Statement {
	return Statement{Subject: Subject{Profile: "p", RunID: "r", Repository: "https://example.invalid/r", Commit: strings.Repeat("a", 40)}, Verdict: "INCOMPLETE", Tool: "argus-verify/test"}
}

func TestSealRoundTrip(t *testing.T) {
	dir, key, pub := bundle(t)
	if _, err := Directory(dir, key, statement()); err != nil {
		t.Fatal(err)
	}
	e, err := VerifyDirectory(dir, pub)
	if err != nil || len(e.Statement.Artifacts) != 3 || e.Statement.Verdict != "INCOMPLETE" {
		t.Fatalf("%+v %v", e, err)
	}
	if _, err := VerifyDirectory(dir, nil); err != nil {
		t.Fatal("integrity under the embedded key:", err)
	}
	if _, err := Directory(dir, key, statement()); err == nil {
		t.Fatal("a bundle was sealed twice")
	}
	other, _, _ := ed25519.GenerateKey(nil)
	if _, err := VerifyDirectory(dir, other); err == nil {
		t.Fatal("accepted under another key")
	}
}

func TestEveryChangeOfABundleIsNoticed(t *testing.T) {
	changes := map[string]func(string) error{
		"changed file": func(d string) error { return os.WriteFile(filepath.Join(d, "harness.out"), []byte("FAIL\n"), 0600) },
		"missing file": func(d string) error { return os.Remove(filepath.Join(d, "plan.json")) },
		"added file":   func(d string) error { return os.WriteFile(filepath.Join(d, "more.txt"), nil, 0600) },
		"hidden file":  func(d string) error { return os.WriteFile(filepath.Join(d, ".note"), nil, 0600) },
		"link": func(d string) error {
			if err := os.Remove(filepath.Join(d, "plan.json")); err != nil {
				return err
			}
			return os.Symlink("harness.out", filepath.Join(d, "plan.json"))
		},
		"verdict": func(d string) error {
			name := filepath.Join(d, FileName)
			raw, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			return os.WriteFile(name, []byte(strings.Replace(string(raw), "INCOMPLETE", "VERIFIED", 1)), 0600)
		},
	}
	for name, change := range changes {
		dir, key, pub := bundle(t)
		if _, err := Directory(dir, key, statement()); err != nil {
			t.Fatal(err)
		}
		if err := change(dir); err != nil {
			t.Fatal(err)
		}
		if _, err := VerifyDirectory(dir, pub); err == nil {
			t.Errorf("%s: not noticed", name)
		}
	}
}

func TestDecodeIsStrict(t *testing.T) {
	dir, key, _ := bundle(t)
	e, err := Directory(dir, key, statement())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(e)
	if _, err := Decode(raw); err != nil {
		t.Fatal(err)
	}
	good := string(raw)
	for name, bad := range map[string]string{
		"unknown field":   strings.Replace(good, `{"version"`, `{"note":1,"version"`, 1),
		"null field":      strings.Replace(good, `"tool":"argus-verify/test"`, `"tool":null`, 1),
		"missing field":   strings.Replace(good, `"tool":"argus-verify/test",`, ``, 1),
		"other case":      strings.Replace(good, `"tool"`, `"Tool"`, 1),
		"duplicate field": strings.Replace(good, `"tool":`, `"tool":"x","tool":`, 1),
		"trailing data":   good + "{}",
		"empty":           "",
	} {
		if _, err := Decode([]byte(bad)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestStatementRules(t *testing.T) {
	_, key, pub := bundle(t)
	base := statement()
	base.SealedAt = "2026-12-24T00:00:00Z"
	base.Artifacts = []Artifact{{"a", Digest(nil), 0}, {"b", Digest(nil), 0}}
	if e, err := Sign(key, base); err != nil || Verify(e, pub) != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Statement){
		"no artifacts": func(s *Statement) { s.Artifacts = nil },
		"wrong order":  func(s *Statement) { s.Artifacts = []Artifact{s.Artifacts[1], s.Artifacts[0]} },
		"repeated":     func(s *Statement) { s.Artifacts = []Artifact{s.Artifacts[0], s.Artifacts[0]} },
		"path upwards": func(s *Statement) { s.Artifacts = []Artifact{{"../a", Digest(nil), 0}} },
		"seal itself":  func(s *Statement) { s.Artifacts = []Artifact{{FileName, Digest(nil), 0}} },
		"no verdict":   func(s *Statement) { s.Verdict = "" },
		"local time":   func(s *Statement) { s.SealedAt = "2026-12-24T00:00:00+01:00" },
		"no such day":  func(s *Statement) { s.SealedAt = "2026-02-30T00:00:00Z" },
		"line break":   func(s *Statement) { s.Tool = "a\nb" },
	} {
		s := base
		change(&s)
		if _, err := Sign(key, s); err == nil {
			t.Errorf("%s: signed", name)
		}
	}
}

// RFC 8032, section 7.1, test 1 (the empty message), fixes the algorithm, and a
// statement under that key fixes the format for other implementations.
func TestKnownKeyAndFormat(t *testing.T) {
	seed, _ := hex.DecodeString("9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60")
	key := ed25519.NewKeyFromSeed(seed)
	if got := hex.EncodeToString(key.Public().(ed25519.PublicKey)); got != "d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a" {
		t.Fatal(got)
	}
	if got := hex.EncodeToString(ed25519.Sign(key, nil)); got != "e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e065224901555fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b" {
		t.Fatal(got)
	}
	s := statement()
	s.Version, s.SealedAt, s.Artifacts = StatementVersion, "2026-12-24T00:00:00Z", []Artifact{{"a", Digest(nil), 0}}
	message, err := jcs.Marshal(s)
	want := `{"artifacts":[{"bytes":0,"path":"a","sha256":"sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"}],"sealed_at":"2026-12-24T00:00:00Z","subject":{"commit":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","profile":"p","repository":"https://example.invalid/r","run_id":"r"},"tool":"argus-verify/test","verdict":"INCOMPLETE","version":"argus.seal-statement/v1"}`
	if err != nil || string(message) != want {
		t.Fatalf("%s %v", message, err)
	}
}

func TestKeysOnDisk(t *testing.T) {
	dir := t.TempDir()
	private, public := filepath.Join(dir, "k.private"), filepath.Join(dir, "k.pub")
	pub, err := GenerateKey(private, public)
	if err != nil {
		t.Fatal(err)
	}
	key, err := LoadKey(private)
	if err != nil || !pub.Equal(key.Public()) {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(public)
	if back, err := ParsePublicKey(raw); err != nil || !pub.Equal(back) {
		t.Fatal(err)
	}
	if _, err := GenerateKey(private, public); err == nil {
		t.Fatal("replaced an existing key")
	}
	if err := os.Chmod(private, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadKey(private); err == nil {
		t.Fatal("accepted a key that others can read")
	}
	if _, err := ParsePublicKey([]byte(base64.StdEncoding.EncodeToString([]byte("short")))); err == nil {
		t.Fatal("accepted a short key")
	}
}

func TestStatementLimits(t *testing.T) {
	s := statement()
	s.Version = StatementVersion
	s.SealedAt = "2026-12-25T00:00:00Z"
	for _, name := range []string{"a", "b", "c", "d"} {
		s.Artifacts = append(s.Artifacts, Artifact{Path: name, SHA256: Digest(nil), Bytes: maxArtifactBytes})
	}
	if err := check(s); err != nil {
		t.Fatal("exact limit", err)
	}
	s.Artifacts = append(s.Artifacts, Artifact{Path: "e", SHA256: Digest(nil), Bytes: 1})
	if err := check(s); err == nil {
		t.Fatal("accepted oversized bundle")
	}
	s.Artifacts = s.Artifacts[:1]
	s.Artifacts[0].Path = strings.Repeat("a", maxPathBytes+1)
	if err := check(s); err == nil {
		t.Fatal("accepted overlong path")
	}
}

func TestKeyPairPublication(t *testing.T) {
	dir := t.TempDir()
	priv, pub := filepath.Join(dir, "secret"), filepath.Join(dir, "identity")
	if _, err := GenerateKey(priv, priv); err == nil {
		t.Fatal("same path")
	}
	before := []byte("keep")
	if err := os.WriteFile(pub, before, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateKey(priv, pub); err == nil {
		t.Fatal("overwrote public key")
	}
	if _, err := os.Stat(priv); !os.IsNotExist(err) {
		t.Fatal("orphan private key")
	}
	if b, err := os.ReadFile(pub); err != nil || string(b) != string(before) {
		t.Fatal("replaced existing file")
	}
	if err := os.Remove(pub); err != nil {
		t.Fatal(err)
	}
	identity, secret, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	deferred := func(from, to string) error {
		if to == priv {
			return os.ErrPermission
		}
		return os.Link(from, to)
	}
	if _, err := publishPair(priv, pub, identity, secret, deferred); err == nil {
		t.Fatal("expected second link to fail")
	}
	if rest, e := os.ReadDir(dir); e != nil || len(rest) != 0 {
		t.Fatal("staged or linked output remained", rest, e)
	}
	if _, err := GenerateKey(priv, pub); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{priv, pub} {
		if info, e := os.Stat(p); e != nil || info.Mode().Perm() != 0600 {
			t.Fatal("bad mode", p, e)
		}
	}
	if err := os.Chmod(priv, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadKey(priv); err == nil {
		t.Fatal("accepted executable key")
	}
	if err := os.Chmod(priv, 0400); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadKey(priv); err != nil {
		t.Fatal(err)
	}
}

func TestKeyRotationAndLoss(t *testing.T) {
	dir := t.TempDir()
	first, second := filepath.Join(dir, "first"), filepath.Join(dir, "next")
	old, err := GenerateKey(first, first+".pub")
	if err != nil {
		t.Fatal(err)
	}
	active, err := GenerateKey(second, second+".pub")
	if err != nil {
		t.Fatal(err)
	}
	original, _, _ := bundle(t)
	signer, err := LoadKey(first)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Directory(original, signer, statement()); err != nil {
		t.Fatal(err)
	}
	clear(signer)
	body, err := os.ReadFile(filepath.Join(original, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(first); err != nil {
		t.Fatal(err)
	}
	if _, err = LoadKey(first); err == nil {
		t.Fatal("implicit fallback signer")
	}
	if _, err = VerifyDirectory(original, old); err != nil {
		t.Fatal(err)
	}
	if _, err = VerifyDirectory(original, active); err == nil {
		t.Fatal("unauthorized attribution")
	}
	if stored, e := os.ReadFile(filepath.Join(original, FileName)); e != nil || Digest(stored) != Digest(body) {
		t.Fatal("changed historical seal")
	}
	next, _, _ := bundle(t)
	signer, err = LoadKey(second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Directory(next, signer, statement()); err != nil {
		t.Fatal(err)
	}
	if _, err = VerifyDirectory(next, active); err != nil {
		t.Fatal(err)
	}
	if _, err = VerifyDirectory(next, old); err == nil {
		t.Fatal("incorrect attribution")
	}
}
