package compiler

import "testing"

func runEphemeralLifetimeSource(
	t *testing.T,
	body string,
	sigils sigilTable,
	frames ...map[string]bool,
) (string, error) {
	t.Helper()

	src := `LANGUAGE "SIC 1.0".
SCROLL ephemeral_lifetime_test
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
` + body + `
ENDWORK.
`

	lx := NewLexer(src, "ephemeral_lifetime_test.sic")
	p := NewParser(lx)
	prog := p.ParseProgram()
	if len(frames) > 0 {
		prog = ownershipProgramView(prog, frames[0])
	}

	if errs := p.Errors(); len(errs) != 0 {
		t.Fatalf("parse errors: %v", errs)
	}

	if len(prog.Works) != 1 {
		t.Fatalf("expected one WORK, got %d", len(prog.Works))
	}

	work := prog.Works[0]

	if work.Name != "MAIN" {
		t.Fatalf("expected MAIN, got %q", work.Name)
	}

	return execWork(prog, work, sigils, true)
}

func assertEphemeralRemoved(
	t *testing.T,
	sigils sigilTable,
	name string,
) {
	t.Helper()

	if _, exists := fixtureLookupSigilEntry(sigils, name); exists {
		t.Errorf("EPHEMERAL binding %q survived scope exit", name)
	}

	if _, exists := fixtureLookupSigilEntry(sigils, sicInvisibleMetaPrefix+name); exists {
		t.Errorf("invisibility metadata for %q survived scope exit", name)
	}
}

func assertLifetimeValue(
	t *testing.T,
	sigils sigilTable,
	name string,
	want string,
) {
	t.Helper()

	got, exists := fixtureLookupSigilEntry(sigils, name)

	if !exists {
		t.Fatalf("expected binding %q to exist", name)
	}

	if got != want {
		t.Fatalf("binding %q = %q, want %q", name, got, want)
	}
}

func TestEphemeralLifetimeDirect(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  EPHEMERAL SIGIL TEMP BE "temporary".
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralLifetimeLet(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL SIGIL TEMP BE "temporary".
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "temporary")
	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralLifetimeExplicitInvisible(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  LET EPHEMERAL INVISIBLE SIGIL TEMP BE "private".
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "OBSERVED", "private")

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}

	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralLifetimeDerivedInvisible(t *testing.T) {
	sigils := fixtureNewSigilTable()

	_, err := runEphemeralLifetimeSource(t, `
  INVISIBLE SIGIL SOURCE BE "private".
  EPHEMERAL SIGIL TEMP BE SOURCE.
  LET SIGIL OBSERVED BE TEMP.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "SOURCE", "private")
	assertLifetimeValue(t, sigils, "OBSERVED", "private")

	if !isInvisibleSigil(sigils, "SOURCE") {
		t.Fatal("source lost invisibility")
	}

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived binding lost invisibility")
	}

	assertEphemeralRemoved(t, sigils, "TEMP")
}

func TestEphemeralLifetimePersistentControl(t *testing.T) {
	sigils := fixtureSigilTableFromEntries(map[string]string{
		"EXISTING": "original",
	})

	_, err := runEphemeralLifetimeSource(t, `
  LET SIGIL PERSISTENT BE "retained".
  INVISIBLE SIGIL PRIVATE BE "retained_private".
  EPHEMERAL SIGIL TEMP BE "temporary".
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	assertLifetimeValue(t, sigils, "EXISTING", "original")
	assertLifetimeValue(t, sigils, "PERSISTENT", "retained")
	assertLifetimeValue(t, sigils, "PRIVATE", "retained_private")

	if !isInvisibleSigil(sigils, "PRIVATE") {
		t.Fatal("persistent invisible binding lost metadata")
	}

	assertEphemeralRemoved(t, sigils, "TEMP")
}
