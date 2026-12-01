package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExpressionOutputConfidentiality verifies that
// public output remains unchanged and that explicit
// protected information cannot escape output boundaries.
//
// Keep these tests sequential: captureRunFileOutput
// temporarily replaces process-wide os.Stdout.
func TestExpressionOutputConfidentiality(t *testing.T) {
	forms := []struct {
		name    string
		keyword string
		prefix  string
	}{
		{"Say", "SAY", "[SIC SAY] "},
		{"Scribe", "SCRIBE", "[SIC SCRIBE] "},
		{"Log", "LOG", "[SIC SCRIBE] "},
		{"FallsToRuin", "FALLS_TO_RUIN", "[SIC RUIN] "},
	}

	const private = "synthetic_probe"
	const redacted = "[REDACTED]"

	const protected = `LET INVISIBLE SIGIL secret BE "synthetic_probe".`

	cases := []struct {
		name       string
		setup      string
		expression string
		want       string
		protected  bool
	}{
		{
			name:       "PublicLiteral",
			expression: `"public_value"`,
			want:       "public_value",
		},
		{
			name:       "PublicSigil",
			setup:      `LET SIGIL value BE "public_value".`,
			expression: "value",
			want:       "public_value",
		},
		{
			name:       "PublicEmpty",
			expression: `""`,
			want:       "",
		},
		{
			name:       "PublicConcat",
			expression: `"public_" + "value"`,
			want:       "public_value",
		},
		{
			name:       "ProtectedDirect",
			setup:      protected,
			expression: "secret",
			want:       redacted,
			protected:  true,
		},
		{
			name:       "ProtectedExplicit",
			setup:      protected,
			expression: "SIGIL secret",
			want:       redacted,
			protected:  true,
		},
		{
			name:       "ProtectedDollar",
			setup:      protected,
			expression: "$secret",
			want:       redacted,
			protected:  true,
		},
		{
			name:       "ProtectedConcat",
			setup:      protected,
			expression: `"prefix:" + secret`,
			want:       redacted,
			protected:  true,
		},
		{
			name: "ProtectedDerived",
			setup: protected + "\n" +
				`LET SIGIL derived BE secret + "!".`,
			expression: "derived",
			want:       redacted,
			protected:  true,
		},
		{
			name:       "ProtectedArithmetic",
			setup:      `LET INVISIBLE SIGIL secret BE 7.`,
			expression: "secret + 3",
			want:       redacted,
			protected:  true,
		},
		{
			name:       "ProtectedHands",
			setup:      protected,
			expression: "UPPER(secret)",
			want:       redacted,
			protected:  true,
		},
		{
			name:       "ProtectedEphemeral",
			setup:      `LET EPHEMERAL INVISIBLE SIGIL secret BE "synthetic_probe".`,
			expression: "secret",
			want:       redacted,
			protected:  true,
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					src := `LANGUAGE "SIC 1.0".
SCROLL expression_confidentiality_test
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
` + tc.setup + "\n" +
						form.keyword + ": " +
						tc.expression + ".\n" +
						"ENDWORK.\n"

					path := filepath.Join(
						t.TempDir(),
						"expression_confidentiality.sic",
					)

					if err := os.WriteFile(
						path, []byte(src), 0600,
					); err != nil {
						t.Fatal(err)
					}

					got, err := captureRunFileOutput(
						t, path,
					)

					if err != nil {
						t.Fatalf(
							"unexpected execution error: %v",
							err,
						)
					}

					want := form.prefix + tc.want + "\n"

					if tc.protected &&
						strings.Contains(
							strings.ToLower(got),
							private,
						) {
						t.Error(
							"synthetic protected marker escaped output boundary",
						)
					}

					if got != want {
						t.Errorf(
							"output: got %q, want %q",
							got, want,
						)
					}
				})
			}
		})
	}
}
