package compiler

import (
	"errors"
	"math/big"
)

var errFractionLimit = errors.New("exact fraction resource ceiling exceeded")
var errFractionZeroDivisor = errors.New("exact fraction division by zero")
var errFractionInvalid = errors.New("invalid exact fraction")

// sicFraction is an experimental internal mathematical representation.
// Its components are reduced, immutable INTEGERs, with positive denominator.
// The zero Go value is invalid, not the mathematical fraction zero.
// No manuscript syntax or implicit numeric promotion is authorized here.
type sicFraction struct {
	numerator   sicInteger
	denominator sicInteger
}

func fractionFromIntegers(n, d sicInteger) (sicFraction, error) {
	if d.sign() == 0 {
		return sicFraction{}, errFractionZeroDivisor
	}
	return fractionFromRat(new(big.Rat).SetFrac(n.bigCopy(), d.bigCopy()))
}

// Only normalized results enter retained storage. Each component has
// the existing INTEGER magnitude ceiling.
func fractionFromRat(r *big.Rat) (sicFraction, error) {
	if r.Num().BitLen() > sicIntegerMaxBits || r.Denom().BitLen() > sicIntegerMaxBits {
		return sicFraction{}, errFractionLimit
	}
	n, err := integerFromBig(r.Num())
	if err != nil {
		return sicFraction{}, err
	}
	d, err := integerFromBig(r.Denom())
	if err != nil {
		return sicFraction{}, err
	}
	return sicFraction{numerator: n, denominator: d}, nil
}

func (v sicFraction) valid() bool {
	return v.denominator.sign() > 0
}

func (v sicFraction) ratCopy() *big.Rat {
	return new(big.Rat).SetFrac(v.numerator.bigCopy(), v.denominator.bigCopy())
}

// renderExact is an internal lossless representation, not a grammar
// or a JSON serialization contract.
func (v sicFraction) renderExact() (string, error) {
	if !v.valid() {
		return "", errFractionInvalid
	}
	return v.numerator.String() + "/" + v.denominator.String(), nil
}

type fractionOperation uint8

const (
	fractionAdd fractionOperation = iota
	fractionSubtract
	fractionMultiply
	fractionDivide
)

// Each operand is bounded before arithmetic. Binary operations can
// require cross-products up to twice the component bit ceiling, plus
// one bit for addition. Reduced results are checked before publication.
// This is a component bound, not a total host-memory or timing proof.
func (v sicFraction) arithmetic(w sicFraction, op fractionOperation) (sicFraction, error) {
	if !v.valid() || !w.valid() {
		return sicFraction{}, errFractionInvalid
	}
	if op == fractionDivide && w.numerator.sign() == 0 {
		return sicFraction{}, errFractionZeroDivisor
	}
	a, b := v.ratCopy(), w.ratCopy()
	out := new(big.Rat)
	switch op {
	case fractionAdd:
		out.Add(a, b)
	case fractionSubtract:
		out.Sub(a, b)
	case fractionMultiply:
		out.Mul(a, b)
	case fractionDivide:
		out.Quo(a, b)
	default:
		return sicFraction{}, errFractionInvalid
	}
	return fractionFromRat(out)
}

func (v sicFraction) compare(w sicFraction) (int, error) {
	if !v.valid() || !w.valid() {
		return 0, errFractionInvalid
	}
	return v.ratCopy().Cmp(w.ratCopy()), nil
}

// Whole-number extraction succeeds only without loss of meaning.
func (v sicFraction) exactInteger() (sicInteger, bool) {
	if !v.valid() || v.denominator.cmp(integerFromInt64(1)) != 0 {
		return sicInteger{}, false
	}
	return v.numerator, true
}
