package compiler

import "testing"

func TestEphemeralOmenMatchingPreservation(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "EXISTING", "original")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL OUTER BE "outer".

  OMEN "missing":
      LET SIGIL EXISTING BE "mutated".
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".
      LET SIGIL PRESERVED BE TEMP.
      LET SIGIL FAILED BE MISSING_PROBE.
      LET SIGIL UNREACHABLE BE "unexpected".
  FALLS_TO_RUIN:
      LET SIGIL RECOVERED BE "yes".
      LET SIGIL OBSERVED_OUTER BE OUTER.
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "EXISTING", "mutated")
	assertLifetimeValue(t, sigils, "PRESERVED", "private")

	if !isInvisibleSigil(sigils, "PRESERVED") {
		t.Fatal("preserved binding lost invisibility")
	}
	assertLifetimeValue(t, sigils, "RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")
	assertLifetimeValue(t, sigils, "OBSERVED_OUTER", "outer")

	if !isInvisibleSigil(sigils, "OBSERVED_OUTER") {
		t.Fatal("recovery lost outer invisibility")
	}

	for _, name := range []string{
		"OUTER",
		"TEMP",
		"FAILED",
		"UNREACHABLE",
	} {
		assertEphemeralRemoved(t, sigils, name)
	}

	if _, exists := fixtureLookupSigilEntry(sigils, sicOmenTryMetaKey); exists {
		t.Fatal("OMEN context marker leaked")
	}
}

func TestEphemeralOmenUnmatchedCleanup(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL OUTER BE "outer".

  OMEN "different":
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".
      LET SIGIL OBSERVED BE TEMP.
      LET SIGIL FAILED BE MISSING_PROBE.
  FALLS_TO_RUIN:
      LET SIGIL WRONG_HANDLER BE "unexpected".
  ENDOMEN.

  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	oe, ok := err.(*omenError)

	if !ok || oe.name != "missing" {
		t.Fatalf("expected missing OMEN, got %v", err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "private")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}

	for _, name := range []string{"OUTER", "TEMP"} {
		assertEphemeralRemoved(t, sigils, name)
	}

	for _, name := range []string{
		"FAILED",
		"WRONG_HANDLER",
		"UNREACHABLE",
		sicOmenTryMetaKey,
	} {
		if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
			t.Fatalf("unexpected binding: %s", name)
		}
	}
}

func TestEphemeralOmenNestedContext(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL OUTER BE "outer".

  OMEN "missing":
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".

      OMEN "different":
          LET SIGIL INNER_SUCCESS BE "yes".
      ENDOMEN.

      LET SIGIL FAILED BE MISSING_PROBE.
      LET SIGIL UNREACHABLE BE "unexpected".
  FALLS_TO_RUIN:
      LET SIGIL RECOVERED BE "yes".
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatalf("outer OMEN failed to recover: %v", err)
	}

	assertLifetimeValue(t, sigils, "RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "INNER_SUCCESS", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	for _, name := range []string{
		"OUTER",
		"TEMP",
		"FAILED",
		"UNREACHABLE",
	} {
		assertEphemeralRemoved(t, sigils, name)
	}

	if _, exists := fixtureLookupSigilEntry(sigils, sicOmenTryMetaKey); exists {
		t.Fatal("OMEN context marker leaked")
	}
}

func TestEphemeralOmenNestedMatchingRecovery(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL OUTER BE "outer".

  OMEN "missing":
      OMEN "missing":
          LET EPHEMERAL INVISIBLE SIGIL INNER BE "inner".
          LET SIGIL FAILED_INNER BE MISSING_INNER.
      FALLS_TO_RUIN:
          LET SIGIL INNER_RECOVERED BE "yes".
      ENDOMEN.

      LET SIGIL FAILED_OUTER BE MISSING_OUTER.
  FALLS_TO_RUIN:
      LET SIGIL RECOVERED BE "yes".
      LET SIGIL OBSERVED_OUTER BE OUTER.
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "INNER_RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")
	assertLifetimeValue(t, sigils, "OBSERVED_OUTER", "outer")

	if !isInvisibleSigil(sigils, "OBSERVED_OUTER") {
		t.Fatal("outer invisibility lost during nested recovery")
	}

	for _, name := range []string{
		"OUTER",
		"INNER",
		"FAILED_INNER",
		"FAILED_OUTER",
	} {
		assertEphemeralRemoved(t, sigils, name)
	}

	if _, exists := fixtureLookupSigilEntry(sigils, sicOmenTryMetaKey); exists {
		t.Fatal("OMEN context marker leaked")
	}
}

func TestEphemeralOmenNestedRecoveryFailure(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL OUTER BE "outer".

  OMEN "missing":
      OMEN "missing":
          LET EPHEMERAL INVISIBLE SIGIL INNER BE "inner".
          LET SIGIL FAILED_INNER BE MISSING_INNER.
      FALLS_TO_RUIN:
          LET EPHEMERAL INVISIBLE SIGIL RECOVERY_TEMP BE "recovery".
          LET SIGIL FAILED_RECOVERY BE MISSING_RECOVERY.
          LET SIGIL UNREACHABLE BE "unexpected".
      ENDOMEN.

      LET SIGIL AFTER_INNER BE "unexpected".
  FALLS_TO_RUIN:
      LET SIGIL RECOVERED BE "yes".
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	for _, name := range []string{
		"OUTER",
		"INNER",
		"RECOVERY_TEMP",
		"FAILED_INNER",
		"FAILED_RECOVERY",
		"UNREACHABLE",
		"AFTER_INNER",
	} {
		assertEphemeralRemoved(t, sigils, name)
	}

	if _, exists := fixtureLookupSigilEntry(sigils, sicOmenTryMetaKey); exists {
		t.Fatal("OMEN context marker leaked")
	}
}
