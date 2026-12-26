package compiler

import (
	"errors"
	"math"
	"math/big"
	"strconv"
)

const sicIntegerMaxBits = 65536

// ceil(65536 * log10(2)).
const sicIntegerMaxDecimalDigits = 19729

var (
	errIntegerLimit = errors.New(
		"INTEGER resource ceiling exceeded",
	)

	errIntegerSyntax = errors.New(
		"invalid INTEGER representation",
	)

	errIntegerZeroDivisor = errors.New(
		"INTEGER division by zero",
	)
)

// sicInteger represents one mathematical integer.
//
// A nil large field selects the fixed-width representation.
// Expanded values are immutable after construction.
// The zero value represents mathematical zero.
type sicInteger struct {
	small int64
	large *big.Int
}

func integerFromInt64(v int64) sicInteger {
	return sicInteger{small: v}
}

// integerFromBig validates and takes an independent copy.
// Values representable as int64 are normalized immediately.
func integerFromBig(v *big.Int) (sicInteger, error) {
	if v.BitLen() > sicIntegerMaxBits {
		return sicInteger{}, errIntegerLimit
	}

	if v.IsInt64() {
		return integerFromInt64(v.Int64()), nil
	}

	return sicInteger{
		large: new(big.Int).Set(v),
	}, nil
}

// parseInteger accepts signed ASCII decimal integers.
// It rejects whitespace, fractional syntax and exponent syntax.
// Leading zeros are accepted and normalized.
func parseInteger(raw string) (sicInteger, error) {
	if len(raw) == 0 {
		return sicInteger{}, errIntegerSyntax
	}

	// Unsigned spellings up to 18 digits fit in int64. Validate and
	// accumulate in one pass rather than scanning and parsing twice.
	// Signed, larger, and other leading spellings keep the general path.
	if len(raw) <= 18 && raw[0] >= '0' && raw[0] <= '9' {
		var n int64
		for i := 0; i < len(raw); i++ {
			digit := raw[i] - '0'
			if digit > 9 {
				return sicInteger{}, errIntegerSyntax
			}
			n = n*10 + int64(digit)
		}
		return integerFromInt64(n), nil
	}

	start := 0
	negative := false

	if raw[0] == '+' || raw[0] == '-' {
		negative = raw[0] == '-'
		start++
	}

	if start == len(raw) {
		return sicInteger{}, errIntegerSyntax
	}

	first := len(raw)

	for i := start; i < len(raw); i++ {
		c := raw[i]

		if c < '0' || c > '9' {
			return sicInteger{}, errIntegerSyntax
		}

		if first == len(raw) && c != '0' {
			first = i
		}
	}

	if first == len(raw) {
		return integerFromInt64(0), nil
	}

	digits := raw[first:]

	if len(digits) > sicIntegerMaxDecimalDigits {
		return sicInteger{}, errIntegerLimit
	}

	normalized := digits

	if negative {
		normalized = "-" + digits
	}

	if n, err := strconv.ParseInt(
		normalized, 10, 64,
	); err == nil {
		return integerFromInt64(n), nil
	}

	n, ok := new(big.Int).SetString(normalized, 10)

	if !ok {
		return sicInteger{}, errIntegerSyntax
	}

	return integerFromBig(n)
}

func (v sicInteger) String() string {
	if v.large != nil {
		return v.large.String()
	}

	return strconv.FormatInt(v.small, 10)
}

func (v sicInteger) sign() int {
	if v.large != nil {
		return v.large.Sign()
	}

	switch {
	case v.small < 0:
		return -1
	case v.small > 0:
		return 1
	default:
		return 0
	}
}

// bigCopy never exposes mutable internal storage.
func (v sicInteger) bigCopy() *big.Int {
	if v.large != nil {
		return new(big.Int).Set(v.large)
	}

	return big.NewInt(v.small)
}

func (v sicInteger) bitLen() int {
	if v.large != nil {
		return v.large.BitLen()
	}

	return big.NewInt(v.small).BitLen()
}

