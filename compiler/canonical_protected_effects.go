package compiler

import (
	"fmt"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// canonicalTotalAtom classifies the admitted atomic
// expression subset without evaluating a branch or
// inspecting a protected computational payload.
//
// Literal validation is independent of protected state.
func canonicalTotalAtom(
	expression *canonical.Expression,
	frame *canonicalFrame,
) (sicValue, bool) {
	if expression == nil {
		return sicValue{}, false
	}

	switch expression.Kind {
	case canonical.ReferenceExpression:
		_, entry, exists := frame.resolve(expression.Value)

		if !exists || entry.canonical == nil || entry.canonical.observation != nil {
			return sicValue{}, false
		}

		switch entry.canonical.kind {
		case valueInvalid:
			return sicValue{}, false
		default:
			return *entry.canonical, true
		}

	case canonical.IntegerExpression:
		value, err := parseInteger(expression.Value)

		if err != nil {
			return sicValue{}, false
		}

		return valueFromInteger(value), true

	case canonical.BooleanExpression:
		if expression.Value != "TRUE" &&
			expression.Value != "FALSE" {
			return sicValue{}, false
		}

		return valueFromBoolean(
			expression.Value == "TRUE",
		), true

	case canonical.TextExpression:
		if len(expression.Value) > canonicalMaxTextBytes {
			return sicValue{}, false
		}

		return valueFromText(expression.Value), true
	}

	return sicValue{}, false
}

// canonicalTotalCondition proves a fixed-cost BOOLEAN condition without
// executing it or inspecting any reference payload.
func canonicalTotalCondition(expression *canonical.Expression, frame *canonicalFrame) (int, bool) {
	bound, ok := canonicalBoundedExpression(expression, frame)
	if !ok || bound.kind != valueBoolean {
		return 0, false
	}
	return canonicalFixedExpressionCost(expression)
}

// canonicalProtectedConditionalCost is a read-only view of the same
// effect plan used for execution.
func canonicalProtectedConditionalCost(instruction canonical.Instruction, frame *canonicalFrame) (int, bool) {
	plan, ok := canonicalPlanProtectedConditional(instruction, frame)
	return plan.cost, ok
}

// executeProtectedConditional reuses the existing
// expression evaluator and instruction machinery.
//
// Admission and budget sufficiency are established
// before protected-dependent branch selection.
func (e *canonicalExecutor) executeProtectedConditional(
	instruction canonical.Instruction,
	frame *canonicalFrame,
) canonicalResult {
	defer normalizeProtectedCancellation(instruction.Span)
	e.checkLifetime(instruction.Span)

	plan, ok := canonicalPlanProtectedConditional(instruction, frame)
	cost := plan.cost

	if !ok {
		e.fail(
			"C1-R021",
			instruction.Span,
			fmt.Errorf(
				"protected control requires governed admission",
			),
		)
	}

	remaining := e.executionStepLimit() - e.steps

	if cost > remaining {
		e.fail(
			"C1-R001",
			instruction.Span,
			fmt.Errorf("execution step limit exceeded"),
		)
	}

	// All admission and budget checks precede promotion. Promotion
	// is independent of the selected alternative.
	e.checkLifetime(instruction.Span)
	if !plan.promote() {
		e.fail("C1-R021", instruction.Span, fmt.Errorf("protected effect binding changed before admission"))
	}

	start := e.steps

	outcome := e.evaluateOutcome(
		instruction.Branches[0].Condition,
		frame,
	)

	selected := 1

	if e.boolean(
		outcome.value,
		instruction.Branches[0].Span,
	) {
		selected = 0
	}

	result := e.passage(
		instruction.Branches[selected].Body,
		newCanonicalFrame(frame),
	)

	e.verifyProtectedAccounting(
		start,
		cost,
		instruction.Span,
	)

	return result
}
