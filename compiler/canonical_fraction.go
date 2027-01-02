package compiler

import (
	"errors"
	"fmt"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Inspect domain metadata, not numeric payloads. The conservative
// boundary rejects any protected dependency in an expression containing
// fractional construction or a retained fractional reference.
func canonicalFractionDependency(expression *canonical.Expression, frame *canonicalFrame) bool {
	if expression == nil {
		return false
	}
	switch expression.Kind {
	case canonical.FractionExpression, canonical.ExactIntegerExpression:
		return true
	case canonical.NativeDataExpression:
		if expression.Operator == "DECIMAL" {
			return true
		}
	case canonical.ReferenceExpression:
		_, entry, ok := frame.resolve(expression.Value)
		return ok && entry.canonical != nil && entry.canonical.kind == valueFraction
	}
	return canonicalFractionDependency(expression.Left, frame) ||
		canonicalFractionDependency(expression.Right, frame)
}

func (e *canonicalExecutor) fractionResult(f sicFraction, err error, span canonical.Span) sicValue {
	e.checkLifetime(span)
	if err != nil {
		if errors.Is(err, errFractionLimit) {
			e.fail("C1-R001", span, err)
		}
		e.fail("C1-R010", span, err)
	}
	value, err := valueFromFraction(f)
	if err != nil {
		e.fail("C1-R003", span, err)
	}
	return value
}

func (e *canonicalExecutor) fractionBinary(left, right sicValue, expression *canonical.Expression) sicValue {
	a, aOK := left.asFraction()
	b, bOK := right.asFraction()
	if !aOK || !bOK {
		e.fail("C1-R003", expression.Span, fmt.Errorf("FRACTION operands required"))
	}
	var op fractionOperation
	switch expression.Operator {
	case canonical.OpAdd:
		op = fractionAdd
	case canonical.OpSubtract:
		op = fractionSubtract
	case canonical.OpMultiply:
		op = fractionMultiply
	case canonical.OpDivide:
		op = fractionDivide
	case canonical.OpEqual, canonical.OpNotEqual, canonical.OpGreater, canonical.OpLess, canonical.OpGreaterEqual, canonical.OpLessEqual:
		cmp, err := a.compare(b)
		e.checkLifetime(expression.Span)
		if err != nil {
			e.fail("C1-R003", expression.Span, err)
		}
		switch expression.Operator {
		case canonical.OpEqual:
			return valueFromBoolean(cmp == 0)
		case canonical.OpNotEqual:
			return valueFromBoolean(cmp != 0)
		case canonical.OpGreater:
			return valueFromBoolean(cmp > 0)
		case canonical.OpLess:
			return valueFromBoolean(cmp < 0)
		case canonical.OpGreaterEqual:
			return valueFromBoolean(cmp >= 0)
		case canonical.OpLessEqual:
			return valueFromBoolean(cmp <= 0)
		}
	default:
		e.fail("C1-R009", expression.Span, fmt.Errorf("unsupported fractional operation"))
	}
	f, err := a.arithmetic(b, op)
	return e.fractionResult(f, err, expression.Span)
}
