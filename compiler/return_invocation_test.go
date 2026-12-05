package compiler

import (
	"strings"
	"testing"
)

func runReturnInvocationSource(
	t *testing.T,
	mainBody string,
	works string,
	sigils sigilTable,
) (string, error) {
	t.Helper()

	src := `LANGUAGE "SIC 1.0".
SCROLL return_invocation_test
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
` + mainBody + `
ENDWORK.

` + works

	lx := NewLexer(src, "return_invocation_test.sic")
	p := NewParser(lx)
	prog := p.ParseProgram()

	if errs := p.Errors(); len(errs) != 0 {
		t.Fatalf("parse errors: %v", errs)
	}

	if len(prog.Works) < 2 {
		t.Fatalf(
			"expected multiple WORKs, got %d",
			len(prog.Works),
		)
	}

	for _, work := range prog.Works {
		if work.Name == "MAIN" {
			return execWork(prog, work, sigils, true)
		}
	}

	t.Fatal("MAIN WORK not found")
	return "", nil
}

func TestReturnInvocation(t *testing.T) {
	forms := []struct {
		name    string
		keyword string
	}{
		{
			name:    "SendBack",
			keyword: "SEND BACK ",
		},
		{
			name:    "Thus",
			keyword: "THUS WE ANSWER WITH ",
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			child := `
WORK CHILD WITH SIGIL ARG AS TEXT:
    LET SIGIL SHARED BE "child".
    LET SIGIL CHILD_ONLY BE "child".
    LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".

    IF 1 EQUALS 1 THEN:
        ` + form.keyword + `ARG.
    END.

    RAISE OMEN "unreachable_child".
ENDWORK.
`

			t.Run("Expression", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				answer, err := runReturnInvocationSource(
					t,
					`
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL "child_value".
    LET SIGIL CONTINUED BE "yes".
    `+form.keyword+`RESULT.
`,
					child,
					sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if answer != "child_value" {
					t.Errorf("unexpected answer: %q", answer)
				}

				assertLifetimeValue(
					t, sigils, "RESULT", "child_value",
				)

				assertLifetimeValue(
					t, sigils, "CONTINUED", "yes",
				)
			})

			t.Run("Standalone", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				answer, err := runReturnInvocationSource(
					t,
					`
    SUMMON WORK CHILD WITH SIGIL "discarded".
    LET SIGIL CONTINUED BE "yes".
    `+form.keyword+`"parent_value".
`,
					child,
					sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if answer != "parent_value" {
					t.Errorf("unexpected answer: %q", answer)
				}

				assertLifetimeValue(
					t, sigils, "CONTINUED", "yes",
				)
			})

			t.Run("EmptyReturn", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				works := `
WORK CHILD WITH SIGIL ARG AS TEXT:
    IF 1 EQUALS 1 THEN:
        ` + form.keyword + `"".
    END.

    RAISE OMEN "unreachable_child".
ENDWORK.
`

				answer, err := runReturnInvocationSource(
					t,
					`
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL "unused".
    LET SIGIL CONTINUED BE "yes".
    `+form.keyword+`"parent_value".
`,
					works,
					sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if answer != "parent_value" {
					t.Errorf("unexpected answer: %q", answer)
				}

				assertLifetimeValue(
					t, sigils, "RESULT", "",
				)

				assertLifetimeValue(
					t, sigils, "CONTINUED", "yes",
				)
			})

			t.Run("NormalCompletion", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				works := `
WORK CHILD WITH SIGIL ARG AS TEXT:
    LET SIGIL CHILD_ONLY BE "completed".
ENDWORK.
`

				answer, err := runReturnInvocationSource(
					t,
					`
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL "unused".
    LET SIGIL CONTINUED BE "yes".
    `+form.keyword+`"parent_value".
`,
					works,
					sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if answer != "parent_value" {
					t.Errorf("unexpected answer: %q", answer)
				}

				assertLifetimeValue(
					t, sigils, "RESULT", "",
				)

				assertLifetimeValue(
					t, sigils, "CONTINUED", "yes",
				)
			})

			t.Run("NestedInvocation", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				works := child + `
WORK MIDDLE WITH SIGIL ARG AS TEXT:
    LET SIGIL INNER_RESULT BE SUMMON WORK CHILD WITH SIGIL "inner".

    IF 1 EQUALS 1 THEN:
        ` + form.keyword + `INNER_RESULT + "_middle".
    END.

    RAISE OMEN "unreachable_middle".
ENDWORK.
`

				answer, err := runReturnInvocationSource(
					t,
					`
    LET SIGIL RESULT BE SUMMON WORK MIDDLE WITH SIGIL "unused".
    LET SIGIL CONTINUED BE "yes".
    `+form.keyword+`RESULT + "_parent".
`,
					works,
					sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if answer != "inner_middle_parent" {
					t.Errorf("unexpected answer: %q", answer)
				}

				assertLifetimeValue(
					t, sigils, "RESULT", "inner_middle",
				)

				assertLifetimeValue(
					t, sigils, "CONTINUED", "yes",
				)
			})

			t.Run("StateIsolation", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				answer, err := runReturnInvocationSource(
					t,
					`
    LET SIGIL SHARED BE "parent".
    LET EPHEMERAL INVISIBLE SIGIL OUTER BE "private".

    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL "child_value".

    LET SIGIL OBSERVED BE OUTER.
    LET SIGIL CONTINUED BE "yes".
    `+form.keyword+`RESULT.
`,
					child,
					sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if answer != "child_value" {
					t.Errorf("unexpected answer: %q", answer)
				}

				assertLifetimeValue(
					t, sigils, "SHARED", "parent",
				)

				assertLifetimeValue(
					t, sigils, "CONTINUED", "yes",
				)

				assertLifetimeValue(
					t, sigils, "OBSERVED", "private",
				)

				if !isInvisibleSigil(sigils, "OBSERVED") {
					t.Error("derived invisibility lost")
				}

				assertEphemeralRemoved(t, sigils, "OUTER")
				assertEphemeralRemoved(t, sigils, "TEMP")

				if _, exists := fixtureLookupSigilEntry(sigils, "CHILD_ONLY"); exists {
					t.Error("child state escaped invocation")
				}
			})

			t.Run("OmenPropagation", func(t *testing.T) {
				sigils := fixtureNewSigilTable()

				works := `
WORK CHILD WITH SIGIL ARG AS TEXT:
    LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".
    RAISE OMEN "child_failure".
    ` + form.keyword + `"unreachable".
ENDWORK.
`

				answer, err := runReturnInvocationSource(
					t,
					`
    LET SIGIL RESULT BE "original".

    OMEN "child_failure":
        LET RESULT BE SUMMON WORK CHILD WITH SIGIL "unused".
        LET SIGIL UNREACHABLE BE "unexpected".
    FALLS_TO_RUIN:
        LET SIGIL RECOVERED BE "yes".
    ENDOMEN.

    LET SIGIL CONTINUED BE "yes".
    `+form.keyword+`RESULT.
`,
					works,
					sigils,
				)

				if err != nil {
					t.Fatal(err)
				}

				if answer != "original" {
					t.Errorf("unexpected answer: %q", answer)
				}

				assertLifetimeValue(
					t, sigils, "RESULT", "original",
				)

				assertLifetimeValue(
					t, sigils, "RECOVERED", "yes",
				)

				assertLifetimeValue(
					t, sigils, "CONTINUED", "yes",
				)

				for _, name := range []string{
					"UNREACHABLE",
					sicOmenTryMetaKey,
				} {
					if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
						t.Errorf("unexpected binding: %s", name)
					}
				}

				assertEphemeralRemoved(t, sigils, "TEMP")
			})

			t.Run("ChamberViolation", func(t *testing.T) {
				previous := entangledCores
				entangledCores = map[string]bool{}

				defer func() {
					entangledCores = previous
				}()

				sigils := fixtureNewSigilTable()

				works := `
WORK CHILD WITH SIGIL ARG AS TEXT:
    CHAMBER CHILD_SCOPE:
        ENTANGLE CORE local_core WITH "STACK".
        ` + form.keyword + `"invalid".
        RELEASE local_core.
    ENDCHAMBER.
ENDWORK.
`

				answer, err := runReturnInvocationSource(
					t,
					`
    LET SIGIL RESULT BE "original".
    LET EPHEMERAL INVISIBLE SIGIL OUTER BE "private".

    LET RESULT BE SUMMON WORK CHILD WITH SIGIL "unused".

    LET SIGIL UNREACHABLE BE "unexpected".
`,
					works,
					sigils,
				)

				if err == nil {
					t.Error("expected ownership failure")
				} else if !strings.Contains(
					err.Error(),
					"entangle leak in CHAMBER",
				) {
					t.Errorf("unexpected error: %v", err)
				}

				if answer != "" {
					t.Errorf("invalid answer escaped: %q", answer)
				}

				assertLifetimeValue(
					t, sigils, "RESULT", "original",
				)

				assertEphemeralRemoved(t, sigils, "OUTER")

				if _, exists := fixtureLookupSigilEntry(sigils, "UNREACHABLE"); exists {
					t.Error("caller continued after failure")
				}

				if len(entangledCores) != 0 {
					t.Error("ownership frame was not restored")
				}
			})
		})
	}
}
