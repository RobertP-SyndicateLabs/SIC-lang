package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

// canonicalExpressionBound is an upper bound over the entire represented
// domain, not the current payload. Reference bounds never inspect magnitude,
// length, sign, truth value, or small versus expanded representation.
type canonicalExpressionBound struct {
	kind valueKind
	size int
}

// canonicalBoundedExpression proves totality within the existing INTEGER
// magnitude and TEXT byte ceilings for a conservative, fixed-cost subset.
// Literals are manuscript constants; references use full domain bounds,
// including public references which may be mutated by an admitted passage.
func canonicalBoundedExpression(expression *canonical.Expression, frame *canonicalFrame) (canonicalExpressionBound, bool) {
	return canonicalBoundedExpressionDepth(expression, frame, 0)
}

func canonicalBoundedExpressionDepth(expression *canonical.Expression, frame *canonicalFrame, depth int) (canonicalExpressionBound, bool) {
	invalid := canonicalExpressionBound{}
	if expression == nil || depth >= 64 {
		return invalid, false
	}

	switch expression.Kind {
	case canonical.ReferenceExpression:
		value, ok := canonicalTotalAtom(expression, frame)
		if !ok {
			return invalid, false
		}
		switch value.kind {
		case valueInteger:
			return canonicalExpressionBound{valueInteger, sicIntegerMaxBits}, true
		case valueText:
			return canonicalExpressionBound{valueText, canonicalMaxTextBytes}, true
		case valueBoolean:
			return canonicalExpressionBound{valueBoolean, 0}, true
		}

	case canonical.IntegerExpression, canonical.TextExpression, canonical.BooleanExpression:
		value, ok := canonicalTotalAtom(expression, frame)
		if !ok {
			return invalid, false
		}
		switch value.kind {
		case valueInteger:
			return canonicalExpressionBound{valueInteger, value.i.bitLen()}, true
		case valueText:
			return canonicalExpressionBound{valueText, len(value.s)}, true
		case valueBoolean:
			return canonicalExpressionBound{valueBoolean, 0}, true
		}

	case canonical.UnaryExpression, canonical.TextRealizationExpression:
		right, ok := canonicalBoundedExpressionDepth(expression.Right, frame, depth+1)
		if !ok {
			return invalid, false
		}
		if expression.Kind == canonical.TextRealizationExpression {
			if right.kind != valueInteger {
				return invalid, false
			}
			// Every bounded integer fits in this decimal representation,
			// including zero and the optional minus sign.
			size := sicIntegerMaxDecimalDigits + 1
			return canonicalExpressionBound{valueText, size}, size <= canonicalMaxTextBytes
		}
		switch expression.Operator {
		case canonical.OpNegate:
			if right.kind == valueInteger {
				return right, true
			}
		case canonical.OpNot:
			if right.kind == valueBoolean {
				return right, true
			}
		}

	case canonical.BinaryExpression:
		left, leftOK := canonicalBoundedExpressionDepth(expression.Left, frame, depth+1)
		right, rightOK := canonicalBoundedExpressionDepth(expression.Right, frame, depth+1)
		if !leftOK || !rightOK || left.kind != right.kind {
			return invalid, false
		}
		switch expression.Operator {
		case canonical.OpEqual, canonical.OpNotEqual:
			return canonicalExpressionBound{valueBoolean, 0}, true
		case canonical.OpGreater, canonical.OpGreaterEqual, canonical.OpLess, canonical.OpLessEqual:
			if left.kind == valueInteger {
				return canonicalExpressionBound{valueBoolean, 0}, true
			}
		case canonical.OpAdd:
			if left.kind == valueText {
				size := left.size + right.size
				return canonicalExpressionBound{valueText, size}, size <= canonicalMaxTextBytes
			}
			fallthrough
		case canonical.OpSubtract:
			if left.kind == valueInteger {
				size := max(left.size, right.size)
				if left.size != 0 && right.size != 0 {
					size++
				}
				return canonicalExpressionBound{valueInteger, size}, size <= sicIntegerMaxBits
			}
		case canonical.OpMultiply:
			if left.kind == valueInteger {
				size := left.size + right.size
				if left.size == 0 || right.size == 0 {
					size = 0
				}
				return canonicalExpressionBound{valueInteger, size}, size <= sicIntegerMaxBits
			}
		case canonical.OpDivide, canonical.OpRemainder:
			// Only a nonzero INTEGER literal proves a denominator
			// independent of every possible runtime reference value.
			if left.kind != valueInteger || expression.Right.Kind != canonical.IntegerExpression {
				return invalid, false
			}
			divisor, err := parseInteger(expression.Right.Value)
			if err != nil || divisor.sign() == 0 {
				return invalid, false
			}
			size := left.size
			if expression.Operator == canonical.OpRemainder {
				size = min(size, right.size)
			}
			return canonicalExpressionBound{valueInteger, size}, true
		}
	}
	return invalid, false
}
