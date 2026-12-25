// Package harness reads the output of the supported checkers.
//
// The text comes from a sandbox and is not trusted. A reader reports a state
// only when the listed checks, the closing line and the exit code agree; every
// other text is an error, which the runner records as UNCERTAIN.
package harness

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/pkg/audit"
)

const maxChecks = 4096

// Check is one named check of a harness.
type Check struct {
	Name    string      `json:"name"`
	State   audit.State `json:"state"`
	Seconds int         `json:"seconds"`
	// Ignored counts tests that the check left out while it passed.
	Ignored int `json:"ignored"`
	// Needs names a missing tool, variable or processor feature.
	Needs  string `json:"needs"`
	Detail string `json:"detail"`
}

type Report struct {
	Checks   []Check  `json:"checks"`
	Theorems []string `json:"theorems"`
	// Statements counts the lines of formal definitions and statements that the
	// theorems consist of. No program compares them with the words of a note.
	Statements int         `json:"statements"`
	State      audit.State `json:"state"`
}

// Kinds are the names of the readers, one for each runner of the catalog.
var Kinds = []string{"check-sh", "steps", "lean", "script", "forge", "cargo", "go"}

// Parse reads the complete standard output of a process that ended by itself.
func Parse(kind string, stdout []byte, exit int) (Report, error) {
	var r Report
	var err error
	switch kind {
	case "check-sh":
		r, err = checkSh(stdout, exit, false)
	case "script":
		r, err = checkSh(stdout, exit, true)
	case "steps":
		r, err = steps(stdout, exit)
	case "lean":
		r, err = lean(stdout, exit)
	case "forge", "forge-fork":
		r, err = forge(stdout, exit)
	case "cargo":
		r, err = cargo(stdout, exit)
	case "go":
		r, err = goTest(stdout, exit)
	default:
		err = errors.New("unknown harness")
	}
	if err != nil {
		return Report{State: audit.Uncertain}, err
	}
	if len(r.Checks) == 0 || len(r.Checks) > maxChecks {
		return Report{State: audit.Uncertain}, errors.New("no checks, or too many, were reported")
	}
	seen := map[string]bool{}
	for _, c := range r.Checks {
		if seen[c.Name] || !wire.Text(c.Name, 256) {
			return Report{State: audit.Uncertain}, errors.New("a check was reported twice or has an invalid name")
		}
		seen[c.Name] = true
	}
	return r, nil
}

// summarize derives the only state that a list of checks allows.
func summarize(checks []Check) audit.State {
	state := audit.Blocked
	for _, c := range checks {
		switch c.State {
		case audit.Fail:
			return audit.Fail
		case audit.Pass:
			if state == audit.Blocked {
				state = audit.Pass
			}
		default:
			state = audit.NotRun
		}
	}
	if state != audit.Pass {
		return audit.Blocked
	}
	return state
}

func lines(raw []byte) []string {
	var out []string
	s := bufio.NewScanner(bytes.NewReader(raw))
	s.Buffer(make([]byte, 0, 64<<10), 8<<20)
	for s.Scan() {
		out = append(out, strings.TrimRight(s.Text(), "\r"))
	}
	return out
}

func last(all []string) string {
	for i := len(all) - 1; i >= 0; i-- {
		if strings.TrimSpace(all[i]) != "" {
			return all[i]
		}
	}
	return ""
}

func closing(line string) (audit.State, bool) {
	switch line {
	case "PASS":
		return audit.Pass, true
	case "FAIL":
		return audit.Fail, true
	case "INCOMPLETE":
		return audit.Blocked, true
	}
	return "", false
}

var (
	stageLine   = regexp.MustCompile(`^(PASS|FAIL|SKIP) (\S+) ([0-9]{1,7})(?: \((.*)\))?$`)
	ignoredText = regexp.MustCompile(`(?:^|, )([0-9]{1,6}) tests ignored$`)
	needsText   = regexp.MustCompile(`^needs (\S+)$`)
	// lacking holds what programs print when the machine does not suffice: Rust,
	// C++, Python and the shell without memory, Python without a module and the
	// shell without a program.
	lacking = []struct {
		text  *regexp.Regexp
		needs string
	}{
		{regexp.MustCompile(`^    .*(memory allocation of [0-9]+ bytes failed|std::bad_alloc|^    MemoryError\b|Cannot allocate memory|out of memory)`), "memory"},
		{regexp.MustCompile(`^    \s*ModuleNotFoundError: No module named '([A-Za-z0-9_.]{1,60})'$`), "Python module $1"},
		{regexp.MustCompile(`^    (?:[^ ]+: line [0-9]+: |/usr/bin/env: ['‘])([A-Za-z0-9_.+-]{1,60})(?:: command not found|['’]: No such file or directory)$`), "program $1"},
	}
)

