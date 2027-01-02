package compiler

import (
	"fmt"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// canonicalProtectedDivisor identifies potentially
// protected division and remainder denominators.
//
// Inspection does not execute computational
// expressions or inspect their protected payloads.
func canonicalProtectedDivisor(
	expression *canonical.Expression,
	frame *canonicalFrame,
) bool {
	if expression == nil {
		return false
	}

	if expression.Kind == canonical.BinaryExpression {
		switch expression.Operator {
		case canonical.OpDivide, canonical.OpRemainder:
			if canonicalProtectedDependency(
				expression.Right, frame,
			) {
				return true
			}
		}
	}

	return canonicalProtectedDivisor(
		expression.Left, frame,
	) || canonicalProtectedDivisor(
		expression.Right, frame,
	)
}

// canonicalProtectedLogical identifies a short-circuit decision whose
// left operand may depend on protected information.
func canonicalProtectedLogical(expression *canonical.Expression, frame *canonicalFrame) bool {
	if expression == nil || expression.Kind != canonical.BinaryExpression {
		return false
	}
	return (expression.Operator == canonical.OpAnd || expression.Operator == canonical.OpOr) &&
		canonicalProtectedDependency(expression.Left, frame)
}

// canonicalProtectedLogicalSupported proves the initial total, atomic
// BOOLEAN subset. No protected payload determines admission.
func canonicalProtectedLogicalSupported(expression *canonical.Expression, frame *canonicalFrame) bool {
	left, leftOK := canonicalTotalAtom(expression.Left, frame)
	right, rightOK := canonicalTotalAtom(expression.Right, frame)
	if !leftOK || !rightOK {
		return false
	}
	_, leftBoolean := left.asBoolean()
	_, rightBoolean := right.asBoolean()
	return leftBoolean && rightBoolean
}

func canonicalUnsupportedProtectedLogical(expression *canonical.Expression, frame *canonicalFrame) bool {
	if expression == nil {
		return false
	}
	if canonicalProtectedLogical(expression, frame) &&
		!canonicalProtectedLogicalSupported(expression, frame) {
		return true
	}
	return canonicalUnsupportedProtectedLogical(expression.Left, frame) ||
		canonicalUnsupportedProtectedLogical(expression.Right, frame)
}

// canonicalProtectedJSON identifies potentially protected validation
// before parsing can reveal whether the protected input is valid.
func canonicalProtectedJSON(expression *canonical.Expression, frame *canonicalFrame) bool {
	if expression == nil {
		return false
	}
	if (expression.Kind == canonical.JSONRefinementExpression || expression.Kind == canonical.JSONInterpretationExpression || expression.Kind == canonical.JSONInscriptionExpression) &&
		canonicalProtectedDependency(expression.Right, frame) {
		return true
	}
	return canonicalProtectedJSON(expression.Left, frame) ||
		canonicalProtectedJSON(expression.Right, frame)
}

// canonicalProtectedExtraction excludes value-dependent member existence,
// indexing and type consequences before either operand is executed.
func canonicalProtectedExtraction(expression *canonical.Expression, frame *canonicalFrame) bool {
	if expression == nil {
		return false
	}
	if (expression.Kind == canonical.StructuredExtractionExpression ||
		expression.Kind == canonical.CollectionCountExpression ||
		expression.Kind == canonical.CollectionKeysExpression ||
		expression.Kind == canonical.CollectionMergeExpression ||
		expression.Kind == canonical.NativeDataExpression ||
		expression.Kind == canonical.ByteOperationExpression) &&
		canonicalProtectedDependency(expression, frame) {
		return true
	}
	return canonicalProtectedExtraction(expression.Left, frame) ||
		canonicalProtectedExtraction(expression.Right, frame)
}

// admitCanonicalConsequences establishes the initial
// expression-level consequence restriction.
//
// Unsupported protected denominators are rejected
// before evaluation, independently of their values.
//
// This is not a complete arithmetic totality proof.
func (e *canonicalExecutor) admitCanonicalConsequences(
	expression *canonical.Expression,
	frame *canonicalFrame,
) {
	if expression == nil {
		return
	}

	e.checkLifetime(expression.Span)
	route := e.ownedConsequenceRoute(expression)

	if route&canonical.RouteFraction != 0 && canonicalFractionDependency(expression, frame) && canonicalProtectedDependency(expression, frame) {
		e.fail("C1-R021", expression.Span, fmt.Errorf("protected fractional computation requires governed admission"))
	}
	names, planned := expression.GuardNames()
	planned = planned && e.ownsCheckedTree
	if route&canonical.RouteExtraction != 0 && canonicalProtectedExtraction(expression, frame) {
		e.fail("C1-R021", expression.Span, fmt.Errorf("protected extraction requires governed admission"))
	}

	if route&canonical.RouteJSON != 0 && canonicalProtectedJSON(expression, frame) {
		e.fail("C1-R021", expression.Span, fmt.Errorf("protected JSON requires governed admission"))
	}

	if route&canonical.RouteDivisor != 0 && canonicalProtectedDivisor(expression, frame) {
		e.fail(
			"C1-R021",
			expression.Span,
			fmt.Errorf(
				"protected divisor requires governed admission",
			),
		)
	}
	if route&canonical.RouteLogical != 0 && (!planned || !preparedGuardBindingsOrdinary(names, frame)) &&
		canonicalUnsupportedProtectedLogical(expression, frame) {
		e.fail(
			"C1-R021",
			expression.Span,
			fmt.Errorf("protected short circuit requires governed admission"),
		)
	}
}

// normalizeProtectedCancellation preserves cancellation
// identity while removing a potentially protected
// branch-specific diagnostic location.
//
// Other runtime consequences and implementation panics
// propagate unchanged. This does not provide rollback.
func normalizeProtectedCancellation(
	span canonical.Span,
) {
	recovered := recover()

	if recovered == nil {
		return
	}

	abort, ok := recovered.(canonicalAbort)

	if ok &&
		abort.err != nil &&
		abort.err.Code == "C1-R018" {

		normalized := *abort.err
		normalized.Span = span

		panic(canonicalAbort{
			err: &normalized,
		})
	}

	panic(recovered)
}

func (e *canonicalExecutor) ownedConsequenceRoute(x *canonical.Expression) uint8 {
	if !e.ownsCheckedTree {
		// Not a claim about syntax. Treat metadata on a caller-supplied
		// or manually constructed AST as untrusted.
		return canonical.RouteFraction | canonical.RouteExtraction | canonical.RouteJSON |
			canonical.RouteDivisor | canonical.RouteLogical
	}
	return x.ConsequenceRoute()
}
