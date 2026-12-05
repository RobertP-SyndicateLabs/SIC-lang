package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReturnInvocationConfidentiality(t *testing.T) {
	forms := []struct {
		name    string
		keyword string
	}{
		{"SendBack", "SEND BACK "},
		{"Thus", "THUS WE ANSWER WITH "},
	}

	const private = "invocation_private_probe"
	const redacted = "[REDACTED]"

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			cases := []struct {
				name             string
				setup            string
				argument         string
				childBody        string
				parentExpression string
				want             string
			}{
				{
					name:      "PublicArgument",
					argument:  `"public_probe"`,
					childBody: form.keyword + "ARG.",
					want:      "public_probe",
				},
				{
					name:      "InvisibleArgument",
					argument:  "SECRET",
					childBody: form.keyword + "ARG.",
					want:      redacted,
				},
				{
					name:      "DerivedInvisibleArgument",
					setup:     "LET SIGIL DERIVED BE SECRET.",
					argument:  "DERIVED",
					childBody: form.keyword + "ARG.",
					want:      redacted,
				},
				{
					name:     "ChildLocalInvisible",
					argument: `"unused"`,
					childBody: `
INVISIBLE SIGIL LOCAL_SECRET BE "` + private + `".
` + form.keyword + "LOCAL_SECRET.",
					want: redacted,
				},
				{
					name:     "ChildEphemeralInvisible",
					argument: `"unused"`,
					childBody: `
LET EPHEMERAL INVISIBLE SIGIL TEMP BE "` + private + `".
` + form.keyword + "TEMP.",
					want: redacted,
				},
				{
					name:      "VisibleInheritance",
					argument:  `"unused"`,
					childBody: form.keyword + "PUBLIC_VALUE.",
					want:      "public_probe",
				},
				{
					name:      "TransformedArgument",
					argument:  "SECRET",
					childBody: form.keyword + "UPPER(ARG).",
					want:      redacted,
				},
				{
					name:     "DerivedChildBinding",
					argument: "SECRET",
					childBody: `
LET SIGIL DERIVED BE ARG.
` + form.keyword + "DERIVED.",
					want: redacted,
				},
				{
					name:     "ChildConcatenation",
					argument: "SECRET",
					childBody: form.keyword +
						`"prefix_" + ARG + "_suffix".`,
					want: redacted,
				},
				{
					name:             "ParentComposition",
					argument:         "SECRET",
					childBody:        form.keyword + "ARG.",
					parentExpression: `"prefix_" + RESULT`,
					want:             "prefix_" + redacted,
				},
				{
					name:     "ParentStatePreservation",
					argument: "SECRET",
					childBody: `
LET SIGIL ARG BE "replacement".
` + form.keyword + "ARG.",
					want: redacted,
				},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					sigils := fixtureNewSigilTable()

					parentExpression := tc.parentExpression
					if parentExpression == "" {
						parentExpression = "RESULT"
					}

					mainBody := `
INVISIBLE SIGIL SECRET BE "` + private + `".
LET SIGIL PUBLIC_VALUE BE "public_probe".
` + tc.setup + `
LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL ` +
						tc.argument + `.
LET SIGIL CONTINUED BE "yes".
` + form.keyword + parentExpression + "."

					works := `
WORK CHILD WITH SIGIL ARG AS TEXT:
` + tc.childBody + `
RAISE OMEN "unreachable_child".
ENDWORK.
`

					got, err := runReturnInvocationSource(
						t, mainBody, works, sigils,
					)

					if err != nil {
						t.Fatalf("execution failed: %v", err)
					}

					if strings.Contains(got, private) ||
						strings.Contains(
							got, strings.ToUpper(private),
						) {
						t.Error("protected return escaped")
					}

					if got != tc.want {
						t.Errorf(
							"return: got %q, want %q",
							got, tc.want,
						)
					}

					wantResult := tc.want
					if tc.name == "ParentComposition" {
						wantResult = redacted
					}

					assertLifetimeValue(
						t, sigils, "RESULT", wantResult,
					)

					assertLifetimeValue(
						t, sigils, "SECRET", private,
					)

					assertLifetimeValue(
						t, sigils, "PUBLIC_VALUE", "public_probe",
					)

					assertLifetimeValue(
						t, sigils, "CONTINUED", "yes",
					)

					if !isInvisibleSigil(sigils, "SECRET") {
						t.Error("parent visibility changed")
					}

					for _, name := range []string{
						"ARG", "LOCAL_SECRET", "TEMP",
					} {
						assertEphemeralRemoved(t, sigils, name)
					}
				})
			}

			t.Run("DefaultInvisibleInheritance", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				mainBody := `
INVISIBLE SIGIL SECRET BE "` + private + `".
LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL "unused".
` + form.keyword + "RESULT."

				works := `
WORK CHILD WITH SIGIL ARG AS TEXT:
` + form.keyword + "SECRET." + `
ENDWORK.
`

				got, err := runReturnInvocationSource(
					t, mainBody, works, sigils,
				)

				if err == nil {
					t.Fatal("invisible binding inherited by default")
				}

				if !strings.Contains(err.Error(), "SECRET") {
					t.Errorf("unexpected failure: %v", err)
				}

				if got != "" {
					t.Error("failed invocation produced a return")
				}

				if _, exists := fixtureLookupSigilEntry(sigils, "RESULT"); exists {
					t.Error("failed initializer committed")
				}

				assertLifetimeValue(
					t, sigils, "SECRET", private,
				)

				if !isInvisibleSigil(sigils, "SECRET") {
					t.Error("parent visibility changed")
				}
			})

			t.Run("NestedInvocation", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				mainBody := `
INVISIBLE SIGIL SECRET BE "` + private + `".
LET SIGIL RESULT BE SUMMON WORK MIDDLE WITH SIGIL SECRET.
` + form.keyword + "RESULT."

				works := `
WORK MIDDLE WITH SIGIL ARG AS TEXT:
    LET SIGIL INNER_RESULT BE SUMMON WORK CHILD WITH SIGIL ARG.
    ` + form.keyword + `INNER_RESULT.
ENDWORK.

WORK CHILD WITH SIGIL ARG AS TEXT:
    ` + form.keyword + `UPPER(ARG).
ENDWORK.
`

				got, err := runReturnInvocationSource(
					t, mainBody, works, sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if got != redacted {
					t.Errorf(
						"nested return: got %q, want %q",
						got, redacted,
					)
				}

				assertLifetimeValue(
					t, sigils, "RESULT", redacted,
				)

				assertLifetimeValue(
					t, sigils, "SECRET", private,
				)

				if !isInvisibleSigil(sigils, "SECRET") {
					t.Error("parent visibility changed")
				}

				assertEphemeralRemoved(t, sigils, "ARG")
				assertEphemeralRemoved(t, sigils, "INNER_RESULT")
			})
		})
	}
}

