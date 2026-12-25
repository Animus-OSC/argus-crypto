//go:build linux

// Package poc runs a proof of concept with one of a few fixed test commands and
// compares its tests with what its author claims.
//
// The files become a commit of their own, with a fixed author and date, so that
// the same files always give the same commit. The profile is made from fixed
// parts: a request chooses the kind of project and names tests, and no part of
// it is ever a command. The tests are still programs of a stranger. The sandbox
// is not a boundary against a hostile one, so read a proof of concept first.
package poc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
	"github.com/Animus-OSC/argus-open/verifier/scan"
)

const (
	Version    = "argus.poc-request/v1"
	StateFile  = "anvil-state.json" // of a forge-fork
	repository = "submitted files"
	folder     = "poc"
	claims     = "claims"
	claimsFile = claims + "/CLAIMS.md"

	maxFiles = 300
	maxFile  = 4 << 20
	maxTotal = 12 << 20
	memoryMB = 512
	seconds  = 300
)

// Request is a proof of concept. Tests lists every test that will report, so
// that one which is new or gone shows; each claim names those it relies on.
type Request struct {
	Version string `json:"version"`
	Title   string `json:"title"`
	Kind    string `json:"kind"` // forge, forge-fork, cargo or go
	// Toolchain is the version of solc, Rust or Go, and empty for the default.
	Toolchain string `json:"toolchain"`
	// Chain is the chain ID that a forge-fork gives to its saved state.
	Chain  string            `json:"chain"`
	Tests  []string          `json:"tests"`
	Claims []Claim           `json:"claims"`
	Files  map[string]string `json:"files"`
}

type Claim struct {
	ID    string   `json:"id"`
	Text  string   `json:"text"`
	Tests []string `json:"tests"`
}

type kind struct {
	needs     string // a file without which the command has nothing to do
	toolchain string // its prefix in the toolchain store
	version   string
	tools     []string
	env       map[string]string
}

var kinds = map[string]kind{
	"forge":      {"foundry.toml", "solc-", "0.8.39", []string{"foundry-1.11.0"}, map[string]string{"FOUNDRY_FFI": "false", "FOUNDRY_OFFLINE": "true"}},
	"forge-fork": {"foundry.toml", "solc-", "0.8.39", []string{"foundry-1.11.0"}, map[string]string{"FOUNDRY_FFI": "false", "FOUNDRY_OFFLINE": "true"}},
	"cargo":      {"Cargo.lock", "rust-", "1.99.1", nil, nil},
	"go":         {"go.mod", "go-", "1.26.12", nil, nil},
}

