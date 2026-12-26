//go:build linux

package ledger

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/verifier/seal"
)

func TestArchivedCatalog(t *testing.T) {
	var ref archive
	if err := json.Unmarshal(archiveJSON, &ref); err != nil {
		t.Fatal(err)
	}
	if ref.Producer != "argus-verify/0.1.0" || ref.Renderer != Version || !ref.compatible(ref.Producer) || ref.compatible("argus-verify/999") {
		t.Fatalf("incompatible reference producer or renderer: %q, %q", ref.Producer, ref.Renderer)
	}
	l, err := Build(bundles(t), trusted(t))
	if err != nil {
		t.Fatal(err)
	}
	if l.Tool != ref.Producer || len(ref.Profiles) != 22 || len(l.Entries) != len(ref.Profiles) {
		t.Fatal("archive inventory changed")
	}
	for _, e := range l.Entries {
		dir := filepath.Join(filepath.Dir(bundles(t)), e.Bundle)
		p, err := ref.historicalProfile(dir, e.Profile, l.Tool, l.Signer, e.SealSHA256)
		if err != nil || p.ID != e.Profile {
			t.Fatalf("%s: unexpected historical identity: %v", e.Profile, err)
		}
		if _, err := ref.historicalProfile(dir, e.Profile, l.Tool, l.Signer, "altered"); err == nil {
			t.Errorf("accepted a different seal under %s", e.Profile)
		}
	}
	raw, err := l.files()
	if err != nil {
		t.Fatal(err)
	}
	if seal.Digest(raw[JSONFile]) != "sha256:02255dace0f078d6f9f02d4cb5c695007590fba231c4cebc64177a4c3b5d5236" ||
		seal.Digest(raw[TextFile]) != "sha256:950e165ffab3128ae8dcc9274ea1cc246f878802aee98f6604bfa4498e89bf3b" {
		t.Fatal("reference ledger digests changed")
	}
	l.Version = "unsupported"
	dir := t.TempDir()
	if err := l.Write(dir); err == nil {
		t.Fatal("unsupported renderer was accepted")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatal("refused build changed its output directory")
	}
}

func TestMissingDifferentAndUnsafeOutputs(t *testing.T) {
	l := Ledger{Version: Version}
	dir := t.TempDir()
	if err := l.Check(filepath.Join(dir, "missing", "nested")); !errors.Is(err, ErrDifference) {
		t.Fatalf("absent destination: %v", err)
	}
	// Both files are missing. The diagnostic order must not depend on map iteration.
	for range 5 {
		err := l.Check(dir)
		if !errors.Is(err, ErrDifference) || !strings.Contains(err.Error(), JSONFile) {
			t.Fatalf("unexpected missing file diagnostic: %v", err)
		}
	}
	target := filepath.Join(dir, JSONFile)
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("check mode changed the output")
	}
	if err := l.Write(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := l.Check(dir); !errors.Is(err, ErrDifference) {
		t.Fatalf("unexpected difference diagnostic: %v", err)
	}
	other := filepath.Join(dir, TextFile)
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, other); err != nil {
		t.Fatal(err)
	}
	if err := l.Write(dir); err == nil {
		t.Fatal("write accepted a link")
	}
	if raw, err := os.ReadFile(target); err != nil || string(raw) != "keep" {
		t.Fatal("refusal overwrote previously published data")
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, target); err != nil {
		t.Fatal(err)
	}
	if err := l.Check(dir); err == nil || errors.Is(err, ErrDifference) {
		t.Fatalf("unsafe input classified as an ordinary difference: %v", err)
	}
}
