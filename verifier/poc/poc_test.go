//go:build linux

package poc

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/verifier/sandbox"

	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/runner"
)

// The stand-ins print what a file of the project says. They let the tests of
// this package run without a toolchain, and exist nowhere else.
var standIns = map[string]string{
	"go-1.26.12/bin/go": `#!/usr/bin/bash
[ "$1" = version ] && { echo "a stand-in for go"; exit 0; }
code=0
while read -r name state; do
    printf '{"Action":"run","Package":"p","Test":"%s"}\n' "$name"
    printf '{"Action":"%s","Package":"p","Test":"%s"}\n' "$state" "$name"
    [ "$state" != fail ] || code=1
done < outcome.txt
exit $code
`,
	"foundry-1.11.0/bin/forge": "#!/usr/bin/bash\n[ \"$1\" = --version ] && { echo 'a stand-in for forge'; exit 0; }\ncat report.json\n",
	"solc-0.8.39/bin/solc":     "#!/usr/bin/bash\necho 'a stand-in for solc'\n",
}

func place(t *testing.T) runner.Config {
	t.Helper()
	base := t.TempDir()
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := runner.Config{Root: "/", Tools: filepath.Join(base, "tools"), Scratch: filepath.Join(base, "scratch"), Output: filepath.Join(base, "bundle"), RunID: "test", Key: key}
	for name, text := range standIns {
		at := filepath.Join(c.Tools, name)
		if err := os.MkdirAll(filepath.Dir(at), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(text), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(c.Scratch, 0700); err != nil {
		t.Fatal(err)
	}
	return c
}

func golang(outcome string, more map[string]string) Request {
	r := Request{Version: Version, Title: "a test", Kind: "go", Tests: []string{"p.TestTheft", "p.TestFix"},
		Claims: []Claim{{"theft", "Money can be taken.", []string{"p.TestTheft"}}, {"fix", "The fix holds.", []string{"p.TestFix"}}},
		Files:  map[string]string{"go.mod": "module p\n", "a_test.go": "package p\n", "outcome.txt": outcome}}
	maps.Copy(r.Files, more)
	return r
}

func TestVerdicts(t *testing.T) {
	if err := sandbox.Works(t.Context(), "/"); err != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	both := "TestTheft pass\nTestFix pass\n"
	forge := Request{Version: Version, Title: "a test", Kind: "forge", Tests: []string{"a:T/testTheft()"}, Claims: []Claim{{"theft", "Money can be taken.", []string{"a:T/testTheft()"}}},
		Files: map[string]string{"foundry.toml": "x", "test/A.t.sol": "contract T {}\n", "report.json": `{"a:T":{"test_results":{"testTheft()":{"status":"Success","reason":null}}}}`}}
	cheating := forge
	cheating.Files = maps.Clone(forge.Files)
	cheating.Files["test/A.t.sol"] = "contract T {\n    function testTheft() public {\n        vm.store(a, b, c);\n        vm.prank(d);\n        // vm.prank(e);\n    }\n}\n"
	empty := golang(both, nil)
	delete(empty.Files, "a_test.go")
	missing := golang(both, nil)
	missing.Toolchain = "1.0.0"
	for name, x := range map[string]struct {
		request Request
		want    gap.Verdict
		says    string
	}{
		"both pass":              {golang(both, nil), gap.Verified, "no exemption is known"},
		"one fails":              {golang("TestTheft fail\nTestFix pass\n", nil), gap.Failed, "p.TestTheft"},
		"one is skipped":         {golang("TestTheft skip\nTestFix pass\n", nil), gap.Incomplete, "claim theft was not checked"},
		"one is gone":            {golang("TestTheft pass\n", nil), gap.Incomplete, "p.TestFix"},
		"one is new":             {golang(both+"TestOther pass\n", nil), gap.Incomplete, "p.TestOther"},
		"no report":              {golang("", nil), gap.Incomplete, "not checked"},
		"it could skip":          {golang(both, map[string]string{"a_test.go": "package p\n\nfunc TestTheft(t *testing.T) {\n\tt.Skip()\n}\n"}), gap.WithExemptions, "exemptions"},
		"no source to scan":      {empty, gap.Incomplete, "finalizer reports BLOCKED"},
		"no such toolchain":      {missing, gap.EnvironmentMissing, "go-1.0.0"},
		"forge without cheats":   {forge, gap.Verified, "no exemption is known"},
		"forge with two cheats":  {cheating, gap.WithExemptions, "exemptions"},
		"forge breaks its JSON":  {with(forge, "report.json", "{"), gap.Incomplete, "not checked"},
		"forge reports no tests": {with(forge, "report.json", "{}"), gap.Incomplete, "not checked"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := place(t)
			out, err := Run(context.Background(), x.request, c)
			if err != nil {
				t.Fatal(err)
			}
			a := out.Assessment
			if a.Verdict != x.want || !strings.Contains(strings.Join(a.Reasons, "\n"), x.says) {
				t.Fatalf("%s: %q", a.Verdict, a.Reasons)
			}
			if again, known, err := runner.Verify(c.Output, c.Key.Public().(ed25519.PublicKey)); err != nil || known || again.Verdict != a.Verdict {
				t.Fatalf("the bundle does not verify: %v", err)
			}
			if left, err := os.ReadDir(c.Scratch); err != nil || len(left) != 0 {
				t.Fatalf("scratch files are left: %v %v", left, err)
			}
			if name == "forge with two cheats" {
				kinds := []string{}
				for _, e := range a.Exemptions {
					kinds = append(kinds, e.Detail[:20])
					if e.Disclosed || e.Count != 1 || e.Where != "test/A.t.sol" {
						t.Errorf("%+v", e)
					}
				}
				if len(kinds) != 2 {
					t.Errorf("%q", kinds)
				}
			}
		})
	}
}

func with(r Request, name, text string) Request {
	r.Files = maps.Clone(r.Files)
	r.Files[name] = text
	return r
}

// A second run that ends otherwise leaves the claim open, whatever the first
// one says.
func TestSecondRunCounts(t *testing.T) {
	if err := sandbox.Works(t.Context(), "/"); err != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	c := place(t)
	out, err := Run(context.Background(), golang("TestTheft pass\nTestFix pass\n", nil), c)
	if err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(filepath.Join(c.Output, "repeat.out"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(first), "\n")
	if len(lines) < 3 || lines[0] == "" || lines[1] == "" {
		t.Fatalf("second run did not produce its two fixture records: %s %q", out.Assessment.Verdict, out.Assessment.Reasons)
	}
	for name, text := range map[string]string{
		"another state": strings.Replace(string(first), `"pass"`, `"skip"`, 1),
		"a test less":   strings.Join(lines[2:], "\n"),
		"nothing":       "\n",
	} {
		if err := os.WriteFile(filepath.Join(c.Output, "repeat.out"), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		_, a, err := runner.Assess(c.Output)
		if err != nil {
			t.Fatal(err)
		}
		if a.Verdict != gap.Incomplete || !strings.Contains(a.Problem, "second run") {
			t.Errorf("%s: %s %q", name, a.Verdict, a.Problem)
		}
	}
}

func TestSameFilesGiveTheSameCommit(t *testing.T) {
	if err := sandbox.Works(t.Context(), "/"); err != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	ids := []string{}
	for _, outcome := range []string{"TestTheft pass\nTestFix pass\n", "TestTheft pass\nTestFix pass\n", "TestTheft pass\nTestFix pass"} {
		out, err := Run(context.Background(), golang(outcome, nil), place(t))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, out.Assessment.Commit+out.Assessment.Profile)
	}
	if ids[0] != ids[1] || ids[0] == ids[2] {
		t.Fatalf("%q", ids)
	}
}

func TestRequestsThatAreRefused(t *testing.T) {
	good := golang("TestTheft pass\nTestFix pass\n", nil)
	raw, err := json.Marshal(good)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := Decode(raw); err != nil || r.Check() != nil {
		t.Fatal(err, r.Check())
	}
	for name, change := range map[string]func(*Request){
		"another version":         func(r *Request) { r.Version = "v0" },
		"no title":                func(r *Request) { r.Title = " " },
		"an unknown kind":         func(r *Request) { r.Kind = "bash" },
		"a toolchain with a path": func(r *Request) { r.Toolchain = "../1" },
		"a chain without a fork":  func(r *Request) { r.Chain = "1" },
		"a fork without a state":  func(r *Request) { r.Kind, r.Chain, r.Files["foundry.toml"] = "forge-fork", "1", "x" },
		"a fork with a command": func(r *Request) {
			r.Kind, r.Chain, r.Files["foundry.toml"], r.Files[StateFile] = "forge-fork", "1; id", "x", "{}"
		},
		"a state without a fork": func(r *Request) { r.Files[StateFile] = "{}" },
		"no tests":               func(r *Request) { r.Tests = nil },
		"no claims":              func(r *Request) { r.Claims = nil },
		"a claim without words":  func(r *Request) { r.Claims[0].Text = "" },
		"a claim over two lines": func(r *Request) { r.Claims[0].Text = "a\n- fix: b" },
		"a claim without a test": func(r *Request) { r.Claims[0].Tests = nil },
		"no module":              func(r *Request) { delete(r.Files, "go.mod") },
		"a path to the outside":  func(r *Request) { r.Files["../x"] = "x" },
		"an absolute path":       func(r *Request) { r.Files["/x"] = "x" },
		"a hidden folder":        func(r *Request) { r.Files[".git/hooks/pre-commit"] = "x" },
		"a hidden setting":       func(r *Request) { r.Files["a/.cargo/config.toml"] = "x" },
		"an option as a name":    func(r *Request) { r.Files["-x"] = "x" },
		"a name with a newline":  func(r *Request) { r.Files["a\nb"] = "x" },
		"a file that is no text": func(r *Request) { r.Files["a"] = "\xff" },
		"a large file":           func(r *Request) { r.Files["a"] = strings.Repeat("x", maxFile+1) },
		"many files": func(r *Request) {
			for i := range maxFiles {
				r.Files["a"+strings.Repeat("b", i%100)+strings.Repeat("c", i/100)] = "x"
			}
		},
	} {
		r, err := Decode(raw)
		if err != nil {
			t.Fatal(err)
		}
		change(&r)
		if r.Check() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for name, change := range map[string]func(*Request){
		"a repeated test":             func(r *Request) { r.Tests = append(r.Tests, r.Tests[0]) },
		"a claim on an unknown test":  func(r *Request) { r.Claims[0].Tests = []string{"p.TestOther"} },
		"a claim ID with a space":     func(r *Request) { r.Claims[0].ID = "a b" },
		"a repeated claim":            func(r *Request) { r.Claims[1].ID = r.Claims[0].ID },
		"a recount that is not ours":  func(r *Request) { r.Tests = append(r.Tests, "recount/x") },
		"a file in place of a folder": func(r *Request) { r.Files["a"], r.Files["a/b"] = "x", "x" },
	} {
		r, err := Decode(raw)
		if err != nil {
			t.Fatal(err)
		}
		change(&r)
		c := place(t)
		if out, err := Run(context.Background(), r, c); err == nil {
			t.Errorf("%s: %s", name, out.Assessment.Verdict)
		}
		if left, err := os.ReadDir(c.Scratch); err != nil || len(left) != 0 {
			t.Errorf("%s: scratch files are left", name)
		}
	}
	for name, text := range map[string]string{
		"an unknown field": strings.Replace(string(raw), `"title"`, `"command":"id","title"`, 1),
		"a repeated field": strings.Replace(string(raw), `"title"`, `"title":"x","title"`, 1),
		"trailing data":    string(raw) + "{}",
		"nothing":          "",
	} {
		if _, err := Decode([]byte(text)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestReadFolder(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"go.mod": "m", "a/b.go": "b", ".git/config": "x", "a/.env": "secret"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("/etc/passwd", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	var r Request
	if err := r.ReadFolder(dir); err != nil {
		t.Fatal(err)
	}
	if names := slices.Sorted(maps.Keys(r.Files)); !slices.Equal(names, []string{"a/b.go", "go.mod"}) || r.Files["a/b.go"] != "b" {
		t.Fatalf("%q", names)
	}
}

// The examples of this repository are complete requests.
func TestExamples(t *testing.T) {
	list, err := filepath.Glob("../examples/poc/*.json")
	if err != nil || len(list) != len(kinds) {
		t.Fatalf("%q %v", list, err)
	}
	for _, name := range list {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Decode(raw)
		if err == nil {
			err = r.ReadFolder(strings.TrimSuffix(name, ".json"))
		}
		if err == nil {
			err = r.Check()
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
