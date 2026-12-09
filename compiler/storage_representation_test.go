package compiler

import (
	"reflect"
	"strings"
	"testing"
)

func representationInteger(
	t *testing.T, raw string,
) sicInteger {
	t.Helper()

	value, err := parseInteger(raw)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func TestStorageRepresentationRawContinuity(t *testing.T) {
	cases := []string{
		"00042",
		"+00042",
		"-00042",
		"0",
		strings.Repeat("9", 2048),
	}

	for _, raw := range cases {
		sigils := fixtureNewSigilTable()
		fixtureWriteSigilEntry(sigils, "X", raw)

		before := fixtureBacking(sigils)["X"]

		got, err := getSigilInt(sigils, "X")
		if err != nil {
			t.Fatal(err)
		}

		expected := representationInteger(t, raw)

		if got.cmp(expected) != 0 {
			t.Fatal("raw numerical access changed identity")
		}

		if fixtureBacking(sigils)["X"] != before {
			t.Fatal("raw read changed backing representation")
		}

		text, exists := lookupSigilEntry(sigils, "X")
		if !exists || text != raw {
			t.Fatal("raw spelling changed")
		}

		if _, ok := lookupRetainedSigilInteger(
			sigils, "X",
		); ok {
			t.Fatal("raw read unexpectedly retained a value")
		}
	}
}

func TestStorageRepresentationIntegerContinuity(t *testing.T) {
	cases := []string{
		"0",
		"-1",
		"42",
		"9223372036854775807",
		"9223372036854775808",
		"-9223372036854775809",
		strings.Repeat("9", 2048),
	}

	for _, raw := range cases {
		sigils := fixtureNewSigilTable()
		value := representationInteger(t, raw)

		setSigilInt(sigils, "X", value)

		entry, exists := fixtureBacking(sigils)["X"]
		if !exists || entry.canonical == nil {
			t.Fatal("canonical value not retained")
		}

		if entry.raw != "" {
			t.Fatal("INTEGER assignment eagerly retained text")
		}

		if entry.canonical.kind != valueInteger {
			t.Fatal("incorrect canonical domain")
		}

		if entry.canonical.i.cmp(value) != 0 {
			t.Fatal("canonical payload mismatch")
		}

		got, err := getSigilInt(sigils, "X")
		if err != nil || got.cmp(value) != 0 {
			t.Fatal("retained INTEGER access failed")
		}

		text, exists := lookupSigilEntry(sigils, "X")
		if !exists || text != raw {
			t.Fatal("textual realization mismatch")
		}

		if fixtureBacking(sigils)["X"] != entry {
			t.Fatal("textual read mutated representation")
		}

		writeSigilEntry(sigils, "X", "00042")

		if fixtureBacking(sigils)["X"].canonical != nil {
			t.Fatal("obsolete canonical value survived replacement")
		}

		if fixtureBacking(sigils)["X"].raw != "00042" {
			t.Fatal("replacement spelling changed")
		}
	}
}

func TestStorageRepresentationRepeatedArithmetic(t *testing.T) {
	sigils := fixtureNewSigilTable()

	raw := strings.Repeat("9", 32)
	value := representationInteger(t, raw)

	setSigilInt(sigils, "X", value)

	original := fixtureBacking(sigils)["X"].canonical

	for i := 0; i < 16; i++ {
		current, err := getSigilInt(sigils, "X")
		if err != nil {
			t.Fatal(err)
		}

		next, err := current.add(integerFromInt64(1))
		if err != nil {
			t.Fatal(err)
		}

		setSigilInt(sigils, "X", next)

		if fixtureBacking(sigils)["X"].canonical == nil ||
			fixtureBacking(sigils)["X"].raw != "" {
			t.Fatal("arithmetic lost canonical representation")
		}
	}

	got, exists := fixtureLookupSigilEntry(sigils, "X")
	if !exists || got != "100000000000000000000000000000015" {
		t.Fatalf("incorrect final value: %q", got)
	}

	if original.i.String() != raw {
		t.Fatal("original canonical value mutated")
	}
}

func TestStorageRepresentationSnapshot(t *testing.T) {
	parent := fixtureNewSigilTable()

	value := representationInteger(
		t, "9007199254740993",
	)

	setSigilInt(parent, "X", value)
	fixtureWriteSigilEntry(parent, "Y", "00042")

	marker := sicInvisibleMetaPrefix + "X"
	fixtureWriteSigilEntry(parent, marker, "")

	original := fixtureBacking(parent)["X"]

	child := snapshotSigilEntries(parent)
	merged := fixtureNewSigilTable()

	copySigilEntries(merged, parent)

	for _, env := range []sigilTable{child, merged} {
		if fixtureBacking(env)["X"] != original {
			t.Fatal("copy lost retained identity")
		}

		if !reflect.DeepEqual(
			fixtureSnapshotSigilEntries(env),
			fixtureSnapshotSigilEntries(parent),
		) {
			t.Fatal("copy changed observable state")
		}

		writeSigilEntry(env, "X", "replacement")
		deleteSigilEntry(env, marker)
	}

	if fixtureBacking(parent)["X"] != original {
		t.Fatal("child replacement affected parent")
	}

	if _, exists := fixtureBacking(parent)[marker]; !exists {
		t.Fatal("child deletion affected parent marker")
	}
}

func TestStorageRepresentationRestoration(t *testing.T) {
	sigils := fixtureNewSigilTable()

	value := representationInteger(
		t, strings.Repeat("9", 256),
	)

	setSigilInt(sigils, "X", value)

	marker := sicInvisibleMetaPrefix + "X"
	fixtureWriteSigilEntry(sigils, marker, "")

	original := fixtureBacking(sigils)["X"]

	saved := captureSigilBinding(sigils, "X")

	writeSigilEntry(sigils, "X", "temporary")
	deleteSigilEntry(sigils, marker)

	restoreSigilBinding(sigils, "X", saved)

	if fixtureBacking(sigils)["X"] != original {
		t.Fatal("restoration lost canonical identity")
	}

	raw, exists := fixtureLookupSigilEntry(sigils, marker)
	if !exists || raw != "" {
		t.Fatal("restoration lost empty marker")
	}

	deleteSigilEntry(sigils, "X")

	if _, exists := fixtureBacking(sigils)["X"]; exists {
		t.Fatal("deleted binding survived")
	}

	if _, ok := lookupRetainedSigilInteger(
		sigils, "X",
	); ok {
		t.Fatal("deleted canonical identity survived")
	}
}

func TestStorageRepresentationPresence(t *testing.T) {
	sigils := fixtureNewSigilTable()

	if _, exists := lookupSigilEntry(sigils, "X"); exists {
		t.Fatal("missing binding reported present")
	}

	fixtureWriteSigilEntry(sigils, "X", "")

	if raw, exists := lookupSigilEntry(
		sigils, "X",
	); !exists || raw != "" {
		t.Fatal("empty binding lost presence")
	}

	setSigilInt(sigils, "X", integerFromInt64(0))

	if raw, exists := lookupSigilEntry(
		sigils, "X",
	); !exists || raw != "0" {
		t.Fatal("canonical zero lost identity")
	}

	if fixtureBacking(sigils)["X"].canonical == nil {
		t.Fatal("canonical zero not retained")
	}
}

func TestStorageRepresentationProtectedReplacement(t *testing.T) {
	sigils := fixtureNewSigilTable()

	marker := sicInvisibleMetaPrefix + "X"

	fixtureWriteSigilEntry(sigils, marker, "custom")

	setSigilInt(sigils, "X", integerFromInt64(42))

	if !isInvisibleSigil(sigils, "X") {
		t.Fatal("canonical assignment removed protection")
	}

	writeSigilEntry(sigils, "X", "replacement")

	if !isInvisibleSigil(sigils, "X") {
		t.Fatal("raw replacement removed protection")
	}

	raw, exists := fixtureLookupSigilEntry(sigils, marker)
	if !exists || raw != "custom" {
		t.Fatal("replacement changed marker payload")
	}
}
