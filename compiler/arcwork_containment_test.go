package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func arcworkContainmentSource(body, extra string) string {
	return "LANGUAGE \"SIC 1.0\".\n" +
		"SCROLL arcwork_containment\n" +
		"MODE CHANT.\n\n" +
		extra +
		"WORK MAIN WITH SIGIL UNUSED AS TEXT:\n" +
		body + "\nENDWORK.\n"
}

func arcworkContainmentFile(t *testing.T, body, extra string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "probe.sic")

	if err := os.WriteFile(
		path,
		[]byte(arcworkContainmentSource(body, extra)),
		0600,
	); err != nil {
		t.Fatalf("write SIC source: %v", err)
	}

	return path
}

func TestArcworkContainment(t *testing.T) {
	operations := []struct {
		name string
		verb string
		want string
	}{
		{"Raise", "RAISE", "17"},
		{"Lower", "LOWER", "3"},
	}

	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			cases := []struct {
				name      string
				setup     string
				operand   string
				want      string
				wantError bool
			}{
				{
					"PublicLiteral",
					"LET SIGIL value BE 10.",
					"7",
					op.want,
					false,
				},
				{
					"PublicExplicit",
					"LET SIGIL value BE 10.\n" +
						"LET SIGIL amount BE 7.",
					"SIGIL amount",
					op.want,
					false,
				},
				{
					"PublicBare",
					"LET SIGIL value BE 10.\n" +
						"LET SIGIL amount BE 7.",
					"amount",
					op.want,
					false,
				},
				{
					"ProtectedExplicit",
					"LET SIGIL value BE 10.\n" +
						"LET INVISIBLE SIGIL amount BE 7.",
					"SIGIL amount",
					"[REDACTED]",
					false,
				},
				{
					"ProtectedBare",
					"LET SIGIL value BE 10.\n" +
						"LET INVISIBLE SIGIL amount BE 7.",
					"amount",
					"[REDACTED]",
					false,
				},
				{
					"ProtectedDestination",
					"LET INVISIBLE SIGIL value BE 10.",
					"7",
					"[REDACTED]",
					false,
				},
				{
					"BothProtected",
					"LET INVISIBLE SIGIL value BE 10.\n" +
						"LET INVISIBLE SIGIL amount BE 7.",
					"SIGIL amount",
					"[REDACTED]",
					false,
				},
				{
					"ProtectedOperandDiagnostic",
					"LET SIGIL value BE 10.\n" +
						"LET INVISIBLE SIGIL amount BE \"synthetic_probe\".",
					"SIGIL amount",
					"",
					true,
				},
				{
					"ProtectedDestinationDiagnostic",
					"LET INVISIBLE SIGIL value BE \"synthetic_probe\".",
					"7",
					"",
					true,
				},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					body := tc.setup + "\n" +
						"ARCWORK:\n" +
						op.verb + " SIGIL value BY " +
						tc.operand + ".\n" +
						"ENDARCWORK.\n" +
						"SAY: value."

					path := arcworkContainmentFile(t, body, "")
					out, err := captureRunFileOutput(t, path)

					diagnostic := ""
					if err != nil {
						diagnostic = err.Error()
					}

					if strings.Contains(
						strings.ToLower(out+diagnostic),
						"synthetic_probe",
					) {
						t.Fatal("protected marker disclosed")
					}

					if tc.wantError {
						if err == nil {
							t.Fatal("expected ARCWORK error")
						}
						if out != "" {
							t.Fatalf(
								"unexpected output before error: %q",
								out,
							)
						}
						return
					}

					if err != nil {
						t.Fatalf("unexpected execution error: %v", err)
					}

					want := "[SIC SAY] " + tc.want + "\n"
					if out != want {
						t.Fatalf(
							"expected %q, got %q",
							want, out,
						)
					}
				})
			}
		})
	}
}

func TestArcworkContainmentSummon(t *testing.T) {
	cases := []struct {
		name      string
		target    string
		wantError bool
	}{
		{"ExistingWork", "PROBE", false},
		{"MissingWork", "ABSENT", true},
	}

	extra := "WORK PROBE WITH SIGIL UNUSED AS TEXT:\n" +
		"SEND BACK 3.\nENDWORK.\n"

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := "LET SIGIL value BE 10.\n" +
				"ARCWORK:\n" +
				"RAISE SIGIL value BY SUMMON WORK " +
				tc.target + " WITH SIGIL UNUSED.\n" +
				"ENDARCWORK.\n" +
				"IF value != 13:\n" +
				"RAISE OMEN unexpected_arcwork_result.\n" +
				"END."

			path := arcworkContainmentFile(t, body, extra)

			defer func() {
				if recovered := recover(); recovered != nil {
					t.Errorf("host runtime panic: %v", recovered)
				}
			}()

			err := RunFile(path)

			if tc.wantError {
				if err == nil {
					t.Fatal("expected missing WORK error")
				}
				if !strings.Contains(err.Error(), "not found") {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected execution error: %v", err)
			}
		})
	}
}
