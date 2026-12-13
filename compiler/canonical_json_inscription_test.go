package compiler

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestCanonicalJSONInscription(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL covenant BE MANIFEST "{\"z\":[true,null],\"a\":9007199254740993}" AS JSON TO YIELD CODEX
SIGIL inscription AS TEXT BE INSCRIBE covenant AS JSON
SAY: inscription
SIGIL restored BE MANIFEST inscription AS JSON TO YIELD CODEX
SAY: restored EQUALS covenant
SAY: INSCRIBE TRUE AS JSON
SAY: INSCRIBE 42 AS JSON
SAY: INSCRIBE "text" AS JSON
SAY: INSCRIBE (MANIFEST "null" AS JSON TO YIELD VOID) AS JSON
SAY: INSCRIBE (MANIFEST "[]" AS JSON TO YIELD LITANY) AS JSON
SAY: INSCRIBE (MANIFEST "{}" AS JSON TO YIELD CODEX) AS JSON
SIGIL inscribe BE "name"
SAY: inscribe CONTAINS "am"
`), "{\"a\":9007199254740993,\"z\":[true,null]}\ntrue\ntrue\n42\n\"text\"\nnull\n[]\n{}\ntrue\n")
}

func TestStructuredJSONInscriptionRoundTrip(t *testing.T) {
	for _, raw := range []string{
		`{"text":"\u00e9\ud83d\ude42","quoted":"a\"b","escaped":"\n","html":"<>&","empty":[]}`,
		`[9007199254740993,-7,true,false,null,{},[]]`,
		`"text"`, `null`, `-999999999999999999999999999999`,
	} {
		original, err := interpretStructuredJSON(raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := inscribeStructuredJSON(original, nil)
		if err != nil {
			t.Fatal(err)
		}
		restored, err := interpretStructuredJSON(encoded, nil)
		if err != nil || !original.identical(restored) {
			t.Fatal("structured identity lost", err)
		}
	}
	for _, invalid := range []sicValue{{}, valueFromFloat(1.5), valueFromText(string([]byte{255}))} {
		if result, err := inscribeStructuredJSON(invalid, nil); !errors.Is(err, errStructuredDomain) || result != "" {
			t.Fatal("unsupported value serialized", err)
		}
	}
	if result, err := inscribeStructuredJSON(valueFromText(strings.Repeat("<", structuredMaxBytes/2)), nil); !errors.Is(err, errStructuredLimit) || result != "" {
		t.Fatal("serialized byte ceiling not enforced", err)
	}
}

func TestCanonicalJSONInscriptionAdmission(t *testing.T) {
	for _, raw := range []string{"[]", "[1,2]"} {
		var output bytes.Buffer
		err := ExecuteCanonical(canonicalFixture("INVISIBLE SIGIL secret BE MANIFEST \""+raw+"\" AS JSON TO YIELD LITANY\nSAY: INSCRIBE secret AS JSON"), "inscribe.sic", &output)
		var failure *CanonicalRuntimeError
		if !errors.As(err, &failure) || failure.Code != "C1-R021" || output.Len() != 0 {
			t.Fatalf("protected inscription admitted: %v", err)
		}
	}
}
