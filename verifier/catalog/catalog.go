// Package catalog holds the closed list of reviewed profiles.
//
// A profile fixes the source (commit and Git trees), the runner with its
// arguments, the checks that have to be reported and the claims that they
// decide. A caller chooses a profile by name and can add nothing to it: there
// is no path for a command from a request, a project or a model.
package catalog

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/harness"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const Version = "argus.crypto-profile/v1"

// Runner is one of a fixed set of programs with fixed arguments.
type Runner struct {
	// Kind: check-sh, steps, lean, script, forge, forge-fork, cargo or go.
	Kind string `json:"kind"`
	// Level of a check.sh.
	Level string `json:"level"`
	// Args follow the level of a check.sh that takes the names of its parts.
	// Those of a forge-fork are one: the chain ID of its saved state.
	Args []string `json:"args"`
	// Project of the Lean checker of note 000017.
	Project string `json:"project"`
	// Umbrella replaces Mathlib's umbrella module by one that imports only
	// these official modules, where memory does not suffice for all of Mathlib.
	Umbrella []string `json:"umbrella"`
	// Script is a reviewed file of this catalog. It is what a "script" runner
	// executes. Any other runner is followed by it: it then recounts numbers
	// of the note from the pinned files, and reports recount/NAME for each.
	Script       string `json:"script"`
	ScriptSHA256 string `json:"script_sha256"`
	// Tools are folders of the toolchain store, mounted at /opt/NAME.
	Tools []string `json:"tools"`
	// Env holds settings that the harness reads, beyond those of the runner.
	Env         map[string]string `json:"env"`
	Processor   []string          `json:"processor"` // features that /proc/cpuinfo has to list
	MemoryMB    int               `json:"memory_mb"`
	Processes   int               `json:"processes,omitempty"` // and threads that have to fit at once, if it is thousands
	WallSeconds int               `json:"wall_seconds"`
	Jobs        int               `json:"jobs"`
}

type Stage struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // of argus.audit-plan/v1
}

type Profile struct {
	Version    string `json:"version"`
	ID         string `json:"id"`
	Title      string `json:"title"`
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	// Folder is copied for the run. Trees gives the Git tree of it and of each
	// other folder that the checks read.
	Folder     string            `json:"folder"`
	Trees      map[string]string `json:"trees"`
	Runner     Runner            `json:"runner"`
	Stages     []Stage           `json:"stages"`
	ScanSkip   []string          `json:"scan_skip"`
	Rules      []gap.Rule        `json:"rules"`
	Claims     []gap.Claim       `json:"claims"`
	Exemptions []gap.Exemption   `json:"exemptions"`
	// Notes are remarks for the reader of a report. They decide nothing.
	Notes []string `json:"notes"`
}

//go:embed profiles scripts
var files embed.FS

