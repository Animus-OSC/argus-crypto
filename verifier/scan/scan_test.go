package scan

import (
	"strings"
	"testing"
	"testing/fstest"
)

func words(hits []Hit) string {
	var w []string
	for _, h := range hits {
		w = append(w, h.Word)
	}
	return strings.Join(w, ",")
}

func TestLean(t *testing.T) {
	for in, want := range map[string]string{
		"theorem a : True := by sorry":                   "sorry",
		"theorem a : True := sorry":                      "sorry",
		"theorem a : 1 = 1 := by\n  first | rfl | sorry": "sorry",
		"theorem a : p := by\n  admit":                   "admit",
		"theorem a : p := sorryAx _ false":               "sorryAx",
		"axiom choice2 : False":                          "axiom",
		"@[simp] private axiom x : False":                "axiom",
		"theorem a : p := by native_decide":              "native_decide",
		"@[implemented_by f] def g := 1":                 "implemented_by",
		"set_option debug.skipKernelTC true in":          "skipKernelTC",
		"partial def f := f":                             "partial",
		// The tactic that leaves the rest of a proof out, and the same word as a name.
		"theorem a : p := by\n  stop\n  simp":                                   "stop",
		"theorem a : p := by\n  simp; stop; omega":                              "stop",
		"theorem a : p := by stop simp":                                         "stop",
		"theorem a : p := by\n  cases h with\n  | a => stop":                    "stop",
		"theorem a : p := by\n  · stop exact h":                                 "stop",
		"theorem a : p := by\n  first | (stop) | simp":                          "stop",
		"theorem a : p := by\n  | b => stop exact h":                            "stop",
		"structure S where\n  stop : ∀ n, n = n":                                "",
		"theorem a : p := by first | (have : False := (by admit); fail) | simp": "admit",
		"theorem a : p := by\n  intro h\n  · admit":                             "admit",
		"def admit (M : Bytes) := M":                                            "",
		"  | admit p rid => exact h":                                            "",
		"def f (start stop : ℕ) := stop":                                        "",
		"theorem a : p := by\n  have stop := h":                                 "",
		"theorem a : p := fun stop => h stop":                                   "",
		"| skip | stop => exact h":                                              "",
		"theorem a : p := by obtain ⟨stop, h⟩ := g":                             "",
		// Mentions are not uses.
		"-- sorry":                                  "",
		"/- sorry /- nested sorry -/ sorry -/":      "",
		"/-- no sorry here -/\ntheorem a : p := h":  "",
		"def s := \"sorry\"":                        "",
		"def s := \"a\\\"sorry\"":                   "",
		"def s := r#\"a\"sorry\"#":                  "",
		"def c := '\"' -- sorry":                    "",
		"def c := '\\\"'\ntheorem a : p := sorry":   "sorry",
		"def not_sorry' := 1":                       "",
		"theorem sorry_free : p := h":               "",
		"def x := foo.sorry":                        "",
		"def «sorry» := 1":                          "",
		"theorem f' (h : a = 'b') : p := by sorry":  "sorry",
		"/- a -/ theorem a : p := sorry /- b -/":    "sorry",
		"theorem axiom_of_choice : p := h":          "",
		"theorem a : p := by\n  exact h --/- sorry": "",
	} {
		if got := words(Text("A.lean", in)); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

// Every pattern has to name a literal that its matches contain, or the
// prefilter would hide them.
func TestPrefilterLosesNothing(t *testing.T) {
	samples := []string{"sorry", "admit", "sorryAx", "stop", "axiom a : p", "native_decide", "bv_decide", "@[implemented_by f]", "@[extern \"f\"]", "skipKernelTC", "reduceBool", "reduceNat", "ofReduceBool", "trustCompiler", "opaque x", "partial def", "unsafe def",
		"#[ignore]", "todo!()", "unimplemented!()", "kani::assume(x)", "assume(x)", "admit()", "external_body", "#[trusted]", "pytest.mark.skip(", "mark.skipif", "unittest.skipUnless", "mark.xfail", "unittest.expectedFailure", "self.skipTest(", "pytest.skip(",
		"t.Skip(", "b.Skipf(", "t.SkipNow(", "testing.Short()", "vm.skip(", "vm.assume(", "vm.store(", "vm.startPrank(", "deal(", "hoax(", "startHoax(", "x || true", "x || :", "continue-on-error: true",
		"Admitted", "Abort", "Axiom a", "Axioms a", "Parameter a", "Parameters a", "Conjecture a", "Hypothesis a", "oops", "axiomatization", "oracle", "{:axiom}", "{:extern}", "{:verify false}"}
	matched := map[string]bool{}
	for ext, lang := range languages {
		for _, p := range lang.patterns {
			for _, s := range samples {
				if p.re.MatchString(s) {
					matched[ext+p.word] = true
					if !p.possible(s) {
						t.Errorf("%s: %q matches %q without its literals", ext, s, p.word)
					}
				}
			}
			if !matched[ext+p.word] {
				t.Errorf("%s: no sample for %q", ext, p.word)
			}
		}
	}
}

func TestEnclosingDeclaration(t *testing.T) {
	text := "namespace A\nsection\ntheorem x : p := h\nend\nnamespace B\nprotected theorem y\n    (h : q) : p := by\n  sorry\nend B\nend A\ntheorem _root_.z : p := sorry\n"
	hits := Text("A.lean", text)
	if len(hits) != 2 || hits[0].Within != "A.B.y" || hits[0].Line != 8 || hits[1].Within != "z" {
		t.Fatalf("%+v", hits)
	}
}

func TestOtherLanguages(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"a.rs", "#[test]\n#[ignore = \"slow\"]\nfn f() {}", "#[ignore]"},
		{"a.rs", "// #[ignore]\nlet s = \"#[ignore]\";", ""},
		{"a.rs", "fn f() { todo!() }", "todo!"},
		{"a.rs", "fn f<'a>(x: &'a str) { kani::assume(x > 0); }", "assume"},
		{"a.rs", "pub fn admit(t: &T) -> bool { true }", ""},
		{"a.rs", "proof! { admit(); }", "assume"},
		{"a.py", "@pytest.mark.skip(reason='x')\ndef test(): pass", "skip"},
		{"a.py", "@unittest.skipUnless(X, 'x')\ndef test(): pass\n", "skip"},
		{"a.py", "# pytest.skip()\n\"\"\"\npytest.skip()\n\"\"\"", ""},
		{"a_test.go", "func TestA(t *testing.T) { t.Skip(\"x\") }", "t.Skip"},
		{"a.t.sol", "function test() public { vm.assume(x > 1); vm.store(a, b, c); }", "vm.assume,state cheat"},
		{"a.t.sol", "function test() public { vm.startPrank(a); deal(a, 1 ether); idealize(b); }", "account cheat,account cheat"},
		{"a.sh", "make test || true", "|| true"},
		{"a.sh", "# make test || true", ""},
		{"ci.yml", "      continue-on-error: true", "continue-on-error"},
		{"a.v", "Theorem x : p. Proof. Admitted.", "Admitted"},
		{"a.v", "(* Admitted. *) Theorem x : p. Proof. exact h. Qed.", ""},
		{"a.v", "Axiom x : False.", "Axiom"},
		{"a.thy", "lemma x: \"p\" sorry", "sorry"},
		{"a.dfy", "lemma x() { assume false; }", "assume"},
		{"a.txt", "sorry", ""},
	} {
		if got := words(Text(c.name, c.in)); got != c.want {
			t.Errorf("%s %q: got %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

func TestTree(t *testing.T) {
	r, err := Tree(fstest.MapFS{
		"lean/A.lean":      {Data: []byte("theorem a : p := sorry")},
		"lean/note.md":     {Data: []byte("sorry")},
		"vendor/B.lean":    {Data: []byte("theorem a : p := sorry")},
		".git/C.lean":      {Data: []byte("theorem a : p := sorry")},
		"tests/a_test.go":  {Data: []byte("package a")},
		"lean/link/D.lean": {Data: []byte("lean/A.lean"), Mode: 1 << 27},
	}, "vendor")
	if err != nil || r.Files != 2 || len(r.Hits) != 1 || r.Hits[0].Path != "lean/A.lean" {
		t.Fatalf("%+v %v", r, err)
	}
}

func FuzzBlankKeepsLayout(f *testing.F) {
	for _, s := range []string{"/- a", "\"\\", "'\\'", "r#\"", "«a", "(* (* *)", "`", "'''", "/*/", "'\"'"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for name, lang := range languages {
			out := lang.blank(s)
			if len(out) != len(s) || strings.Count(out, "\n") != strings.Count(s, "\n") {
				t.Fatalf("%s: layout changed for %q", name, s)
			}
			Text("a"+name, s)
		}
	})
}
