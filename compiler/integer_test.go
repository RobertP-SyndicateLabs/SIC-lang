package compiler

import (
	"errors"
	"math"
	"math/big"
	"math/rand"
	"testing"
)

func mustParseInteger(t *testing.T, raw string) sicInteger {
	t.Helper()

	v, err := parseInteger(raw)

	if err != nil {
		t.Fatalf("parse INTEGER %q: %v", raw, err)
	}

	return v
}

func TestIntegerPrimitiveParsing(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		want     string
		expanded bool
	}{
		{"Zero", "0", "0", false},
		{"NegativeZero", "-0", "0", false},
		{"LeadingZeros", "00042", "42", false},
		{"ExplicitPositive", "+42", "42", false},
		{"OrdinaryNegative", "-42", "-42", false},
		{"Binary64Boundary", "9007199254740993", "9007199254740993", false},
		{"MaxInt64", "9223372036854775807", "9223372036854775807", false},
		{"MinInt64", "-9223372036854775808", "-9223372036854775808", false},
		{"PositivePromotion", "9223372036854775808", "9223372036854775808", true},
		{"NegativePromotion", "-9223372036854775809", "-9223372036854775809", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := mustParseInteger(t, tc.raw)

			if v.String() != tc.want {
				t.Fatalf("got %s; want %s", v.String(), tc.want)
			}

			if (v.large != nil) != tc.expanded {
				t.Fatal("unexpected representation")
			}
		})
	}

	invalid := []string{
		"", "+", "-", " 1", "1 ", "1.0",
		"1e3", "0x10", "1_000", "--1",
		"NaN", "Inf", "\u0661", "1\x00",
	}

	for _, raw := range invalid {
		if _, err := parseInteger(raw); !errors.Is(
			err, errIntegerSyntax,
		) {
			t.Errorf("invalid input %q: got %v", raw, err)
		}
	}
}

func TestIntegerPrimitiveArithmetic(t *testing.T) {
	cases := []struct {
		name     string
		op       string
		a        string
		b        string
		want     string
		expanded bool
	}{
		{"AddOrdinary", "+", "20", "22", "42", false},
		{"AddExact", "+", "9007199254740992", "1", "9007199254740993", false},
		{"AddPositivePromotion", "+", "9223372036854775807", "1", "9223372036854775808", true},
		{"AddNegativePromotion", "+", "-9223372036854775808", "-1", "-9223372036854775809", true},
		{"AddDemotion", "+", "9223372036854775808", "-9223372036854775807", "1", false},
		{"SubOrdinary", "-", "50", "8", "42", false},
		{"SubExact", "-", "9007199254740993", "9007199254740992", "1", false},
		{"SubPositivePromotion", "-", "9223372036854775807", "-1", "9223372036854775808", true},
		{"SubNegativePromotion", "-", "-9223372036854775808", "1", "-9223372036854775809", true},
		{"SubDemotion", "-", "9223372036854775808", "9223372036854775807", "1", false},
		{"MulOrdinary", "*", "6", "7", "42", false},
		{"MulExact", "*", "9007199254740993", "3", "27021597764222979", false},
		{"MulPromotion", "*", "9223372036854775807", "2", "18446744073709551614", true},
		{"MulMinNegativeOne", "*", "-9223372036854775808", "-1", "9223372036854775808", true},
		{"MulNegativeOneMin", "*", "-1", "-9223372036854775808", "9223372036854775808", true},
		{"MulNegativePromotion", "*", "-9223372036854775808", "2", "-18446744073709551616", true},
		{"MulZeroDemotion", "*", "9223372036854775808", "0", "0", false},
		{"MulLargeSquare", "*", "9223372036854775808", "9223372036854775808", "85070591730234615865843651857942052864", true},
		{"NegOrdinary", "neg", "42", "0", "-42", false},
		{"NegMinPromotion", "neg", "-9223372036854775808", "0", "9223372036854775808", true},
		{"NegDemotion", "neg", "9223372036854775808", "0", "-9223372036854775808", false},
		{"RemOrdinary", "%", "17", "5", "2", false},
		{"RemNegativeDividend", "%", "-17", "5", "-2", false},
		{"RemNegativeDivisor", "%", "17", "-5", "2", false},
		{"RemExact", "%", "9007199254740993", "2", "1", false},
		{"RemExpanded", "%", "9223372036854775808", "3", "2", false},
		{"RemMinNegativeOne", "%", "-9223372036854775808", "-1", "0", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := mustParseInteger(t, tc.a)
			b := mustParseInteger(t, tc.b)

			originalA, originalB := a.String(), b.String()

			var got sicInteger
			var err error

			switch tc.op {
			case "+":
				got, err = a.add(b)
			case "-":
				got, err = a.sub(b)
			case "*":
				got, err = a.mul(b)
			case "%":
				got, err = a.rem(b)
			case "neg":
				got, err = a.neg()
			default:
				t.Fatal("unknown test operation")
			}

			if err != nil {
				t.Fatal(err)
			}

			if got.String() != tc.want {
				t.Fatalf("got %s; want %s", got.String(), tc.want)
			}

			if (got.large != nil) != tc.expanded {
				t.Fatal("unexpected representation")
			}

			if a.String() != originalA || b.String() != originalB {
				t.Fatal("operand mutated")
			}
		})
	}
}

