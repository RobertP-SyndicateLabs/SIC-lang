package compiler

import "math/big"

// compareWideFractions orders two retained fractions exactly. Their
// denominators are positive, so ordering the cross-products is enough.
// Neither operand is a receiver: expanded INTEGERs remain immutable.
// The transient products can use twice the admitted component width,
// as in the former big.Rat comparison.
func compareWideFractions(v, w sicFraction) int {
	var left, right, a, b, c, d big.Int
	left.Mul(fractionCompareOperand(v.numerator, &a), fractionCompareOperand(w.denominator, &b))
	right.Mul(fractionCompareOperand(w.numerator, &c), fractionCompareOperand(v.denominator, &d))
	return left.Cmp(&right)
}

func fractionCompareOperand(v sicInteger, scratch *big.Int) *big.Int {
	if v.large != nil {
		return v.large
	}
	return scratch.SetInt64(v.small)
}
