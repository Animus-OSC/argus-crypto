package scan

import "strings"

// The functions below replace comments and the contents of strings by spaces,
// so that lines and columns stay.

func hide(b []byte, from, to int) {
	for i := from; i < to && i < len(b); i++ {
		if b[i] != '\n' {
			b[i] = ' '
		}
	}
}

// quoted returns the end of a string that starts at i with the quote q.
func quoted(s string, i int, q byte, lines bool) int {
	for j := i + 1; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case q:
			return j + 1
		case '\n':
			if !lines {
				return j
			}
		}
	}
	return len(s)
}

// nested returns the end of a comment that can hold comments of its own kind.
func nested(s string, i int, open, end string) int {
	depth := 0
	for i < len(s) {
		switch {
		case strings.HasPrefix(s[i:], open):
			depth++
			i += len(open)
		case strings.HasPrefix(s[i:], end):
			depth--
			i += len(end)
			if depth == 0 {
				return i
			}
		default:
			i++
		}
	}
	return len(s)
}

func toLineEnd(s string, i int) int {
	if n := strings.IndexByte(s[i:], '\n'); n >= 0 {
		return i + n
	}
	return len(s)
}

func nameByte(c byte) bool {
	return c == '_' || c == '\'' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// raw returns the end of a raw string r"…" or r#"…"# at i, or 0.
func raw(s string, i int) int {
	if s[i] != 'r' || i > 0 && nameByte(s[i-1]) && s[i-1] != 'b' {
		return 0
	}
	j := i + 1
	for j < len(s) && s[j] == '#' {
		j++
	}
	if j >= len(s) || s[j] != '"' {
		return 0
	}
	end := `"` + strings.Repeat("#", j-i-1)
	if n := strings.Index(s[j+1:], end); n >= 0 {
		return j + 1 + n + len(end)
	}
	return len(s)
}

// closer finds the end of a pair without searching the same text again when
// the end is missing, so that hostile input costs linear time.
type closer struct{ missing map[string]bool }

func (c *closer) after(s string, i int, open, end string) int {
	if c.missing[end] {
		return 0
	}
	n := strings.Index(s[i+len(open):], end)
	if n < 0 {
		if c.missing == nil {
			c.missing = map[string]bool{}
		}
		c.missing[end] = true
		return 0
	}
	return i + len(open) + n + len(end)
}

func blankLean(s string) string {
	b := []byte(s)
	var pairs closer
	for i := 0; i < len(s); {
		end := 0
		switch {
		case strings.HasPrefix(s[i:], "/-"):
			end = nested(s, i, "/-", "-/")
		case strings.HasPrefix(s[i:], "--"):
			end = toLineEnd(s, i)
		case s[i] == '"':
			end = quoted(s, i, '"', true)
		case s[i] == 'r':
			end = raw(s, i)
		case s[i] == '\'' && (i == 0 || !nameByte(s[i-1])):
			// A character literal, which may hold a quotation mark.
			if j := character(s, i); j > 0 {
				end = j
			}
		case strings.HasPrefix(s[i:], "«"):
			// A name in quotation marks is a name, whatever it spells.
			end = pairs.after(s, i, "«", "»")
		}
		if end > i {
			hide(b, i, end)
			i = end
			continue
		}
		i++
	}
	return string(b)
}

func character(s string, i int) int {
	if i+2 < len(s) && s[i+1] == '\\' {
		if n := strings.IndexByte(s[i+3:min(len(s), i+14)], '\''); n >= 0 {
			return i + 3 + n + 1
		}
		return 0
	}
	for j := i + 2; j < len(s) && j <= i+5; j++ {
		if s[j] == '\'' {
			return j + 1
		}
		if s[j] < 0x80 {
			return 0
		}
	}
	return 0
}

// blankC serves C, Go, Rust, Solidity and Dafny. Block comments nest in Rust
// only; reading them as nested in the others can hide text, never add a hit.
func blankC(s string) string {
	b := []byte(s)
	var pairs closer
	for i := 0; i < len(s); {
		end := 0
		switch {
		case strings.HasPrefix(s[i:], "/*"):
			end = nested(s, i, "/*", "*/")
		case strings.HasPrefix(s[i:], "//"):
			end = toLineEnd(s, i)
		case s[i] == '"':
			end = quoted(s, i, '"', true)
		case s[i] == '`':
			end = pairs.after(s, i, "`", "`")
		case s[i] == 'r':
			end = raw(s, i)
		case s[i] == '\'' && (i == 0 || !nameByte(s[i-1])):
			end = character(s, i)
		}
		if end > i {
			hide(b, i, end)
			i = end
			continue
		}
		i++
	}
	return string(b)
}

// blankHash serves Python, shell and YAML. Strings stay in shell and YAML,
// where commands can stand inside them; Python's long strings are removed.
func blankHash(s string) string {
	b := []byte(s)
	var pairs closer
	for i := 0; i < len(s); {
		end := 0
		switch {
		case strings.HasPrefix(s[i:], `"""`), strings.HasPrefix(s[i:], `'''`):
			end = pairs.after(s, i, s[i:i+3], s[i:i+3])
		case s[i] == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t' || s[i-1] == '\n' || s[i-1] == ';'):
			end = toLineEnd(s, i)
		}
		if end > i {
			hide(b, i, end)
			i = end
			continue
		}
		i++
	}
	return string(b)
}

// blankCoq serves Coq and Isabelle.
func blankCoq(s string) string {
	b := []byte(s)
	for i := 0; i < len(s); {
		end := 0
		switch {
		case strings.HasPrefix(s[i:], "(*"):
			end = nested(s, i, "(*", "*)")
		case s[i] == '"':
			end = quoted(s, i, '"', true)
		}
		if end > i {
			hide(b, i, end)
			i = end
			continue
		}
		i++
	}
	return string(b)
}
