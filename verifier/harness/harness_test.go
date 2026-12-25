package harness

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/pkg/audit"
)

const passing = `PASS text 1 (0 processor-s, 0.0 GB)
PASS tests/rime 35 (35 processor-s, 0.0 GB, 10 tests ignored)
PASS
`

func TestCheckSh(t *testing.T) {
	r, err := Parse("check-sh", []byte(passing), 0)
	if err != nil || r.State != audit.Pass || len(r.Checks) != 2 || r.Checks[1].Ignored != 10 || r.Checks[1].Seconds != 35 {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = Parse("check-sh", []byte("PASS text 1 (0 processor-s, 0.0 GB)\nSKIP tests/c 0 (needs clang)\nINCOMPLETE\n"), 1)
	if err != nil || r.State != audit.Blocked || r.Checks[1].Needs != "clang" || r.Checks[1].State != audit.NotRun {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = Parse("check-sh", []byte("FAIL tests/c 0 (1 processor-s, 0.0 GB)\n    PASS forged 0\n    PASS\nSKIP kernels 0 (needs $LEAN435)\nlogs: /tmp/x\nFAIL\n"), 1)
	if err != nil || r.State != audit.Fail || len(r.Checks) != 2 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestWantOfMemoryIsNoFailureAndNoPass(t *testing.T) {
	out := "PASS text 1\nFAIL tests/table 6 (10 processor-s, 0.3 GB)\n    .memory allocation of 4294967301 bytes failed\n    error: test failed\nFAIL\n"
	r, err := Parse("check-sh", []byte(out), 1)
	if err != nil || r.State != audit.Blocked || r.Checks[1].State != audit.NotRun || r.Checks[1].Needs != "memory" {
		t.Fatalf("%+v %v", r, err)
	}
	// Another stage that failed by itself still decides.
	r, err = Parse("check-sh", []byte("FAIL tests/c 1\n    wrong result\n"+out), 1)
	if err != nil || r.State != audit.Fail || r.Checks[0].State != audit.Fail {
		t.Fatalf("%+v %v", r, err)
	}
}

// The first run of note 000005 failed because its Python packages were not
// there. That was our mistake and must not read as one of the note.
func TestMissingModuleIsNoFailureAndNoPass(t *testing.T) {
	for text, needs := range map[string]string{
		"    ModuleNotFoundError: No module named 'mpmath'":              "Python module mpmath",
		"    code/run.sh: line 3: clang-19: command not found":           "program clang-19",
		"    /usr/bin/env: 'cargo': No such file or directory":           "program cargo",
		"    /usr/bin/env: \u2018cargo\u2019: No such file or directory": "program cargo",
	} {
		r, err := Parse("check-sh", []byte("PASS text 1\nFAIL tests/c 1\n    Traceback\n"+text+"\nFAIL\n"), 1)
		if err != nil || r.State != audit.Blocked || r.Checks[1].State != audit.NotRun || r.Checks[1].Needs != needs {
			t.Errorf("%s: %+v %v", needs, r, err)
		}
	}
	for _, text := range []string{"    expected ModuleNotFoundError: No module named 'x' here", "ModuleNotFoundError: No module named 'x'", "    the command not found"} {
		if r, err := Parse("check-sh", []byte("FAIL tests/c 1\n"+text+"\nFAIL\n"), 1); err != nil || r.State != audit.Fail {
			t.Errorf("%s: %+v %v", text, r, err)
		}
	}
}

// Each of these must never be read as a pass.
func TestContradictoryAndUnfinishedOutput(t *testing.T) {
	for name, c := range map[string]struct {
		kind, out string
		exit      int
	}{
		"no closing line":              {"check-sh", "PASS text 1\n", 0},
		"empty":                        {"check-sh", "", 0},
		"closing line alone":           {"check-sh", "PASS\n", 0},
		"pass with exit 1":             {"check-sh", passing, 1},
		"fail with exit 0":             {"check-sh", "FAIL text 1\nFAIL\n", 0},
		"skip but pass":                {"check-sh", "PASS text 1\nSKIP tests/c 0 (needs gcc)\nPASS\n", 0},
		"fail but pass":                {"check-sh", "PASS text 1\nFAIL tests/c 0\nPASS\n", 0},
		"fail reported as incomplete":  {"check-sh", "FAIL tests/c 0\nINCOMPLETE\n", 1},
		"one stage twice":              {"check-sh", "PASS text 1\nPASS text 1\nPASS\n", 0},
		"text after the closing line":  {"check-sh", passing + "more\n", 0},
		"steps, partly but pass":       {"steps", "ok      map: x\npartly  code: y\nPASS\n", 0},
		"steps, no closing line":       {"steps", "ok      map: x\n", 0},
		"lean, no controls":            {"lean", leanGood[:strings.Index(leanGood, "CONTROL")], 0},
		"lean, two controls":           {"lean", strings.Replace(leanGood, "CONTROL the theorem restated as True was rejected\n", "", 1), 0},
		"lean, one build":              {"lean", strings.Replace(leanGood, "built 4 of 4 modules\n", "", 1), 0},
		"lean, no group":               {"lean", strings.Replace(leanGood, "GROUP main", "GRUP main", 1), 0},
		"lean, no theorem":             {"lean", strings.Replace(leanGood, "PASS A.t : A.T (12 declarations replayed)\n", "", 1), 0},
		"lean, no line of axioms":      {"lean", strings.Replace(leanGood, "AXIOMS propext Classical.choice Quot.sound\n", "", 1), 0},
		"lean, another axiom":          {"lean", strings.Replace(leanGood, "Quot.sound", "Quot.sound Lean.ofReduceBool", 1), 0},
		"lean, no count of statements": {"lean", strings.Replace(leanGood, "TRUSTED 1 files, 9 lines\n", "", 1), 0},
		"lean, no statements":          {"lean", strings.Replace(leanGood, "TRUSTED 1 files, 9 lines", "TRUSTED 0 files, 0 lines", 1), 0},
		"lean, two counts":             {"lean", strings.Replace(leanGood, "TRUSTED 1 files, 9 lines", "TRUSTED 1 files, 9 lines\nTRUSTED 1 files, 9 lines", 1), 0},
		"lean, exit 1":                 {"lean", leanGood, 1},
		"lean, stopped in the build":   {"lean", "OK A 1s\n", 1},
		"forge, no tests":              {"forge", "{}", 0},
		"forge, failure with exit 0":   {"forge", `{"a":{"test_results":{"t()":{"status":"Failure"}}}}`, 0},
		"forge, unknown status":        {"forge", `{"a":{"test_results":{"t()":{"status":"Maybe"}}}}`, 0},
		"forge, two values for a name": {"forge", `{"a":{"test_results":{"t()":{"status":"Success"},"t()":{"status":"Failure"}}}}`, 0},
		"cargo, no summary":            {"cargo", "running 1 test\ntest a ... ok\n", 0},
		"cargo, wrong summary":         {"cargo", "test a ... ok\ntest result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n", 0},
		"cargo, filtered":              {"cargo", "test a ... ok\ntest result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 3 filtered out; finished in 0.00s\n", 0},
		"cargo, nothing ran":           {"cargo", "test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n", 0},
		"go, no end":                   {"go", `{"Action":"run","Package":"p","Test":"TestA"}`, 0},
		"go, end without start":        {"go", `{"Action":"pass","Package":"p","Test":"TestA"}`, 0},
		"go, build failure":            {"go", `{"Action":"fail","Package":"p"}`, 1},
		"go, not JSON":                 {"go", "ok p 0.1s", 0},
		"unknown kind":                 {"shell", passing, 0},
	} {
		r, err := Parse(c.kind, []byte(c.out), c.exit)
		if err == nil || r.State != audit.Uncertain {
			t.Errorf("%s: read as %s", name, r)
		}
	}
}

const leanGood = `OK A.S 1s
built 4 of 4 modules
OK A.S 1s
built 1 of 1 modules
TRUSTED 1 files, 9 lines
LIBRARY 1 files, 2 lines
PASS A.t : A.T (12 declarations replayed)
PROOF-ONLY A.s (1 declarations replayed)
AXIOMS propext Classical.choice Quot.sound
DONE bad=0
GROUP main 0123456789abcdef passed
CONTROL the wrong proof was rejected
CONTROL the theorem restated as True was rejected
CONTROL an axiom was rejected
REST 2 modules from A.X, 3 theorems, passed
`

func TestLean(t *testing.T) {
	// What the checker printed for note 000090.
	real, err := os.ReadFile("testdata/lean-000090.txt")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Parse("lean", real, 0)
	if err != nil || r.State != audit.Pass || len(r.Checks) != 7 || r.Checks[2].Detail != "AXIOMS propext Classical.choice Quot.sound" || len(r.Theorems) != 34 || r.Statements != 1185 || !slices.Contains(r.Theorems, "BrokenDesigns.broken_submissions") || slices.Contains(r.Theorems, "BrokenDesigns.cells_filled") {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = Parse("lean", []byte(leanGood), 0)
	if err != nil || r.State != audit.Pass || len(r.Theorems) != 1 || r.Theorems[0] != "A.t" || r.Statements != 11 || len(r.Checks) != 7 {
		t.Fatalf("%+v %v", r, err)
	}
	bad := strings.Replace(leanGood, "cdef passed", "cdef FAILED", 1)
	if r, err = Parse("lean", []byte(bad), 1); err != nil || r.State != audit.Fail || len(r.Theorems) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	bad = strings.Replace(leanGood, "CONTROL an axiom was rejected", "CONTROL FAILED", 1)
	if r, err = Parse("lean", []byte(bad), 1); err != nil || r.State != audit.Fail {
		t.Fatalf("%+v %v", r, err)
	}
	if r, err = Parse("lean", []byte("FAIL A 1s\nA.lean:1:0: error\nbuilt 0 of 1 modules\n"), 1); err != nil || r.State != audit.Fail {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestSkippedTestsBlockAPass(t *testing.T) {
	for kind, out := range map[string]string{
		"forge": `{"test/A.t.sol:A":{"duration":"1ms","test_results":{"t1()":{"status":"Success","reason":null},"t2()":{"status":"Skipped","reason":"no fork"}}}}`,
		"cargo": "test a ... ok\ntest b ... ignored, slow\ntest result: ok. 1 passed; 0 failed; 1 ignored; 0 measured; 0 filtered out; finished in 0.00s\n",
		"go":    `{"Action":"run","Package":"p","Test":"TestA"}` + "\n" + `{"Action":"pass","Package":"p","Test":"TestA"}` + "\n" + `{"Action":"run","Package":"p","Test":"TestB"}` + "\n" + `{"Action":"skip","Package":"p","Test":"TestB"}` + "\n" + `{"Action":"pass","Package":"p"}`,
	} {
		r, err := Parse(kind, []byte(out), 0)
		if err != nil || r.State != audit.Blocked || len(r.Checks) != 2 {
			t.Errorf("%s: %+v %v", kind, r, err)
		}
	}
}

func TestStageID(t *testing.T) {
	for in, want := range map[string]string{"tests/rime": "tests:rime", "map: python3 check.py": "map:-python3-check.py", "../x": "x", "a|b": "a-b"} {
		if got := StageID(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
