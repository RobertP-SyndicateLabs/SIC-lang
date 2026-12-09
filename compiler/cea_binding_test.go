package compiler

import "testing"

func TestCEABindingPreserve(t *testing.T) {
	for _, initial := range []string{"", "1", "original-marker"} {
		env := fixtureNewSigilTable()

		fixtureWriteSigilEntry(
			env, sicInvisibleMetaPrefix+"value", initial,
		)

		before := fixtureBacking(env)[sicInvisibleMetaPrefix+"value"]

		storeSigilBinding(
			env, "value", sigilEntry{raw: " 00042 "}, false,
		)

		after, exists := fixtureBacking(env)[sicInvisibleMetaPrefix+"value"]
		if !exists || after != before {
			t.Fatal("existing marker changed or disappeared")
		}

		got, ok := fixtureLookupSigilEntry(env, "value")

		if !ok || got != " 00042 " {
			t.Fatal("raw payload changed")
		}
	}
}

func TestCEABindingProtect(t *testing.T) {
	env := fixtureNewSigilTable()

	storeSigilBinding(
		env, "value", sigilEntry{raw: ""}, true,
	)

	if got, ok := fixtureLookupSigilEntry(env, "value"); !ok || got != "" {
		t.Fatal("empty payload lost")
	}

	if got, ok := fixtureLookupSigilEntry(
		env, sicInvisibleMetaPrefix+"value",
	); !ok || got != "1" {
		t.Fatal("protection marker not established")
	}

	storeSigilBinding(
		env, "value", sigilEntry{raw: "replacement"}, false,
	)

	if got, ok := fixtureLookupSigilEntry(
		env, sicInvisibleMetaPrefix+"value",
	); !ok || got != "1" {
		t.Fatal("ordinary replacement cleared protection")
	}
}

func TestCEABindingPublic(t *testing.T) {
	env := fixtureNewSigilTable()

	storeSigilBinding(
		env, "value", sigilEntry{raw: "PUBLIC"}, false,
	)

	if _, ok := fixtureBacking(env)[sicInvisibleMetaPrefix+"value"]; ok {
		t.Fatal("ordinary assignment introduced protection")
	}

	if fixtureCountSigilEntries(env) != 1 {
		t.Fatal("unexpected additional bindings")
	}
}

func TestCEABindingRetainedIdentity(t *testing.T) {
	env := fixtureNewSigilTable()

	number, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	retained := valueFromInteger(number)

	entry := sigilEntry{canonical: &retained}

	storeSigilBinding(env, "value", entry, true)

	if fixtureBacking(env)["value"] != entry {
		t.Fatal("retained identity lost")
	}

	snapshot := captureSigilBinding(env, "value")

	storeSigilBinding(
		env, "value", sigilEntry{raw: "TEMPORARY"}, false,
	)

	restoreSigilBinding(env, "value", snapshot)

	if fixtureBacking(env)["value"] != entry {
		t.Fatal("restoration lost retained identity")
	}

	if got, ok := fixtureLookupSigilEntry(
		env, sicInvisibleMetaPrefix+"value",
	); !ok || got != "1" {
		t.Fatal("restoration lost visibility")
	}
}

func TestCEABindingEmptyName(t *testing.T) {
	env := fixtureNewSigilTable()

	setSigilInvisible(env, "", "value")

	if got, ok := fixtureLookupSigilEntry(env, ""); !ok || got != "value" {
		t.Fatal("historical empty-name assignment changed")
	}

	if _, ok := fixtureBacking(env)[sicInvisibleMetaPrefix]; ok {
		t.Fatal("unexpected empty-name visibility marker")
	}

	setRequestSigil(env, "", "ignored")

	if got, _ := fixtureLookupSigilEntry(env, ""); got != "value" {
		t.Fatal("request empty-name guard changed")
	}
}

func TestCEABindingNil(t *testing.T) {
	var env sigilTable

	// Request establishment historically ignores nil.
	setRequestSigil(env, "value", "ignored")

	// Ordinary assignment historically panics on nil.
	defer func() {
		if recover() == nil {
			t.Fatal("nil mutation did not panic")
		}
	}()

	storeSigilBinding(
		env, "value", sigilEntry{raw: "unexpected"}, true,
	)
}

// Preserve exact retained marker representation, not
// merely its rendered text or presence.
func TestCEABindingRetainedMarker(t *testing.T) {
	env := fixtureNewSigilTable()

	number, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	retained := valueFromInteger(number)
	marker := sigilEntry{canonical: &retained}
	key := sicInvisibleMetaPrefix + "value"

	fixtureBacking(env)[key] = marker

	storeSigilBinding(
		env, "value", sigilEntry{raw: "ordinary"}, false,
	)

	got, exists := fixtureBacking(env)[key]

	if !exists || got != marker {
		t.Fatal("exact retained marker was not preserved")
	}

	snapshot := captureSigilBinding(env, "value")

	storeSigilBinding(
		env, "value", sigilEntry{raw: "protected"}, true,
	)

	got, exists = fixtureBacking(env)[key]

	if !exists || got != (sigilEntry{raw: "1"}) {
		t.Fatal("explicit protection did not establish historical marker")
	}

	restoreSigilBinding(env, "value", snapshot)

	got, exists = fixtureBacking(env)[key]

	if !exists || got != marker {
		t.Fatal("exact retained predecessor marker was not restored")
	}
}

func TestCEABindingAbsentPredecessor(t *testing.T) {
	env := fixtureNewSigilTable()

	snapshot := captureSigilBinding(env, "value")

	storeSigilBinding(
		env, "value", sigilEntry{raw: ""}, true,
	)

	restoreSigilBinding(env, "value", snapshot)

	if _, exists := fixtureBacking(env)["value"]; exists {
		t.Fatal("absent predecessor payload became present")
	}

	if _, exists := fixtureBacking(env)[sicInvisibleMetaPrefix+"value"]; exists {
		t.Fatal("absent predecessor marker became present")
	}
}

// Independent environments may retain the same immutable
// computational representation without sharing mutable bindings.
func TestCEABindingIndependentTransfer(t *testing.T) {
	parent := fixtureNewSigilTable()
	child := fixtureNewSigilTable()

	number, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	retained := valueFromInteger(number)
	entry := sigilEntry{canonical: &retained}

	storeSigilBinding(parent, "source", entry, true)
	storeSigilBinding(child, "parameter", entry, true)

	got, exists := fixtureBacking(child)["parameter"]

	if !exists || got != entry {
		t.Fatal("transferred retained identity changed")
	}

	if got, exists := fixtureBacking(child)[sicInvisibleMetaPrefix+"parameter"]; !exists || got != (sigilEntry{raw: "1"}) {
		t.Fatal("transferred protection missing")
	}

	storeSigilBinding(
		child, "parameter", sigilEntry{raw: "local"}, false,
	)

	got, exists = fixtureBacking(parent)["source"]

	if !exists || got != entry {
		t.Fatal("child replacement changed parent binding")
	}

	if got, exists := fixtureBacking(parent)[sicInvisibleMetaPrefix+"source"]; !exists || got != (sigilEntry{raw: "1"}) {
		t.Fatal("child replacement changed parent protection")
	}
}
