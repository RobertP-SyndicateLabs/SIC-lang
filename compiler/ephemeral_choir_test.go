package compiler

import (
	"strings"
	"testing"
)

func TestEphemeralChoirBindChantLifetime(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  CHOIR:
  BIND_CHANT:
      EPHEMERAL SIGIL TEMP BE "chant_value".
  ENDCHOIR.
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "chant_value")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralChoirBindChantInvisible(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  CHOIR:
  BIND_CHANT:
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private_chant".
  ENDCHOIR.
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "private_chant")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("BIND_CHANT derived binding lost invisibility")
	}

	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralChoirBindChantNestedScope(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL SIGIL OUTER BE "outer_value".
  EPHEMERAL:
      CHOIR:
      BIND_CHANT:
          LET EPHEMERAL INVISIBLE SIGIL INNER BE "inner_value".
      ENDCHOIR.
      LET SIGIL OBSERVED_INNER BE INNER.
  END EPHEMERAL.
  LET SIGIL OBSERVED_OUTER BE OUTER.
  LET SIGIL UNEXPECTED BE INNER.
`, sigils)

	if err == nil {
		t.Fatal("INNER survived its enclosing EPHEMERAL block")
	}

	if !strings.Contains(err.Error(), "unknown SIGIL INNER") {
		t.Fatalf("unexpected error: %v", err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED_INNER", "inner_value")
	assertLifetimeValue(t, sigils, "OBSERVED_OUTER", "outer_value")

	if !isInvisibleSigil(sigils, "OBSERVED_INNER") {
		t.Fatal("derived inner binding lost invisibility")
	}

	assertEphemeralRemoved(t, sigils, "INNER")
	assertEphemeralRemoved(t, sigils, "OUTER")

	if _, exists := fixtureLookupSigilEntry(sigils, "UNEXPECTED"); exists {
		t.Fatal("assignment from expired INNER succeeded")
	}
}

func TestEphemeralChoirBindChantPersistentControl(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "EXISTING", "original")

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL SIGIL OUTER BE "outer_value".
  CHOIR:
  BIND_CHANT:
      LET SIGIL PERSISTENT BE "retained".
      INVISIBLE SIGIL PRIVATE BE "private_retained".
      EPHEMERAL SIGIL TEMP BE "temporary".
  ENDCHOIR.
  LET SIGIL OBSERVED_OUTER BE OUTER.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "EXISTING", "original")
	assertLifetimeValue(t, sigils, "PERSISTENT", "retained")
	assertLifetimeValue(t, sigils, "PRIVATE", "private_retained")
	assertLifetimeValue(t, sigils, "OBSERVED_OUTER", "outer_value")

	if !isInvisibleSigil(sigils, "PRIVATE") {
		t.Fatal("persistent invisible binding lost metadata")
	}

	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "OUTER")
}

func TestEphemeralChoirBindChantErrorCleanup(t *testing.T) {
	sigils := fixtureNewSigilTable()
	fixtureWriteSigilEntry(sigils, "EXISTING", "original")

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL OUTER BE "outer_value".
  CHOIR:
  BIND_CHANT:
      LET EPHEMERAL INVISIBLE SIGIL TEMP BE "chant_value".
      LET SIGIL OBSERVED BE TEMP.
      LET SIGIL UNEXPECTED BE MISSING_PROBE.
  ENDCHOIR.
  LET SIGIL AFTER_CHOIR BE "unexpected".
`, sigils)

	if err == nil {
		t.Fatal("expected runtime error in BIND_CHANT")
	}

	if !strings.Contains(err.Error(), "unknown SIGIL MISSING_PROBE") {
		t.Fatalf("unexpected error: %v", err)
	}

	assertLifetimeValue(t, sigils, "EXISTING", "original")
	assertLifetimeValue(t, sigils, "OBSERVED", "chant_value")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility on error")
	}

	assertEphemeralRemoved(t, sigils, "TEMP")
	assertEphemeralRemoved(t, sigils, "OUTER")

	for _, name := range []string{"UNEXPECTED", "AFTER_CHOIR"} {
		if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
			t.Fatalf("unexpected binding after error: %s", name)
		}
	}
}

func TestEphemeralChoirWorkerIsolation(t *testing.T) {
	source := `
LANGUAGE "SIC 1.0".
SCROLL ephemeral_choir_worker_test
MODE CHANT.

WORK TASK WITH SIGIL ARG AS TEXT:
    EPHEMERAL SIGIL SHARED BE ARG.
    LET EPHEMERAL INVISIBLE SIGIL WORKER_PRIVATE BE "worker_secret".
    LET SIGIL WORKER_ONLY BE ARG.
ENDWORK.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    LET SIGIL SHARED BE "parent_value".
    EPHEMERAL SIGIL OUTER BE "outer_value".

    CHOIR:
        SUMMON WORK TASK WITH SIGIL "A".
        SUMMON WORK TASK WITH SIGIL "B".
        SUMMON WORK TASK WITH SIGIL "C".
    BIND_CHANT:
        LET SIGIL OBSERVED_SHARED BE SHARED.
        LET SIGIL OBSERVED_OUTER BE OUTER.
        LET EPHEMERAL INVISIBLE SIGIL CHANT_TEMP BE "chant_value".
    ENDCHOIR.

    LET SIGIL OBSERVED_CHANT BE CHANT_TEMP.
ENDWORK.
`

	lexer := NewLexer(source, "ephemeral_choir_worker_test.sic")
	parser := NewParser(lexer)
	prog := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatalf("parser errors: %v", parser.Errors())
	}

	var mainWork *WorkDecl

	for _, work := range prog.Works {
		if work.Name == "MAIN" {
			mainWork = work
			break
		}
	}

	if mainWork == nil {
		t.Fatal("MAIN WORK not found")
	}

	sigils := fixtureNewSigilTable()

	_, err := execWork(prog, mainWork, sigils, true)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "SHARED", "parent_value")
	assertLifetimeValue(t, sigils, "OBSERVED_SHARED", "parent_value")
	assertLifetimeValue(t, sigils, "OBSERVED_OUTER", "outer_value")
	assertLifetimeValue(t, sigils, "OBSERVED_CHANT", "chant_value")

	if isInvisibleSigil(sigils, "SHARED") {
		t.Fatal("worker affected parent visibility")
	}

	if !isInvisibleSigil(sigils, "OBSERVED_CHANT") {
		t.Fatal("BIND_CHANT derived binding lost invisibility")
	}

	for _, name := range []string{
		"OUTER",
		"CHANT_TEMP",
		"WORKER_PRIVATE",
		"WORKER_ONLY",
	} {
		assertEphemeralRemoved(t, sigils, name)
	}
}
