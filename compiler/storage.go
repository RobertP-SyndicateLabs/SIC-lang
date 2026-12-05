package compiler

// newSigilTable constructs an independent initialized environment.
func newSigilTable() sigilTable {
	return make(sigilTable)
}

// lookupSigilEntry preserves exact payload and entry existence.
func lookupSigilEntry(sigils sigilTable, name string) (string, bool) {
	value, exists := sigils[name]
	return value, exists
}

// writeSigilEntry replaces only the specified raw entry.
// Existing metadata and unrelated entries remain unchanged.
func writeSigilEntry(sigils sigilTable, name string, value string) {
	sigils[name] = value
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
		writeSigilEntry(snapshot, name, value)
	}

	return snapshot
}

// captureSigilBinding records payload and visibility metadata independently.
func captureSigilBinding(sigils sigilTable, name string) bindingSnapshot {
	value, existed := lookupSigilEntry(sigils, name)
	invisibleValue, hadInvisible := lookupSigilEntry(
		sigils, sicInvisibleMetaPrefix+name,
	)

	return bindingSnapshot{
		value:          value,
		existed:        existed,
		invisibleValue: invisibleValue,
		hadInvisible:   hadInvisible,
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
		writeSigilEntry(sigils, name, snapshot.value)
	} else {
		deleteSigilEntry(sigils, name)
	}

	metaKey := sicInvisibleMetaPrefix + name

	if snapshot.hadInvisible {
		writeSigilEntry(sigils, metaKey, snapshot.invisibleValue)
	} else {
		deleteSigilEntry(sigils, metaKey)
	}
}

// rangeSigilEntries visits raw entries using live map traversal
// semantics. It does not snapshot, sort, or filter entries.
func rangeSigilEntries(sigils sigilTable, visit func(name, value string)) {
	for name, value := range sigils {
		visit(name, value)
	}
}

// copySigilEntries merges all raw source entries into the destination.
// Existing unrelated destination entries remain unchanged.
func copySigilEntries(dst, src sigilTable) {
	rangeSigilEntries(src, func(name, value string) {
		writeSigilEntry(dst, name, value)
	})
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
