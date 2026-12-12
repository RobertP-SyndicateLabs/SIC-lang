package canonical

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

func mustCheck(t *testing.T, source string) *Manuscript {
	t.Helper()

	result, err := Check(source, "semantic.sic")

	if err != nil {
		t.Fatal(err)
	}

	if result == nil {
		t.Fatal("missing validated manuscript")
	}

	return result
}

func rejectSemantic(
	t *testing.T,
	source string,
	expected DiagnosticCode,
) {
	t.Helper()

	result, err := Check(source, "invalid.sic")

	var diagnostic *Diagnostic

	if result != nil ||
		!errors.As(err, &diagnostic) {

		t.Fatalf("expected semantic rejection, received %v", err)
	}

	if diagnostic.Code != expected {
		t.Fatalf(
			"expected %s, received %s: %v",
			expected,
			diagnostic.Code,
			err,
		)
	}
}

func TestCanonicalFirstLightSemantics(t *testing.T) {
	result := mustCheck(t, firstLight)

	if len(result.Works) != 2 {
		t.Fatal("validated undertaking count changed")
	}
}

func TestCanonicalValidSemantics(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			"inferred integer",
			"SIGIL x BE 100\nx BECOMES 150\nSAY: x",
		},
		{
			"explicit integer",
			"SIGIL x AS INTEGER BE 100\nSAY: x",
		},
		{
			"text",
			"SIGIL x BE \"SIC\"\nx BECOMES \"FirstLight\"",
		},
		{
			"boolean",
			"SIGIL x AS BOOLEAN BE TRUE\nx BECOMES FALSE",
		},
		{
			"integer reasoning",
			"SIGIL x BE 10\nDISCERN x >= 5:\nSAY: x\nCEASE DISCERN",
		},
		{
			"outer mutation",
			"SIGIL x BE 10\nDISCERN TRUE:\nx BECOMES 20\nCEASE DISCERN\nSAY: x",
		},
		{
			"local branch binding",
			"DISCERN TRUE:\nSIGIL x BE 1\nSAY: x\nCEASE DISCERN",
		},
		{
			"independent branch bindings",
			"DISCERN TRUE:\nSIGIL x BE 1\nOTHERWISE:\nSIGIL x BE 2\nCEASE DISCERN",
		},
		{
			"loop scope",
			"SIGIL x BE 3\nREPEAT WHILE x > 0:\nx BECOMES x - 1\nCEASE REPEAT",
		},
		{
			"logical expression",
			"SIGIL x BE NOT FALSE AND TRUE\nSAY: x",
		},
		{
			"text concatenation",
			"SIGIL x BE \"Sacred\" + \" Index\"\nSAY: x",
		},
		{
			"text equality",
			"SIGIL x BE \"a\" EQUALS \"b\"",
		},
		{
			"exact large literal",
			"SIGIL x BE 9007199254740993",
		},
		{
			"runtime division boundary",
			"SIGIL x BE 1 / 0",
		},
		{
			"runtime omen",
			"RAISE OMEN \"failure\"",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mustCheck(t, manuscriptWith(tc.body))
		})
	}
}

