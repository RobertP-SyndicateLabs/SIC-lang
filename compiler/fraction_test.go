package compiler

import (
	"errors"
	"math/big"
	"testing"
)

func fractionFixture(t *testing.T, n, d int64) sicFraction {
	t.Helper()
	v, err := fractionFromIntegers(integerFromInt64(n), integerFromInt64(d))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func requireFraction(t *testing.T, v sicFraction, want string) {
	t.Helper()
	got, err := v.renderExact()
	if err != nil || got != want {
		t.Fatalf("fraction: got %q, want %q, error %v", got, want, err)
	}
}

func TestExactFractionNormalization(t *testing.T) {
	requireFraction(t, fractionFixture(t, 2, 6), "1/3")
	requireFraction(t, fractionFixture(t, 2, -6), "-1/3")
	requireFraction(t, fractionFixture(t, -2, -6), "1/3")
	requireFraction(t, fractionFixture(t, 0, -9), "0/1")
	if _, err := fractionFromIntegers(integerFromInt64(1), sicInteger{}); !errors.Is(err, errFractionZeroDivisor) {
		t.Fatal("zero denominator", err)
	}
	if _, err := (sicFraction{}).renderExact(); !errors.Is(err, errFractionInvalid) {
		t.Fatal("invalid zero representation", err)
	}
}

func TestExactFractionArithmetic(t *testing.T) {
	a, b := fractionFixture(t, 1, 3), fractionFixture(t, 2, 3)
	for _, tc := range []struct {
		op   fractionOperation
		want string
	}{
		{fractionAdd, "1/1"},
		{fractionSubtract, "-1/3"},
		{fractionMultiply, "2/9"},
		{fractionDivide, "1/2"},
	} {
		got, err := a.arithmetic(b, tc.op)
		if err != nil {
			t.Fatal(err)
		}
		requireFraction(t, got, tc.want)
	}
	requireFraction(t, a, "1/3")
	requireFraction(t, b, "2/3")
	sum, err := a.arithmetic(b, fractionAdd)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := sum.exactInteger(); !ok || n.String() != "1" {
		t.Fatal("exact whole-number extraction")
	}
	if _, ok := a.exactInteger(); ok {
		t.Fatal("lossy whole-number extraction")
	}
	if cmp, err := a.compare(fractionFixture(t, 2, 6)); err != nil || cmp != 0 {
		t.Fatal("normalized equality", cmp, err)
	}
	if cmp, err := a.compare(b); err != nil || cmp >= 0 {
		t.Fatal("exact ordering", cmp, err)
	}
	if _, err := a.arithmetic(fractionFixture(t, 0, 1), fractionDivide); !errors.Is(err, errFractionZeroDivisor) {
		t.Fatal("division by zero", err)
	}
}

func TestExactFractionResourceCeiling(t *testing.T) {
	n, err := integerFromBig(new(big.Int).Lsh(big.NewInt(1), sicIntegerMaxBits-1))
	if err != nil {
		t.Fatal(err)
	}
	one := integerFromInt64(1)
	large, err := fractionFromIntegers(n, one)
	if err != nil {
		t.Fatal(err)
	}
	small, err := fractionFromIntegers(one, n)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := large.arithmetic(large, fractionMultiply); !errors.Is(err, errFractionLimit) {
		t.Fatal("oversized numerator", err)
	}
	if _, err := small.arithmetic(small, fractionMultiply); !errors.Is(err, errFractionLimit) {
		t.Fatal("oversized denominator", err)
	}
	cancelled, err := large.arithmetic(small, fractionMultiply)
	if err != nil {
		t.Fatal(err)
	}
	requireFraction(t, cancelled, "1/1")
}
