package compiler

import (
	"errors"
	"math/big"
	"math/rand"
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

func TestCompactFractionMatchesBigRat(t *testing.T) {
	const bound = 1<<31 - 1
	type raw struct{ n, d int64 }
	edges := []raw{
		{0, -9}, {1, 1}, {-1, 1}, {1, -1}, {bound, bound - 1},
		{-bound, bound - 1}, {bound - 2, bound}, {bound - 1, -bound},
		{bound + 1, bound}, {1, bound + 1}, {-1 << 63, 3},
		{1, -1 << 63}, {1<<63 - 1, 3}, {-1 << 63, -1},
	}
	construct := func(x raw) (*big.Rat, sicFraction) {
		t.Helper()
		want := new(big.Rat).SetFrac(big.NewInt(x.n), big.NewInt(x.d))
		got := fractionFixture(t, x.n, x.d)
		requireFraction(t, got, want.Num().String()+"/"+want.Denom().String())
		return want, got
	}
	check := func(x, y raw) {
		t.Helper()
		a, va := construct(x)
		b, vb := construct(y)
		if got, err := va.compare(vb); err != nil || got != a.Cmp(b) {
			t.Fatalf("compare %v, %v: got %d, %v", x, y, got, err)
		}
		for op, compute := range map[fractionOperation]func(*big.Rat, *big.Rat, *big.Rat) *big.Rat{
			fractionAdd:      (*big.Rat).Add,
			fractionSubtract: (*big.Rat).Sub,
			fractionMultiply: (*big.Rat).Mul,
			fractionDivide:   (*big.Rat).Quo,
		} {
			got, err := va.arithmetic(vb, op)
			if op == fractionDivide && y.n == 0 {
				if !errors.Is(err, errFractionZeroDivisor) {
					t.Fatalf("zero divisor: got %v", err)
				}
				continue
			}
			if err != nil {
				t.Fatalf("arithmetic %d %v, %v: %v", op, x, y, err)
			}
			want := compute(new(big.Rat), a, b)
			requireFraction(t, got, want.Num().String()+"/"+want.Denom().String())
		}
	}
	for _, x := range edges {
		for _, y := range edges {
			check(x, y)
		}
	}
	r := rand.New(rand.NewSource(90417))
	draw := func() raw {
		return raw{r.Int63n(2*bound+1) - bound, r.Int63n(bound) + 1}
	}
	for i := 0; i < 1000; i++ {
		check(draw(), draw())
	}
}
