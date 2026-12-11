package compiler

import (
	"maps"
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
