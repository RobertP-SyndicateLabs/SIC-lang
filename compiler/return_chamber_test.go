package compiler

import (
	"reflect"
	"strings"
	"testing"
)

func TestReturnChamber(t *testing.T) {
	forms := []struct {
		name string
		stmt string
	}{
		{
			name: "SendBack",
			stmt: `SEND BACK "returned".`,
		},
		{
			name: "Thus",
			stmt: `THUS WE ANSWER WITH "returned".`,
		},
	}

	contexts := []struct {
		name      string
		body      string
		wantError bool
	}{
		{
			name: "Direct",
			body: `
  CHAMBER RETURN_SCOPE:
      {{RETURN}}
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  ENDCHAMBER.
`,
		},
		{
			name: "NestedConditional",
			body: `
  CHAMBER RETURN_SCOPE:
      IF 1 EQUALS 1 THEN:
          {{RETURN}}
          SAY: "unreachable_inner_probe".
      END.
      SAY: "unreachable_middle_probe".
  ENDCHAMBER.
`,
		},
		{
			name: "ReleasedCore",
			body: `
  CHAMBER RETURN_SCOPE:
      ENTANGLE CORE local_core WITH "STACK".
      RELEASE local_core.
      {{RETURN}}
  ENDCHAMBER.
`,
		},
		{
			name: "UnreleasedCore",
			body: `
  CHAMBER RETURN_SCOPE:
      ENTANGLE CORE local_core WITH "STACK".
      {{RETURN}}
      RELEASE local_core.
  ENDCHAMBER.
`,
			wantError: true,
		},
		{
			name: "NestedChamber",
			body: `
  CHAMBER OUTER_SCOPE:
      ENTANGLE CORE local_core WITH "STACK".
      RELEASE local_core.

      CHAMBER INNER_SCOPE:
          ENTANGLE CORE local_core WITH "STACK".
          RELEASE local_core.
          {{RETURN}}
      ENDCHAMBER.

      SAY: "unreachable_middle_probe".
  ENDCHAMBER.
`,
		},
		{
			name: "NestedOwnershipViolation",
			body: `
  CHAMBER OUTER_SCOPE:
      ENTANGLE CORE outer_core WITH "STACK".

      CHAMBER INNER_SCOPE:
          ENTANGLE CORE inner_core WITH "STACK".
          RELEASE inner_core.
          {{RETURN}}
      ENDCHAMBER.

      RELEASE outer_core.
  ENDCHAMBER.
`,
			wantError: true,
		},
		{
			name: "IsolatedState",
			body: `
  CHAMBER RETURN_SCOPE:
      LET SIGIL SHARED BE "child".
      LET SIGIL CHILD_ONLY BE "child".
      LET EPHEMERAL INVISIBLE SIGIL INNER BE "private".
      {{RETURN}}
  ENDCHAMBER.
`,
		},
	}

	for _, form := range forms {
		for _, context := range contexts {
			t.Run(form.name+"/"+context.name, func(t *testing.T) {
				frame := map[string]bool{
					"parent_core": true,
				}

				sigils := fixtureNewSigilTable()
				fixtureWriteSigilEntry(sigils, "SHARED", "parent")

				body := `
  LET SIGIL COMPLETED BE "yes".
  LET EPHEMERAL INVISIBLE SIGIL OUTER BE "private".
` + strings.ReplaceAll(
					context.body,
					"{{RETURN}}",
					form.stmt,
				) + `
  LET SIGIL UNREACHABLE_OUTER BE "unexpected".
`

				answer, err := runEphemeralLifetimeSource(
					t, body, sigils, frame,
				)

				if context.wantError {
					if err == nil {
						t.Error("expected CHAMBER ownership failure")
					} else if !strings.Contains(
						err.Error(),
						"entangle leak in CHAMBER",
					) {
						t.Errorf("unexpected error: %v", err)
					}

					if answer != "" {
						t.Errorf(
							"invalid return escaped CHAMBER: %q",
							answer,
						)
					}
				} else {
					if err != nil {
						t.Errorf("unexpected error: %v", err)
					}

					if answer != "returned" {
						t.Errorf(
							"expected returned value, got %q",
							answer,
						)
					}
				}

				assertLifetimeValue(
					t, sigils, "COMPLETED", "yes",
				)

				assertLifetimeValue(
					t, sigils, "SHARED", "parent",
				)

				assertEphemeralRemoved(t, sigils, "OUTER")
				assertEphemeralRemoved(t, sigils, "INNER")

				for _, name := range []string{
					"CHILD_ONLY",
					"UNREACHABLE_INNER",
					"UNREACHABLE_OUTER",
				} {
					if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
						t.Errorf(
							"unexpected surviving binding: %s",
							name,
						)
					}
				}

				expectedFrame := map[string]bool{
					"parent_core": true,
				}

				if !reflect.DeepEqual(
					frame, expectedFrame,
				) {
					t.Errorf(
						"parent ownership frame corrupted: %v",
						frame,
					)
				}
			})
		}
	}
}

