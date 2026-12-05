package compiler

import "testing"

func assertRaisedOmen(t *testing.T, err error, name string) {
	t.Helper()

	oe, ok := err.(*omenError)
	if !ok || oe.name != name {
		t.Fatalf("expected OMEN %q, got %v", name, err)
	}
}

func TestOmenPropagationUnhandledRaise(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET SIGIL COMPLETED BE "yes".
  LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".

  RAISE OMEN "explicit_failure".

  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	assertRaisedOmen(t, err, "explicit_failure")
	assertLifetimeValue(t, sigils, "COMPLETED", "yes")
	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}

func TestOmenPropagationMatchingRaise(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "GOLD", "100")

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "explicit_failure":
      LET SIGIL GOLD BE 150.
      LET EPHEMERAL SIGIL TEMP BE "temporary".

      RAISE OMEN "explicit_failure".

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
	assertLifetimeValue(t, sigils, "OBSERVED", "150")
	assertLifetimeValue(t, sigils, "RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}

func TestOmenPropagationUnmatchedRaise(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "different":
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".

      RAISE OMEN "explicit_failure".

      LET SIGIL UNREACHABLE BE "unexpected".
  FALLS_TO_RUIN:
      LET SIGIL WRONG_HANDLER BE "unexpected".
  ENDOMEN.

  LET SIGIL AFTER_OMEN BE "unexpected".
`, sigils)

	assertRaisedOmen(t, err, "explicit_failure")

	for _, name := range []string{
		"TEMP",
		"UNREACHABLE",
		"WRONG_HANDLER",
		"AFTER_OMEN",
	} {
		assertEphemeralRemoved(t, sigils, name)
	}
}

func TestOmenPropagationHandlerlessRaise(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "explicit_failure":
      LET SIGIL COMPLETED BE "yes".
      LET EPHEMERAL SIGIL TEMP BE "temporary".

      RAISE OMEN "explicit_failure".
  ENDOMEN.

  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	assertRaisedOmen(t, err, "explicit_failure")
	assertLifetimeValue(t, sigils, "COMPLETED", "yes")
	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}

func TestOmenPropagationHandlerlessRuntimeFailure(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "missing":
      LET SIGIL COMPLETED BE "yes".
      LET EPHEMERAL SIGIL TEMP BE "temporary".
      LET SIGIL FAILED BE MISSING_PROBE.
  ENDOMEN.

  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	assertRaisedOmen(t, err, "missing")
	assertLifetimeValue(t, sigils, "COMPLETED", "yes")

	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "FAILED")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}

func TestOmenPropagationNearestHandler(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "explicit_failure":
      OMEN "explicit_failure":
          RAISE OMEN "explicit_failure".
          LET SIGIL UNREACHABLE BE "unexpected".
      FALLS_TO_RUIN:
          LET SIGIL INNER_RECOVERED BE "yes".
      ENDOMEN.

      LET SIGIL INNER_CONTINUED BE "yes".
  FALLS_TO_RUIN:
      LET SIGIL WRONG_HANDLER BE "unexpected".
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "INNER_RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "INNER_CONTINUED", "yes")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
	assertEphemeralRemoved(t, sigils, "WRONG_HANDLER")
}

func TestOmenPropagationOuterHandler(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "explicit_failure":
      OMEN "different":
          LET EPHEMERAL SIGIL TEMP BE "temporary".

          RAISE OMEN "explicit_failure".
      FALLS_TO_RUIN:
          LET SIGIL WRONG_HANDLER BE "unexpected".
      ENDOMEN.

      LET SIGIL UNREACHABLE BE "unexpected".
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

	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "WRONG_HANDLER")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}

func TestOmenPropagationRecoveryRaise(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  OMEN "explicit_failure":
      OMEN "missing":
          LET SIGIL FAILED BE MISSING_PROBE.
      FALLS_TO_RUIN:
          LET EPHEMERAL INVISIBLE SIGIL TARGET BE "recovery".
          LET SIGIL INNER_RECOVERED BE "yes".

          RAISE OMEN "explicit_failure".

          LET SIGIL UNREACHABLE BE "unexpected".
      ENDOMEN.

      LET SIGIL AFTER_INNER BE "unexpected".
  FALLS_TO_RUIN:
      LET SIGIL RECOVERED BE "yes".
      LET SIGIL OBSERVED BE TARGET.
  ENDOMEN.

  LET SIGIL CONTINUED BE "yes".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "INNER_RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "RECOVERED", "yes")
	assertLifetimeValue(t, sigils, "OBSERVED", "original")
	assertLifetimeValue(t, sigils, "TARGET", "original")
	assertLifetimeValue(t, sigils, "CONTINUED", "yes")

	if isInvisibleSigil(sigils, "TARGET") ||
		isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("recovery shadow escaped its lifetime owner")
	}

	assertEphemeralRemoved(t, sigils, "FAILED")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
	assertEphemeralRemoved(t, sigils, "AFTER_INNER")

	if _, exists := fixtureLookupSigilEntry(sigils, sicOmenTryMetaKey); exists {
		t.Fatal("OMEN context marker leaked")
	}
}
