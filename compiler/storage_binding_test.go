package compiler

import (
	"reflect"
	"testing"
)

func TestStorageBindingCapture(t *testing.T) {
	cases := []struct {
		name     string
		initial  sigilTable
		expected bindingSnapshot
	}{
		{
			"Missing",
			fixtureNewSigilTable(),
			bindingSnapshot{},
		},
		{
			"Empty",
			fixtureSigilTableFromEntries(map[string]string{"target": ""}),
			bindingSnapshot{
				existed: true,
			},
		},
		{
			"ExactText",
			fixtureSigilTableFromEntries(map[string]string{"target": "00123"}),
			bindingSnapshot{
				entry:   sigilEntry{raw: "00123"},
				existed: true,
			},
		},
		{
			"ArbitraryBytes",
			fixtureSigilTableFromEntries(map[string]string{"target": " \x00\xffΩ\n "}),
			bindingSnapshot{
				entry:   sigilEntry{raw: " \x00\xffΩ\n "},
				existed: true,
			},
		},
		{
			"Invisible",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                       "secret",
				"__SIC_META_INVISIBLE__target": "1",
			}),
			bindingSnapshot{
				entry:        sigilEntry{raw: "secret"},
				marker:       sigilEntry{raw: "1"},
				existed:      true,
				hadInvisible: true,
			},
		},
		{
			"EmptyVisibilityMarker",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                       "",
				"__SIC_META_INVISIBLE__target": "",
			}),
			bindingSnapshot{
				existed:      true,
				hadInvisible: true,
			},
		},
		{
			"CustomVisibilityMarker",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                       "secret",
				"__SIC_META_INVISIBLE__target": "custom",
			}),
			bindingSnapshot{
				entry:        sigilEntry{raw: "secret"},
				marker:       sigilEntry{raw: "custom"},
				existed:      true,
				hadInvisible: true,
			},
		},
		{
			"OrphanVisibilityMarker",
			fixtureSigilTableFromEntries(map[string]string{
				"__SIC_META_INVISIBLE__target": "custom",
			}),
			bindingSnapshot{
				marker:       sigilEntry{raw: "custom"},
				hadInvisible: true,
			},
		},
		{
			"NilEnvironment",
			nil,
			bindingSnapshot{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := fixtureSnapshotSigilEntries(tc.initial)

			got := captureSigilBinding(
				tc.initial, "target",
			)

			if got != tc.expected {
				t.Fatal("binding snapshot mismatch")
			}

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(tc.initial), before) {
				t.Fatal("capture modified environment")
			}
		})
	}
}

func TestStorageBindingRestore(t *testing.T) {
	cases := []struct {
		name     string
		snapshot bindingSnapshot
		expected map[string]string
	}{
		{
			"Missing",
			bindingSnapshot{},
			map[string]string{"other": "preserved"},
		},
		{
			"Empty",
			bindingSnapshot{
				existed: true,
			},
			map[string]string{
				"target": "",
				"other":  "preserved",
			},
		},
		{
			"Visible",
			bindingSnapshot{
				entry:   sigilEntry{raw: "original"},
				existed: true,
			},
			map[string]string{
				"target": "original",
				"other":  "preserved",
			},
		},
		{
			"Invisible",
			bindingSnapshot{
				entry:        sigilEntry{raw: "secret"},
				marker:       sigilEntry{raw: "1"},
				existed:      true,
				hadInvisible: true,
			},
			map[string]string{
				"target":                       "secret",
				"__SIC_META_INVISIBLE__target": "1",
				"other":                        "preserved",
			},
		},
		{
			"EmptyVisibilityMarker",
			bindingSnapshot{
				entry:        sigilEntry{raw: "original"},
				existed:      true,
				hadInvisible: true,
			},
			map[string]string{
				"target":                       "original",
				"__SIC_META_INVISIBLE__target": "",
				"other":                        "preserved",
			},
		},
		{
			"CustomVisibilityMarker",
			bindingSnapshot{
				entry:        sigilEntry{raw: "original"},
				marker:       sigilEntry{raw: "custom"},
				existed:      true,
				hadInvisible: true,
			},
			map[string]string{
				"target":                       "original",
				"__SIC_META_INVISIBLE__target": "custom",
				"other":                        "preserved",
			},
		},
		{
			"OrphanVisibilityMarker",
			bindingSnapshot{
				marker:       sigilEntry{raw: "custom"},
				hadInvisible: true,
			},
			map[string]string{
				"__SIC_META_INVISIBLE__target": "custom",
				"other":                        "preserved",
			},
		},
		{
			"ExactBytes",
			bindingSnapshot{
				entry:   sigilEntry{raw: " \x00\xffΩ\n "},
				existed: true,
			},
			map[string]string{
				"target": " \x00\xffΩ\n ",
				"other":  "preserved",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := fixtureSigilTableFromEntries(map[string]string{
				"target":                       "temporary",
				"__SIC_META_INVISIBLE__target": "temporary",
				"other":                        "preserved",
			})

			restoreSigilBinding(
				env, "target", tc.snapshot,
			)

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), tc.expected) {
				t.Fatal("complete binding restoration failed")
			}
		})
	}
}

