package compiler

import (
	"bytes"
	"errors"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const broadWorkFixture = `
WORK Assess DRAWING UPON VISIBLE SIGILS
    MUST KNOW SIGIL capacity AS INTEGER TO ALTER
    MUST YIELD INTEGER:
    capacity BECOMES capacity - 20
    BESTOW capacity
CEASE WORK.
`

func TestBroadManuscriptExecution(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"direct", "SIGIL capacity BE 120\nSUMMON WORK Assess DRAWING UPON VISIBLE SIGILS TO YIELD SIGIL reserve\nSAY: reserve\nSAY: capacity", "100\n120\n"},
		{"weave", "SIGIL capacity BE 120\nWEAVE:\nSUMMON WORK Assess DRAWING UPON VISIBLE SIGILS TO YIELD SIGIL reserve\nCEASE WEAVE\nSAY: reserve\nSAY: capacity", "100\n120\n"},
		{"choir", "SIGIL capacity BE 120\nCHOIR:\nSUMMON WORK Assess DRAWING UPON VISIBLE SIGILS TO YIELD SIGIL first\nSUMMON WORK Assess DRAWING UPON VISIBLE SIGILS TO YIELD SIGIL second\nCEASE CHOIR\nSAY: first\nSAY: second\nSAY: capacity", "100\n100\n120\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			canonicalExecuteFixture(t, canonicalTestHeader+broadWorkFixture+"WORK MAIN:\n"+tc.body+"\nCEASE WORK.\n", tc.want)
		})
	}
}

func TestBroadManuscriptStaticRejection(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		code canonical.DiagnosticCode
	}{
		{"missing", "SUMMON WORK Assess DRAWING UPON VISIBLE SIGILS", canonical.UnboundSigil},
		{"type", "SIGIL capacity BE \"120\"\nSUMMON WORK Assess DRAWING UPON VISIBLE SIGILS", canonical.TypeMismatch},
		{"mode", "SIGIL capacity BE 120\nSUMMON WORK Assess", canonical.InvalidArity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			err := ExecuteCanonical(canonicalTestHeader+broadWorkFixture+"WORK MAIN:\n"+tc.body+"\nCEASE WORK.\n", "broad-static.sic", &output)
			var diagnostic *canonical.Diagnostic
			if !errors.As(err, &diagnostic) || diagnostic.Code != tc.code || output.Len() != 0 {
				t.Fatalf("unexpected admission: %v %q", err, output.String())
			}
		})
	}
}

func TestBroadManuscriptProtectedRejection(t *testing.T) {
	var output bytes.Buffer
	source := canonicalTestHeader + broadWorkFixture + `
WORK MAIN:
    INVISIBLE SIGIL capacity BE 120
    SUMMON WORK Assess DRAWING UPON VISIBLE SIGILS TO YIELD SIGIL reserve
    SAY: reserve
CEASE WORK.
`
	err := ExecuteCanonical(source, "broad-protected.sic", &output)
	var failure *CanonicalRuntimeError
	if !errors.As(err, &failure) || failure.Code != "C1-R005" || output.Len() != 0 {
		t.Fatalf("protected dependency admitted: %v %q", err, output.String())
	}
}

func TestBroadManuscriptReadOnlyForwarding(t *testing.T) {
	source := canonicalTestHeader + broadWorkFixture + `
WORK Outer DRAWING UPON SIGIL capacity AS INTEGER:
    SUMMON WORK Assess DRAWING UPON VISIBLE SIGILS TO YIELD SIGIL reserve
    SAY: reserve
CEASE WORK.
WORK MAIN:
    SIGIL capacity BE 120
    SUMMON WORK Outer DRAWING UPON SIGIL capacity
CEASE WORK.
`
	var output bytes.Buffer
	err := ExecuteCanonical(source, "broad-readonly.sic", &output)
	var diagnostic *canonical.Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Code != canonical.InvalidSemanticNode || output.Len() != 0 {
		t.Fatalf("read-only context weakened: %v %q", err, output.String())
	}
}

func TestBroadAlterationContract(t *testing.T) {
	const reader = "WORK Inspect DRAWING UPON VISIBLE SIGILS MUST KNOW SIGIL capacity AS INTEGER MUST YIELD INTEGER:\nBESTOW capacity\nCEASE WORK.\n"
	const main = "WORK MAIN:\nSIGIL capacity BE 120\nSUMMON WORK Inspect DRAWING UPON VISIBLE SIGILS TO YIELD SIGIL result\nSAY: result\nSAY: capacity\nCEASE WORK.\n"
	canonicalExecuteFixture(t, canonicalTestHeader+reader+main, "120\n120\n")

	for _, body := range []string{
		"SAY: \"before\"\ncapacity BECOMES capacity - 1\nBESTOW capacity",
	} {
		source := canonicalTestHeader + "WORK Inspect DRAWING UPON VISIBLE SIGILS MUST KNOW SIGIL capacity AS INTEGER MUST YIELD INTEGER:\n" + body + "\nCEASE WORK.\n" + main
		var output bytes.Buffer
		err := ExecuteCanonical(source, "broad-alteration.sic", &output)
		var diagnostic *canonical.Diagnostic
		if !errors.As(err, &diagnostic) || diagnostic.Code != canonical.InvalidSemanticNode || output.Len() != 0 {
			t.Fatalf("undeclared alteration admitted: %v %q", err, output.String())
		}
	}
}
