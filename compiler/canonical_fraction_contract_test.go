package compiler

import (
	"bytes"
	"testing"
)

func TestCanonicalFractionContracts(t *testing.T) {
	source := canonicalTestHeader + `
WORK Double WITH SIGIL x AS FRACTION MUST YIELD FRACTION:
    BESTOW x + x
CEASE WORK.

WORK MAIN:
    SIGIL half AS FRACTION BE FRACTION 1 OVER 2
    SUMMON WORK Double WITH SIGIL half TO YIELD SIGIL whole
    SAY: whole
    SAY: INTEGER(whole)
    SAY: FRACTION -3 OVER 4
    SAY: -half
    SIGIL fraction BE 10
    SAY: fraction - 1
CEASE WORK.
`
	canonicalExecuteFixture(t, source, "1/1\n1\n-3/4\n-1/2\n9\n")
}

func TestCanonicalFractionConversionRejection(t *testing.T) {
	for _, body := range []string{
		"SAY: INTEGER(FRACTION 1 OVER 3)",
		"SAY: INTEGER(1)",
		"SIGIL n AS INTEGER BE FRACTION 2 OVER 2",
		"INVISIBLE SIGIL x BE FRACTION 2 OVER 2\nSAY: INTEGER(x)",
	} {
		var output bytes.Buffer
		if err := ExecuteCanonical(canonicalFixture(body), "conversion.sic", &output); err == nil || output.Len() != 0 {
			t.Fatal("invalid conversion admitted", body, err)
		}
	}
}