var (
	idPattern     = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,40}/[a-z0-9][a-z0-9.-]{0,60}(/[a-z0-9][a-z0-9.-]{0,40})?$`)
	treePattern   = regexp.MustCompile(`^[0-9a-f]{40}$`)
	folderPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(/[A-Za-z0-9][A-Za-z0-9._-]*)*$`)
	toolPattern   = regexp.MustCompile(`^[a-z][a-z0-9.-]{0,60}$`)
	modulePattern = regexp.MustCompile(`^Mathlib(\.[A-Za-z0-9_]+)+$`)
	namePattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,80}$`)
	claimPattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,60}$`)
	flagPattern   = regexp.MustCompile(`^[a-z0-9_]{1,30}$`)
	scriptPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,40}\.(py|sh)$`)
	digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	argPattern    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_]{0,40}$`)
	chainPattern  = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)
	envPattern    = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,40}$`)
	valuePattern  = regexp.MustCompile(`^[A-Za-z0-9./_=,+-]{1,200}$`)
	reservedEnv   = []string{"PATH", "HOME", "LC_ALL", "JOBS", "PYTHONDONTWRITEBYTECODE", "CARGO_HOME", "CARGO_NET_OFFLINE", "MATHLIB", "OUT", "GOPROXY", "GOTOOLCHAIN", "GOFLAGS", "GOCACHE", "GOPATH"}
	stageKinds    = []string{"build", "static", "unit", "integration", "security", "ml", "e2e", "userspace", "custom"}
	runners       = []string{"check-sh", "steps", "lean", "script", "forge", "forge-fork", "cargo", "go"}
	levels        = []string{"quick", "one", "full", "mutants", "timing"}
)

// Own are the stages that every plan holds besides those of the harness.
var Own = []Stage{{"source-pin", "static"}, {"sandbox-controls", "security"}, {"proof-scan", "static"}, {"claim-map", "static"}, {"harness-inventory", "static"}}

const maxStages = 64 // of argus.audit-plan/v1

// Decode reads and checks a profile. Every field has to be present.
func Decode(raw []byte) (Profile, error) {
	var p Profile
	if len(raw) == 0 || len(raw) > 256<<10 || !wire.Unique(raw, 12) {
		return p, errors.New("invalid profile encoding")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return p, fmt.Errorf("invalid profile: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return p, errors.New("trailing data after the profile")
	}
	return p, p.check()
}

func (p Profile) check() error {
	fail := func(format string, args ...any) error {
		return fmt.Errorf("profile %q: "+format, append([]any{p.ID}, args...)...)
	}
	r := p.Runner
	switch {
	case p.Version != Version || !idPattern.MatchString(p.ID) || !wire.Text(p.Title, 200) || !wire.Text(p.Repository, 200):
		return fail("invalid version, name or title")
	case !treePattern.MatchString(p.Commit) || !folderPattern.MatchString(p.Folder) || p.Trees[p.Folder] == "":
		return fail("the source is not pinned")
	case !slices.Contains(runners, r.Kind):
		return fail("unknown runner")
	case (r.Kind == "check-sh" || r.Kind == "steps") != slices.Contains(levels, r.Level):
		return fail("a level belongs to check.sh, and only there")
	case (r.Kind == "lean") != namePattern.MatchString(r.Project) || (r.Kind != "lean" && len(r.Umbrella) > 0):
		return fail("a project belongs to the Lean checker, and only there")
	case r.Kind == "script" && r.Script == "":
		return fail("the runner needs a script")
	case r.Script != "" && (!scriptPattern.MatchString(r.Script) || !digestPattern.MatchString(r.ScriptSHA256)) || r.Script == "" && r.ScriptSHA256 != "":
		return fail("the script is not pinned")
	case r.MemoryMB < 64 || r.MemoryMB > 1<<20 || r.Processes < 0 || r.Processes > 1<<20 || r.WallSeconds < 1 || r.WallSeconds > 14*24*3600 || r.Jobs < 1 || r.Jobs > 256:
		return fail("limits are out of range")
	case len(p.Stages) == 0 || len(p.Stages)+len(Own) > maxStages:
		return fail("a plan holds between 1 and %d checks", maxStages-len(Own))
	}
	for folder, tree := range p.Trees {
		if !folderPattern.MatchString(folder) || !treePattern.MatchString(tree) {
			return fail("invalid tree of %q", folder)
		}
	}
	for _, name := range r.Tools {
		if !toolPattern.MatchString(name) {
			return fail("invalid tool %q", name)
		}
	}
	for _, name := range r.Processor {
		if !flagPattern.MatchString(name) {
			return fail("invalid processor feature %q", name)
		}
	}
	for _, name := range r.Args {
		if r.Kind == "check-sh" && !argPattern.MatchString(name) || r.Kind == "forge-fork" && !chainPattern.MatchString(name) || r.Kind != "check-sh" && r.Kind != "forge-fork" {
			return fail("invalid argument %q", name)
		}
	}
	if r.Kind == "forge-fork" && len(r.Args) != 1 {
		return fail("a fork needs the ID of its chain")
	}
	for name, value := range r.Env {
		if !envPattern.MatchString(name) || slices.Contains(reservedEnv, name) || strings.HasPrefix(name, "LD_") || !valuePattern.MatchString(value) {
			return fail("invalid setting %q", name)
		}
	}
	for _, name := range r.Umbrella {
		if !modulePattern.MatchString(name) {
			return fail("%q is not a module of Mathlib", name)
		}
	}
	ids, names := map[string]bool{}, map[string]bool{}
	for _, s := range Own {
		ids[s.Name] = true
	}
	for _, s := range p.Stages {
		id := harness.StageID("check/" + s.Name)
		if !wire.Text(s.Name, 256) || !slices.Contains(stageKinds, s.Kind) || ids[id] {
			return fail("invalid or repeated check %q", s.Name)
		}
		if strings.HasPrefix(s.Name, RecountPrefix) && r.Script == "" {
			return fail("only a reviewed script recounts")
		}
		ids[id], names[s.Name] = true, true
	}
	seen := map[string]bool{}
	for _, c := range p.Claims {
		if !claimPattern.MatchString(c.ID) || seen[c.ID] {
			return fail("invalid or repeated claim %q", c.ID)
		}
		seen[c.ID] = true
		if err := quote(c.Quote); err != nil {
			return fail("claim %s: %v", c.ID, err)
		}
		if c.Limit != nil {
			if err := quote(*c.Limit); err != nil {
				return fail("limit of claim %s: %v", c.ID, err)
			}
		}
		switch c.Support {
		case gap.ByCheck:
			if len(c.Evidence) == 0 {
				return fail("claim %s names no evidence", c.ID)
			}
		case gap.ByRecord, gap.Unformalized:
			if !wire.Text(c.Gap, 1000) {
				return fail("claim %s does not say what is open", c.ID)
			}
		default:
			return fail("claim %s has an unknown support", c.ID)
		}
		for _, e := range c.Evidence {
			kind, name, _ := strings.Cut(e, ":")
			known := kind == "theorem" && r.Kind == "lean" && name != "" || kind == "stage" && names[name] || kind == "recount" && names["recount/"+name]
			if !known {
				return fail("claim %s names the unknown evidence %q", c.ID, e)
			}
		}
	}
	for _, rule := range p.Rules {
		if rule.Count < 1 || !wire.Text(rule.Reason, 500) || !wire.Text(rule.Word, 60) {
			return fail("a rule needs a word, a count and a reason")
		}
	}
	for _, e := range p.Exemptions {
		if !wire.Text(e.Kind, 60) || !wire.Text(e.Detail, 1000) || !wire.Text(e.Where, 300) || e.Origin != "catalog" || e.Count < 1 {
			return fail("invalid exemption %q", e.Kind)
		}
	}
	for _, n := range p.Notes {
		if !wire.Text(n, 2000) {
			return fail("invalid note")
		}
	}
	return nil
}

func quote(q gap.Quote) error {
	if !folderPattern.MatchString(q.File) || q.Line < 1 || !wire.Text(q.Text, 1200) {
		return errors.New("a quote needs a file, a line and its words")
	}
	return nil
}

// RecountPrefix begins the names of checks that only a reviewed script reports.
const RecountPrefix = "recount/"

// Recounts tells whether a reviewed script follows the note's own harness.
func (p Profile) Recounts() bool { return p.Runner.Script != "" && p.Runner.Kind != "script" }

// Names lists the checks that the harness has to report.
func (p Profile) Names() []string {
	names := make([]string, len(p.Stages))
	for i, s := range p.Stages {
		names[i] = s.Name
	}
	return names
}

// Script returns a reviewed file of the catalog.
func Script(name string) ([]byte, error) {
	if !scriptPattern.MatchString(name) {
		return nil, errors.New("invalid script name")
	}
	raw, err := files.ReadFile("scripts/" + name)
	if err != nil {
		return nil, fmt.Errorf("no script %q", name)
	}
	return raw, nil
}

var load = sync.OnceValues(func() (map[string][]byte, error) {
	all := map[string][]byte{}
	err := fs.WalkDir(files, "profiles", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(name) != ".json" {
			return err
		}
		raw, err := files.ReadFile(name)
		if err != nil {
			return err
		}
		p, err := Decode(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if _, ok := all[p.ID]; ok {
			return fmt.Errorf("%s: the profile %s exists twice", name, p.ID)
		}
		if p.Runner.Script != "" {
			script, err := Script(p.Runner.Script)
			if err != nil || seal.Digest(script) != p.Runner.ScriptSHA256 {
				return fmt.Errorf("%s: its script is not the reviewed one", name)
			}
		}
		all[p.ID] = raw
		return nil
	})
	return all, err
})

// Get returns a profile with its exact text.
func Get(id string) (Profile, []byte, error) {
	all, err := load()
	if err != nil {
		return Profile{}, nil, err
	}
	raw, ok := all[id]
	if !ok {
		return Profile{}, nil, fmt.Errorf("no profile %q", id)
	}
	// Maps and slices inside Profile are mutable. Never share their storage
	// between callers or with the embedded inventory.
	p, err := Decode(raw)
	return p, bytes.Clone(raw), err
}

// IDs lists the profiles in order.
func IDs() ([]string, error) {
	all, err := load()
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(all))
	for id := range all {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids, nil
}

// Known reports whether raw is, byte for byte, a profile of this build.
func Known(id string, raw []byte) bool {
	all, err := load()
	have, ok := all[id]
	return err == nil && ok && bytes.Equal(have, raw)
}