func TestReturnChamberEmpty(t *testing.T) {
	forms := []struct {
		name string
		stmt string
	}{
		{
			name: "SendBack",
			stmt: `SEND BACK "".`,
		},
		{
			name: "Thus",
			stmt: `THUS WE ANSWER WITH "".`,
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			sigils := fixtureNewSigilTable()

			body := `
  LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".

  CHAMBER RETURN_SCOPE:
      ` + form.stmt + `
  ENDCHAMBER.

  LET SIGIL UNREACHABLE_OUTER BE "unexpected".
`

			answer, err := runEphemeralLifetimeSource(
				t, body, sigils,
			)

			if err != nil {
				t.Fatal(err)
			}

			if answer != "" {
				t.Errorf("expected empty return, got %q", answer)
			}

			assertEphemeralRemoved(t, sigils, "TEMP")

			if _, exists := fixtureLookupSigilEntry(sigils, "UNREACHABLE_OUTER"); exists {
				t.Error("execution continued after empty return")
			}
		})
	}
}

func TestReturnChamberOutputBoundary(t *testing.T) {
	forms := []struct {
		name string
		stmt string
	}{
		{
			name: "SendBack",
			stmt: `SEND BACK "rejected_return_probe".`,
		},
		{
			name: "Thus",
			stmt: `THUS WE ANSWER WITH "rejected_return_probe".`,
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			frame := map[string]bool{}

			path := writeTempScroll(t, `
  SAY: "before_probe".

  CHAMBER RETURN_SCOPE:
      ENTANGLE CORE local_core WITH "STACK".
      `+form.stmt+`
      RELEASE local_core.
  ENDCHAMBER.

  SAY: "unreachable_outer_probe".
`)

			out, err := captureRunFileOutput(t, path)

			if err == nil {
				t.Error("expected CHAMBER ownership failure")
			} else if !strings.Contains(
				err.Error(),
				"entangle leak in CHAMBER",
			) {
				t.Errorf("unexpected error: %v", err)
			}

			expected := "[SIC SAY] before_probe"

			if strings.TrimSpace(out) != expected {
				t.Errorf(
					"invalid return crossed output boundary:\n%q\nwant:\n%q",
					strings.TrimSpace(out),
					expected,
				)
			}

			// Public output behavior was checked above.
			// Independently inspect the actual root frame.
			_, frameErr := runEphemeralLifetimeSource(
				t,
				`
CHAMBER RETURN_SCOPE:
    ENTANGLE CORE local_core WITH "STACK".
    `+form.stmt+`
    RELEASE local_core.
ENDCHAMBER.
`,
				fixtureNewSigilTable(),
				frame,
			)

			if frameErr == nil ||
				!strings.Contains(
					frameErr.Error(),
					"entangle leak in CHAMBER",
				) {
				t.Errorf(
					"explicit ownership probe: %v",
					frameErr,
				)
			}

			if len(frame) != 0 {
				t.Errorf(
					"ownership frame was not restored: %v",
					frame,
				)
			}
		})
	}
}
