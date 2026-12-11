package compiler

import (
	"fmt"
	"maps"
	"testing"
)

// Experimental storage-level prototype only. It is not an executor
// or a replacement for sigilEnvironment.
type sparseContextChange struct {
	entry   sigilEntry
	deleted bool
}

type sparseContext struct {
	base    *visibleGeneration
	changes map[string]sparseContextChange
}

func newSparseContext(src sigilTable) *sparseContext {
	if src == nil {
		src = newSigilTable()
	}
	return &sparseContext{base: acquireVisibleGeneration(src)}
}

func (s *sparseContext) lookup(name string) (sigilEntry, bool) {
	if change, ok := s.changes[name]; ok {
		return change.entry, !change.deleted
	}
	entry, ok := s.base.entries[name]
	return entry, ok
}

func (s *sparseContext) change(name string, entry sigilEntry, present bool) {
	if s.changes == nil {
		s.changes = make(map[string]sparseContextChange)
	}
	s.changes[name] = sparseContextChange{entry: entry, deleted: !present}
}

func (s *sparseContext) capture(name string) bindingSnapshot {
	entry, existed := s.lookup(name)
	marker, hidden := s.lookup(sicInvisibleMetaPrefix + name)
	return bindingSnapshot{
		entry: entry, existed: existed, marker: marker, hadInvisible: hidden,
	}
}

func (s *sparseContext) store(name string, entry sigilEntry, protect bool) {
	s.change(name, entry, true)
	if protect && name != "" {
		s.change(sicInvisibleMetaPrefix+name, sigilEntry{raw: "1"}, true)
	}
}

func (s *sparseContext) restore(name string, saved bindingSnapshot) {
	s.change(name, saved.entry, saved.existed)
	s.change(sicInvisibleMetaPrefix+name, saved.marker, saved.hadInvisible)
}

func (s *sparseContext) materialize() sigilTable {
	entries := maps.Clone(s.base.entries)
	for name, change := range s.changes {
		if change.deleted {
			delete(entries, name)
		} else {
			entries[name] = change.entry
		}
	}
	return &sigilEnvironment{entries: entries}
}

func TestSparseContextDifferential(t *testing.T) {
	parent := deferredContextFixture(t, 256)
	eager := visibleSnapshot(parent)
	sparse := newSparseContext(parent)
	frozen := maps.Clone(sparse.base.entries)
	check := func(stage string) {
		t.Helper()
		if !maps.Equal(eager.entries, sparse.materialize().entries) {
			t.Fatalf("%s: materialized representation differs", stage)
		}
		if !maps.Equal(frozen, sparse.base.entries) {
			t.Fatal("immutable generation changed")
		}
	}
	check("initial")
	before := sparse.capture("value0")
	writeSigilEntry(parent, "value0", "parent changed")
	check("parent mutation")
	storeSigilBinding(eager, "value0", sigilEntry{raw: "local"}, true)
	sparse.store("value0", sigilEntry{raw: "local"}, true)
	check("protected mutation")
	if captureSigilBinding(eager, "value0") != sparse.capture("value0") {
		t.Fatal("protected capture differs")
	}
	deleteSigilEntry(eager, "EMPTY")
	sparse.change("EMPTY", sigilEntry{}, false)
	check("deletion")
	restoreSigilBinding(eager, "value0", before)
	sparse.restore("value0", before)
	check("restoration")
	bindInvocationParameter(eager, sicResponseBodySigil, sigilEntry{raw: "new"}, false)
	sparse.store(sicResponseBodySigil, sigilEntry{raw: "new"}, false)
	check("parameter")
	if !maps.Equal(visibleSnapshot(eager).entries, newSparseContext(sparse.materialize()).base.entries) {
		t.Fatal("nested visible generation differs")
	}
}

var sparseContextSink *sparseContext

func BenchmarkSparseContextResearch(b *testing.B) {
	for _, n := range []int{16, 256, 4096} {
		b.Run(fmt.Sprintf("Bindings%d", n), func(b *testing.B) {
			parent := deferredContextFixture(b, n)
			_ = acquireVisibleGeneration(parent)
			for _, workload := range []string{"Write", "Restore", "WriteMaterialize"} {
				for _, policy := range []string{"Eager", "Deferred", "Sparse"} {
					b.Run(workload+"/"+policy, func(b *testing.B) {
						b.ReportAllocs()
						for i := 0; i < b.N; i++ {
							if policy == "Sparse" {
								child := newSparseContext(parent)
								if workload == "Restore" {
									saved := child.capture("value0")
									child.store("value0", sigilEntry{raw: "temporary"}, true)
									child.restore("value0", saved)
								} else {
									child.store("ARG", sigilEntry{raw: "42"}, false)
								}
								if workload == "WriteMaterialize" {
									deferredContextBenchmarkSink = child.materialize()
								}
								sparseContextSink = child
							} else {
								var child sigilTable
								if policy == "Eager" {
									child = visibleSnapshot(parent)
								} else {
									child = deferredVisibleSnapshot(parent)
								}
								if workload == "Restore" {
									saved := captureSigilBinding(child, "value0")
									storeSigilBinding(child, "value0", sigilEntry{raw: "temporary"}, true)
									restoreSigilBinding(child, "value0", saved)
								} else {
									bindInvocationParameter(child, "ARG", sigilEntry{raw: "42"}, false)
								}
								if workload == "WriteMaterialize" {
									child = snapshotSigilEntries(child)
								}
								deferredContextBenchmarkSink = child
							}
						}
					})
				}
			}
		})
	}
}
