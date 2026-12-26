package compiler

import (
	"math/big"
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

func TestIntegerShortDecimalMatchesExactParser(t *testing.T) {
	valid := []string{
		"0", "000000000000000000", "999999999999999999",
		"0000000000000000001", "+999999999999999999", "-999999999999999999",
		"9223372036854775807", "-9223372036854775808", "9223372036854775808",
	}
	rng := rand.New(rand.NewSource(14817))
	for i := 0; i < 4000; i++ {
		n := rng.Int63n(1_000_000_000_000_000_000)
		s := strconv.FormatInt(n, 10)
		valid = append(valid, strings.Repeat("0", rng.Intn(20-len(s)))+s)
	}
	for _, s := range valid {
		want, ok := new(big.Int).SetString(s, 10)
		if !ok {
			t.Fatalf("bad test input %q", s)
		}
		got, err := parseInteger(s)
		if err != nil || got.String() != want.String() {
			t.Fatalf("%q: got %s, %v; want %s", s, got.String(), err, want.String())
		}
	}
	// Cover every possible byte after an ASCII digit. Non-digits must
	// still fail with syntax, not wrap into the result.
	for i := 0; i < 256; i++ {
		b := byte(i)
		if b >= '0' && b <= '9' {
			continue
		}
		s := "1" + string([]byte{b})
		if _, err := parseInteger(s); err != errIntegerSyntax {
			t.Fatalf("byte %#x: got %v; want syntax error", b, err)
		}
	}
}
