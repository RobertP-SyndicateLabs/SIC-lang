package compiler

import (
	"maps"
	"strings"
	"sync"
	"sync/atomic"
)

// sigilEnvironment owns the existing R4 representation.
// A single computational owner performs mutations.
// Concurrent observers acquire coherent read-only snapshots.
// visibleGeneration is immutable after publication.
type visibleGeneration struct {
	entries map[string]sigilEntry
}

type sigilEnvironment struct {
	generation atomic.Pointer[visibleGeneration]
	mu         sync.RWMutex
	entries    map[string]sigilEntry
	compact    *[2]compactSigilSlot // set only during compact construction

	// True only when this table has never accepted any raw marker key.
	// False means unknown, not necessarily protected. Shared readers hold mu.
	// Only a fresh, unshared iteration table may be read without mu, and only
	// until its first marker. All paths that add a marker clear this under mu.
	markerFree bool

	// Set during fresh frame construction for allow-listed synchronous bodies.
	// No other goroutine may access the table while this fast path is eligible.
	privateIteration bool
}

// storageBacking preserves historical nil-map behavior.
// Callers require appropriate protection or exclusive ownership.
// The returned backing must not escape storage operations.
func storageBacking(sigils sigilTable) map[string]sigilEntry {
	if sigils == nil {
		return nil
	}
	if sigils.compact != nil {
		// Keep exact live-map traversal behavior for existing callers.
		sigils.mu.Lock()
		sigils.materializeLocked()
		sigils.mu.Unlock()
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

	// Explicit qualification for the historical ALTAR
	// response boundary. Zero is not qualified.
	//
	// This does not alter computational identity,
	// ordinary visibility, or invocation authority.
	responseEligible bool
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
	entry, exists := captureSigilEntry(sigils, name)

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
	storeSigilBinding(sigils, name, sigilEntry{canonical: &retained}, false)
}

// captureSigilEntry preserves representation without realization.
// Visibility and invocation authority remain caller responsibilities.
func captureSigilEntry(
	sigils sigilTable, name string,
) (sigilEntry, bool) {
	if sigils == nil {
		return sigilEntry{}, false
	}

	if sigils.privateIteration && sigils.markerFree {
		return sigils.lookupLocked(name)
	}
	sigils.mu.RLock()
	entry, exists := sigils.lookupLocked(name)
	sigils.mu.RUnlock()

	return entry, exists
}

// transferSigilEntry installs an independent binding to an
// immutable representation. It does not transfer metadata.
func transferSigilEntry(
	dst sigilTable, name string, entry sigilEntry,
) {
	storeSigilBinding(dst, name, entry, false)
}

// bindInvocationParameter transfers computational representation and
// protection, never response-publication eligibility. The invocation
// caller remains responsible for admission and parameter validation.
func bindInvocationParameter(
	dst sigilTable, name string, entry sigilEntry, protect bool,
) {
	entry.responseEligible = false
	storeSigilBinding(dst, name, entry, protect)
}

// storeSigilBinding replaces the exact payload representation.
// A false protection request preserves existing metadata.
// A true protection request establishes the historical marker.
// Payload and protection are committed under one exclusive lock.
func storeSigilBinding(
	sigils sigilTable,
	name string,
	entry sigilEntry,
	protect bool,
) {
	// Preserve the historical nil-map assignment panic.
	if sigils == nil {
		var absent map[string]sigilEntry
		absent[""] = sigilEntry{}
	}

	sigils.mu.Lock()
	sigils.generation.Store(nil)
	defer sigils.mu.Unlock()

	if sigils.markerFree && (protect || strings.HasPrefix(name, sicInvisibleMetaPrefix)) {
		sigils.markerFree = false
	}
	if sigils.entries == nil && sigils.compact != nil {
		sigils.writeLocked(name, entry)
		if protect && name != "" {
			sigils.writeLocked(sicInvisibleMetaPrefix+name, sigilEntry{raw: "1"})
		}
		return
	}
	if sigils.entries == nil {
		sigils.entries = make(map[string]sigilEntry)
	}
	sigils.entries[name] = entry
	if protect && name != "" {
		sigils.entries[sicInvisibleMetaPrefix+name] = sigilEntry{raw: "1"}
	}
}

// rangeSigilRepresentations visits entries without rendering.
// The caller determines eligibility before transferring them.
// The caller must own mutation or observe an immutable environment.
// No lock is held across the callback.
func rangeSigilRepresentations(
	sigils sigilTable,
	visit func(name string, entry sigilEntry),
) {
	for name, entry := range storageBacking(sigils) {
		visit(name, entry)
	}
}

// newLazySigilTable keeps the lock and snapshot state but defers allocating
// the backing map. Canonical lexical passages often never bind a local SIGIL.
func newLazySigilTable() sigilTable {
	return &sigilEnvironment{markerFree: true}
}

// newSigilTable constructs an independent initialized environment.
func newSigilTable() sigilTable {
	return newSigilTableWithCapacity(0)
}

// lookupSigilEntry preserves exact payload and entry existence.
func lookupSigilEntry(sigils sigilTable, name string) (string, bool) {
	value, exists := captureSigilEntry(sigils, name)
	return value.text(), exists
}

// writeSigilEntry replaces only the specified raw entry.
// Existing metadata and unrelated entries remain unchanged.
func writeSigilEntry(sigils sigilTable, name string, value string) {
	storeSigilBinding(sigils, name, sigilEntry{raw: value}, false)
}

// deleteSigilEntry removes only the specified raw entry.
func deleteSigilEntry(sigils sigilTable, name string) {
	if sigils == nil {
		return
	}

	sigils.mu.Lock()
	sigils.generation.Store(nil)
	if sigils.compact != nil {
		sigils.materializeLocked()
	}
	delete(sigils.entries, name)
	sigils.mu.Unlock()
}

// snapshotSigilEntries returns an independent complete environment.
// Raw metadata, empty entries and exact payload bytes are preserved.
func snapshotSigilEntries(sigils sigilTable) sigilTable {
	if sigils == nil {
		return newSigilTable()
	}

	sigils.mu.RLock()
	defer sigils.mu.RUnlock()

	if sigils.entries == nil && sigils.compact != nil {
		snapshot := newSigilTableWithCapacity(len(sigils.compact))
		snapshot.markerFree = sigils.markerFree
		for _, slot := range sigils.compact {
			if slot.used {
				snapshot.entries[slot.name] = slot.value
			}
		}
		return snapshot
	}
	snapshot := newSigilTableWithCapacity(len(sigils.entries))
	snapshot.markerFree = sigils.markerFree

	for name, value := range sigils.entries {
		snapshot.entries[name] = value
	}

	return snapshot
}

// captureSigilBinding observes payload and metadata coherently,
// retaining their independent existence and exact representations.
func captureSigilBinding(sigils sigilTable, name string) bindingSnapshot {
	if sigils == nil {
		return bindingSnapshot{}
	}

	sigils.mu.RLock()
	defer sigils.mu.RUnlock()

	entry, existed := sigils.lookupLocked(name)
	marker, hadInvisible := sigils.lookupLocked(sicInvisibleMetaPrefix + name)

	return bindingSnapshot{
		entry:        entry,
		marker:       marker,
		existed:      existed,
		hadInvisible: hadInvisible,
	}
}

// readSigilBinding resolves the payload and presence-only visibility under
// the same lock. Unlike a lifetime/effect snapshot, a lexical read needs no
// raw marker, and a missing entry has no local visibility to consult.
func readSigilBinding(sigils sigilTable, name string) (sigilEntry, bool, bool) {
	if sigils == nil {
		return sigilEntry{}, false, false
	}

	if sigils.privateIteration && sigils.markerFree {
		entry, exists := sigils.lookupLocked(name)
		return entry, exists, false
	}
	sigils.mu.RLock()
	entry, exists := sigils.lookupLocked(name)
	protected := false
	if exists && !sigils.markerFree {
		_, protected = sigils.lookupLocked(sicInvisibleMetaPrefix + name)
	}
	sigils.mu.RUnlock()
	return entry, exists, protected
}

// restoreSigilBinding restores the exact predecessor binding.
// Entry absence and empty payloads remain distinct.
func restoreSigilBinding(
	sigils sigilTable,
	name string,
	snapshot bindingSnapshot,
) {
	if sigils == nil {
		if snapshot.existed || snapshot.hadInvisible {
			var absent map[string]sigilEntry
			absent[""] = sigilEntry{}
		}
		return
	}

	sigils.mu.Lock()
	sigils.generation.Store(nil)
	defer sigils.mu.Unlock()

	if sigils.compact != nil || (sigils.entries == nil && (snapshot.existed || snapshot.hadInvisible)) {
		sigils.materializeLocked()
	}

	if sigils.markerFree && (snapshot.hadInvisible ||
		(snapshot.existed && strings.HasPrefix(name, sicInvisibleMetaPrefix))) {
		sigils.markerFree = false
	}
	if snapshot.existed {
		sigils.entries[name] = snapshot.entry
	} else {
		delete(sigils.entries, name)
	}

	metaKey := sicInvisibleMetaPrefix + name

	if snapshot.hadInvisible {
		sigils.entries[metaKey] = snapshot.marker
	} else {
		delete(sigils.entries, metaKey)
	}
}

// rangeSigilEntries visits raw entries using live map traversal
// semantics. It does not snapshot, sort, or filter entries.
// Only the exclusive computational owner may mutate during traversal.
// Concurrent read-only snapshot observers are permitted.
// No lock is held across the callback.
func rangeSigilEntries(sigils sigilTable, visit func(name, value string)) {
	for name, value := range storageBacking(sigils) {
		visit(name, value.text())
	}
}

// copySigilEntries merges all raw source entries into the destination.
// Existing unrelated destination entries remain unchanged.
func copySigilEntries(dst, src sigilTable) {
	if src == nil || dst == src {
		return
	}

	snapshot := snapshotSigilEntries(src)
	mergeSigilSnapshot(dst, snapshot)
}

// newSigilTableWithCapacity constructs an empty initialized environment
// with an internal allocation hint.
func newSigilTableWithCapacity(capacity int) sigilTable {
	return &sigilEnvironment{entries: make(map[string]sigilEntry, capacity), markerFree: true}
}

// countSigilEntries returns the number of raw stored entries.
func countSigilEntries(sigils sigilTable) int {
	if sigils == nil {
		return 0
	}

	sigils.mu.RLock()
	count := len(sigils.entries)
	if sigils.entries == nil && sigils.compact != nil {
		for _, slot := range sigils.compact {
			if slot.used {
				count++
			}
		}
	}
	sigils.mu.RUnlock()

	return count
}

// visibleSnapshot acquires a coherent visible-only environment.
// No representation is rendered during observation.
func visibleSnapshot(src sigilTable) sigilTable {
	if src == nil {
		return newSigilTable()
	}

	generation := acquireVisibleGeneration(src)

	// Every observer receives independent mutable storage.
	// Retained computational representations remain immutable.
	return &sigilEnvironment{
		entries: maps.Clone(generation.entries),
	}
}

// acquireVisibleGeneration returns an immutable observation.
// No mutable environment or backing map is published.
func acquireVisibleGeneration(src sigilTable) *visibleGeneration {
	if generation := src.generation.Load(); generation != nil {
		return generation
	}

	src.mu.Lock()
	defer src.mu.Unlock()

	// Another observer may have published while we waited.
	if generation := src.generation.Load(); generation != nil {
		return generation
	}

	if src.compact != nil {
		src.materializeLocked()
	}
	count := 0

	for name := range src.entries {
		if visibleEntryName(src.entries, name) {
			count++
		}
	}

	entries := make(map[string]sigilEntry, count)

	for name, entry := range src.entries {
		if visibleEntryName(src.entries, name) {
			entries[name] = entry
		}
	}

	generation := &visibleGeneration{entries: entries}

	src.generation.Store(generation)

	return generation
}

// Caller must protect the source or exclusively own it.
func visibleEntryName(
	entries map[string]sigilEntry,
	name string,
) bool {
	return !strings.HasPrefix(name, sicInvisibleMetaPrefix) &&
		!bindingMarkerPresent(entries, name)
}

// bindingMarkerPresent checks metadata presence without rendering.
// The caller must hold protection or exclusively own the backing.
func bindingMarkerPresent(
	entries map[string]sigilEntry,
	name string,
) bool {
	if name == "" {
		return false
	}

	var storage [256]byte
	key := storage[:0]
	key = append(key, sicInvisibleMetaPrefix...)
	key = append(key, name...)

	_, exists := entries[string(key)]
	return exists
}

// lookupSigilInvisibility synchronizes presence-only observation.
func lookupSigilInvisibility(
	sigils sigilTable,
	name string,
) bool {
	if sigils == nil || name == "" {
		return false
	}

	sigils.mu.RLock()
	var invisible bool
	if sigils.entries == nil && sigils.compact != nil {
		_, invisible = sigils.lookupLocked(sicInvisibleMetaPrefix + name)
	} else {
		invisible = bindingMarkerPresent(sigils.entries, name)
	}
	sigils.mu.RUnlock()

	return invisible
}

// Merge an independently owned, stable snapshot.
// The source must not be concurrently mutated.
func mergeSigilSnapshot(dst, snapshot sigilTable) {
	if snapshot == nil || len(snapshot.entries) == 0 {
		return
	}

	if dst == nil {
		var absent map[string]sigilEntry
		absent[""] = sigilEntry{}
	}

	dst.mu.Lock()
	dst.generation.Store(nil)
	defer dst.mu.Unlock()

	if dst.compact != nil {
		dst.materializeLocked()
	} else if dst.entries == nil {
		dst.entries = make(map[string]sigilEntry, len(snapshot.entries))
	}
	// Snapshot backing is stable; unknown always restores live marker lookups.
	dst.markerFree = dst.markerFree && snapshot.markerFree
	for name, entry := range snapshot.entries {
		dst.entries[name] = entry
	}
}
