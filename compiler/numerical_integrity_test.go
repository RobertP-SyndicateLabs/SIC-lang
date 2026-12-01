package compiler

import (
	"os"
	"path/filepath"
	"testing"
)

// TestNumericalIntegrity establishes the exact INTEGER
// contract independently of typed SIGIL storage.
//
// These cases intentionally exercise literal expressions
// without requiring the later typed binding migration.
func TestNumericalIntegrity(t *testing.T) {
	cases := []struct {
		name       string
		expression string
		want       string
	}{
		{"Literal/Ordinary", "42", "42"},
		{"Literal/BeyondBinary64", "9007199254740993", "9007199254740993"},
		{"Literal/MaxInt64", "9223372036854775807", "9223372036854775807"},
		{"Literal/BeyondInt64", "9223372036854775808", "9223372036854775808"},
		{"Addition/Ordinary", "20 + 22", "42"},
		{"Addition/Binary64Boundary", "9007199254740992 + 1", "9007199254740993"},
		{"Addition/Int64Promotion", "9223372036854775807 + 1", "9223372036854775808"},
		{"Addition/LargeCancellation", "9223372036854775808 + (-9223372036854775807)", "1"},
		{"Subtraction/Ordinary", "50 - 8", "42"},
		{"Subtraction/AdjacentLarge", "9007199254740993 - 9007199254740992", "1"},
		{"Subtraction/NegativePromotion", "-9223372036854775807 - 2", "-9223372036854775809"},
		{"Subtraction/LargeCancellation", "9223372036854775808 - 9223372036854775807", "1"},
		{"Multiplication/Ordinary", "6 * 7", "42"},
		{"Multiplication/BeyondBinary64", "9007199254740993 * 3", "27021597764222979"},
		{"Multiplication/Int64Promotion", "9223372036854775807 * 2", "18446744073709551614"},
		{"Multiplication/LargeSquare", "9223372036854775808 * 9223372036854775808", "85070591730234615865843651857942052864"},
		{"Negation/Ordinary", "-42", "-42"},
		{"Negation/MinInt64", "-9223372036854775808", "-9223372036854775808"},
		{"Negation/BeyondInt64", "-(-9223372036854775808)", "9223372036854775808"},
		{"Remainder/Ordinary", "17 % 5", "2"},
		{"Remainder/NegativeDividend", "-17 % 5", "-2"},
		{"Remainder/NegativeDivisor", "17 % (-5)", "2"},
		{"Remainder/LargeInteger", "9007199254740993 % 2", "1"},
		{"Equality/Ordinary", "42 == 42", "true"},
		{"Equality/AdjacentLarge", "9007199254740993 == 9007199254740992", "false"},
		{"Equality/PromotedValue", "(9223372036854775807 + 1) == 9223372036854775808", "true"},
		{"Equality/LargeInequality", "9007199254740993 != 9007199254740992", "true"},
		{"Comparison/Ordinary", "42 > 41", "true"},
		{"Comparison/LargeGreater", "9007199254740993 > 9007199254740992", "true"},
		{"Comparison/LargeLess", "9007199254740992 < 9007199254740993", "true"},
		{"Comparison/PromotedGreater", "(9223372036854775807 + 1) > 9223372036854775807", "true"},
		{"Precedence/Ordinary", "2 + 3 * 4", "14"},
		{"Precedence/Grouping", "(2 + 3) * 4", "20"},
		{"Precedence/ExactIntermediate", "(9007199254740992 + 1) * 2 - 18014398509481984", "2"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := "LANGUAGE \"SIC 1.0\".\n" +
				"SCROLL numerical_integrity\n" +
				"MODE CHANT.\n\n" +
				"WORK MAIN WITH SIGIL UNUSED AS TEXT:\n" +
				"SAY: " + tc.expression + ".\n" +
				"ENDWORK.\n"

			path := filepath.Join(
				t.TempDir(), "numerical_probe.sic",
			)

			if err := os.WriteFile(
				path, []byte(source), 0600,
			); err != nil {
				t.Fatal(err)
			}

			got, err := captureRunFileOutput(t, path)
			if err != nil {
				t.Fatalf(
					"expression %q failed: %v",
					tc.expression, err,
				)
			}

			want := "[SIC SAY] " + tc.want + "\n"

			if got != want {
				t.Errorf(
					"expression %q: got %q; want %q",
					tc.expression, got, want,
				)
			}
		})
	}
}
