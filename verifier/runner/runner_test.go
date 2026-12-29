//go:build linux

package runner

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/pkg/evidence"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/receipt"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
	"github.com/Animus-OSC/argus-open/verifier/scan"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const good = `#!/bin/bash
[ "$1" = quick ] || exit 2
echo "PASS text 1 (0 processor-s, 0.0 GB)"
echo "PASS tests/unit 2 (1 processor-s, 0.0 GB)"
echo PASS
`

type bench struct {
	config  Config
	profile catalog.Profile
	pub     ed25519.PublicKey
}

// prepare makes a repository with one note and a profile that fits it.
func prepare(t *testing.T, script string, more map[string]string) bench {
	t.Helper()

	base := t.TempDir()
	repository := filepath.Join(base, "repository")
	files := map[string]string{"notes/x/check.sh": script, "notes/x/README.md": "# X\n\nWe prove that one is one.\nThe timing was not measured.\n", "notes/x/lean/A.lean": "theorem one : 1 = 1 := rfl\n", "tools/lib.sh": "\n"}
	for name, body := range more {
		files[name] = body
	}
	for name, body := range files {
		full := filepath.Join(repository, name)
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir, cmd.Env = repository, []string{"PATH=/usr/bin:/bin", "HOME=/nonexistent", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", args, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "--object-format=sha1")
	git("add", "--all")
	git("-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", "t")
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	b := bench{pub: pub}
	b.config = Config{Repository: repository, Root: "/", Tools: filepath.Join(base, "tools"), Scratch: filepath.Join(base, "scratch"), Output: filepath.Join(base, "bundle"), RunID: "run-1", Key: key}
	for _, dir := range []string{b.config.Tools, b.config.Scratch} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	b.profile = catalog.Profile{Version: catalog.Version, ID: "test/x/quick", Title: "A test note", Repository: "https://example.invalid/notes", Commit: git("rev-parse", "HEAD"), Folder: "notes/x",
		Trees:    map[string]string{"notes/x": git("rev-parse", "HEAD:notes/x"), "tools": git("rev-parse", "HEAD:tools")},
		Runner:   catalog.Runner{Kind: "check-sh", Level: "quick", Umbrella: []string{}, Tools: []string{}, Processor: []string{}, MemoryMB: 64, WallSeconds: 30, Jobs: 1},
		Stages:   []catalog.Stage{{Name: "text", Kind: "static"}, {Name: "tests/unit", Kind: "unit"}},
		ScanSkip: []string{}, Rules: []gap.Rule{}, Exemptions: []gap.Exemption{}, Notes: []string{},
		Claims: []gap.Claim{{ID: "one", Headline: true, Support: gap.ByCheck, Quote: gap.Quote{File: "notes/x/README.md", Line: 3, Text: "one is one"}, Evidence: []string{"stage:tests/unit"}}}}
	return b
}

func (b bench) run(t *testing.T) Outcome {
	t.Helper()
	if err := sandbox.Works(t.Context(), "/"); err != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	raw, err := json.Marshal(b.profile)
	if err != nil {
		t.Fatal(err)
	}
	p, err := catalog.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Execute(t.Context(), p, raw, b.config)
	if err != nil {
		t.Fatal(err)
	}
	a, known, err := Verify(b.config.Output, b.pub)
	if err != nil || known || a.Verdict != out.Assessment.Verdict {
		t.Fatalf("a fresh bundle does not verify: %v", err)
	}
	if left, err := os.ReadDir(b.config.Scratch); err != nil || len(left) != 0 {
		t.Fatalf("scratch was not removed: %v %v", left, err)
	}
	return out
}

// The harness of a note runs once, which is an exemption too. The tests of the
// package poc have the runs that repeat and are VERIFIED.
func TestCleanRun(t *testing.T) {
	b := prepare(t, good, nil)
	out := b.run(t)
	if e := out.Assessment.Exemptions; out.Assessment.Verdict != gap.WithExemptions || len(e) != 1 || e[0].Kind != "single-run" || out.Assessment.Audit != audit.Pass || out.Seal.Statement.Verdict != "VERIFIED_WITH_EXEMPTIONS" {
		t.Fatalf("%+v", out.Assessment)
	}
	raw, err := os.ReadFile(filepath.Join(b.config.Output, receiptFile))
	if err != nil {
		t.Fatal(err)
	}
	if r, err := receipt.Decode(raw); err != nil || r.Receipt.State != "PASS" || r.Receipt.Observation.TestsRun != 2 {
		t.Fatalf("%+v %v", r, err)
	}
	for name, state := range map[string]string{controlPass: "PASS", controlFail: "FAIL"} {
		raw, err := os.ReadFile(filepath.Join(b.config.Output, name))
		if err != nil {
			t.Fatal(err)
		}
		e, err := evidence.Decode(raw)
		if err != nil || evidence.Verify(e, e.SHA256) != nil || string(e.Receipt.State) != state {
			t.Fatalf("%s is no genuine receipt/v1: %v", name, err)
		}
	}
	if _, err := Execute(t.Context(), b.profile, []byte("{}"), b.config); err == nil {
		t.Fatal("a bundle was overwritten")
	}
}

// The end-to-end form of the promise that nothing hidden is VERIFIED.
func TestNothingHiddenIsVerified(t *testing.T) {
	skip := strings.Replace(good, `echo "PASS tests/unit 2 (1 processor-s, 0.0 GB)"`+"\necho PASS", `echo "SKIP tests/unit 0 (needs clang)"`+"\necho INCOMPLETE; exit 1", 1)
	for name, c := range map[string]struct {
		script string
		more   map[string]string
		change func(*bench)
		want   gap.Verdict
	}{
		"ignored tests":     {strings.Replace(good, `0.0 GB)"`+"\necho PASS", `0.0 GB, 3 tests ignored)"`+"\necho PASS", 1), nil, nil, gap.WithExemptions},
		"sorry in a proof":  {good, map[string]string{"notes/x/lean/B.lean": "theorem two : 1 = 2 := by\n  sorry\n"}, nil, gap.Incomplete},
		"an axiom":          {good, map[string]string{"notes/x/lean/B.lean": "axiom two : 1 = 2\n"}, nil, gap.Incomplete},
		"masked failure":    {good, map[string]string{"notes/x/run.sh": "make test || true\n"}, nil, gap.Incomplete},
		"skipped test file": {good, map[string]string{"notes/x/a_test.go": "package a\nfunc TestA(t *testing.T) { t.Skip() }\n"}, nil, gap.Incomplete},
		"a missing program": {skip, nil, nil, gap.EnvironmentMissing},
		"a missing tool":    {good, nil, func(b *bench) { b.profile.Runner.Tools = []string{"lean-4.34.1"} }, gap.EnvironmentMissing},
		"too little memory": {good, nil, func(b *bench) { b.profile.Runner.MemoryMB = 1 << 20 }, gap.EnvironmentMissing},
		"a processor":       {good, nil, func(b *bench) { b.profile.Runner.Processor = []string{"no_such_feature"} }, gap.EnvironmentMissing},
		"a failed check":    {"echo 'FAIL tests/unit 1'\necho 'PASS text 1'\necho FAIL\nexit 1\n", nil, nil, gap.Failed},
		"no closing line":   {"echo 'PASS text 1'\necho 'PASS tests/unit 1'\n", nil, nil, gap.Incomplete},
		"lying exit code":   {"echo 'PASS text 1'\necho 'PASS tests/unit 1'\necho PASS\nexit 1\n", nil, nil, gap.Incomplete},
		"a check left out":  {"echo 'PASS text 1'\necho PASS\n", nil, nil, gap.Incomplete},
		"an unknown check":  {strings.Replace(good, "echo PASS\n", "echo 'PASS more 1'\necho PASS\n", 1), nil, nil, gap.Incomplete},
		"killed":            {"echo 'PASS text 1'\nkill -KILL $$\n", nil, nil, gap.Incomplete},
		"time limit":        {"sleep 30\n", nil, func(b *bench) { b.profile.Runner.WallSeconds = 1 }, gap.Incomplete},
		"a claim on paper":  {good, nil, func(b *bench) { b.profile.Claims[0].Support, b.profile.Claims[0].Gap = gap.Unformalized, "argued only" }, gap.Overclaimed},
		"a disclosed limit": {good, nil, func(b *bench) {
			b.profile.Claims[0].Support, b.profile.Claims[0].Gap = gap.Unformalized, "argued only"
			b.profile.Claims[0].Limit = &gap.Quote{File: "notes/x/README.md", Line: 4, Text: "not measured"}
		}, gap.WithExemptions},
		"a record only": {good, nil, func(b *bench) {
			b.profile.Claims[0].Support, b.profile.Claims[0].Gap = gap.ByRecord, "at the full level"
		}, gap.Incomplete},
		"a misquoted claim": {good, nil, func(b *bench) { b.profile.Claims[0].Quote.Text = "one is two" }, gap.Incomplete},
		"another tree":      {good, nil, func(b *bench) { b.profile.Trees["tools"] = strings.Repeat("0", 40) }, gap.Incomplete},
		"an explained sorry": {good, map[string]string{"notes/x/lean/B.lean": "theorem two : 1 = 2 := by\n  sorry\n"}, func(b *bench) {
			b.profile.Rules = []gap.Rule{{Class: scan.Placeholder, Word: "sorry", Prefix: "lean/B.lean", Count: 1, Exempts: true, Reason: "a planted control"}}
		}, gap.WithExemptions},
	} {
		t.Run(name, func(t *testing.T) {
			b := prepare(t, c.script, c.more)
			if c.change != nil {
				c.change(&b)
			}
			a := b.run(t).Assessment
			if a.Verdict != c.want || a.Verdict == gap.Verified || len(a.Reasons) == 0 {
				t.Fatalf("%s, want %s: %s", a.Verdict, c.want, strings.Join(a.Reasons, "; "))
			}
		})
	}
}

// Even the owner of the key cannot seal a verdict that the evidence denies,
// without a checker noticing.
func TestForgedBundles(t *testing.T) {
	failing := "echo 'FAIL tests/unit 1'\necho 'PASS text 1'\necho FAIL\nexit 1\n"
	edit := func(name, old, new string) func(string) {
		return func(dir string) {
			full := filepath.Join(dir, name)
			raw, err := os.ReadFile(full)
			if err != nil || !strings.Contains(string(raw), old) {
				t.Fatalf("%s holds no %q: %v", name, old, err)
			}
			if err := os.WriteFile(full, []byte(strings.ReplaceAll(string(raw), old, new)), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name, c := range map[string]struct {
		change  func(string)
		verdict string
	}{
		"verdict in the assessment": {edit(assessmentFile, `"FAILED"`, `"VERIFIED"`), "VERIFIED"},
		"verdict in the seal":       {func(string) {}, "VERIFIED"},
		"states in the results":     {edit(resultsFile, `"FAIL"`, `"PASS"`), "FAILED"},
		"text of the audit":         {edit(auditFile, "FAIL", "PASS"), "FAILED"},
		"receipt":                   {edit(receiptFile, `"FAIL"`, `"PASS"`), "FAILED"},
		"receipt removed":           {func(dir string) { _ = os.Remove(filepath.Join(dir, receiptFile)) }, "FAILED"},
		"plan":                      {edit(planFile, `"kind": "unit"`, `"kind": "custom"`), "FAILED"},
		"output alone":              {edit(stdoutFile, "FAIL", "PASS"), "FAILED"},
		"control of another run":    {func(dir string) { swap(t, dir) }, "FAILED"},
	} {
		t.Run(name, func(t *testing.T) {
			b := prepare(t, failing, nil)
			out := b.run(t)
			if out.Assessment.Verdict != gap.Failed {
				t.Fatal(out.Assessment.Verdict)
			}
			c.change(b.config.Output)
			if err := os.Remove(filepath.Join(b.config.Output, seal.FileName)); err != nil {
				t.Fatal(err)
			}
			s := out.Seal.Statement
			s.Verdict = c.verdict
			if _, err := seal.Directory(b.config.Output, b.config.Key, s); err != nil {
				t.Fatal(err)
			}
			if _, _, err := Verify(b.config.Output, b.pub); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

// A harness that skips everything has decided nothing, which is no error.
func TestEverythingSkipped(t *testing.T) {
	b := prepare(t, "echo 'SKIP text 0 (needs a)'\necho 'SKIP tests/unit 0 (needs b)'\necho INCOMPLETE\nexit 1\n", nil)
	out := b.run(t)
	if _, err := os.Stat(filepath.Join(b.config.Output, receiptFile)); out.Assessment.Verdict != gap.EnvironmentMissing || !os.IsNotExist(err) {
		t.Fatalf("%s %q, receipt: %v", out.Assessment.Verdict, out.Assessment.Reasons, err)
	}
}

// The kernel's end of a process for want of memory, or its refusal to start one,
// makes many a check fail. That says nothing about the note.
func TestFailureAtALimitOfTheMachine(t *testing.T) {
	for name, x := range map[string]struct {
		script string
		want   gap.Verdict
		state  audit.State
	}{
		"a check fails": {"echo 'FAIL tests/unit 1'\necho 'PASS text 1'\necho FAIL\nexit 1\n", gap.EnvironmentMissing, audit.Uncertain},
		"all pass":      {"echo 'PASS tests/unit 1'\necho 'PASS text 1'\necho PASS\n", gap.EnvironmentMissing, audit.Pass},
	} {
		t.Run(name, func(t *testing.T) {
			b := prepare(t, x.script, nil)
			b.run(t)
			at := filepath.Join(b.config.Output, executionFile)
			raw, err := os.ReadFile(at)
			if err != nil {
				t.Fatal(err)
			}
			for counter, missing := range map[string]string{"oom_kills": "memory", "refused_tasks": "processes"} {
				changed := strings.Replace(string(raw), `"`+counter+`": 0`, `"`+counter+`": 1`, 1)
				if changed == string(raw) {
					t.Fatalf("no %s in %s", counter, raw)
				}
				if err := os.WriteFile(at, []byte(changed), 0600); err != nil {
					t.Fatal(err)
				}
				derived, a, err := Assess(b.config.Output)
				if err != nil {
					t.Fatal(err)
				}
				if a.Verdict != x.want || len(a.Checks) == 0 || a.Checks[0].State != x.state || (derived[receiptFile] == nil) != (x.state == audit.Uncertain) || len(a.Missing) != 1 || a.Missing[0].What != missing {
					t.Errorf("%s: %s %+v %q %v", counter, a.Verdict, a.Checks, a.Reasons, a.Missing)
				}
			}
		})
	}
}

// The same with processes that the kernel refuses, and with a profile that says
// how many it needs. That one does not begin.
func TestLimitOnProcesses(t *testing.T) {
	limit := sandbox.Measure().Tasks
	for more := range 2 {
		if limit < 1 || limit >= 1<<20 {
			break
		}
		b := prepare(t, "echo 'PASS text 1'\necho 'PASS tests/unit 1'\necho PASS\n", nil)
		b.profile.Runner.Processes = int(limit) + more
		a := b.run(t).Assessment
		began := a.Verdict != gap.EnvironmentMissing && len(a.Missing) == 0 && len(a.Checks) > 0
		refused := a.Verdict == gap.EnvironmentMissing && len(a.Missing) == 1 && a.Missing[0].What == "processes" && len(a.Checks) == 0
		if more == 0 && !began || more == 1 && !refused {
			t.Errorf("room for %d, need of %d: %s %v %v", limit, b.profile.Runner.Processes, a.Verdict, a.Missing, a.Checks)
		}
	}
	if limit < 1 || limit > 1000 {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal("needs a control group with a limit of up to 1,000 processes")
		}
		t.Skip("needs a control group with a limit of up to 1,000 processes")
	}
	forks := fmt.Sprintf("python3 -c 'import os, time\nfor _ in range(%d):\n    os.fork() or time.sleep(9)'", limit)
	a := prepare(t, "echo 'PASS text 1'\n"+forks+" && exit 0\necho 'FAIL tests/unit 1'\necho FAIL\nexit 1\n", nil).run(t).Assessment
	if a.Verdict != gap.EnvironmentMissing || len(a.Missing) != 1 || a.Missing[0].What != "processes" {
		t.Fatalf("%s %q %v", a.Verdict, a.Reasons, a.Missing)
	}
}

const recountScript = `import sys
state = open("numbers.txt").read().split()
if state[0] == "crash":
    raise SystemExit("cannot read the data")
print(("PASS" if state[0] == state[1] else "FAIL") + " " + state[2] + " 0")
print("    the note says", state[0], "and its files give", state[1])
print("PASS" if state[0] == state[1] else "FAIL")
sys.exit(state[0] != state[1])
`

// The size of the formal statements has to reach the verdict, so that no proof
// looks as if it had no such gap.
func TestStatementsOfAProof(t *testing.T) {
	proof, err := os.ReadFile("../harness/testdata/lean-000090.txt")
	if err != nil {
		t.Fatal(err)
	}
	ended := executionRecord{Execution: sandbox.Execution{Started: true}}
	e := evidenceFiles{parts: []part{
		{name: "harness", kind: "lean", execution: ended, stdout: proof},
		{name: "recounts", kind: "script", execution: ended, stdout: []byte("PASS recount/size 0\nPASS\n")},
	}}
	r, problem := e.report()
	if problem != "" || r.State != audit.Pass || len(r.Checks) != 8 || len(r.Theorems) != 34 || r.Statements != 1185 {
		t.Fatalf("%q %+v", problem, r)
	}
	in := gap.Input{Audit: r.State, Report: r, Repeated: true, Claims: []gap.Claim{{ID: "counts", Headline: true, Support: gap.ByCheck, Evidence: []string{"theorem:BrokenDesigns.broken_submissions"}}}}
	for _, c := range r.Checks {
		in.Expected = append(in.Expected, c.Name)
	}
	v := gap.Evaluate(in)
	if v.Verdict != gap.WithExemptions || len(v.Exemptions) != 1 || v.Exemptions[0].Kind != "formal-statements" || v.Exemptions[0].Count != 1185 {
		t.Fatalf("%+v", v)
	}
}

// A recount of a number in the text decides about the claim, not the software.
func TestRecounts(t *testing.T) {
	for name, c := range map[string]struct {
		numbers, script string
		want            gap.Verdict
	}{
		"the same number":      {"57 57 recount/share", good, gap.WithExemptions},
		"another number":       {"57 45 recount/share", good, gap.Overclaimed},
		"an error of ours":     {"crash", good, gap.Incomplete},
		"a check of the note":  {"57 57 tests/unit", good, gap.Incomplete},
		"a faked recount":      {"crash", strings.Replace(good, "echo PASS\n", "echo 'PASS recount/share 0'\necho PASS\n", 1), gap.Incomplete},
		"a rewritten number":   {"57 45 recount/share", strings.Replace(good, "echo PASS\n", "echo '57 57 recount/share' > numbers.txt; echo PASS\n", 1), gap.Overclaimed},
		"a failing harness":    {"57 57 recount/share", "echo 'FAIL tests/unit 1'\necho 'PASS text 1'\necho FAIL\nexit 1\n", gap.Failed},
		"a harness that stops": {"57 45 recount/share", "echo 'PASS text 1'\n", gap.Overclaimed},
	} {
		t.Run(name, func(t *testing.T) {
			b := prepare(t, c.script, map[string]string{"notes/x/numbers.txt": c.numbers})
			b.config.script = func(string) ([]byte, error) { return []byte(recountScript), nil }
			b.profile.Runner.Script, b.profile.Runner.ScriptSHA256 = "share.py", seal.Digest([]byte(recountScript))
			b.profile.Stages = append(b.profile.Stages, catalog.Stage{Name: "recount/share", Kind: "static"})
			b.profile.Claims[0].Evidence = []string{"recount:share"}
			a := b.run(t).Assessment
			if a.Verdict != c.want {
				t.Fatalf("%s, want %s: %s; %s", a.Verdict, c.want, strings.Join(a.Reasons, "; "), a.Problem)
			}
			if name == "another number" {
				if raw, err := os.ReadFile(filepath.Join(b.config.Output, receiptFile)); err != nil || !strings.Contains(string(raw), `"state": "PASS"`) {
					t.Fatal("the receipt has to tell that the harness itself passed", err)
				}
				if err := os.WriteFile(filepath.Join(b.config.Output, scriptFile), []byte("print()"), 0600); err != nil {
					t.Fatal(err)
				}
				if _, _, err := Assess(b.config.Output); err == nil {
					t.Fatal("accepted another script")
				}
			}
		})
	}
}

func swap(t *testing.T, dir string) {
	raw, err := os.ReadFile(filepath.Join(dir, controlPass))
	if err != nil {
		t.Fatal(err)
	}
	e, err := evidence.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	e.Receipt.EventSHA256 = "sha256:" + strings.Repeat("1", 64)
	if e, err = evidence.Seal(e.Receipt); err != nil {
		t.Fatal(err)
	}
	if raw, err = pretty(e); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, controlPass), raw, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestCopyWithoutOverlays(t *testing.T) {
	if err := sandbox.Works(t.Context(), "/"); err != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	b := prepare(t, strings.Replace(good, "echo PASS\n", "echo changed > README.md && echo PASS\n", 1), nil)
	planRaw, err := Plan(b.profile, "run-1")
	if err != nil || len(planRaw) == 0 {
		t.Fatal(err)
	}
	r := run{Config: b.config, profile: b.profile, scratch: b.config.Scratch, overlay: false}
	for _, dir := range []string{"tmp", "folder", "script"} {
		if err := os.Mkdir(r.in(dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if src := r.source(t.Context()); src.Problem != "" || len(src.Folders) != 2 {
		t.Fatalf("%+v", src)
	}
	x := r.harness(t.Context())
	raw, _ := os.ReadFile(filepath.Join(b.config.Repository, "notes/x/README.md"))
	if x.ExitCode != 0 || !strings.HasPrefix(string(raw), "# X") {
		t.Fatalf("%+v %s", x, x.Stderr)
	}
}

func TestRefusedConfigurations(t *testing.T) {
	b := prepare(t, good, nil)
	raw, _ := json.Marshal(b.profile)
	for name, change := range map[string]func(*Config){
		"output in the repository": func(c *Config) { c.Output = filepath.Join(c.Repository, "out") },
		"relative output":          func(c *Config) { c.Output = "out" },
		"no key":                   func(c *Config) { c.Key = nil },
		"run ID":                   func(c *Config) { c.RunID = "../x" },
		"no repository":            func(c *Config) { c.Repository = filepath.Join(c.Scratch, "none") },
	} {
		c := b.config
		change(&c)
		if _, err := Execute(t.Context(), b.profile, raw, c); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := Run(t.Context(), "no/such", b.config); err == nil {
		t.Error("ran a profile that does not exist")
	}
}

func TestPlanHoldsEveryCheck(t *testing.T) {
	p := catalog.Profile{ID: "a/b", Repository: "r", Commit: strings.Repeat("a", 40), Stages: []catalog.Stage{{Name: "x/y", Kind: "unit"}}}
	raw, err := Plan(p, "run")
	if err != nil {
		t.Fatal(err)
	}
	var plan audit.Plan
	if err := json.Unmarshal(raw, &plan); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range plan.Stages {
		ids = append(ids, s.ID)
	}
	if want := []string{"source-pin", "sandbox-controls", "proof-scan", "claim-map", "harness-inventory", "check:x:y"}; !slices.Equal(ids, want) {
		t.Fatal(ids)
	}
	_ = time.Second
}

func TestBlockedAttemptPreservesCause(t *testing.T) {
	b := prepare(t, good, nil)
	b.config.Root = t.TempDir() // no /usr, even on a fully capable worker
	raw, _ := json.Marshal(b.profile)
	_, err := Execute(t.Context(), b.profile, raw, b.config)
	if err == nil || !strings.Contains(err.Error(), "blocked before source verification") || !strings.Contains(err.Error(), b.config.Output) {
		t.Fatalf("cause/path lost: %v", err)
	}
	if _, err := os.Stat(filepath.Join(b.config.Output, attemptFile)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{sourceFile, assessmentFile, receiptFile, seal.FileName} {
		if _, err := os.Stat(filepath.Join(b.config.Output, name)); !os.IsNotExist(err) {
			t.Fatalf("unexpected %s: %v", name, err)
		}
	}
	if _, err := Execute(t.Context(), b.profile, raw, b.config); err == nil || !strings.Contains(err.Error(), "must be new") {
		t.Fatalf("reservation reused: %v", err)
	}
}
