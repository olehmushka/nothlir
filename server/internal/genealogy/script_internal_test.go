package genealogy

import (
	"testing"
	"unicode"
)

// ONT-045. A newer version of Go can know more scripts. Then this test says which codes are missing.
func TestONT045EveryScriptOfGoHasItsOwnCode(t *testing.T) {
	names := map[Script]string{}
	for name := range unicode.Scripts {
		code, ok := scriptCodes[name]
		if !ok || len(code) != 4 {
			t.Errorf("%s has the code %q", name, code)
		}
		if other, used := names[code]; used {
			t.Errorf("%s and %s have the same code %s", name, other, code)
		}
		names[code] = name
	}
}