func TestReturnInvocationConfidentialityOutput(t *testing.T) {
	forms := []struct {
		name    string
		keyword string
	}{
		{"SendBack", "SEND BACK "},
		{"Thus", "THUS WE ANSWER WITH "},
	}

	const private = "invocation_output_private_probe"

	contexts := []struct {
		name    string
		body    string
		workers int
		chant   bool
	}{
		{
			name:    "Standalone",
			body:    `SUMMON WORK CHILD WITH SIGIL "unused".`,
			workers: 1,
		},
		{
			name: "Weave",
			body: `
WEAVE:
    SUMMON WORK CHILD WITH SIGIL "unused".
    SUMMON WORK CHILD WITH SIGIL "unused".
ENDWEAVE.
`,
			workers: 2,
		},
		{
			name: "Choir",
			body: `
CHOIR:
    SUMMON WORK CHILD WITH SIGIL "unused".
    SUMMON WORK CHILD WITH SIGIL "unused".
BIND_CHANT:
    SAY: "chant_probe".
ENDCHOIR.
`,
			workers: 2,
			chant:   true,
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			for _, ctx := range contexts {
				t.Run(ctx.name, func(t *testing.T) {
					src := `LANGUAGE "SIC 1.0".
SCROLL invocation_confidentiality_output
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    SAY: "parent_before".
` + ctx.body + `
    SAY: "parent_after".
    ` + form.keyword + `"parent_return".
ENDWORK.

WORK CHILD WITH SIGIL ARG AS TEXT:
    INVISIBLE SIGIL LOCAL_SECRET BE "` + private + `".
    SAY: "child_started".
    SAY: LOCAL_SECRET.
    ` + form.keyword + `LOCAL_SECRET.
    RAISE OMEN "unreachable_child".
ENDWORK.
`

					path := filepath.Join(
						t.TempDir(),
						"invocation_confidentiality.sic",
					)

					if err := os.WriteFile(
						path, []byte(src), 0600,
					); err != nil {
						t.Fatal(err)
					}

					output, err := captureRunFileOutput(t, path)

					if err != nil {
						t.Fatalf("execution failed: %v", err)
					}

					if strings.Contains(output, private) {
						t.Error("protected output escaped")
					}

					lines := strings.Split(
						strings.TrimSpace(output), "\n",
					)

					counts := make(map[string]int)
					for _, line := range lines {
						counts[line]++
					}

					required := map[string]int{
						"[SIC SAY] parent_before": 1,
						"[SIC SAY] child_started": ctx.workers,
						"[SIC SAY] [REDACTED]":    ctx.workers,
						"[SIC SAY] parent_after":  1,
						"parent_return":           1,
					}

					if ctx.chant {
						required["[SIC SAY] chant_probe"] = 1
					}

					expectedLines := 0

					for line, want := range required {
						expectedLines += want

						if counts[line] != want {
							t.Errorf(
								"line %q: got %d, want %d",
								line, counts[line], want,
							)
						}
					}

					if len(lines) != expectedLines {
						t.Errorf(
							"output line count: got %d, want %d",
							len(lines), expectedLines,
						)
					}

					if counts["[REDACTED]"] != 0 {
						t.Error("discarded child return was printed")
					}

					if lines[0] != "[SIC SAY] parent_before" {
						t.Error("incorrect initial output")
					}

					if lines[len(lines)-1] != "parent_return" {
						t.Error("incorrect final output")
					}
				})
			}
		})
	}
}
