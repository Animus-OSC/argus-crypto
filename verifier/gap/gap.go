// Package gap compares what a note claims with what was checked.
//
// The verdict is a pure function of its input, so that a reader of a sealed
// bundle can compute it again. No model takes part in it.
package gap

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/harness"
	"github.com/Animus-OSC/argus-open/verifier/scan"
)

type Verdict string

const (
	// Verified: every headline claim is mapped to a check that ran and passed
	// here twice, and no exemption of any kind is known.
	Verified Verdict = "VERIFIED"
	// WithExemptions: the checks passed, with exemptions that are listed.
	WithExemptions Verdict = "VERIFIED_WITH_EXEMPTIONS"
	// Overclaimed: an executed count or proof contradicts a headline claim, or
	// the claim goes beyond its evidence and the note does not say so.
	Overclaimed Verdict = "OVERCLAIMED"
	// Incomplete: a planned check or a headline claim was not checked here.
	Incomplete Verdict = "INCOMPLETE"
	// EnvironmentMissing: the reason is a tool, memory, processes or a processor feature.
	EnvironmentMissing Verdict = "ENVIRONMENT_MISSING"
	// Failed: a check ran to its end and failed.
	Failed Verdict = "FAILED"
)

var Verdicts = []Verdict{Verified, WithExemptions, Overclaimed, Incomplete, EnvironmentMissing, Failed}

// Quote is a place in the pinned source, checked word for word at run time.
type Quote struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type Support string

const (
	// ByCheck: the listed evidence decides the claim.
	ByCheck Support = "check"
	// ByRecord: the note checks it at a level that this profile does not run.
	ByRecord Support = "record"
	// Unformalized: the note argues for it on paper, by measurement elsewhere or by assumption.
	Unformalized Support = "unformalized"
)

// Claim is one statement of a note, quoted, with the checks that decide it.
type Claim struct {
	ID       string  `json:"id"`
	Quote    Quote   `json:"quote"`
	Headline bool    `json:"headline"`
	Support  Support `json:"support"`
	// Evidence names checks ("stage:NAME"), theorems ("theorem:NAME") or
	// recounts of a number in the claim ("recount:NAME").
	Evidence []string `json:"evidence"`
	// Limit is where the note itself says how far the claim goes.
	Limit *Quote `json:"limit"`
	// Gap says in our words what the evidence leaves open.
	Gap string `json:"gap"`
}

type Status string

const (
	Checked      Status = "CHECKED"      // all its evidence passed here
	Contradicted Status = "CONTRADICTED" // executed evidence says otherwise
	Broken       Status = "CHECK_FAILED" // a check under it failed
	NotChecked   Status = "NOT_CHECKED"  // its evidence did not run here
	Beyond       Status = "BEYOND_CHECKS"
)

type ClaimResult struct {
	ID       string `json:"id"`
	Headline bool   `json:"headline"`
	Status   Status `json:"status"`
	Detail   string `json:"detail"`
}

// Exemption is anything that a pass leaves out.
type Exemption struct {
	Kind   string `json:"kind"`
	Origin string `json:"origin"` // harness, scan, catalog or environment
	// Disclosed tells whether the note, or its harness, says so itself.
	Disclosed bool   `json:"disclosed"`
	Where     string `json:"where"`
	Detail    string `json:"detail"`
	Count     int    `json:"count"`
}

// Missing is a tool, an amount of memory, a number of processes or a processor
// feature that the run lacked.
type Missing struct {
	What   string `json:"what"`
	Detail string `json:"detail"`
}

// Rule explains hits of the scanner, which were read and judged one by one.
type Rule struct {
	Class  scan.Class `json:"class"`
	Word   string     `json:"word"`
	Prefix string     `json:"prefix"` // of the path
	Count  int        `json:"count"`  // exactly this many
	// Exempts is set if the hits still weaken a claim, as native_decide does.
	Exempts bool   `json:"exempts"`
	Reason  string `json:"reason"`
}

type Input struct {
	Audit      audit.State
	Expected   []string // the checks that the catalog lists for the harness
	Report     harness.Report
	Claims     []Claim
	Hits       []scan.Hit
	Rules      []Rule
	Exemptions []Exemption // reviewed ones of the catalog and those of the environment
	Missing    []Missing
	// Repeated tells that all checks ran a second time, on fresh files, and
	// ended alike. A clean result needs that: one pass can be luck.
	Repeated bool
}

