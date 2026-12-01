package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReturnOrchestrationOutput(t *testing.T) {
	forms := []struct {
		name    string
		keyword string
	}{
		{"SendBack", "SEND BACK "},
		{"Thus", "THUS WE ANSWER WITH "},
	}

	contexts := []struct {
		name     string
		body     string
		expected string
	}{
		{
			name: "Expression",
			body: `
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL "A".
    SAY: "captured_" + RESULT.
`,
			expected: "[SIC SAY] captured_return_probe",
		},
		{
			name: "Standalone",
			body: `
    SUMMON WORK CHILD WITH SIGIL "A".
`,
		},
		{
			name: "Weave",
			body: `
    WEAVE:
        SUMMON WORK CHILD WITH SIGIL "A".
        SUMMON WORK CHILD WITH SIGIL "B".
    ENDWEAVE.
`,
		},
		{
			name: "Choir",
			body: `
    CHOIR:
        SUMMON WORK CHILD WITH SIGIL "A".
        SUMMON WORK CHILD WITH SIGIL "B".
    BIND_CHANT:
        SAY: "chant_probe".
    ENDCHOIR.
`,
			expected: "[SIC SAY] chant_probe",
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			for _, ctx := range contexts {
				t.Run(ctx.name, func(t *testing.T) {
					src := `LANGUAGE "SIC 1.0".
SCROLL return_orchestration_test
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    SAY: "parent_before".
` + ctx.body + `
    SAY: "parent_after".
    ` + form.keyword + `"parent_return".
ENDWORK.

WORK CHILD WITH SIGIL ARG AS TEXT:
    SAY: "child_" + ARG.

    IF 1 EQUALS 1 THEN:
        ` + form.keyword + `"return_probe".
    END.

    SAY: "unreachable_child".
    RAISE OMEN "unreachable_child".
ENDWORK.
`

					path := filepath.Join(
						t.TempDir(),
						"return_orchestration.sic",
					)

					if err := os.WriteFile(
						path, []byte(src), 0600,
					); err != nil {
						t.Fatal(err)
					}

					output, err := captureRunFileOutput(t, path)

					if err != nil {
						t.Fatalf(
							"execution failed: %v\n%s",
							err, output,
						)
					}

					lines := strings.Split(
						strings.TrimSpace(output),
						"\n",
					)

					counts := make(map[string]int)

					for _, line := range lines {
						counts[line]++
					}

					required := []string{
						"[SIC SAY] parent_before",
						"[SIC SAY] child_A",
						"[SIC SAY] parent_after",
						"parent_return",
					}

					if ctx.name == "Weave" ||
						ctx.name == "Choir" {
						required = append(
							required,
							"[SIC SAY] child_B",
						)
					}

					if ctx.expected != "" {
						required = append(
							required,
							ctx.expected,
						)
					}

					for _, line := range required {
						if counts[line] != 1 {
							t.Errorf(
								"expected exactly one %q; got %d",
								line, counts[line],
							)
						}
					}

					if len(lines) != len(required) {
						t.Errorf(
							"unexpected output lines:\n%s",
							output,
						)
					}

					if counts["return_probe"] != 0 {
						t.Error(
							"child return was printed directly",
						)
					}

					if strings.Contains(
						output, "unreachable_child",
					) {
						t.Error(
							"child continued after return",
						)
					}

					if lines[0] != "[SIC SAY] parent_before" {
						t.Error("incorrect initial output")
					}

					if lines[len(lines)-1] != "parent_return" {
						t.Error("incorrect final output")
					}

					before := strings.Index(
						output, "[SIC SAY] parent_before",
					)

					after := strings.Index(
						output, "[SIC SAY] parent_after",
					)

					childA := strings.Index(
						output, "[SIC SAY] child_A",
					)

					if !(before < childA && childA < after) {
						t.Error("incorrect child A ordering")
					}

					if ctx.name == "Weave" ||
						ctx.name == "Choir" {
						childB := strings.Index(
							output, "[SIC SAY] child_B",
						)

						if !(before < childB && childB < after) {
							t.Error("incorrect child B ordering")
						}

						if ctx.name == "Weave" &&
							childA >= childB {
							t.Error("WEAVE order violated")
						}

						if ctx.name == "Choir" {
							chant := strings.Index(
								output,
								"[SIC SAY] chant_probe",
							)

							if !(childA < chant &&
								childB < chant &&
								chant < after) {
								t.Error(
									"BIND_CHANT executed out of order",
								)
							}
						}
					}

					if ctx.name == "Expression" {
						captured := strings.Index(
							output, ctx.expected,
						)

						if !(childA < captured &&
							captured < after) {
							t.Error(
								"incorrect expression result ordering",
							)
						}
					}
				})
			}
		})
	}
}
