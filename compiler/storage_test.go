package compiler

import (
	"reflect"
	"testing"
)

func TestStorageConstruction(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		env := newSigilTable()
		if env == nil || fixtureCountSigilEntries(env) != 0 {
			t.Fatal("expected initialized empty environment")
		}
	})

	t.Run("Writable", func(t *testing.T) {
		env := newSigilTable()
		fixtureWriteSigilEntry(env, "alpha", "original")

		if got, _ := fixtureLookupSigilEntry(env, "alpha"); got != "original" {
			t.Fatal("environment is not writable")
		}
	})

	t.Run("Independent", func(t *testing.T) {
		first := newSigilTable()
		second := newSigilTable()

		fixtureWriteSigilEntry(first, "alpha", "first")

		if _, exists := fixtureLookupSigilEntry(second, "alpha"); exists {
			t.Fatal("independent environment shares state")
		}
	})

	t.Run("RepeatedConstruction", func(t *testing.T) {
		first := newSigilTable()
		fixtureWriteSigilEntry(first, "alpha", "first")

		second := newSigilTable()
		fixtureWriteSigilEntry(second, "alpha", "second")

		if got, _ := fixtureLookupSigilEntry(first, "alpha"); got != "first" {
			t.Fatal("construction modified predecessor")
		}
	})
}

func TestStorageLookup(t *testing.T) {
	cases := []struct {
		name   string
		env    sigilTable
		key    string
		want   string
		exists bool
	}{
		{"Missing", fixtureNewSigilTable(), "alpha", "", false},
		{"Empty", fixtureSigilTableFromEntries(map[string]string{"alpha": ""}), "alpha", "", true},
		{"NumericText", fixtureSigilTableFromEntries(map[string]string{"alpha": "00123"}), "alpha", "00123", true},
		{"BooleanText", fixtureSigilTableFromEntries(map[string]string{"alpha": "TrUe"}), "alpha", "TrUe", true},
		{"Whitespace", fixtureSigilTableFromEntries(map[string]string{"alpha": " \t\n "}), "alpha", " \t\n ", true},
		{"ArbitraryBytes", fixtureSigilTableFromEntries(map[string]string{"alpha": "\x00\xff"}), "alpha", "\x00\xff", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := fixtureSnapshotSigilEntries(tc.env)
			got, exists := lookupSigilEntry(tc.env, tc.key)

			if got != tc.want || exists != tc.exists {
				t.Fatalf(
					"lookup = (%q, %v), want (%q, %v)",
					got, exists, tc.want, tc.exists,
				)
			}

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(tc.env), before) {
				t.Fatal("lookup modified environment")
			}
		})
	}
}

func TestStorageAssignment(t *testing.T) {
	cases := []struct {
		name     string
		value    string
		initial  sigilTable
		expected map[string]string
	}{
		{
			"Create", "alpha",
			fixtureNewSigilTable(),
			map[string]string{"target": "alpha"},
		},
		{
			"Replace", "new",
			fixtureSigilTableFromEntries(map[string]string{"target": "old"}),
			map[string]string{"target": "new"},
		},
		{
			"Empty", "",
			fixtureSigilTableFromEntries(map[string]string{"target": "old"}),
			map[string]string{"target": ""},
		},
		{
			"ExactBytes", " \x00\xffΩ\n ",
			fixtureNewSigilTable(),
			map[string]string{"target": " \x00\xffΩ\n "},
		},
		{
			"PreserveOtherEntries", "new",
			fixtureSigilTableFromEntries(map[string]string{"target": "old", "other": "keep"}),
			map[string]string{"target": "new", "other": "keep"},
		},
		{
			"PreserveVisibilityMarker", "new",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                       "old",
				"__SIC_META_INVISIBLE__target": "",
			}),
			map[string]string{
				"target":                       "new",
				"__SIC_META_INVISIBLE__target": "",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writeSigilEntry(tc.initial, "target", tc.value)

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(tc.initial), tc.expected) {
				t.Fatal("assignment did not preserve exact state")
			}
		})
	}
}

func TestStorageDeletion(t *testing.T) {
	cases := []struct {
		name     string
		initial  sigilTable
		expected map[string]string
	}{
		{
			"Existing",
			fixtureSigilTableFromEntries(map[string]string{"target": "old"}),
			map[string]string{},
		},
		{
			"Missing",
			fixtureSigilTableFromEntries(map[string]string{"other": "keep"}),
			map[string]string{"other": "keep"},
		},
		{
			"Empty",
			fixtureSigilTableFromEntries(map[string]string{"target": ""}),
			map[string]string{},
		},
		{
			"ExactEntryOnly",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                       "old",
				"other":                        "keep",
				"__SIC_META_INVISIBLE__target": "custom",
			}),
			map[string]string{
				"other":                        "keep",
				"__SIC_META_INVISIBLE__target": "custom",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			deleteSigilEntry(tc.initial, "target")

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(tc.initial), tc.expected) {
				t.Fatal("deletion changed unexpected state")
			}
		})
	}
}

