package compiler

// Fixture access is intentionally independent of the production storage
// primitives so behavioral assertions can observe actual backing state.

func fixtureNewSigilTable() sigilTable {
	return &sigilEnvironment{entries: make(map[string]sigilEntry)}
}

func fixtureWriteSigilEntry(sigils sigilTable, name, value string) {
	fixtureBacking(sigils)[name] = sigilEntry{raw: value}
}

func fixtureLookupSigilEntry(sigils sigilTable, name string) (string, bool) {
	value, exists := fixtureBacking(sigils)[name]
	return fixtureEntryText(value), exists
}

func fixtureSigilTableFromEntries(entries map[string]string) sigilTable {
	if entries == nil {
		return nil
	}
	sigils := &sigilEnvironment{entries: make(map[string]sigilEntry, len(entries))}
	for name, value := range entries {
		fixtureBacking(sigils)[name] = sigilEntry{raw: value}
	}
	return sigils
}

// fixtureSnapshotSigilEntries captures complete raw
// backing state independently of production storage.
func fixtureSnapshotSigilEntries(sigils sigilTable) map[string]string {
	if sigils == nil {
		return nil
	}

	snapshot := make(map[string]string, len(fixtureBacking(sigils)))
	for name, value := range fixtureBacking(sigils) {
		snapshot[name] = fixtureEntryText(value)
	}
	return snapshot
}

// fixtureDeleteSigilEntry removes one raw backing entry.
func fixtureDeleteSigilEntry(sigils sigilTable, name string) {
	delete(fixtureBacking(sigils), name)
}

// fixtureCountSigilEntries counts all raw backing entries.
func fixtureCountSigilEntries(sigils sigilTable) int {
	return len(fixtureBacking(sigils))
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

// Independent access to actual backing state.
// Only use with stable, exclusively controlled fixtures.
func fixtureBacking(sigils sigilTable) map[string]sigilEntry {
	if sigils == nil {
		return nil
	}
	return sigils.entries
}