type Result struct {
	Verdict    Verdict       `json:"verdict"`
	Reasons    []string      `json:"reasons"`
	Claims     []ClaimResult `json:"claims"`
	Exemptions []Exemption   `json:"exemptions"`
	// Unexplained are hits of the scanner that no reviewed rule accounts for.
	Unexplained []scan.Hit `json:"unexplained"`
	Missing     []Missing  `json:"missing"`
}

// Evaluate applies the rules. Whatever is unknown counts against a clean result.
func Evaluate(in Input) Result {
	r := Result{Reasons: []string{}, Claims: []ClaimResult{}, Exemptions: []Exemption{}, Unexplained: []scan.Hit{}, Missing: []Missing{}}
	r.Missing = append(r.Missing, in.Missing...)
	states := map[string]audit.State{}
	for _, c := range in.Report.Checks {
		states[c.Name] = c.State
		if c.Needs != "" {
			r.Missing = append(r.Missing, Missing{c.Needs, "needed by " + c.Name})
		}
		if c.Ignored > 0 {
			r.Exemptions = append(r.Exemptions, Exemption{Kind: "ignored-tests", Origin: "harness", Disclosed: true, Where: c.Name, Detail: "the check passed without them", Count: c.Ignored})
		}
	}
	if n := in.Report.Statements; n > 0 {
		r.Exemptions = append(r.Exemptions, Exemption{Kind: "formal-statements", Origin: "harness", Disclosed: true, Where: "statements-alone", Count: n,
			Detail: "Lean proves what these lines of definitions and statements say; that the quoted sentences say the same is our reading, which no program checks"})
	}
	r.scan(in)
	r.Exemptions = append(r.Exemptions, in.Exemptions...)

	placeholders := map[string]scan.Hit{}
	for _, h := range r.Unexplained {
		if h.Within != "" && (h.Class == scan.Placeholder || h.Class == scan.Axiom) {
			placeholders[h.Within] = h
		}
	}
	headlines := 0
	for _, c := range in.Claims {
		status, detail := decide(c, states, in.Report.Theorems, placeholders)
		r.Claims = append(r.Claims, ClaimResult{c.ID, c.Headline, status, detail})
		if c.Headline {
			headlines++
		}
		if status == Beyond && c.Limit != nil {
			r.Exemptions = append(r.Exemptions, Exemption{Kind: "unformalized-claim", Origin: "catalog", Disclosed: true, Where: fmt.Sprintf("%s:%d", c.Limit.File, c.Limit.Line), Detail: c.ID + ": " + c.Gap, Count: 1})
		}
	}

	failed := in.Audit == audit.Fail
	for _, c := range in.Report.Checks {
		if c.State == audit.Fail {
			failed = true
			r.Reasons = append(r.Reasons, "check "+c.Name+" failed")
		}
	}
	if failed && len(r.Reasons) == 0 {
		r.Reasons = append(r.Reasons, "the audit finalizer reports FAIL")
	}
	over, open := false, false
	for i, c := range r.Claims {
		if !c.Headline {
			continue
		}
		switch c.Status {
		case Contradicted:
			over = true
			r.Reasons = append(r.Reasons, "claim "+c.ID+" is contradicted: "+c.Detail)
		case Beyond:
			if in.Claims[i].Limit == nil {
				over = true
				r.Reasons = append(r.Reasons, "claim "+c.ID+" goes beyond its evidence, and the note does not say so: "+c.Detail)
			}
		case NotChecked:
			open = true
			r.Reasons = append(r.Reasons, "claim "+c.ID+" was not checked here: "+c.Detail)
		}
	}
	for _, name := range in.Expected {
		if _, ok := states[name]; !ok {
			open = true
			r.Reasons = append(r.Reasons, "check "+name+" was planned and not reported")
		} else if states[name] == audit.Uncertain {
			open = true
			r.Reasons = append(r.Reasons, "check "+name+" ended without a usable result")
		} else if states[name] != audit.Pass && states[name] != audit.Fail {
			open = true
			r.Reasons = append(r.Reasons, "check "+name+" did not run")
		}
	}
	for _, c := range in.Report.Checks {
		if !slices.Contains(in.Expected, c.Name) {
			open = true
			r.Reasons = append(r.Reasons, "check "+c.Name+" was reported and not planned")
		}
	}
	if len(in.Expected) == 0 {
		open = true
		r.Reasons = append(r.Reasons, "no check was planned")
	}
	if headlines == 0 {
		open = true
		r.Reasons = append(r.Reasons, "no headline claim is mapped")
	}
	if len(r.Unexplained) > 0 {
		open = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("%d places need review, the first %s:%d (%s)", len(r.Unexplained), r.Unexplained[0].Path, r.Unexplained[0].Line, r.Unexplained[0].Word))
	}
	if in.Audit != audit.Pass && !failed {
		open = true
		r.Reasons = append(r.Reasons, "the audit finalizer reports "+string(in.Audit))
	}
	for _, m := range r.Missing {
		r.Reasons = append(r.Reasons, "missing: "+m.What+" ("+m.Detail+")")
	}

	switch {
	case failed && !slices.ContainsFunc(in.Report.Checks, func(c harness.Check) bool { return c.State == audit.Fail && !recount(c.Name) }) && over:
		// Only our own recounts of a claim failed: the software did not.
		r.Verdict = Overclaimed
	case failed:
		r.Verdict = Failed
	case over:
		r.Verdict = Overclaimed
	case len(r.Missing) > 0:
		r.Verdict = EnvironmentMissing
	case open:
		r.Verdict = Incomplete
	case len(r.Exemptions) > 0 || !in.Repeated:
		r.Verdict = WithExemptions
		r.Reasons = append(r.Reasons, "every headline claim was checked here, with the listed exemptions")
		if !in.Repeated {
			r.Exemptions = append(r.Exemptions, Exemption{Kind: "single-run", Origin: "environment", Disclosed: true, Where: "all checks", Count: 1, Detail: "they ran once here, so that this result does not show that they pass every time"})
		}
	default:
		r.Verdict = Verified
		r.Reasons = append(r.Reasons, "every headline claim was checked twice here, and no exemption is known")
	}
	return r
}

