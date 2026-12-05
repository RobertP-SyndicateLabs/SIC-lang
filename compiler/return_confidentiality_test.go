package compiler

import (
	"fmt"
	"strings"
	"testing"
)

func TestReturnConfidentiality(t *testing.T) {
	forms := []struct {
		name   string
		prefix string
	}{
		{"SendBack", "SEND BACK "},
		{"Thus", "THUS WE ANSWER WITH "},
	}

	const private = "confidentiality_private_probe"
	const redacted = "[REDACTED]"

	cases := []struct {
		name       string
		setup      string
		expression string
		nested     bool
		want       string
	}{
		{
			name:       "DirectInvisible",
			setup:      `INVISIBLE SIGIL SECRET BE "` + private + `".`,
			expression: "SECRET",
			want:       redacted,
		},
		{
			name:       "ExplicitSigil",
			setup:      `INVISIBLE SIGIL SECRET BE "` + private + `".`,
			expression: "SIGIL SECRET",
			want:       redacted,
		},
		{
			name:       "DollarReference",
			setup:      `INVISIBLE SIGIL SECRET BE "` + private + `".`,
			expression: "$SECRET",
			want:       redacted,
		},
		{
			name: "DerivedBinding",
			setup: `
INVISIBLE SIGIL SECRET BE "` + private + `".
LET SIGIL DERIVED BE SECRET.
`,
			expression: "DERIVED",
			want:       redacted,
		},
		{
			name:       "Concatenation",
			setup:      `INVISIBLE SIGIL SECRET BE "` + private + `".`,
			expression: `"prefix_" + SECRET + "_suffix"`,
			want:       redacted,
		},
		{
			name:       "HandsTransformation",
			setup:      `INVISIBLE SIGIL SECRET BE "` + private + `".`,
			expression: "UPPER(SECRET)",
			want:       redacted,
		},
		{
			name: "EphemeralInvisible",
			setup: `
LET EPHEMERAL INVISIBLE SIGIL TEMP BE "` + private + `".
`,
			expression: "TEMP",
			want:       redacted,
		},
		{
			name:       "NestedInvisible",
			setup:      `INVISIBLE SIGIL SECRET BE "` + private + `".`,
			expression: "SECRET",
			nested:     true,
			want:       redacted,
		},
		{
			name:       "PublicLiteral",
			expression: `"public_probe"`,
			want:       "public_probe",
		},
		{
			name:       "PublicBinding",
			setup:      `LET SIGIL PUBLIC_VALUE BE "public_probe".`,
			expression: "PUBLIC_VALUE",
			want:       "public_probe",
		},
		{
			name:       "ExplicitEmpty",
			expression: `""`,
			want:       "",
		},
		{
			name:       "ExplicitSigilExpression",
			setup:      `LET SIGIL PUBLIC_VALUE BE "public_probe".`,
			expression: `SIGIL PUBLIC_VALUE + "_suffix"`,
			want:       "public_probe_suffix",
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					body := tc.setup + "\n"
					statement := form.prefix + tc.expression + "."

					if tc.nested {
						body += "IF 1 == 1:\n"
						body += statement + "\n"
						body += "END.\n"
					} else {
						body += statement + "\n"
					}

					body += `RAISE OMEN "unreachable_return".`

					sigils := fixtureNewSigilTable()

					got, err := runEphemeralLifetimeSource(
						t, body, sigils,
					)

					if err != nil {
						t.Fatalf("unexpected execution error: %v", err)
					}

					if strings.Contains(got, private) ||
						strings.Contains(got, strings.ToUpper(private)) {
						t.Error("protected information escaped return boundary")
					}

					if got != tc.want {
						t.Errorf("return: got %q, want %q", got, tc.want)
					}

					if tc.name == "EphemeralInvisible" {
						assertEphemeralRemoved(t, sigils, "TEMP")
					}
				})
			}

			t.Run("MissingExplicitSigil", func(t *testing.T) {
				body := form.prefix + "SIGIL MISSING_PROBE."

				got, err := runEphemeralLifetimeSource(
					t, body, fixtureNewSigilTable(),
				)

				if err == nil {
					t.Fatalf(
						"missing SIGIL fabricated successful return %q",
						got,
					)
				}

				if !strings.Contains(err.Error(), "MISSING_PROBE") {
					t.Fatalf("unexpected missing SIGIL error: %v", err)
				}
			})

			t.Run("MissingSigilWithinOmen", func(t *testing.T) {
				body := fmt.Sprintf(`
OMEN "missing":
    %sSIGIL MISSING_PROBE.
FALLS_TO_RUIN:
    LET SIGIL RECOVERED BE "yes".
ENDOMEN.
%s"recovered_probe".
`, form.prefix, form.prefix)

				sigils := fixtureNewSigilTable()

				got, err := runEphemeralLifetimeSource(
					t, body, sigils,
				)

				if err != nil {
					t.Fatalf("unexpected execution error: %v", err)
				}

				if got != "recovered_probe" {
					t.Errorf(
						"return: got %q, want recovered_probe",
						got,
					)
				}

				assertLifetimeValue(t, sigils, "RECOVERED", "yes")
			})

			t.Run("NumericTextCharacterization", func(t *testing.T) {
				body := `
LET SIGIL NUMERIC_TEXT BE "00123".
` + form.prefix + "SIGIL NUMERIC_TEXT."

				got, err := runEphemeralLifetimeSource(
					t, body, fixtureNewSigilTable(),
				)

				if err != nil {
					t.Fatalf("unexpected execution error: %v", err)
				}

				// Characterize current behavior only.
				// Type coercion policy is deferred to Phase 7D.
				want := "00123"
				if form.name == "Thus" {
					want = "123"
				}

				if got != want {
					t.Errorf(
						"numeric text: got %q, want %q",
						got, want,
					)
				}
			})
		})
	}
}
