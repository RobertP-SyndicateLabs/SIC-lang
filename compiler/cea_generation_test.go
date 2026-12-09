package compiler

import (
	"reflect"
	"sync"
	"testing"
)

func TestCEAGenerationInvalidation(t *testing.T) {
	parent := newSigilTable()

	writeSigilEntry(parent, "value", "INITIAL")

	initial := captureSigilBinding(parent, "value")

	generation := acquireVisibleGeneration(parent)

	if generation != acquireVisibleGeneration(parent) {
		t.Fatal("unchanged generation not reused")
	}

	require := func(
		expected map[string]sigilEntry,
	) {
		t.Helper()

		child := visibleSnapshot(parent)

		if !reflect.DeepEqual(
			fixtureBacking(child), expected,
		) {
			t.Fatalf(
				"unexpected visible state: %+v",
				fixtureBacking(child),
			)
		}
	}

	require(map[string]sigilEntry{
		"value": {raw: "INITIAL"},
	})

	// Ordinary replacement invalidates publication.
	writeSigilEntry(parent, "value", "UPDATED")

	if parent.generation.Load() != nil {
		t.Fatal("ordinary replacement retained generation")
	}

	require(map[string]sigilEntry{
		"value": {raw: "UPDATED"},
	})

	if generation.entries["value"].raw != "INITIAL" {
		t.Fatal("previous immutable generation changed")
	}

	// Compound protected replacement.
	setSigilInvisible(parent, "value", "PROTECTED")

	if parent.generation.Load() != nil {
		t.Fatal("protected replacement retained generation")
	}

	require(map[string]sigilEntry{})

	// Ordinary replacement preserves visibility.
	writeSigilEntry(parent, "value", "REPLACEMENT")

	require(map[string]sigilEntry{})

	// Exact predecessor restoration.
	restoreSigilBinding(parent, "value", initial)

	if parent.generation.Load() != nil {
		t.Fatal("restoration retained generation")
	}

	require(map[string]sigilEntry{
		"value": {raw: "INITIAL"},
	})

	// Marker operations must also invalidate.
	markInvisibleSigil(parent, "value")
	require(map[string]sigilEntry{})

	unmarkInvisibleSigil(parent, "value")

	require(map[string]sigilEntry{
		"value": {raw: "INITIAL"},
	})

	// Entry deletion.
	deleteSigilEntry(parent, "value")

	if parent.generation.Load() != nil {
		t.Fatal("deletion retained generation")
	}

	require(map[string]sigilEntry{})

	// Complete cross-environment merge.
	source := newSigilTable()

	writeSigilEntry(source, "value", "MERGED")

	copySigilEntries(parent, source)

	if parent.generation.Load() != nil {
		t.Fatal("complete merge retained generation")
	}

	require(map[string]sigilEntry{
		"value": {raw: "MERGED"},
	})

	// Visible-only merge.
	writeSigilEntry(source, "value", "VISIBLE")

	setSigilInvisible(
		source, "excluded", "PRIVATE",
	)

	cloneVisibleSigils(parent, source)

	if parent.generation.Load() != nil {
		t.Fatal("visible merge retained generation")
	}

	require(map[string]sigilEntry{
		"value": {raw: "VISIBLE"},
	})

	// Independent observer mutation.
	child := visibleSnapshot(parent)

	writeSigilEntry(child, "value", "LOCAL")
	writeSigilEntry(child, "other", "LOCAL")

	require(map[string]sigilEntry{
		"value": {raw: "VISIBLE"},
	})

	if generation.entries["value"].raw != "INITIAL" {
		t.Fatal("historical generation was modified")
	}
}

func TestCEAGenerationRepresentation(t *testing.T) {
	parent := newSigilTable()

	number, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	retained := valueFromInteger(number)

	writeSigilEntry(parent, "", "empty-name")
	writeSigilEntry(parent, "empty", "")
	writeSigilEntry(parent, "raw", " 00042 ")

	transferSigilEntry(
		parent, "integer",
		sigilEntry{canonical: &retained},
	)

	// Marker presence, rather than its rendered text,
	// determines visibility.
	writeSigilEntry(parent, "hidden", "PRIVATE")
	writeSigilEntry(
		parent, sicInvisibleMetaPrefix+"hidden", "",
	)

	first := visibleSnapshot(parent)
	second := visibleSnapshot(parent)

	expected := map[string]sigilEntry{
		"":        {raw: "empty-name"},
		"empty":   {raw: ""},
		"raw":     {raw: " 00042 "},
		"integer": {canonical: &retained},
	}

	for _, child := range []sigilTable{
		first, second,
	} {
		if !reflect.DeepEqual(
			fixtureBacking(child), expected,
		) {
			t.Fatal("exact representation changed")
		}

		if fixtureBacking(child)["integer"].canonical != &retained {
			t.Fatal("retained identity changed")
		}
	}

	deleteSigilEntry(first, "integer")

	if fixtureBacking(second)["integer"].canonical != &retained {
		t.Fatal("observer environments share mutable storage")
	}
}

func TestCEAGenerationConcurrentFirstPublication(t *testing.T) {
	parent := newSigilTable()

	writeSigilEntry(parent, "value", "PUBLIC")

	const observers = 64

	generations := make(
		[]*visibleGeneration, observers,
	)

	start := make(chan struct{})

	var wg sync.WaitGroup

	for i := range generations {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()
			<-start

			generations[index] =
				acquireVisibleGeneration(parent)

			child := visibleSnapshot(parent)

			writeSigilEntry(child, "value", "LOCAL")
		}(i)
	}

	close(start)
	wg.Wait()

	published := parent.generation.Load()

	if published == nil {
		t.Fatal("generation not published")
	}

	for _, generation := range generations {
		if generation != published {
			t.Fatal("duplicate generation publication")
		}
	}

	if published.entries["value"].raw != "PUBLIC" {
		t.Fatal("published generation mutated")
	}
}

func TestCEAGenerationEmpty(t *testing.T) {
	sources := []sigilTable{
		nil,
		newSigilTable(),
		&sigilEnvironment{},
	}

	for _, source := range sources {
		child := visibleSnapshot(source)

		if countSigilEntries(child) != 0 {
			t.Fatal("unexpected inherited entries")
		}

		writeSigilEntry(child, "value", "LOCAL")

		if countSigilEntries(source) != 0 {
			t.Fatal("empty source was mutated")
		}
	}
}
