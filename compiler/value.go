package compiler

import (
	"errors"
	"math"
	"strconv"
)

// valueKind identifies a canonical value domain.
// These are internal representations, not public syntax.
type valueKind uint8

const (
	valueInvalid valueKind = iota
	valueText
	valueInteger
	valueFloat
	valueBoolean
	valueCodex
	valueLitany
	valueVoid
	valueFraction
	valueBytes
)

var errInvalidValue = errors.New(
	"invalid canonical value",
)

// sicValue preserves value identity independently of rendering.
// The zero value is INVALID.
//
// Expanded INTEGER payloads use the immutable sicInteger
// representation. Visibility, binding lifetime and execution
// authority are separate from this value representation.
type sicValue struct {
	kind valueKind
	// A nonzero denominator stores an exact FRACTION alongside its
	// numerator in i. This uses the existing alignment space on 64-bit
	// targets. Larger denominators use the existing retained pair.
	inlineDenominator uint32

	s          string
	i          sicInteger
	f          float64
	b          bool
	structured *structuredValue
	fraction   *sicFraction

	// Associated immutable observation facts are excluded from domain identity.
	observation *observationMetadata
}

func valueFromText(s string) sicValue {
	return sicValue{
		kind: valueText,
		s:    s,
	}
}

func valueFromInteger(i sicInteger) sicValue {
	return sicValue{
		kind: valueInteger,
		i:    i,
	}
}

func valueFromInt64(i int64) sicValue {
	return valueFromInteger(integerFromInt64(i))
}

// valueFromFraction retains a normalized fraction without implicit promotion.
func valueFromFraction(f sicFraction) (sicValue, error) {
	if !f.valid() {
		return sicValue{}, errFractionInvalid
	}
	if f.denominator.large == nil && f.denominator.small <= math.MaxUint32 {
		return sicValue{
			kind: valueFraction, i: f.numerator, inlineDenominator: uint32(f.denominator.small),
		}, nil
	}
	return sicValue{kind: valueFraction, fraction: &f}, nil
}

func (v sicValue) asFraction() (sicFraction, bool) {
	if v.kind != valueFraction {
		return sicFraction{}, false
	}
	if v.inlineDenominator != 0 {
		return sicFraction{numerator: v.i, denominator: integerFromInt64(int64(v.inlineDenominator))}, true
	}
	if v.fraction == nil || !v.fraction.valid() {
		return sicFraction{}, false
	}
	return *v.fraction, true
}

func valueFromFloat(f float64) sicValue {
	return sicValue{
		kind: valueFloat,
		f:    f,
	}
}

func valueFromBoolean(b bool) sicValue {
	return sicValue{
		kind: valueBoolean,
		b:    b,
	}
}

// Accessors retrieve only the requested canonical domain.
// They never parse, coerce, promote or approximate values.

func (v sicValue) asText() (string, bool) {
	if v.kind != valueText {
		return "", false
	}
	return v.s, true
}

func (v sicValue) asInteger() (sicInteger, bool) {
	if v.kind != valueInteger {
		return sicInteger{}, false
	}
	return v.i, true
}

func (v sicValue) asFloat() (float64, bool) {
	if v.kind != valueFloat {
		return 0, false
	}
	return v.f, true
}

func (v sicValue) asBoolean() (bool, bool) {
	if v.kind != valueBoolean {
		return false, false
	}
	return v.b, true
}

// render produces a textual representation without changing
// the underlying canonical value.
//
// FLOAT rendering is a compatibility representation, not a
// lossless encoding of every IEEE 754 bit pattern.
// Rendering does not perform authorization or redaction.
func (v sicValue) render() (string, error) {
	switch v.kind {
	case valueText:
		return v.s, nil
	case valueInteger:
		return v.i.String(), nil
	case valueFraction:
		f, ok := v.asFraction()
		if !ok {
			return "", errInvalidValue
		}
		return f.renderExact()
	case valueFloat:
		return strconv.FormatFloat(v.f, 'g', -1, 64), nil
	case valueBoolean:
		return strconv.FormatBool(v.b), nil
	default:
		return "", errInvalidValue
	}
}

// identical compares canonical domain and payload identity.
// It is not the SIC language-level equality operator.
//
// FLOAT identity preserves signed zero and NaN payloads.
// INVALID values do not possess canonical identity.
func (v sicValue) identical(w sicValue) bool {
	if v.kind != w.kind {
		return false
	}

	switch v.kind {
	case valueText, valueBytes:
		return v.s == w.s
	case valueInteger:
		return v.i.cmp(w.i) == 0
	case valueFraction:
		a, aOK := v.asFraction()
		b, bOK := w.asFraction()
		return aOK && bOK &&
			a.numerator.cmp(b.numerator) == 0 &&
			a.denominator.cmp(b.denominator) == 0
	case valueFloat:
		return math.Float64bits(v.f) ==
			math.Float64bits(w.f)
	case valueBoolean:
		return v.b == w.b
	case valueCodex, valueLitany:
		return identicalStructured(v, w)
	case valueVoid:
		return true
	default:
		return false
	}
}
