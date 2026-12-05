package compiler

import (
	"strings"
	"testing"
)

func TestEphemeralScopeBlockCleanup(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL:
      EPHEMERAL SIGIL TEMP BE "block_value".
      LET SIGIL OBSERVED BE TEMP.
  END EPHEMERAL.
  LET SIGIL TEMP BE "recreated".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "block_value")
	assertLifetimeValue(t, sigils, "TEMP", "recreated")
}

func TestEphemeralScopeOuterSurvivesInner(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL SIGIL OUTER BE "outer_value".
  EPHEMERAL:
      LET EPHEMERAL INVISIBLE SIGIL INNER BE "inner_value".
      LET SIGIL OBSERVED_INNER BE INNER.
  END EPHEMERAL.
  LET SIGIL OBSERVED_OUTER BE OUTER.
  LET SIGIL INNER BE "public_replacement".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED_OUTER", "outer_value")
	assertLifetimeValue(t, sigils, "OBSERVED_INNER", "inner_value")
	assertLifetimeValue(t, sigils, "INNER", "public_replacement")

	if isInvisibleSigil(sigils, "INNER") {
		t.Fatal("inner scope left stale invisibility metadata")
	}

	if !isInvisibleSigil(sigils, "OBSERVED_INNER") {
		t.Fatal("derived invisible binding lost metadata")
	}

	assertEphemeralRemoved(t, sigils, "OUTER")
}

func TestEphemeralScopeIfLifetime(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  IF 1 EQUALS 1 THEN:
      EPHEMERAL SIGIL TEMP BE "if_value".
  END.
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "if_value")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralScopeElseLifetime(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  IF 1 EQUALS 0 THEN:
      LET SIGIL UNEXPECTED BE "wrong_branch".
  ELSE:
      LET EPHEMERAL SIGIL TEMP BE "else_value".
  END.
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	if _, exists := fixtureLookupSigilEntry(sigils, "UNEXPECTED"); exists {
		t.Fatal("incorrect IF branch executed")
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "else_value")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralScopeWhileLifetime(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET SIGIL RUNNING BE 1.
  WHILE RUNNING EQUALS 1:
      EPHEMERAL SIGIL TEMP BE "while_value".
      LET SIGIL RUNNING BE 0.
  ENDWHILE.
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "RUNNING", "0")
	assertLifetimeValue(t, sigils, "OBSERVED", "while_value")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralScopeImmediateCleanup(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL:
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "temporary".
      LET SIGIL OBSERVED BE TEMP.
  END EPHEMERAL.
  LET SIGIL AFTER_BLOCK BE "continued".
  LET SIGIL UNEXPECTED BE TEMP.
`, sigils)

	if err == nil {
		t.Fatal("EPHEMERAL binding remained accessible after block exit")
	}

	if !strings.Contains(err.Error(), "unknown SIGIL TEMP") {
		t.Fatalf("unexpected error: %v", err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertLifetimeValue(t, sigils, "AFTER_BLOCK", "continued")
	assertEphemeralRemoved(t, sigils, "TEMP")

	if _, exists := fixtureLookupSigilEntry(sigils, "UNEXPECTED"); exists {
		t.Fatal("assignment from expired binding succeeded")
	}
}

func TestEphemeralScopeNestedControl(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  IF 1 EQUALS 1 THEN:
      IF 2 EQUALS 2 THEN:
          EPHEMERAL SIGIL TEMP BE "nested_value".
      END.
      LET SIGIL INNER_OBSERVED BE TEMP.
  END.
  LET SIGIL OUTER_OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "INNER_OBSERVED", "nested_value")
	assertLifetimeValue(t, sigils, "OUTER_OBSERVED", "nested_value")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralScopeRepeatedWhile(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET SIGIL COUNTER BE 0.
  WHILE COUNTER EQUALS 0:
      EPHEMERAL SIGIL TEMP BE "first_iteration".
      LET SIGIL COUNTER BE 1.
  ENDWHILE.
  WHILE COUNTER EQUALS 1:
      LET SIGIL OBSERVED BE TEMP.
      LET SIGIL COUNTER BE 2.
  ENDWHILE.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "COUNTER", "2")
	assertLifetimeValue(t, sigils, "OBSERVED", "first_iteration")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralScopeIfOmenLifetime(t *testing.T) {
	sigils := fixtureNewSigilTable()
	// Seed advisory state independently of RAISE.
	raiseOmen(sigils, "scope_probe")

	_, err := runEphemeralLifetimeSource(t, `
  IF OMEN "scope_probe" IS PRESENT THEN:
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "omen_value".
  END.
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "omen_value")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}

	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralScopeAcrossIterations(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET SIGIL COUNTER BE 0.
  WHILE COUNTER EQUALS 0 OR COUNTER EQUALS 1:
      IF COUNTER EQUALS 0 THEN:
          EPHEMERAL SIGIL TEMP BE "iteration_value".
      ELSE:
          LET SIGIL OBSERVED BE TEMP.
      END.
      LET SIGIL COUNTER BE COUNTER + 1.
  ENDWHILE.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "COUNTER", "2")
	assertLifetimeValue(t, sigils, "OBSERVED", "iteration_value")
	assertEphemeralRemoved(t, sigils, "TEMP")
}