func TestIntegerPrimitiveComparison(t *testing.T) {
	cases := []struct {
		a    string
		b    string
		want int
	}{
		{"0", "0", 0},
		{"42", "41", 1},
		{"41", "42", -1},
		{"9007199254740993", "9007199254740992", 1},
		{"9223372036854775808", "9223372036854775807", 1},
		{"-9223372036854775809", "-9223372036854775808", -1},
		{"9223372036854775808", "9223372036854775808", 0},
	}

	for _, tc := range cases {
		a := mustParseInteger(t, tc.a)
		b := mustParseInteger(t, tc.b)

		if got := a.cmp(b); got != tc.want {
			t.Errorf("%s cmp %s: got %d; want %d",
				tc.a, tc.b, got, tc.want)
		}
	}
}

func TestIntegerPrimitiveZeroDivisor(t *testing.T) {
	for _, raw := range []string{
		"42", "9223372036854775808",
	} {
		v := mustParseInteger(t, raw)

		if _, err := v.rem(sicInteger{}); !errors.Is(
			err, errIntegerZeroDivisor,
		) {
			t.Fatalf("unexpected zero divisor result: %v", err)
		}
	}
}

func TestIntegerPrimitiveResourceCeiling(t *testing.T) {
	one := big.NewInt(1)

	max := new(big.Int).Lsh(
		big.NewInt(1), sicIntegerMaxBits,
	)
	max.Sub(max, one)

	over := new(big.Int).Add(max, one)

	t.Run("MaximumMagnitude", func(t *testing.T) {
		v := mustParseInteger(t, max.String())

		if v.bitLen() != sicIntegerMaxBits {
			t.Fatal("incorrect maximum bit length")
		}

		if v.String() != max.String() {
			t.Fatal("maximum magnitude changed")
		}
	})

	t.Run("NegativeMaximum", func(t *testing.T) {
		raw := "-" + max.String()
		v := mustParseInteger(t, raw)

		if v.bitLen() != sicIntegerMaxBits ||
			v.String() != raw {
			t.Fatal("negative maximum changed")
		}
	})

	t.Run("OversizedLiteral", func(t *testing.T) {
		for _, raw := range []string{
			over.String(), "-" + over.String(),
		} {
			if _, err := parseInteger(raw); !errors.Is(
				err, errIntegerLimit,
			) {
				t.Fatalf("unexpected limit result: %v", err)
			}
		}
	})

	t.Run("OversizedAddition", func(t *testing.T) {
		v := mustParseInteger(t, max.String())

		if _, err := v.add(integerFromInt64(1)); !errors.Is(
			err, errIntegerLimit,
		) {
			t.Fatalf("unexpected limit result: %v", err)
		}

		if v.String() != max.String() {
			t.Fatal("failed operation mutated operand")
		}
	})

	t.Run("OversizedSubtraction", func(t *testing.T) {
		v := mustParseInteger(t, "-"+max.String())

		if _, err := v.sub(integerFromInt64(1)); !errors.Is(
			err, errIntegerLimit,
		) {
			t.Fatalf("unexpected limit result: %v", err)
		}
	})

	t.Run("OversizedMultiplication", func(t *testing.T) {
		v := mustParseInteger(t, max.String())

		if _, err := v.mul(integerFromInt64(2)); !errors.Is(
			err, errIntegerLimit,
		) {
			t.Fatalf("unexpected limit result: %v", err)
		}
	})

	t.Run("AmbiguousProductLimit", func(t *testing.T) {
		raw := new(big.Int).Lsh(
			big.NewInt(1), 32768,
		)

		raw.Sub(raw, one)

		v := mustParseInteger(t, raw.String())
		got, err := v.mul(v)

		if err != nil {
			t.Fatal(err)
		}

		if got.bitLen() != sicIntegerMaxBits {
			t.Fatal("valid boundary product rejected")
		}

		if got.String() != new(big.Int).Mul(raw, raw).String() {
			t.Fatal("incorrect boundary product")
		}
	})

	t.Run("PostProductLimit", func(t *testing.T) {
		raw := new(big.Int).Lsh(
			big.NewInt(1), 32769,
		)
		raw.Sub(raw, one)

		other := new(big.Int).Lsh(
			big.NewInt(1), 32768,
		)
		other.Sub(other, one)

		a := mustParseInteger(t, raw.String())
		b := mustParseInteger(t, other.String())

		if _, err := a.mul(b); !errors.Is(
			err, errIntegerLimit,
		) {
			t.Fatalf("unexpected post-product result: %v", err)
		}
	})

	t.Run("CancellationAtCeiling", func(t *testing.T) {
		v := mustParseInteger(t, max.String())
		got, err := v.sub(v)

		if err != nil || got.String() != "0" ||
			got.large != nil {
			t.Fatal("valid cancellation rejected")
		}
	})

	t.Run("ZeroProductAtCeiling", func(t *testing.T) {
		v := mustParseInteger(t, max.String())
		got, err := v.mul(sicInteger{})

		if err != nil || got.String() != "0" ||
			got.large != nil {
			t.Fatal("valid zero product rejected")
		}
	})
}

