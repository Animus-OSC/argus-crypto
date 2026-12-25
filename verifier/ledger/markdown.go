//go:build linux

package ledger

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/gap"
)

var meaning = map[gap.Verdict]string{
	gap.Verified:           "every headline claim is mapped to a check that passed twice here, and no exemption is known",
	gap.WithExemptions:     "every headline claim was checked here, or the note itself limits it, with the listed exemptions",
	gap.Overclaimed:        "a number or proof that was executed contradicts a headline claim, or the claim goes beyond its evidence without saying so",
	gap.Incomplete:         "a planned check or a headline claim was not checked here",
	gap.EnvironmentMissing: "the machine lacked a tool, memory, room for processes or a processor feature",
	gap.Failed:             "a check ran to its end and failed",
}

var status = map[gap.Status]string{
	gap.Checked: "checked here", gap.Contradicted: "**contradicted**", gap.Broken: "**its check failed**", gap.NotChecked: "not checked here", gap.Beyond: "beyond the checks",
}

// Markdown renders the ledger for people. It adds nothing to the data.
func (l Ledger) Markdown() []byte {
	var b bytes.Buffer
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	p("# Ledger\n\n")
	p("Generated from the sealed bundles by `argus-verify ledger`. Do not edit it: a check compares it with the bundles.\n\n")
	p("- Source: %s at commit `%s`\n- Signer: `%s`\n- Runs: %d\n\n", cell(l.Repository), l.Commit, l.Signer, len(l.Entries))
	counts := map[gap.Verdict]int{}
	for _, e := range l.Entries {
		counts[e.Verdict]++
	}
	p("| Verdict | Runs | Meaning |\n| --- | ---: | --- |\n")
	for _, v := range gap.Verdicts {
		p("| `%s` | %d | %s |\n", v, counts[v], meaning[v])
	}
	p("\n%s\n\n", l.Limitations)
	p("[REPRODUCE.md](REPRODUCE.md) tells how to repeat a run with one command.\n\n")
	p("## Runs\n\n| Profile | Subject | Verdict | Headline claims checked here | Checks passed | Exemptions | Time |\n| --- | --- | --- | ---: | ---: | ---: | ---: |\n")
	for _, e := range l.Entries {
		checked, headlines := 0, 0
		for _, c := range e.Claims {
			if c.Headline {
				headlines++
				if c.Status == gap.Checked {
					checked++
				}
			}
		}
		passed := 0
		for _, c := range e.Checks {
			if c.State == audit.Pass {
				passed++
			}
		}
		p("| [%s](#%s) | %s | `%s` | %d of %d | %d of %d | %d | %s |\n", e.Profile, anchor(e.Profile), cell(e.Title), e.Verdict, checked, headlines, passed, len(e.Checks), len(e.Exemptions), duration(e.Seconds))
	}
	p("\nA claim counts as checked if its evidence passed in this run. *Recomputed* means that a reviewed script derived the number again from data in the repository. Timings in that data are the authors' and were not measured again.\n")
	for _, e := range l.Entries {
		l.entry(p, e)
	}
	return b.Bytes()
}

func (l Ledger) entry(p func(string, ...any), e Entry) {
	p("\n## %s\n\n**%s** · `%s` · %s on %s\n\n", e.Profile, cell(e.Title), e.Verdict, duration(e.Seconds), cell(e.Processor))
	p("[Folder](%s/tree/%s/%s) · [bundle](%s) · run `%s` · sealed %s\n\n", l.Repository, l.Commit, e.Folder, e.Bundle, e.RunID, e.SealedAt)
	for _, r := range e.Reasons {
		p("- %s\n", cell(r))
	}
	if e.Problem != "" {
		p("- %s\n", cell(e.Problem))
	}
	for _, n := range e.Notes {
		p("\n%s\n", cell(n))
	}
	p("\n| | The note says | Result | Why |\n| --- | --- | --- | --- |\n")
	for _, c := range e.Claims {
		mark := ""
		if c.Headline {
			mark = "●"
		}
		p("| %s | “%s” ([%d](%s/blob/%s/%s#L%d)) | %s | %s |\n", mark, cell(c.Quote.Text), c.Quote.Line, l.Repository, l.Commit, c.Quote.File, c.Quote.Line, outcome(c), cell(c.Detail))
	}
	p("\n● marks a headline claim.\n")
	if len(e.Exemptions) > 0 {
		p("\n| Exemption | Count | Disclosed by the note | Where | What it leaves out |\n| --- | ---: | --- | --- | --- |\n")
		for _, x := range e.Exemptions {
			told := "no"
			if x.Disclosed {
				told = "yes"
			}
			where := cell(x.Where)
			if where == "" {
				where = "the whole folder"
			}
			p("| %s | %d | %s | %s | %s |\n", cell(x.Kind), x.Count, told, where, cell(x.Detail))
		}
	}
	if len(e.Checks) > 0 {
		states := map[audit.State][]string{}
		for _, c := range e.Checks {
			states[c.State] = append(states[c.State], c.Name)
		}
		p("\n")
		for _, s := range []audit.State{audit.Fail, audit.NotRun, audit.Blocked, audit.Uncertain, audit.Pass} {
			if names := states[s]; len(names) > 0 {
				slices.Sort(names)
				shown := names[:min(len(names), 40)]
				p("- %s (%d): %s", s, len(names), "`"+strings.Join(shown, "`, `")+"`")
				if len(names) > len(shown) {
					p(" and %d more", len(names)-len(shown))
				}
				p("\n")
			}
		}
	}
	p("\n```bash\n%s\n```\n", e.Reproduce)
}

// outcome tells how a claim was decided. The detail of a checked claim is the
// list of its evidence.
func outcome(c Claim) string {
	evidence := strings.Split(c.Detail, ", ")
	if c.Status == gap.Checked && !slices.ContainsFunc(evidence, func(e string) bool { return !strings.HasPrefix(e, "recount:") }) {
		return "recomputed here"
	}
	return status[c.Status]
}

func duration(s float64) string {
	return fmt.Sprintf("%.1f s", s)
}

func anchor(id string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return -1
	}, strings.ToLower(id))
}

// cell keeps text from the notes or a sandbox inside its place in a table.
func cell(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.NewReplacer("\\", "\\\\", "|", "\\|", "<", "&lt;", ">", "&gt;", "`", "\\`", "[", "\\[", "]", "\\]", "@", "&#64;").Replace(s)
}
