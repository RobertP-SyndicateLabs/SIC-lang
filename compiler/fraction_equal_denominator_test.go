package compiler

import (
	"math"
	"math/big"
	"math/rand"
	"testing"
)

func TestSmallEqualDenominatorFractionAgainstRat(t *testing.T) {
	boundary := []int64{math.MinInt64, math.MinInt64 + 1, -7, -1, 0, 1, 7, math.MaxInt64 - 1, math.MaxInt64}
	probe := func(a, b, d1, d2 int64) {
		v, e := fractionFromIntegers(integerFromInt64(a), integerFromInt64(d1))
		if e != nil {
			t.Fatal(e)
		}
		w, e := fractionFromIntegers(integerFromInt64(b), integerFromInt64(d2))
		if e != nil {
			t.Fatal(e)
		}
		for _, op := range []fractionOperation{fractionAdd, fractionSubtract, fractionMultiply, fractionDivide} {
			got, err := v.arithmetic(w, op)
			if op == fractionDivide && b == 0 {
				if err != errFractionZeroDivisor {
					t.Fatalf("zero divisor: %v", err)
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			x, y := big.NewRat(a, d1), big.NewRat(b, d2)
			want := new(big.Rat)
			switch op {
			case fractionAdd:
				want.Add(x, y)
			case fractionSubtract:
				want.Sub(x, y)
			case fractionMultiply:
				want.Mul(x, y)
			case fractionDivide:
				want.Quo(x, y)
			}
			if got.numerator.String() != want.Num().String() || got.denominator.String() != want.Denom().String() {
				t.Fatalf("%d/%d op %d %d/%d: got %s/%s, want %s", a, d1, op, b, d2, got.numerator.String(), got.denominator.String(), want.String())
			}
		}
	}
	for _, a := range boundary {
		for _, b := range boundary {
			for _, d := range []int64{1, 2, 3, 7, math.MaxInt64} {
				probe(a, b, d, d)
				probe(a, b, d, 2)
			}
		}
	}
	r := rand.New(rand.NewSource(31201))
	for i := 0; i < 4000; i++ {
		a, b := int64(r.Uint64()), int64(r.Uint64())
		d := 1 + r.Int63n(100000)
		probe(a, b, d, d)
	}
}

func TestSmallEqualDenominatorFractionPathAndFallback(t *testing.T) {
	f := func(n, d int64) sicFraction {
		v, err := fractionFromIntegers(integerFromInt64(n), integerFromInt64(d))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, tc := range []struct {
		name string
		a, b sicFraction
		op   fractionOperation
		ok   bool
		n, d int64
	}{
		{"reduction", f(1, 3), f(2, 3), fractionAdd, true, 1, 1},
		{"zero", f(-1, 3), f(1, 3), fractionAdd, true, 0, 1},
		{"minimum", f(math.MinInt64+1, 1), f(1, 1), fractionSubtract, true, math.MinInt64, 1},
		{"add-overflow", f(math.MaxInt64, 1), f(1, 1), fractionAdd, false, 0, 0},
		{"subtract-overflow", f(math.MinInt64, 1), f(1, 1), fractionSubtract, false, 0, 0},
		{"unequal", f(1, 3), f(1, 7), fractionAdd, false, 0, 0},
		{"multiplication", f(1, 3), f(2, 3), fractionMultiply, false, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := smallEqualDenominatorFraction(tc.a, tc.b, tc.op)
			if ok != tc.ok || (ok && (got.numerator != integerFromInt64(tc.n) || got.denominator != integerFromInt64(tc.d))) {
				t.Fatalf("unexpected result: %v / %v, fast path %v", got.numerator, got.denominator, ok)
			}
		})
	}
}