func (v sicInteger) cmp(w sicInteger) int {
	if v.large == nil && w.large == nil {
		switch {
		case v.small < w.small:
			return -1
		case v.small > w.small:
			return 1
		default:
			return 0
		}
	}

	var a, b big.Int
	return integerArithmeticOperand(v, &a).Cmp(integerArithmeticOperand(w, &b))
}

func (v sicInteger) add(w sicInteger) (sicInteger, error) {
	if v.large == nil && w.large == nil {
		a, b := v.small, w.small

		overflow :=
			(b > 0 && a > math.MaxInt64-b) ||
				(b < 0 && a < math.MinInt64-b)

		if !overflow {
			return integerFromInt64(a + b), nil
		}
	}

	var a, b big.Int
	n := new(big.Int).Add(integerArithmeticOperand(v, &a), integerArithmeticOperand(w, &b))
	return retainOwnedIntegerResult(n)
}

func (v sicInteger) sub(w sicInteger) (sicInteger, error) {
	if v.large == nil && w.large == nil {
		a, b := v.small, w.small

		overflow :=
			(b > 0 && a < math.MinInt64+b) ||
				(b < 0 && a > math.MaxInt64+b)

		if !overflow {
			return integerFromInt64(a - b), nil
		}
	}

	var a, b big.Int
	n := new(big.Int).Sub(integerArithmeticOperand(v, &a), integerArithmeticOperand(w, &b))
	return retainOwnedIntegerResult(n)
}

func (v sicInteger) mul(w sicInteger) (sicInteger, error) {
	if v.sign() == 0 || w.sign() == 0 {
		return integerFromInt64(0), nil
	}

	if v.large == nil && w.large == nil {
		a, b := v.small, w.small

		exceptional :=
			(a == math.MinInt64 && b == -1) ||
				(b == math.MinInt64 && a == -1)

		if !exceptional {
			product := a * b

			if product/b == a {
				return integerFromInt64(product), nil
			}
		}
	}

	// For nonzero operands, the product requires at least
	// bitLen(a) + bitLen(b) - 1 magnitude bits.
	// Reject guaranteed oversized products before allocation.
	if v.bitLen()+w.bitLen()-1 > sicIntegerMaxBits {
		return sicInteger{}, errIntegerLimit
	}

	n := new(big.Int).Mul(v.bigCopy(), w.bigCopy())

	return integerFromBig(n)
}

func (v sicInteger) neg() (sicInteger, error) {
	if v.large == nil && v.small != math.MinInt64 {
		return integerFromInt64(-v.small), nil
	}

	n := new(big.Int).Neg(v.bigCopy())

	return integerFromBig(n)
}

// quo computes the exact truncated INTEGER quotient without float promotion.
func (v sicInteger) quo(w sicInteger) (sicInteger, error) {
	if w.sign() == 0 {
		return sicInteger{}, errIntegerZeroDivisor
	}

	if v.large == nil && w.large == nil {
		if !(v.small == math.MinInt64 && w.small == -1) {
			return integerFromInt64(v.small / w.small), nil
		}
	}

	return integerFromBig(new(big.Int).Quo(v.bigCopy(), w.bigCopy()))
}

// exactFloat64 is an explicit compatibility conversion. A rounded or
// non-finite result is not an exact representation of an INTEGER.
func (v sicInteger) exactFloat64() (float64, bool) {
	if v.large == nil {
		f := float64(v.small)
		if f >= 9223372036854775808.0 || int64(f) != v.small {
			return 0, false
		}
		return f, true
	}

	f, accuracy := v.bigCopy().Float64()
	if accuracy != big.Exact || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// rem uses truncated-quotient remainder semantics.
// A nonzero remainder has the sign of the dividend.
func (v sicInteger) rem(w sicInteger) (sicInteger, error) {
	if w.sign() == 0 {
		return sicInteger{}, errIntegerZeroDivisor
	}

	if v.large == nil && w.large == nil {
		return integerFromInt64(v.small % w.small), nil
	}

	n := new(big.Int).Rem(v.bigCopy(), w.bigCopy())

	return integerFromBig(n)
}
