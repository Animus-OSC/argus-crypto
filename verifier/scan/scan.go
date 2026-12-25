// Package scan finds the places where a proof or a test run can claim more
// than it checks: placeholders, axioms, trust in a compiler, skipped tests and
// masked failures. It reads text only and runs nothing.
//
// A hit is a question, not a verdict. Comments and strings are removed first,
// because a plain search accuses files that merely mention "sorry"; whether a
// remaining hit matters is decided by the reviewed rules of a profile.
package scan

import (
	"errors"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

type Class string

const (
	Placeholder   Class = "placeholder"    // an unproved step: sorry, admit, Admitted
	Axiom         Class = "axiom"          // an assumption added to the logic
	CompilerTrust Class = "compiler-trust" // a result that a compiler, not the kernel, vouches for
	SkippedTest   Class = "skipped-test"   // a test that its author switched off
	Masked        Class = "masked-failure" // a command whose failure is ignored
	TestCheat     Class = "test-cheat"     // a PoC that changes the chain state by fiat
	Opaque        Class = "opaque"         // a constant whose value theorems cannot use; counted only
)

// Gating reports whether an unexplained hit of the class rules out a clean result.
func (c Class) Gating() bool { return c != Opaque }

type Hit struct {
	Class  Class  `json:"class"`
	Word   string `json:"word"`
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Within string `json:"within"` // the enclosing Lean declaration, if any
	Text   string `json:"text"`
}

type pattern struct {
	class Class
	word  string
	re    *regexp.Regexp
	// needs lists literals, one of which every match contains. Most lines have
	// none of them, which spares the expression.
	needs []string
}

type language struct {
	blank    func(string) string
	patterns []pattern
}

func (p pattern) possible(text string) bool {
	return slices.ContainsFunc(p.needs, func(w string) bool { return strings.Contains(text, w) })
}

// The word boundaries of Lean: a letter, digit, _, ', ! or ? continues a name.
func word(class Class, w string) pattern {
	return pattern{class, w, regexp.MustCompile(`(?:^|[^\p{L}\p{N}_'!?.«])(` + w + `)(?:$|[^\p{L}\p{N}_'!?])`), []string{w}}
}
func re(class Class, name, expr string, needs ...string) pattern {
	return pattern{class, name, regexp.MustCompile(expr), needs}
}

// tactic matches a word where a tactic can stand. "stop" replaces the rest of a
// proof by sorry and "admit" a goal; both are also common names of functions,
// constructors and variables, which this leaves out.
func tactic(w string) pattern {
	return re(Placeholder, w, `(?:(?:^|;|\bby|·|<;>)\s*(`+w+`)(?:$|\s*[;)]|\s+[^\s:=,|⟩)\]}←<>∈∉∣≤≥≠+\-*/&.])`+
		`|(?:=>|\bthen|\belse|\bdo|\(|\{)\s*(`+w+`)(?:\s*$|\s*[;)}]|\s+(?:exact|simp|simpa|rfl|apply|rw|intro|cases|induction|omega|decide|linarith|nlinarith|ring|norm_num|have|refine|constructor|aesop|grind|trivial|obtain|rcases|use|ext|calc|show|unfold|split)\b))`, w)
}

var (
	lean = &language{blankLean, []pattern{
		word(Placeholder, "sorry"), word(Placeholder, "sorryAx"), tactic("admit"), tactic("stop"),
		re(Axiom, "axiom", `^\s*(?:@\[[^\]]*\]\s*)*(?:private\s+|protected\s+|noncomputable\s+|unsafe\s+)*(axiom)\s`, "axiom"),
		word(CompilerTrust, "native_decide"), word(CompilerTrust, "bv_decide"), word(CompilerTrust, "implemented_by"), word(CompilerTrust, "extern"),
		re(CompilerTrust, "skipKernelTC", `(skipKernelTC)`, "skipKernelTC"),
		re(CompilerTrust, "reduceBool", `(reduceBool|reduceNat|ofReduceBool|trustCompiler)`, "reduceBool", "reduceNat", "ofReduceBool", "trustCompiler"),
		word(Opaque, "opaque"), word(Opaque, "partial"), word(Opaque, "unsafe"),
	}}
	rust = &language{blankC, []pattern{
		re(SkippedTest, "#[ignore]", `(#\s*\[\s*ignore\b)`, "ignore"), re(Placeholder, "todo!", `\b(todo!|unimplemented!)`, "todo!", "unimplemented!"),
		re(Placeholder, "assume", `\b(kani::assume\s*\(|assume\s*\(|admit\s*\(\s*\))`, "assume", "admit"), re(Axiom, "external_body", `(external_body|#\s*\[\s*trusted\b)`, "external_body", "trusted"),
	}}
	python = &language{blankHash, []pattern{
		re(SkippedTest, "skip", `(@?(?:unittest|pytest\.mark|mark)\.(?:skip|skipIf|skipUnless|skipif|xfail|expectedFailure)\b|\.skipTest\s*\(|\bpytest\.skip\s*\()`, "skip", "xfail", "expectedFailure"),
	}}
	golang = &language{blankC, []pattern{re(SkippedTest, "t.Skip", `\b([tb]\.Skip(?:f|Now)?)\s*\(`, ".Skip"), re(SkippedTest, "testing.Short", `\b(testing\.Short)\s*\(`, "testing.Short")}}
	solid  = &language{blankC, []pattern{
		re(SkippedTest, "vm.skip", `\b(vm\.skip)\s*\(`, "vm.skip"), re(TestCheat, "vm.assume", `\b(vm\.assume)\s*\(`, "vm.assume"),
		re(TestCheat, "state cheat", `\b(vm\.(?:store|etch|mockCall|mockCalls|mockCallRevert|mockFunction|setNonce|setNonceUnsafe|loadAllocs|copyStorage|setArbitraryStorage)|deployCodeTo|stdstore)\b`, "vm.", "deployCodeTo", "stdstore"),
		re(TestCheat, "account cheat", `\b(vm\.(?:prank|startPrank|deal|dealERC20)|deal|hoax|startHoax|changePrank)\s*\(`, "vm.", "deal", "oax", "changePrank"),
	}}
	shell = &language{blankHash, []pattern{re(Masked, "|| true", `(\|\|\s*(?:true|:)(?:\s|;|$|\)))`, "||")}}
	yaml  = &language{blankHash, []pattern{re(Masked, "continue-on-error", `(continue-on-error\s*:\s*true)`, "continue-on-error"), re(Masked, "|| true", `(\|\|\s*(?:true|:)(?:\s|;|$|\)))`, "||")}}
	coq   = &language{blankCoq, []pattern{
		re(Placeholder, "Admitted", `\b(Admitted|admit|Abort)\b`, "Admitted", "admit", "Abort"), re(Axiom, "Axiom", `^\s*(?:Local\s+|Global\s+|#\[[^\]]*\]\s*)*(Axioms?|Parameters?|Conjecture|Hypothesis)\b`, "Axiom", "Parameter", "Conjecture", "Hypothesis"),
	}}
	isabelle = &language{blankCoq, []pattern{re(Placeholder, "sorry", `\b(sorry|oops)\b`, "sorry", "oops"), re(Axiom, "axiomatization", `\b(axiomatization|oracle)\b`, "axiomatization", "oracle")}}
	dafny    = &language{blankC, []pattern{re(Placeholder, "assume", `\b(assume)\b`, "assume"), re(Axiom, "axiom", `(\{:axiom\}|\{:extern\b|\{:verify\s+false\})`, "{:")}}
)

var languages = map[string]*language{
	".lean": lean, ".rs": rust, ".py": python, ".go": golang, ".sol": solid, ".sh": shell, ".bash": shell,
	".yml": yaml, ".yaml": yaml, ".v": coq, ".thy": isabelle, ".dfy": dafny,
}

// Supported reports whether the file's suffix has rules.
func Supported(name string) bool { return languages[path.Ext(name)] != nil }

// Text returns the hits of one file, in order.
func Text(name, text string) []Hit {
	lang := languages[path.Ext(name)]
	if lang == nil {
		return nil
	}
	if !slices.ContainsFunc(lang.patterns, func(p pattern) bool { return p.possible(text) }) {
		return nil
	}
	clean := lang.blank(text)
	var hits []Hit
	var where scope
	original := strings.Split(text, "\n")
	for i, line := range strings.Split(clean, "\n") {
		if lang == lean {
			where.read(line)
		}
		shown := ""
		for _, p := range lang.patterns {
			if !p.possible(line) {
				continue
			}
			for range p.re.FindAllStringIndex(line, -1) {
				if shown == "" {
					shown = clip(original[i])
				}
				hits = append(hits, Hit{Class: p.class, Word: p.word, Path: name, Line: i + 1, Within: where.name(), Text: shown})
			}
		}
	}
	return hits
}

// Limits of a tree, far above the largest note of the pinned repository.
const (
	maxFiles     = 200000
	maxFileBytes = 64 << 20
)

type Result struct {
	Files int   `json:"files"`
	Hits  []Hit `json:"hits"`
}

// Tree scans every supported regular file. Links are not followed. skip names
// folders, relative to the root, that a profile leaves out.
func Tree(root fs.FS, skip ...string) (Result, error) {
	r := Result{Hits: []Hit{}}
	err := fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if slices.Contains(skip, name) || entry.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || !Supported(name) {
			return nil
		}
		if r.Files++; r.Files > maxFiles {
			return errors.New("scan: too many files")
		}
		info, err := entry.Info()
		if err != nil || info.Size() > maxFileBytes {
			return errors.New("scan: unreadable or oversized file " + name)
		}
		raw, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		r.Hits = append(r.Hits, Text(name, string(raw))...)
		return nil
	})
	return r, err
}

