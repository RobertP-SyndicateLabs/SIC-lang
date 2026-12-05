package compiler

// Fixture access is intentionally independent of the production storage
// primitives so behavioral assertions can observe actual backing state.

func fixtureNewSigilTable() sigilTable {
	return make(sigilTable)
}

func fixtureWriteSigilEntry(sigils sigilTable, name, value string) {
	sigils[name] = value
}

func fixtureLookupSigilEntry(sigils sigilTable, name string) (string, bool) {
	value, exists := sigils[name]
	return value, exists
}

func fixtureSigilTableFromEntries(entries map[string]string) sigilTable {
	if entries == nil {
		return nil
	}
	sigils := make(sigilTable, len(entries))
	for name, value := range entries {
		sigils[name] = value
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
		snapshot[name] = value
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
