package compiler

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestTextRealizationExact(t *testing.T) {
	specimens := []struct {
		expression string
		expected   string
	}{
		{"0", "0"},
		{"-1", "-1"},
		{"9223372036854775807", "9223372036854775807"},
		{"9223372036854775808", "9223372036854775808"},
		{"-9223372036854775809", "-9223372036854775809"},
		{"18446744073709551617", "18446744073709551617"},
		{"18446744073709551617 - 18446744073709551616", "1"},
		{"2 + 3 * 4", "14"},
		{"(2 + 3) * 4", "20"},
		{"-17 / 5", "-3"},
	}

	for _, specimen := range specimens {
		t.Run(specimen.expression, func(t *testing.T) {
			source := `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL TextRealization.
MODE CHANT.
PROFILE CIVIL.
WORK MAIN:
    SAY: "value=" + TEXT(` +
				specimen.expression + `)
CEASE WORK.
`

			var output bytes.Buffer

			err := ExecuteCanonicalContext(
				context.Background(),
				source,
				"realization.sic",
				&output,
			)

			if err != nil {
				t.Fatal(err)
			}

			expected :=
				"value=" + specimen.expected + "\n"

			if output.String() != expected {
				t.Fatalf(
					"got %q expected %q",
					output.String(), expected,
				)
			}
		})
	}
}

func TestTextRealizationProtected(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL ProtectedRealization.
MODE CHANT.
PROFILE CIVIL.
WORK MAIN:
    INVISIBLE SIGIL secret BE 18446744073709551617
    SAY: TEXT(secret)
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonicalContext(
		context.Background(),
		source,
		"protected_realization.sic",
		&output,
	)

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(
		output.String(),
		"18446744073709551617",
	) || output.Len() == 0 {
		t.Fatal(
			"incorrect governed realization",
		)
	}
}

func TestTextRealizationObservation(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL ObservationRealization.
MODE CHANT.
PROFILE CIVIL.
WORK MAIN:
    SIGIL total BE OBSERVE "memory.total"
    SIGIL available BE OBSERVE "memory.available"
    SAY: "occupied=" + TEXT(total - available)
CEASE WORK.
`

	fixture := observationFixture()

	fixture["proc/meminfo"].Data = []byte(
		"MemTotal: 18446744073709551617 kB\n" +
			"MemAvailable: 18446744073709551616 kB\n",
	)

	filesystem := &observationCountingFS{
		FS: fixture,
	}

	provider := observationProvider{
		filesystem: filesystem,
	}

	var output bytes.Buffer

	err := executeCanonicalObserved(
		context.Background(),
		source,
		"observation_realization.sic",
		&output,
		provider,
		"SIMULATED",
	)

	if err != nil {
		t.Fatal(err)
	}

	if output.String() != "occupied=1\n" ||
		filesystem.memoryReads.Load() != 1 ||
		filesystem.opens.Load() != 1 {
		t.Fatal(
			"observed realization mismatch",
			output.String(),
		)
	}
}
