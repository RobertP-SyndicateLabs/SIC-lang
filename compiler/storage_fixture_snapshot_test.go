package compiler

import (
	"reflect"
	"testing"
)

func TestFixtureSnapshotSigilEntries(t *testing.T) {
	t.Run("NilEnvironment", func(t *testing.T) {
		var sigils sigilTable

		got := fixtureSnapshotSigilEntries(sigils)
		if got != nil {
			t.Fatal("nil environment produced a non-nil snapshot")
		}
	})

	t.Run("EmptyEnvironment", func(t *testing.T) {
		sigils := &sigilEnvironment{entries: make(map[string]sigilEntry)}

		got := fixtureSnapshotSigilEntries(sigils)
		if got == nil {
			t.Fatal("allocated environment produced a nil snapshot")
		}
		if len(got) != 0 {
			t.Fatal("empty environment produced entries")
		}
	})

	t.Run("CompleteRawState", func(t *testing.T) {
		sigils := fixtureSigilTableFromEntries(map[string]string{
			"":                                   "empty-name",
			"EMPTY":                              "",
			"TEXT":                               "  00042  ",
			"BYTES":                              "\x00\xff\n",
			"PROTECTED":                          "synthetic_probe",
			sicInvisibleMetaPrefix + "PROTECTED": "custom-marker",
			sicInvisibleMetaPrefix + "ORPHAN":    "",
			sicInvisibleMetaPrefix + "ABSENT":    "orphan-marker",
		})

		want := map[string]string{
			"":                                   "empty-name",
			"EMPTY":                              "",
			"TEXT":                               "  00042  ",
			"BYTES":                              "\x00\xff\n",
			"PROTECTED":                          "synthetic_probe",
			sicInvisibleMetaPrefix + "PROTECTED": "custom-marker",
			sicInvisibleMetaPrefix + "ORPHAN":    "",
			sicInvisibleMetaPrefix + "ABSENT":    "orphan-marker",
		}

		got := fixtureSnapshotSigilEntries(sigils)
		if !reflect.DeepEqual(got, want) {
			t.Fatal("snapshot did not preserve complete raw state")
		}
	})

	t.Run("SourceMutation", func(t *testing.T) {
		sigils := fixtureSigilTableFromEntries(map[string]string{
			"VALUE":                          "original",
			"REMOVE":                         "",
			sicInvisibleMetaPrefix + "VALUE": "original-marker",
		})

		got := fixtureSnapshotSigilEntries(sigils)

		fixtureWriteSigilEntry(sigils, "VALUE", "changed")
		delete(fixtureBacking(sigils), "REMOVE")
		fixtureWriteSigilEntry(sigils, "NEW", "added")
		fixtureWriteSigilEntry(sigils, sicInvisibleMetaPrefix+"VALUE", "changed-marker")

		want := map[string]string{
			"VALUE":                          "original",
			"REMOVE":                         "",
			sicInvisibleMetaPrefix + "VALUE": "original-marker",
		}

		if !reflect.DeepEqual(got, want) {
			t.Fatal("source mutation changed existing snapshot")
		}
	})

	t.Run("SnapshotMutation", func(t *testing.T) {
		sigils := fixtureSigilTableFromEntries(map[string]string{
			"VALUE":                          "original",
			"REMOVE":                         "",
			sicInvisibleMetaPrefix + "VALUE": "original-marker",
		})

		got := fixtureSnapshotSigilEntries(sigils)

		got["VALUE"] = "changed"
		delete(got, "REMOVE")
		got["NEW"] = "added"
		got[sicInvisibleMetaPrefix+"VALUE"] = "changed-marker"

		want := fixtureSigilTableFromEntries(map[string]string{
			"VALUE":                          "original",
			"REMOVE":                         "",
			sicInvisibleMetaPrefix + "VALUE": "original-marker",
		})

		if !reflect.DeepEqual(fixtureBacking(sigils), fixtureBacking(want)) {
			t.Fatal("snapshot mutation changed source environment")
		}
	})
}
