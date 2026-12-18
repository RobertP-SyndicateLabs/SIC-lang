package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNumericalConversionContainment establishes interim
// conversion safety while typed SIGIL storage and exact
// rational arithmetic remain under development.
//
// Conversion failure must not select an unrelated
// operation, and legacy remainder must not perform
// unchecked float64-to-int64 conversion.
//
// These fixtures must remain sequential because
// captureRunFileOutput replaces process-wide os.Stdout.
func TestNumericalConversionContainment(t *testing.T) {
	const conversionError = "INTEGER conversion would lose precision"
	const remainderError = "remainder operand outside int64 range"

	const protected = `LET INVISIBLE SIGIL secret BE "synthetic_probe".`

	cases := []struct {
		name       string
		setup      string
		expression string
		want       string
		diagnostic string
		forbidden  string
	}{
		// Inexact numerical conversion.
		{
			name:       "Conversion/AddNumericText",
			expression: `9007199254740993 + "1"`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/SubtractNumericText",
			expression: `9007199254740993 - "1"`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/MultiplyNumericText",
			expression: `9007199254740993 * "2"`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/DivideNumericText",
			expression: `9007199254740993 / "1"`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/Equality",
			expression: `9007199254740993 == "9007199254740992"`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/Inequality",
			expression: `9007199254740993 != "9007199254740992"`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/Ordering",
			expression: `9007199254740993 < "10000000000000000"`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/ReversedOrdering",
			expression: `"10000000000000000" > 9007199254740993`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/AddFraction",
			expression: `9007199254740993 + (1 / 2)`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/AddBoolean",
			expression: `9007199254740993 + (1 == 1)`,
			diagnostic: conversionError,
		},
		{
			name:       "Conversion/IntegerDivision",
			expression: `9007199254740993 / 1`,
			diagnostic: conversionError,
		},

		// Legacy remainder conversion boundaries.
		{
			name:       "Remainder/PositiveDividendOverflow",
			expression: `9223372036854775808 % "3"`,
			diagnostic: remainderError,
		},
		{
			name:       "Remainder/PositiveDivisorOverflow",
			expression: `"3" % 9223372036854775808`,
			diagnostic: remainderError,
		},
		{
			name:       "Remainder/NegativeDividendOverflow",
			expression: `(-18446744073709551616) % "3"`,
			diagnostic: remainderError,
		},
		{
			name:       "Remainder/NegativeDivisorOverflow",
			expression: `"3" % (-18446744073709551616)`,
			diagnostic: remainderError,
		},
		{
			name:       "Remainder/TextDividendOverflow",
			expression: `"9223372036854775808" % 3`,
			diagnostic: remainderError,
		},
		{
			name:       "Remainder/TextDivisorOverflow",
			expression: `3 % "9223372036854775808"`,
			diagnostic: remainderError,
		},

		// Ordinary compatibility controls.
		{
			name:       "Compatibility/IntegerAddition",
			expression: `20 + 22`,
			want:       "42",
		},
		{
			name:       "Compatibility/NumericTextAddition",
			expression: `"39" + 3`,
			want:       "42",
		},
		{
			name:       "Compatibility/BooleanAddition",
			expression: `41 + (1 == 1)`,
			want:       "42",
		},
		{
			name:       "Compatibility/TextConcat",
			expression: `"SIC_" + 42`,
			want:       "SIC_42",
		},
		{
			name:       "Compatibility/ExpandedTextConcat",
			expression: `18446744073709551617 + "SIC"`,
			want:       "18446744073709551617SIC",
		},
		{
			name:       "Compatibility/NumericTextEquality",
			expression: `42 == "42"`,
			want:       "true",
		},
		{
			name:       "Compatibility/NumericTextOrdering",
			expression: `42 > "41"`,
			want:       "true",
		},
		{
			name:       "Compatibility/MixedRemainder",
			expression: `17 % "5"`,
			want:       "2",
		},
		{
			name:       "Compatibility/MinInt64Remainder",
			expression: `(-9223372036854775808) % "3"`,
			want:       "-2",
		},
		{
			name:       "Compatibility/OrdinaryFraction",
			expression: `1 / 2`,
			want:       "0.5",
		},

		// Protected values must not appear in diagnostics.
		{
			name:       "Confidentiality/InexactAddition",
			setup:      protected,
			expression: `(9007199254740992 + LENGTH(secret)) + "1"`,
			diagnostic: conversionError,
			forbidden:  "9007199254741007",
		},
		{
			name:       "Confidentiality/InexactComparison",
			setup:      protected,
			expression: `(9007199254740992 + LENGTH(secret)) > "1"`,
			diagnostic: conversionError,
			forbidden:  "9007199254741007",
		},
		{
			name:       "Confidentiality/RemainderOverflow",
			setup:      protected,
			expression: `(9223372036854775808 * LENGTH(secret)) % "3"`,
			// Protected arithmetic is rejected before magnitude-dependent conversion.
			diagnostic: errProtectedHistoricalArithmetic.Error(),
			forbidden:  "138350580552821637120",
		},
		{
			name:       "Confidentiality/RemainderWithinRange",
			setup:      `LET INVISIBLE SIGIL secret BE "".`,
			expression: `(9223372036854775808 * LENGTH(secret)) % "3"`,
			diagnostic: errProtectedHistoricalArithmetic.Error(),
		},
		{
			name:       "Confidentiality/SafeMixedAddition",
			setup:      protected,
			expression: `LENGTH(secret) + "1"`,
			want:       "[REDACTED]",
		},
		{
			name:       "Confidentiality/SafeTextConcat",
			setup:      protected,
			expression: `LENGTH(secret) + "SIC"`,
			want:       "[REDACTED]",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := `LANGUAGE "SIC 1.0".
SCROLL numerical_conversion_test
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
` + tc.setup + "\n" +
				"SAY: " + tc.expression + ".\n" +
				"ENDWORK.\n"

			path := filepath.Join(
				t.TempDir(),
				"numerical_conversion.sic",
			)

			if err := os.WriteFile(
				path, []byte(src), 0600,
			); err != nil {
				t.Fatal(err)
			}

			got, err := captureRunFileOutput(t, path)

			combined := got
			if err != nil {
				combined += err.Error()
			}

			if tc.setup != "" {
				if strings.Contains(
					combined, "synthetic_probe",
				) {
					t.Fatal("protected marker disclosed")
				}

				if tc.forbidden != "" &&
					strings.Contains(
						combined, tc.forbidden,
					) {
					t.Fatal("protected numerical value disclosed")
				}
			}

			if tc.diagnostic != "" {
				if err == nil {
					t.Error("expected conversion error")
				} else if !strings.Contains(
					err.Error(), tc.diagnostic,
				) {
					t.Errorf(
						"diagnostic: got %q, want %q",
						err.Error(), tc.diagnostic,
					)
				}

				if got != "" {
					t.Error("failed expression produced output")
				}

				return
			}

			if err != nil {
				t.Fatalf(
					"unexpected execution error: %v",
					err,
				)
			}

			want := "[SIC SAY] " + tc.want + "\n"

			if got != want {
				t.Errorf(
					"output: got %q, want %q",
					got, want,
				)
			}
		})
	}
}
