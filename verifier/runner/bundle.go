//go:build linux

package runner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	v1 "github.com/Animus-OSC/argus-open/api/v1"
	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/pkg/evidence"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/harness"
	"github.com/Animus-OSC/argus-open/verifier/receipt"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
	"github.com/Animus-OSC/argus-open/verifier/scan"
	"github.com/Animus-OSC/argus-open/verifier/seal"
	"github.com/Animus-OSC/argus-open/verifier/source"
)

// The files of a bundle. The first group is evidence that a run leaves behind;
// Assess derives the second group from it, now and whenever a bundle is checked.
const (
	profileFile     = "profile.json"
	planFile        = "plan.json"
	attemptFile     = "attempt.json"
	sourceFile      = "source.json"
	environmentFile = "environment.json"
	controlsFile    = "controls.json"
	controlPass     = "control-pass.receipt-v1.json"
	controlFail     = "control-fail.receipt-v1.json"
	scanFile        = "scan.json"
	claimsFile      = "claims.json"
	executionFile   = "execution.json"
	stdoutFile      = "harness.out"
	stderrFile      = "harness.err"
	scriptFile      = "script.txt"
	recountFile     = "recount.json"
	recountOutFile  = "recount.out"
	recountErrFile  = "recount.err"
	repeatFile      = "repeat.json"
	repeatOutFile   = "repeat.out"
	repeatErrFile   = "repeat.err"

	planDigestFile = "plan.sha256"
	resultsFile    = "results.json"
	auditFile      = "audit.md"
	receiptFile    = "crypto-receipt.json"
	assessmentFile = "assessment.json"
)

const (
	ToolName          = "argus-verify"
	ToolVersion       = "0.1.0"
	assessmentVersion = "argus.crypto-assessment/v1"
	maxOutput         = 4 << 20
	maxFile           = 16 << 20
)

type sourceRecord struct {
	Repository string          `json:"repository"`
	Commit     string          `json:"commit"`
	Folders    []source.Folder `json:"folders"`
	Problem    string          `json:"problem"`
}

type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

type environmentRecord struct {
	System     string          `json:"system"`
	Bubblewrap string          `json:"bubblewrap"`
	Machine    sandbox.Machine `json:"machine"`
	Limits     sandbox.Limits  `json:"limits"`
	Tools      []Tool          `json:"tools"`
	Missing    []gap.Missing   `json:"missing"`
	Exemptions []gap.Exemption `json:"exemptions"`
}

type control struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}

type scanRecord struct {
	Files  int            `json:"files"`
	Hits   []scan.Hit     `json:"hits"`
	Opaque map[string]int `json:"opaque"` // counted only
	// Problem says why the scan did not end, if it did not.
	Problem string `json:"problem"`
}

