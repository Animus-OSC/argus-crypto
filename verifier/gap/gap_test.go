package gap

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/harness"
	"github.com/Animus-OSC/argus-open/verifier/scan"
)

func clean() Input {
	return Input{
		Audit:    audit.Pass,
		Expected: []string{"build", "group/main", "recount/designs"},
		Report: harness.Report{State: audit.Pass, Theorems: []string{"A.main"}, Checks: []harness.Check{
			{Name: "build", State: audit.Pass}, {Name: "group/main", State: audit.Pass}, {Name: "recount/designs", State: audit.Pass}}},
		Claims: []Claim{
			{ID: "theorem", Headline: true, Support: ByCheck, Evidence: []string{"theorem:A.main", "stage:group/main"}},
			{ID: "number", Headline: true, Support: ByCheck, Evidence: []string{"recount:designs"}},
		},
		Repeated: true,
	}
}

func TestCleanRun(t *testing.T) {
	if r := Evaluate(clean()); r.Verdict != Verified || len(r.Exemptions) != 0 {
		t.Fatalf("%+v", r)
	}
}

// The central promise: none of these is ever VERIFIED, and each gets the
// verdict that its definition asks for.
func TestNothingHiddenIsVerified(t *testing.T) {
	sorry := scan.Hit{Class: scan.Placeholder, Word: "sorry", Path: "lean/A.lean", Line: 3, Within: "A.helper"}
	for name, c := range map[string]struct {
		change func(*Input)
		want   Verdict
	}{
		"sorry in the claimed theorem": {func(in *Input) { h := sorry; h.Within = "A.main"; in.Hits = []scan.Hit{h} }, Overclaimed},
		"axiom named as the theorem": {func(in *Input) {
			in.Hits = []scan.Hit{{Class: scan.Axiom, Word: "axiom", Path: "lean/A.lean", Within: "A.main"}}
		}, Overclaimed},
		"sorry elsewhere":        {func(in *Input) { in.Hits = []scan.Hit{sorry} }, Incomplete},
		"sorry outside any name": {func(in *Input) { h := sorry; h.Within = ""; in.Hits = []scan.Hit{h} }, Incomplete},
		"one sorry more than was reviewed": {func(in *Input) {
			in.Hits = []scan.Hit{sorry, sorry}
			in.Rules = []Rule{{Class: scan.Placeholder, Word: "sorry", Prefix: "lean/", Count: 1, Reason: "statement only"}}
		}, Incomplete},
		"a rule for hits that are gone": {func(in *Input) {
			in.Rules = []Rule{{Class: scan.Placeholder, Word: "sorry", Prefix: "lean/", Count: 1, Reason: "statement only"}}
		}, Incomplete},
		"a rule without a reason": {func(in *Input) {
			in.Hits = []scan.Hit{sorry}
			in.Rules = []Rule{{Class: scan.Placeholder, Word: "sorry", Prefix: "lean/", Count: 1}}
		}, Incomplete},
		"native_decide, unexplained": {func(in *Input) {
			in.Hits = []scan.Hit{{Class: scan.CompilerTrust, Word: "native_decide", Path: "A.lean"}}
		}, Incomplete},
		"native_decide, reviewed": {func(in *Input) {
			in.Hits = []scan.Hit{{Class: scan.CompilerTrust, Word: "native_decide", Path: "A.lean"}}
			in.Rules = []Rule{{Class: scan.CompilerTrust, Word: "native_decide", Prefix: "", Count: 1, Exempts: true, Reason: "tagged compiler"}}
		}, WithExemptions},
		"skipped test in the source":          {func(in *Input) { in.Hits = []scan.Hit{{Class: scan.SkippedTest, Word: "t.Skip", Path: "a_test.go"}} }, Incomplete},
		"ignored tests in a pass":             {func(in *Input) { in.Report.Checks[0].Ignored = 3 }, WithExemptions},
		"a proof of formal statements":        {func(in *Input) { in.Report.Statements = 210 }, WithExemptions},
		"a reviewed caveat":                   {func(in *Input) { in.Exemptions = []Exemption{{Kind: "environment", Origin: "environment"}} }, WithExemptions},
		"skipped check":                       {func(in *Input) { in.Report.Checks[0].State = audit.NotRun; in.Audit = audit.Blocked }, Incomplete},
		"skipped check that the audit missed": {func(in *Input) { in.Report.Checks[0].State = audit.NotRun }, Incomplete},
		"check for want of a tool": {func(in *Input) {
			in.Report.Checks[0].State, in.Report.Checks[0].Needs = audit.NotRun, "clang"
			in.Audit = audit.Blocked
		}, EnvironmentMissing},
		"planned check not reported": {func(in *Input) { in.Report.Checks = in.Report.Checks[1:] }, Incomplete},
		"nothing ran":                {func(in *Input) { in.Report = harness.Report{}; in.Audit = audit.Blocked }, Incomplete},
		"nothing ran for want of memory": {func(in *Input) {
			in.Report, in.Audit = harness.Report{}, audit.Blocked
			in.Missing = []Missing{{"memory", "needs 8 GB"}}
		}, EnvironmentMissing},
		"failed check":      {func(in *Input) { in.Report.Checks[0].State = audit.Fail; in.Audit = audit.Fail }, Failed},
		"failed audit only": {func(in *Input) { in.Audit = audit.Fail }, Failed},
		"failed check among missing tools": {func(in *Input) {
			in.Report.Checks[0].State, in.Report.Checks[1].State = audit.Fail, audit.NotRun
			in.Missing, in.Audit = []Missing{{"clang", "x"}}, audit.Blocked
		}, Failed},
		"a recount contradicts the claim": {func(in *Input) { in.Report.Checks[2].State = audit.Fail; in.Audit = audit.Fail }, Overclaimed},
		"a recount and a check fail": {func(in *Input) {
			in.Report.Checks[2].State, in.Report.Checks[0].State, in.Audit = audit.Fail, audit.Fail, audit.Fail
		}, Failed},
		"uncertain run":            {func(in *Input) { in.Report, in.Audit = harness.Report{State: audit.Uncertain}, audit.Uncertain }, Incomplete},
		"unknown audit state":      {func(in *Input) { in.Audit = "" }, Incomplete},
		"theorem that did not run": {func(in *Input) { in.Report.Theorems = nil }, Incomplete},
		"claim without evidence":   {func(in *Input) { in.Claims[0].Evidence = nil }, Incomplete},
		"claim with a wrong kind":  {func(in *Input) { in.Claims[0].Evidence = []string{"trust:me"} }, Incomplete},
		"claim at a deeper level":  {func(in *Input) { in.Claims[0].Support = ByRecord }, Incomplete},
		"claim beyond the proofs":  {func(in *Input) { in.Claims[0].Support = Unformalized }, Overclaimed},
		"the same, disclosed":      {func(in *Input) { in.Claims[0].Support, in.Claims[0].Limit = Unformalized, &Quote{} }, WithExemptions},
		"no headline claim":        {func(in *Input) { in.Claims[0].Headline, in.Claims[1].Headline = false, false }, Incomplete},
		"checks that ran once":     {func(in *Input) { in.Repeated = false }, WithExemptions},
		"no claims":                {func(in *Input) { in.Claims = nil }, Incomplete},
		"no plan":                  {func(in *Input) { in.Expected = nil }, Incomplete},
	} {
		in := clean()
		c.change(&in)
		r := Evaluate(in)
		if r.Verdict != c.want {
			t.Errorf("%s: %s, want %s (%s)", name, r.Verdict, c.want, strings.Join(r.Reasons, "; "))
		}
		if r.Verdict == Verified || len(r.Reasons) == 0 {
			t.Errorf("%s: %s without a reason", name, r.Verdict)
		}
	}
}

