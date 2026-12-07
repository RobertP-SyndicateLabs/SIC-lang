package compiler

// Fixture access is intentionally independent of the production storage
// primitives so behavioral assertions can observe actual backing state.

func fixtureNewSigilTable() sigilTable {
	return make(sigilTable)
}

func fixtureWriteSigilEntry(sigils sigilTable, name, value string) {
	sigils[name] = sigilEntry{raw: value}
}

func fixtureLookupSigilEntry(sigils sigilTable, name string) (string, bool) {
	value, exists := sigils[name]
	return fixtureEntryText(value), exists
}

func fixtureSigilTableFromEntries(entries map[string]string) sigilTable {
	if entries == nil {
		return nil
	}
	sigils := make(sigilTable, len(entries))
	for name, value := range entries {
		sigils[name] = sigilEntry{raw: value}
	}
	return sigils
}

// fixtureSnapshotSigilEntries captures complete raw
// backing state independently of production storage.
func fixtureSnapshotSigilEntries(sigils sigilTable) map[string]string {
	if sigils == nil {
		return nil
	}

	snapshot := make(map[string]string, len(sigils))
	for name, value := range sigils {
		snapshot[name] = fixtureEntryText(value)
	}
	return snapshot
}

// fixtureDeleteSigilEntry removes one raw backing entry.
func fixtureDeleteSigilEntry(sigils sigilTable, name string) {
	delete(sigils, name)
}

// fixtureCountSigilEntries counts all raw backing entries.
func fixtureCountSigilEntries(sigils sigilTable) int {
	return len(sigils)
}

// Observe backing state without invoking production
// storage access or canonical rendering.
func fixtureEntryText(entry sigilEntry) string {
	if entry.canonical == nil {
		return entry.raw
	}

	if entry.canonical.kind != valueInteger {
		panic("unexpected fixture canonical domain")
	}

	return entry.canonical.i.String()
}
