package compiler

import "testing"

func TestOmenStatePreservesOrdinaryMutation(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "GOLD", "100")

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      LET SIGIL GOLD BE 150.
      LET SIGIL CREATED BE "completed".
      LET SIGIL FAILED BE MISSING_PROBE.
      LET SIGIL UNREACHABLE BE "unexpected".
  FALLS_TO_RUIN:
      LET SIGIL RECOVERED BE "yes".
      LET SIGIL OBSERVED BE GOLD.
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "GOLD", "150")
	assertLifetimeValue(t, sigils, "CREATED", "completed")
	assertLifetimeValue(t, sigils, "OBSERVED", "150")
	assertLifetimeValue(t, sigils, "RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	assertEphemeralRemoved(t, sigils, "FAILED")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}

func TestOmenStatePreservesDerivedInvisibility(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".
      LET SIGIL DERIVED BE TEMP.
      LET SIGIL FAILED BE MISSING_PROBE.
  FALLS_TO_RUIN:
      LET SIGIL OBSERVED BE DERIVED.
  ENDOMEN.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "DERIVED", "private")
	assertLifetimeValue(t, sigils, "OBSERVED", "private")

	if !isInvisibleSigil(sigils, "DERIVED") {
		t.Fatal("failure recovery lost derived invisibility")
	}

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("handler lost derived invisibility")
	}

	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "FAILED")
}

func TestOmenStateRestoresShadowedBinding(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      LET EPHEMERAL INVISIBLE SIGIL TARGET BE "temporary".
      LET SIGIL OBSERVED_PRIVATE BE TARGET.
      LET SIGIL FAILED BE MISSING_PROBE.
  FALLS_TO_RUIN:
      LET SIGIL OBSERVED_PUBLIC BE TARGET.
  ENDOMEN.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "TARGET", "original")
	assertLifetimeValue(t, sigils, "OBSERVED_PRIVATE", "temporary")
	assertLifetimeValue(t, sigils, "OBSERVED_PUBLIC", "original")

	if !isInvisibleSigil(sigils, "OBSERVED_PRIVATE") {
		t.Fatal("private derived binding lost invisibility")
	}

	if isInvisibleSigil(sigils, "TARGET") ||
		isInvisibleSigil(sigils, "OBSERVED_PUBLIC") {
		t.Fatal("temporary visibility contaminated predecessor")
	}

	assertEphemeralRemoved(t, sigils, "FAILED")
}

func TestOmenStateSuccessfulBodyCleanup(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "GOLD", "100")
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      LET SIGIL GOLD BE 150.
      LET EPHEMERAL SIGIL TARGET BE "temporary".
      LET SIGIL OBSERVED BE TARGET.
  FALLS_TO_RUIN:
      LET SIGIL WRONG_HANDLER BE "unexpected".
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "GOLD", "150")
	assertLifetimeValue(t, sigils, "TARGET", "original")
	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	assertEphemeralRemoved(t, sigils, "WRONG_HANDLER")
}
