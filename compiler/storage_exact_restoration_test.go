package compiler

import "testing"

func TestStorageExactRepresentationRestoration(t *testing.T) {
	environment := newSigilTable()

	// Establish an exact retained INTEGER through
	// the existing R4 numerical storage boundary.
	n, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	writeSigilInteger(environment, "large", n)

	numeric, exists := captureSigilEntry(
		environment, "large",
	)

	if !exists || numeric.canonical == nil {
		t.Fatal("retained numeric representation missing")
	}

	retained, ok := lookupRetainedSigilInteger(
		environment, "large",
	)

	if !ok ||
		retained.cmp(n) != 0 ||
		retained.large != n.large {
		t.Fatal("exact numerical identity not retained")
	}

	if numeric.text() != "18446744073709551617" {
		t.Fatal("numerical realization changed")
	}

	qualifiedNumeric := numeric
	qualifiedNumeric.responseEligible = true

	entries := []sigilEntry{
		{raw: ""},
		{raw: "  ORIGINAL  "},
		{raw: "", responseEligible: true},
		{raw: "  QUALIFIED  ", responseEligible: true},
		numeric,
		qualifiedNumeric,
	}

	const name = "RESPONSE_BODY"
	markerName := sicInvisibleMetaPrefix + name

	trials := 0

	for _, entry := range entries {
		for _, marker := range entries {
			for _, payloadPresent := range []bool{
				false, true,
			} {
				for _, markerPresent := range []bool{
					false, true,
				} {
					env := newSigilTable()

					if payloadPresent {
						transferSigilEntry(
							env, name, entry,
						)
					}

					if markerPresent {
						transferSigilEntry(
							env, markerName, marker,
						)
					}

					writeSigilEntry(
						env, "unrelated", "PRESERVED",
					)

					expected, expectedExists :=
						captureSigilEntry(env, name)

					expectedMarker, expectedMarkerExists :=
						captureSigilEntry(env, markerName)

					// Test the independently observed
					// predecessor against actual storage.
					snapshot := captureSigilBinding(
						env, name,
					)

					if snapshot.entry != expected ||
						snapshot.marker != expectedMarker ||
						snapshot.existed != expectedExists ||
						snapshot.hadInvisible != expectedMarkerExists {
						t.Fatalf(
							"capture mismatch: trial %d",
							trials,
						)
					}

					storeSigilBinding(
						env, name,
						sigilEntry{
							raw:              "TEMPORARY",
							responseEligible: !entry.responseEligible,
						},
						true,
					)

					transferSigilEntry(
						env, markerName,
						sigilEntry{
							raw:              "TEMPORARY_MARKER",
							responseEligible: !marker.responseEligible,
						},
					)

					for attempt := 0; attempt < 2; attempt++ {
						restoreSigilBinding(
							env, name, snapshot,
						)

						actual, exists :=
							captureSigilEntry(env, name)

						actualMarker, markerExists :=
							captureSigilEntry(env, markerName)

						if exists != expectedExists ||
							actual != expected {
							t.Fatalf(
								"payload restoration: trial %d",
								trials,
							)
						}

						if markerExists != expectedMarkerExists ||
							actualMarker != expectedMarker {
							t.Fatalf(
								"marker restoration: trial %d",
								trials,
							)
						}

						if value, ok := lookupSigilEntry(
							env, "unrelated",
						); !ok || value != "PRESERVED" {
							t.Fatal("unrelated binding changed")
						}
					}

					trials++
				}
			}
		}
	}

	if trials != 144 {
		t.Fatalf("unexpected trial count: %d", trials)
	}

	t.Logf(
		"Exact representation trials=%d restoration operations=%d",
		trials, trials*2,
	)
}
