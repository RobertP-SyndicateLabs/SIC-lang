package compiler

import (
	"bytes"
	"errors"
	"testing"
)

func TestCanonicalJSONInterpretation(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL covenant AS CODEX BE INTERPRET "{\"z\": [true, null], \"a\": 9007199254740993}" AS JSON TO YIELD CODEX
SIGIL equivalent BE INTERPRET "{\"a\":9007199254740993,\"z\":[true,null]}" AS JSON TO YIELD CODEX
SAY: covenant EQUALS equivalent
SIGIL readings AS LITANY BE INTERPRET "[1,2]" AS JSON TO YIELD LITANY
SIGIL reversed AS LITANY BE INTERPRET "[2,1]" AS JSON TO YIELD LITANY
SAY: readings DOES NOT EQUAL reversed
SIGIL absence AS VOID BE INTERPRET "null" AS JSON TO YIELD VOID
SAY: absence EQUALS (INTERPRET "null" AS JSON TO YIELD VOID)
SAY: INTERPRET "9007199254740993" AS JSON TO YIELD INTEGER
SAY: INTERPRET "true" AS JSON TO YIELD TRUTH
readings BECOMES reversed
SAY: readings EQUALS reversed
`), "true\ntrue\ntrue\n9007199254740993\ntrue\ntrue\n")
}

func TestCanonicalJSONInterpretationAdmission(t *testing.T) {
	for _, tc := range []struct{ raw, domain, omen string }{
		{"[]", "CODEX", "json_domain_mismatch"},
		{"{}", "LITANY", "json_domain_mismatch"},
		{"1.5", "INTEGER", "invalid_json"},
		{"1e2", "INTEGER", "invalid_json"},
		{"[] []", "LITANY", "invalid_json"},
		{"not-json", "CODEX", "invalid_json"},
	} {
		var output bytes.Buffer
		err := ExecuteCanonical(canonicalFixture("SIGIL data BE INTERPRET \""+tc.raw+"\" AS JSON TO YIELD "+tc.domain), "interpret.sic", &output)
		var omen *CanonicalOmen
		if !errors.As(err, &omen) || omen.Name != tc.omen || output.Len() != 0 {
			t.Fatalf("unexpected interpretation consequence: %v", err)
		}
	}
	for _, raw := range []string{"[]", "invalid"} {
		var output bytes.Buffer
		err := ExecuteCanonical(canonicalFixture("INVISIBLE SIGIL secret BE \""+raw+"\"\nSIGIL data BE INTERPRET secret AS JSON TO YIELD LITANY"), "interpret.sic", &output)
		var failure *CanonicalRuntimeError
		if !errors.As(err, &failure) || failure.Code != "C1-R021" || output.Len() != 0 {
			t.Fatalf("protected interpretation admitted: %v", err)
		}
	}
}

func TestStructuredJSONInterpretationExactness(t *testing.T) {
	v, err := interpretStructuredJSON(`{"n":9007199254740993,"items":[null,true]}`, nil)
	if err != nil {
		t.Fatal(err)
	}
	n, ok := v.codexField("n")
	if !ok || !n.identical(valueFromInt64(9007199254740993)) {
		t.Fatal("INTEGER identity lost")
	}
	items, ok := v.codexField("items")
	if !ok {
		t.Fatal("missing LITANY")
	}
	first, ok := items.litanyItem(0)
	if !ok || !first.identical(valueFromVoid()) {
		t.Fatal("VOID identity lost")
	}
	if _, err := interpretStructuredJSON(`{"a":1,"\u0061":2}`, nil); err == nil {
		t.Fatal("duplicate decoded key admitted")
	}
}
