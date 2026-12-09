package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManuscriptAdmissionSelection(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   manuscriptGrammar
	}{
		{
			"legacy",
			"LANGUAGE \"SIC 1.0\".\nSCROLL legacy\nWORK MAIN:",
			grammarLegacy,
		},
		{
			"canonical",
			"LANGUAGE \"SIC 1.0\".\nGRAMMAR CANONICAL.\n",
			grammarCanonical,
		},
		{
			"lowercase",
			"language \"SIC 1.0\".\ngrammar canonical.\n",
			grammarCanonical,
		},
		{
			"CRLF",
			"LANGUAGE \"SIC 1.0\".\r\nGRAMMAR CANONICAL.\r\n",
			grammarCanonical,
		},
		{
			"leading comments",
			"// comment\n\nGRAMMAR CANONICAL.\n",
			grammarCanonical,
		},
		{
			"horizontal whitespace",
			"\tGRAMMAR\tCANONICAL .\n",
			grammarCanonical,
		},
		{
			"comment decoy",
			"// GRAMMAR CANONICAL.\nWORK MAIN:",
			grammarLegacy,
		},
		{
			"quoted decoy",
			"PROFILE \"GRAMMAR CANONICAL.\".\nWORK MAIN:",
			grammarLegacy,
		},
		{
			"legacy scroll name",
			"SCROLL grammar\nWORK MAIN:",
			grammarLegacy,
		},
		{
			"body reference",
			"WORK MAIN:\nGRAMMAR CANONICAL.\n",
			grammarLegacy,
		},
		{
			"canonical missing period",
			"GRAMMAR CANONICAL\n",
			grammarCanonical,
		},
		{
			"canonical invalid body",
			"GRAMMAR CANONICAL.\nWORK MAIN:\n@",
			grammarCanonical,
		},
		{
			"canonical misplaced header",
			"SCROLL example.\nGRAMMAR CANONICAL.\n",
			grammarCanonical,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := selectManuscriptGrammar(
				tc.source, "admission.sic",
			)

			if err != nil || got != tc.want {
				t.Fatalf(
					"selection = %v, %v; want %v",
					got, err, tc.want,
				)
			}
		})
	}
}

func TestManuscriptAdmissionInvalidDeclarations(t *testing.T) {
	for _, source := range []string{
		"GRAMMAR UNKNOWN.\n",
		"GRAMMAR LEGACY.\n",
		"GRAMMAR .\n",
		"GRAMMAR \"CANONICAL\".\n",
		"GRAMMAR\n",
	} {
		t.Run(source, func(t *testing.T) {
			if _, err := selectManuscriptGrammar(
				source, "invalid.sic",
			); err == nil {
				t.Fatal("invalid declaration admitted")
			}
		})
	}
}

func TestManuscriptAdmissionCanonicalExecution(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"FirstLight", "The core is stable.\n35\n"},
		{"Convergence", "35\nSTABLE\n"},
		{"Harmony", "120\n85\n42\n35\nSTABLE\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(
				"..", "conformance", "canonical",
				"valid", tc.name+".sic",
			)

			out, err := captureRunFileOutput(t, path)

			if err != nil {
				t.Fatalf("execution failed: %v", err)
			}

			if out != tc.want {
				t.Fatalf(
					"output = %q; want %q",
					out, tc.want,
				)
			}
		})
	}
}

