package compiler

// sigilEnvironment owns the existing R4 representation.
// This construction increment establishes identity only;
// synchronization and publication remain separate work.
type sigilEnvironment struct {
	entries map[string]sigilEntry
}

// storageBacking preserves historical nil-map behavior.
// The returned backing must not escape storage operations.
func storageBacking(sigils sigilTable) map[string]sigilEntry {
	if sigils == nil {
		return nil
	}
	return sigils.entries
}

// sigilEntry preserves exact raw text or an immutable
// canonical computational value.
//
// Only INTEGER canonical writes are admitted by this
// construction increment. Raw writes remain textual.
type sigilEntry struct {
	raw       string
	canonical *sicValue
}

func (entry sigilEntry) text() string {
	if entry.canonical == nil {
		return entry.raw
	}

	text, err := entry.canonical.render()
	if err != nil {
		panic("invalid retained SIGIL representation")
	}

	return text
}

// Retained access does not render, parse or mutate.
func lookupRetainedSigilInteger(
	sigils sigilTable, name string,
) (sicInteger, bool) {
	entry, exists := storageBacking(sigils)[name]

	if !exists || entry.canonical == nil {
		return sicInteger{}, false
	}

	return entry.canonical.asInteger()
}

// The canonical value and expanded INTEGER payload
// remain immutable after admission into storage.
func writeSigilInteger(
	sigils sigilTable, name string, value sicInteger,
) {
	retained := valueFromInteger(value)
	storageBacking(sigils)[name] = sigilEntry{canonical: &retained}
}

// captureSigilEntry preserves representation without realization.
// Visibility and invocation authority remain caller responsibilities.
func captureSigilEntry(
	sigils sigilTable, name string,
) (sigilEntry, bool) {
	entry, exists := storageBacking(sigils)[name]
	return entry, exists
}

// transferSigilEntry installs an independent binding to an
// immutable representation. It does not transfer metadata.
func transferSigilEntry(
	dst sigilTable, name string, entry sigilEntry,
) {
	storageBacking(dst)[name] = entry
}

// rangeSigilRepresentations visits entries without rendering.
// The caller determines eligibility before transferring them.
func rangeSigilRepresentations(
	sigils sigilTable,
	visit func(name string, entry sigilEntry),
) {
	for name, entry := range storageBacking(sigils) {
		visit(name, entry)
	}
}

// newSigilTable constructs an independent initialized environment.
func newSigilTable() sigilTable {
	return newSigilTableWithCapacity(0)
}

// lookupSigilEntry preserves exact payload and entry existence.
func lookupSigilEntry(sigils sigilTable, name string) (string, bool) {
	value, exists := storageBacking(sigils)[name]
	return value.text(), exists
}

// writeSigilEntry replaces only the specified raw entry.
// Existing metadata and unrelated entries remain unchanged.
func writeSigilEntry(sigils sigilTable, name string, value string) {
	storageBacking(sigils)[name] = sigilEntry{raw: value}
}

// deleteSigilEntry removes only the specified raw entry.
func deleteSigilEntry(sigils sigilTable, name string) {
	delete(storageBacking(sigils), name)
}

// snapshotSigilEntries returns an independent complete environment.
// Raw metadata, empty entries and exact payload bytes are preserved.
func snapshotSigilEntries(sigils sigilTable) sigilTable {
	snapshot := newSigilTableWithCapacity(len(storageBacking(sigils)))

	for name, value := range storageBacking(sigils) {
		storageBacking(snapshot)[name] = value
	}

	return snapshot
}

// captureSigilBinding records payload and visibility metadata independently.
func captureSigilBinding(sigils sigilTable, name string) bindingSnapshot {
	entry, existed := storageBacking(sigils)[name]
	marker, hadInvisible := storageBacking(sigils)[sicInvisibleMetaPrefix+name]

	return bindingSnapshot{
		value:               entry.raw,
		retainedValue:       entry.canonical,
		existed:             existed,
		invisibleValue:      marker.raw,
		retainedMarkerValue: marker.canonical,
		hadInvisible:        hadInvisible,
	}
}

// restoreSigilBinding restores the exact predecessor binding.
// Entry absence and empty payloads remain distinct.
func restoreSigilBinding(
	sigils sigilTable,
	name string,
	snapshot bindingSnapshot,
) {
	if snapshot.existed {
		storageBacking(sigils)[name] = sigilEntry{
			raw:       snapshot.value,
			canonical: snapshot.retainedValue,
		}
	} else {
		deleteSigilEntry(sigils, name)
	}

	metaKey := sicInvisibleMetaPrefix + name

	if snapshot.hadInvisible {
		storageBacking(sigils)[metaKey] = sigilEntry{
			raw:       snapshot.invisibleValue,
			canonical: snapshot.retainedMarkerValue,
		}
	} else {
		deleteSigilEntry(sigils, metaKey)
	}
}

// rangeSigilEntries visits raw entries using live map traversal
// semantics. It does not snapshot, sort, or filter entries.
func rangeSigilEntries(sigils sigilTable, visit func(name, value string)) {
	for name, value := range storageBacking(sigils) {
		visit(name, value.text())
	}
}

// copySigilEntries merges all raw source entries into the destination.
// Existing unrelated destination entries remain unchanged.
func copySigilEntries(dst, src sigilTable) {
	for name, value := range storageBacking(src) {
		storageBacking(dst)[name] = value
	}
}

// newSigilTableWithCapacity constructs an empty initialized environment
// with an internal allocation hint.
func newSigilTableWithCapacity(capacity int) sigilTable {
	return &sigilEnvironment{entries: make(map[string]sigilEntry, capacity)}
}

// countSigilEntries returns the number of raw stored entries.
func countSigilEntries(sigils sigilTable) int {
	return len(storageBacking(sigils))
}
