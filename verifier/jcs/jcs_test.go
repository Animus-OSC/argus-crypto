package jcs

import (
	"math"
	"strings"
	"testing"
)

// The samples of RFC 8785, appendix B.
func TestNumbersOfTheRFC(t *testing.T) {
	for bits, want := range map[uint64]string{
		0x0000000000000000: "0", 0x8000000000000000: "0",
		0x0000000000000001: "5e-324", 0x8000000000000001: "-5e-324",
		0x7fefffffffffffff: "1.7976931348623157e+308", 0xffefffffffffffff: "-1.7976931348623157e+308",
		0x4340000000000000: "9007199254740992", 0xc340000000000000: "-9007199254740992",
		0x4430000000000000: "295147905179352830000",
		0x44b52d02c7e14af5: "9.999999999999997e+22", 0x44b52d02c7e14af6: "1e+23", 0x44b52d02c7e14af7: "1.0000000000000001e+23",
		0x444b1ae4d6e2ef4e: "999999999999999700000", 0x444b1ae4d6e2ef4f: "999999999999999900000", 0x444b1ae4d6e2ef50: "1e+21",
		0x3eb0c6f7a0b5ed8c: "9.999999999999997e-7", 0x3eb0c6f7a0b5ed8d: "0.000001",
		0x41b3de4355555553: "333333333.3333332", 0x41b3de4355555554: "333333333.33333325",
		0x41b3de4355555555: "333333333.3333333", 0x41b3de4355555556: "333333333.3333334", 0x41b3de4355555557: "333333333.33333343",
		0xbecbf647612f3696: "-0.0000033333333333333333", 0x43143ff3c1cb0959: "1424953923781206.2",
	} {
		if got := Float(math.Float64frombits(bits)); got != want {
			t.Errorf("%016x: got %s, want %s", bits, got, want)
		}
	}
}

// The example of section 3.2.2 with its result from section 3.2.3.
func TestExampleOfTheRFC(t *testing.T) {
	in := `{
  "numbers": [333333333.33333329, 1E30, 4.50, 2e-3, 0.000000000000000000000000001],
  "string": "\u20ac$\u000F\u000aA'\u0042\u0022\u005c\\\"\/",
  "literals": [null, true, false]
}`
	want := `{"literals":[null,true,false],"numbers":[333333333.3333333,1e+30,4.5,0.002,1e-27],"string":"€$\u000f\nA'B\"\\\\\"/"}`
	got, err := Canonical([]byte(in))
	if err != nil || string(got) != want {
		t.Fatalf("got %s, %v", got, err)
	}
}

func TestNamesSortByUTF16(t *testing.T) {
	// U+FB33 sorts after U+1F600 by UTF-16 units (0xD83D < 0xFB33), before it by code points.
	got, err := Canonical([]byte(`{"\u20ac":1,"\r":2,"\ufb33":3,"1":4,"\ud83d\ude00":5,"\u0080":6,"\u00f6":7}`))
	want := "{\"\\r\":2,\"1\":4,\"\u0080\":6,\"ö\":7,\"€\":1,\"😀\":5,\"\ufb33\":3}"
	if err != nil || string(got) != want {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestCanonicalIsIdempotentAndIgnoresLayout(t *testing.T) {
	a, err := Canonical([]byte("{ \"b\" : [1,\t2] , \"a\" : {\"y\":\"<&>\u2028\", \"x\":null} }"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Canonical(a)
	if err != nil || string(a) != string(b) || string(a) != "{\"a\":{\"x\":null,\"y\":\"<&>\u2028\"},\"b\":[1,2]}" {
		t.Fatalf("%q %q %v", a, b, err)
	}
	m, err := Marshal(map[string]any{"y": "<&>", "x": 1})
	if err != nil || string(m) != `{"x":1,"y":"<&>"}` {
		t.Fatalf("%q %v", m, err)
	}
}

func TestRefusals(t *testing.T) {
	for name, in := range map[string]string{
		"duplicate name": `{"a":1,"a":2}`, "names that differ in case": `{"a":1,"A":2}`, "lone surrogate": `"\ud800"`,
		"trailing data": `{} {}`, "empty": ``, "rounded integer": `9007199254740993`, "overflow": `1e999`,
		"depth": strings.Repeat("[", 40) + strings.Repeat("]", 40), "invalid UTF-8": "\"\xff\"", "comment": `{}//`,
	} {
		if out, err := Canonical([]byte(in)); err == nil {
			t.Errorf("%s: accepted as %s", name, out)
		}
	}
}