// scope follows the namespaces and declarations of Lean, line by line. It names
// places for a reader and for claims about one theorem; it is not a parser.
type scope struct {
	open    []string
	current string
}

var (
	leanOpen  = regexp.MustCompile(`^\s*(?:namespace|section|mutual)(?:\s+(\S+))?\s*$`)
	leanSpace = regexp.MustCompile(`^\s*namespace\s+(\S+)`)
	leanEnd   = regexp.MustCompile(`^\s*end(?:\s+(\S+))?\s*$`)
	leanDecl  = regexp.MustCompile(`^\s*(?:@\[[^\]]*\]\s*)*(?:private\s+|protected\s+|noncomputable\s+|nonrec\s+|unsafe\s+|partial\s+|scoped\s+|local\s+)*(?:theorem|lemma|def|abbrev|instance|example|axiom|opaque|structure|inductive|class)\b\s*([^\s:({\[]*)`)
)

func (s *scope) read(line string) {
	switch {
	case leanSpace.MatchString(line):
		s.open, s.current = append(s.open, leanSpace.FindStringSubmatch(line)[1]), ""
	case leanOpen.MatchString(line):
		s.open = append(s.open, "")
	case leanEnd.MatchString(line):
		if len(s.open) > 0 {
			s.open = s.open[:len(s.open)-1]
		}
		s.current = ""
	default:
		if m := leanDecl.FindStringSubmatch(line); m != nil {
			if s.current = m[1]; s.current == "" {
				s.current = "(unnamed)"
			}
		}
	}
}

func (s *scope) name() string {
	if s.current == "" {
		return ""
	}
	var parts []string
	for _, n := range s.open {
		if n != "" {
			parts = append(parts, n)
		}
	}
	if name, ok := strings.CutPrefix(s.current, "_root_."); ok {
		return name
	}
	return strings.Join(append(parts, s.current), ".")
}

func clip(s string) string {
	s = s[:min(len(s), 1000)]
	s = strings.Join(strings.Fields(strings.ToValidUTF8(s, "?")), " ")
	if len(s) > 160 {
		s = strings.ToValidUTF8(s[:160], "") + "…"
	}
	return s
}
