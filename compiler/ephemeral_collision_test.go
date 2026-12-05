package compiler

import (
	"strings"
	"testing"
)

func TestEphemeralCollisionLetRestore(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE "temporary".
  LET SIGIL OBSERVED BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertLifetimeValue(t, sigils, "TARGET", "original")

	if isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("original public binding became invisible")
	}
}

func TestEphemeralCollisionDirectRestore(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL SIGIL TARGET BE "temporary".
  LET SIGIL OBSERVED BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertLifetimeValue(t, sigils, "TARGET", "original")
}

func TestEphemeralCollisionNestedRestore(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE "outer".

  EPHEMERAL:
      LET EPHEMERAL SIGIL TARGET BE "inner".
      LET SIGIL OBSERVED_INNER BE TARGET.
  END EPHEMERAL.

  LET SIGIL OBSERVED_OUTER BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED_INNER", "inner")
	assertLifetimeValue(t, sigils, "OBSERVED_OUTER", "outer")
	assertLifetimeValue(t, sigils, "TARGET", "original")
}

func TestEphemeralCollisionInvisibleRestore(t *testing.T) {
	sigils := fixtureNewSigilTable()
	setSigilInvisible(sigils, "TARGET", "original_private")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE "temporary".
  LET SIGIL OBSERVED BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertLifetimeValue(t, sigils, "TARGET", "original_private")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("shadowing implicitly cleared invisibility")
	}

	if !isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("original invisibility was not restored")
	}
}

func TestEphemeralCollisionPublicRestore(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL:
      LET EPHEMERAL INVISIBLE SIGIL TARGET BE "private".
      LET SIGIL OBSERVED_PRIVATE BE TARGET.
  END EPHEMERAL.

  LET SIGIL OBSERVED_PUBLIC BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "TARGET", "original")
	assertLifetimeValue(t, sigils, "OBSERVED_PRIVATE", "private")
	assertLifetimeValue(t, sigils, "OBSERVED_PUBLIC", "original")

	if !isInvisibleSigil(sigils, "OBSERVED_PRIVATE") {
		t.Fatal("private derived binding lost invisibility")
	}

	if isInvisibleSigil(sigils, "TARGET") ||
		isInvisibleSigil(sigils, "OBSERVED_PUBLIC") {
		t.Fatal("temporary invisibility contaminated original binding")
	}
}

func TestEphemeralCollisionRepeatedDeclaration(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE "first".
  LET SIGIL OBSERVED_FIRST BE TARGET.

  EPHEMERAL SIGIL TARGET BE "second".
  LET SIGIL OBSERVED_SECOND BE TARGET.

  LET EPHEMERAL INVISIBLE SIGIL TARGET BE "third".
  LET SIGIL OBSERVED_THIRD BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED_FIRST", "first")
	assertLifetimeValue(t, sigils, "OBSERVED_SECOND", "second")
	assertLifetimeValue(t, sigils, "OBSERVED_THIRD", "third")
	assertLifetimeValue(t, sigils, "TARGET", "original")

	if !isInvisibleSigil(sigils, "OBSERVED_THIRD") {
		t.Fatal("third binding lost invisibility")
	}

	if isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("original visibility was not restored")
	}
}

func TestEphemeralCollisionErrorRestore(t *testing.T) {
	sigils := fixtureNewSigilTable()
	setSigilInvisible(sigils, "TARGET", "original_private")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE "temporary".
  LET SIGIL OBSERVED BE TARGET.
  LET SIGIL FAILED BE MISSING_PROBE.
  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	if err == nil ||
		!strings.Contains(err.Error(), "unknown SIGIL MISSING_PROBE") {
		t.Fatalf("unexpected runtime result: %v", err)
	}

	assertLifetimeValue(t, sigils, "TARGET", "original_private")
	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")

	if !isInvisibleSigil(sigils, "TARGET") ||
		!isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("exceptional cleanup lost invisibility")
	}

	assertEphemeralRemoved(t, sigils, "FAILED")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}

func TestEphemeralCollisionReturnRestore(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	answer, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE "temporary".
  SEND BACK TARGET.
  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	if answer != "temporary" {
		t.Fatalf("unexpected answer: %q", answer)
	}

	assertLifetimeValue(t, sigils, "TARGET", "original")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}

func TestEphemeralCollisionInheritedScope(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  IF 1 EQUALS 1 THEN:
      LET EPHEMERAL SIGIL TARGET BE "temporary".
  END.

  LET SIGIL OBSERVED BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertLifetimeValue(t, sigils, "TARGET", "original")
}

func TestEphemeralCollisionFailedInitializer(t *testing.T) {
	sigils := fixtureNewSigilTable()
	setSigilInvisible(sigils, "TARGET", "original_private")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE MISSING_PROBE.
`, sigils)

	if err == nil ||
		!strings.Contains(err.Error(), "unknown SIGIL MISSING_PROBE") {
		t.Fatalf("unexpected runtime result: %v", err)
	}

	assertLifetimeValue(t, sigils, "TARGET", "original_private")

	if !isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("failed initializer damaged original metadata")
	}
}

func TestEphemeralCollisionEmptyPredecessor(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL TARGET BE "temporary".
  LET SIGIL OBSERVED BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "TARGET", "")
	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")

	if isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("empty predecessor acquired temporary invisibility")
	}

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}
}

func TestEphemeralCollisionRepeatedNewBinding(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE "first".
  EPHEMERAL SIGIL TARGET BE "second".
  LET EPHEMERAL INVISIBLE SIGIL TARGET BE "third".
  LET SIGIL OBSERVED BE TARGET.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "third")
	assertEphemeralRemoved(t, sigils, "TARGET")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}
}

func TestEphemeralCollisionDirectFailedInitializer(t *testing.T) {
	sigils := fixtureNewSigilTable()
	setSigilInvisible(sigils, "TARGET", "original_private")

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL SIGIL TARGET BE MISSING_PROBE.
`, sigils)

	if err == nil ||
		!strings.Contains(err.Error(), "unknown SIGIL MISSING_PROBE") {
		t.Fatalf("unexpected runtime result: %v", err)
	}

	assertLifetimeValue(t, sigils, "TARGET", "original_private")

	if !isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("failed direct initializer damaged visibility")
	}
}

func TestEphemeralCollisionNestedErrorRestore(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "TARGET", "original")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TARGET BE "outer".

  EPHEMERAL:
      LET EPHEMERAL INVISIBLE SIGIL TARGET BE "inner".
      LET SIGIL OBSERVED BE TARGET.
      LET SIGIL FAILED BE MISSING_PROBE.
  END EPHEMERAL.

  LET SIGIL UNREACHABLE BE "unexpected".
`, sigils)

	if err == nil ||
		!strings.Contains(err.Error(), "unknown SIGIL MISSING_PROBE") {
		t.Fatalf("unexpected runtime result: %v", err)
	}

	assertLifetimeValue(t, sigils, "TARGET", "original")
	assertLifetimeValue(t, sigils, "OBSERVED", "inner")

	if isInvisibleSigil(sigils, "TARGET") {
		t.Fatal("nested failure contaminated predecessor visibility")
	}

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("nested failure lost derived invisibility")
	}

	assertEphemeralRemoved(t, sigils, "FAILED")
	assertEphemeralRemoved(t, sigils, "UNREACHABLE")
}