type quoteRecord struct {
	ID    string `json:"id"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	Found bool   `json:"found"`
}

type executionRecord struct {
	sandbox.Execution
	Argv         []string `json:"argv"`
	OOMKills     int64    `json:"oom_kills"`
	RefusedTasks int64    `json:"refused_tasks"` // absent in older bundles
	Refusal      string   `json:"refusal"`
}

// Assessment is the result of a bundle.
type Assessment struct {
	Version string `json:"version"`
	Profile string `json:"profile"`
	Title   string `json:"title"`
	RunID   string `json:"run_id"`
	Commit  string `json:"commit"`
	gap.Result
	Audit       audit.State     `json:"audit"`
	Checks      []harness.Check `json:"checks"`
	Theorems    []string        `json:"theorems"`
	Problem     string          `json:"problem"` // why the harness's report was not usable
	Seconds     float64         `json:"seconds"`
	Processor   string          `json:"processor"`
	Limitations string          `json:"limitations"`
}

const limitations = "This result covers the listed checks at one commit on one machine. The digests and the signature show who vouches for these files, not that the run took place. No audit of the research, of its design or of its claims beyond the list is implied."

// part is one program of a run: the harness and, where the profile has them, our
// recounts of numbers. The tests of a proof of concept run a second time, since
// a claim that holds only now and then is not shown.
type part struct {
	name             string
	kind             string // of harness.Parse
	record, out, err string // its files
	execution        executionRecord
	stdout, stderr   []byte
}

const repeated = "second run"

func parts(p catalog.Profile) []part {
	list := []part{{name: "harness", kind: p.Runner.Kind, record: executionFile, out: stdoutFile, err: stderrFile}}
	if p.Recounts() {
		list = append(list, part{name: "recounts", kind: "script", record: recountFile, out: recountOutFile, err: recountErrFile})
	}
	if slices.Contains([]string{"forge", "forge-fork", "cargo", "go"}, p.Runner.Kind) {
		list = append(list, part{name: repeated, kind: p.Runner.Kind, record: repeatFile, out: repeatOutFile, err: repeatErrFile})
	}
	return list
}

type evidenceFiles struct {
	profile     catalog.Profile
	profileRaw  []byte
	plan        audit.Plan
	planRaw     []byte
	source      sourceRecord
	environment environmentRecord
	controls    []control
	scan        scanRecord
	quotes      []quoteRecord
	parts       []part
}

func read(dir, name string) ([]byte, error) {
	raw, err := localio.Read(filepath.Join(dir, name), maxFile)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return raw, nil
}

func decode(dir, name string, to any) error {
	raw, err := read(dir, name)
	if err != nil {
		return err
	}
	if !wire.Unique(raw, 12) {
		return fmt.Errorf("%s: invalid JSON", name)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(to); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func load(dir string) (evidenceFiles, error) {
	var e evidenceFiles
	var err error
	if e.profileRaw, err = read(dir, profileFile); err != nil {
		return e, err
	}
	if e.profile, err = catalog.Decode(e.profileRaw); err != nil {
		return e, err
	}
	if e.planRaw, err = read(dir, planFile); err != nil {
		return e, err
	}
	for name, to := range map[string]any{planFile: &e.plan, sourceFile: &e.source, environmentFile: &e.environment, controlsFile: &e.controls, scanFile: &e.scan, claimsFile: &e.quotes} {
		if err := decode(dir, name, to); err != nil {
			return e, err
		}
	}
	e.parts = parts(e.profile)
	for i := range e.parts {
		x := &e.parts[i]
		if err = decode(dir, x.record, &x.execution); err != nil {
			return e, err
		}
		if x.stdout, err = read(dir, x.out); err != nil {
			return e, err
		}
		if x.stderr, err = read(dir, x.err); err != nil {
			return e, err
		}
	}
	if e.profile.Runner.Script != "" {
		raw, err := read(dir, scriptFile)
		if err != nil {
			return e, err
		}
		if seal.Digest(raw) != e.profile.Runner.ScriptSHA256 {
			return e, errors.New("the script is not the one that the profile pins")
		}
	}
	return e, nil
}

func pretty(v any) ([]byte, error) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// Plan is the complete list of what a run has to show. The finalizer treats
// every stage of it as mandatory.
func Plan(p catalog.Profile, run string) ([]byte, error) {
	plan := audit.Plan{Version: audit.PlanVersion, RunID: run, ProjectID: strings.ReplaceAll(p.ID, "/", ":"), Source: audit.Source{Repository: p.Repository, SHA: p.Commit}}
	for _, s := range catalog.Own {
		plan.Stages = append(plan.Stages, audit.Stage{ID: s.Name, Kind: s.Kind})
	}
	for _, s := range p.Stages {
		plan.Stages = append(plan.Stages, audit.Stage{ID: harness.StageID("check/" + s.Name), Kind: s.Kind})
	}
	return pretty(plan)
}

// Assess derives results, audit, receipt and verdict from the evidence of a
// bundle. It is the only way to a verdict, for a new run and for a stored one.
func Assess(dir string) (map[string][]byte, Assessment, error) {
	out := map[string][]byte{}
	e, err := load(dir)
	if err != nil {
		return nil, Assessment{}, err
	}
	p := e.profile
	expected, err := Plan(p, e.plan.RunID)
	if err != nil || !bytes.Equal(expected, e.planRaw) {
		return nil, Assessment{}, errors.New("the plan does not follow from the profile")
	}
	digest := audit.Digest(e.planRaw)
	out[planDigestFile] = []byte(digest + "\n")

	report, problem := e.report()
	results := audit.Results{Version: audit.ResultsVersion, PlanSHA256: digest, RunID: e.plan.RunID, ProjectID: e.plan.ProjectID, SourceSHA: p.Commit}
	if results.Stages, err = e.observations(dir, report, problem); err != nil {
		return nil, Assessment{}, err
	}
	raw, err := pretty(results)
	if err != nil {
		return nil, Assessment{}, err
	}
	out[resultsFile] = raw
	final, err := audit.Finalize(e.planRaw, digest, raw, dir)
	if err != nil {
		return nil, Assessment{}, fmt.Errorf("finalizer: %w", err)
	}
	out[auditFile] = final.Markdown()

	input := gap.Input{Audit: final.State, Expected: p.Names(), Report: report, Claims: p.Claims, Hits: e.scan.Hits, Rules: p.Rules, Missing: slices.Clone(e.environment.Missing)}
	input.Exemptions = append(slices.Clone(p.Exemptions), e.environment.Exemptions...)
	input.Repeated = problem == "" && slices.ContainsFunc(e.parts, func(x part) bool { return x.name == repeated })
	var spent time.Duration
	for _, x := range e.parts {
		if x.execution.OOMKills > 0 {
			input.Missing = append(input.Missing, gap.Missing{What: "memory", Detail: fmt.Sprintf("the kernel ended %d processes at the limit of %d MB", x.execution.OOMKills, e.environment.Limits.MemoryBytes>>20)})
		}
		if x.execution.RefusedTasks > 0 {
			input.Missing = append(input.Missing, gap.Missing{What: "processes", Detail: fmt.Sprintf("the kernel refused %d new processes or threads at the limit of %d", x.execution.RefusedTasks, e.environment.Limits.Tasks)})
		}
		if x.execution.Started {
			spent += x.execution.FinishedAt.Sub(x.execution.StartedAt)
		}
	}
	a := Assessment{Version: assessmentVersion, Profile: p.ID, Title: p.Title, RunID: e.plan.RunID, Commit: p.Commit, Result: gap.Evaluate(input), Audit: final.State,
		Checks: report.Checks, Theorems: report.Theorems, Problem: problem, Processor: e.environment.Machine.Processor, Limitations: limitations,
		Seconds: float64(spent.Round(100*time.Millisecond)) / float64(time.Second)}
	if a.Checks == nil {
		a.Checks = []harness.Check{}
	}
	if a.Theorems == nil {
		a.Theorems = []string{}
	}
	if out[assessmentFile], err = pretty(a); err != nil {
		return nil, a, err
	}
	// A receipt states that the first program, the note's harness, ran to its
	// end and decided something, so that only such a run gets one.
	first, open := e.parts[0].report()
	if ran := decided(first); open == "" && ran > 0 {
		r, err := e.receipt(digest, ran)
		if err != nil {
			return nil, a, err
		}
		if out[receiptFile], err = pretty(r); err != nil {
			return nil, a, err
		}
	}
	return out, a, nil
}

// report reads the output of one program, unless the run did not end by itself.
func (x part) report() (harness.Report, string) {
	run := x.execution
	switch {
	case !run.Started:
		return harness.Report{State: audit.Blocked}, "it was not started: " + run.Refusal
	case run.TimedOut:
		return harness.Report{State: audit.Uncertain}, "the time limit ended the run"
	case run.Uncertain || run.ExitCode < 0:
		return harness.Report{State: audit.Uncertain}, "the run was interrupted or its output was cut"
	}
	r, err := harness.Parse(x.kind, x.stdout, run.ExitCode)
	if err != nil {
		return r, err.Error()
	}
	// A failure says something about the note only if the machine let it work.
	if (run.OOMKills > 0 || run.RefusedTasks > 0) && r.State == audit.Fail {
		r.State = audit.Uncertain
		for i := range r.Checks {
			if r.Checks[i].State == audit.Fail {
				r.Checks[i].State = audit.Uncertain
			}
		}
		if run.OOMKills > 0 {
			return r, "it reports a failure after the kernel had ended a process for want of memory, which shows nothing"
		}
		return r, "it reports a failure after the kernel had refused to start a process, which shows nothing"
	}
	return r, ""
}

// report joins the reports of all programs. A recount may only come from the
// reviewed script, whatever the note's own harness prints.
func (e evidenceFiles) report() (harness.Report, string) {
	all := harness.Report{State: audit.Pass}
	var problems []string
	for i, x := range e.parts {
		r, problem := x.report()
		if x.name == repeated {
			if problem == "" && !alike(all.Checks, r.Checks) {
				problem = "its tests ended otherwise than in the first"
			}
			if problem != "" {
				problems, all.State = append(problems, x.name+": "+problem), audit.Uncertain
			}
			continue
		}
		for _, c := range r.Checks {
			if strings.HasPrefix(c.Name, catalog.RecountPrefix) != (i > 0) && x.kind != "script" || i > 0 && !strings.HasPrefix(c.Name, catalog.RecountPrefix) {
				r, problem = harness.Report{State: audit.Uncertain}, "it reports a check that is not its own"
				break
			}
		}
		if problem != "" {
			problems = append(problems, x.name+": "+problem)
		}
		all.Checks = append(all.Checks, r.Checks...)
		all.Theorems = append(all.Theorems, r.Theorems...)
		all.Statements += r.Statements
		if r.State != audit.Pass && all.State != audit.Uncertain {
			all.State = r.State
		}
	}
	return all, strings.Join(problems, "; ")
}

// alike compares the names and states of two lists of checks.
func alike(a, b []harness.Check) bool {
	states := map[string]audit.State{}
	for _, c := range a {
		states[c.Name] = c.State
	}
	return len(a) == len(b) && !slices.ContainsFunc(b, func(c harness.Check) bool { return states[c.Name] != c.State })
}

func (e evidenceFiles) observations(dir string, report harness.Report, problem string) ([]audit.Observation, error) {
	digests := map[string]string{}
	refer := func(names ...string) ([]audit.Artifact, error) {
		list := []audit.Artifact{}
		for _, name := range names {
			if digests[name] == "" {
				raw, err := read(dir, name)
				if err != nil {
					return nil, err
				}
				digests[name] = audit.Digest(raw)
			}
			list = append(list, audit.Artifact{Path: name, SHA256: digests[name]})
		}
		return list, nil
	}
	var all []audit.Observation
	var failure error
	add := func(id string, state audit.State, checks int, summary string, files ...string) {
		o := audit.Observation{StageID: id, State: state, ChecksRun: checks, Summary: summary}
		refs, err := refer(files...)
		if err != nil {
			failure = err
			return
		}
		o.Evidence = refs
		switch state {
		case audit.Pass:
			o.ExitCode = new(int)
		case audit.Fail:
			one := 1
			o.ExitCode = &one
		case audit.NotRun:
			o.ChecksRun = 0
		}
		all = append(all, o)
	}

	files := 0
	for _, f := range e.source.Folders {
		files += f.Files
	}
	if e.source.Problem == "" && files > 0 && len(e.source.Folders) == len(e.profile.Trees) {
		add("source-pin", audit.Pass, files, "Every file of the pinned folders has the object name that the commit records", sourceFile)
	} else {
		add("source-pin", audit.Blocked, 0, "The source does not match its pin: "+e.source.Problem, sourceFile)
	}

	passed := 0
	for _, c := range e.controls {
		if c.Passed {
			passed++
		}
	}
	if err := e.receipts(dir); err == nil && passed == len(e.controls) && passed == len(controlNames) {
		add("sandbox-controls", audit.Pass, passed, "In this sandbox the good fixture passes, the bad one fails and the isolation holds", controlsFile, controlPass, controlFail)
	} else {
		add("sandbox-controls", audit.Blocked, passed, "The sandbox did not pass its controls", controlsFile)
	}

	if e.scan.Problem == "" && e.scan.Files > 0 {
		add("proof-scan", audit.Pass, e.scan.Files, "All files with rules were read; the hits count as exemptions or as open questions", scanFile)
	} else {
		add("proof-scan", audit.Blocked, 0, "The scan found no files or did not end: "+e.scan.Problem, scanFile)
	}

	found := 0
	for _, q := range e.quotes {
		if q.Found {
			found++
		}
	}
	if len(e.quotes) == len(quotes(e.profile)) && found == len(e.quotes) && found > 0 {
		add("claim-map", audit.Pass, found, "Every quoted claim and limit stands at its line of the pinned source", claimsFile)
	} else {
		add("claim-map", audit.Blocked, found, "A quoted claim is not in the pinned source", claimsFile)
	}

	states := map[string]harness.Check{}
	for _, c := range report.Checks {
		states[c.Name] = c
	}
	missing, extra := 0, len(states)
	for _, name := range e.profile.Names() {
		if _, ok := states[name]; ok {
			extra--
		} else {
			missing++
		}
	}
	started, output, everything := true, map[bool][]string{}, []string{}
	for i, x := range e.parts {
		started = started && x.execution.Started
		output[i > 0] = []string{x.out, x.err, x.record}
		everything = append(everything, output[i > 0]...)
	}
	switch {
	case !started:
		add("harness-inventory", audit.NotRun, 0, "Not started: "+problem, everything...)
	case problem != "":
		add("harness-inventory", audit.Uncertain, 0, "No usable report: "+problem, everything...)
	case missing > 0 || extra > 0:
		add("harness-inventory", audit.Blocked, len(states), fmt.Sprintf("The report differs from the catalog: %d checks are missing and %d are new", missing, extra), everything...)
	default:
		add("harness-inventory", audit.Pass, len(states), "The harness reported exactly the checks of the catalog, and its closing line, list and exit code agree", everything...)
	}
	for _, s := range e.profile.Stages {
		id := harness.StageID("check/" + s.Name)
		c, ok := states[s.Name]
		output := output[e.profile.Recounts() && strings.HasPrefix(s.Name, catalog.RecountPrefix)]
		switch {
		case !ok:
			add(id, audit.NotRun, 0, "Not reported", output...)
		case c.State == audit.Pass:
			add(id, audit.Pass, 1, "Reported as passed by the harness", output...)
		case c.State == audit.Fail:
			add(id, audit.Fail, 1, "Reported as failed by the harness", output...)
		case c.State == audit.Uncertain:
			add(id, audit.Uncertain, 0, "Reported as failed by the harness, after the kernel had ended a process for want of memory", output...)
		case c.Needs != "":
			add(id, audit.Blocked, 0, "Did not run for want of "+c.Needs, output...)
		default:
			add(id, audit.NotRun, 0, "Skipped by the harness", output...)
		}
	}
	return all, failure
}

// receipts checks the two genuine argus.receipt/v1 records of the controls and
// that they belong to this plan.
func (e evidenceFiles) receipts(dir string) error {
	for name, want := range map[string]v1.State{controlPass: v1.Pass, controlFail: v1.Fail} {
		raw, err := read(dir, name)
		if err != nil {
			return err
		}
		r, err := evidence.Decode(raw)
		if err != nil {
			return err
		}
		if err := evidence.Verify(r, r.SHA256); err != nil {
			return err
		}
		if r.Receipt.State != want || r.Receipt.EventSHA256 != audit.Digest(e.planRaw) {
			return errors.New("a control belongs to another run")
		}
	}
	return nil
}

// decided counts the checks that passed or failed.
func decided(r harness.Report) int {
	n := 0
	for _, c := range r.Checks {
		if c.State == audit.Pass || c.State == audit.Fail {
			n++
		}
	}
	return n
}

func (e evidenceFiles) receipt(plan string, ran int) (v1.Envelope, error) {
	state, x := v1.Pass, e.parts[0]
	if x.execution.ExitCode != 0 {
		state = v1.Fail
	}
	output := append(append(slices.Clone(x.stdout), 0), x.stderr...)
	return receipt.Seal(v1.Receipt{Version: receipt.Version, TaskID: e.plan.RunID, TenantID: "local", ProjectID: projectID(e.profile.ID), SourceSHA: e.profile.Commit,
		IdempotencyKey: e.plan.RunID, EventSHA256: plan, PolicyVersion: receipt.PolicyVersion, Model: v1.ModelIdentity{Provider: receipt.NoModel, Digest: seal.Digest(e.profileRaw)},
		Observation: v1.Observation{Operation: operations[e.profile.Runner.Kind], Worker: receipt.Worker, ExitCode: x.execution.ExitCode, TestsRun: ran,
			StartedAt: x.execution.StartedAt, FinishedAt: x.execution.FinishedAt, OutputSHA256: seal.Digest(output)},
		State: state})
}

// projectID fits a profile's name to the narrower identifiers of a receipt.
func projectID(id string) string {
	id = strings.Map(func(r rune) rune {
		if r == '/' || r == '.' {
			return '-'
		}
		return r
	}, id)
	return id[:min(len(id), 64)]
}

var operations = map[string]string{"check-sh": "harness-check/v1", "steps": "harness-check/v1", "lean": "lean-check/v1", "script": "reviewed-script/v1", "forge": "forge-test/v1", "forge-fork": "forge-test/v1", "cargo": "cargo-test/v1", "go": "go-test/v1"}

// quotes lists every place of the source that a profile quotes.
func quotes(p catalog.Profile) []quoteRecord {
	list := []quoteRecord{}
	for _, c := range p.Claims {
		list = append(list, quoteRecord{ID: c.ID, File: c.Quote.File, Line: c.Quote.Line})
		if c.Limit != nil {
			list = append(list, quoteRecord{ID: c.ID + "/limit", File: c.Limit.File, Line: c.Limit.Line})
		}
	}
	return list
}
