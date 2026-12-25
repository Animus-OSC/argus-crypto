//go:build linux

package ledger

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const published = "../../ledger"

func trusted(t *testing.T) ed25519.PublicKey {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(published, "ledger.pub"))
	if err != nil {
		t.Fatal(err)
	}
	key, err := seal.ParsePublicKey(raw)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func bundles(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join(published, "bundles"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// The published ledger has to follow from its bundles, byte for byte.
func TestPublishedLedger(t *testing.T) {
	l, err := Build(bundles(t), trusted(t))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(bundles(t))
	if err := l.Check(dir); err != nil {
		t.Fatal(err)
	}
	for _, e := range l.Entries {
		clean := e.Audit == audit.Pass && len(e.Exemptions) == 0 && len(e.Missing) == 0
		for _, c := range e.Claims {
			clean = clean && (c.Status == gap.Checked || !c.Headline)
		}
		if e.Verdict == gap.Verified && !clean {
			t.Errorf("%s is VERIFIED and leaves something out", e.Profile)
		}
		if e.Verdict != gap.Verified && len(e.Reasons) == 0 {
			t.Errorf("%s gives no reason for %s", e.Profile, e.Verdict)
		}
		if e.Receipt == (e.Verdict == gap.EnvironmentMissing && len(e.Checks) == 0) {
			t.Errorf("%s: receipt %v with %d checks", e.Profile, e.Receipt, len(e.Checks))
		}
	}
	out := t.TempDir()
	if err := l.Write(out); err != nil {
		t.Fatal(err)
	}
	if err := l.Check(out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{JSONFile, TextFile} {
		raw, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, name), bytes.Replace(raw, []byte("INCOMPLETE"), []byte("VERIFIED"), 1), 0600); err != nil {
			t.Fatal(err)
		}
		if l.Check(out) == nil {
			t.Errorf("a changed %s was accepted", name)
		}
		if err := os.WriteFile(filepath.Join(out, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// One bad bundle spoils the ledger: an entry is never left out in silence.
func TestRefusals(t *testing.T) {
	list, err := os.ReadDir(bundles(t))
	if err != nil || len(list) < 2 {
		t.Fatal("too few bundles")
	}
	first, second := list[0].Name(), list[1].Name()
	other, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		change func(dir string) error
		key    ed25519.PublicKey
		want   string
	}{
		"nothing":     {func(string) error { return nil }, trusted(t), ""},
		"another key": {func(string) error { return nil }, other, "another key"},
		"a changed verdict": {func(dir string) error {
			at := filepath.Join(dir, first, "assessment.json")
			raw, err := os.ReadFile(at)
			if err != nil {
				return err
			}
			return os.WriteFile(at, regexp.MustCompile(`"verdict": "[A-Z_]+"`).ReplaceAll(raw, []byte(`"verdict": "VERIFIED"`)), 0600)
		}, trusted(t), first},
		"a removed file": {func(dir string) error { return os.Remove(filepath.Join(dir, second, "results.json")) }, trusted(t), second},
		"an extra file":  {func(dir string) error { return os.WriteFile(filepath.Join(dir, second, "note.txt"), nil, 0600) }, trusted(t), second},
		"a loose file":   {func(dir string) error { return os.WriteFile(filepath.Join(dir, "note.txt"), nil, 0600) }, trusted(t), "not a bundle"},
		"the same run twice": {func(dir string) error {
			return os.CopyFS(filepath.Join(dir, "zz"), os.DirFS(filepath.Join(dir, first)))
		}, trusted(t), "same profile"},
		"no bundle": {func(dir string) error {
			if err := os.RemoveAll(filepath.Join(dir, first)); err != nil {
				return err
			}
			return os.RemoveAll(filepath.Join(dir, second))
		}, trusted(t), "no bundles"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for _, bundle := range []string{first, second} {
				if err := os.CopyFS(filepath.Join(dir, bundle), os.DirFS(filepath.Join(bundles(t), bundle))); err != nil {
					t.Fatal(err)
				}
			}
			if err := c.change(dir); err != nil {
				t.Fatal(err)
			}
			l, err := Build(dir, c.key)
			if c.want == "" {
				if err != nil || len(l.Entries) != 2 {
					t.Fatalf("%d entries, %v", len(l.Entries), err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want something with %q", err, c.want)
			}
		})
	}
}

// Text from a note or a sandbox must not leave its place in the document.
func TestHostileText(t *testing.T) {
	const evil = "x | y <script>alert(1)</script> [z](https://evil.example) `code`\n\n# Heading @someone \\| end"
	l := Ledger{Repository: "https://example.invalid/r", Commit: strings.Repeat("a", 40), Signer: "k", Entries: []Entry{{Profile: "a/b", Title: evil, Verdict: gap.Failed, Folder: "f", Bundle: "bundles/b", Processor: evil, Reasons: []string{evil}, Problem: evil, Notes: []string{evil},
		Claims:     []Claim{{ClaimResult: gap.ClaimResult{ID: "c", Headline: true, Status: gap.Broken, Detail: evil}, Quote: gap.Quote{File: "f", Line: 1, Text: evil}}},
		Exemptions: []gap.Exemption{{Kind: evil, Where: evil, Detail: evil, Count: 1}}}}}
	text := string(l.Markdown())
	for _, bad := range []string{"<script", "script>", " [z", "z](", "\n# Heading", "@someone", " `code`"} {
		if strings.Contains(text, bad) {
			t.Errorf("%q got through", bad)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if want := strings.Count(line, "|") - strings.Count(line, `\|`); strings.HasPrefix(line, "|") && (want < 4 || want > 8) {
			t.Errorf("%d cells: %s", want-1, line)
		}
	}
	raw, err := json.Marshal(l)
	if err != nil || bytes.Contains(raw, []byte("<script>")) {
		t.Error("the JSON holds markup")
	}
}
