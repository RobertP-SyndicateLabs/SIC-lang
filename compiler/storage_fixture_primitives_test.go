package compiler

import (
	"reflect"
	"testing"
)

func TestFixtureDeleteSigilEntry(t *testing.T) {
	cases := []struct {
		name    string
		initial sigilTable
		key     string
		want    sigilTable
	}{
		{
			"ExistingEntry",
			fixtureSigilTableFromEntries(map[string]string{"target": "value", "other": "keep"}),
			"target",
			fixtureSigilTableFromEntries(map[string]string{"other": "keep"}),
		},
		{
			"MissingEntry",
			fixtureSigilTableFromEntries(map[string]string{"other": "keep"}),
			"target",
			fixtureSigilTableFromEntries(map[string]string{"other": "keep"}),
		},
		{
			"EmptyName",
			fixtureSigilTableFromEntries(map[string]string{"": "value", "other": "keep"}),
			"",
			fixtureSigilTableFromEntries(map[string]string{"other": "keep"}),
		},
		{
			"EmptyPayload",
			fixtureSigilTableFromEntries(map[string]string{"target": ""}),
			"target",
			fixtureSigilTableFromEntries(map[string]string{}),
		},
		{
			"PreserveVisibilityMarker",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                       "secret",
				"__SIC_META_INVISIBLE__target": "",
				"other":                        "keep",
			}),
			"target",
			fixtureSigilTableFromEntries(map[string]string{
				"__SIC_META_INVISIBLE__target": "",
				"other":                        "keep",
			}),
		},
		{
			"DeleteMetadataIndependently",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                       "secret",
				"__SIC_META_INVISIBLE__target": "custom",
				"__SIC_META_INVISIBLE__other":  "",
			}),
			"__SIC_META_INVISIBLE__target",
			fixtureSigilTableFromEntries(map[string]string{
				"target":                      "secret",
				"__SIC_META_INVISIBLE__other": "",
			}),
		},
		{
			"NilEnvironment",
			nil,
			"target",
			nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixtureDeleteSigilEntry(tc.initial, tc.key)

			if !reflect.DeepEqual(fixtureBacking(tc.initial), fixtureBacking(tc.want)) {
				t.Fatalf(
					"raw state = %#v; want %#v",
					tc.initial, tc.want,
				)
			}
		})
	}
}

func TestFixtureCountSigilEntries(t *testing.T) {
	cases := []struct {
		name    string
		entries sigilTable
		want    int
	}{
		{
			"NilEnvironment",
			nil,
			0,
		},
		{
			"EmptyEnvironment",
			fixtureSigilTableFromEntries(map[string]string{}),
			0,
		},
		{
			"OrdinaryEntry",
			fixtureSigilTableFromEntries(map[string]string{"alpha": "value"}),
			1,
		},
		{
			"EmptyNameAndPayload",
			fixtureSigilTableFromEntries(map[string]string{"": ""}),
			1,
		},
		{
			"ProtectedBinding",
			fixtureSigilTableFromEntries(map[string]string{
				"alpha":                       "secret",
				"__SIC_META_INVISIBLE__alpha": "",
			}),
			2,
		},
		{
			"OrphanMetadata",
			fixtureSigilTableFromEntries(map[string]string{
				"__SIC_META_INVISIBLE__missing": "custom",
			}),
			1,
		},
		{
			"MixedRawEntries",
			fixtureSigilTableFromEntries(map[string]string{
				"":                            "",
				"alpha":                       "\x00\xff",
				"__SIC_META_INVISIBLE__alpha": "custom",
				"__SIC_META_INVISIBLE__other": "",
				"__OMEN__:failure":            "0",
				"RESPONSE_BODY":               "",
			}),
			6,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var before sigilTable

			if tc.entries != nil {
				before = &sigilEnvironment{entries: make(map[string]sigilEntry)}

				for key, value := range fixtureBacking(tc.entries) {
					fixtureBacking(before)[key] = value
				}
			}

			if len(fixtureBacking(tc.entries)) != tc.want {
				t.Fatal("invalid independent count fixture")
			}

			got := fixtureCountSigilEntries(tc.entries)

			if got != tc.want {
				t.Fatalf("count = %d; want %d", got, tc.want)
			}

			if !reflect.DeepEqual(fixtureBacking(tc.entries), fixtureBacking(before)) {
				t.Fatal("count modified raw environment")
			}
		})
	}
}
