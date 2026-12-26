package compiler

import (
	"errors"
	"math"
	"math/big"
	"math/rand"
	"testing"
)

func TestWideIntegerArithmeticRetainsIndependentValues(t *testing.T) {
	check := func(x, y *big.Int) {
		t.Helper()
		a, err := integerFromBig(x)
		if err != nil {
			t.Fatal(err)
		}
		b, err := integerFromBig(y)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := a.cmp(b), x.Cmp(y); got != want {
			t.Fatalf("comparison got %d, want %d", got, want)
		}
		for i, op := range []func(sicInteger) (sicInteger, error){a.add, a.sub} {
			want := new(big.Int)
			if i == 0 {
				want.Add(x, y)
			} else {
				want.Sub(x, y)
			}
			got, err := op(b)
			if want.BitLen() > sicIntegerMaxBits {
				if !errors.Is(err, errIntegerLimit) {
					t.Fatalf("overflow got %v", err)
				}
				continue
			}
			if err != nil || got.String() != want.String() || (got.large == nil) != want.IsInt64() {
				t.Fatalf("incorrect exact result or normalization: got %v, %v", got, err)
			}
			if got.large != nil && (got.large == a.large || got.large == b.large) {
				t.Fatal("result reused a borrowed receiver")
			}
		}
		if a.String() != x.String() || b.String() != y.String() {
			t.Fatal("arithmetic mutated a retained input")
		}
	}
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), sicIntegerMaxBits), big.NewInt(1))
	check(max, big.NewInt(1))
	check(new(big.Int).Neg(max), big.NewInt(1))
	check(max, max)
	check(big.NewInt(math.MaxInt64), big.NewInt(1))
	check(big.NewInt(math.MinInt64), big.NewInt(1))
	check(new(big.Int).Lsh(big.NewInt(1), 63), big.NewInt(1))
	check(new(big.Int).Lsh(big.NewInt(1), 80), new(big.Int).Lsh(big.NewInt(1), 80))
	rng := rand.New(rand.NewSource(707032))
	draw := func(bits int) *big.Int {
		n := new(big.Int).Rand(rng, new(big.Int).Lsh(big.NewInt(1), uint(bits)))
		if rng.Intn(2) == 0 {
			n.Neg(n)
		}
		return n
	}
	for _, bits := range []int{32, 63, 64, 65, 128, 768, 3072} {
		for n := 0; n < 200; n++ {
			check(draw(bits), draw(bits))
			check(draw(bits), draw(24))
		}
	}
}

func TestWideIntegerArithmeticLeavesRetainedSnapshotUnchanged(t *testing.T) {
	n := new(big.Int).Lsh(big.NewInt(1), 512)
	start, err := integerFromBig(n)
	if err != nil {
		t.Fatal(err)
	}
	table := newSigilTable()
	writeSigilInteger(table, "balance", start)
	snapshot := snapshotSigilEntries(table)
	n.SetInt64(0)
	result, err := start.add(integerFromInt64(7))
	if err != nil {
		t.Fatal(err)
	}
	writeSigilInteger(table, "balance", result)
	stored, found := lookupRetainedSigilInteger(snapshot, "balance")
	if !found || stored.large == nil || stored.bitLen() != 513 || stored.cmp(start) != 0 ||
		result.cmp(stored) <= 0 {
		t.Fatal("arithmetic or publication changed its predecessor")
	}
}
