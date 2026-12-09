package compiler

import (
	"strings"
	"testing"
)

func TestCEAVisibilityLookupEconomy(t *testing.T) {
	lengths := []int{
		1, 16, 32, 64, 128, 192,
		256 - len(sicInvisibleMetaPrefix),
	}

	for _, length := range lengths {
		name := strings.Repeat("x", length)

		for _, present := range []bool{false, true} {
			env := fixtureNewSigilTable()

			if present {
				fixtureWriteSigilEntry(
					env,
					sicInvisibleMetaPrefix+name,
					"",
				)
			}

			lookupAllocs := testing.AllocsPerRun(
				1000,
				func() {
					if isInvisibleSigil(env, name) != present {
						panic("visibility changed")
					}
				},
			)

			entries := fixtureBacking(env)

			filterAllocs := testing.AllocsPerRun(
				1000,
				func() {
					if visibleEntryName(entries, name) == present {
						panic("eligibility changed")
					}
				},
			)

			if lookupAllocs != 0 || filterAllocs != 0 {
				t.Fatalf(
					"length=%d present=%v lookup=%v filter=%v",
					length, present,
					lookupAllocs, filterAllocs,
				)
			}

			t.Logf(
				"length=%d present=%v lookup=0 filter=0",
				length, present,
			)
		}
	}
}

func TestCEAVisibilityExtendedNames(t *testing.T) {
	for _, length := range []int{256, 512, 1024} {
		name := strings.Repeat("z", length)
		env := fixtureNewSigilTable()

		writeSigilEntry(env, name, "value")

		if isInvisibleSigil(env, name) {
			t.Fatal("unmarked name invisible")
		}

		setSigilInvisible(env, name, "protected")

		if !isInvisibleSigil(env, name) {
			t.Fatal("extended-name protection lost")
		}

		child := newVisibleSigilSnapshot(env)

		if _, exists := fixtureBacking(child)[name]; exists {
			t.Fatal("protected name transferred")
		}

		unmarkInvisibleSigil(env, name)

		child = newVisibleSigilSnapshot(env)

		if got, exists := fixtureLookupSigilEntry(
			child, name,
		); !exists || got != "protected" {
			t.Fatal("visible name not transferred")
		}
	}
}

func TestCEAVisibilitySpecialNames(t *testing.T) {
	env := fixtureNewSigilTable()

	fixtureWriteSigilEntry(env, "", "empty-name")
	fixtureWriteSigilEntry(env, sicInvisibleMetaPrefix, "1")

	if isInvisibleSigil(env, "") {
		t.Fatal("empty-name behavior changed")
	}

	if isInvisibleSigil(nil, "missing") {
		t.Fatal("nil visibility behavior changed")
	}

	child := newVisibleSigilSnapshot(env)

	if got, exists := fixtureLookupSigilEntry(
		child, "",
	); !exists || got != "empty-name" {
		t.Fatal("empty-name payload changed")
	}

	if _, exists := fixtureBacking(child)[sicInvisibleMetaPrefix]; exists {
		t.Fatal("metadata transferred")
	}
}
