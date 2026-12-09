package compiler

import (
	"fmt"
	"testing"
)

func TestCEAStorageContinuityAlias(t *testing.T) {
	first := newSigilTable()
	alias := first
	independent := newSigilTable()

	writeSigilEntry(first, "value", "INITIAL")

	if got, ok := lookupSigilEntry(alias, "value"); !ok || got != "INITIAL" {
		t.Fatal("alias did not observe original binding")
	}

	writeSigilEntry(alias, "value", "UPDATED")

	if got, _ := lookupSigilEntry(first, "value"); got != "UPDATED" {
		t.Fatal("alias mutation not observed")
	}

	if _, ok := captureSigilEntry(independent, "value"); ok {
		t.Fatal("independent environment changed")
	}

	deleteSigilEntry(alias, "value")

	if _, ok := captureSigilEntry(first, "value"); ok {
		t.Fatal("alias deletion not observed")
	}
}

func TestCEAStorageContinuitySnapshot(t *testing.T) {
	parent := newSigilTable()

	n, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	writeSigilInteger(parent, "retained", n)
	writeSigilEntry(parent, "empty", "")
	writeSigilEntry(parent, "raw", " 00042 ")
	setSigilInvisible(parent, "protected", "PRIVATE")

	original := fixtureBacking(parent)["retained"]

	full := snapshotSigilEntries(parent)
	visible := newVisibleSigilSnapshot(parent)

	for _, child := range []sigilTable{full, visible} {
		got, ok := fixtureBacking(child)["retained"]

		if !ok || got != original {
			t.Fatal("retained identity changed")
		}

		if got, ok := fixtureLookupSigilEntry(child, "empty"); !ok || got != "" {
			t.Fatal("empty entry changed")
		}

		if got, _ := fixtureLookupSigilEntry(child, "raw"); got != " 00042 " {
			t.Fatal("raw entry changed")
		}

		writeSigilEntry(child, "retained", "LOCAL")

		if fixtureBacking(parent)["retained"] != original {
			t.Fatal("snapshot mutated parent")
		}
	}

	if !isInvisibleSigil(full, "protected") {
		t.Fatal("complete snapshot lost metadata")
	}

	if _, ok := fixtureBacking(visible)["protected"]; ok {
		t.Fatal("ineligible entry transferred")
	}

	if _, ok := fixtureBacking(visible)[sicInvisibleMetaPrefix+"protected"]; ok {
		t.Fatal("visibility marker transferred")
	}

	if fixtureBacking(full)["protected"] != fixtureBacking(parent)["protected"] {
		t.Fatal("complete snapshot changed representation")
	}
}

func TestCEAStorageContinuityNil(t *testing.T) {
	var absent sigilTable

	if _, ok := lookupSigilEntry(absent, "missing"); ok {
		t.Fatal("nil lookup returned an entry")
	}

	deleteSigilEntry(absent, "missing")

	if countSigilEntries(absent) != 0 {
		t.Fatal("nil environment count changed")
	}

	for _, child := range []sigilTable{
		snapshotSigilEntries(absent),
		newVisibleSigilSnapshot(absent),
	} {
		if child == nil || countSigilEntries(child) != 0 {
			t.Fatal("nil snapshot not initialized")
		}
	}

	t.Run("nil_write_panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("nil write did not panic")
			}
		}()

		writeSigilEntry(absent, "value", "unexpected")
	})
}

func TestCEAStorageContinuityLiveIteration(t *testing.T) {
	env := newSigilTable()

	for _, name := range []string{"a", "b", "c"} {
		writeSigilEntry(env, name, name)
	}

	visits := 0

	rangeSigilEntries(env, func(name, value string) {
		visits++

		if name != value {
			t.Fatal("entry changed")
		}

		for _, other := range []string{"a", "b", "c"} {
			if other != name {
				deleteSigilEntry(env, other)
			}
		}
	})

	if visits != 1 || countSigilEntries(env) != 1 {
		t.Fatal("live deletion semantics changed")
	}
}

// Package-level sink ensures escaping environments are
// measured consistently rather than optimized away.
var ceaContinuitySink sigilTable

func BenchmarkCEAStorageContinuity(b *testing.B) {
	b.Run("ConstructEmpty", func(b *testing.B) {
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			ceaContinuitySink = newSigilTable()
		}
	})

	b.Run("ConstructAndWrite", func(b *testing.B) {
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			env := newSigilTable()
			writeSigilEntry(env, "value", "35")
			ceaContinuitySink = env
		}
	})

	b.Run("PrivateUpdate", func(b *testing.B) {
		env := newSigilTable()
		writeSigilEntry(env, "value", "35")

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			writeSigilEntry(env, "value", "42")
		}

		ceaContinuitySink = env
	})

	for _, size := range []int{16, 256, 1024} {
		parent := newSigilTableWithCapacity(size)

		for i := 0; i < size; i++ {
			name := fmt.Sprintf("binding_%d", i)

			writeSigilInteger(
				parent, name, integerFromInt64(int64(i)),
			)

			if i%4 == 0 {
				markInvisibleSigil(parent, name)
			}
		}

		b.Run(fmt.Sprintf("Complete/N%d", size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				ceaContinuitySink = snapshotSigilEntries(parent)
			}
		})

		b.Run(fmt.Sprintf("Visible/N%d", size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				ceaContinuitySink = newVisibleSigilSnapshot(parent)
			}
		})
	}
}
