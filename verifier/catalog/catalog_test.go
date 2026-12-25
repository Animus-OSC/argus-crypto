package catalog

import (
	"encoding/json"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/verifier/gap"
)

// Every recount script starts from the same few lines, which decide what PASS
// and FAIL mean. A change of them has to reach all scripts.
const preamble = `FAILED = []


def check(name, claimed, found, how):
    """Compares a number of the note with what its files give."""
    same = claimed == found
    print(f"{'PASS' if same else 'FAIL'} recount/{name} 0")
    print(f"    the note says {claimed}; {how} gives {found}")
    if not same:
        FAILED.append(name)
`

// The one program that a recount may start is the harness's own tool for its
// stored runs.
const asked = `def stored(*stale):
    """Asks the harness's own record.py which stored runs of check.sh were made from the published files."""
    said = subprocess.run(["python3", "../../tools/check/record.py", "check"], capture_output=True, text=True).stdout
    state = dict(re.findall(r"^results/(check-\w+)\.txt (holds|was made from other files)", said, re.M))
    same = bool(state) and {name for name, s in state.items() if s != "holds"} == set(stale)
    print(f"{'PASS' if same else 'FAIL'} recount/stored-records 0")
    print("    record.py says: " + "; ".join(f"{name} {s}" for name, s in sorted(state.items())))
    if not same:
        FAILED.append("stored-records")
`

func TestEmbeddedProfiles(t *testing.T) {
	ids, err := IDs()
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) < 15 {
		t.Fatalf("only %d profiles", len(ids))
	}
	used := map[string]bool{}
	for _, id := range ids {
		p, raw, err := Get(id)
		if err != nil || !Known(id, raw) || Known(id, append(raw, ' ')) {
			t.Fatalf("%s: %v", id, err)
		}
		headlines := 0
		for _, c := range p.Claims {
			if c.Headline {
				headlines++
			}
		}
		if headlines == 0 {
			t.Errorf("%s maps no headline claim", id)
		}
		if p.Commit != "a9d52cd52f439085d5bcb306a8c318cd258878e9" {
			t.Errorf("%s is pinned to another commit than the ledger", id)
		}
		if p.Runner.Script != "" {
			used[p.Runner.Script] = true
		}
		recounts := slices.ContainsFunc(p.Stages, func(s Stage) bool { return strings.HasPrefix(s.Name, RecountPrefix) })
		if recounts != p.Recounts() {
			t.Errorf("%s: its script and its recounts do not belong together", id)
		}
	}
	scripts, err := fs.ReadDir(files, "scripts")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range scripts {
		raw, err := Script(d.Name())
		if err != nil {
			t.Fatal(err)
		}
		if !used[d.Name()] {
			t.Errorf("no profile uses %s", d.Name())
		}
		text := string(raw)
		if strings.HasSuffix(d.Name(), ".py") && (!strings.Contains(text, preamble) && !strings.Contains(text, "FAILED = []\n\n\n"+asked) || !strings.HasSuffix(text, "\nprint(\"FAIL\" if FAILED else \"PASS\")\nsys.exit(1 if FAILED else 0)\n")) {
			t.Errorf("%s does not decide PASS and FAIL as the other scripts do", d.Name())
		}
		if strings.Contains(text, asked) {
			text = strings.Replace(strings.Replace(text, asked, "", 1), "import subprocess\n", "", 1)
		}
		if regexp.MustCompile(`\b(subprocess|socket|urllib|requests|eval|exec)\b`).MatchString(text) && strings.HasSuffix(d.Name(), ".py") {
			t.Errorf("%s does more than read and count", d.Name())
		}
	}
}

