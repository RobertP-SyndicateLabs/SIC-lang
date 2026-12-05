package compiler

import (
	"strings"
	"testing"
)

func TestReturnPropagation(t *testing.T) {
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
		name string
		body string
	}{
		{
			name: "Direct",
			body: `
  {{RETURN}}
`,
		},
		{
			name: "If",
			body: `
  IF 1 EQUALS 1 THEN:
      {{RETURN}}
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  END.
`,
		},
		{
			name: "Else",
			body: `
  IF 1 EQUALS 2 THEN:
      LET SIGIL WRONG_BRANCH BE "unexpected".
  ELSE:
      {{RETURN}}
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  END.
`,
		},
		{
			name: "While",
			body: `
  LET SIGIL COUNTER BE "0".
  WHILE COUNTER < 2:
      LET COUNTER BE COUNTER + 1.
      {{RETURN}}
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  ENDWHILE.
`,
		},
		{
			name: "Nested",
			body: `
  IF 1 EQUALS 1 THEN:
      IF 2 EQUALS 2 THEN:
          {{RETURN}}
          LET SIGIL UNREACHABLE_INNER BE "unexpected".
      END.
      LET SIGIL UNREACHABLE_MIDDLE BE "unexpected".
  END.
`,
		},
		{
			name: "Ephemeral",
			body: `
  EPHEMERAL:
      LET EPHEMERAL INVISIBLE SIGIL INNER BE "private".
      LET SIGIL OBSERVED BE INNER.
      {{RETURN}}
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  END EPHEMERAL.
`,
		},
		{
			name: "OmenProtected",
			body: `
  OMEN "probe":
      LET EPHEMERAL INVISIBLE SIGIL INNER BE "private".
      LET SIGIL OBSERVED BE INNER.
      {{RETURN}}
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  FALLS_TO_RUIN:
      LET SIGIL WRONG_HANDLER BE "unexpected".
  ENDOMEN.
`,
		},
		{
			name: "OmenRecovery",
			body: `
  OMEN "probe":
      RAISE OMEN "probe".
  FALLS_TO_RUIN:
      LET EPHEMERAL INVISIBLE SIGIL INNER BE "private".
      LET SIGIL OBSERVED BE INNER.
      {{RETURN}}
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  ENDOMEN.
`,
		},
		{
			name: "IfOmen",
			body: `
  IF OMEN "advisory_probe" IS PRESENT THEN:
      {{RETURN}}
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  END.
`,
		},
		{
			name: "BindChant",
			body: `
  CHOIR:
      BIND_CHANT:
          {{RETURN}}
          LET SIGIL UNREACHABLE_INNER BE "unexpected".
  ENDCHOIR.
`,
		},
	}

	for _, form := range forms {
		for _, context := range contexts {
			t.Run(form.name+"/"+context.name, func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				// Advisory state is independent of explicit failure.
				if context.name == "IfOmen" {
					raiseOmen(sigils, "advisory_probe")
				}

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
					t, body, sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if answer != "returned" {
					t.Errorf(
						"expected returned value %q, got %q",
						"returned", answer,
					)
				}

				assertLifetimeValue(
					t, sigils, "COMPLETED", "yes",
				)

				for _, name := range []string{
					"UNREACHABLE_INNER",
					"UNREACHABLE_MIDDLE",
					"UNREACHABLE_OUTER",
					"WRONG_BRANCH",
					"WRONG_HANDLER",
					sicOmenTryMetaKey,
				} {
					if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
						t.Errorf(
							"unexpected surviving binding: %s",
							name,
						)
					}
				}

				assertEphemeralRemoved(t, sigils, "OUTER")
				assertEphemeralRemoved(t, sigils, "INNER")

				if context.name == "While" {
					assertLifetimeValue(
						t, sigils, "COUNTER", "1",
					)
				}

				switch context.name {
				case "Ephemeral", "OmenProtected", "OmenRecovery":
					assertLifetimeValue(
						t, sigils, "OBSERVED", "private",
					)

					if !isInvisibleSigil(sigils, "OBSERVED") {
						t.Error("derived binding lost invisibility")
					}
				}
			})
		}
	}
}

func TestReturnPropagationEmpty(t *testing.T) {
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
  LET SIGIL COMPLETED BE "yes".
  LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".

  IF 1 EQUALS 1 THEN:
      ` + form.stmt + `
      LET SIGIL UNREACHABLE_INNER BE "unexpected".
  END.

  LET SIGIL UNREACHABLE_OUTER BE "unexpected".
`

			answer, err := runEphemeralLifetimeSource(
				t, body, sigils,
			)

			if err != nil {
				t.Fatal(err)
			}

			if answer != "" {
				t.Errorf(
					"expected empty return, got %q",
					answer,
				)
			}

			assertLifetimeValue(
				t, sigils, "COMPLETED", "yes",
			)

			assertEphemeralRemoved(t, sigils, "TEMP")

			for _, name := range []string{
				"UNREACHABLE_INNER",
				"UNREACHABLE_OUTER",
			} {
				if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
					t.Errorf(
						"execution continued after empty return: %s",
						name,
					)
				}
			}
		})
	}
}

func TestReturnPropagationOutputBoundary(t *testing.T) {
	forms := []struct {
		name string
		stmt string
	}{
		{
			name: "SendBack",
			stmt: `SEND BACK "return_probe".`,
		},
		{
			name: "Thus",
			stmt: `THUS WE ANSWER WITH "return_probe".`,
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			path := writeTempScroll(t, `
  SAY: "before_probe".

  IF 1 EQUALS 1 THEN:
      `+form.stmt+`
      SAY: "unreachable_inner_probe".
  END.

  SAY: "unreachable_outer_probe".
`)

			out, err := captureRunFileOutput(t, path)

			if err != nil {
				t.Fatal(err)
			}

			expected := "[SIC SAY] before_probe\nreturn_probe"

			if strings.TrimSpace(out) != expected {
				t.Errorf(
					"unexpected output:\n%q\nwant:\n%q",
					strings.TrimSpace(out),
					expected,
				)
			}
		})
	}
}
