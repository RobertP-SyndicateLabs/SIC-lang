package compiler

// compactSigils is enabled only for an ordinary small canonical invocation.
// Each slot still represents one exact R4 key, including raw marker keys.
// The table pointer (storage identity) never changes when the slots spill.
type compactSigilSlot struct {
	name  string
	value sigilEntry
	used  bool
}

type compactSigilEnvironment struct {
	env   sigilEnvironment
	slots [2]compactSigilSlot
}

func newCompactSigilTable() sigilTable {
	table := new(compactSigilEnvironment)
	table.env.compact = &table.slots
	table.env.markerFree = true
	return &table.env
}

// lookupLocked requires a read or write lock (or isolated construction).
func (table *sigilEnvironment) lookupLocked(key string) (sigilEntry, bool) {
	if table.entries != nil || table.compact == nil {
		entry, ok := table.entries[key]
		return entry, ok
	}
	for i := range table.compact {
		slot := &table.compact[i]
		if slot.used && slot.name == key {
			return slot.value, true
		}
	}
	return sigilEntry{}, false
}

// materializeLocked requires the exclusive lock. The storage key and entry
// identities stay intact; the inline copies are cleared on spill.
func (table *sigilEnvironment) materializeLocked() {
	if table.entries != nil {
		return
	}
	table.entries = make(map[string]sigilEntry)
	if table.compact == nil {
		return
	}
	for i := range table.compact {
		slot := &table.compact[i]
		if slot.used {
			table.entries[slot.name] = slot.value
			*slot = compactSigilSlot{}
		}
	}
}

// writeLocked preserves the existing marker namespace; it is not an
// alternate publication path. Callers still invalidate under the same lock.
func (table *sigilEnvironment) writeLocked(key string, entry sigilEntry) {
	if table.entries == nil && table.compact != nil {
		free := -1
		for i := range table.compact {
			slot := &table.compact[i]
			if !slot.used {
				free = i
			} else if slot.name == key {
				slot.value = entry
				return
			}
		}
		if free >= 0 {
			table.compact[free] = compactSigilSlot{name: key, value: entry, used: true}
			return
		}
	}
	table.materializeLocked()
	table.entries[key] = entry
}
