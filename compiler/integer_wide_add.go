package compiler

import "math/big"

// integerArithmeticOperand returns a read-only operand for Add, Sub, or
// Cmp. Never use a retained operand as the receiver of a mutating operation.
func integerArithmeticOperand(v sicInteger, scratch *big.Int) *big.Int {
	if v.large != nil {
		return v.large
	}
	return scratch.SetInt64(v.small)
}

// retainOwnedIntegerResult transfers a fresh receiver that has no other
// owner. It must not replace integerFromBig for borrowed host inputs.
func retainOwnedIntegerResult(v *big.Int) (sicInteger, error) {
	if v.BitLen() > sicIntegerMaxBits {
		return sicInteger{}, errIntegerLimit
	}
	if v.IsInt64() {
		return integerFromInt64(v.Int64()), nil
	}
	return sicInteger{large: v}, nil
}
