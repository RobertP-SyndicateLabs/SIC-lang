package compiler

import (
	"strings"
	"testing"
)

func TestEphemeralExitThus(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "EXISTING", "original")

	answer, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".
  LET SIGIL OBSERVED BE TEMP.
  THUS WE ANSWER WITH "completed".
  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	if answer != "completed" {
		t.Fatalf("unexpected answer: %q", answer)
	}

	assertLifetimeValue(t, sigils, "EXISTING", "original")
	assertLifetimeValue(t, sigils, "OBSERVED", "private")
	assertEphemeralRemoved(t, sigils, "TEMP")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}

	if _, exists := fixtureLookupSigilEntry(sigils, "UNREACHABLE"); exists {
		t.Fatal("execution continued after THUS")
	}
}

func TestEphemeralExitSendBack(t *testing.T) {
	sigils := fixtureNewSigilTable()

	answer, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL SIGIL TEMP BE "temporary".
  LET EPHEMERAL INVISIBLE SIGIL PRIVATE BE "private".
  LET SIGIL OBSERVED BE TEMP.
  SEND BACK TEMP.
  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	if answer != "temporary" {
		t.Errorf("unexpected answer: %q", answer)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "PRIVATE")

	if _, exists := fixtureLookupSigilEntry(sigils, "UNREACHABLE"); exists {
		t.Fatal("execution continued after SEND BACK")
	}
}

func TestEphemeralExitRuntimeError(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "EXISTING", "original")

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL SIGIL TEMP BE "temporary".
  LET EPHEMERAL INVISIBLE SIGIL PRIVATE BE "private".
  LET SIGIL OBSERVED BE PRIVATE.
  LET SIGIL FAILED BE MISSING_PROBE.
  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	if err == nil {
		t.Fatal("expected runtime error")
	}

	if !strings.Contains(err.Error(), "unknown SIGIL MISSING_PROBE") {
		t.Fatalf("unexpected error: %v", err)
	}

	assertLifetimeValue(t, sigils, "EXISTING", "original")
	assertLifetimeValue(t, sigils, "OBSERVED", "private")
	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "PRIVATE")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}

	for _, name := range []string{"FAILED", "UNREACHABLE"} {
		if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
			t.Fatalf("unexpected binding: %s", name)
		}
	}
}

func TestEphemeralExitNestedRuntimeError(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL OUTER BE "outer".
  EPHEMERAL:
      LET EPHEMERAL INVISIBLE SIGIL INNER BE "inner".
      IF 1 EQUALS 1 THEN:
          LET EPHEMERAL INVISIBLE SIGIL DEEP BE "deep".
          LET SIGIL OBSERVED BE DEEP.
          LET SIGIL FAILED BE MISSING_PROBE.
      END.
  END EPHEMERAL.
  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	if err == nil {
		t.Fatal("expected nested runtime error")
	}

	if !strings.Contains(err.Error(), "unknown SIGIL MISSING_PROBE") {
		t.Fatalf("unexpected error: %v", err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "deep")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}

	for _, name := range []string{"OUTER", "INNER", "DEEP"} {
		assertEphemeralRemoved(t, sigils, name)
	}

	for _, name := range []string{"FAILED", "UNREACHABLE"} {
		if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
			t.Fatalf("unexpected binding: %s", name)
		}
	}
}