func TestStorageBindingRoundTrip(t *testing.T) {
	cases := []struct {
		name    string
		initial sigilTable
	}{
		{
			"Missing",
			fixtureNewSigilTable(),
		},
		{
			"Empty",
			fixtureSigilTableFromEntries(map[string]string{"target": ""}),
		},
		{
			"Visible",
			fixtureSigilTableFromEntries(map[string]string{"target": "00123"}),
		},
		{
			"Invisible",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                       "secret",
				"__SIC_META_INVISIBLE__target": "1",
			}),
		},
		{
			"OrphanMarker",
			fixtureSigilTableFromEntries(map[string]string{
				"__SIC_META_INVISIBLE__target": "",
			}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expected := fixtureSnapshotSigilEntries(tc.initial)
			env := fixtureSigilTableFromEntries(expected)

			snapshot := captureSigilBinding(
				env, "target",
			)

			fixtureWriteSigilEntry(env, "target", "temporary")
			fixtureWriteSigilEntry(env, "__SIC_META_INVISIBLE__target", "changed")
			fixtureWriteSigilEntry(env, "unrelated", "preserved")

			expected["unrelated"] = "preserved"

			restoreSigilBinding(
				env, "target", snapshot,
			)

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), expected) {
				t.Fatal("binding round trip lost state")
			}

			restoreSigilBinding(
				env, "target", snapshot,
			)

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), expected) {
				t.Fatal("repeated restoration changed state")
			}
		})
	}
}

func TestStorageBindingIsolation(t *testing.T) {
	t.Run("IndependentSnapshots", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{"target": "first"})

		first := captureSigilBinding(env, "target")

		fixtureWriteSigilEntry(env, "target", "second")
		fixtureWriteSigilEntry(env, "__SIC_META_INVISIBLE__target", "custom")

		second := captureSigilBinding(env, "target")

		restoreSigilBinding(env, "target", first)

		expectedFirst := map[string]string{
			"target": "first",
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), expectedFirst) {
			t.Fatal("first snapshot was modified")
		}

		restoreSigilBinding(env, "target", second)

		expectedSecond := map[string]string{
			"target":                       "second",
			"__SIC_META_INVISIBLE__target": "custom",
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), expectedSecond) {
			t.Fatal("second snapshot was modified")
		}
	})

	t.Run("NestedRestoration", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"target":                       "original",
			"__SIC_META_INVISIBLE__target": "1",
		})

		outer := captureSigilBinding(env, "target")

		fixtureWriteSigilEntry(env, "target", "outer")
		fixtureDeleteSigilEntry(env, "__SIC_META_INVISIBLE__target")

		inner := captureSigilBinding(env, "target")

		fixtureWriteSigilEntry(env, "target", "inner")
		fixtureWriteSigilEntry(env, "__SIC_META_INVISIBLE__target", "custom")

		restoreSigilBinding(env, "target", inner)

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), map[string]string{
			"target": "outer",
		}) {
			t.Fatal("inner restoration failed")
		}

		restoreSigilBinding(env, "target", outer)

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), map[string]string{
			"target":                       "original",
			"__SIC_META_INVISIBLE__target": "1",
		}) {
			t.Fatal("outer restoration failed")
		}
	})

	t.Run("UnrelatedMetadata", func(t *testing.T) {
		env := fixtureSigilTableFromEntries(map[string]string{
			"target":                      "original",
			"__SIC_IN_OMEN_TRY":           "custom",
			"__OMEN__:failure":            "1",
			"__SIC_SEAL__MAIN":            "seal",
			"__SIC_CHOIR_DEFAULT_SEAL":    "default",
			"RESPONSE_BODY":               "",
			"__SIC_META_INVISIBLE__other": "1",
		})

		expected := fixtureSnapshotSigilEntries(env)

		snapshot := captureSigilBinding(env, "target")

		fixtureWriteSigilEntry(env, "target", "temporary")
		fixtureWriteSigilEntry(env, "__SIC_META_INVISIBLE__target", "1")

		restoreSigilBinding(env, "target", snapshot)

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), expected) {
			t.Fatal("unrelated metadata was modified")
		}
	})
}
