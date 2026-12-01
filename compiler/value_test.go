package compiler

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

func canonicalTestInteger(
	t *testing.T,
	raw string,
) sicInteger {
	t.Helper()

	n, err := parseInteger(raw)
	if err != nil {
		t.Fatal("Invalid INTEGER test fixture")
	}

	return n
}

func TestCanonicalValueConstruction(t *testing.T) {
	cases := []struct {
		name string
		v    sicValue
		kind valueKind
	}{
		{"Invalid", sicValue{}, valueInvalid},
		{"EmptyText", valueFromText(""), valueText},
		{"NumericText", valueFromText("123"), valueText},
		{"BooleanText", valueFromText("true"), valueText},
		{"IntegerZero", valueFromInt64(0), valueInteger},
		{"IntegerPositive", valueFromInt64(123), valueInteger},
		{"IntegerNegative", valueFromInt64(-123), valueInteger},
		{"ExpandedInteger", valueFromInteger(
			canonicalTestInteger(t, "18446744073709551617"),
		), valueInteger},
		{"FloatZero", valueFromFloat(0), valueFloat},
		{"FloatFraction", valueFromFloat(1.5), valueFloat},
		{"BooleanFalse", valueFromBoolean(false), valueBoolean},
		{"BooleanTrue", valueFromBoolean(true), valueBoolean},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.v.kind != tc.kind {
				t.Fatal("Canonical kind mismatch")
			}
		})
	}
}

func TestCanonicalValueAccess(t *testing.T) {
	cases := []struct {
		name string
		v    sicValue
		kind valueKind
	}{
		{"Invalid", sicValue{}, valueInvalid},
		{"Text", valueFromText("123"), valueText},
		{"Integer", valueFromInt64(123), valueInteger},
		{"Float", valueFromFloat(123), valueFloat},
		{"Boolean", valueFromBoolean(true), valueBoolean},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("Text", func(t *testing.T) {
				got, ok := tc.v.asText()
				want := tc.kind == valueText

				if ok != want {
					t.Fatal("TEXT accessor acceptance mismatch")
				}
				if want && got != "123" {
					t.Fatal("TEXT payload mismatch")
				}
				if !want && got != "" {
					t.Fatal("Rejected TEXT accessor returned payload")
				}
			})

			t.Run("Integer", func(t *testing.T) {
				got, ok := tc.v.asInteger()
				want := tc.kind == valueInteger

				if ok != want {
					t.Fatal("INTEGER accessor acceptance mismatch")
				}
				if want && got.String() != "123" {
					t.Fatal("INTEGER payload mismatch")
				}
				if !want && got.sign() != 0 {
					t.Fatal("Rejected INTEGER accessor returned payload")
				}
			})

			t.Run("Float", func(t *testing.T) {
				got, ok := tc.v.asFloat()
				want := tc.kind == valueFloat

				if ok != want {
					t.Fatal("FLOAT accessor acceptance mismatch")
				}
				if want && got != 123 {
					t.Fatal("FLOAT payload mismatch")
				}
				if !want && math.Float64bits(got) != 0 {
					t.Fatal("Rejected FLOAT accessor returned payload")
				}
			})

			t.Run("Boolean", func(t *testing.T) {
				got, ok := tc.v.asBoolean()
				want := tc.kind == valueBoolean

				if ok != want {
					t.Fatal("BOOLEAN accessor acceptance mismatch")
				}
				if got != want {
					t.Fatal("BOOLEAN payload mismatch")
				}
			})
		})
	}
}

func TestCanonicalValueText(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"Empty", ""},
		{"LeadingZeros", "00123"},
		{"Whitespace", "  123  "},
		{"BooleanSpelling", "TrUe"},
		{"Unicode", "SIC \u03a9 \u03a3 \u03bb"},
		{"EmbeddedNUL", "alpha\x00omega"},
		{"Multiline", "alpha\nbeta\tgamma"},
		{"ArbitraryBytes", string([]byte{0xff, 0xfe, 0x80})},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := valueFromText(tc.raw)

			got, ok := v.asText()
			if !ok || got != tc.raw {
				t.Fatal("TEXT payload was altered")
			}

			rendered, err := v.render()
			if err != nil || rendered != tc.raw {
				t.Fatal("TEXT rendering was altered")
			}

			if v.kind != valueText {
				t.Fatal("TEXT identity was altered")
			}
		})
	}
}

