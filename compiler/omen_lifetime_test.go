package compiler

import "testing"

func TestOmenLifetimeRecoveryInheritance(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      LET EPHEMERAL SIGIL PROTECTED BE "temporary".
      LET SIGIL FAILED BE MISSING_PROBE.
  FALLS_TO_RUIN:
      LET EPHEMERAL SIGIL RECOVERY BE "recovered".
  ENDOMEN.

  LET SIGIL OBSERVED BE RECOVERY.
  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "recovered")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	assertEphemeralRemoved(t, sigils, "PROTECTED")
	assertEphemeralRemoved(t, sigils, "RECOVERY")
	assertEphemeralRemoved(t, sigils, "FAILED")
}

func TestOmenLifetimeRecoveryInvisible(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      LET SIGIL FAILED BE MISSING_PROBE.
  FALLS_TO_RUIN:
      LET EPHEMERAL INVISIBLE SIGIL RECOVERY BE "private".
  ENDOMEN.

  LET SIGIL OBSERVED BE RECOVERY.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "private")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("recovery binding lost derived invisibility")
	}

	assertEphemeralRemoved(t, sigils, "RECOVERY")
}

func TestOmenLifetimeRecoveryShadowing(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      LET SIGIL FAILED BE MISSING_PROBE.
  FALLS_TO_RUIN:
      LET EPHEMERAL INVISIBLE SIGIL TARGET BE "recovery".
  ENDOMEN.

  LET SIGIL OBSERVED BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "recovery")
	assertLifetimeValue(t, sigils, "TARGET", "original")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("recovery shadow lost invisibility")
	}

	if isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("recovery contaminated predecessor visibility")
	}
}

func TestOmenLifetimeExplicitBlockOwnership(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL:
      OMEN "missing":
          LET SIGIL FAILED BE MISSING_PROBE.
      FALLS_TO_RUIN:
          LET EPHEMERAL INVISIBLE SIGIL TARGET BE "recovery".
      ENDOMEN.

      LET SIGIL OBSERVED_INSIDE BE TARGET.
  END EPHEMERAL.

  LET SIGIL OBSERVED_OUTSIDE BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED_INSIDE", "recovery")
	assertLifetimeValue(t, sigils, "OBSERVED_OUTSIDE", "original")
	assertLifetimeValue(t, sigils, "TARGET", "original")

	if !isInvisibleSigil(sigils, "OBSERVED_INSIDE") {
		t.Fatal("inner observation lost invisibility")
	}

	if isInvisibleSigil(sigils, "OBSERVED_OUTSIDE") ||
		isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("recovery visibility escaped owning block")
	}
}

func TestOmenLifetimeNestedOwnership(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      OMEN "missing":
          LET SIGIL FAILED_INNER BE MISSING_INNER.
      FALLS_TO_RUIN:
          LET EPHEMERAL INVISIBLE SIGIL TARGET BE "recovery".
      ENDOMEN.

      LET SIGIL OBSERVED_INNER BE TARGET.
      LET SIGIL FAILED_OUTER BE MISSING_OUTER.
  FALLS_TO_RUIN:
      LET SIGIL OBSERVED_OUTER BE TARGET.
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED_INNER", "recovery")
	assertLifetimeValue(t, sigils, "OBSERVED_OUTER", "original")
	assertLifetimeValue(t, sigils, "TARGET", "original")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	if !isInvisibleSigil(sigils, "OBSERVED_INNER") {
		t.Fatal("nested recovery lost invisibility")
	}

	if isInvisibleSigil(sigils, "OBSERVED_OUTER") ||
		isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("nested recovery escaped its lifetime owner")
	}

	assertEphemeralRemoved(t, sigils, "FAILED_INNER")
	assertEphemeralRemoved(t, sigils, "FAILED_OUTER")

	if _, exists := fixtureLookupSigilEntry(sigils, sicOmenTryMetaKey); exists {
		t.Fatal("OMEN context marker leaked")
	}
}
