package compiler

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
	entry, exists := sigils[name]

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
	sigils[name] = sigilEntry{canonical: &retained}
}

// captureSigilEntry preserves representation without realization.
// Visibility and invocation authority remain caller responsibilities.
func captureSigilEntry(
	sigils sigilTable, name string,
) (sigilEntry, bool) {
	entry, exists := sigils[name]
	return entry, exists
}

// transferSigilEntry installs an independent binding to an
// immutable representation. It does not transfer metadata.
func transferSigilEntry(
	dst sigilTable, name string, entry sigilEntry,
) {
	dst[name] = entry
}

// rangeSigilRepresentations visits entries without rendering.
// The caller determines eligibility before transferring them.
func rangeSigilRepresentations(
	sigils sigilTable,
	visit func(name string, entry sigilEntry),
) {
	for name, entry := range sigils {
		visit(name, entry)
	}
}

// newSigilTable constructs an independent initialized environment.
func newSigilTable() sigilTable {
	return make(sigilTable)
}

// lookupSigilEntry preserves exact payload and entry existence.
func lookupSigilEntry(sigils sigilTable, name string) (string, bool) {
	value, exists := sigils[name]
	return value.text(), exists
}

// writeSigilEntry replaces only the specified raw entry.
// Existing metadata and unrelated entries remain unchanged.
func writeSigilEntry(sigils sigilTable, name string, value string) {
	sigils[name] = sigilEntry{raw: value}
}

// deleteSigilEntry removes only the specified raw entry.
func deleteSigilEntry(sigils sigilTable, name string) {
	delete(sigils, name)
}

// snapshotSigilEntries returns an independent complete environment.
// Raw metadata, empty entries and exact payload bytes are preserved.
func snapshotSigilEntries(sigils sigilTable) sigilTable {
	snapshot := make(sigilTable, len(sigils))

	for name, value := range sigils {
		snapshot[name] = value
	}

	return snapshot
}

// captureSigilBinding records payload and visibility metadata independently.
func captureSigilBinding(sigils sigilTable, name string) bindingSnapshot {
	entry, existed := sigils[name]
	marker, hadInvisible := sigils[sicInvisibleMetaPrefix+name]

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
		sigils[name] = sigilEntry{
			raw:       snapshot.value,
			canonical: snapshot.retainedValue,
		}
	} else {
		deleteSigilEntry(sigils, name)
	}

	metaKey := sicInvisibleMetaPrefix + name

	if snapshot.hadInvisible {
		sigils[metaKey] = sigilEntry{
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
	for name, value := range sigils {
		visit(name, value.text())
	}
}

// copySigilEntries merges all raw source entries into the destination.
// Existing unrelated destination entries remain unchanged.
func copySigilEntries(dst, src sigilTable) {
	for name, value := range src {
		dst[name] = value
	}
}

// newSigilTableWithCapacity constructs an empty initialized environment
// with an internal allocation hint.
func newSigilTableWithCapacity(capacity int) sigilTable {
	return make(sigilTable, capacity)
}

// countSigilEntries returns the number of raw stored entries.
func countSigilEntries(sigils sigilTable) int {
	return len(sigils)
}