// Random inputs: a VERIFIED result always has every property of its definition.
func TestVerifiedImpliesItsDefinition(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	states := []audit.State{audit.Pass, audit.Pass, audit.Pass, audit.Fail, audit.Blocked, audit.NotRun, audit.Uncertain}
	clean, exempt := 0, 0
	for range 200000 {
		in := Input{Audit: states[rnd.IntN(len(states))], Expected: []string{"a", "b", "recount/c"}}
		for _, name := range []string{"a", "b", "recount/c"} {
			if rnd.IntN(12) > 0 {
				c := harness.Check{Name: name, State: states[rnd.IntN(len(states))]}
				if rnd.IntN(12) == 0 {
					c.Ignored = 1
				}
				if rnd.IntN(12) == 0 {
					c.Needs = "tool"
				}
				in.Report.Checks = append(in.Report.Checks, c)
			}
		}
		if rnd.IntN(4) > 0 {
			in.Report.Theorems = []string{"t"}
		}
		if rnd.IntN(3) == 0 {
			in.Report.Statements = 1 + rnd.IntN(9)
		}
		for i := range rnd.IntN(3) {
			c := Claim{ID: string(rune('x' + i)), Headline: rnd.IntN(3) > 0, Support: []Support{ByCheck, ByCheck, ByCheck, ByRecord, Unformalized}[rnd.IntN(5)], Evidence: []string{[]string{"stage:a", "theorem:t", "recount:c", "stage:none"}[rnd.IntN(4)]}}
			if rnd.IntN(2) == 0 {
				c.Limit = &Quote{}
			}
			in.Claims = append(in.Claims, c)
		}
		if rnd.IntN(8) == 0 {
			in.Hits = []scan.Hit{{Class: []scan.Class{scan.Placeholder, scan.Axiom, scan.Opaque}[rnd.IntN(3)], Within: []string{"t", "u", ""}[rnd.IntN(3)]}}
		}
		if rnd.IntN(8) == 0 {
			in.Missing = []Missing{{"m", "d"}}
		}
		in.Repeated = rnd.IntN(4) > 0
		r := Evaluate(in)
		if !slices.Contains(Verdicts, r.Verdict) {
			t.Fatal("no verdict")
		}
		if r.Verdict != Verified && r.Verdict != WithExemptions {
			continue
		}
		clean++
		bad := in.Audit != audit.Pass || len(in.Report.Checks) != 3 || len(r.Missing) > 0 || len(r.Unexplained) > 0
		for _, c := range in.Report.Checks {
			bad = bad || c.State != audit.Pass
		}
		headlines := 0
		for i, c := range r.Claims {
			if c.Headline {
				headlines++
				bad = bad || c.Status != Checked && (r.Verdict == Verified || c.Status != Beyond || in.Claims[i].Limit == nil)
			}
		}
		if r.Verdict == Verified {
			bad = bad || len(r.Exemptions) > 0 || !in.Repeated || in.Report.Statements > 0
		} else {
			exempt++
		}
		if bad || headlines == 0 {
			t.Fatalf("%+v\ngives %+v", in, r)
		}
	}
	if clean < 100 || exempt < 100 || clean == exempt {
		t.Fatalf("the sample is too thin: %d good, %d with exemptions", clean, exempt)
	}
}