func TestIntegerPrimitiveOwnership(t *testing.T) {
	raw := new(big.Int).Lsh(big.NewInt(1), 100)

	want := raw.String()

	v, err := integerFromBig(raw)

	if err != nil {
		t.Fatal(err)
	}

	raw.SetInt64(0)

	if v.String() != want {
		t.Fatal("constructor retained mutable alias")
	}

	copy := v.bigCopy()
	copy.SetInt64(1)

	if v.String() != want {
		t.Fatal("conversion exposed mutable alias")
	}

	alias := v

	if _, err := alias.add(integerFromInt64(1)); err != nil {
		t.Fatal(err)
	}

	if v.String() != want || alias.String() != want {
		t.Fatal("arithmetic mutated shared representation")
	}
}

func TestIntegerPrimitiveDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(65536))

	boundary := []int64{
		math.MinInt64,
		math.MinInt64 + 1,
		-9007199254740993,
		-1, 0, 1,
		9007199254740993,
		math.MaxInt64 - 1,
		math.MaxInt64,
	}

	checks := 0

	verify := func(a, b *big.Int) {
		t.Helper()

		av := mustParseInteger(t, a.String())
		bv := mustParseInteger(t, b.String())

		verifyResult := func(
			op string,
			got sicInteger,
			err error,
			want *big.Int,
		) {
			t.Helper()

			if err != nil || got.String() != want.String() {
				t.Fatalf("%s %s %s: got %s, err %v; want %s",
					a, op, b, got.String(), err, want)
			}

			if (got.large == nil) != want.IsInt64() {
				t.Fatal("noncanonical representation")
			}

			checks++
		}

		got, err := av.add(bv)
		verifyResult("+", got, err, new(big.Int).Add(a, b))

		got, err = av.sub(bv)
		verifyResult("-", got, err, new(big.Int).Sub(a, b))

		got, err = av.mul(bv)
		verifyResult("*", got, err, new(big.Int).Mul(a, b))

		got, err = av.neg()
		verifyResult("neg", got, err, new(big.Int).Neg(a))

		if b.Sign() != 0 {
			got, err = av.rem(bv)
			verifyResult("%", got, err, new(big.Int).Rem(a, b))
		} else {
			if _, err := av.rem(bv); !errors.Is(
				err, errIntegerZeroDivisor,
			) {
				t.Fatal("zero divisor accepted")
			}

			checks++
		}

		if av.cmp(bv) != a.Cmp(b) {
			t.Fatal("comparison divergence")
		}

		checks++

		if av.String() != a.String() ||
			bv.String() != b.String() {
			t.Fatal("operand mutation")
		}
	}

	for _, a := range boundary {
		for _, b := range boundary {
			verify(big.NewInt(a), big.NewInt(b))
		}
	}

	for i := 0; i < 2048; i++ {
		verify(
			big.NewInt(int64(rng.Uint64())),
			big.NewInt(int64(rng.Uint64())),
		)
	}

	for i := 0; i < 512; i++ {
		a := new(big.Int).Rand(
			rng,
			new(big.Int).Lsh(big.NewInt(1), 256),
		)

		b := new(big.Int).Rand(
			rng,
			new(big.Int).Lsh(big.NewInt(1), 256),
		)

		if i%2 == 0 {
			a.Neg(a)
		}

		if i%3 == 0 {
			b.Neg(b)
		}

		verify(a, b)
	}

	if checks != 15846 {
		t.Fatalf("unexpected differential count: %d", checks)
	}

	t.Logf("Verified differential checks: %d", checks)
}
