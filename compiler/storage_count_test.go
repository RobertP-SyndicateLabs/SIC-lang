package compiler

import "testing"

// These fixtures intentionally use the transitional raw map
// as an independent oracle for the controlled count operation.
func TestStorageEntryCount(t *testing.T) {
	const marker = "__SIC_META_INVISIBLE__"

	cases := []struct {
		name    string
		entries sigilTable
		want    int
	}{
		{
			name:    "NilEnvironment",
			entries: nil,
			want:    0,
		},
		{
			name:    "EmptyEnvironment",
			entries: fixtureNewSigilTable(),
			want:    0,
		},
		{
			name:    "OrdinaryEntry",
			entries: fixtureSigilTableFromEntries(map[string]string{"alpha": "value"}),
			want:    1,
		},
		{
			name:    "EmptyName",
			entries: fixtureSigilTableFromEntries(map[string]string{"": "value"}),
			want:    1,
		},
		{
			name:    "EmptyPayload",
			entries: fixtureSigilTableFromEntries(map[string]string{"alpha": ""}),
			want:    1,
		},
		{
			name: "ProtectedBinding",
			entries: fixtureSigilTableFromEntries(map[string]string{
				"alpha":          "secret",
				marker + "alpha": "1",
			}),
			want: 2,
		},
		{
			name: "OrphanMarker",
			entries: fixtureSigilTableFromEntries(map[string]string{
				marker + "missing": "custom",
			}),
			want: 1,
		},
		{
			name: "EmptyMarker",
			entries: fixtureSigilTableFromEntries(map[string]string{
				marker + "missing": "",
			}),
			want: 1,
		},
		{
			name: "MixedRawMetadata",
			entries: fixtureSigilTableFromEntries(map[string]string{
				"":                         "",
				"alpha":                    "\x00\xff",
				marker + "alpha":           "1",
				"__OMEN__:failure":         "0",
				"__SIC_CHOIR_DEFAULT_SEAL": "seal",
				"RESPONSE_HEADER_X_TEST":   "value",
			}),
			want: 6,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := fixtureCountSigilEntries(tc.entries); got != tc.want {
				t.Fatalf(
					"invalid fixture: got %d, want %d",
					got, tc.want,
				)
			}

			if got := countSigilEntries(tc.entries); got != tc.want {
				t.Fatalf(
					"entry count: got %d, want %d",
					got, tc.want,
				)
			}
		})
	}
}

func TestStorageEntryCountMutation(t *testing.T) {
	t.Run("OverwriteExistingEntry", func(t *testing.T) {
		entries := fixtureSigilTableFromEntries(map[string]string{"alpha": "before"})
		fixtureWriteSigilEntry(entries, "alpha", "after")

		if got := countSigilEntries(entries); got != 1 {
			t.Fatalf("got %d, want 1", got)
		}
	})

	t.Run("DeleteExistingEntry", func(t *testing.T) {
		entries := fixtureSigilTableFromEntries(map[string]string{"alpha": "value"})
		fixtureDeleteSigilEntry(entries, "alpha")

		if got := countSigilEntries(entries); got != 0 {
			t.Fatalf("got %d, want 0", got)
		}
	})

	t.Run("DeleteAbsentEntry", func(t *testing.T) {
		entries := fixtureSigilTableFromEntries(map[string]string{"alpha": "value"})
		fixtureDeleteSigilEntry(entries, "missing")

		if got := countSigilEntries(entries); got != 1 {
			t.Fatalf("got %d, want 1", got)
		}
	})

	t.Run("IndependentEnvironments", func(t *testing.T) {
		first := fixtureSigilTableFromEntries(map[string]string{"alpha": "value"})
		second := fixtureSigilTableFromEntries(map[string]string{"alpha": "value"})

		fixtureWriteSigilEntry(first, "beta", "")

		if got := countSigilEntries(first); got != 2 {
			t.Fatalf("first: got %d, want 2", got)
		}

		if got := countSigilEntries(second); got != 1 {
			t.Fatalf("second: got %d, want 1", got)
		}
	})

	t.Run("AliasedEnvironments", func(t *testing.T) {
		first := fixtureSigilTableFromEntries(map[string]string{"alpha": "value"})
		alias := first

		fixtureWriteSigilEntry(alias, "beta", "")

		if got := countSigilEntries(first); got != 2 {
			t.Fatalf("first: got %d, want 2", got)
		}

		fixtureDeleteSigilEntry(first, "alpha")

		if got := countSigilEntries(alias); got != 1 {
			t.Fatalf("alias: got %d, want 1", got)
		}
	})
}