var (
	pathPattern    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._@+-]*(/[A-Za-z0-9_@][A-Za-z0-9._@+-]*)*$`)
	versionPattern = regexp.MustCompile(`^[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}$`)
	chainPattern   = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)
)

// Decode reads a request. Files may be missing in it, for a caller that adds
// them from a folder.
func Decode(raw []byte) (Request, error) {
	var r Request
	if len(raw) > 2*maxTotal || !wire.Unique(raw, 6) {
		return r, errors.New("the request is not one JSON object within its limits")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&r); err != nil {
		return r, errors.New("the request has a field that is unknown or of another type")
	}
	if _, err := d.Token(); err != io.EOF {
		return r, errors.New("trailing data after the request")
	}
	return r, nil
}

// ReadFolder adds the files of a folder. It passes over names that begin with a
// dot and over links, which a request cannot hold.
func (r *Request) ReadFolder(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return errors.New("the folder of the proof of concept is unreadable")
	}
	defer root.Close()
	r.Files = map[string]string{}
	total := 0
	return fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case name != "." && strings.HasPrefix(path.Base(name), ".") && d.IsDir():
			return fs.SkipDir
		case strings.HasPrefix(path.Base(name), ".") || !d.Type().IsRegular():
			return nil
		}
		f, err := root.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		raw, err := io.ReadAll(io.LimitReader(f, maxFile+1))
		if total += len(raw); err != nil || len(raw) > maxFile || total > maxTotal || len(r.Files) >= maxFiles {
			return fmt.Errorf("a proof of concept has at most %d files of up to %d MB, and %d MB in all: %s", maxFiles, maxFile>>20, maxTotal>>20, name)
		}
		r.Files[name] = string(raw)
		return nil
	})
}

// Check applies the limits. The profile that follows is checked again as one.
func (r Request) Check() error {
	k, ok := kinds[r.Kind]
	total := 0
	switch {
	case r.Version != Version || !ok || !wire.Text(r.Title, 200):
		return fmt.Errorf("a request needs the version %s, a title and a kind: %s", Version, strings.Join(slices.Sorted(maps.Keys(kinds)), ", "))
	case r.Toolchain != "" && !versionPattern.MatchString(r.Toolchain):
		return errors.New("a toolchain is a version such as " + k.version)
	case (r.Kind == "forge-fork") != chainPattern.MatchString(r.Chain):
		return errors.New("a chain ID belongs to a forge-fork, and only there")
	case len(r.Claims) == 0 || len(r.Claims) > 20 || len(r.Tests) == 0:
		return errors.New("a request needs between 1 and 20 claims and the names of all its tests")
	case len(r.Files) == 0 || len(r.Files) > maxFiles || r.Files[k.needs] == "":
		return fmt.Errorf("a request of this kind needs between 1 and %d files, among them %s", maxFiles, k.needs)
	case (r.Kind == "forge-fork") != (r.Files[StateFile] != ""):
		return errors.New("a forge-fork, and only that, needs the saved state " + StateFile)
	}
	for name, text := range r.Files {
		if total += len(text); len(name) > 200 || !pathPattern.MatchString(name) || path.Clean(name) != name || len(text) > maxFile || total > maxTotal || !utf8.ValidString(text) {
			return fmt.Errorf("the file %.80q has a name, size or encoding that is not allowed", name)
		}
	}
	for _, c := range r.Claims {
		if !wire.Text(c.Text, 1000) || len(c.Tests) == 0 {
			return errors.New("a claim needs its words and the tests that show it")
		}
	}
	return nil
}

// Run imports the files, makes their profile and executes it.
func Run(ctx context.Context, r Request, c runner.Config) (out runner.Outcome, err error) {
	if err := r.Check(); err != nil {
		return out, err
	}
	if !filepath.IsAbs(c.Scratch) || !localio.PlainDir(c.Scratch) {
		return out, errors.New("the scratch folder is not an absolute path to a plain folder")
	}
	dir, err := os.MkdirTemp(c.Scratch, "argus-poc-")
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	commit, trees, err := r.commit(ctx, dir, c.Root)
	if err != nil {
		return out, err
	}
	files, err := os.OpenRoot(filepath.Join(dir, folder))
	if err != nil {
		return out, err
	}
	defer files.Close()
	found, err := scan.Tree(files.FS())
	if err != nil {
		return out, err
	}
	p := r.profile(commit, trees, found.Hits)
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return out, err
	}
	if p, err = catalog.Decode(raw); err != nil {
		return out, err
	}
	c.Repository = dir
	return runner.Execute(ctx, p, raw, c)
}

// text is the file that holds the claims, one to a line.
func (r Request) text() string {
	var b strings.Builder
	for _, c := range r.Claims {
		b.WriteString("- " + c.ID + ": " + c.Text + "\n")
	}
	return b.String()
}

const importer = `set -e
git init -q --object-format=sha1 -b main . && git add -A && git -c commit.gpgSign=false -c core.hooksPath=/dev/null commit -q -m "submitted files"
git rev-parse HEAD HEAD:poc HEAD:claims`

func (r Request) commit(ctx context.Context, dir, root string) (string, map[string]string, error) {
	files := map[string]string{claimsFile: r.text()}
	for name, text := range r.Files {
		files[folder+"/"+name] = text
	}
	for name, text := range files {
		at := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(at), 0700); err != nil {
			return "", nil, errors.New("two files of the request have clashing names")
		}
		if err := os.WriteFile(at, []byte(text), 0600); err != nil {
			return "", nil, errors.New("two files of the request have clashing names")
		}
	}
	x, err := sandbox.Run(ctx, sandbox.Spec{Root: root, Dir: "/work", Binds: []sandbox.Bind{{Host: dir, Guest: "/work", Write: true}}, Wall: time.Minute, MaxOutput: 4096, Argv: []string{"/usr/bin/bash", "-c", importer},
		Env: []string{"PATH=/usr/bin:/bin", "HOME=/nonexistent", "LC_ALL=C.UTF-8", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=Argus PoC", "GIT_AUTHOR_EMAIL=poc@example.invalid",
			"GIT_COMMITTER_NAME=Argus PoC", "GIT_COMMITTER_EMAIL=poc@example.invalid", "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z"}})
	if err != nil {
		return "", nil, err
	}
	ids := strings.Fields(string(x.Stdout))
	if x.Uncertain || x.ExitCode != 0 || len(ids) != 3 {
		return "", nil, errors.New("the files could not be recorded as a commit: " + sandbox.Brief(x.Stderr))
	}
	return ids[0], map[string]string{folder: ids[1], claims: ids[2]}, nil
}

// cheats says what a test did that nobody on the chain could do.
var cheats = map[string]string{
	"state cheat":   "the tests write balances, storage, code or answers of contracts directly. Check that an attacker could reach that state",
	"account cheat": "the tests act as accounts or give them ether. Check that the attacker needs no account of others and that the sums are realistic",
	"vm.assume":     "the tests pass over inputs that do not meet a condition",
	"vm.skip":       "a test can skip itself",
}

// profile maps each claim to its tests. Whatever the scan of the files finds is
// listed as an exemption that the author of the request did not name.
func (r Request) profile(commit string, trees map[string]string, hits []scan.Hit) catalog.Profile {
	k := kinds[r.Kind]
	version := r.Toolchain
	if version == "" {
		version = k.version
	}
	env := maps.Clone(k.env)
	if env == nil {
		env = map[string]string{}
	}
	if k.toolchain == "solc-" {
		env["FOUNDRY_SOLC"] = "/opt/solc-" + version + "/bin/solc"
	}
	args := []string{}
	if r.Chain != "" {
		args = append(args, r.Chain)
	}
	p := catalog.Profile{Version: catalog.Version, ID: "poc/" + r.Kind + "/" + commit[:16], Title: r.Title, Repository: repository, Commit: commit, Folder: folder, Trees: trees,
		Runner: catalog.Runner{Kind: r.Kind, Args: args, Umbrella: []string{}, Tools: append(slices.Clone(k.tools), k.toolchain+version), Env: env, Processor: []string{}, MemoryMB: memoryMB, WallSeconds: seconds, Jobs: 1},
		Stages: []catalog.Stage{}, ScanSkip: []string{}, Rules: []gap.Rule{}, Claims: []gap.Claim{}, Exemptions: []gap.Exemption{},
		Notes: []string{"This profile was made from a request. Its claims and their tests are the author's. A pass shows that the tests ran and passed twice, not that they show what the claim says: read them."}}
	for _, name := range r.Tests {
		p.Stages = append(p.Stages, catalog.Stage{Name: name, Kind: "unit"})
	}
	for i, c := range r.Claims {
		claim := gap.Claim{ID: c.ID, Quote: gap.Quote{File: claimsFile, Line: i + 1, Text: c.Text}, Headline: true, Support: gap.ByCheck}
		for _, name := range c.Tests {
			claim.Evidence = append(claim.Evidence, "stage:"+name)
		}
		p.Claims = append(p.Claims, claim)
	}
	if r.Kind == "forge-fork" {
		p.Exemptions = append(p.Exemptions, gap.Exemption{Kind: "supplied-state", Origin: "catalog", Where: StateFile, Count: 1,
			Detail: "the saved state of chain " + r.Chain + " came with the request and was not compared with the chain"})
	}
	type group struct {
		class scan.Class
		word  string
	}
	count, where := map[group]int{}, map[group][]string{}
	for _, h := range hits {
		if g := (group{h.Class, h.Word}); h.Class.Gating() {
			count[g]++
			if !slices.Contains(where[g], h.Path) {
				where[g] = append(where[g], h.Path)
			}
		}
	}
	for g, n := range count {
		detail := cheats[g.word]
		if detail == "" {
			detail = g.word + ": it can weaken what a passing test shows"
		}
		files := strings.Join(where[g], ", ")
		p.Rules = append(p.Rules, gap.Rule{Class: g.class, Word: g.word, Count: n, Reason: "it is listed as an exemption"})
		p.Exemptions = append(p.Exemptions, gap.Exemption{Kind: string(g.class), Origin: "catalog", Where: files[:min(len(files), 300)], Detail: detail, Count: n})
	}
	slices.SortFunc(p.Rules, func(a, b gap.Rule) int { return strings.Compare(string(a.Class)+a.Word, string(b.Class)+b.Word) })
	slices.SortFunc(p.Exemptions, func(a, b gap.Exemption) int { return strings.Compare(a.Kind+a.Detail, b.Kind+b.Detail) })
	return p
}