func TestCanonicalValueInteger(t *testing.T) {
	maximum := new(big.Int).Sub(
		new(big.Int).Lsh(big.NewInt(1), 65536),
		big.NewInt(1),
	).String()

	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"Zero", "0", "0"},
		{"Positive", "7", "7"},
		{"Negative", "-7", "-7"},
		{"Binary64Boundary", "9007199254740993", "9007199254740993"},
		{"Int64Maximum", "9223372036854775807", "9223372036854775807"},
		{"Int64Minimum", "-9223372036854775808", "-9223372036854775808"},
		{"PositiveExpanded", "18446744073709551617", "18446744073709551617"},
		{"NegativeExpanded", "-18446744073709551617", "-18446744073709551617"},
		{"NormalizedInput", "+000123", "123"},
		{"ResourceBoundary", maximum, maximum},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := canonicalTestInteger(t, tc.raw)
			v := valueFromInteger(n)

			got, ok := v.asInteger()
			if !ok || got.String() != tc.want {
				t.Fatal("Exact INTEGER payload mismatch")
			}

			rendered, err := v.render()
			if err != nil || rendered != tc.want {
				t.Fatal("Exact INTEGER rendering mismatch")
			}

			if v.kind != valueInteger {
				t.Fatal("INTEGER identity was altered")
			}
		})
	}
}

func TestCanonicalValueRendering(t *testing.T) {
	cases := []struct {
		name string
		v    sicValue
		want string
		fail bool
	}{
		{"Invalid", sicValue{}, "", true},
		{"EmptyText", valueFromText(""), "", false},
		{"NumericText", valueFromText("00123"), "00123", false},
		{"BooleanText", valueFromText("true"), "true", false},
		{"IntegerZero", valueFromInt64(0), "0", false},
		{"IntegerNegative", valueFromInt64(-7), "-7", false},
		{"ExactLargeInteger", valueFromInteger(
			canonicalTestInteger(t, "9007199254740993"),
		), "9007199254740993", false},
		{"ExpandedInteger", valueFromInteger(
			canonicalTestInteger(t, "18446744073709551617"),
		), "18446744073709551617", false},
		{"BooleanFalse", valueFromBoolean(false), "false", false},
		{"BooleanTrue", valueFromBoolean(true), "true", false},
		{"FloatFraction", valueFromFloat(1.5), "1.5", false},
		{"FloatNegativeZero", valueFromFloat(
			math.Copysign(0, -1),
		), "-0", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			originalKind := tc.v.kind
			got, err := tc.v.render()

			if (err != nil) != tc.fail {
				t.Fatal("Rendering error contract mismatch")
			}
			if got != tc.want {
				t.Fatal("Rendered payload mismatch")
			}
			if tc.v.kind != originalKind {
				t.Fatal("Rendering changed canonical kind")
			}
		})
	}
}

func TestCanonicalValueIdentity(t *testing.T) {
	expandedA := canonicalTestInteger(
		t, "18446744073709551617",
	)
	expandedB := canonicalTestInteger(
		t, "18446744073709551617",
	)

	cases := []struct {
		name string
		a    sicValue
		b    sicValue
		want bool
	}{
		{"InvalidPair", sicValue{}, sicValue{}, false},
		{"InvalidAndEmpty", sicValue{}, valueFromText(""), false},
		{"EqualText", valueFromText("abc"), valueFromText("abc"), true},
		{"DifferentText", valueFromText("00123"), valueFromText("123"), false},
		{"EqualInteger", valueFromInt64(123), valueFromInt64(123), true},
		{"DifferentInteger", valueFromInt64(123), valueFromInt64(124), false},
		{"IndependentExpanded", valueFromInteger(expandedA), valueFromInteger(expandedB), true},
		{"NumericTextAndInteger", valueFromText("123"), valueFromInt64(123), false},
		{"BooleanTextAndBoolean", valueFromText("true"), valueFromBoolean(true), false},
		{"BooleanAndInteger", valueFromBoolean(false), valueFromInt64(0), false},
		{"IntegerAndFloat", valueFromInt64(1), valueFromFloat(1), false},
		{"EqualBoolean", valueFromBoolean(true), valueFromBoolean(true), true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.a.identical(tc.b) != tc.want {
				t.Fatal("Canonical identity mismatch")
			}
			if tc.b.identical(tc.a) != tc.want {
				t.Fatal("Canonical identity symmetry mismatch")
			}
		})
	}
}

