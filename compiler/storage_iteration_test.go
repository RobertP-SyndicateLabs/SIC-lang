package compiler

import (
	"reflect"
	"testing"
)

func TestStorageIterationRange(t *testing.T) {
	t.Run("nil_environment", func(t *testing.T) {
		visits := 0

		rangeSigilEntries(nil, func(name, value string) {
			visits++
		})

		if visits != 0 {
			t.Fatalf("nil environment produced %d visits", visits)
		}
	})

	t.Run("empty_environment", func(t *testing.T) {
		visits := 0

		rangeSigilEntries(fixtureNewSigilTable(), func(name, value string) {
			visits++
		})

		if visits != 0 {
			t.Fatalf("empty environment produced %d visits", visits)
		}
	})

	t.Run("exact_complete_entries", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{
			"":                             "empty name",
			"empty":                        "",
			"number":                       "000123",
			"boolean":                      "TRUE",
			"bytes":                        "\x00\xff\r\n",
			"unicode":                      "Sacred Ω",
			"__SIC_META_INVISIBLE__number": "",
			"__SIC_META_INVISIBLE__orphan": "custom",
			"__OMEN__:missing":             "1",
			"__SIC_IN_OMEN_TRY":            "",
		})

		want := map[string]string{
			"":                             "empty name",
			"empty":                        "",
			"number":                       "000123",
			"boolean":                      "TRUE",
			"bytes":                        "\x00\xff\r\n",
			"unicode":                      "Sacred Ω",
			"__SIC_META_INVISIBLE__number": "",
			"__SIC_META_INVISIBLE__orphan": "custom",
			"__OMEN__:missing":             "1",
			"__SIC_IN_OMEN_TRY":            "",
		}

		seen := map[string]string{}

		rangeSigilEntries(src, func(name, value string) {
			if _, exists := seen[name]; exists {
				t.Fatalf("duplicate visit: %q", name)
			}

			seen[name] = value
		})

		if !reflect.DeepEqual(seen, want) {
			t.Fatalf("visited entries = %#v; want %#v", seen, want)
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(src), want) {
			t.Fatalf("iteration changed source: %#v", src)
		}
	})

	t.Run("delete_current_entry", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{
			"a": "1",
			"b": "",
			"c": "3",
		})

		seen := map[string]string{}

		rangeSigilEntries(src, func(name, value string) {
			if _, exists := seen[name]; exists {
				t.Fatalf("duplicate visit: %q", name)
			}

			seen[name] = value
			fixtureDeleteSigilEntry(src, name)
		})

		want := map[string]string{
			"a": "1",
			"b": "",
			"c": "3",
		}

		if !reflect.DeepEqual(seen, want) || fixtureCountSigilEntries(src) != 0 {
			t.Fatalf("seen=%#v remaining=%#v", seen, src)
		}
	})

	t.Run("delete_unvisited_entries", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{
			"a": "1",
			"b": "2",
			"c": "3",
			"d": "4",
		})

		visits := 0

		rangeSigilEntries(src, func(name, value string) {
			visits++

			for key := range fixtureSnapshotSigilEntries(src) {
				fixtureDeleteSigilEntry(src, key)
			}
		})

		if visits != 1 || fixtureCountSigilEntries(src) != 0 {
			t.Fatalf("visits=%d remaining=%#v", visits, src)
		}
	})

	t.Run("update_unvisited_payloads", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{
			"a": "original",
			"b": "original",
			"c": "original",
		})

		seen := map[string]string{}

		rangeSigilEntries(src, func(name, value string) {
			if _, exists := seen[name]; exists {
				t.Fatalf("duplicate visit: %q", name)
			}

			if len(seen) == 0 {
				if value != "original" {
					t.Fatalf("first payload = %q", value)
				}

				for key := range fixtureSnapshotSigilEntries(src) {
					if key != name {
						fixtureWriteSigilEntry(src, key, "updated")
					}
				}
			} else if value != "updated" {
				t.Fatalf("stale payload for %q: %q", name, value)
			}

			seen[name] = value
		})

		if len(seen) != 3 {
			t.Fatalf("visited %d entries; want 3", len(seen))
		}
	})
}

