//go:build linux

// Package runner executes a reviewed profile and leaves a sealed bundle.
package runner

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
	"github.com/Animus-OSC/argus-open/verifier/scan"
	"github.com/Animus-OSC/argus-open/verifier/seal"
	"github.com/Animus-OSC/argus-open/verifier/source"
)

type Config struct {
	Repository string // a working copy at the pinned commit
	Root       string // the system whose /usr is used, "/" for the host's own
	Tools      string // the toolchain store: one folder for each tool of the catalog
	Scratch    string // a folder for temporary files, removed after the run
	Output     string // a new folder for the bundle
	RunID      string
	Key        ed25519.PrivateKey

	script func(string) ([]byte, error) // catalog.Script, except in tests
}

type Outcome struct {
	Assessment Assessment
	Seal       seal.Envelope
}

// Receipts allow 64 characters, of which the controls use five.
var runPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,58}$`)

// Run executes a profile of the catalog.
func Run(ctx context.Context, id string, c Config) (Outcome, error) {
	p, raw, err := catalog.Get(id)
	if err != nil {
		return Outcome{}, err
	}
	return Execute(ctx, p, raw, c)
}

// Execute runs a decoded profile. Only the catalog and the PoC path of the
// gateway, which builds its profile from fixed parts, may call it.
func Execute(ctx context.Context, p catalog.Profile, raw []byte, c Config) (out Outcome, err error) {
	if !runPattern.MatchString(c.RunID) || len(c.Key) != ed25519.PrivateKeySize {
		return out, errors.New("invalid run ID or signing key")
	}
	folders := []string{c.Repository, c.Root, c.Scratch, filepath.Dir(c.Output)}
	if c.Tools != "" { // else every tool of the profile counts as missing
		folders = append(folders, c.Tools)
	}
	for _, dir := range folders {
		if !filepath.IsAbs(dir) || !localio.PlainDir(dir) {
			return out, fmt.Errorf("%s is not an absolute path to a plain folder", dir)
		}
	}
	if inside(c.Repository, c.Output) || inside(c.Repository, c.Scratch) {
		return out, errors.New("output and scratch have to be outside the repository")
	}
	if err := os.Mkdir(c.Output, 0700); err != nil {
		return out, errors.New("the output folder must be new")
	}
	planRaw, err := Plan(p, c.RunID)
	if err != nil {
		return out, err
	}
	w := writer{dir: c.Output}
	w.raw(profileFile, raw)
	w.raw(planFile, planRaw)
	var script []byte
	if p.Runner.Script != "" {
		if c.script == nil {
			c.script = catalog.Script
		}
		if script, err = c.script(p.Runner.Script); err != nil {
			return out, err
		}
		w.raw(scriptFile, script)
	}
	// The attempt is on disk before anything runs. A bundle without a seal is
	// an unfinished run and must not be repeated blindly.
	w.json(attemptFile, map[string]any{"version": "argus.crypto-attempt/v1", "run_id": c.RunID, "profile": p.ID, "plan_sha256": audit.Digest(planRaw), "reserved_at": time.Now().UTC(), "tool": ToolName + "/" + ToolVersion})
	if w.err != nil {
		return out, w.err
	}
	// Keep an explicit unfinished reservation. No source mismatch or research
	// verdict can be inferred when the worker cannot isolate even the probe.
	if err := sandbox.Works(ctx, c.Root); err != nil {
		return out, fmt.Errorf("attempt %s at %s blocked before source verification: %w", c.RunID, c.Output, err)
	}
	scratch, err := os.MkdirTemp(c.Scratch, "argus-verify-")
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, remove(scratch)) }()
	r := run{Config: c, profile: p, scratch: scratch, overlay: sandbox.CanOverlay(ctx)}
	for _, dir := range []string{"tmp", "folder", "work", "script", "control", "recount"} {
		if err := os.Mkdir(filepath.Join(scratch, dir), 0700); err != nil {
			return out, err
		}
	}
	if script != nil {
		if err := localio.Publish(r.in("script/"+p.Runner.Script), script); err != nil {
			return out, err
		}
	}

	src := r.source(ctx)
	w.json(sourceFile, src)
	verified := src.Problem == ""
	w.json(scanFile, r.scan(verified))
	quoted, mapped := r.quotes(verified)
	w.json(claimsFile, quoted)
	controls, sound := r.controls(ctx, &w, audit.Digest(planRaw))
	w.json(controlsFile, controls)
	environment := r.environment(ctx)
	w.json(environmentFile, environment)

	refusal := ""
	switch {
	case !verified:
		refusal = "source verification blocked: " + clip(src.Problem)
	case !mapped:
		refusal = "a quoted claim is not in the pinned source"
	case !sound:
		refusal = "the sandbox failed its controls"
	case len(environment.Missing) > 0:
		refusal = "missing: " + environment.Missing[0].What
	}
	for i, x := range parts(p) {
		record := executionRecord{Execution: sandbox.Execution{ExitCode: -1}, Argv: []string{}, Refusal: refusal}
		// Recounts need Python and the pinned files only, so that they also run
		// where the note's harness cannot.
		if refusal == "" && i == 0 {
			record = r.harness(ctx)
		} else if x.name == repeated {
			if refusal == "" {
				record = r.repeat(ctx)
			}
		} else if i > 0 && verified && mapped && sound {
			record = r.recounts(ctx)
		}
		w.json(x.record, record)
		w.raw(x.out, record.Stdout)
		w.raw(x.err, record.Stderr)
	}
	if w.err != nil {
		return out, w.err
	}

	derived, assessment, err := Assess(c.Output)
	if err != nil {
		return out, err
	}
	for name, raw := range derived {
		w.raw(name, raw)
	}
	if w.err != nil {
		return out, w.err
	}
	out.Assessment = assessment
	out.Seal, err = seal.Directory(c.Output, c.Key, seal.Statement{Verdict: string(assessment.Verdict), Tool: ToolName + "/" + ToolVersion,
		Subject: seal.Subject{Profile: p.ID, RunID: c.RunID, Repository: p.Repository, Commit: p.Commit}})
	return out, err
}

func inside(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err != nil || rel == "." || filepath.IsLocal(rel)
}

type writer struct {
	dir string
	err error
}

func (w *writer) raw(name string, data []byte) {
	if w.err == nil {
		w.err = localio.Publish(filepath.Join(w.dir, name), data)
	}
}

func (w *writer) json(name string, v any) {
	raw, err := pretty(v)
	if w.err == nil {
		w.err = err
	}
	w.raw(name, raw)
}

// remove deletes the scratch folder. A test may leave folders without write
// permission, and an overlay leaves one without any.
func remove(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	_ = fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if d != nil && d.IsDir() {
			if root.Chmod(name, 0700) == nil && err != nil {
				return nil
			}
		}
		return nil
	})
	return os.RemoveAll(dir)
}

type run struct {
	Config
	profile catalog.Profile
	scratch string
	overlay bool
}

func (r run) in(name string) string { return filepath.Join(r.scratch, name) }

// source verifies every pinned folder. Where overlays are not available, the
// harness gets a copy of the note's folder, which is verified as well.
func (r run) source(ctx context.Context) sourceRecord {
	p := r.profile
	record := sourceRecord{Repository: p.Repository, Commit: p.Commit, Folders: []source.Folder{}}
	repository := source.Repository{Root: r.Root, Dir: r.Repository}
	if err := repository.Check(ctx, p.Commit, p.Trees); err != nil {
		record.Problem = err.Error()
		return record
	}
	folders := make([]string, 0, len(p.Trees))
	for folder := range p.Trees {
		folders = append(folders, folder)
	}
	slices.Sort(folders)
	for _, folder := range folders {
		var f source.Folder
		var err error
		if f, err = repository.Verify(ctx, p.Commit, folder); err == nil && folder == p.Folder && !r.overlay {
			f, err = repository.Copy(ctx, p.Commit, folder, r.in("folder"))
		}
		if err != nil {
			record.Problem = folder + ": " + err.Error()
			return record
		}
		record.Folders = append(record.Folders, f)
	}
	return record
}

func (r run) scan(verified bool) scanRecord {
	record := scanRecord{Hits: []scan.Hit{}, Opaque: map[string]int{}}
	if !verified {
		record.Problem = "the source is not verified"
		return record
	}
	root, err := os.OpenRoot(filepath.Join(r.Repository, filepath.FromSlash(r.profile.Folder)))
	if err != nil {
		record.Problem = "the folder is unreadable"
		return record
	}
	defer root.Close()
	result, err := scan.Tree(root.FS(), r.profile.ScanSkip...)
	if err != nil {
		record.Problem = err.Error()
		return record
	}
	record.Files = result.Files
	for _, h := range result.Hits {
		if h.Class.Gating() {
			record.Hits = append(record.Hits, h)
		} else {
			record.Opaque[h.Word]++
		}
	}
	return record
}

func (r run) quotes(verified bool) ([]quoteRecord, bool) {
	list, all := quotes(r.profile), verified
	texts := map[string]string{}
	for _, c := range r.profile.Claims {
		texts[c.ID] = c.Quote.Text
		if c.Limit != nil {
			texts[c.ID+"/limit"] = c.Limit.Text
		}
	}
	for i, q := range list {
		if verified && r.pinned(q.File) {
			raw, err := localio.Read(filepath.Join(r.Repository, filepath.FromSlash(q.File)), 8<<20)
			if err == nil {
				line, ok := source.Line(raw, q.Line)
				list[i].Found = ok && strings.Contains(line, texts[q.ID])
			}
		}
		all = all && list[i].Found
	}
	return list, all
}

// pinned reports whether a file lies in a folder whose tree was verified.
func (r run) pinned(file string) bool {
	for folder := range r.profile.Trees {
		if strings.HasPrefix(file, folder+"/") {
			return true
		}
	}
	return false
}

// tool describes how to ask a folder of the store for its version.
type tool struct {
	prefix string
	probe  string // run by Bash with $T as the folder
	file   string // hashed
}

var toolKinds = []tool{
	{"rust-", `"$T/bin/rustc" --version`, "bin/rustc"},
	{"lean-", `"$T/bin/lean" --version`, "bin/lean"},
	{"go-", `"$T/bin/go" version`, "bin/go"},
	{"foundry-", `"$T/bin/forge" --version | head -n 1`, "bin/forge"},
	{"solc-", `"$T/bin/solc" --version | tail -n 1`, "bin/solc"},
	{"py-", `"$T/bin/python3" --version`, "packages.txt"},
	{"mathlib-", `git -c safe.directory="$T" -C "$T" rev-parse HEAD`, "lake-manifest.json"},
	{"crates", `echo "$(ls "$T"/registry/cache/*/ | wc -l) crates, checked by each Cargo.lock"`, ""},
}

func kind(name string) *tool {
	for i, t := range toolKinds {
		if strings.HasPrefix(name, t.prefix) {
			return &toolKinds[i]
		}
	}
	return nil
}

const systemProbe = `. /mnt/os-release; echo "system|$PRETTY_NAME"
for t in bash gcc clang python3 make git; do ! command -v $t > /dev/null || echo "$t|$($t --version 2>&1 | head -n 1)"; done`

// environment looks for what the profile needs. A run does not begin with less.
func (r run) environment(ctx context.Context) environmentRecord {
	p := r.profile
	e := environmentRecord{System: "unknown", Bubblewrap: "copies", Machine: sandbox.Inspect(runtime.GOARCH), Limits: sandbox.Measure(), Tools: []Tool{}, Missing: []gap.Missing{}, Exemptions: []gap.Exemption{}}
	if r.overlay {
		e.Bubblewrap = "overlays"
	}
	need := int64(p.Runner.MemoryMB) << 20
	limit := e.Machine.MemoryBytes
	if e.Limits.MemoryBytes > 0 && e.Limits.MemoryBytes < limit {
		limit = e.Limits.MemoryBytes
	}
	if limit < need {
		e.Missing = append(e.Missing, gap.Missing{What: "memory", Detail: fmt.Sprintf("the run needs %d MB and may use %d MB", p.Runner.MemoryMB, limit>>20)})
	}
	if n := e.Limits.Tasks; n > 0 && n < int64(p.Runner.Processes) {
		e.Missing = append(e.Missing, gap.Missing{What: "processes", Detail: fmt.Sprintf("the run needs room for %d processes and threads and may have %d", p.Runner.Processes, n)})
	}
	for _, f := range p.Runner.Processor {
		if !slices.Contains(e.Machine.Features, f) {
			e.Missing = append(e.Missing, gap.Missing{What: "processor feature " + f, Detail: e.Machine.Processor + " does not report it"})
		}
	}
	ask := func(script string, binds ...sandbox.Bind) string {
		x, err := sandbox.Run(ctx, sandbox.Spec{Root: r.Root, Dir: "/", Binds: binds, Argv: []string{"/usr/bin/bash", "-c", script}, Env: []string{"PATH=/usr/bin:/bin", "HOME=/tmp", "LC_ALL=C.UTF-8"}, Wall: 30 * time.Second, MaxOutput: 16 << 10})
		if err != nil || x.Uncertain || x.ExitCode != 0 {
			return ""
		}
		return strings.TrimSpace(string(x.Stdout))
	}
	for _, line := range strings.Split(ask(systemProbe, sandbox.Bind{Host: filepath.Join(r.Root, "usr/lib/os-release"), Guest: "/mnt/os-release"}), "\n") {
		name, version, ok := strings.Cut(line, "|")
		switch {
		case ok && name == "system":
			e.System = clip(version)
		case ok:
			e.Tools = append(e.Tools, Tool{Name: name, Version: clip(version)})
		}
	}
	for _, name := range p.Runner.Tools {
		host, t := filepath.Join(r.Tools, name), kind(name)
		if info, err := os.Stat(host); r.Tools == "" || err != nil || !info.IsDir() || t == nil {
			e.Missing = append(e.Missing, gap.Missing{What: name, Detail: "not in the toolchain store"})
			continue
		}
		at := "/opt/" + name
		version := ask("T="+at+"\n"+t.probe, sandbox.Bind{Host: host, Guest: at})
		if version == "" {
			e.Missing = append(e.Missing, gap.Missing{What: name, Detail: "does not start in the sandbox"})
			continue
		}
		found := Tool{Name: name, Version: clip(version)}
		if t.file != "" {
			digest, err := hash(host, t.file)
			if err != nil {
				e.Missing = append(e.Missing, gap.Missing{What: name, Detail: t.file + " is unreadable"})
				continue
			}
			found.SHA256 = digest
		}
		e.Tools = append(e.Tools, found)
	}
	if n := len(p.Runner.Umbrella); n > 0 {
		e.Exemptions = append(e.Exemptions, gap.Exemption{Kind: "reduced-mathlib", Origin: "environment", Disclosed: true, Where: "Mathlib.olean", Count: n,
			Detail: fmt.Sprintf("this run replaced Mathlib's umbrella module by one that imports %d of its modules, because all of Mathlib needs more memory than the run may use; sources, checker and the official modules are unchanged", n)})
	}
	return e
}

// hash reads a file piece by piece, since a compiler can be larger than the
// memory of a small run.
func hash(dir, name string) (string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

func clip(s string) string {
	s = strings.Join(strings.Fields(strings.ToValidUTF8(s, "?")), " ")
	return strings.ToValidUTF8(s[:min(len(s), 200)], "")
}

// mounts gives the harness the whole repository read-only, with the note's own
// folder as a throwaway layer or copy, the tools and an empty /tmp.
func (r run) mounts() ([]sandbox.Bind, []sandbox.Overlay, []string) {
	p := r.profile
	guest := "/src/" + p.Folder
	binds := []sandbox.Bind{{Host: r.Repository, Guest: "/src"}, {Host: r.in("tmp"), Guest: "/tmp", Write: true}, {Host: r.in("script"), Guest: "/mnt"}}
	var overlays []sandbox.Overlay
	if r.overlay {
		overlays = append(overlays, sandbox.Overlay{Lower: filepath.Join(r.Repository, filepath.FromSlash(p.Folder)), Upper: r.in("folder"), Work: r.in("work"), Guest: guest})
	} else {
		binds = append(binds, sandbox.Bind{Host: r.in("folder"), Guest: guest, Write: true})
	}
	search := []string{}
	env := []string{"HOME=/tmp", "LC_ALL=C.UTF-8", "JOBS=" + strconv.Itoa(p.Runner.Jobs), "PYTHONDONTWRITEBYTECODE=1"}
	for _, name := range p.Runner.Tools {
		host, at := filepath.Join(r.Tools, name), "/opt/"+name
		switch {
		case name == "crates":
			env = append(env, "CARGO_HOME="+at, "CARGO_NET_OFFLINE=true")
			if r.overlay {
				overlays = append(overlays, sandbox.Overlay{Lower: host, Guest: at})
				continue
			}
		case strings.HasPrefix(name, "mathlib-"):
			env = append(env, "MATHLIB="+at)
		case strings.HasPrefix(name, "go-"):
			env = append(env, "GOPROXY=off", "GOTOOLCHAIN=local", "GOFLAGS=-mod=mod", "GOCACHE=/tmp/gocache", "GOPATH=/tmp/gopath")
			search = append(search, at+"/bin")
		default:
			search = append(search, at+"/bin")
		}
		binds = append(binds, sandbox.Bind{Host: host, Guest: at})
	}
	for _, name := range slices.Sorted(maps.Keys(p.Runner.Env)) {
		env = append(env, name+"="+p.Runner.Env[name])
	}
	env = append(env, "PATH="+strings.Join(append(search, "/usr/bin", "/bin"), ":"))
	return binds, overlays, env
}

const checkerFolder = "/src/notes/000017-index-of-encryption-and-complexity-notes/lean"

// harness starts the one program that the profile's runner stands for.
func (r run) harness(ctx context.Context) executionRecord {
	p := r.profile
	record := executionRecord{Execution: sandbox.Execution{ExitCode: -1}, Argv: []string{}}
	binds, overlays, env := r.mounts()
	s := sandbox.Spec{Root: r.Root, Binds: binds, Overlays: overlays, Env: env, Dir: "/src/" + p.Folder, Wall: time.Duration(p.Runner.WallSeconds) * time.Second, MaxOutput: maxOutput}
	switch p.Runner.Kind {
	case "check-sh", "steps":
		s.Argv = append([]string{"/usr/bin/bash", "check.sh", p.Runner.Level}, p.Runner.Args...)
	case "script":
		s.Argv = scriptArgv(p.Runner.Script)
	case "lean":
		s.Dir = checkerFolder
		s.Env = append(s.Env, "OUT=/tmp/out")
		s.Argv = []string{"/usr/bin/python3", "check.py", p.Runner.Project}
		if len(p.Runner.Umbrella) > 0 {
			if refusal := r.umbrella(ctx, &s); refusal != "" {
				record.Refusal = refusal
				return record
			}
		}
	case "forge":
		s.Argv = []string{"/usr/bin/env", "forge", "test", "--json", "--offline"}
	case "forge-fork":
		s.Argv = []string{"/usr/bin/bash", "-c", forked, "forge-fork", p.Runner.Args[0]}
	case "cargo":
		s.Env = append(s.Env, "CARGO_TARGET_DIR=/tmp/target")
		s.Argv = []string{"/usr/bin/env", "cargo", "test", "--offline", "--no-fail-fast"}
	case "go":
		s.Argv = []string{"/usr/bin/env", "go", "test", "-json", "-count=1", "./..."}
	default:
		record.Refusal = "unknown runner"
		return record
	}
	return observe(ctx, s)
}

// forked serves the saved state of a chain from inside the sandbox, over a
// socket file: there is no network that a test could reach.
const forked = `anvil --ipc /tmp/anvil.ipc --chain-id "$1" --load-state anvil-state.json > /tmp/anvil.log 2>&1 &
for i in {1..300}; do [ -S /tmp/anvil.ipc ] && break; sleep 0.1; done
[ -S /tmp/anvil.ipc ] || { cat /tmp/anvil.log >&2; exit 3; }
exec forge test --json --offline --fork-url /tmp/anvil.ipc`

// repeat runs the harness again on fresh files.
func (r run) repeat(ctx context.Context) executionRecord {
	refused := func(err error) executionRecord {
		return executionRecord{Execution: sandbox.Execution{ExitCode: -1}, Argv: []string{}, Refusal: "no second copy: " + err.Error()}
	}
	r.scratch = r.in("again")
	for _, dir := range []string{"", "tmp", "folder", "work", "script"} {
		if err := os.Mkdir(r.in(dir), 0700); err != nil {
			return refused(err)
		}
	}
	if !r.overlay {
		if _, err := (source.Repository{Root: r.Root, Dir: r.Repository}).Copy(ctx, r.profile.Commit, r.profile.Folder, r.in("folder")); err != nil {
			return refused(err)
		}
	}
	return r.harness(ctx)
}

func scriptArgv(name string) []string {
	if path.Ext(name) == ".py" {
		return []string{"/usr/bin/env", "python3", "-I", "/mnt/" + name}
	}
	return []string{"/usr/bin/bash", "/mnt/" + name}
}

// recounts runs the reviewed script on the pinned files themselves, never on
// what the harness may have left in its layer.
func (r run) recounts(ctx context.Context) executionRecord {
	return observe(ctx, sandbox.Spec{Root: r.Root, Dir: "/src/" + r.profile.Folder, Wall: 5 * time.Minute, MaxOutput: maxOutput, Argv: scriptArgv(r.profile.Runner.Script),
		Binds: []sandbox.Bind{{Host: r.Repository, Guest: "/src"}, {Host: r.in("script"), Guest: "/mnt"}, {Host: r.in("recount"), Guest: "/tmp", Write: true}}, Env: []string{"PATH=/usr/bin:/bin", "HOME=/tmp", "LC_ALL=C.UTF-8", "PYTHONDONTWRITEBYTECODE=1"}})
}

func observe(ctx context.Context, s sandbox.Spec) executionRecord {
	kills, refused := sandbox.OutOfMemoryKills(), sandbox.RefusedTasks()
	x, err := sandbox.Run(ctx, s)
	record := executionRecord{Execution: x, Argv: s.Argv, OOMKills: sandbox.OutOfMemoryKills() - kills, RefusedTasks: sandbox.RefusedTasks() - refused}
	if err != nil {
		record.Refusal = err.Error()
	}
	return record
}

// umbrella compiles a module "Mathlib" that imports only the listed ones and
// puts it before the official modules, which it shares by links.
func (r run) umbrella(ctx context.Context, s *sandbox.Spec) string {
	mathlib := ""
	for _, name := range r.profile.Runner.Tools {
		if strings.HasPrefix(name, "mathlib-") {
			mathlib = "/opt/" + name
		}
	}
	if mathlib == "" {
		return "the profile names no Mathlib"
	}
	const lib = ".lake/build/lib/lean"
	base := r.in("tmp/umbrella")
	if err := os.MkdirAll(filepath.Join(base, lib), 0700); err != nil {
		return "no room for the umbrella module"
	}
	var text strings.Builder
	for _, name := range r.profile.Runner.Umbrella {
		text.WriteString("import " + name + "\n")
	}
	for name, target := range map[string]string{lib + "/Mathlib": mathlib + "/" + lib + "/Mathlib", ".lake/packages": mathlib + "/.lake/packages"} {
		if err := os.Symlink(target, filepath.Join(base, name)); err != nil {
			return "no room for the umbrella module"
		}
	}
	if err := localio.Publish(filepath.Join(base, "Mathlib.lean"), []byte(text.String())); err != nil {
		return "no room for the umbrella module"
	}
	build := *s
	build.Dir, build.Wall = "/tmp/umbrella", 10*time.Minute
	build.Argv = []string{"/usr/bin/bash", "-c", `set -e; p=$1/.lake/build/lib/lean; for d in "$1"/.lake/packages/*/.lake/build/lib/lean; do p=$p:$d; done
LEAN_PATH=$p exec lean -j1 -R /tmp/umbrella -o .lake/build/lib/lean/Mathlib.olean -i .lake/build/lib/lean/Mathlib.ilean Mathlib.lean`, "umbrella", mathlib}
	x, err := sandbox.Run(ctx, build)
	if err != nil || x.Uncertain || x.ExitCode != 0 {
		return "the umbrella module does not compile: " + clip(string(x.Stdout)+" "+string(x.Stderr))
	}
	for i, v := range s.Env {
		if strings.HasPrefix(v, "MATHLIB=") {
			s.Env[i] = "MATHLIB=/tmp/umbrella"
		}
	}
	return ""
}

// Verify checks a stored bundle without a network, a sandbox or a toolchain:
// the seal, every digest, and that results, audit, receipt and verdict follow
// again from the evidence. known tells whether the profile is one of this build.
func Verify(dir string, trusted ed25519.PublicKey) (a Assessment, known bool, err error) {
	e, err := seal.VerifyDirectory(dir, trusted)
	if err != nil {
		return a, false, err
	}
	derived, a, err := Assess(dir)
	if err != nil {
		return a, false, err
	}
	listed := map[string]bool{}
	for _, f := range e.Statement.Artifacts {
		listed[f.Path] = true
	}
	for _, name := range []string{planDigestFile, resultsFile, auditFile, receiptFile, assessmentFile} {
		want, ok := derived[name]
		if ok != listed[name] {
			return a, false, fmt.Errorf("%s does not belong to this evidence", name)
		}
		if !ok {
			continue
		}
		if raw, err := read(dir, name); err != nil || string(raw) != string(want) {
			return a, false, fmt.Errorf("%s does not follow from the evidence", name)
		}
	}
	raw, err := read(dir, profileFile)
	if err != nil {
		return a, false, err
	}
	p, err := catalog.Decode(raw)
	if err != nil {
		return a, false, err
	}
	want := seal.Subject{Profile: p.ID, RunID: a.RunID, Repository: p.Repository, Commit: p.Commit}
	if e.Statement.Subject != want || e.Statement.Verdict != string(a.Verdict) {
		return a, false, errors.New("the seal names another run or verdict")
	}
	return a, catalog.Known(p.ID, raw), nil
}
