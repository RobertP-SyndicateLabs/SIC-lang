package compiler

import (
	"fmt"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Canonical instruction and expression entry costs
// are shared by execution and bounded admission.
const (
	canonicalInstructionCharge = 1
	canonicalExpressionCharge  = 1
)

func (e *canonicalExecutor) charge(
	cost int,
	span canonical.Span,
) {
	e.checkLifetime(span)

	remaining := e.executionStepLimit() - e.steps

	if cost < 1 || cost > remaining {
		e.fail(
			"C1-R001",
			span,
			fmt.Errorf("execution step limit exceeded"),
		)
	}

	e.steps += cost
}

// canonicalFixedExpressionCost derives structural
// execution cost for the fixed-cost expression subset.
//
// It does not establish computational totality.
// Admission must separately establish that obligation.
func canonicalFixedExpressionCost(
	expression *canonical.Expression,
) (int, bool) {
	if expression == nil {
		return 0, false
	}

	switch expression.Kind {
	case canonical.IntegerExpression,
		canonical.TextExpression,
		canonical.BooleanExpression,
		canonical.ReferenceExpression:

		return canonicalExpressionCharge, true

	case canonical.UnaryExpression, canonical.TextRealizationExpression:
		if expression.Kind == canonical.UnaryExpression &&
			expression.Operator != canonical.OpNot && expression.Operator != canonical.OpNegate {
			return 0, false
		}
		right, ok := canonicalFixedExpressionCost(expression.Right)
		if !ok {
			return 0, false
		}
		return canonicalExpressionCharge + right, true

	case canonical.BinaryExpression:
		// Short circuit does not have a universally
		// fixed structural execution cost.
		switch expression.Operator {
		case canonical.OpEqual,
			canonical.OpNotEqual,
			canonical.OpGreater,
			canonical.OpGreaterEqual,
			canonical.OpLess,
			canonical.OpLessEqual,
			canonical.OpAdd, canonical.OpSubtract, canonical.OpMultiply,
			canonical.OpDivide, canonical.OpRemainder:
		default:
			return 0, false
		}

		left, leftOK := canonicalFixedExpressionCost(
			expression.Left,
		)

		right, rightOK := canonicalFixedExpressionCost(
			expression.Right,
		)

		if !leftOK || !rightOK {
			return 0, false
		}

		return canonicalExpressionCharge +
			left + right, true
	}

	return 0, false
}

func (e *canonicalExecutor) verifyProtectedAccounting(
	start int,
	expected int,
	span canonical.Span,
) {
	if e.steps-start != expected {
		e.fail(
			"C1-R022",
			span,
			fmt.Errorf(
				"protected execution accounting invariant violated",
			),
		)
	}
}
