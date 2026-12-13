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

		if !exists || entry.canonical == nil {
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

// canonicalTotalCondition proves the initial,
// fixed-cost BOOLEAN condition subset.
func canonicalTotalCondition(
	expression *canonical.Expression,
	frame *canonicalFrame,
) (int, bool) {
	if expression == nil {
		return 0, false
	}

	if expression.Kind != canonical.BinaryExpression {
		value, ok := canonicalTotalAtom(expression, frame)

		if !ok {
			return 0, false
		}

		_, boolean := value.asBoolean()

		if !boolean {
			return 0, false
		}

		return canonicalFixedExpressionCost(expression)
	}

	left, leftOK := canonicalTotalAtom(
		expression.Left, frame,
	)

	right, rightOK := canonicalTotalAtom(
		expression.Right, frame,
	)

	if !leftOK || !rightOK ||
		left.kind != right.kind {
		return 0, false
	}

	switch expression.Operator {
	case canonical.OpEqual, canonical.OpNotEqual:
		if _, ok := left.asInteger(); ok {
			return canonicalFixedExpressionCost(expression)
		}

		if _, ok := left.asBoolean(); ok {
			return canonicalFixedExpressionCost(expression)
		}

		if _, ok := left.asText(); ok {
			return canonicalFixedExpressionCost(expression)
		}

	case canonical.OpGreater,
		canonical.OpGreaterEqual,
		canonical.OpLess,
		canonical.OpLessEqual:

		_, integer := left.asInteger()

		if !integer {
			return 0, false
		}

		return canonicalFixedExpressionCost(expression)
	}

	return 0, false
}

// canonicalProtectedMutationCost admits only
// compatible literal mutations of an existing,
// writable and already-protected destination.
//
// It performs no mutation.
func canonicalProtectedMutationCost(
	instruction canonical.Instruction,
	frame *canonicalFrame,
) (int, bool) {
	if instruction.Kind != canonical.Mutation ||
		instruction.Expression == nil {
		return 0, false
	}

	switch instruction.Expression.Kind {
	case canonical.IntegerExpression,
		canonical.BooleanExpression,
		canonical.TextExpression:
	default:
		return 0, false
	}

	owner, previous, exists := frame.resolve(
		instruction.Name,
	)

	if !exists ||
		previous.canonical == nil ||
		owner.context[instruction.Name] {
		return 0, false
	}

	binding := captureSigilBinding(
		owner.sigils,
		instruction.Name,
	)

	if !binding.existed ||
		!binding.hadInvisible ||
		binding.entry != previous {
		return 0, false
	}

	value, ok := canonicalTotalAtom(
		instruction.Expression,
		frame,
	)

	if !ok ||
		!canonicalReplacementMatches(
			previous,
			expressionOutcome{value: value},
		) {
		return 0, false
	}

	cost, ok := canonicalFixedExpressionCost(
		instruction.Expression,
	)

	if !ok {
		return 0, false
	}

	return canonicalInstructionCharge + cost, true
}

// canonicalProtectedConditionalCost inspects both
// alternatives before branch selection.
//
// Only the initial fixed-cost, mutation-only subset
// is admitted. Untaken alternatives are not executed.
func canonicalProtectedConditionalCost(
	instruction canonical.Instruction,
	frame *canonicalFrame,
) (int, bool) {
	if instruction.Kind != canonical.Conditional ||
		len(instruction.Branches) != 2 ||
		instruction.Branches[0].Condition == nil ||
		instruction.Branches[1].Condition != nil {
		return 0, false
	}

	conditionCost, ok := canonicalTotalCondition(
		instruction.Branches[0].Condition,
		frame,
	)

	if !ok {
		return 0, false
	}

	counts := [2]int{}

	for index, branch := range instruction.Branches {
		// Bound the initial admission-analysis scope.
		if len(branch.Body) > 64 {
			return 0, false
		}

		for _, operation := range branch.Body {
			cost, ok := canonicalProtectedMutationCost(
				operation,
				frame,
			)

			if !ok {
				return 0, false
			}

			counts[index] += cost
		}
	}

	if counts[0] != counts[1] {
		return 0, false
	}

	return conditionCost + counts[0], true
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

	cost, ok := canonicalProtectedConditionalCost(
		instruction,
		frame,
	)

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