func recount(name string) bool { return strings.HasPrefix(name, "recount/") }

// decide gives the status of one claim. Evidence that is absent, or that failed
// to run, never counts for it.
func decide(c Claim, states map[string]audit.State, theorems []string, placeholders map[string]scan.Hit) (Status, string) {
	for _, e := range c.Evidence {
		if name, ok := strings.CutPrefix(e, "theorem:"); ok {
			if h, hit := placeholders[name]; hit {
				return Contradicted, fmt.Sprintf("%s contains %q at %s:%d", name, h.Word, h.Path, h.Line)
			}
		}
	}
	if c.Support == Unformalized {
		return Beyond, c.Gap
	}
	if c.Support != ByCheck || len(c.Evidence) == 0 {
		return NotChecked, c.Gap
	}
	var open []string
	for _, e := range c.Evidence {
		kind, name, _ := strings.Cut(e, ":")
		state := audit.NotRun
		switch kind {
		case "stage":
			if s, ok := states[name]; ok {
				state = s
			}
		case "recount":
			if s, ok := states["recount/"+name]; ok {
				state = s
			}
			if state == audit.Fail {
				return Contradicted, "the recount " + name + " gives another result"
			}
		case "theorem":
			if slices.Contains(theorems, name) {
				state = audit.Pass
			}
		}
		switch state {
		case audit.Pass:
		case audit.Fail:
			return Broken, name + " failed"
		default:
			open = append(open, name)
		}
	}
	if len(open) > 0 {
		return NotChecked, "no passing run of " + strings.Join(open, ", ")
	}
	return Checked, strings.Join(c.Evidence, ", ")
}

// scan matches the hits with the rules. A rule holds only for its exact number
// of hits: one more hit than was reviewed makes all of them unexplained.
func (r *Result) scan(in Input) {
	left := []scan.Hit{}
	for _, h := range in.Hits {
		if h.Class.Gating() {
			left = append(left, h)
		}
	}
	for _, rule := range in.Rules {
		match := func(h scan.Hit) bool {
			return h.Class == rule.Class && h.Word == rule.Word && strings.HasPrefix(h.Path, rule.Prefix)
		}
		n := 0
		for _, h := range left {
			if match(h) {
				n++
			}
		}
		if n != rule.Count || rule.Reason == "" {
			if n == 0 {
				r.Unexplained = append(r.Unexplained, scan.Hit{Class: rule.Class, Word: rule.Word, Path: rule.Prefix, Text: fmt.Sprintf("a reviewed rule expects %d hits and none is left", rule.Count)})
			}
			continue
		}
		left = slices.DeleteFunc(left, match)
		if rule.Exempts {
			r.Exemptions = append(r.Exemptions, Exemption{Kind: string(rule.Class), Origin: "scan", Disclosed: true, Where: rule.Prefix, Detail: rule.Word + ": " + rule.Reason, Count: n})
		}
	}
	r.Unexplained = append(r.Unexplained, left...)
}
