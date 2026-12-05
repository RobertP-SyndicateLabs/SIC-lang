package compiler

import "testing"

func TestEphemeralDelimiterInsideIf(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  IF 1 EQUALS 1 THEN:
      EPHEMERAL:
          LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".
          LET SIGIL OBSERVED BE TEMP.
      END EPHEMERAL.

      LET SIGIL INSIDE_IF BE "yes".
  END.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "private")
	assertLifetimeValue(t, sigils, "INSIDE_IF", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")
	assertEphemeralRemoved(t, sigils, "TEMP")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}
}

func TestEphemeralDelimiterInsideElse(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  IF 1 EQUALS 0 THEN:
      LET SIGIL WRONG_BRANCH BE "unexpected".
  ELSE:
      EPHEMERAL:
          EPHEMERAL SIGIL TEMP BE "temporary".
          LET SIGIL OBSERVED BE TEMP.
      END EPHEMERAL.

      LET SIGIL INSIDE_ELSE BE "yes".
  END.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertLifetimeValue(t, sigils, "INSIDE_ELSE", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")
	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "WRONG_BRANCH")
}

func TestEphemeralDelimiterSkippedIf(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  IF 1 EQUALS 0 THEN:
      EPHEMERAL:
          EPHEMERAL SIGIL TEMP BE "temporary".
          LET SIGIL WRONG_BLOCK BE TEMP.
      END EPHEMERAL.

      LET SIGIL WRONG_BRANCH BE "unexpected".
  END.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	for _, name := range []string{
		"TEMP",
		"WRONG_BLOCK",
		"WRONG_BRANCH",
	} {
		assertEphemeralRemoved(t, sigils, name)
	}
}

func TestEphemeralDelimiterInsideWhile(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET SIGIL COUNTER BE 0.

  WHILE COUNTER EQUALS 0:
      EPHEMERAL:
          EPHEMERAL SIGIL TEMP BE "temporary".
          LET SIGIL OBSERVED BE TEMP.
      END EPHEMERAL.

      LET SIGIL COUNTER BE 1.
  ENDWHILE.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertLifetimeValue(t, sigils, "COUNTER", "1")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralDelimiterInsideIfOmen(t *testing.T) {
	sigils := fixtureNewSigilTable()
	// Seed advisory state independently of RAISE.
	raiseOmen(sigils, "scope_probe")

	_, err := runEphemeralLifetimeSource(t, `

  IF OMEN "scope_probe" IS PRESENT THEN:
      EPHEMERAL:
          LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".
          LET SIGIL OBSERVED BE TEMP.
      END EPHEMERAL.

      LET SIGIL INSIDE_IF BE "yes".
  END.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "private")
	assertLifetimeValue(t, sigils, "INSIDE_IF", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")
	assertEphemeralRemoved(t, sigils, "TEMP")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}
}

func TestEphemeralDelimiterSkippedIfOmen(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  IF OMEN "absent_probe" IS PRESENT THEN:
      EPHEMERAL:
          EPHEMERAL SIGIL TEMP BE "temporary".
          LET SIGIL WRONG_BLOCK BE TEMP.
      END EPHEMERAL.

      LET SIGIL WRONG_BRANCH BE "unexpected".
  END.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	for _, name := range []string{
		"TEMP",
		"WRONG_BLOCK",
		"WRONG_BRANCH",
	} {
		assertEphemeralRemoved(t, sigils, name)
	}
}

func TestEphemeralDelimiterNestedIf(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  IF 1 EQUALS 1 THEN:
      EPHEMERAL:
          LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".

          IF 1 EQUALS 1 THEN:
              LET SIGIL OBSERVED BE TEMP.
          END.
      END EPHEMERAL.

      LET SIGIL INSIDE_OUTER BE "yes".
  ELSE:
      LET SIGIL WRONG_BRANCH BE "unexpected".
  END.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "private")
	assertLifetimeValue(t, sigils, "INSIDE_OUTER", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "WRONG_BRANCH")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}
}
