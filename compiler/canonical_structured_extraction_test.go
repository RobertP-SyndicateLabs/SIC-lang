package compiler

import (
	"bytes"
	"errors"
	"testing"
)

func TestCanonicalManifestAndExtract(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL covenant AS CODEX BE MANIFEST "{\"reserve\":9007199254740993,\"items\":[true,null]}" AS JSON TO YIELD CODEX
SIGIL reserve BE EXTRACT "reserve" FROM covenant TO YIELD INTEGER
SAY: reserve
SIGIL items BE EXTRACT "items" FROM covenant TO YIELD LITANY
SAY: EXTRACT 0 FROM items TO YIELD TRUTH
SIGIL absence BE EXTRACT 1 FROM items TO YIELD VOID
SAY: absence EQUALS (MANIFEST "null" AS JSON TO YIELD VOID)
SAY: EXTRACT "reserve" FROM covenant TO YIELD INTEGER + 1
SAY: covenant EQUALS (INTERPRET "{\"items\":[true,null],\"reserve\":9007199254740993}" AS JSON TO YIELD CODEX)
SIGIL manifest BE "manifest"
SIGIL extract BE "extract"
SAY: manifest CONTAINS "fest"
SAY: extract BEGINS WITH "ex"
`), "9007199254740993\ntrue\ntrue\n9007199254740994\ntrue\ntrue\ntrue\n")
}

func TestCanonicalExtractionConsequences(t *testing.T) {
	for _, tc := range []struct{ expression, omen string }{
		{`EXTRACT "missing" FROM covenant TO YIELD VOID`, "missing_member"},
		{`EXTRACT "n" FROM covenant TO YIELD TEXT`, "member_domain_mismatch"},
		{`EXTRACT 2 FROM items TO YIELD VOID`, "index_out_of_range"},
		{`EXTRACT (-1) FROM items TO YIELD INTEGER`, "index_out_of_range"},
		{`EXTRACT 999999999999999999999999999 FROM items TO YIELD INTEGER`, "index_out_of_range"},
	} {
		var output bytes.Buffer
		source := canonicalFixture(`SIGIL covenant BE MANIFEST "{\"n\":1}" AS JSON TO YIELD CODEX
SIGIL items BE MANIFEST "[1]" AS JSON TO YIELD LITANY
SIGIL result BE ` + tc.expression)
		err := ExecuteCanonical(source, "extract.sic", &output)
		var omen *CanonicalOmen
		if !errors.As(err, &omen) || omen.Name != tc.omen || output.Len() != 0 {
			t.Fatalf("unexpected extraction consequence: %v", err)
		}
	}
}

func TestCanonicalExtractionAdmission(t *testing.T) {
	for _, body := range []string{
		`INVISIBLE SIGIL source BE MANIFEST "{\"a\":1}" AS JSON TO YIELD CODEX
SAY: EXTRACT "a" FROM source TO YIELD INTEGER`,
		`INVISIBLE SIGIL source BE MANIFEST "{}" AS JSON TO YIELD CODEX
SAY: EXTRACT "a" FROM source TO YIELD INTEGER`,
		`SIGIL source BE MANIFEST "{\"a\":1}" AS JSON TO YIELD CODEX
INVISIBLE SIGIL selector BE "a"
SAY: EXTRACT selector FROM source TO YIELD INTEGER`,
		`SIGIL source BE MANIFEST "{\"a\":1}" AS JSON TO YIELD CODEX
INVISIBLE SIGIL selector BE "missing"
SAY: EXTRACT selector FROM source TO YIELD INTEGER`,
	} {
		var output bytes.Buffer
		err := ExecuteCanonical(canonicalFixture(body), "extract.sic", &output)
		var failure *CanonicalRuntimeError
		if !errors.As(err, &failure) || failure.Code != "C1-R021" || output.Len() != 0 {
			t.Fatalf("protected extraction admitted: %v", err)
		}
	}
	for _, expression := range []string{
		`EXTRACT 0 FROM covenant TO YIELD INTEGER`,
		`EXTRACT "a" FROM items TO YIELD INTEGER`,
		`EXTRACT 0 FROM 42 TO YIELD INTEGER`,
	} {
		var output bytes.Buffer
		source := canonicalFixture(`SIGIL covenant BE MANIFEST "{}" AS JSON TO YIELD CODEX
SIGIL items BE MANIFEST "[]" AS JSON TO YIELD LITANY
SAY: ` + expression)
		if err := ExecuteCanonical(source, "extract.sic", &output); err == nil || output.Len() != 0 {
			t.Fatalf("invalid extraction admitted: %v", err)
		}
	}
}
