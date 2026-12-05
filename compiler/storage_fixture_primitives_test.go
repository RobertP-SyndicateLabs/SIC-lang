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
			sigilTable{"target": "value", "other": "keep"},
			"target",
			sigilTable{"other": "keep"},
		},
		{
			"MissingEntry",
			sigilTable{"other": "keep"},
			"target",
			sigilTable{"other": "keep"},
		},
		{
			"EmptyName",
			sigilTable{"": "value", "other": "keep"},
			"",
			sigilTable{"other": "keep"},
		},
		{
			"EmptyPayload",
			sigilTable{"target": ""},
			"target",
			sigilTable{},
		},
		{
			"PreserveVisibilityMarker",
			sigilTable{
				"target":                       "secret",
				"__SIC_META_INVISIBLE__target": "",
				"other":                        "keep",
			},
			"target",
			sigilTable{
				"__SIC_META_INVISIBLE__target": "",
				"other":                        "keep",
			},
		},
		{
			"DeleteMetadataIndependently",
			sigilTable{
				"target":                       "secret",
				"__SIC_META_INVISIBLE__target": "custom",
				"__SIC_META_INVISIBLE__other":  "",
			},
			"__SIC_META_INVISIBLE__target",
			sigilTable{
				"target":                      "secret",
				"__SIC_META_INVISIBLE__other": "",
			},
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

			if !reflect.DeepEqual(tc.initial, tc.want) {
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
			sigilTable{},
			0,
		},
		{
			"OrdinaryEntry",
			sigilTable{"alpha": "value"},
			1,
		},
		{
			"EmptyNameAndPayload",
			sigilTable{"": ""},
			1,
		},
		{
			"ProtectedBinding",
			sigilTable{
				"alpha":                       "secret",
				"__SIC_META_INVISIBLE__alpha": "",
			},
			2,
		},
		{
			"OrphanMetadata",
			sigilTable{
				"__SIC_META_INVISIBLE__missing": "custom",
			},
			1,
		},
		{
			"MixedRawEntries",
			sigilTable{
				"":                            "",
				"alpha":                       "\x00\xff",
				"__SIC_META_INVISIBLE__alpha": "custom",
				"__SIC_META_INVISIBLE__other": "",
				"__OMEN__:failure":            "0",
				"RESPONSE_BODY":               "",
			},
			6,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var before sigilTable

			if tc.entries != nil {
				before = make(sigilTable)

				for key, value := range tc.entries {
					before[key] = value
				}
			}

			if len(tc.entries) != tc.want {
				t.Fatal("invalid independent count fixture")
			}

			got := fixtureCountSigilEntries(tc.entries)

			if got != tc.want {
				t.Fatalf("count = %d; want %d", got, tc.want)
			}

			if !reflect.DeepEqual(tc.entries, before) {
				t.Fatal("count modified raw environment")
			}
		})
	}
}