func TestDecodeRefuses(t *testing.T) {
	_, raw, err := Get("crypto-notes/000013/quick")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(raw); err != nil {
		t.Fatal(err)
	}
	runner := func(m map[string]any) map[string]any { return m["runner"].(map[string]any) }
	claim := func(m map[string]any) map[string]any { return m["claims"].([]any)[0].(map[string]any) }
	for name, change := range map[string]func(map[string]any){
		"another version":         func(m map[string]any) { m["version"] = "argus.crypto-profile/v2" },
		"an unknown field":        func(m map[string]any) { m["command"] = "id" },
		"a name with a path":      func(m map[string]any) { m["id"] = "../x" },
		"no commit":               func(m map[string]any) { m["commit"] = "" },
		"a branch as commit":      func(m map[string]any) { m["commit"] = "main" },
		"a folder outside":        func(m map[string]any) { m["folder"] = "../../etc" },
		"an unpinned folder":      func(m map[string]any) { m["trees"] = map[string]any{} },
		"an unknown runner":       func(m map[string]any) { runner(m)["kind"] = "bash" },
		"an unknown level":        func(m map[string]any) { runner(m)["level"] = "quick; id" },
		"an option as argument":   func(m map[string]any) { runner(m)["args"] = []any{"--record"} },
		"a path as argument":      func(m map[string]any) { runner(m)["args"] = []any{"../x"} },
		"a setting of the runner": func(m map[string]any) { runner(m)["env"] = map[string]any{"PATH": "/tmp"} },
		"a setting of the loader": func(m map[string]any) { runner(m)["env"] = map[string]any{"LD_PRELOAD": "/tmp/x"} },
		"a command as setting":    func(m map[string]any) { runner(m)["env"] = map[string]any{"X": "$(id)"} },
		"a project for check.sh":  func(m map[string]any) { runner(m)["project"] = "x" },
		"a subset for check.sh":   func(m map[string]any) { runner(m)["umbrella"] = []any{"Mathlib.Order.Basic"} },
		"a script without digest": func(m map[string]any) { runner(m)["script"] = "x.py" },
		"a script with a path":    func(m map[string]any) { runner(m)["script"] = "../x.py" },
		"a tool with a path":      func(m map[string]any) { runner(m)["tools"] = []any{"../../bin"} },
		"no memory":               func(m map[string]any) { runner(m)["memory_mb"] = 0 },
		"fewer than no processes": func(m map[string]any) { runner(m)["processes"] = -1 },
		"too many processes":      func(m map[string]any) { runner(m)["processes"] = 1<<20 + 1 },
		"no time limit":           func(m map[string]any) { runner(m)["wall_seconds"] = 0 },
		"no checks":               func(m map[string]any) { m["stages"] = []any{} },
		"a repeated check":        func(m map[string]any) { s := m["stages"].([]any); m["stages"] = append(s, s[0]) },
		"a recount without script": func(m map[string]any) {
			m["stages"] = append(m["stages"].([]any), map[string]any{"name": "recount/x", "kind": "custom"})
		},
		"unknown evidence":          func(m map[string]any) { claim(m)["evidence"] = []any{"stage:other"} },
		"a theorem without Lean":    func(m map[string]any) { claim(m)["evidence"] = []any{"theorem:X.y"} },
		"a check without evidence":  func(m map[string]any) { claim(m)["evidence"] = []any{} },
		"a record without a reason": func(m map[string]any) { claim(m)["support"] = "record" },
		"an unknown support":        func(m map[string]any) { claim(m)["support"] = "trust" },
		"a quote without a line":    func(m map[string]any) { claim(m)["quote"].(map[string]any)["line"] = 0 },
		"a rule without a reason": func(m map[string]any) {
			m["rules"] = []any{map[string]any{"class": "placeholder", "word": "sorry", "prefix": "", "count": 1, "exempts": false, "reason": ""}}
		},
		"a rule for any number": func(m map[string]any) {
			m["rules"] = []any{map[string]any{"class": "placeholder", "word": "sorry", "prefix": "", "count": 0, "exempts": false, "reason": "x"}}
		},
		"an exemption that poses as a finding of the scan": func(m map[string]any) {
			m["exemptions"] = []any{map[string]any{"kind": "x", "origin": "scan", "disclosed": true, "where": "x", "detail": "x", "count": 1}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			change(m)
			changed, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			if p, err := Decode(changed); err == nil {
				t.Fatalf("accepted: %+v", p.Runner)
			}
		})
	}
	for name, text := range map[string]string{
		"empty":           "",
		"trailing data":   string(raw) + "{}",
		"a repeated name": strings.Replace(string(raw), `"version"`, `"version": "x", "version"`, 1),
	} {
		if _, err := Decode([]byte(text)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestUnknownNames(t *testing.T) {
	if _, _, err := Get("crypto-notes/999999/quick"); err == nil {
		t.Error("an unknown profile was found")
	}
	for _, name := range []string{"", "x.py", "../catalog.go", "note-000009", "note 1.py"} {
		if _, err := Script(name); err == nil {
			t.Errorf("a script %q was found", name)
		}
	}
	if p, _, _ := Get("crypto-notes/000003/quick"); len(p.Names()) != len(p.Stages) || !slices.ContainsFunc(p.Claims, func(c gap.Claim) bool { return c.Support == gap.ByCheck }) {
		t.Error("the names or claims are incomplete")
	}
}
