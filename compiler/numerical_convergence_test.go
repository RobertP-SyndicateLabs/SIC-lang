package compiler

import (
	"math"
	"testing"
)

func TestNumericalConvergenceQuotientRemainder(t *testing.T) {
	for _, tc := range []struct {
		a, b, q, r string
	}{
		{"7", "3", "2", "1"},
		{"-7", "3", "-2", "-1"},
		{"7", "-3", "-2", "1"},
		{"-7", "-3", "2", "-1"},
		{"-9223372036854775808", "-1", "9223372036854775808", "0"},
		{"18446744073709551617", "2", "9223372036854775808", "1"},
	} {
		a, err := parseInteger(tc.a)
		if err != nil {
			t.Fatal(err)
		}
		b, err := parseInteger(tc.b)
		if err != nil {
			t.Fatal(err)
		}
		q, err := a.quo(b)
		if err != nil || q.String() != tc.q {
			t.Fatalf("quotient %s / %s: %v %v", tc.a, tc.b, q, err)
		}
		r, err := a.rem(b)
		if err != nil || r.String() != tc.r {
			t.Fatalf("remainder %s / %s: %v %v", tc.a, tc.b, r, err)
		}
		product, err := b.mul(q)
		if err != nil {
			t.Fatal(err)
		}
		reconstructed, err := product.add(r)
		if err != nil || reconstructed.cmp(a) != 0 {
			t.Fatal("quotient/remainder reconstruction failed", err)
		}
	}
	one := integerFromInt64(1)
	zero := integerFromInt64(0)
	if _, err := one.quo(zero); err != errIntegerZeroDivisor {
		t.Fatal("quotient zero divisor", err)
	}
	if _, err := one.rem(zero); err != errIntegerZeroDivisor {
		t.Fatal("remainder zero divisor", err)
	}
}

func TestNumericalConvergenceExactFloatBoundary(t *testing.T) {
	for _, tc := range []struct {
		raw string
		ok  bool
	}{
		{"9007199254740992", true},
		{"9007199254740993", false},
		{"9223372036854775807", false},
		{"-9223372036854775808", true},
		{"9223372036854775808", true},
		{"9223372036854775809", false},
	} {
		v, err := parseInteger(tc.raw)
		if err != nil {
			t.Fatal(err)
		}
		f, ok := v.exactFloat64()
		if ok != tc.ok || (ok && math.IsInf(f, 0)) {
			t.Fatalf("%s: %v %v", tc.raw, f, ok)
		}
		legacy, legacyOK := makeInteger(v).asFloat()
		if legacyOK != ok || legacy != f {
			t.Fatal("legacy conversion diverged")
		}
	}
}
