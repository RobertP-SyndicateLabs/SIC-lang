package compiler

import "testing"

func TestCanonicalFrameLazyStoragePreservesBindings(t *testing.T) {
	parent := newCanonicalFrame(nil)
	writeSigilEntry(parent.sigils, "ancestor", "present")
	entry := sigilEntry{raw: "exact"}
	for _, tc := range []struct {
		name    string
		install func(sigilTable)
	}{
		{"write", func(dst sigilTable) { storeSigilBinding(dst, "local", entry, true) }},
		{"restore", func(dst sigilTable) {
			restoreSigilBinding(dst, "local", bindingSnapshot{
				entry: entry, existed: true, marker: sigilEntry{raw: "1"}, hadInvisible: true,
			})
		}},
		{"merge", func(dst sigilTable) {
			src := newSigilTable()
			storeSigilBinding(src, "local", entry, true)
			copySigilEntries(dst, src)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			child := newCanonicalFrame(parent)
			if owner, got, ok := child.resolve("ancestor"); !ok || owner != parent || got.raw != "present" {
				t.Fatal("empty frame changed ancestor resolution")
			}
			removeNothing := bindingSnapshot{}
			restoreSigilBinding(child.sigils, "missing", removeNothing)
			oldVisible := visibleSnapshot(child.sigils)
			if child.sigils.entries != nil {
				t.Fatal("read-only operations allocated a local binding map")
			}
			tc.install(child.sigils)
			binding := captureSigilBinding(child.sigils, "local")
			if !binding.existed || binding.entry != entry || !binding.hadInvisible || binding.marker.raw != "1" {
				t.Fatalf("binding or invisibility metadata lost: %+v", binding)
			}
			writeSigilEntry(child.sigils, "visible", "now")
			fresh := visibleSnapshot(child.sigils)
			if got, ok := lookupSigilEntry(fresh, "visible"); !ok || got != "now" {
				t.Fatal("first writes did not invalidate empty publication")
			}
			if countSigilEntries(oldVisible) != 0 || countSigilEntries(fresh) != 1 {
				t.Fatal("old snapshot changed or protected binding became visible")
			}
		})
	}
}

func TestReadSigilBindingMatchesSnapshotForPresentEntries(t *testing.T) {
	tab := newLazySigilTable()
	for _, name := range []string{"", "short", "INVISIBLE Raw Name"} {
		marker := sicInvisibleMetaPrefix + name
		writeSigilEntry(tab, marker, "")
		if _, exists, protected := readSigilBinding(tab, name); exists || protected {
			t.Fatalf("orphan marker acted as a binding: %q", name)
		}
		canonical := canonicalEntry(valueFromInteger(integerFromInt64(17)))
		storeSigilBinding(tab, name, canonical, false)
		want := captureSigilBinding(tab, name)
		entry, exists, protected := readSigilBinding(tab, name)
		if entry != want.entry || !exists || !protected || !want.hadInvisible {
			t.Fatalf("read changed payload, existence, or marker presence: %q", name)
		}
		deleteSigilEntry(tab, marker)
		entry, exists, protected = readSigilBinding(tab, name)
		if entry != canonical || !exists || protected {
			t.Fatalf("read retained a removed marker: %q", name)
		}
		deleteSigilEntry(tab, name)
	}
}
