package compiler

import (
	"fmt"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// canonicalProtectedDependency inspects potential
// explicit protection dependencies without executing
// computational expressions.
//
// Both binary operands are inspected independently
// of runtime short-circuit decisions.
//
// Nearest lexical binding identity is preserved.
// No outer binding is consulted after a nearer
// binding has been found.
func canonicalProtectedDependency(
	expression *canonical.Expression,
	frame *canonicalFrame,
) bool {
	if expression == nil {
		return false
	}

	switch expression.Kind {
	case canonical.ReferenceExpression:
		for current := frame; current != nil; current = current.parent {
			_, exists, protected := readSigilBinding(
				current.sigils,
				expression.Value,
			)

			if exists {
				return protected
			}
		}

	case canonical.UnaryExpression,
		canonical.ExactIntegerExpression,
		canonical.TextRealizationExpression,
		canonical.TextOperationExpression,
		canonical.JSONRefinementExpression,
		canonical.JSONInterpretationExpression,
		canonical.JSONInscriptionExpression, canonical.CollectionCountExpression, canonical.CollectionKeysExpression:

		return canonicalProtectedDependency(
			expression.Right,
			frame,
		)

	case canonical.BinaryExpression, canonical.StructuredExtractionExpression, canonical.FractionExpression, canonical.CollectionMergeExpression, canonical.NativeDataExpression, canonical.ByteOperationExpression:
		return canonicalProtectedDependency(
			expression.Left,
			frame,
		) || canonicalProtectedDependency(
			expression.Right,
			frame,
		)
	}

	return false
}

// admitCanonicalControl establishes a conservative
// protection boundary before expression evaluation.
//
// This initial policy rejects unsupported protected
// control. It does not establish comprehensive
// information-flow security or effect equivalence.
func (e *canonicalExecutor) admitCanonicalControl(
	expression *canonical.Expression,
	frame *canonicalFrame,
	span canonical.Span,
) {
	e.checkLifetime(span)

	if canonicalProtectedDependency(expression, frame) {
		e.fail(
			"C1-R021",
			span,
			fmt.Errorf("protected control requires governed admission"),
		)
	}
}

// evaluateCanonicalControl retains the runtime outcome
// check as a second protection boundary.
//
// Admission inspection is not expression execution.
func (e *canonicalExecutor) evaluateCanonicalControl(
	expression *canonical.Expression,
	frame *canonicalFrame,
	span canonical.Span,
) expressionOutcome {
	e.admitCanonicalControl(
		expression,
		frame,
		span,
	)

	outcome := e.evaluateOutcome(
		expression,
		frame,
	)

	if outcome.tainted {
		e.fail(
			"C1-R021",
			span,
			fmt.Errorf("protected control requires governed admission"),
		)
	}

	return outcome
}