func TestManuscriptAdmissionCanonicalFailure(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Admission.
MODE CHANT.
PROFILE CIVIL.

WORK MAIN:
    SAY: "unexpected effect"
    SIGIL value BE missing
CEASE WORK.
`

	path := filepath.Join(t.TempDir(), "invalid.sic")

	if err := os.WriteFile(
		path, []byte(source), 0600,
	); err != nil {
		t.Fatal(err)
	}

	out, err := captureRunFileOutput(t, path)

	if err == nil ||
		!strings.Contains(err.Error(), "C1-S004") {
		t.Fatalf("expected canonical diagnostic: %v", err)
	}

	if out != "" {
		t.Fatalf("invalid manuscript produced effects: %q", out)
	}
}

func TestManuscriptAdmissionLateDeclarations(t *testing.T) {
	const mainWork = `
WORK MAIN WITH SIGIL UNUSED AS TEXT:
    SAY: "LEGACY_OK".
ENDWORK.
`

	const otherWork = `
WORK Auxiliary WITH SIGIL UNUSED AS TEXT:
    SAY: "AUXILIARY".
ENDWORK.
`

	cases := []struct {
		name   string
		source string
	}{
		{
			"late canonical",
			mainWork + "\nGRAMMAR CANONICAL.\n",
		},
		{
			"late unsupported",
			mainWork + "\nGRAMMAR UNKNOWN.\n",
		},
		{
			"between works",
			otherWork + "\nGRAMMAR CANONICAL.\n" + mainWork,
		},
		{
			"between works unsupported",
			otherWork + "\nGRAMMAR UNKNOWN.\n" + mainWork,
		},
		{
			"lowercase late declaration",
			mainWork + "\ngrammar canonical.\n",
		},
		{
			"late incomplete declaration",
			mainWork + "\nGRAMMAR\n",
		},
		{
			"late quoted declaration",
			mainWork + "\nGRAMMAR \"CANONICAL\".\n",
		},
		{
			"same line after closure",
			strings.TrimSpace(mainWork) + " GRAMMAR CANONICAL.\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parser := NewParser(NewLexer(
				tc.source, "late.sic",
			))
			parser.ParseProgram()

			diagnostics := strings.Join(parser.Errors(), "\n")

			if !strings.Contains(
				diagnostics,
				"grammar declaration is not permitted in legacy execution",
			) {
				t.Fatalf(
					"expected structural grammar rejection: %q",
					diagnostics,
				)
			}

			path := filepath.Join(
				t.TempDir(), "late.sic",
			)

			if err := os.WriteFile(
				path, []byte(tc.source), 0600,
			); err != nil {
				t.Fatal(err)
			}

			out, err := captureRunFileOutput(t, path)

			if err == nil {
				t.Fatal("invalid manuscript executed")
			}

			if out != "" {
				t.Fatalf(
					"invalid manuscript produced output: %q",
					out,
				)
			}
		})
	}
}

func TestManuscriptAdmissionLegacyIdentifiers(t *testing.T) {
	source := `
LANGUAGE "SIC 1.0".
SCROLL grammar
MODE CHANT.
PROFILE "GRAMMAR CANONICAL.".

WORK grammar WITH SIGIL grammar AS TEXT:
    SAY: "GRAMMAR CANONICAL.".
ENDWORK.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    SAY: "LEGACY_OK".
ENDWORK.

// GRAMMAR CANONICAL.
`

	parser := NewParser(NewLexer(
		source, "identifiers.sic",
	))

	program := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatalf("parser errors: %v", parser.Errors())
	}

	if program.Scroll != "grammar" {
		t.Fatalf("scroll changed: %q", program.Scroll)
	}

	if len(program.Works) != 2 {
		t.Fatalf(
			"expected two works, got %d",
			len(program.Works),
		)
	}

	work := program.Works[0]

	if work.Name != "grammar" {
		t.Fatalf("work name changed: %q", work.Name)
	}

	if len(work.SigilParams) != 1 ||
		work.SigilParams[0] != "grammar" {
		t.Fatalf(
			"parameter identity changed: %v",
			work.SigilParams,
		)
	}

	path := filepath.Join(
		t.TempDir(), "identifiers.sic",
	)

	if err := os.WriteFile(
		path, []byte(source), 0600,
	); err != nil {
		t.Fatal(err)
	}

	out, err := captureRunFileOutput(t, path)

	if err != nil {
		t.Fatal(err)
	}

	if out != "[SIC SAY] LEGACY_OK\n" {
		t.Fatalf("legacy output changed: %q", out)
	}
}

func TestManuscriptAdmissionLegacyIdentifierLexing(t *testing.T) {
	for _, spelling := range []string{
		"grammar", "GRAMMAR", "canonical", "CANONICAL",
	} {
		token := NewLexer(
			spelling+" ", "identifier.sic",
		).NextToken()

		if token.Type != TOK_IDENT ||
			token.Lexeme != spelling {
			t.Fatalf(
				"legacy identifier changed: %v",
				token,
			)
		}
	}
}
