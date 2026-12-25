package scan

import (
	"strings"
	"testing"
	"time"
)

func TestHostileTextTakesLinearTime(t *testing.T) {
	for _, unit := range []string{"«", "`", "'''", `"""`, "/-", "/*", "(*", "r#", `'\`, `"`, "axiom ", "@[", "@[]", "namespace a\n", "theorem a\n", "sorry "} {
		text := strings.Repeat(unit, (256<<10)/len(unit))
		for _, name := range []string{"a.lean", "a.rs", "a.py", "a.v"} {
			start := time.Now()
			Text(name, text)
			if spent := time.Since(start); spent > 4*time.Second {
				t.Errorf("%s of %q: %s", name, unit, spent)
			}
		}
	}
}
