package compiler

import (
	"bytes"
	"errors"
	"testing"
)

func TestCanonicalJSONRefinement(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL manuscript BE "{ \"z\": 9007199254740993, \"a\": [true, null] }"
SIGIL refined AS TEXT BE REFINE JSON FROM manuscript
SAY: refined
SAY: REFINE JSON FROM " [1, 2, 3] "
SAY: REFINE JSON FROM ("[" + "1]")
SAY: REFINE JSON FROM "null"
`), "{\"a\":[true,null],\"z\":9007199254740993}\n[1,2,3]\n[1]\nnull\n")
}

func TestCanonicalJSONRefinementAdmission(t *testing.T) {
	for _, payload := range []string{"[]", "not-json"} {
		var output bytes.Buffer
		err := ExecuteCanonical(canonicalFixture("INVISIBLE SIGIL secret BE \""+payload+"\"\nSAY: REFINE JSON FROM secret"), "json.sic", &output)
		var failure *CanonicalRuntimeError
		if !errors.As(err, &failure) || failure.Code != "C1-R021" || output.Len() != 0 {
			t.Fatalf("protected JSON admission failed: %v", err)
		}
	}
	for _, input := range []string{"not-json", "[] []", ""} {
		var output bytes.Buffer
		err := ExecuteCanonical(canonicalFixture("SAY: REFINE JSON FROM \""+input+"\""), "json.sic", &output)
		var omen *CanonicalOmen
		if !errors.As(err, &omen) || omen.Name != "invalid_json" || output.Len() != 0 {
			t.Fatalf("JSON failure identity: %v", err)
		}
	}
	var output bytes.Buffer
	if err := ExecuteCanonical(canonicalFixture("SAY: REFINE JSON FROM 42"), "json.sic", &output); err == nil || output.Len() != 0 {
		t.Fatalf("non-TEXT operand admitted: %v", err)
	}
}
