package compiler

import (
	"math"
	"math/big"
	"reflect"
	"strconv"
	"testing"
)

func TestInlineExactFractionValueAndFallback(t *testing.T) {
	bigNumerator, err := integerFromBig(new(big.Int).Lsh(big.NewInt(-1), 128))
	if err != nil {
		t.Fatal(err)
	}
	bigDenominator, err := integerFromBig(new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		num, den sicInteger
		inline   bool
	}{
		{"zero", integerFromInt64(0), integerFromInt64(1), true},
		{"negative", integerFromInt64(-17), integerFromInt64(19), true},
		{"minimum int64", integerFromInt64(math.MinInt64), integerFromInt64(3), true},
		{"last inline denominator", integerFromInt64(1), integerFromInt64(math.MaxUint32), true},
		{"first retained denominator", integerFromInt64(1), integerFromInt64(math.MaxUint32 + 1), false},
		{"expanded numerator", bigNumerator, integerFromInt64(7), true},
		{"expanded denominator", integerFromInt64(11), bigDenominator, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := fractionFromIntegers(tc.num, tc.den)
			if err != nil {
				t.Fatal(err)
			}
			v, err := valueFromFraction(f)
			if err != nil {
				t.Fatal(err)
			}
			if tc.inline != (v.inlineDenominator != 0) || tc.inline != (v.fraction == nil) {
				t.Fatal("unexpected retained representation")
			}
			other := sicValue{kind: valueFraction, fraction: &f}
			if !v.identical(other) || !other.identical(v) {
				t.Fatal("value identity depends on representation")
			}
			got, ok := v.asFraction()
			if !ok || got.numerator.cmp(f.numerator) != 0 || got.denominator.cmp(f.denominator) != 0 {
				t.Fatal("retention changed the exact fraction")
			}
			text, err := v.render()
			want, _ := f.renderExact()
			if err != nil || text != want {
				t.Fatalf("render = %q, %v; want %q", text, err, want)
			}
			if _, ok := v.asInteger(); ok {
				t.Fatal("fraction implicitly promoted to INTEGER")
			}
			if _, ok := v.asFloat(); ok {
				t.Fatal("fraction implicitly promoted to FLOAT")
			}
		})
	}
	if _, err := valueFromFraction(sicFraction{}); err != errFractionInvalid {
		t.Fatalf("invalid fraction returned %v", err)
	}
	if _, ok := (sicValue{kind: valueFraction}).asFraction(); ok {
		t.Fatal("missing fraction storage admitted")
	}
}

func TestInlineFractionDoesNotEnlarge64BitValue(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Skip("64-bit layout check")
	}
	type beforeInlineFraction struct {
		kind        valueKind
		s           string
		i           sicInteger
		f           float64
		b           bool
		structured  *structuredValue
		fraction    *sicFraction
		observation *observationMetadata
	}
	if current, previous := reflect.TypeOf(sicValue{}).Size(), reflect.TypeOf(beforeInlineFraction{}).Size(); current != previous {
		t.Fatalf("value grew from %d to %d bytes", previous, current)
	}
}
