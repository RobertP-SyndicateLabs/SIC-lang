package compiler

import (
	"maps"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCompactSigilStorageMatchesMap(t *testing.T) {
	factories := []func(sigilTable){
		func(dst sigilTable) { storeSigilBinding(dst, "third", sigilEntry{raw: "new"}, false) },
		func(dst sigilTable) {
			snapshot := newSigilTable()
			storeSigilBinding(snapshot, "third", sigilEntry{raw: "copied"}, false)
			copySigilEntries(dst, snapshot)
		},
		func(dst sigilTable) {
			restoreSigilBinding(dst, "third", bindingSnapshot{entry: sigilEntry{raw: ""}, existed: true})
		},
		func(dst sigilTable) { deleteSigilEntry(dst, "private") },
		func(dst sigilTable) { _ = visibleSnapshot(dst) },
		func(dst sigilTable) { rangeSigilRepresentations(dst, func(string, sigilEntry) {}) },
	}
	for _, forceSpill := range factories {
		compact := newCompactSigilTable()
		old := newSigilTable()
		value := canonicalEntry(valueFromInt64(17))
		for _, tab := range []sigilTable{compact, old} {
			storeSigilBinding(tab, "private", value, true)
			// A normal mutation preserves the previous visibility marker.
			storeSigilBinding(tab, "private", value, false)
		}
		if compact.entries != nil || countSigilEntries(compact) != 2 ||
			!lookupSigilInvisibility(compact, "private") {
			t.Fatal("protected binding did not stay inline with exact marker")
		}
		got, exists, hidden := readSigilBinding(compact, "private")
		if got != value || !exists || !hidden ||
			captureSigilBinding(compact, "private") != captureSigilBinding(old, "private") {
			t.Fatal("inline reads changed binding or marker")
		}
		if !maps.Equal(snapshotSigilEntries(compact).entries, snapshotSigilEntries(old).entries) ||
			compact.entries != nil {
			t.Fatal("raw snapshot changed compact contents")
		}

		forceSpill(compact)
		forceSpill(old)
		if compact.entries == nil || compact.compact[0].used || compact.compact[1].used ||
			!maps.Equal(snapshotSigilEntries(compact).entries, snapshotSigilEntries(old).entries) ||
			!maps.Equal(visibleSnapshot(compact).entries, visibleSnapshot(old).entries) {
			t.Fatal("spilling changed storage or visibility")
		}
	}
}

func TestCompactSigilSnapshotDoesNotChangeAfterSpill(t *testing.T) {
	tab := newCompactSigilTable()
	storeSigilBinding(tab, "a", sigilEntry{raw: ""}, false)
	storeSigilBinding(tab, "b", canonicalEntry(valueFromInt64(7)), false)
	snapshot := snapshotSigilEntries(tab)
	storeSigilBinding(tab, "c", sigilEntry{raw: "three"}, false)
	prior, ok := lookupSigilEntry(snapshot, "a")
	if !ok || prior != "" || countSigilEntries(snapshot) != 2 || countSigilEntries(tab) != 3 {
		t.Fatal("spill modified original snapshot or lost the empty entry")
	}
}

func TestCompactInvocationFrameEligibility(t *testing.T) {
	params := []canonical.Parameter{{}, {}}
	for _, tc := range []struct {
		work    canonical.Undertaking
		compact bool
	}{
		{canonical.Undertaking{}, false},
		{canonical.Undertaking{Parameters: params}, true},
		{canonical.Undertaking{Parameters: params[:1]}, true},
		{canonical.Undertaking{Parameters: append(params, canonical.Parameter{})}, false},
		{canonical.Undertaking{Parameters: params, Sealed: true}, false},
		{canonical.Undertaking{Parameters: params, BroadContext: true}, false},
	} {
		args := make([]canonicalArgument, len(tc.work.Parameters))
		if (newCanonicalInvocationFrame(&tc.work, args).sigils.compact != nil) != tc.compact {
			t.Fatalf("wrong storage choice: %+v", tc.work)
		}
	}
}

func TestCompactInvocationFrameDoesNotChooseKnownSpill(t *testing.T) {
	two := &canonical.Undertaking{Parameters: make([]canonical.Parameter, 2)}
	one := &canonical.Undertaking{Parameters: make([]canonical.Parameter, 1)}
	args := []canonicalArgument{{tainted: true}, {}}
	if newCanonicalInvocationFrame(two, args).sigils.compact != nil {
		t.Fatal("two payloads plus a visibility marker cannot fit")
	}
	if newCanonicalInvocationFrame(one, args[:1]).sigils.compact == nil {
		t.Fatal("one payload plus a marker should fit")
	}
}

func TestCompactVisibleSnapshotDuringMutation(t *testing.T) {
	tab := newCompactSigilTable()
	storeSigilBinding(tab, "hidden", sigilEntry{raw: "secret"}, true)
	ready := make(chan struct{})
	done := make(chan bool, 1)
	go func() {
		<-ready
		for i := 0; i < 500; i++ {
			snapshot := visibleSnapshot(tab)
			if _, ok := lookupSigilEntry(snapshot, "hidden"); ok {
				done <- false
				return
			}
		}
		done <- true
	}()
	close(ready)
	for i := 0; i < 500; i++ {
		storeSigilBinding(tab, "hidden", canonicalEntry(valueFromInt64(int64(i))), false)
		if i == 200 {
			storeSigilBinding(tab, "public", sigilEntry{raw: "visible"}, false)
		}
	}
	if !<-done {
		t.Fatal("compact storage or its materialization disclosed a protected binding")
	}
	if value, ok := lookupSigilEntry(visibleSnapshot(tab), "public"); !ok || value != "visible" {
		t.Fatal("the visible binding was not published after materialization")
	}
}