func TestCanonicalSemanticRejections(t *testing.T) {
	cases := []struct {
		name string
		body string
		code DiagnosticCode
	}{
		{
			"unbound read",
			"SAY: x",
			UnboundSigil,
		},
		{
			"unbound mutation",
			"x BECOMES 10",
			UnboundSigil,
		},
		{
			"self initialization",
			"SIGIL x BE x",
			UnboundSigil,
		},
		{
			"duplicate binding",
			"SIGIL x BE 1\nSIGIL x BE 2",
			DuplicateBinding,
		},
		{
			"type-changing mutation",
			"SIGIL x BE 1\nx BECOMES \"text\"",
			TypeMismatch,
		},
		{
			"incorrect explicit type",
			"SIGIL x AS INTEGER BE \"1\"",
			TypeMismatch,
		},
		{
			"case identity",
			"SIGIL x BE 1\nSAY: X",
			UnboundSigil,
		},
		{
			"mixed addition",
			"SAY: 1 + \"2\"",
			TypeMismatch,
		},
		{
			"text subtraction",
			"SAY: \"a\" - \"b\"",
			TypeMismatch,
		},
		{
			"boolean arithmetic",
			"SAY: TRUE * 2",
			TypeMismatch,
		},
		{
			"numeric condition",
			"DISCERN 1:\nSAY: 1\nCEASE DISCERN",
			TypeMismatch,
		},
		{
			"text loop condition",
			"REPEAT WHILE \"yes\":\nSAY: 1\nCEASE REPEAT",
			TypeMismatch,
		},
		{
			"numeric NOT",
			"SAY: NOT 1",
			TypeMismatch,
		},
		{
			"numeric conjunction",
			"SAY: TRUE AND 1",
			TypeMismatch,
		},
		{
			"mixed comparison",
			"SAY: 1 EQUALS \"1\"",
			TypeMismatch,
		},
		{
			"ordered text comparison",
			"SAY: \"a\" < \"b\"",
			TypeMismatch,
		},
		{
			"unknown undertaking",
			"SUMMON WORK Missing",
			UnknownWork,
		},
		{
			"main invocation",
			"SUMMON WORK MAIN",
			InvalidEntryPoint,
		},
		{
			"main return",
			"BESTOW 1",
			InvalidReturn,
		},
		{
			"branch scope escape",
			"DISCERN TRUE:\nSIGIL x BE 1\nCEASE DISCERN\nSAY: x",
			UnboundSigil,
		},
		{
			"loop scope escape",
			"REPEAT WHILE FALSE:\nSIGIL x BE 1\nCEASE REPEAT\nSAY: x",
			UnboundSigil,
		},
		{
			"prohibited shadowing",
			"SIGIL x BE 1\nDISCERN TRUE:\nSIGIL x BE 2\nCEASE DISCERN",
			DuplicateBinding,
		},
		{
			"invalid dead passage",
			"DISCERN FALSE:\nSAY: unknown\nCEASE DISCERN",
			UnboundSigil,
		},
		{
			"invalid short-circuit operand",
			"SAY: FALSE AND missing",
			UnboundSigil,
		},
		{
			"invalid after termination",
			"RAISE OMEN \"stop\"\nSAY: unknown",
			UnboundSigil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rejectSemantic(
				t,
				manuscriptWith(tc.body),
				tc.code,
			)
		})
	}
}

func TestCanonicalInvocationSemantics(t *testing.T) {
	prefix := parserHeader + `
WORK Compute WITH SIGIL input AS INTEGER MUST YIELD INTEGER:
    BESTOW input * 2
CEASE WORK.
WORK Empty MUST YIELD TEXT:
    BESTOW ""
CEASE WORK.
WORK Procedure:
    SAY: "complete"
CEASE WORK.
`

	cases := []struct {
		name string
		body string
		code DiagnosticCode
	}{
		{
			"valid capture",
			"SUMMON WORK Compute WITH 21 TO YIELD SIGIL x\nSAY: x",
			"",
		},
		{
			"empty text return",
			"SUMMON WORK Empty TO YIELD SIGIL x\nSIGIL y AS TEXT BE x",
			"",
		},
		{
			"discard result",
			"SUMMON WORK Compute WITH 21",
			"",
		},
		{
			"parameterless procedure",
			"SUMMON WORK Procedure",
			"",
		},
		{
			"missing argument",
			"SUMMON WORK Compute",
			InvalidArity,
		},
		{
			"extra argument",
			"SUMMON WORK Compute WITH 1, 2",
			InvalidArity,
		},
		{
			"incorrect argument type",
			"SUMMON WORK Compute WITH \"21\"",
			TypeMismatch,
		},
		{
			"unbound argument",
			"SUMMON WORK Compute WITH SIGIL x",
			UnboundSigil,
		},
		{
			"duplicate capture",
			"SIGIL x BE 1\nSUMMON WORK Compute WITH 21 TO YIELD SIGIL x",
			DuplicateBinding,
		},
		{
			"capture without return",
			"SUMMON WORK Procedure TO YIELD SIGIL x",
			InvalidCapture,
		},
		{
			"capture type preservation",
			"SUMMON WORK Compute WITH 21 TO YIELD SIGIL x\nx BECOMES TRUE",
			TypeMismatch,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := prefix +
				"WORK MAIN:\n" +
				tc.body +
				"\nCEASE WORK.\n"

			if tc.code == "" {
				mustCheck(t, source)
			} else {
				rejectSemantic(t, source, tc.code)
			}
		})
	}
}

