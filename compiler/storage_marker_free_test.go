package compiler

import (
	"math/rand"
	"strings"
	"testing"
)

func TestMarkerFreeBindingEvidenceAcrossRawMutations(t *testing.T) {
	marker := sicInvisibleMetaPrefix + "x"
	for _, factory := range []struct {
		name string
		make func() sigilTable
	}{
		{"lazy", newLazySigilTable},
		{"map", newSigilTable},
		{"compact", newCompactSigilTable},
	} {
		t.Run(factory.name, func(t *testing.T) {
			table := factory.make()
			read := func(tab sigilTable, protected bool) {
				t.Helper()
				entry, found, hidden := readSigilBinding(tab, "x")
				if !found || entry.raw != "payload" || hidden != protected {
					t.Fatalf("read = (%+v, %v, %v), want payload, presence, %v", entry, found, hidden, protected)
				}
			}
			writeSigilEntry(table, "x", "payload")
			read(table, false)
			public := captureSigilBinding(table, "x")
			writeSigilEntry(table, marker, "") // presence, not the marker's content, is authoritative
			read(table, true)
			read(snapshotSigilEntries(table), true)
			blind := factory.make()
			copySigilEntries(blind, table)
			read(blind, true)

			restored := factory.make()
			restoreSigilBinding(restored, "x", captureSigilBinding(table, "x"))
			read(restored, true)
			restoreSigilBinding(restored, "x", public)
			read(restored, false)
			restoreSigilBinding(restored, marker, bindingSnapshot{existed: true})
			read(restored, true)
			deleteSigilEntry(restored, marker)
			read(restored, false)

			bound := factory.make()
			bindInvocationParameter(bound, "x", sigilEntry{raw: "payload"}, true)
			read(bound, true)
			writeSigilEntry(bound, "spill", "")
			read(bound, true)
		})
	}
}

func TestMarkerFreeBindingMatchesRawSnapshot(t *testing.T) {
	names := []string{"", "a", "b", "c", sicInvisibleMetaPrefix, sicInvisibleMetaPrefix + "a", sicInvisibleMetaPrefix + "b"}
	for i, factory := range []func() sigilTable{newLazySigilTable, newSigilTable, newCompactSigilTable} {
		r := rand.New(rand.NewSource(int64(3437 + i)))
		for round := 0; round < 100; round++ {
			table := factory()
			other := factory()
			for step := 0; step < 30; step++ {
				name := names[r.Intn(len(names))]
				switch r.Intn(7) {
				case 0:
					writeSigilEntry(table, name, "")
				case 1:
					storeSigilBinding(table, name, sigilEntry{raw: name}, r.Intn(2) == 1)
				case 2:
					deleteSigilEntry(table, name)
				case 3:
					restoreSigilBinding(table, name, captureSigilBinding(other, name))
				case 4:
					other = snapshotSigilEntries(table)
				case 5:
					copySigilEntries(table, other)
				case 6:
					other = visibleSnapshot(table)
				}
				if table.markerFree {
					rangeSigilRepresentations(snapshotSigilEntries(table), func(key string, _ sigilEntry) {
						if strings.HasPrefix(key, sicInvisibleMetaPrefix) {
							t.Fatalf("round %d step %d: marker-free certificate contains raw marker %q", round, step, key)
						}
					})
				}
				for _, key := range names {
					want := captureSigilBinding(table, key)
					entry, found, hidden := readSigilBinding(table, key)
					if entry != want.entry || found != want.existed || hidden != (want.existed && want.hadInvisible) {
						t.Fatalf("round %d step %d: binding %q differs from full snapshot", round, step, key)
					}
				}
			}
		}
	}
}