func TestCanonicalValueImmutability(t *testing.T) {
	const raw = "18446744073709551617"

	t.Run("IndependentBigInput", func(t *testing.T) {
		input, ok := new(big.Int).SetString(raw, 10)
		if !ok {
			t.Fatal("Invalid test fixture")
		}

		n, err := integerFromBig(input)
		if err != nil {
			t.Fatal("INTEGER construction failed")
		}

		v := valueFromInteger(n)
		input.SetInt64(0)

		got, ok := v.asInteger()
		if !ok || got.String() != raw {
			t.Fatal("Canonical value aliased mutable input")
		}
	})

	t.Run("RetrievedBigCopy", func(t *testing.T) {
		v := valueFromInteger(canonicalTestInteger(t, raw))

		n, ok := v.asInteger()
		if !ok {
			t.Fatal("INTEGER retrieval failed")
		}

		n.bigCopy().SetInt64(0)

		got, ok := v.asInteger()
		if !ok || got.String() != raw {
			t.Fatal("Mutable copy altered canonical value")
		}
	})

	t.Run("Addition", func(t *testing.T) {
		v := valueFromInteger(canonicalTestInteger(t, raw))
		n, ok := v.asInteger()
		if !ok {
			t.Fatal("INTEGER retrieval failed")
		}

		result, err := n.add(integerFromInt64(1))
		if err != nil || result.String() != "18446744073709551618" {
			t.Fatal("Unexpected arithmetic result")
		}

		got, ok := v.asInteger()
		if !ok || got.String() != raw {
			t.Fatal("Addition altered canonical predecessor")
		}
	})

	t.Run("Negation", func(t *testing.T) {
		v := valueFromInteger(canonicalTestInteger(t, raw))
		n, ok := v.asInteger()
		if !ok {
			t.Fatal("INTEGER retrieval failed")
		}

		result, err := n.neg()
		if err != nil || result.String() != "-"+raw {
			t.Fatal("Unexpected negation result")
		}

		got, ok := v.asInteger()
		if !ok || got.String() != raw {
			t.Fatal("Negation altered canonical predecessor")
		}
	})

	t.Run("ValueCopy", func(t *testing.T) {
		original := valueFromInteger(canonicalTestInteger(t, raw))
		copied := original

		copied = valueFromInt64(0)

		got, ok := original.asInteger()
		if !ok || got.String() != raw {
			t.Fatal("Assignment altered canonical predecessor")
		}

		if original.identical(copied) {
			t.Fatal("Distinct copied values became identical")
		}
	})

	t.Run("RepeatedRendering", func(t *testing.T) {
		v := valueFromInteger(canonicalTestInteger(t, raw))

		for i := 0; i < 10; i++ {
			got, err := v.render()
			if err != nil || got != raw {
				t.Fatal("Repeated rendering changed payload")
			}
		}

		n, ok := v.asInteger()
		if !ok || n.String() != raw {
			t.Fatal("Rendering altered canonical INTEGER")
		}
	})
}

func TestCanonicalValueFloat(t *testing.T) {
	cases := []struct {
		name      string
		bits      uint64
		other     uint64
		identical bool
		rendered  string
	}{
		{"PositiveZero", 0x0000000000000000, 0x8000000000000000, false, "0"},
		{"NegativeZero", 0x8000000000000000, 0x0000000000000000, false, "-0"},
		{"FiniteFraction", 0x3ff8000000000000, 0x3ff8000000000000, true, "1.5"},
		{"SmallestSubnormal", 0x0000000000000001, 0x0000000000000001, true, "5e-324"},
		{"MaximumFinite", 0x7fefffffffffffff, 0x7fefffffffffffff, true, "1.7976931348623157e+308"},
		{"PositiveInfinity", 0x7ff0000000000000, 0xfff0000000000000, false, "+Inf"},
		{"NegativeInfinity", 0xfff0000000000000, 0xfff0000000000000, true, "-Inf"},
		{"NaNPayload", 0x7ff8000000000001, 0x7ff8000000000002, false, "NaN"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := valueFromFloat(math.Float64frombits(tc.bits))
			other := valueFromFloat(math.Float64frombits(tc.other))

			got, ok := v.asFloat()
			if !ok || math.Float64bits(got) != tc.bits {
				t.Fatal("FLOAT bit pattern was altered")
			}

			if !v.identical(v) {
				t.Fatal("FLOAT internal identity is not reflexive")
			}

			if v.identical(other) != tc.identical {
				t.Fatal("FLOAT bitwise identity mismatch")
			}

			rendered, err := v.render()
			if err != nil || rendered != tc.rendered {
				t.Fatal("FLOAT rendering mismatch")
			}

			if strings.Contains(rendered, "\n") {
				t.Fatal("Unexpected FLOAT rendering delimiter")
			}

			after, ok := v.asFloat()
			if !ok || math.Float64bits(after) != tc.bits {
				t.Fatal("Rendering altered FLOAT bit pattern")
			}
		})
	}
}
