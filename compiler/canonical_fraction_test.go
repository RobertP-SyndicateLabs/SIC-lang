package compiler

import (
	"bytes"
	"testing"
)

func TestCanonicalFractionConstruction(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL a BE FRACTION 1 OVER 3
SIGIL b BE FRACTION 2 OVER 3
SAY: a + b
SAY: a - b
SAY: a * b
SAY: a / b
SAY: a EQUALS (FRACTION 2 OVER 6)
SAY: 7 / 3
`), "1/1\n-1/3\n2/9\n1/2\ntrue\n2\n")
}

func TestCanonicalFractionRejections(t *testing.T) {
	for _, body := range []string{
		"SAY: FRACTION 1 OVER 0",
		"SAY: FRACTION 1 OVER 3 + 1",
		"SAY: FRACTION 1 OVER 3 % (FRACTION 2 OVER 3)",
		"INVISIBLE SIGIL secret BE 3\nSAY: FRACTION 1 OVER secret",
		"INVISIBLE SIGIL secret BE FRACTION 1 OVER 3\nSAY: secret + (FRACTION 2 OVER 3)",
	} {
		var output bytes.Buffer
		if err := ExecuteCanonical(canonicalFixture(body), "fraction.sic", &output); err == nil || output.Len() != 0 {
			t.Fatal("invalid fraction admitted", body, err)
		}
	}
}