// checkSh reads the lines of crypto-notes' tools/check/lib.sh. Text of a failed
// stage is indented there and cannot pass for a line of its own. A stage that
// failed for want of memory, a module or a program is reported as not run: that
// neither accuses the code nor clears it.
func checkSh(raw []byte, exit int, details bool) (Report, error) {
	var r Report
	all := lines(raw)
	for _, line := range all {
		m := stageLine.FindStringSubmatch(line)
		if m == nil {
			n := len(r.Checks) - 1
			if n >= 0 && r.Checks[n].State == audit.Fail && r.Checks[n].Needs == "" {
				if needs := lack(line); needs != "" {
					r.Checks[n].Needs, r.Checks[n].Detail = needs, clip(line)
				}
			}
			switch {
			case n < 0:
			case details && strings.HasPrefix(line, "    ") && r.Checks[n].Detail == "":
				r.Checks[n].Detail = clip(line)
			}
			continue
		}
		seconds, _ := strconv.Atoi(m[3])
		c := Check{Name: m[2], Seconds: seconds, Detail: m[4]}
		switch m[1] {
		case "PASS":
			c.State = audit.Pass
			if n := ignoredText.FindStringSubmatch(m[4]); n != nil {
				c.Ignored, _ = strconv.Atoi(n[1])
			}
		case "FAIL":
			c.State = audit.Fail
		case "SKIP":
			c.State = audit.NotRun
			if n := needsText.FindStringSubmatch(m[4]); n != nil {
				c.Needs = n[1]
			}
		}
		r.Checks = append(r.Checks, c)
	}
	r, err := conclude(r, last(all), exit)
	if err != nil {
		return r, err
	}
	for i := range r.Checks {
		if r.Checks[i].State == audit.Fail && r.Checks[i].Needs != "" {
			r.Checks[i].State = audit.NotRun
		}
	}
	r.State = summarize(r.Checks)
	return r, nil
}

func lack(line string) string {
	for _, l := range lacking {
		if m := l.text.FindStringSubmatchIndex(line); m != nil {
			return string(l.text.ExpandString(nil, l.needs, line, m))
		}
	}
	return ""
}

var stepLine = regexp.MustCompile(`^(ok|partly|FAILED|no end) +(\S.*)$`)

// steps reads the lines of note 000002's own check.sh.
func steps(raw []byte, exit int) (Report, error) {
	var r Report
	all := lines(raw)
	for i, line := range all {
		m := stepLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		c := Check{Name: m[2]}
		switch m[1] {
		case "ok":
			c.State = audit.Pass
		case "FAILED":
			c.State = audit.Fail
		default:
			c.State = audit.NotRun
			if i+1 < len(all) {
				c.Detail = clip(all[i+1])
			}
		}
		r.Checks = append(r.Checks, c)
	}
	return conclude(r, last(all), exit)
}

func conclude(r Report, line string, exit int) (Report, error) {
	state, ok := closing(line)
	if !ok {
		return r, errors.New("the harness did not reach its closing line")
	}
	if (exit == 0) != (state == audit.Pass) {
		return r, errors.New("the exit code contradicts the closing line")
	}
	if len(r.Checks) == 0 || summarize(r.Checks) != state {
		return r, errors.New("the closing line contradicts the listed checks")
	}
	r.State = state
	return r, nil
}

var (
	leanBuilt   = regexp.MustCompile(`^built ([0-9]+) of ([0-9]+) modules$`)
	leanTheorem = regexp.MustCompile(`^PASS (\S+) : \S+ \([0-9]+ declarations replayed\)$`)
	leanGroup   = regexp.MustCompile(`^GROUP (\S+) [0-9a-f]{16} (passed|FAILED)$`)
	leanControl = regexp.MustCompile(`^CONTROL (.+) was rejected$`)
	leanRest    = regexp.MustCompile(`^REST ([0-9]+) modules from (\S+), ([0-9]+) theorems, passed$`)
	leanTrusted = regexp.MustCompile(`^(?:TRUSTED [1-9][0-9]*|LIBRARY [0-9]+) files, ([0-9]{1,9}) lines$`)
)

