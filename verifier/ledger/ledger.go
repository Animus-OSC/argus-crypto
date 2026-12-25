//go:build linux

// Package ledger lists sealed bundles. It holds no judgement of its own: each
// entry is computed again from a bundle whose seal and evidence were checked.
package ledger

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/harness"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const (
	Version  = "argus.crypto-ledger/v1"
	JSONFile = "ledger.json"
	TextFile = "LEDGER.md"
)

// Claim joins the words of the note with what this run says about them.
type Claim struct {
	gap.ClaimResult
	Quote  gap.Quote   `json:"quote"`
	Limit  *gap.Quote  `json:"limit"`
	Source gap.Support `json:"support"`
}

type Entry struct {
	Profile    string          `json:"profile"`
	Title      string          `json:"title"`
	Folder     string          `json:"folder"`
	Bundle     string          `json:"bundle"`
	RunID      string          `json:"run_id"`
	SealSHA256 string          `json:"seal_sha256"` // of the file seal.json
	SealedAt   string          `json:"sealed_at"`
	Verdict    gap.Verdict     `json:"verdict"`
	Audit      audit.State     `json:"audit"`
	Seconds    float64         `json:"seconds"`
	Processor  string          `json:"processor"`
	Receipt    bool            `json:"receipt"` // whether the harness ran to its end
	Reasons    []string        `json:"reasons"`
	Claims     []Claim         `json:"claims"`
	Exemptions []gap.Exemption `json:"exemptions"`
	Missing    []gap.Missing   `json:"missing"`
	Checks     []harness.Check `json:"checks"`
	Theorems   int             `json:"theorems"`
	Problem    string          `json:"problem"`
	Notes      []string        `json:"notes"`
	Reproduce  string          `json:"reproduce"`
}

type Ledger struct {
	Version     string  `json:"version"`
	Repository  string  `json:"repository"`
	Commit      string  `json:"commit"`
	Signer      string  `json:"signer"`
	Tool        string  `json:"tool"`
	Entries     []Entry `json:"entries"`
	Limitations string  `json:"limitations"`
}

const limitations = "Each entry is one run on one machine. The seal binds the files of a bundle to its signer. It does not prove that the run took place: run it again to check. The claims were selected, quoted and mapped to checks with the help of Claude, a model of the same family that wrote the notes, so this is not an independent review, and a claim may be mapped wrongly. No entry judges the research itself."

// Build reads every bundle of a folder and refuses the whole ledger if one of
// them does not verify under the trusted key.
func Build(dir string, trusted ed25519.PublicKey) (Ledger, error) {
	l := Ledger{Version: Version, Signer: seal.KeyID(trusted), Tool: runner.ToolName + "/" + runner.ToolVersion, Entries: []Entry{}, Limitations: limitations}
	list, err := os.ReadDir(dir)
	if err != nil {
		return l, errors.New("the folder of bundles is unreadable")
	}
	seen := map[string]string{}
	for _, d := range list {
		if !d.IsDir() {
			return l, fmt.Errorf("%s is not a bundle", d.Name())
		}
		e, p, err := entry(filepath.Join(dir, d.Name()), trusted)
		if err != nil {
			return l, fmt.Errorf("%s: %w", d.Name(), err)
		}
		if other, ok := seen[p.ID]; ok {
			return l, fmt.Errorf("%s and %s are runs of the same profile", other, d.Name())
		}
		seen[p.ID] = d.Name()
		if l.Commit == "" {
			l.Repository, l.Commit = p.Repository, p.Commit
		}
		if l.Repository != p.Repository || l.Commit != p.Commit {
			return l, fmt.Errorf("%s belongs to another commit", d.Name())
		}
		l.Entries = append(l.Entries, e)
	}
	if len(l.Entries) == 0 {
		return l, errors.New("no bundles")
	}
	slices.SortFunc(l.Entries, func(a, b Entry) int { return strings.Compare(a.Profile, b.Profile) })
	return l, nil
}

func entry(dir string, trusted ed25519.PublicKey) (Entry, catalog.Profile, error) {
	a, known, err := runner.Verify(dir, trusted)
	if err != nil {
		return Entry{}, catalog.Profile{}, err
	}
	if !known {
		return Entry{}, catalog.Profile{}, errors.New("its profile is not one of this build")
	}
	p, _, err := catalog.Get(a.Profile)
	if err != nil {
		return Entry{}, p, err
	}
	raw, err := localio.Read(filepath.Join(dir, seal.FileName), 1<<20)
	if err != nil {
		return Entry{}, p, err
	}
	envelope, err := seal.Decode(raw)
	if err != nil {
		return Entry{}, p, err
	}
	e := Entry{Profile: p.ID, Title: p.Title, Folder: p.Folder, Bundle: "bundles/" + filepath.Base(dir), RunID: a.RunID, SealSHA256: seal.Digest(raw), SealedAt: envelope.Statement.SealedAt, Verdict: a.Verdict, Audit: a.Audit,
		Seconds: a.Seconds, Processor: a.Processor, Reasons: a.Reasons, Claims: []Claim{}, Exemptions: a.Exemptions, Missing: a.Missing, Checks: a.Checks, Theorems: len(a.Theorems), Problem: a.Problem, Notes: p.Notes,
		Reproduce: "ledger/reproduce.sh " + p.ID}
	for _, f := range envelope.Statement.Artifacts {
		e.Receipt = e.Receipt || f.Path == "crypto-receipt.json"
	}
	for i, c := range a.Claims {
		e.Claims = append(e.Claims, Claim{ClaimResult: c, Quote: p.Claims[i].Quote, Limit: p.Claims[i].Limit, Source: p.Claims[i].Support})
	}
	return e, p, nil
}

func (l Ledger) files() (map[string][]byte, error) {
	raw, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return nil, err
	}
	return map[string][]byte{JSONFile: append(raw, '\n'), TextFile: l.Markdown()}, nil
}

// Check compares the published files with what the bundles give now.
func (l Ledger) Check(dir string) error {
	files, err := l.files()
	if err != nil {
		return err
	}
	for name, want := range files {
		have, err := localio.Read(filepath.Join(dir, name), 32<<20)
		if err != nil {
			return err
		}
		if !bytes.Equal(have, want) {
			return fmt.Errorf("%s does not follow from the bundles", name)
		}
	}
	return nil
}

// Write replaces the two files of the ledger, which hold nothing of their own.
func (l Ledger) Write(dir string) error {
	files, err := l.files()
	if err != nil {
		return err
	}
	for name, raw := range files {
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			return err
		}
	}
	return nil
}