func TestCanonicalReturnObligations(t *testing.T) {
	cases := []struct {
		name string
		body string
		code DiagnosticCode
	}{
		{
			"direct return",
			"BESTOW 10",
			"",
		},
		{
			"complete conditional",
			"DISCERN TRUE:\nBESTOW 1\nOTHERWISE:\nBESTOW 2\nCEASE DISCERN",
			"",
		},
		{
			"return or failure",
			"DISCERN TRUE:\nBESTOW 1\nOTHERWISE:\nRAISE OMEN \"failed\"\nCEASE DISCERN",
			"",
		},
		{
			"failure only",
			"RAISE OMEN \"failed\"",
			"",
		},
		{
			"missing return",
			"SAY: 10",
			MissingReturn,
		},
		{
			"wrong return type",
			"BESTOW \"10\"",
			TypeMismatch,
		},
		{
			"partial conditional",
			"DISCERN TRUE:\nBESTOW 1\nCEASE DISCERN",
			MissingReturn,
		},
		{
			"loop not guaranteed",
			"REPEAT WHILE TRUE:\nBESTOW 1\nCEASE REPEAT",
			MissingReturn,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := parserHeader +
				"WORK Compute MUST YIELD INTEGER:\n" +
				tc.body +
				"\nCEASE WORK.\n" +
				"WORK MAIN:\nCEASE WORK.\n"

			if tc.code == "" {
				mustCheck(t, source)
			} else {
				rejectSemantic(t, source, tc.code)
			}
		})
	}
}

func TestCanonicalEntryAndSignatureRejections(t *testing.T) {
	cases := []struct {
		name   string
		source string
		code   DiagnosticCode
	}{
		{
			"missing main",
			"WORK Other:\nCEASE WORK.",
			InvalidEntryPoint,
		},
		{
			"lowercase main",
			"WORK main:\nCEASE WORK.",
			InvalidEntryPoint,
		},
		{
			"duplicate main",
			"WORK MAIN:\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.",
			DuplicateWork,
		},
		{
			"main parameters",
			"WORK MAIN WITH SIGIL x AS INTEGER:\nCEASE WORK.",
			InvalidEntryPoint,
		},
		{
			"main return obligation",
			"WORK MAIN MUST YIELD INTEGER:\nBESTOW 1\nCEASE WORK.",
			InvalidEntryPoint,
		},
		{
			"duplicate parameter",
			"WORK Other WITH SIGIL x AS INTEGER, SIGIL x AS INTEGER:\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.",
			DuplicateBinding,
		},
		{
			"parameter redeclaration",
			"WORK Other WITH SIGIL x AS INTEGER:\nSIGIL x BE 1\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.",
			DuplicateBinding,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rejectSemantic(
				t,
				parserHeader+tc.source,
				tc.code,
			)
		})
	}
}

func TestCanonicalIntegerMagnitudeBoundary(t *testing.T) {
	limit := new(big.Int).Lsh(big.NewInt(1), 65536)
	maximum := new(big.Int).Sub(limit, big.NewInt(1))

	mustCheck(
		t,
		manuscriptWith("SIGIL x BE "+maximum.String()),
	)

	rejectSemantic(
		t,
		manuscriptWith("SIGIL x BE "+limit.String()),
		SemanticLimit,
	)

	rejectSemantic(
		t,
		manuscriptWith("SIGIL x BE "+strings.Repeat("9", 20000)),
		SemanticLimit,
	)

	mustCheck(
		t,
		manuscriptWith(
			"SIGIL x BE "+strings.Repeat("0", 20000)+"1",
		),
	)
}

func TestCanonicalFlatExpressionDepthGuard(t *testing.T) {
	source := manuscriptWith(
		"SAY: 1" + strings.Repeat(" + 1", 300),
	)

	// This is valid structure but exceeds the
	// experimental semantic tree-depth ceiling.
	mustParse(t, source)

	rejectSemantic(t, source, SemanticLimit)
}

func TestCanonicalSemanticStructuralBoundary(t *testing.T) {
	rejectSemantic(
		t,
		manuscriptWith("LET SIGIL x BE 1"),
		UnexpectedToken,
	)

	rejectSemantic(
		t,
		manuscriptWith("SAY: @"),
		IllegalCharacter,
	)
}

func FuzzCanonicalSemanticCheck(f *testing.F) {
	f.Add(firstLight)
	f.Add(manuscriptWith("SAY: 1"))
	f.Add(manuscriptWith("SAY: missing"))
	f.Add("")
	f.Add("\xff")

	f.Fuzz(func(t *testing.T, source string) {
		result, err := Check(source, "fuzz.sic")

		if err == nil && result == nil {
			t.Fatal("missing manuscript on success")
		}

		if err != nil {
			if result != nil {
				t.Fatal("partial manuscript on rejection")
			}

			var diagnostic *Diagnostic

			if !errors.As(err, &diagnostic) {
				t.Fatalf("unexpected error: %v", err)
			}
		}
	})
}

func BenchmarkCanonicalFirstLightCheck(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(firstLight)))

	for i := 0; i < b.N; i++ {
		if _, err := Check(
			firstLight,
			"FirstLight.sic",
		); err != nil {
			b.Fatal(err)
		}
	}
}