// The three planted faults that the checker of note 000017 must refuse.
const leanControls = 3

// The axioms of Lean itself. The checker refuses all others.
var leanAxioms = []string{"propext", "Classical.choice", "Quot.sound"}

// lean reads the checker of note 000017: the modules compile, the statement
// modules compile alone, the kernel accepts each listed proof with no axioms
// but Lean's own, and it refuses the planted faults.
func lean(raw []byte, exit int) (Report, error) {
	var r Report
	built, trusted, whole, failed, controls, axioms, foreign := 0, 0, true, false, 0, "", false
	for _, line := range lines(raw) {
		switch {
		case leanBuilt.MatchString(line):
			m := leanBuilt.FindStringSubmatch(line)
			built++
			whole = whole && m[1] == m[2] && m[1] != "0"
			state := audit.Pass
			if m[1] != m[2] {
				state = audit.Fail
			}
			name := "build"
			if built > 1 {
				name = "statements-alone"
			}
			if built > 2 {
				return r, errors.New("more builds than the checker makes")
			}
			r.Checks = append(r.Checks, Check{Name: name, State: state, Detail: line})
		case leanTrusted.MatchString(line):
			n, err := strconv.Atoi(leanTrusted.FindStringSubmatch(line)[1])
			if err != nil {
				return r, err
			}
			trusted++
			r.Statements += n
		case leanGroup.MatchString(line):
			m := leanGroup.FindStringSubmatch(line)
			state := audit.Pass
			if m[2] != "passed" {
				state = audit.Fail
			}
			r.Checks = append(r.Checks, Check{Name: "group/" + m[1], State: state, Detail: axioms})
			whole, axioms = whole && axioms != "", ""
		case strings.HasPrefix(line, "AXIOMS"):
			axioms = clip(line)
			foreign = foreign || slices.ContainsFunc(strings.Fields(line)[1:], func(a string) bool { return !slices.Contains(leanAxioms, a) })
		case leanTheorem.MatchString(line):
			r.Theorems = append(r.Theorems, leanTheorem.FindStringSubmatch(line)[1])
		case leanControl.MatchString(line):
			controls++
			r.Checks = append(r.Checks, Check{Name: "control/" + strconv.Itoa(controls), State: audit.Pass, Detail: clip(leanControl.FindStringSubmatch(line)[1])})
		case leanRest.MatchString(line):
			r.Checks = append(r.Checks, Check{Name: "rest/" + leanRest.FindStringSubmatch(line)[2], State: audit.Pass, Detail: line})
		case strings.HasPrefix(line, "FAIL "), strings.HasPrefix(line, "CONTROL FAILED"), strings.HasPrefix(line, "REST ") && strings.HasSuffix(line, " FAILED"):
			failed = true
		}
	}
	complete := built == 2 && trusted == 2 && r.Statements > 0 && whole && !foreign && controls == leanControls && slices.ContainsFunc(r.Checks, func(c Check) bool { return strings.HasPrefix(c.Name, "group/") }) && len(r.Theorems) > 0
	state := summarize(r.Checks)
	switch {
	case exit == 0 && complete && !failed && state == audit.Pass:
		r.State = audit.Pass
	case exit != 0 && (failed || state == audit.Fail):
		if state != audit.Fail {
			r.Checks = append(r.Checks, Check{Name: "checker", State: audit.Fail, Detail: "the checker reported a failure outside its groups"})
		}
		r.State, r.Theorems = audit.Fail, nil
	default:
		return r, errors.New("the checker's report is incomplete or contradicts its exit code")
	}
	return r, nil
}

// forge reads `forge test --json`.
func forge(raw []byte, exit int) (Report, error) {
	var r Report
	var suites map[string]struct {
		Results map[string]struct {
			Status string  `json:"status"`
			Reason *string `json:"reason"`
		} `json:"test_results"`
	}
	text := []byte(last(lines(raw)))
	if !wire.Unique(text, 64) || json.Unmarshal(text, &suites) != nil {
		return r, errors.New("the forge report is not one JSON object")
	}
	for _, suite := range sorted(suites) {
		for _, name := range sorted(suites[suite].Results) {
			t := suites[suite].Results[name]
			c := Check{Name: suite + "/" + name}
			switch t.Status {
			case "Success":
				c.State = audit.Pass
			case "Failure":
				c.State = audit.Fail
			case "Skipped":
				c.State = audit.NotRun
			default:
				return r, errors.New("unknown forge status")
			}
			if t.Reason != nil {
				c.Detail = clip(*t.Reason)
			}
			r.Checks = append(r.Checks, c)
		}
	}
	return byExit(r, exit)
}

