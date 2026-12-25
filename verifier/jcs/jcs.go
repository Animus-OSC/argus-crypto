// Package jcs implements the JSON Canonicalization Scheme of RFC 8785.
//
// The input rules are stricter than the RFC where a silent loss could change
// what a signature covers: keys that differ only in case, lone surrogates and
// integers that a double cannot hold are refused instead of being rounded.
package jcs

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/Animus-OSC/argus-open/internal/wire"
)

const (
	maxDepth   = 32
	maxInteger = 1<<53 - 1
)

// Marshal encodes a Go value and returns its canonical form.
func Marshal(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return Canonical(raw)
}

// Canonical returns the RFC 8785 form of one JSON text.
func Canonical(raw []byte) ([]byte, error) {
	if !wire.Unique(raw, maxDepth) {
		return nil, errors.New("jcs: invalid, ambiguous or too deeply nested JSON")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, errors.New("jcs: invalid JSON")
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("jcs: trailing data")
	}
	var b bytes.Buffer
	if err := write(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func write(b *bytes.Buffer, v any) error {
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(t))
	case string:
		quote(b, t)
	case json.Number:
		s, err := number(t.String())
		if err != nil {
			return err
		}
		b.WriteString(s)
	case []any:
		b.WriteByte('[')
		for i, e := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := write(b, e); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case map[string]any:
		type member struct {
			units []uint16
			name  string
		}
		members := make([]member, 0, len(t))
		for name := range t {
			members = append(members, member{utf16.Encode([]rune(name)), name})
		}
		// Section 3.2.3 orders names by UTF-16 code units, not by code points.
		slices.SortFunc(members, func(x, y member) int { return slices.Compare(x.units, y.units) })
		b.WriteByte('{')
		for i, m := range members {
			if i > 0 {
				b.WriteByte(',')
			}
			quote(b, m.name)
			b.WriteByte(':')
			if err := write(b, t[m.name]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return errors.New("jcs: unsupported value")
	}
	return nil
}

func quote(b *bytes.Buffer, s string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\f':
			b.WriteString(`\f`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hex[r>>4])
			b.WriteByte(hex[r&15])
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
}

func number(s string) (string, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return "", errors.New("jcs: number outside the range of a double")
	}
	if !strings.ContainsAny(s, ".eE") && math.Abs(f) > maxInteger {
		n, ok := new(big.Int).SetString(s, 10)
		if back, exact := new(big.Float).SetFloat64(f).Int(nil); !ok || exact != big.Exact || n.Cmp(back) != 0 {
			return "", errors.New("jcs: integer that a double cannot hold")
		}
	}
	return Float(f), nil
}

// Float formats a finite double as ECMAScript's Number::toString does.
func Float(f float64) string {
	if f == 0 {
		return "0" // also for the negative zero
	}
	sign := ""
	if f < 0 {
		sign, f = "-", -f
	}
	// The shortest digits that give the same double, as d.ddde±xx.
	mantissa, exp, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	e, _ := strconv.Atoi(exp)
	k, n := len(digits), e+1
	switch {
	case k <= n && n <= 21:
		return sign + digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return sign + digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return sign + "0." + strings.Repeat("0", -n) + digits
	}
	out := digits[:1]
	if k > 1 {
		out += "." + digits[1:]
	}
	if n-1 > 0 {
		return sign + out + "e+" + strconv.Itoa(n-1)
	}
	return sign + out + "e" + strconv.Itoa(n-1)
}
