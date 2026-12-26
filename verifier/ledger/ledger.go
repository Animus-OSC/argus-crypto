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
	l := Ledger{Version: Version, Signer: seal.KeyID(trusted), Entries: []Entry{}, Limitations: limitations}
	var ref archive
	if err := json.Unmarshal(archiveJSON, &ref); err != nil {
		return l, fmt.Errorf("invalid embedded ledger reference: %w", err)
	}
	if ref.Renderer != Version {
		return l, fmt.Errorf("unsupported archived renderer %q", ref.Renderer)
	}
	list, err := os.ReadDir(dir)
	if err != nil {
		return l, errors.New("the folder of bundles is unreadable")
	}
	seen := map[string]string{}
	for _, d := range list {
		if !d.IsDir() {
			return l, fmt.Errorf("%s is not a bundle", d.Name())
		}
		e, p, producer, err := ref.entry(filepath.Join(dir, d.Name()), trusted, l.Signer)
		if err != nil {
			return l, fmt.Errorf("%s: %w", d.Name(), err)
		}
		if other, ok := seen[p.ID]; ok {
			return l, fmt.Errorf("%s and %s are runs of the same profile", other, d.Name())
		}
		seen[p.ID] = d.Name()
		if l.Commit == "" {
			l.Repository, l.Commit, l.Tool = p.Repository, p.Commit, producer
		}
		if l.Tool != producer {
			return l, fmt.Errorf("%s belongs to another producer %q", d.Name(), producer)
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

func (ref archive) entry(dir string, trusted ed25519.PublicKey, signer string) (Entry, catalog.Profile, string, error) {
	a, known, err := runner.Verify(dir, trusted)
	if err != nil {
		return Entry{}, catalog.Profile{}, "", err
	}
	raw, err := localio.Read(filepath.Join(dir, seal.FileName), 1<<20)
	if err != nil {
		return Entry{}, catalog.Profile{}, "", err
	}
	envelope, err := seal.Decode(raw)
	if err != nil {
		return Entry{}, catalog.Profile{}, "", err
	}
	producer := envelope.Statement.Tool
	if !ref.compatible(producer) {
		return Entry{}, catalog.Profile{}, "", fmt.Errorf("unsupported producer %q for %s", producer, Version)
	}
	var p catalog.Profile
	if known {
		p, _, err = catalog.Get(a.Profile)
	} else {
		p, err = ref.historicalProfile(dir, a.Profile, producer, signer, seal.Digest(raw))
	}
	if err != nil {
		return Entry{}, p, "", err
	}
	if len(a.Claims) != len(p.Claims) {
		return Entry{}, p, "", errors.New("claim inventory differs from the profile")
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
	return e, p, producer, nil
}

func (l Ledger) files() (map[string][]byte, error) {
	if l.Version != Version {
		return nil, fmt.Errorf("unsupported ledger renderer %q", l.Version)
	}
	raw, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return nil, err
	}
	return map[string][]byte{JSONFile: append(raw, '\n'), TextFile: l.Markdown()}, nil
}

// ErrDifference identifies a missing or different generated file. Unreadable
// inputs and unsafe paths are errors of a different kind.
var ErrDifference = errors.New("ledger differs")

// Check compares the published files with what the bundles give now.
func (l Ledger) Check(dir string) error {
	files, err := l.files()
	if err != nil {
		return err
	}
	if !localio.PlainDir(dir) {
		// A new destination can be missing at several levels. Distinguish
		// that case from a non-directory, unreadable or linked ancestor.
		if dir != "" && filepath.Clean(dir) == dir {
			parent := dir
			for {
				if _, err := os.Lstat(parent); !errors.Is(err, os.ErrNotExist) {
					break
				}
				parent = filepath.Dir(parent)
			}
			if parent != dir && localio.PlainDir(parent) {
				return fmt.Errorf("%s is missing: %w", filepath.Join(dir, JSONFile), ErrDifference)
			}
		}
		return fmt.Errorf("expected a plain output directory %q", dir)
	}
	for _, name := range []string{JSONFile, TextFile} {
		want := files[name]
		if _, err := os.Lstat(filepath.Join(dir, name)); errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%s is missing: %w", name, ErrDifference)
		} else if err != nil {
			return err
		}
		have, err := localio.Read(filepath.Join(dir, name), 32<<20)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if !bytes.Equal(have, want) {
			return fmt.Errorf("%s does not follow from the bundles: %w", name, ErrDifference)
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
	if !localio.PlainDir(dir) {
		return fmt.Errorf("expected an existing plain output directory %q", dir)
	}
	// Stage both files before replacing either. This local export assumes
	// exclusive access. Publish a verified directory for concurrent readers.
	stage, err := os.MkdirTemp(dir, ".ledger-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	names := []string{JSONFile, TextFile}
	for _, name := range names {
		if info, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("%s is not a regular file", name)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := localio.Publish(filepath.Join(stage, name), files[name]); err != nil {
			return err
		}
	}
	if err := l.Check(stage); err != nil {
		return err
	}
	for _, name := range names {
		if err := os.Rename(filepath.Join(stage, name), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}