func TestStorageSnapshots(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		env := fixtureNewSigilTable()
		snapshot := snapshotSigilEntries(env)

		if snapshot == nil || fixtureCountSigilEntries(snapshot) != 0 {
			t.Fatal("expected initialized empty snapshot")
		}
	})

	t.Run("ExactEntries", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"empty":   "",
			"numeric": "00123",
			"bytes":   "\x00\xff",
		})

		snapshot := snapshotSigilEntries(env)

		if fixtureCountSigilEntries(snapshot) != fixtureCountSigilEntries(env) {
			t.Fatal("snapshot inventory mismatch")
		}

		for key, want := range fixtureSnapshotSigilEntries(env) {
			got, exists := fixtureLookupSigilEntry(snapshot, key)

			if !exists || got != want {
				t.Fatal("snapshot payload mismatch")
			}
		}
	})

	t.Run("Metadata", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"__SIC_META_INVISIBLE__alpha": "",
			"__SIC_IN_OMEN_TRY":           "custom",
			"__OMEN__:failure":            "1",
			"__SIC_SEAL__MAIN":            "seal",
			"__SIC_CHOIR_DEFAULT_SEAL":    "default",
			"RESPONSE_BODY":               "",
		})

		snapshot := snapshotSigilEntries(env)

		if fixtureCountSigilEntries(snapshot) != fixtureCountSigilEntries(env) {
			t.Fatal("metadata inventory mismatch")
		}

		for key, want := range fixtureSnapshotSigilEntries(env) {
			got, exists := fixtureLookupSigilEntry(snapshot, key)

			if !exists || got != want {
				t.Fatal("metadata was lost or modified")
			}
		}
	})

	t.Run("SourceMutation", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{"alpha": "original"})
		snapshot := snapshotSigilEntries(env)

		fixtureWriteSigilEntry(env, "alpha", "changed")
		fixtureWriteSigilEntry(env, "new", "new")

		if got, _ := fixtureLookupSigilEntry(snapshot, "alpha"); got != "original" {
			t.Fatal("source mutation reached snapshot")
		}

		if _, exists := fixtureLookupSigilEntry(snapshot, "new"); exists {
			t.Fatal("source insertion reached snapshot")
		}
	})

	t.Run("SnapshotMutation", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{"alpha": "original"})
		snapshot := snapshotSigilEntries(env)

		fixtureWriteSigilEntry(snapshot, "alpha", "changed")
		fixtureWriteSigilEntry(snapshot, "new", "new")

		if got, _ := fixtureLookupSigilEntry(env, "alpha"); got != "original" {
			t.Fatal("snapshot mutation reached source")
		}

		if _, exists := fixtureLookupSigilEntry(env, "new"); exists {
			t.Fatal("snapshot insertion reached source")
		}
	})

	t.Run("SnapshotDeletion", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{"alpha": "original"})
		snapshot := snapshotSigilEntries(env)

		fixtureDeleteSigilEntry(snapshot, "alpha")

		if got, _ := fixtureLookupSigilEntry(env, "alpha"); got != "original" {
			t.Fatal("snapshot deletion reached source")
		}
	})
}

func TestStorageCompatibility(t *testing.T) {
	t.Run("NilLookup", func(t *testing.T) {
		got, exists := lookupSigilEntry(nil, "alpha")

		if got != "" || exists {
			t.Fatal("nil lookup must report absence")
		}
	})

	t.Run("NilDeletion", func(t *testing.T) {
		deleteSigilEntry(nil, "alpha")
	})

	t.Run("NilSnapshot", func(t *testing.T) {
		snapshot := snapshotSigilEntries(nil)

		if snapshot == nil || fixtureCountSigilEntries(snapshot) != 0 {
			t.Fatal("nil source must produce empty snapshot")
		}
	})

	t.Run("EmptyName", func(t *testing.T) {
		env := fixtureNewSigilTable()

		writeSigilEntry(env, "", "payload")

		got, exists := lookupSigilEntry(env, "")

		if got != "payload" || !exists {
			t.Fatal("empty key compatibility changed")
		}

		deleteSigilEntry(env, "")

		if fixtureCountSigilEntries(env) != 0 {
			t.Fatal("empty key deletion failed")
		}
	})
}
