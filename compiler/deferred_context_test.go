package compiler

import (
	"fmt"
	"maps"
	"sync"
	"testing"
)

func deferredContextFixture(t testing.TB, n int) sigilTable {
	t.Helper()
	parent := newSigilTable()
	for i := 0; i < n; i++ {
		writeSigilInteger(parent, fmt.Sprintf("value%d", i), integerFromInt64(int64(i)))
	}
	storeSigilBinding(parent, "EMPTY", sigilEntry{}, false)
	storeSigilBinding(parent, "SECRET", sigilEntry{raw: "protected"}, true)
	storeSigilBinding(parent, sicResponseBodySigil, sigilEntry{raw: "body", responseEligible: true}, false)
	return parent
}

func TestDeferredContextDifferential(t *testing.T) {
	parent := deferredContextFixture(t, 16)
	eager := visibleSnapshot(parent)
	lazy := deferredVisibleSnapshot(parent)
	sibling := deferredVisibleSnapshot(parent)
	check := func(stage string) {
		t.Helper()
		if !maps.Equal(snapshotSigilEntries(eager).entries, snapshotSigilEntries(lazy).entries) {
			t.Fatalf("%s: eager and deferred environments differ", stage)
		}
	}
	check("initial")
	if !lazy.shared || lazy.generation.Load() != sibling.generation.Load() {
		t.Fatal("immutable generation not shared")
	}
	before := captureSigilBinding(lazy, "value0")
	writeSigilEntry(parent, "value0", "changed")
	check("parent mutation")
	if captureSigilBinding(sibling, "value0") != before {
		t.Fatal("parent mutation reached sibling")
	}
	for _, env := range []sigilTable{eager, lazy} {
		storeSigilBinding(env, "value0", sigilEntry{raw: "local"}, true)
	}
	check("protected assignment")
	if lazy.shared || captureSigilBinding(sibling, "value0") != before {
		t.Fatal("mutation did not detach")
	}
	for _, env := range []sigilTable{eager, lazy} {
		deleteSigilEntry(env, "EMPTY")
		restoreSigilBinding(env, "value0", before)
		bindInvocationParameter(env, sicResponseBodySigil, sigilEntry{raw: "new", responseEligible: true}, false)
	}
	check("deletion restoration and parameter")
	if !captureSigilBinding(sibling, sicResponseBodySigil).entry.responseEligible {
		t.Fatal("sibling eligibility changed")
	}
	if !maps.Equal(visibleSnapshot(eager).entries, deferredVisibleSnapshot(lazy).entries) {
		t.Fatal("nested generation differs")
	}
}

func TestDeferredContextFirstMutationBoundaries(t *testing.T) {
	for _, name := range []string{"Store", "Delete", "Restore", "Merge", "TraverseRaw", "TraverseEntry"} {
		t.Run(name, func(t *testing.T) {
			parent := deferredContextFixture(t, 16)
			eager := visibleSnapshot(parent)
			lazy := deferredVisibleSnapshot(parent)
			original := snapshotSigilEntries(parent)
			generation := lazy.generation.Load()
			frozen := maps.Clone(generation.entries)
			for _, env := range []sigilTable{eager, lazy} {
				switch name {
				case "Store":
					storeSigilBinding(env, "value0", sigilEntry{raw: "changed"}, true)
				case "Delete":
					deleteSigilEntry(env, "EMPTY")
				case "Restore":
					restoreSigilBinding(env, "value0", bindingSnapshot{})
				case "Merge":
					src := newSigilTable()
					writeSigilEntry(src, "value0", "merged")
					mergeSigilSnapshot(env, src)
				case "TraverseRaw":
					rangeSigilEntries(env, func(key, _ string) {
						if key == "value0" {
							writeSigilEntry(env, key, "changed")
						}
					})
				case "TraverseEntry":
					rangeSigilRepresentations(env, func(key string, _ sigilEntry) {
						if key == "value0" {
							deleteSigilEntry(env, key)
						}
					})
				}
			}
			if lazy.shared || !maps.Equal(eager.entries, lazy.entries) ||
				!maps.Equal(original.entries, snapshotSigilEntries(parent).entries) ||
				!maps.Equal(frozen, generation.entries) {
				t.Fatal("first mutation violated differential or generation isolation")
			}
		})
	}
}

func TestDeferredContextConcurrentIsolation(t *testing.T) {
	parent := deferredContextFixture(t, 256)
	frozen := maps.Clone(acquireVisibleGeneration(parent).entries)
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				child := deferredVisibleSnapshot(parent)
				if !maps.Equal(child.entries, frozen) {
					t.Error("incoherent inherited generation")
					return
				}
				writeSigilEntry(child, "value0", "local")
				if got, _ := lookupSigilEntry(parent, "value0"); got != "0" {
					t.Error("child mutation reached parent")
					return
				}
			}
		}()
	}
	wg.Wait()
	if !maps.Equal(acquireVisibleGeneration(parent).entries, frozen) {
		t.Fatal("published generation changed")
	}
}

var deferredContextBenchmarkSink sigilTable

func BenchmarkDeferredContextEquivalent(b *testing.B) {
	for _, n := range []int{1, 16, 256, 4096} {
		b.Run(fmt.Sprintf("Bindings%d", n), func(b *testing.B) {
			parent := deferredContextFixture(b, n)
			_ = acquireVisibleGeneration(parent)
			for _, workload := range []string{"Read", "Write", "Nested", "Restore"} {
				for _, policy := range []struct {
					name string
					make func(sigilTable) sigilTable
				}{
					{"Eager", visibleSnapshot},
					{"Deferred", deferredVisibleSnapshot},
				} {
					b.Run(workload+"/"+policy.name, func(b *testing.B) {
						b.ReportAllocs()
						for i := 0; i < b.N; i++ {
							child := policy.make(parent)
							switch workload {
							case "Read":
								_, _ = captureSigilEntry(child, "value0")
							case "Write":
								bindInvocationParameter(child, "ARG", sigilEntry{raw: "42"}, false)
							case "Nested":
								child = policy.make(child)
							case "Restore":
								saved := captureSigilBinding(child, "value0")
								storeSigilBinding(child, "value0", sigilEntry{raw: "temporary"}, true)
								restoreSigilBinding(child, "value0", saved)
							}
							deferredContextBenchmarkSink = child
						}
					})
				}
			}
		})
	}
}