var (
	cargoTest   = regexp.MustCompile(`^test (.+) \.\.\. (ok|FAILED|ignored)(?:, .*)?$`)
	cargoResult = regexp.MustCompile(`^test result: (ok|FAILED)\. ([0-9]+) passed; ([0-9]+) failed; ([0-9]+) ignored; ([0-9]+) measured; ([0-9]+) filtered out;`)
)

// cargo reads `cargo test`, whose summaries must account for every listed test.
func cargo(raw []byte, exit int) (Report, error) {
	var r Report
	counts, binary := map[audit.State]int{}, 1
	for _, line := range lines(raw) {
		if m := cargoTest.FindStringSubmatch(line); m != nil {
			state := map[string]audit.State{"ok": audit.Pass, "FAILED": audit.Fail, "ignored": audit.NotRun}[m[2]]
			counts[state]++
			r.Checks = append(r.Checks, Check{Name: strconv.Itoa(binary) + "/" + strings.TrimSuffix(m[1], " - should panic"), State: state})
			continue
		}
		m := cargoResult.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		want := []string{strconv.Itoa(counts[audit.Pass]), strconv.Itoa(counts[audit.Fail]), strconv.Itoa(counts[audit.NotRun])}
		if !slices.Equal(m[2:5], want) {
			return r, errors.New("a summary of cargo contradicts its list of tests")
		}
		if m[6] != "0" {
			return r, errors.New("cargo filtered tests out")
		}
		counts = map[audit.State]int{}
		binary++
	}
	if len(counts) != 0 {
		return r, errors.New("a test binary did not reach its summary")
	}
	return byExit(r, exit)
}

// goTest reads `go test -json`.
func goTest(raw []byte, exit int) (Report, error) {
	var r Report
	open, broken := map[string]bool{}, false
	for _, line := range lines(raw) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var e struct {
			Action, Package, Test string
		}
		if json.Unmarshal([]byte(line), &e) != nil {
			return r, errors.New("a line of go test -json is not JSON")
		}
		if e.Test == "" {
			broken = broken || e.Action == "fail" || e.Action == "build-fail"
			continue
		}
		name := e.Package + "." + e.Test
		state, ends := map[string]audit.State{"pass": audit.Pass, "fail": audit.Fail, "skip": audit.NotRun}[e.Action]
		switch {
		case e.Action == "run":
			open[name] = true
		case ends && open[name]:
			delete(open, name)
			r.Checks = append(r.Checks, Check{Name: name, State: state})
		case ends:
			return r, errors.New("a Go test ended that did not start")
		}
	}
	if len(open) != 0 {
		return r, errors.New("a Go test did not end")
	}
	if broken && !slices.ContainsFunc(r.Checks, func(c Check) bool { return c.State == audit.Fail }) {
		return r, errors.New("a Go package failed outside its tests")
	}
	return byExit(r, exit)
}

func byExit(r Report, exit int) (Report, error) {
	r.State = summarize(r.Checks)
	if len(r.Checks) == 0 {
		return r, errors.New("no tests ran")
	}
	if (exit == 0) == (r.State == audit.Fail) {
		return r, errors.New("the exit code contradicts the listed tests")
	}
	return r, nil
}

func sorted[V any](m map[string]V) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func clip(s string) string {
	s = strings.Join(strings.Fields(strings.ToValidUTF8(s, "?")), " ")
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "") + "…"
	}
	return s
}

// StageID turns a check's name into an identifier that an audit plan accepts.
func StageID(name string) string {
	var b strings.Builder
	for _, c := range name {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '.', c == '_', c == '-', c == ':':
			b.WriteRune(c)
		case c == '/':
			b.WriteByte(':')
		default:
			b.WriteByte('-')
		}
	}
	id := strings.Trim(b.String(), "-:._")
	if len(id) > 120 {
		id = id[:120]
	}
	return id
}

// String gives a short account, for logs.
func (r Report) String() string {
	counts := map[audit.State]int{}
	for _, c := range r.Checks {
		counts[c.State]++
	}
	return fmt.Sprintf("%s: %d passed, %d failed, %d not run", r.State, counts[audit.Pass], counts[audit.Fail], counts[audit.NotRun])
}
