package compiler

import (
	"strings"
	"testing"
)

// Independent reference for the previous visibility path.
func r4LegacyVisibility(env sigilTable, name string) bool {
	if env == nil || name == "" {
		return false
	}
	_, ok := lookupSigilEntry(env, sicInvisibleMetaPrefix+name)
	return ok
}

func TestR4VisibilityEquivalence(t *testing.T) {
	for _, n := range []int{
		0, 1, 16, 32, 64, 128, 235, 236,
		256, 512, 4096,
	} {
		name := strings.Repeat("x", n)
		env := newSigilTable()
		marker := sicInvisibleMetaPrefix + name

		check := func() {
			if isInvisibleSigil(env, name) !=
				r4LegacyVisibility(env, name) {
				t.Fatalf("visibility mismatch: length=%d", n)
			}
		}

		if isInvisibleSigil(nil, name) {
			t.Fatal("nil environment marked invisible")
		}

		check()

		writeSigilEntry(env, marker, "")
		check()

		writeSigilEntry(env, marker, "0")
		check()

		writeSigilInteger(env, marker, integerFromInt64(42))
		check()

		deleteSigilEntry(env, marker)
		check()
	}
}

func TestR4VisibleSnapshot(t *testing.T) {
	src := newSigilTable()

	writeSigilEntry(src, "", "empty-name")
	writeSigilEntry(src, "raw", "+00042")
	writeSigilEntry(src, "empty", "")
	writeSigilEntry(src, "secret", "confidential")
	markInvisibleSigil(src, "secret")

	writeSigilEntry(src, sicInvisibleMetaPrefix+"orphan", "1")
	writeSigilEntry(src, sicInvisibleMetaPrefix, "1")

	large, err := parseInteger(strings.Repeat("9", 128))
	if err != nil {
		t.Fatal(err)
	}

	writeSigilInteger(src, "large", large)

	// Independent eligibility reference.
	legacy := newSigilTable()

	for name, entry := range fixtureBacking(src) {
		if strings.HasPrefix(name, sicInvisibleMetaPrefix) {
			continue
		}

		if r4LegacyVisibility(src, name) {
			continue
		}

		fixtureBacking(legacy)[name] = entry
	}

	dst := newVisibleSigilSnapshot(src)

	if len(fixtureBacking(dst)) != len(fixtureBacking(legacy)) || len(fixtureBacking(dst)) != 4 {
		t.Fatalf("unexpected visible count: %d", len(fixtureBacking(dst)))
	}

	for name, expected := range fixtureBacking(legacy) {
		actual, ok := captureSigilEntry(dst, name)

		if !ok || actual != expected {
			t.Fatalf("representation mismatch: %q", name)
		}
	}

	for _, name := range []string{
		"secret",
		sicInvisibleMetaPrefix + "secret",
		sicInvisibleMetaPrefix + "orphan",
		sicInvisibleMetaPrefix,
	} {
		if _, ok := captureSigilEntry(dst, name); ok {
			t.Fatalf("unexpected inherited entry: %q", name)
		}
	}

	writeSigilEntry(dst, "raw", "changed")
	deleteSigilEntry(dst, "large")

	if raw, _ := lookupSigilEntry(src, "raw"); raw != "+00042" {
		t.Fatal("clone mutation affected source")
	}

	if _, ok := lookupRetainedSigilInteger(src, "large"); !ok {
		t.Fatal("clone deletion affected source INTEGER")
	}

	empty := newVisibleSigilSnapshot(nil)

	if empty == nil || len(fixtureBacking(empty)) != 0 {
		t.Fatal("nil snapshot is not initialized and empty")
	}
}

func TestR4VisibilityAllocation(t *testing.T) {
	for _, n := range []int{1, 16, 32, 64, 128} {
		name := strings.Repeat("x", n)
		env := newSigilTable()

		for _, present := range []bool{false, true} {
			if present {
				markInvisibleSigil(env, name)
			}

			allocs := testing.AllocsPerRun(1000, func() {
				if isInvisibleSigil(env, name) != present {
					panic("visibility changed")
				}
			})

			if allocs != 0 {
				t.Fatalf(
					"length=%d present=%v allocations=%v",
					n, present, allocs,
				)
			}

			t.Logf(
				"length=%d present=%v allocations=%v",
				n, present, allocs,
			)
		}
	}
}

func TestR4CompleteSnapshotAndRestore(t *testing.T) {
	src := newSigilTable()

	writeSigilInteger(src, "value", integerFromInt64(42))
	markInvisibleSigil(src, "value")

	original, _ := captureSigilEntry(src, "value")
	snapshot := captureSigilBinding(src, "value")
	full := cloneSigils(src)

	if !isInvisibleSigil(full, "value") {
		t.Fatal("complete snapshot lost visibility metadata")
	}

	writeSigilEntry(src, "value", "temporary")
	unmarkInvisibleSigil(src, "value")
	restoreSigilBinding(src, "value", snapshot)

	restored, ok := captureSigilEntry(src, "value")

	if !ok || restored != original {
		t.Fatal("canonical predecessor was not restored")
	}

	if !isInvisibleSigil(src, "value") {
		t.Fatal("visibility predecessor was not restored")
	}
}
