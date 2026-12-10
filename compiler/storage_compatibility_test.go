package compiler

import (
	"reflect"
	"testing"
)

func TestStorageCompatibilityHardening(t *testing.T) {
	mustPanic := func(t *testing.T, action func()) {
		t.Helper()

		defer func() {
			if recover() == nil {
				t.Fatal("expected existing nil-map panic")
			}
		}()

		action()
	}

	t.Run("NilAssignment", func(t *testing.T) {
		mustPanic(t, func() {
			writeSigilEntry(nil, "target", "value")
		})
	})

	t.Run("NilEmptyNameAssignment", func(t *testing.T) {
		mustPanic(t, func() {
			writeSigilEntry(nil, "", "")
		})
	})

	t.Run("NilEmptyRestoration", func(t *testing.T) {
		restoreSigilBinding(
			nil, "target", bindingSnapshot{},
		)
	})

	t.Run("NilPayloadRestoration", func(t *testing.T) {
		mustPanic(t, func() {
			restoreSigilBinding(
				nil, "target",
				bindingSnapshot{
					entry:   sigilEntry{raw: ""},
					existed: true,
				},
			)
		})
	})

	t.Run("NilMarkerRestoration", func(t *testing.T) {
		mustPanic(t, func() {
			restoreSigilBinding(
				nil, "target",
				bindingSnapshot{
					marker:       sigilEntry{raw: ""},
					hadInvisible: true,
				},
			)
		})
	})

	t.Run("EmptyNameCapture", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"":                       "00123",
			"__SIC_META_INVISIBLE__": "",
			"other":                  "preserved",
		})

		expected := bindingSnapshot{
			entry:        sigilEntry{raw: "00123"},
			marker:       sigilEntry{raw: ""},
			existed:      true,
			hadInvisible: true,
		}

		got := captureSigilBinding(env, "")

		if got != expected {
			t.Fatal("empty-name capture lost state")
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), map[string]string{
			"":                       "00123",
			"__SIC_META_INVISIBLE__": "",
			"other":                  "preserved",
		}) {
			t.Fatal("empty-name capture modified state")
		}
	})

	t.Run("EmptyNameRestoration", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"":                       "temporary",
			"__SIC_META_INVISIBLE__": "temporary",
			"other":                  "preserved",
		})

		restoreSigilBinding(
			env, "",
			bindingSnapshot{
				entry:        sigilEntry{raw: ""},
				marker:       sigilEntry{raw: "custom"},
				existed:      true,
				hadInvisible: true,
			},
		)

		expected := map[string]string{
			"":                       "",
			"__SIC_META_INVISIBLE__": "custom",
			"other":                  "preserved",
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), expected) {
			t.Fatal("empty-name restoration lost state")
		}
	})

	t.Run("MetadataKeyLookup", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"target":                       "secret",
			"__SIC_META_INVISIBLE__target": "",
		})

		got, exists := lookupSigilEntry(
			env, "__SIC_META_INVISIBLE__target",
		)

		if got != "" || !exists {
			t.Fatal("raw metadata presence was lost")
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), map[string]string{
			"target":                       "secret",
			"__SIC_META_INVISIBLE__target": "",
		}) {
			t.Fatal("metadata lookup modified state")
		}
	})

	t.Run("MetadataKeyAssignment", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"target":                       "secret",
			"__SIC_META_INVISIBLE__target": "1",
			"other":                        "preserved",
		})

		writeSigilEntry(
			env,
			"__SIC_META_INVISIBLE__target",
			" \x00\xff ",
		)

		expected := map[string]string{
			"target":                       "secret",
			"__SIC_META_INVISIBLE__target": " \x00\xff ",
			"other":                        "preserved",
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), expected) {
			t.Fatal("raw metadata assignment changed state")
		}
	})

	t.Run("MetadataKeyDeletion", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"target":                       "secret",
			"__SIC_META_INVISIBLE__target": "",
			"__SIC_META_INVISIBLE__other":  "custom",
			"other":                        "preserved",
		})

		deleteSigilEntry(
			env, "__SIC_META_INVISIBLE__target",
		)

		expected := map[string]string{
			"target":                      "secret",
			"__SIC_META_INVISIBLE__other": "custom",
			"other":                       "preserved",
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), expected) {
			t.Fatal("raw metadata deletion changed state")
		}
	})
}