func TestStorageIterationCopy(t *testing.T) {
	t.Run("exact_raw_copy", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{
			"":                             "empty name",
			"empty":                        "",
			"number":                       "000123",
			"bytes":                        "\x00\xff\r\n",
			"__SIC_META_INVISIBLE__number": "",
			"__SIC_META_INVISIBLE__orphan": "custom",
			"__OMEN__:missing":             "1",
			"__SIC_IN_OMEN_TRY":            "",
		})

		want := map[string]string{
			"":                             "empty name",
			"empty":                        "",
			"number":                       "000123",
			"bytes":                        "\x00\xff\r\n",
			"__SIC_META_INVISIBLE__number": "",
			"__SIC_META_INVISIBLE__orphan": "custom",
			"__OMEN__:missing":             "1",
			"__SIC_IN_OMEN_TRY":            "",
		}

		dst := fixtureNewSigilTable()

		copySigilEntries(dst, src)

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(dst), want) {
			t.Fatalf("destination=%#v; want %#v", dst, want)
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(src), want) {
			t.Fatalf("copy changed source: %#v", src)
		}
	})

	t.Run("merge_preserves_unrelated_entries", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{
			"replace":                     "",
			"added":                       "new",
			"__SIC_META_INVISIBLE__added": "",
		})

		dst := fixtureSigilTableFromEntries(map[string]string{
			"replace":                       "old",
			"keep":                          "untouched",
			"__SIC_META_INVISIBLE__replace": "sticky",
			"__SIC_META_INVISIBLE__orphan":  "custom",
		})

		want := map[string]string{
			"replace":                       "",
			"added":                         "new",
			"keep":                          "untouched",
			"__SIC_META_INVISIBLE__replace": "sticky",
			"__SIC_META_INVISIBLE__added":   "",
			"__SIC_META_INVISIBLE__orphan":  "custom",
		}

		copySigilEntries(dst, src)

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(dst), want) {
			t.Fatalf("destination=%#v; want %#v", dst, want)
		}

		wantSource := map[string]string{
			"replace":                     "",
			"added":                       "new",
			"__SIC_META_INVISIBLE__added": "",
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(src), wantSource) {
			t.Fatalf("copy changed source: %#v", src)
		}
	})

	t.Run("independent_environments", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{
			"value":                       "original",
			"__SIC_META_INVISIBLE__value": "custom",
		})

		dst := fixtureNewSigilTable()

		copySigilEntries(dst, src)

		fixtureWriteSigilEntry(dst, "value", "destination")
		fixtureDeleteSigilEntry(dst, "__SIC_META_INVISIBLE__value")

		wantSource := map[string]string{
			"value":                       "original",
			"__SIC_META_INVISIBLE__value": "custom",
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(src), wantSource) {
			t.Fatalf("destination mutation affected source")
		}

		fixtureWriteSigilEntry(src, "value", "source")
		fixtureWriteSigilEntry(src, "new", "source only")

		wantDestination := map[string]string{
			"value": "destination",
		}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(dst), wantDestination) {
			t.Fatalf("source mutation affected destination")
		}
	})

	t.Run("self_copy", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{
			"":                            "",
			"value":                       "0001",
			"__SIC_META_INVISIBLE__value": "custom",
		})

		want := map[string]string{
			"":                            "",
			"value":                       "0001",
			"__SIC_META_INVISIBLE__value": "custom",
		}

		copySigilEntries(src, src)

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(src), want) {
			t.Fatalf("self-copy changed entries: %#v", src)
		}
	})

	t.Run("nil_source", func(t *testing.T) {
		dst := fixtureSigilTableFromEntries(map[string]string{"keep": "original"})

		copySigilEntries(dst, nil)

		want := map[string]string{"keep": "original"}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(dst), want) {
			t.Fatalf("nil source changed destination: %#v", dst)
		}
	})

	t.Run("empty_source", func(t *testing.T) {
		dst := fixtureSigilTableFromEntries(map[string]string{"keep": ""})

		copySigilEntries(dst, fixtureNewSigilTable())

		want := map[string]string{"keep": ""}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(dst), want) {
			t.Fatalf("empty source changed destination: %#v", dst)
		}
	})

	t.Run("nil_destination_nil_source", func(t *testing.T) {
		copySigilEntries(nil, nil)
	})

	t.Run("nil_destination_empty_source", func(t *testing.T) {
		copySigilEntries(nil, fixtureNewSigilTable())
	})

	t.Run("nil_destination_nonempty_source", func(t *testing.T) {
		src := fixtureSigilTableFromEntries(map[string]string{"value": ""})

		defer func() {
			if recover() == nil {
				t.Fatal("expected nil-destination write panic")
			}

			want := map[string]string{"value": ""}

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(src), want) {
				t.Fatalf("failed copy changed source: %#v", src)
			}
		}()

		copySigilEntries(nil, src)
	})
}

func TestStorageIterationCapacity(t *testing.T) {
	cases := []struct {
		name     string
		capacity int
	}{
		{"zero", 0},
		{"one", 1},
		{"eight", 8},
		{"large_hint", 1024},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newSigilTableWithCapacity(tc.capacity)

			if env == nil || fixtureCountSigilEntries(env) != 0 {
				t.Fatalf("expected initialized empty environment")
			}

			fixtureWriteSigilEntry(env, "value", "0001")

			want := map[string]string{"value": "0001"}

			if !reflect.DeepEqual(fixtureSnapshotSigilEntries(env), want) {
				t.Fatalf("unexpected environment: %#v", env)
			}
		})
	}

	t.Run("independent_construction", func(t *testing.T) {
		first := newSigilTableWithCapacity(8)
		second := newSigilTableWithCapacity(8)

		fixtureWriteSigilEntry(first, "first", "1")
		fixtureWriteSigilEntry(second, "second", "2")

		wantFirst := map[string]string{"first": "1"}
		wantSecond := map[string]string{"second": "2"}

		if !reflect.DeepEqual(fixtureSnapshotSigilEntries(first), wantFirst) ||
			!reflect.DeepEqual(fixtureSnapshotSigilEntries(second), wantSecond) {
			t.Fatalf("constructed environments are not independent")
		}
	})
}
