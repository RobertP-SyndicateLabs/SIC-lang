package compiler

import (
	"math/big"
	"math/rand"
	"testing"
)

func TestWideFractionComparisonKeepsExactOrder(t *testing.T) {
	rng := rand.New(rand.NewSource(177942))
	makeInt := func(width int, negative bool) *big.Int {
		n := new(big.Int).Rand(rng, new(big.Int).Lsh(big.NewInt(1), uint(width-1)))
		n.SetBit(n, width-1, 1)
		if negative {
			n.Neg(n)
		}
		return n
	}
	toFraction := func(n, d *big.Int) (sicFraction, *big.Rat) {
		t.Helper()
		in, err := integerFromBig(n)
		if err != nil {
			t.Fatal(err)
		}
		id, err := integerFromBig(d)
		if err != nil {
			t.Fatal(err)
		}
		f, err := fractionFromIntegers(in, id)
		if err != nil {
			t.Fatal(err)
		}
		return f, new(big.Rat).SetFrac(n, d)
	}
	check := func(x, y sicFraction, a, b *big.Rat) {
		t.Helper()
		want := a.Cmp(b)
		if got, err := x.compare(y); err != nil || got != want {
			t.Fatalf("comparison got %d, %v; want %d", got, err, want)
		}
		if got, err := y.compare(x); err != nil || got != -want {
			t.Fatalf("reverse comparison got %d, %v; want %d", got, err, -want)
		}
		if got, err := x.compare(x); err != nil || got != 0 {
			t.Fatalf("self comparison got %d, %v", got, err)
		}
		if x.numerator.String() != a.Num().String() || x.denominator.String() != a.Denom().String() ||
			y.numerator.String() != b.Num().String() || y.denominator.String() != b.Denom().String() {
			t.Fatal("comparison mutated a retained fraction")
		}
	}
	for _, width := range []int{31, 32, 62, 64, 65, 128, 256, 1024, 4096, sicIntegerMaxBits} {
		count := 180
		if width == sicIntegerMaxBits {
			count = 2
		}
		for i := 0; i < count; i++ {
			x, a := toFraction(makeInt(width, rng.Intn(2) == 0), makeInt(max(width-3, 1), false))
			y, b := toFraction(makeInt(max(width-i%11, 1), rng.Intn(2) == 0), makeInt(max(width-7, 1), false))
			check(x, y, a, b)
		}
		// Adjacent exact values beyond float resolution: cross-products
		// differ by one despite having the same leading bits.
		n := makeInt(width-1, false)
		den := new(big.Int).Lsh(new(big.Int).Set(n), 1)
		x, a := toFraction(n, new(big.Int).Add(den, big.NewInt(1)))
		y, b := toFraction(new(big.Int).Sub(n, big.NewInt(1)), new(big.Int).Sub(den, big.NewInt(1)))
		check(x, y, a, b)
	}
	zero, a := toFraction(big.NewInt(0), big.NewInt(1))
	neg, b := toFraction(makeInt(200, true), makeInt(100, false))
	check(zero, neg, a, b)
}
